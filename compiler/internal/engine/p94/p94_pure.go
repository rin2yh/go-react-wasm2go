package p94

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p93"
	"unsafe"
)

func Fn4877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var dm, b, dn, do, K, dp, dq, dr, ds, au, c, l, dt, n, L, du int32
	var av, aw, ax, dv, dw, dx, ay, az, aA, dy, dz, dA, dB, aB, o, dC int32
	var p, N, dD, aC, aD, aE, dE, dF, dG, aF, O, dH, dI, dJ, aG, q int32
	var dK, r, P, dL, aH, aI, aJ, dM, dN, dO, dP, dQ, dR, aK, aL, f int32
	var aM, Q, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aN, aO, s, d1, t int32
	var R, d2, aP, aQ, aR, d3, d4, d5, d6, aS, u, d7, v, S, d8, aT int32
	var aU, aV, d9, ea, aW, w, eb, x, T, ec, aX, aY, aZ, ed, ee, ef int32
	var eg, eh, a0, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, a1, y, ew, z, U, ex, a2, a3, a4, ey, ez, a5, A, eA, B int32
	var V, eB, a6, a7, a8, eC, eD, eE, a9, ba, g, bb, W, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, bc, eS, bd, eT, eU, be int32
	var C, eV, D, X, eW, bf, bg, bh, eX, eY, eZ, bi, E, e0, F, Y int32
	var e1, bj, bk, bl, e2, e3, e4, bm, G, e5, H, Z, e6, bn, bo, bp int32
	var e7, e8 int32
	var d, aa, bq, e9, fa, br, fb, fc, fd, fe, ff, fg, bs, bt, bu, bv int64
	var bw, bx, fh, fi, fj, fk, fl, fm, by, bz, fn, fo, bA, bB, bC, bD int64
	var fp, fq, fr, fs, ft, I, fu, fv, fw, fx, bE, bF, fy, fz, fA, fB int64
	var bG, bH, fC, fD, fE, fF, fG, fH, fI, fJ, bI, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, ab, ac, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, bJ int64
	var f2, f3, f4, f5, f6, h, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, bK, bL, gq, bM, gr, gs, gt, gu int64
	var gv, ad, gw, gx, gy, bN, gz, gA, gB, gC, gD, gE, bO, bP, bQ, bR int64
	var gF, gG, bS, gH, gI, gJ, gK, gL, gM, gN, gO, ae, af, bT, bU, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, bV, bW, gZ, g0, g1, g2, g3 int64
	var ag, g4, g5, bX, bY, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, J int64
	var bZ, b0, b1, hg, hh, hi, hj, hk, hl, hm, hn, b2, ho, hp, hq, hr int64
	var hs, ht, b3, b4, b5, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var b6, b7, b8, hF, hG, hH, hI, hJ, hK, hL, hM, hN, b9, hO, hP, hQ int64
	var hR, ca, hS, hT, hU, hV, hW, hX, cb, cc, cd, ce, cf, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, cg, ch, ci, cj, ck, h7, h8, h9, ia, ib int64
	var ic, id, cl, ie, ig, cm, cn, ih, ii, ij, ik, il, im, in, io, ip int64
	var co, iq, ir, cp, cq, is, it, iu, iv, iw, ix, iy, iz, iA, cr, iB int64
	var iC, iD, iE, iF, iG, iH, iI, iJ, ah, ai, cs, ct, iK, iL, iM, iN int64
	var iO, iP, iQ, iR, aj, cu, cv, iS, iT, iU, iV, i, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, cw, cx int64
	var je, cy, jf, jg, jh, ji, jj, jk, jl, ak, jm, cz, jn, jo, cA, cB int64
	var cC, cD, al, jp, jq, jr, js, cE, am, cF, jt, ju, jv, jw, jx, jy int64
	var jz, jA, jB, jC, cG, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var cH, cI, jO, an, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int64
	var j1, j2, j3, j4, ao, ap, cJ, cK, j5, j6, j7, j8, cL, j9, ka, kb int64
	var kc, kd, ke, kf, kg, aq, ar, kh, ki, kj, kk, cM int64
	var kl, cN, cO, km, kn, ko, kp, k, cP, as, cQ, cR, at, cS, kq, cT float64
	var kr, ks, cU, cV, cW, cX, kt, ku, e, kv, kw, cY, cZ, c0, c1, kx float64
	var ky, c2, c3, kz, kA, kB, kC, c4, c5, kD, kE, kF, c6, c7, c8, c9 float64
	var da, db, dc, dd, de, df, j, kG, kH, kI, kJ, kK, kL, kM, kN, dg float64
	var dh, kO, kP, kQ, kR, kS, di, dj, kT, kU, dk, dl, kV, kW float64
	dm = m.G0
	b = dm - 4752
	m.G0 = b
	if 33030144 <= uint32(b+2688) {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dn-(b+2688)) < 131073 {
		goto r
	}
	Fn8678(m, b+2688)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
r:
	d = 0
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
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == d {
		goto c
	}
	kl = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = base.I32_trunc_sat_f64_u(kl)
	if aa != 7 {
		goto ac
	}
	if K == 0 {
		goto c
	}
ac:
	bq = aa & 4294967295
	if bq != 72 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+K)))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(dq)
ae:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(br+-1) {
		goto af
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto s
	}
c:
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 4752
	return
a:
	return
ad:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fa
	Fn9872(m, b+2672, b+2160)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ae
s:
	au = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	km = *(*float64)(unsafe.Add(a, uint32(l1)))
	fd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fd == 7 {
		goto ag
	}
	l = au
ah:
	if l == 0 {
		n = au
		goto ai
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = dt
ai:
	if n == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[2])))
	if int32(uint32(L)>>16) != n {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	av = c + du
	aw = L & 65535
	ax = aw << 3
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fe
	kn = *(*float64)(unsafe.Add(a, uint32(av+ax+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kn
aj:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bs
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bu == 0 {
		goto ak
	}
	if bu != 7 {
		goto b
	}
	ko = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ko) != 0 {
		goto b
	}
ak:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if base.I32_wrap_i64(bv) != 4 {
		goto al
	}
	bw = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bx
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bx
	Fn9070(m, b+4736, 6, b+2096, b+2080)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fk
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	at = kp
am:
	cS = float64(0)
	if base.F64_gt(at, cS)|base.F64_lt(at, cS) != 1 {
		goto b
	}
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bz
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bz
	Fn9878(m, b+4736, b+2064, b+2048)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bA
	Fn10157(m, b+2640, b+2032, 128032, 4017408)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if bC == 0 {
		goto an
	}
	if bC != 7 {
		goto u
	}
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.I32_trunc_sat_f64_u(kq) != 0 {
		goto u
	}
an:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bD
b:
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bI+-1) {
		goto ao
	}
	cW = *(*float64)(unsafe.Add(a, uint32(l4)))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto v
	}
h:
	if bq != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	dO = *(*int32)(unsafe.Add(a, uint32(c+K)))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(dO)
aq:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f1
	e = float64(0)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bJ
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if f2 != bJ {
		goto as
	}
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(e, kv) != 0 {
		goto w
	}
at:
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cL+-1) {
		goto au
	}
	dk = *(*float64)(unsafe.Add(a, uint32(l4)))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto x
	}
	goto c
af:
	if br == 0 {
		goto c
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fc
	ds = Fn10003(m, b+2144)
	a = m.M
	if ds == 0 {
		goto c
	}
	goto s
ag:
	l = base.I32_trunc_sat_f64_u(km)
	goto ah
t:
	ff = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fg
	Fn9162(m, b+4736, b+2128, 450824, 4017336)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aj
al:
	if bv == 1 {
		ay = b + 2656
		goto av
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fm
	Fn9067(m, b+4736, b+2112)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ay = b + 4736
av:
	k = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	cR = base.F64_convert_i32_u(aA & 8)
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cR
	at = cR
	goto am
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		az = 0
		goto ay
	}
	cP = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cP)), k)
	if base.F64_lt(as, float64(0)) != 0 {
		goto az
	}
	cQ = as
aA:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cQ))
ay:
	aA = az
	goto ax
az:
	cQ = base.F64_add(as, cP)
	goto aA
u:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fq
	Fn10157(m, b+2608, b+2016, 128016, 4017480)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fs
	Fn10157(m, b+2592, b+2000, 222232, 4017552)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ft
	I = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = I
	if I == 0 {
		goto b
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if I != 7 {
		goto aB
	}
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto b
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cT
	aB = 0
	kr = *(*float64)(unsafe.Add(a, uint32(l1)))
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fu == 7 {
		goto aC
	}
	o = aB
aD:
	if o == 0 {
		p = aB
		goto aE
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dC
aE:
	if p == 0 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[5])))
	if int32(uint32(N)>>16) != p {
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aC = c + dD
	aD = N & 65535
	aE = aD << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fv
	ks = *(*float64)(unsafe.Add(a, uint32(aC+aE+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ks
aF:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bE
	Fn10157(m, b+2624, b+1968, 442192, 4017696)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fB
	Fn9881(m, b+2448, b+1952, b+1936)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if bH != 1 {
		goto aG
	}
	if bG != 1 {
		goto f
	}
	if base.F64_ne(cU, cV) != 0 {
		goto f
	}
	goto b
aC:
	o = base.I32_trunc_sat_f64_u(kr)
	goto aD
y:
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fx
	Fn9162(m, b+4736, b+1984, 441472, 4017624)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto aF
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4607182418800017408
	goto b
aG:
	aF = base.I32_wrap_i64(bG)
	O = base.I32_wrap_i64(bH)
	if O&-129 != 67 {
		goto aH
	}
	if aF&-129 == 67 {
		goto aI
	}
aH:
	if O != aF {
		goto f
	}
	if O != 4 {
		goto aJ
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fF
	dH = Fn10146(m, b+1920, b+1904)
	a = m.M
	if dH != 0 {
		goto f
	}
	goto b
aI:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fJ
	dI = Fn10130(m, b+1888, b+1872)
	a = m.M
	if dI != 0 {
		goto b
	}
	goto f
aJ:
	if base.I32_trunc_sat_f64_u(cU) != base.I32_trunc_sat_f64_u(cV) {
		goto f
	}
	goto b
v:
	fM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fN
	aG = 0
	kt = *(*float64)(unsafe.Add(a, uint32(l1)))
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fO == 7 {
		goto aK
	}
	q = aG
aL:
	if q == 0 {
		r = aG
		goto aM
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dK
aM:
	if r == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[6])))
	if int32(uint32(P)>>16) != r {
		goto z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aH = c + dL
	aI = P & 65535
	aJ = aI << 3
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fP
	ku = *(*float64)(unsafe.Add(a, uint32(aH+aJ+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ku
aN:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ab
	fS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fV
	Fn9870(m, b+4736, b+1824, b+1808, b+1792)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto h
ao:
	if bI == 0 {
		goto h
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fL
	dJ = Fn10003(m, b+1856)
	a = m.M
	if dJ == 0 {
		goto h
	}
	goto v
aK:
	q = base.I32_trunc_sat_f64_u(kt)
	goto aL
z:
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fR
	Fn9162(m, b+4736, b+1840, 444304, 4017768)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aN
ap:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fX
	Fn9872(m, b+4736, b+1776)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fZ
	goto aq
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = e
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK != 72 {
		goto aO
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto A
	}
	f = base.I32_trunc_sat_f64_u(e)
aP:
	if 2147483646 < uint32(f) {
		goto B
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto B
	}
	kw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = base.I32_trunc_sat_f64_u(kw)
	Q = c + aM
	dS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(dS) <= uint32(f) {
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(dT) <= uint32(f) {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+dU+f<<3)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = h
j:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bL
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gq
	if base.I32_wrap_i64(bL) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(aM)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bM
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gr
	Fn9424(m, b+4736, b+1552, f)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gt
aR:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gv
k:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ad
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gw
	if 1 < uint64(ad+-1) {
		goto aS
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) == 1 {
		goto C
	}
d:
	e = base.F64_add(e, float64(1))
	goto ar
as:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f6
	dQ = Fn10149(m, b+1760, b+1744)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != -1 {
		goto at
	}
	goto w
i:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bK
	goto j
aO:
	if aK&-129 != 67 {
		goto aT
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gg
	Fn9060(m, b+4736, b+1616, b+1600)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gi
	goto k
A:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aU
	}
	aL = 0
aV:
	f = aL
	goto aP
aU:
	aL = -1
	goto aV
B:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ga
	Fn9878(m, b+4736, b+1584, b+1568)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gc
	goto k
aQ:
	if h&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
aT:
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gm
	Fn9878(m, b+4736, b+1648, b+1632)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gp
	goto k
C:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bN+-1) {
		goto aW
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	c1 = float64(0)
	aN = base.F64_gt(c0, c1) | base.F64_lt(c0, c1) ^ 1
aX:
	if aN != 0 {
		goto g
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto g
	}
	aO = 0
	kx = *(*float64)(unsafe.Add(a, uint32(l1)))
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gB == 7 {
		goto aY
	}
	s = aO
aZ:
	if s == 0 {
		t = aO
		goto a0
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = d1
a0:
	if t == 0 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4017840+t<<2&28)))
	if int32(uint32(R)>>16) != t {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aP = c + d2
	aQ = R & 65535
	aR = aQ << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gC
	ky = *(*float64)(unsafe.Add(a, uint32(aP+aR+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ky
a1:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bO
	Fn10157(m, b+4736, b+1488, 442064, 4017912)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bQ
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gG
	Fn9881(m, b+2416, b+1472, b+1456)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(bS+-1) {
		goto a2
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) == 1 {
		goto E
	}
g:
	gT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gU
	aW = 0
	kB = *(*float64)(unsafe.Add(a, uint32(l1)))
	gV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gV == 7 {
		goto a3
	}
	w = aW
a4:
	if w == 0 {
		x = aW
		goto a5
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = eb
a5:
	if x == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4018056+x<<2&28)))
	if int32(uint32(T)>>16) != x {
		goto F
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aX = c + ec
	aY = T & 65535
	aZ = aY << 3
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gW
	kC = *(*float64)(unsafe.Add(a, uint32(aX+aZ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kC
a6:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bV
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g3
	ag = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ag
	if 1 < uint64(ag+-1) {
		goto a7
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(l8)))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) != 1 {
		goto l
	}
G:
	bX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bX
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bY
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bY
	hc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hf
	Fn9924(m, b+4736, b+1312, b+1296, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if J == 0 {
		goto e
	}
	if J != 7 {
		goto a8
	}
	kD = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(kD) == 0 {
		goto e
	}
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = e
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if base.I32_wrap_i64(bZ) != 4 {
		goto a9
	}
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b0
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b1
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b1
	Fn9070(m, b+4736, 1, b+1200, b+1184)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hj
	kE = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	c7 = kE
ba:
	if base.F64_lt(e, c7) == 0 {
		goto bb
	}
	if base.I32_wrap_i64(J) != 6 {
		goto bc
	}
	hm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hn
	Fn8778(m, b+2352, b+768)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(b2+-1) {
		goto bd
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c9 = float64(0)
	if base.F64_gt(c8, c9)|base.F64_lt(c8, c9) == 1 {
		goto H
	}
I:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = e
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = co
	iq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ir
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cp
	cq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cq
	is = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cq
	Fn9876(m, b+4736, b+640, b+624, b+608, b+592)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iy
be:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iA
e:
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(cr+-1) {
		goto bf
	}
	de = *(*float64)(unsafe.Add(a, uint32(l3)))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto J
	}
	goto d
aS:
	if ad == 0 {
		goto d
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gy
	dZ = Fn10003(m, b+1536)
	a = m.M
	if dZ == 0 {
		goto d
	}
	goto C
aW:
	if bN == 0 {
		goto g
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gA
	d0 = Fn10003(m, b+1520)
	a = m.M
	aN = base.B2i32(d0 == 0)
	goto aX
aY:
	s = base.I32_trunc_sat_f64_u(kx)
	goto aZ
D:
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gE
	Fn9162(m, b+4736, b+1504, 441472, 4017840)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto a1
E:
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gK
	aS = 0
	kz = *(*float64)(unsafe.Add(a, uint32(l1)))
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gL == 7 {
		goto bg
	}
	u = aS
bh:
	if u == 0 {
		v = aS
		goto bi
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = d7
bi:
	if v == 0 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4017984+v<<2&28)))
	if int32(uint32(S)>>16) != v {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aT = c + d8
	aU = S & 65535
	aV = aU << 3
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gM
	kA = *(*float64)(unsafe.Add(a, uint32(aT+aV+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kA
bj:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ae
	bT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bT
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = af
	gP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bT
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gS
	Fn9876(m, b+4736, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto g
a2:
	if bS == 0 {
		goto g
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gI
	d6 = Fn10003(m, b+1440)
	a = m.M
	if d6 == 0 {
		goto g
	}
	goto E
bg:
	u = base.I32_trunc_sat_f64_u(kz)
	goto bh
K:
	gN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gO
	Fn9162(m, b+4736, b+1424, 444216, 4017984)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto bj
a3:
	w = base.I32_trunc_sat_f64_u(kB)
	goto a4
F:
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gY
	Fn9162(m, b+4736, b+1344, 443768, 4018056)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto a6
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 0
	goto G
a7:
	if ag == 0 {
		goto l
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g5
	ee = Fn10003(m, b+1328)
	a = m.M
	if ee != 0 {
		goto G
	}
	goto l
a9:
	if bZ == 1 {
		a0 = b + 2576
		goto bk
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hl
	Fn9067(m, b+4736, b+1216)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	a0 = b + 4736
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	kF = *(*float64)(unsafe.Add(a, uint32(a0)))
	c6 = base.F64_add(kF, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = c6
	c7 = c6
	goto ba
bb:
	b9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(b9+-1) {
		goto bl
	}
	da = *(*float64)(unsafe.Add(a, uint32(l6)))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto L
	}
	goto e
bc:
	hD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hE
	Fn10157(m, b+2528, b+864, 96720, 6226872)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = e
	b7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b7
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = b8
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b6
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	Fn9933(m, b+4736, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hN
	goto e
H:
	hq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ht
	Fn10157(m, b+2544, b+736, 96720, 4018128)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	b4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b4
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = b5
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b4
	Fn9933(m, b+4736, b+720, b+704, b+688, b+672, b+656)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hC
	goto be
bd:
	if b2 == 0 {
		goto I
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hp
	ei = Fn10003(m, b+752)
	a = m.M
	if ei == 0 {
		goto I
	}
	goto H
L:
	if base.I32_wrap_i64(J) != 6 {
		goto bm
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hR
	Fn8778(m, b+2288, b+1056)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(ca+-1) {
		goto bn
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto M
	}
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = e
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cl
	ie = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ig
	cm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cm
	cn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cn
	ih = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cn
	Fn9876(m, b+4736, b+928, b+912, b+896, b+880)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = in
bo:
	io = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ip
	goto e
bl:
	if b9 == 0 {
		goto e
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hP
	en = Fn10003(m, b+1168)
	a = m.M
	if en == 0 {
		goto e
	}
	goto L
bm:
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h6
	Fn10157(m, b+4736, b+1152, 96720, 6226944)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = e
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ci
	cj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cj
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ch
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ci
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cj
	Fn9933(m, b+4736, b+1136, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = id
	goto e
M:
	hU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hX
	Fn10157(m, b+4736, b+1024, 96720, 4018200)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cd
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ce
	cf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
	hY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ce
	Fn9933(m, b+4736, b+1008, b+992, b+976, b+960, b+944)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = h4
	goto bo
bn:
	if ca == 0 {
		goto N
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hT
	eo = Fn10003(m, b+1040)
	a = m.M
	if eo == 0 {
		goto N
	}
	goto M
J:
	j = base.F64_add(e, float64(1))
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if iD != 1 {
		goto O
	}
	kG = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_ne(j, kG) != 0 {
		goto O
	}
	iE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iF
	a1 = 0
	kH = *(*float64)(unsafe.Add(a, uint32(l1)))
	iG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iG == 7 {
		goto bp
	}
	y = a1
bq:
	if y == 0 {
		z = a1
		goto br
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = ew
br:
	if z == 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4018272+z<<2&28)))
	if int32(uint32(U)>>16) != z {
		goto P
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a2 = c + ex
	a3 = U & 65535
	a4 = a3 << 3
	iH = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iH
	kI = *(*float64)(unsafe.Add(a, uint32(a2+a4+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kI
bs:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ah
	cs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cs
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	iK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cs
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iN
	Fn9876(m, b+4736, b+544, b+528, b+512, b+496)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto d
bf:
	if cr == 0 {
		goto d
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iC
	ev = Fn10003(m, b+576)
	a = m.M
	if ev == 0 {
		goto d
	}
	goto J
O:
	a5 = 0
	kJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	iO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iO == 7 {
		goto bt
	}
	A = a5
bu:
	if A == 0 {
		B = a5
		goto bv
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eA
bv:
	if B == 0 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4018344+B<<2&28)))
	if int32(uint32(V)>>16) != B {
		goto Q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a6 = c + eB
	a7 = V & 65535
	a8 = a7 << 3
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iP
	kK = *(*float64)(unsafe.Add(a, uint32(a6+a8+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kK
bw:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aj
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cv
	if aj != cv {
		goto bx
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_gt(kL, float64(0)) != 0 {
		goto R
	}
m:
	jZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = j0
	bi = 0
	kT = *(*float64)(unsafe.Add(a, uint32(l1)))
	j1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j1 == 7 {
		goto by
	}
	E = bi
bz:
	if E == 0 {
		F = bi
		goto bA
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = e0
bA:
	if F == 0 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4018704+F<<2&28)))
	if int32(uint32(Y)>>16) != F {
		goto S
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bj = c + e1
	bk = Y & 65535
	bl = bk << 3
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j2
	kU = *(*float64)(unsafe.Add(a, uint32(bj+bl+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kU
bB:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ao
	cJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cJ
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	j5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b))) = j8
	Fn9876(m, b+4736, b+48, b+32, b+16, b)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto d
bp:
	y = base.I32_trunc_sat_f64_u(kH)
	goto bq
P:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iJ
	Fn9162(m, b+4736, b+560, 444216, 4018272)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto bs
bt:
	A = base.I32_trunc_sat_f64_u(kJ)
	goto bu
Q:
	iQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iR
	Fn9162(m, b+4736, b+480, 450800, 4018344)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto bw
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a9 != 72 {
		goto bC
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto T
	}
	g = base.I32_trunc_sat_f64_u(j)
bD:
	if 2147483646 < uint32(g) {
		goto U
	}
	if base.F64_ne(j, base.F64_convert_i32_u(g)) != 0 {
		goto U
	}
	kM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = base.I32_trunc_sat_f64_u(kM)
	W = c + bb
	eF = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(eF) <= uint32(g) {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(eG) <= uint32(g) {
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+eH+g<<3)))
	if i == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(i) {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
o:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cx
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = je
	if base.I32_wrap_i64(cx) != 0 {
		goto bF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(bb)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cy
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jf
	Fn9424(m, b+4736, b+336, g)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jh
bF:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jj
p:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jl
	Fn10157(m, b+4736, b+320, 128032, 4018416)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ak
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jm
	if ak == 0 {
		goto bG
	}
	if ak != 7 {
		goto V
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(kN) != 0 {
		goto V
	}
bG:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cz
bH:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = al
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jp
	if 1 < uint64(al+-1) {
		goto bI
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto W
	}
X:
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	am = cE
bJ:
	if base.I32_wrap_i64(am) == 4 {
		goto bK
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if cF&4294967295 != 4 {
		goto bL
	}
bK:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jw
	Fn9070(m, b+4736, 1, b+224, b+208)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jy
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cG
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if jD != cG {
		goto bN
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.F64_ge(kQ, float64(0)) == 0 {
		goto m
	}
bO:
	jI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jJ
	be = 0
	kR = *(*float64)(unsafe.Add(a, uint32(l1)))
	jK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jK == 7 {
		goto bP
	}
	C = be
bQ:
	if C == 0 {
		D = be
		goto bR
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = eV
bR:
	if D == 0 {
		goto Y
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4018632+D<<2&28)))
	if int32(uint32(X)>>16) != D {
		goto Y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bf = c + eW
	bg = X & 65535
	bh = bg << 3
	jL = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jL
	kS = *(*float64)(unsafe.Add(a, uint32(bf+bh+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kS
bS:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cH
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jO
	an = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = an
	if 1 < uint64(an+-1) {
		goto bT
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) != 1 {
		goto q
	}
Z:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jU = *(*int64)(unsafe.Add(a, uint32(l1)))
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jT
	Fn9876(m, b+4736, b+128, b+112, b+96, b+80)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto d
bx:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iV
	eD = Fn10149(m, b+464, b+448)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 1 {
		goto m
	}
	goto R
n:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cw
	goto o
bC:
	if a9&-129 != 67 {
		goto bU
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i5
	Fn9060(m, b+4736, b+400, b+384)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = i7
	goto p
T:
	if base.F64_gt(j, float64(0)) != 0 {
		goto bV
	}
	ba = 0
bW:
	g = ba
	goto bD
bV:
	ba = -1
	goto bW
U:
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iZ
	Fn9878(m, b+4736, b+368, b+352)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = i1
	goto p
bE:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto o
bU:
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jb
	Fn9878(m, b+4736, b+432, b+416)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jd
	goto p
V:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jo
	Fn10157(m, b+4736, b+304, 128016, 4018488)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cA
	Fn10157(m, b+4736, b+288, 222232, 4018560)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cC
	goto bH
W:
	js = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	am = js
	goto bJ
bI:
	if al == 0 {
		goto X
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jr
	eP = Fn10003(m, b+272)
	a = m.M
	if eP == 0 {
		goto X
	}
	goto W
bL:
	if am == 1 {
		bc = b + 2592
		goto bX
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jA
	Fn9067(m, b+4736, b+256)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bc = b + 4736
bX:
	kO = *(*float64)(unsafe.Add(a, uint32(bc)))
	if cF == 1 {
		bd = b + 2512
		goto bY
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jC
	Fn9067(m, b+2192, b+240)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bd = b + 2192
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	kP = *(*float64)(unsafe.Add(a, uint32(bd)))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_sub(kO, kP)
	goto bM
bN:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jH
	eT = Fn10149(m, b+192, b+176)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if 1 < uint32(eT) {
		goto m
	}
	goto bO
bP:
	C = base.I32_trunc_sat_f64_u(kR)
	goto bQ
Y:
	jM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jN
	Fn9162(m, b+4736, b+160, 444216, 4018632)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto bS
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	goto Z
bT:
	if an == 0 {
		goto q
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jQ
	eY = Fn10003(m, b+144)
	a = m.M
	if eY != 0 {
		goto Z
	}
	goto q
by:
	E = base.I32_trunc_sat_f64_u(kT)
	goto bz
S:
	j3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j4
	Fn9162(m, b+4736, b+64, 444216, 4018704)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto bB
x:
	kb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kc
	bm = 0
	kV = *(*float64)(unsafe.Add(a, uint32(l1)))
	kd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if kd == 7 {
		goto bZ
	}
	G = bm
b0:
	if G == 0 {
		H = bm
		goto b1
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = e5
b1:
	if H == 0 {
		goto aa
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[7])))
	if int32(uint32(Z)>>16) != H {
		goto aa
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bn = c + e6
	bo = Z & 65535
	bp = bo << 3
	ke = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ke
	kW = *(*float64)(unsafe.Add(a, uint32(bn+bp+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kW
ab:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aq
	kh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kk
	Fn9870(m, b+4736, b+1696, b+1680, b+1664)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto c
au:
	if cL == 0 {
		goto c
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ka
	e4 = Fn10003(m, b+1728)
	a = m.M
	if e4 == 0 {
		goto c
	}
	goto x
bZ:
	G = base.I32_trunc_sat_f64_u(kV)
	goto b0
aa:
	kf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kg
	Fn9162(m, b+4736, b+1712, 444320, 4018776)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto ab
	goto ab
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var dG, a, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aw, d, ax, z, dQ int32
	var e, ay, A, dR, dS, dT, dU, dV, az, i, aA, V, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, W, X, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, aB, aC, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, aD, aE, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, B, C, aF, aG, fi, w, fj, aH, Y, Z int32
	var aa, fk, fl, fm, D, ab, aI, aJ, fn, aK, fo, fp, ac, ad, ae, aL int32
	var aM, x, fq, fr, aN, af, ag, ah, fs, ft, fu, ai, E, aO, aP, fv int32
	var aQ, fw, fx, aj, ak, al, aR, aS, fy, fz, aT, aU, am, F, fA, fB int32
	var fC, fD, j, aV, fE, G, an, fF, fG, fH, fI, fJ, fK, fL, H, I int32
	var aW, fM, fN, fO, aX, aY, ao, J, fP, fQ, fR, fS, k, aZ, fT, K int32
	var ap, fU, fV, fW, fX, fY, fZ, f0, L, N, a0, f1, f2 int32
	var c, a1, g, f3, f4, f5, a2, r, a3, a4, a5, s, a6, a7, a8, t int64
	var a9, ba, aq, f6, f7, f8, ar, f9, ga, gb, gc, gd, l, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, bb, bc, gv int64
	var bd, gw, gx, gy, as, gz, gA, gB, be, bf, bg, bh, bi, bj, gC, gD int64
	var gE, gF, O, gG, gH, gI, gJ, gK, gL, bk, gM, gN, bl, gO, bm, bn int64
	var P, gP, gQ, bo, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, bp, g1 int64
	var bq, br, Q, g2, g3, bs, g4, g5, g6, g7, bt, g8, g9, bu, bv, bw int64
	var bx, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, hs, ht, by, hu, bz, bA, R, hv, hw, bB, hx, hy, hz int64
	var hA, bC, hB, hC, bD, bE, bF, bG, hD, hE, hF, hG, bH, bI, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, bJ, bK, hP, hQ, hR, hS, bL, hT, hU, hV int64
	var hW, bM, bN, bO, hX, bP, hY, hZ, h0, h1, h2, bQ, h3, h4, bR, bS int64
	var bT, bU, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int64
	var bV, bW, ik, il, im, in, bX, io, bY, bZ, S, ip, iq, b0, ir, is int64
	var it, iu, iv, iw, at, ix, iy, iz, iA, iB, iC, iD, b1, b2, iE, iF int64
	var iG, iH, h, iI, iJ, iK, iL, iM, iN, b3, iO, iP, b4, b5, b6, b7 int64
	var b8, b9, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, ca, i2 int64
	var i3, i4, i5, cb, i6, i7, cc, cd, ce, cf, cg, ch, i8, i9, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, T, ci, jo, jp int64
	var jq, jr, au, js, jt, ju, cj, ck, cl, jv, cm, jw, jx, jy, cn, co int64
	var jz, cp, cq, U, jA, jB, jC, jD, jE, jF, jG, jH, cr, jI, jJ, cs int64
	var ct, cu, cv, cw, cx, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int64
	var jV, jW, jX, jY, jZ, cy, cz, cA, cB, cC, cD, j0, j1, j2, j3, j4 int64
	var j5, j6, j7, cE, j8, j9, ka, kb, kc, kd, ke, cF, kf, kg, kh, n int64
	var ki, kj, cG, kk, kl, km, o, kn, ko, kp, kq, kr, ks, u, kt, ku int64
	var kv, kw, kx, ky, cH, p, kz, kA, cI, cJ, kB, cK, kC, kD, kE, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, kF, kG, kH, kI, kJ, kK, kL, kM, cT int64
	var kN, kO, kP, kQ, kR, kS, kT, v, kU, kV, kW, kX, kY, kZ, cU, q int64
	var cV, cW, k0, cX, k1, k2, k3, cY, cZ, c0, c1, c2, c3, c4, c5, k4 int64
	var k5, k6, k7, k8, k9, la, lb, c6, lc, ld, le, lf, lg int64
	var c7, y, f, lh, li, av, lj, lk, c8, c9, da, db, ll, dc, dd, lm float64
	var de, df, dg, dh, ln, di, dj, dk, dl, dm, dn, lo, do, dp, dq, lp float64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, lq, dD, lr, dE float64
	var dF, ls, lt, lu float64
	_ = dR
	dG = m.G0
	a = dG - 6272
	m.G0 = a
	if 33030144 <= uint32(a+4208) {
		goto n
	}
	dH = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dH-(a+4208)) < 131073 {
		goto n
	}
	Fn8678(m, a+4208)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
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
	dJ = *(*int32)(unsafe.Add(b, _consts[22]))
	if dJ != 0 {
		c7 = float64(87744)
		goto V
	}
	dK = Fn9340(m)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	c7 = base.F64_convert_i32_u(dK)
V:
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = c7
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = a1
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = a1
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	f5 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = g
	Fn9128(m, a+4192, a+2992, a+2976, a+2960, a+2944)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = a2
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = r
	a3 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = r
	a4 = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = r
	Fn9121(m, a+4176, a+2928, a+2912, a+2896)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = a5
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = s
	a6 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = s
	a7 = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = s
	Fn9121(m, a+4160, a+2880, a+2864, a+2848)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = a8
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = t
	a9 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = t
	ba = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = t
	Fn8869(m, a+4144, a+2832, a+2816, a+2800)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aw = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	ax = Fn10106(m, aw, 2)
	b = m.M
	z = d + ax
	*(*int32)(unsafe.Add(b, uint32(z))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = base.F64_convert_i32_u(ax)
	dQ = *(*int32)(unsafe.Add(b, _consts[23]))
	e = d + l2
	ay = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	y = base.F64_convert_i32_u(l2)
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	A = base.I32_wrap_i64(aq)
	dR = base.B2i32(A != 72)
	f = float64(0)
W:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = f
	if A != 72 {
		goto X
	}
	lh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	dS = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(lh))))
	ar = 1
	av = base.F64_convert_i32_u(dS)
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = av
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	if f9 != 1 {
		goto o
	}
	if ar != 1 {
		goto o
	}
	lj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if base.F64_lt(lj, av) != 0 {
		goto p
	}
Z:
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ke
	ls = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	w = d + base.I32_trunc_sat_f64_u(ls)
	fj = *(*int32)(unsafe.Add(b, uint32(w)+20))
	aH = *(*int32)(unsafe.Add(b, uint32(w)))
	Y = aH
	Z = fj
	aa = aH
aa:
	if Y != aa {
		goto ab
	}
	D = Z
	ab = Y
ac:
	aI = d + ab
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)))
	if aJ <= D {
		goto ad
	}
	fn = *(*int32)(unsafe.Add(b, uint32(aI)+4))
	aK = D << 3
	fo = *(*int32)(unsafe.Add(b, uint32(w)+4))
	fp = *(*int32)(unsafe.Add(b, uint32(d+fo)+4))
	ac = d + (fn + aK)
	ad = d + (fp + aK)
	ae = D
ae:
	n = *(*int64)(unsafe.Add(b, uint32(ac)))
	if n != -1 {
		goto af
	}
	aL = 8
	aM = ae + 1
	if aJ != aM {
		ac = ac + aL
		ad = ad + aL
		ae = aM
		goto ae
	}
ad:
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = kj
	lt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	x = d + base.I32_trunc_sat_f64_u(lt)
	fq = *(*int32)(unsafe.Add(b, uint32(x)+20))
	fr = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	aN = *(*int32)(unsafe.Add(b, uint32(x)))
	af = aN
	ag = aN
	ah = fq
ag:
	if af != ag {
		goto ah
	}
	ai = af
	E = ah
ai:
	aO = d + ai
	aP = *(*int32)(unsafe.Add(b, uint32(aO)))
	if aP <= E {
		goto aj
	}
	fv = *(*int32)(unsafe.Add(b, uint32(aO)+4))
	aQ = E << 3
	fw = *(*int32)(unsafe.Add(b, uint32(x)+4))
	fx = *(*int32)(unsafe.Add(b, uint32(d+fw)+4))
	aj = d + (fv + aQ)
	ak = d + (fx + aQ)
	al = E
ak:
	o = *(*int64)(unsafe.Add(b, uint32(aj)))
	if o != -1 {
		goto al
	}
	aR = 8
	aS = al + 1
	if aP != aS {
		aj = aj + aR
		ak = ak + aR
		al = aS
		goto ak
	}
aj:
	fy = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if fy == 0 {
		goto am
	}
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = kq
	Fn10004(m, l0, a+2320, a+2304)
	b = m.M
e:
	m.G0 = a + 6272
	return
a:
	return
X:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = f7
	Fn9872(m, a+6256, a+2784)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	li = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	ar = f8
	av = li
	goto Y
p:
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = f
	if A != 72 {
		goto an
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto q
	}
	i = base.I32_trunc_sat_f64_u(f)
ao:
	if 2147483646 < uint32(i) {
		goto r
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto r
	}
	lk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	aA = base.I32_trunc_sat_f64_u(lk)
	V = d + aA
	dW = *(*int32)(unsafe.Add(b, uint32(V)))
	if uint32(dW) <= uint32(i) {
		goto f
	}
	dX = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if uint32(dX) <= uint32(i) {
		goto f
	}
	dY = *(*int32)(unsafe.Add(b, uint32(V)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+dY+i<<3)))
	if l == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(l) {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = l
g:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bc
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = gv
	if base.I32_wrap_i64(bc) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(aA)
	bd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bd
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gw
	Fn9424(m, a+4048, a+2192, i)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
aq:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = gy
h:
	as = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = as
	gz = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = gz
	if 1 < uint64(as+-1) {
		goto ar
	}
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	c9 = float64(0)
	if base.F64_gt(c8, c9)|base.F64_lt(c8, c9) == 1 {
		goto s
	}
b:
	f = base.F64_add(f, float64(1))
	goto W
o:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gd
	dU = Fn10149(m, a+2768, a+2752)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != -1 {
		goto Z
	}
	goto p
f:
	bb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bb
	goto g
an:
	if A&-129 != 67 {
		goto as
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gl
	Fn9060(m, a+6256, a+2256, a+2240)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = gn
	goto h
q:
	if base.F64_gt(f, float64(0)) != 0 {
		goto at
	}
	az = 0
au:
	i = az
	goto ao
at:
	az = -1
	goto au
r:
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gh
	Fn9878(m, a+4064, a+2224, a+2208)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto h
ap:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
as:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = gs
	Fn9878(m, a+6256, a+2288, a+2272)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = gu
	goto h
s:
	d4 = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if d4 == 0 {
		goto av
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bf
	bg = 4686342033319657472
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bh
	Fn9303(m, a+6256, a+2160, a+2144, -24988550)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bi
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = gF
	Fn9870(m, a+4080, a+2128, a+2112, a+2096)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
aw:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	if 1 < uint64(bk+-1) {
		goto ax
	}
	da = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) != 1 {
		goto i
	}
	goto b
ar:
	if as == 0 {
		goto b
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gB
	d3 = Fn10003(m, a+2176)
	b = m.M
	if d3 == 0 {
		goto b
	}
	goto s
av:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = O
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = O
	Fn8730(m, a+6256, a+2080, a+2064, a+2048)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = gL
	goto aw
i:
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = y
	bl = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	ll = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = ll
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bl
	gO = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = gO
	Fn10157(m, a+6256, a+2016, 107624, 2899824)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bn
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bm
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = gQ
	Fn9870(m, a+3584, a+2000, a+1984, a+1968)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if 1 < uint64(bo+-1) {
		goto ay
	}
	dc = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = y
	bp = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	lm = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = lm
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bp
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = g1
	Fn10157(m, a+6256, a+1888, 107728, 2899896)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = br
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bq
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = g3
	Fn9870(m, a+3552, a+1872, a+1856, a+1840)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if 1 < uint64(bs+-1) {
		goto az
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = y
	by = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	ln = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = ln
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = by
	hu = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = hu
	Fn10157(m, a+6256, a+1600, 110624, 2900112)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bA
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bz
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = hw
	Fn9870(m, a+3488, a+1584, a+1568, a+1552)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if 1 < uint64(bB+-1) {
		goto aA
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+3488))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = y
	bX = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	lp = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = lp
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = 4683528108186271744
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bX
	io = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = io
	Fn10157(m, a+6256, a+1072, 110576, 2900544)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bZ
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bY
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = iq
	Fn9870(m, a+3360, a+1056, a+1040, a+1024)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	if 1 < uint64(b0+-1) {
		goto aB
	}
	dr = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto z
	}
c:
	ff = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if ff == 0 {
		goto aC
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = cz
	cA = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = cA
	cB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cB
	Fn9303(m, a+6256, a+112, a+96, -378767545)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cC
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = j3
	Fn9870(m, a+6256, a+80, a+64, a+48)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = j5
	goto b
ax:
	if bk == 0 {
		goto i
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = gN
	d8 = Fn10003(m, a+2032)
	b = m.M
	if d8 != 0 {
		goto b
	}
	goto i
t:
	W = 0
	X = Fn10106(m, W, 2)
	b = m.M
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = gU
	Fn10109(m, X, W, a+1936)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+X))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(X)
	ec = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if ec == W {
		goto aD
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = gY
	Fn10004(m, l0, a+1920, a+1904)
	b = m.M
	goto e
ay:
	if bo == 0 {
		goto u
	}
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = gS
	eb = Fn10003(m, a+1952)
	b = m.M
	if eb == 0 {
		goto u
	}
	goto t
aD:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = g0
	goto e
v:
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = g7
	Fn8778(m, a+3520, a+1808)
	b = m.M
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if 1 < uint64(bt+-1) {
		goto aE
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+3520))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto A
	}
B:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = hl
	Fn10157(m, a+4016, a+1664, 97528, 2900040)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = hr
	Fn8759(m, a+6256, a+1648, a+1632, a+1616)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ht
	goto b
az:
	if bs == 0 {
		goto w
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = g5
	ef = Fn10003(m, a+1824)
	b = m.M
	if ef == 0 {
		goto w
	}
	goto v
A:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bv
	bw = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bx
	Fn9303(m, a+4000, a+1776, a+1760, 1512546099)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = hb
	Fn10157(m, a+3984, a+1744, 97528, 2899968)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = hj
	Fn9876(m, a+4032, a+1728, a+1712, a+1696, a+1680)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto b
aE:
	if bt == 0 {
		goto B
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = g9
	eg = Fn10003(m, a+1792)
	b = m.M
	if eg == 0 {
		goto B
	}
	goto A
x:
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = hA
	Fn8778(m, a+3456, a+1520)
	b = m.M
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if 1 < uint64(bC+-1) {
		goto aF
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto C
	}
D:
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = hO
	Fn10157(m, a+6256, a+1392, 128816, 2900256)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bK
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bJ
	Fn8803(m, a+6256, a+1376, a+1360)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = hS
aG:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	if 1 < uint64(bL+-1) {
		goto aH
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		goto j
	}
	goto b
aA:
	if bB == 0 {
		goto y
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = hy
	eo = Fn10003(m, a+1536)
	b = m.M
	if eo == 0 {
		goto y
	}
	goto x
C:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bE
	bF = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bG
	Fn9303(m, a+6256, a+1488, a+1472, -1535856657)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = hG
	Fn10157(m, a+6256, a+1456, 128816, 2900184)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bI
	hH = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = hK
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bH
	Fn9870(m, a+6256, a+1440, a+1424, a+1408)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = hM
	goto aG
aF:
	if bC == 0 {
		goto D
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = hC
	ep = Fn10003(m, a+1504)
	b = m.M
	if ep == 0 {
		goto D
	}
	goto C
j:
	if aq == 0 {
		goto E
	}
	if aq != 7 {
		goto aI
	}
	lo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if base.I32_trunc_sat_f64_u(lo) == 0 {
		goto E
	}
aI:
	aB = 0
	aC = Fn10106(m, aB, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aC))) = aB
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = hW
	Fn10157(m, a+6256, a+1328, 128816, 2900328)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	do = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = do
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bN
	bO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bM
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = hX
	Fn9212(m, a+6256, a+1312, a+1296)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = do
	bP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bP
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = h0
	Fn9899(m, a+6256, a+1280, a+1264)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = h2
	Fn8778(m, a+3392, a+1248)
	b = m.M
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	if 1 < uint64(bQ+-1) {
		goto aJ
	}
	dp = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		goto F
	}
G:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ij
	Fn10157(m, a+6256, a+1120, 128816, 2900472)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bW
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = il
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bV
	Fn8871(m, a+6256, a+1104, a+1088)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = in
	goto b
aH:
	if bL == 0 {
		goto j
	}
	hT = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hU
	ev = Fn10003(m, a+1344)
	b = m.M
	if ev != 0 {
		goto b
	}
	goto j
E:
	Fn10017(m, 42, 97192)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bS
	bT = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bT
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bU
	Fn9303(m, a+6256, a+1216, a+1200, -130334799)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = h8
	Fn10157(m, a+3968, a+1184, 128816, 2900400)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ie
	Fn9870(m, a+6256, a+1168, a+1152, a+1136)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ih
	goto b
aJ:
	if bQ == 0 {
		goto G
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = h4
	ez = Fn10003(m, a+1232)
	b = m.M
	if ez == 0 {
		goto G
	}
	goto F
z:
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = iw
	Fn9290(m, a+6256, a+992, a+976)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = at
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ix
	if 1 < uint64(at+-1) {
		goto aK
	}
	dt = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) != 1 {
		goto c
	}
aL:
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = iD
	Fn9290(m, a+6256, a+944, a+928)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = b1
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = iF
	Fn10157(m, a+6256, a+912, 171392, 2901048)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = iH
	eN = *(*int32)(unsafe.Add(b, uint32(a)+3912))
	if eN == 6 {
		goto aM
	}
	eO = Fn10113(m, dQ+1082, l2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3904)) = base.F64_convert_i32_u(eO)
aM:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = h
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = iJ
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h
	iK = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = iL
	Fn5070(m, a+3920, a+896, l2, a+880, a+864, a+848)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = iN
	Fn8778(m, a+3296, a+832)
	b = m.M
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	if 1 < uint64(b3+-1) {
		goto aN
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto H
	}
I:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = iZ
	Fn8758(m, a+6256, a+720, a+704)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = i1
aO:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	if 1 < uint64(ca+-1) {
		goto aP
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto J
	}
K:
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = jH
	Fn8778(m, a+3184, a+288)
	b = m.M
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if 1 < uint64(cr+-1) {
		goto aQ
	}
	dE = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto L
	}
M:
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = jX
	Fn8759(m, a+6256, a+160, a+144, a+128)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = jZ
	goto b
aB:
	if b0 == 0 {
		goto c
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = is
	eI = Fn10003(m, a+1008)
	b = m.M
	if eI == 0 {
		goto c
	}
	goto z
aK:
	if at == 0 {
		goto c
	}
	iy = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = iz
	eK = Fn10003(m, a+960)
	b = m.M
	if eK == 0 {
		goto c
	}
	goto aL
H:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = b5
	b6 = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = b7
	Fn9303(m, a+6256, a+800, a+784, -1535856657)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = b8
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = iT
	Fn9870(m, a+6256, a+768, a+752, a+736)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = iV
	goto aO
aN:
	if b3 == 0 {
		goto I
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = iP
	eQ = Fn10003(m, a+816)
	b = m.M
	if eQ == 0 {
		goto I
	}
	goto H
J:
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = i5
	Fn8778(m, a+3264, a+672)
	b = m.M
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if 1 < uint64(cb+-1) {
		goto aR
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		goto N
	}
O:
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = jh
	Fn8757(m, a+6256, a+560, a+544)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = jj
aS:
	jk = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jn
	Fn9290(m, a+6256, a+528, a+512)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = T
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = T
	if 1 < uint64(T+-1) {
		goto aT
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+4016))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto P
	}
	goto b
aP:
	if ca == 0 {
		goto K
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = i3
	eU = Fn10003(m, a+688)
	b = m.M
	if eU == 0 {
		goto K
	}
	goto J
N:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = cd
	ce = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ce
	cf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cf
	Fn9303(m, a+6256, a+640, a+624, -1892672149)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cg
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = jb
	Fn9870(m, a+6256, a+608, a+592, a+576)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = jd
	goto aS
aR:
	if cb == 0 {
		goto O
	}
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = i7
	eV = Fn10003(m, a+656)
	b = m.M
	if eV == 0 {
		goto O
	}
	goto N
P:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jr
	Fn10157(m, a+6256, a+480, 135176, 2901120)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = au
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = js
	if au == 0 {
		goto Q
	}
	if au != 7 {
		goto aU
	}
	lq = *(*float64)(unsafe.Add(b, uint32(a)+4016))
	if base.I32_trunc_sat_f64_u(lq) == 0 {
		goto Q
	}
aU:
	aD = 0
	aE = Fn10106(m, aD, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aE))) = aD
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ju
	Fn10157(m, a+6256, a+464, 135176, 2901192)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dD = base.F64_convert_i32_u(aE)
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = dD
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ck
	cl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cj
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = jv
	Fn9212(m, a+6256, a+448, a+432)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = dD
	cm = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cm
	jw = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = jy
	Fn9899(m, a+6256, a+416, a+400)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = y
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = co
	jz = int64(*(*uint8)(unsafe.Add(b, uint32(e)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = jz
	lr = *(*float64)(unsafe.Add(b, uint32(e)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = lr
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cn
	Fn10157(m, a+6256, a+384, 135176, 2901264)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = cq
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = U
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = jB
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cp
	Fn9870(m, a+3872, a+368, a+352, a+336)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(b, uint32(a)+4024))
	if e7 == 0 {
		goto aV
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = jF
	Fn9166(m, a+6256, a+320, 135176, a+304, 2901336, 1)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
aT:
	if T == 0 {
		goto b
	}
	jo = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jp
	e0 = Fn10003(m, a+496)
	b = m.M
	if e0 == 0 {
		goto b
	}
	goto P
aV:
	Fn10017(m, 42, 96824)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 97192)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ct
	cu = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = cu
	cv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cv
	Fn9303(m, a+6256, a+256, a+240, 1512546099)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cw
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jP
	Fn9876(m, a+6256, a+224, a+208, a+192, a+176)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = jR
	goto b
aQ:
	if cr == 0 {
		goto M
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = jJ
	fb = Fn10003(m, a+272)
	b = m.M
	if fb == 0 {
		goto M
	}
	goto L
aC:
	B = Fn10049(m, ay, 72)
	b = m.M
	C = d + B
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	aF = 16
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = B + aF
	aG = 0
	*(*int32)(unsafe.Add(b, uint32(C))) = aG
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j7
	Fn10109(m, B, aG, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(B)
	cE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cE
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a))) = ka
	Fn9301(m, a+6256, a+aF, a)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = kc
	goto b
ab:
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = base.F64_convert_i32_s(aa)
	cF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cF
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = kg
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = cF
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = kh
	fk = Fn8894(m, a+2736, a+2720, Z)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(b, uint32(w)))
	D = fk
	ab = fm
	goto ac
af:
	if 18444492273895866367 < uint64(n) {
		goto aW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = n
R:
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = kT
	v = *(*int64)(unsafe.Add(b, uint32(ad)))
	if 18444492273895866367 < uint64(v) {
		goto aX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = v
S:
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = kV
	fO = 2
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(aX<<1)+uint32(_consts[27]))))
	ao = aX * 12
	J = *(*int32)(unsafe.Add(b, uint32(ao)+uint32(_consts[28])))
	fP = *(*int32)(unsafe.Add(b, uint32(ao)+uint32(_consts[29])))
	if uint32(fP) <= uint32(J) {
		goto aY
	}
	*(*int32)(unsafe.Add(b, uint32(ao)+uint32(_consts[28]))) = J + aY
	fQ = *(*int32)(unsafe.Add(b, _consts[30]))
	fR = 72
	*(*uint8)(unsafe.Add(b, uint32(fQ+int32(uint32(J)>>4)))) = uint8(fR)
	k = J
aZ:
	aZ = 0
	fT = *(*int32)(unsafe.Add(b, _consts[1]))
	K = fT + k
	*(*int32)(unsafe.Add(b, uint32(K)+12)) = aZ
	*(*int32)(unsafe.Add(b, uint32(K)+8)) = fO
	*(*int32)(unsafe.Add(b, uint32(K)+4)) = k + 16
	*(*int32)(unsafe.Add(b, uint32(K))) = aZ
	kW = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = kX
	Fn10109(m, k, 0, a+2704)
	b = m.M
	kY = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = kZ
	Fn10109(m, k, 1, a+2688)
	b = m.M
	cU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cU
	ap = d + k
	fU = *(*int32)(unsafe.Add(b, uint32(ap)))
	if uint32(fU) < 2 {
		goto k
	}
	fV = *(*int32)(unsafe.Add(b, uint32(ap)+8))
	if uint32(fV) <= 1 {
		goto k
	}
	fW = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fW)+8))
	if q == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(q) {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = q
l:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cW
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = k0
	if base.I32_wrap_i64(cW) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_u(k)
	cX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = cX
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = k1
	Fn9424(m, a+6256, a+2672, 1)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = k3
a1:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = cY
	fY = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if fY == 0 {
		goto a2
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = c1
	c2 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c3
	Fn9303(m, a+6256, a+2656, a+2640, -378767545)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c4
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = k7
	Fn9870(m, a+6256, a+2624, a+2608, a+2592)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = k9
a3:
	f2 = *(*int32)(unsafe.Add(b, uint32(w)))
	Y = f2
	Z = ae + 1
	aa = ab
	goto aa
ah:
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_s(ag)
	cG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = cG
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = kl
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = cG
	km = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = km
	fs = Fn8894(m, a+2528, a+2512, ah)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(b, uint32(x)))
	ai = fu
	E = fs
	goto ai
d:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cJ
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = kB
	if base.I32_wrap_i64(cJ) != 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(j)
	cK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cK
	kC = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = kC
	Fn9424(m, a+6256, a+2464, 1)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = kE
a4:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = cL
	lu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	fJ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(lu))+12))
	if fJ == 0 {
		goto a5
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = cO
	cP = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = cP
	cQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = cQ
	Fn9303(m, a+6256, a+2448, a+2432, -378767545)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = cR
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = kI
	Fn9870(m, a+6256, a+2416, a+2400, a+2384)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = kK
a6:
	fN = *(*int32)(unsafe.Add(b, uint32(x)))
	af = fN
	ag = ai
	ah = al + 1
	goto ag
m:
	cI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = cI
	goto d
am:
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = kA
	goto e
al:
	if 18444492273895866367 < uint64(o) {
		goto a7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = o
T:
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = ks
	u = *(*int64)(unsafe.Add(b, uint32(ak)))
	if 18444492273895866367 < uint64(u) {
		goto a8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = u
U:
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = ku
	fz = 2
	aT = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(aT<<1)+uint32(_consts[27]))))
	am = aT * 12
	F = *(*int32)(unsafe.Add(b, uint32(am)+uint32(_consts[28])))
	fA = *(*int32)(unsafe.Add(b, uint32(am)+uint32(_consts[29])))
	if uint32(fA) <= uint32(F) {
		goto a9
	}
	*(*int32)(unsafe.Add(b, uint32(am)+uint32(_consts[28]))) = F + aU
	fB = *(*int32)(unsafe.Add(b, _consts[30]))
	fC = 72
	*(*uint8)(unsafe.Add(b, uint32(fB+int32(uint32(F)>>4)))) = uint8(fC)
	j = F
ba:
	aV = 0
	fE = *(*int32)(unsafe.Add(b, _consts[1]))
	G = fE + j
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = aV
	*(*int32)(unsafe.Add(b, uint32(G)+8)) = fz
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = j + 16
	*(*int32)(unsafe.Add(b, uint32(G))) = aV
	kv = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = kw
	Fn10109(m, j, 0, a+2496)
	b = m.M
	kx = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ky
	Fn10109(m, j, 1, a+2480)
	b = m.M
	cH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cH
	an = d + j
	fF = *(*int32)(unsafe.Add(b, uint32(an)))
	if uint32(fF) < 2 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(fG) <= 1 {
		goto m
	}
	fH = *(*int32)(unsafe.Add(b, uint32(an)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+fH)+8))
	if p == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(p) {
		goto bb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = p
	goto d
a7:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto T
a8:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto U
a9:
	fD = Fn10019(m, aU, 72)
	b = m.M
	j = fD
	goto ba
bb:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
a5:
	H = Fn10049(m, fr, 72)
	b = m.M
	I = d + H
	*(*int64)(unsafe.Add(b, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(I)+4)) = H + 16
	aW = 0
	*(*int32)(unsafe.Add(b, uint32(I))) = aW
	kL = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = kM
	Fn10109(m, H, aW, a+2368)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(I))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(H)
	cT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cT
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = kP
	Fn9301(m, a+6256, a+2352, a+2336)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = kR
	goto a6
aW:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto R
aX:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto S
aY:
	fS = Fn10019(m, aY, 72)
	b = m.M
	k = fS
	goto aZ
k:
	cV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = cV
	goto l
a0:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
a2:
	L = Fn10049(m, ay, 72)
	b = m.M
	N = d + L
	*(*int64)(unsafe.Add(b, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(N)+4)) = L + 16
	a0 = 0
	*(*int32)(unsafe.Add(b, uint32(N))) = a0
	la = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = lb
	Fn10109(m, L, a0, a+2576)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(N))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = base.F64_convert_i32_u(L)
	c6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c6
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = le
	Fn9301(m, a+6256, a+2560, a+2544)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = lg
	goto a3
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var dF, a, dG, dH, dI, dJ, dK, dL, dM, dN, dO, aw, d, ax, z, dP int32
	var e, ay, A, dQ, dR, dS, dT, dU, az, i, aA, U, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, V, W, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, aB, aC, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, aD, aE, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, B, C, aF, aG, fl, w int32
	var fm, aH, X, Y, Z, fn, fo, fp, D, aa, aI, aJ, fq, aK, fr, fs int32
	var ab, ac, ad, aL, aM, x, ft, fu, aN, ae, af, ag, fv, fw, fx, ah int32
	var E, aO, aP, fy, aQ, fz, fA, ai, aj, ak, aR, aS, fB, fC, aT, aU int32
	var al, F, fD, fE, fF, fG, j, aV, fH, G, am, fI, fJ, fK, fL, fM int32
	var fN, fO, H, I, aW, fP, fQ, fR, aX, aY, an, J, fS, fT, fU, fV int32
	var k, aZ, fW, K, ao, fX, fY, fZ, f0, f1, f2, f3, L, N, a0, f4 int32
	var f5 int32
	var c, a1, g, f6, f7, f8, a2, r, a3, a4, a5, s, a6, a7, a8, t int64
	var a9, ba, ap, f9, ga, gb, aq, gc, gd, ge, gf, gg, l, gh, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, bb, bc, gy int64
	var bd, gz, gA, gB, ar, gC, gD, gE, be, bf, bg, bh, bi, bj, gF, gG int64
	var gH, gI, O, gJ, gK, gL, gM, gN, gO, bk, gP, gQ, bl, gR, bm, bn int64
	var P, gS, gT, bo, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, bp, g4 int64
	var bq, br, Q, g5, g6, bs, g7, g8, g9, ha, bt, hb, hc, bu, bv, bw int64
	var bx, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, by, hx, bz, bA, R, hy, hz, bB, hA, hB, hC int64
	var hD, bC, hE, hF, bD, bE, bF, bG, hG, hH, hI, hJ, bH, bI, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, bJ, bK, hS, hT, hU, hV, bL, hW, hX, hY int64
	var hZ, bM, bN, bO, h0, bP, h1, h2, h3, h4, h5, bQ, h6, h7, bR, bS int64
	var bT, bU, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int64
	var bV, bW, in, io, ip, iq, bX, ir, bY, bZ, S, is, it, b0, iu, iv int64
	var iw, ix, iy, iz, h, iA, iB, iC, iD, iE, iF, b1, iG, iH, b2, b3 int64
	var b4, b5, b6, b7, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int64
	var b8, iU, iV, iW, iX, b9, iY, iZ, ca, cb, cc, cd, ce, cf, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, cg, ch, as, jc, jd, je int64
	var jf, jg, at, jh, ji, jj, jk, jl, ci, cj, au, jm, jn, jo, jp, jq int64
	var ck, jr, js, jt, cl, ju, jv, jw, jx, jy, cm, cn, jz, jA, jB, jC int64
	var jD, T, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, co, cp, jO, jP int64
	var cq, jQ, jR, cr, cs, ct, cu, cv, cw, jS, jT, jU, jV, jW, jX, jY int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, cx, cy, cz, cA, cB, cC, j8 int64
	var j9, ka, kb, kc, kd, ke, kf, cD, kg, kh, ki, kj, kk, kl, km, cE int64
	var kn, ko, kp, n, kq, kr, cF, ks, kt, ku, o, kv, kw, kx, ky, kz int64
	var kA, u, kB, kC, kD, kE, kF, kG, cG, p, kH, kI, cH, cI, kJ, cJ int64
	var kK, kL, kM, cK, cL, cM, cN, cO, cP, cQ, cR, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, cS, kV, kW, kX, kY, kZ, k0, k1, v, k2, k3, k4, k5 int64
	var k6, k7, cT, q, cU, cV, k8, cW, k9, la, lb, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, lc, ld, le, lf, lg, lh, li, lj, c5, lk, ll, lm, ln int64
	var lo int64
	var c6, y, f, lp, lq, av, lr, ls, c7, c8, c9, da, lt, db, dc, lu float64
	var dd, de, df, dg, lv, dh, di, dj, dk, dl, dm, lw, dn, do, dp, lx float64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, ly, dC, lz, dD float64
	var dE, lA, lB, lC float64
	_ = dQ
	dF = m.G0
	a = dF - 6320
	m.G0 = a
	if 33030144 <= uint32(a+4256) {
		goto m
	}
	dG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dG-(a+4256)) < 131073 {
		goto m
	}
	Fn8678(m, a+4256)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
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
	dI = *(*int32)(unsafe.Add(b, _consts[22]))
	if dI != 0 {
		c6 = float64(87744)
		goto X
	}
	dJ = Fn9340(m)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	c6 = base.F64_convert_i32_u(dJ)
X:
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = c6
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = a1
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = a1
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	f8 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = g
	Fn9128(m, a+4240, a+3008, a+2992, a+2976, a+2960)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	a2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = a2
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = r
	a3 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = r
	a4 = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = r
	Fn9121(m, a+4224, a+2944, a+2928, a+2912)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = a5
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = s
	a6 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = s
	a7 = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = s
	Fn9121(m, a+4208, a+2896, a+2880, a+2864)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = a8
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = t
	a9 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = t
	ba = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = t
	Fn8869(m, a+4192, a+2848, a+2832, a+2816)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aw = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	ax = Fn10106(m, aw, 2)
	b = m.M
	z = d + ax
	*(*int32)(unsafe.Add(b, uint32(z))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = base.F64_convert_i32_u(ax)
	dP = *(*int32)(unsafe.Add(b, _consts[23]))
	e = d + l2
	ay = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	y = base.F64_convert_i32_u(l2)
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	A = base.I32_wrap_i64(ap)
	dQ = base.B2i32(A != 72)
	f = float64(0)
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = f
	if A != 72 {
		goto Z
	}
	lp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	dR = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(lp))))
	aq = 1
	av = base.F64_convert_i32_u(dR)
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = aq
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = av
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	if gc != 1 {
		goto n
	}
	if aq != 1 {
		goto n
	}
	lr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if base.F64_lt(lr, av) != 0 {
		goto o
	}
ab:
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = km
	lA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	w = d + base.I32_trunc_sat_f64_u(lA)
	fm = *(*int32)(unsafe.Add(b, uint32(w)+20))
	aH = *(*int32)(unsafe.Add(b, uint32(w)))
	X = aH
	Y = fm
	Z = aH
ac:
	if X != Z {
		goto ad
	}
	D = Y
	aa = X
ae:
	aI = d + aa
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)))
	if aJ <= D {
		goto af
	}
	fq = *(*int32)(unsafe.Add(b, uint32(aI)+4))
	aK = D << 3
	fr = *(*int32)(unsafe.Add(b, uint32(w)+4))
	fs = *(*int32)(unsafe.Add(b, uint32(d+fr)+4))
	ab = d + (fq + aK)
	ac = d + (fs + aK)
	ad = D
ag:
	n = *(*int64)(unsafe.Add(b, uint32(ab)))
	if n != -1 {
		goto ah
	}
	aL = 8
	aM = ad + 1
	if aJ != aM {
		ab = ab + aL
		ac = ac + aL
		ad = aM
		goto ag
	}
af:
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = kr
	lB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	x = d + base.I32_trunc_sat_f64_u(lB)
	ft = *(*int32)(unsafe.Add(b, uint32(x)+20))
	fu = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	aN = *(*int32)(unsafe.Add(b, uint32(x)))
	ae = aN
	af = aN
	ag = ft
ai:
	if ae != af {
		goto aj
	}
	ah = ae
	E = ag
ak:
	aO = d + ah
	aP = *(*int32)(unsafe.Add(b, uint32(aO)))
	if aP <= E {
		goto al
	}
	fy = *(*int32)(unsafe.Add(b, uint32(aO)+4))
	aQ = E << 3
	fz = *(*int32)(unsafe.Add(b, uint32(x)+4))
	fA = *(*int32)(unsafe.Add(b, uint32(d+fz)+4))
	ai = d + (fy + aQ)
	aj = d + (fA + aQ)
	ak = E
am:
	o = *(*int64)(unsafe.Add(b, uint32(ai)))
	if o != -1 {
		goto an
	}
	aR = 8
	aS = ak + 1
	if aP != aS {
		ai = ai + aR
		aj = aj + aR
		ak = aS
		goto am
	}
al:
	fB = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if fB == 0 {
		goto ao
	}
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ky
	Fn10004(m, l0, a+2336, a+2320)
	b = m.M
d:
	m.G0 = a + 6320
	return
a:
	return
Z:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ga
	Fn9872(m, a+6304, a+2800)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	lq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	aq = gb
	av = lq
	goto aa
o:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = f
	if A != 72 {
		goto ap
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	i = base.I32_trunc_sat_f64_u(f)
aq:
	if 2147483646 < uint32(i) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto q
	}
	ls = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	aA = base.I32_trunc_sat_f64_u(ls)
	U = d + aA
	dV = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(dV) <= uint32(i) {
		goto e
	}
	dW = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(dW) <= uint32(i) {
		goto e
	}
	dX = *(*int32)(unsafe.Add(b, uint32(U)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+dX+i<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = l
f:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bc
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = gy
	if base.I32_wrap_i64(bc) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(aA)
	bd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bd
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gz
	Fn9424(m, a+4096, a+2208, i)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
as:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = gB
g:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ar
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = gC
	if 1 < uint64(ar+-1) {
		goto at
	}
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto r
	}
b:
	f = base.F64_add(f, float64(1))
	goto Y
n:
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = gg
	dT = Fn10149(m, a+2784, a+2768)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != -1 {
		goto ab
	}
	goto o
e:
	bb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = bb
	goto f
ap:
	if A&-129 != 67 {
		goto au
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gp
	Fn9060(m, a+6304, a+2272, a+2256)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = gr
	goto g
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto av
	}
	az = 0
aw:
	i = az
	goto aq
av:
	az = -1
	goto aw
q:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = gk
	Fn9878(m, a+4112, a+2240, a+2224)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto g
ar:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
au:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = gv
	Fn9878(m, a+6304, a+2304, a+2288)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = gx
	goto g
r:
	d3 = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if d3 == 0 {
		goto ax
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bf
	bg = 4686342033319657472
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bh
	Fn9303(m, a+6304, a+2176, a+2160, -24988550)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bi
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = gI
	Fn9870(m, a+4128, a+2144, a+2128, a+2112)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
ay:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if 1 < uint64(bk+-1) {
		goto az
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto h
	}
	goto b
at:
	if ar == 0 {
		goto b
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gE
	d2 = Fn10003(m, a+2192)
	b = m.M
	if d2 == 0 {
		goto b
	}
	goto r
ax:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = O
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = O
	Fn8730(m, a+6304, a+2096, a+2080, a+2064)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = gO
	goto ay
h:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = y
	bl = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	lt = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = lt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bl
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = gR
	Fn10157(m, a+6304, a+2032, 97568, 2897520)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bn
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bm
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = gT
	Fn9870(m, a+3600, a+2016, a+2000, a+1984)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if 1 < uint64(bo+-1) {
		goto aA
	}
	db = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) == 1 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = y
	bp = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	lu = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = lu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bp
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = g4
	Fn10157(m, a+6304, a+1904, 103712, 2897592)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = br
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bq
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = g6
	Fn9870(m, a+3568, a+1888, a+1872, a+1856)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if 1 < uint64(bs+-1) {
		goto aB
	}
	dd = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = y
	by = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	lv = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = lv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = by
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = hx
	Fn10157(m, a+6304, a+1616, 111216, 2897808)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bA
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bz
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = hz
	Fn9870(m, a+3504, a+1600, a+1584, a+1568)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if 1 < uint64(bB+-1) {
		goto aC
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = y
	bX = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	lx = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = lx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bX
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ir
	Fn10157(m, a+6304, a+1088, 104144, 2898240)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bZ
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bY
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = it
	Fn9870(m, a+3376, a+1072, a+1056, a+1040)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	if 1 < uint64(b0+-1) {
		goto aD
	}
	dq = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto y
	}
z:
	fi = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if fi == 0 {
		goto aE
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cy
	cz = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = cz
	cA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cA
	Fn9303(m, a+6304, a+112, a+96, -378767545)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cB
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = kb
	Fn9870(m, a+6304, a+80, a+64, a+48)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = kd
	goto b
az:
	if bk == 0 {
		goto h
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = gQ
	d7 = Fn10003(m, a+2048)
	b = m.M
	if d7 != 0 {
		goto b
	}
	goto h
s:
	V = 0
	W = Fn10106(m, V, 2)
	b = m.M
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = gX
	Fn10109(m, W, V, a+1952)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+W))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(W)
	eb = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if eb == V {
		goto aF
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = g1
	Fn10004(m, l0, a+1936, a+1920)
	b = m.M
	goto d
aA:
	if bo == 0 {
		goto t
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gV
	ea = Fn10003(m, a+1968)
	b = m.M
	if ea == 0 {
		goto t
	}
	goto s
aF:
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(l0))) = g3
	goto d
u:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ha
	Fn8778(m, a+3536, a+1824)
	b = m.M
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if 1 < uint64(bt+-1) {
		goto aG
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto A
	}
B:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ho
	Fn10157(m, a+4064, a+1680, 97528, 2897736)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = hu
	Fn8759(m, a+6304, a+1664, a+1648, a+1632)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = hw
	goto b
aB:
	if bs == 0 {
		goto v
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = g8
	ee = Fn10003(m, a+1840)
	b = m.M
	if ee == 0 {
		goto v
	}
	goto u
A:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bv
	bw = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bx
	Fn9303(m, a+4048, a+1792, a+1776, 1512546099)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = he
	Fn10157(m, a+4032, a+1760, 97528, 2897664)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = hm
	Fn9876(m, a+4080, a+1744, a+1728, a+1712, a+1696)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
aG:
	if bt == 0 {
		goto B
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = hc
	ef = Fn10003(m, a+1808)
	b = m.M
	if ef == 0 {
		goto B
	}
	goto A
w:
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = hD
	Fn8778(m, a+3472, a+1536)
	b = m.M
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if 1 < uint64(bC+-1) {
		goto aH
	}
	dj = *(*float64)(unsafe.Add(b, uint32(a)+3472))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto C
	}
D:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = hR
	Fn10157(m, a+6304, a+1408, 128816, 2897952)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bK
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = hT
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bJ
	Fn8803(m, a+6304, a+1392, a+1376)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = hV
aI:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	if 1 < uint64(bL+-1) {
		goto aJ
	}
	dl = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) != 1 {
		goto i
	}
	goto b
aC:
	if bB == 0 {
		goto x
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = hB
	en = Fn10003(m, a+1552)
	b = m.M
	if en == 0 {
		goto x
	}
	goto w
C:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bE
	bF = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bG
	Fn9303(m, a+6304, a+1504, a+1488, -1535856657)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = hJ
	Fn10157(m, a+6304, a+1472, 128816, 2897880)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = bI
	hK = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = hN
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bH
	Fn9870(m, a+6304, a+1456, a+1440, a+1424)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = hP
	goto aI
aH:
	if bC == 0 {
		goto D
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = hF
	eo = Fn10003(m, a+1520)
	b = m.M
	if eo == 0 {
		goto D
	}
	goto C
i:
	if ap == 0 {
		goto E
	}
	if ap != 7 {
		goto aK
	}
	lw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(lw) == 0 {
		goto E
	}
aK:
	aB = 0
	aC = Fn10106(m, aB, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aC))) = aB
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hZ
	Fn10157(m, a+6304, a+1344, 128816, 2898024)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	dn = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = dn
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bN
	bO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bM
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = h0
	Fn9212(m, a+6304, a+1328, a+1312)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = dn
	bP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bP
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = h3
	Fn9899(m, a+6304, a+1296, a+1280)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = h5
	Fn8778(m, a+3408, a+1264)
	b = m.M
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	if 1 < uint64(bQ+-1) {
		goto aL
	}
	do = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) == 1 {
		goto F
	}
G:
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = im
	Fn10157(m, a+6304, a+1136, 128816, 2898168)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bW
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = io
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bV
	Fn8871(m, a+6304, a+1120, a+1104)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = iq
	goto b
aJ:
	if bL == 0 {
		goto i
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = hX
	eu = Fn10003(m, a+1360)
	b = m.M
	if eu != 0 {
		goto b
	}
	goto i
E:
	Fn10017(m, 42, 97192)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bS
	bT = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bT
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bU
	Fn9303(m, a+6304, a+1232, a+1216, -130334799)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ib
	Fn10157(m, a+4016, a+1200, 128816, 2898096)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ii
	Fn9870(m, a+6304, a+1184, a+1168, a+1152)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = ik
	goto b
aL:
	if bQ == 0 {
		goto G
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = h7
	ey = Fn10003(m, a+1248)
	b = m.M
	if ey == 0 {
		goto G
	}
	goto F
y:
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ix
	Fn10157(m, a+6304, a+1008, 111736, 2898672)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = iz
	eJ = *(*int32)(unsafe.Add(b, uint32(a)+3992))
	if eJ == 6 {
		goto aM
	}
	eK = Fn10113(m, dP+1077, l2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(eK)
aM:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = h
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = h
	iC = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = iD
	Fn5456(m, a+4000, a+992, l2, a+976, a+960, a+944)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = iF
	Fn8778(m, a+3312, a+928)
	b = m.M
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	if 1 < uint64(b1+-1) {
		goto aN
	}
	ds = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto H
	}
I:
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = iR
	Fn8758(m, a+6304, a+816, a+800)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = iT
aO:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	if 1 < uint64(b8+-1) {
		goto aP
	}
	du = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) == 1 {
		goto J
	}
K:
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = jP
	Fn8778(m, a+3200, a+288)
	b = m.M
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if 1 < uint64(cq+-1) {
		goto aQ
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	dE = float64(0)
	if base.F64_gt(dD, dE)|base.F64_lt(dD, dE) == 1 {
		goto L
	}
M:
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j5
	Fn8759(m, a+6304, a+160, a+144, a+128)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = j7
	goto b
aD:
	if b0 == 0 {
		goto z
	}
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = iv
	eH = Fn10003(m, a+1024)
	b = m.M
	if eH == 0 {
		goto z
	}
	goto y
H:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = b3
	b4 = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = b5
	Fn9303(m, a+6304, a+896, a+880, -1535856657)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = b6
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = iL
	Fn9870(m, a+6304, a+864, a+848, a+832)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = iN
	goto aO
aN:
	if b1 == 0 {
		goto I
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = iH
	eM = Fn10003(m, a+912)
	b = m.M
	if eM == 0 {
		goto I
	}
	goto H
J:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = iX
	Fn8778(m, a+3280, a+768)
	b = m.M
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	if 1 < uint64(b9+-1) {
		goto aR
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) == 1 {
		goto N
	}
O:
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = i9
	Fn8757(m, a+6304, a+656, a+640)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = jb
aS:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cg
	Fn10157(m, a+6304, a+624, 127936, 2898744)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = as
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = jc
	if 1 < uint64(as+-1) {
		goto aT
	}
	dy = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) == 1 {
		goto P
	}
Q:
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = jN
	Fn10157(m, a+6304, a+304, 127936, 2899464)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = co
	goto b
aP:
	if b8 == 0 {
		goto K
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = iV
	eQ = Fn10003(m, a+784)
	b = m.M
	if eQ == 0 {
		goto K
	}
	goto J
N:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cb
	cc = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = cc
	cd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cd
	Fn9303(m, a+6304, a+736, a+720, -1892672149)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ce
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i3
	Fn9870(m, a+6304, a+704, a+688, a+672)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = i5
	goto aS
aR:
	if b9 == 0 {
		goto O
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = iZ
	eR = Fn10003(m, a+752)
	b = m.M
	if eR == 0 {
		goto O
	}
	goto N
P:
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = jg
	Fn10157(m, a+6304, a+592, 127936, 2898816)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = at
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = jh
	if 1 < uint64(at+-1) {
		goto aU
	}
	dA = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) == 1 {
		goto R
	}
	goto b
aT:
	if as == 0 {
		goto Q
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = je
	eW = Fn10003(m, a+608)
	b = m.M
	if eW == 0 {
		goto Q
	}
	goto P
R:
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = jl
	Fn10157(m, a+6304, a+560, 127936, 2898888)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ci
	Fn10157(m, a+6304, a+544, 135176, 2898960)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = au
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = jm
	if au == 0 {
		goto S
	}
	if au != 7 {
		goto aV
	}
	ly = *(*float64)(unsafe.Add(b, uint32(a)+4016))
	if base.I32_trunc_sat_f64_u(ly) == 0 {
		goto S
	}
aV:
	aD = 0
	aE = Fn10106(m, aD, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aE))) = aD
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = jo
	Fn10157(m, a+3952, a+528, 127936, 2899032)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jq
	Fn10157(m, a+3936, a+512, 135176, 2899104)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dC = base.F64_convert_i32_u(aE)
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = dC
	ck = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ck
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jt
	Fn9212(m, a+6304, a+496, a+480)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = dC
	cl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cl
	ju = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = jw
	Fn9899(m, a+6304, a+464, a+448)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = jy
	Fn10157(m, a+6304, a+432, 127936, 2899176)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = cn
	jz = int64(*(*uint8)(unsafe.Add(b, uint32(e)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = jz
	lz = *(*float64)(unsafe.Add(b, uint32(e)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = lz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = jB
	Fn10157(m, a+3920, a+416, 127936, 2899248)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = jD
	Fn10157(m, a+3904, a+400, 135176, 2899320)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = T
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = jH
	Fn9870(m, a+3888, a+384, a+368, a+352)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(a)+4024))
	if e9 == 0 {
		goto aW
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = jL
	Fn9166(m, a+6304, a+336, 135176, a+320, 2899392, 1)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto b
aU:
	if at == 0 {
		goto b
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = jj
	eY = Fn10003(m, a+576)
	b = m.M
	if eY == 0 {
		goto b
	}
	goto R
aW:
	Fn10017(m, 42, 96824)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 97192)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cs
	ct = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ct
	cu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cu
	Fn9303(m, a+6304, a+256, a+240, 1512546099)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cv
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jX
	Fn9876(m, a+6304, a+224, a+208, a+192, a+176)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = jZ
	goto b
aQ:
	if cq == 0 {
		goto M
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = jR
	fe = Fn10003(m, a+272)
	b = m.M
	if fe == 0 {
		goto M
	}
	goto L
aE:
	B = Fn10049(m, ay, 72)
	b = m.M
	C = d + B
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	aF = 16
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = B + aF
	aG = 0
	*(*int32)(unsafe.Add(b, uint32(C))) = aG
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = kf
	Fn10109(m, B, aG, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_convert_i32_u(B)
	cD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cD
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a))) = ki
	Fn9301(m, a+6304, a+aF, a)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = kk
	goto b
ad:
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_s(Z)
	cE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cE
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ko
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = cE
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = kp
	fn = Fn8894(m, a+2752, a+2736, Y)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(b, uint32(w)))
	D = fn
	aa = fp
	goto ae
ah:
	if 18444492273895866367 < uint64(n) {
		goto aX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = n
T:
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = k1
	v = *(*int64)(unsafe.Add(b, uint32(ac)))
	if 18444492273895866367 < uint64(v) {
		goto aY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = v
U:
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = k3
	fR = 2
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(aX<<1)+uint32(_consts[27]))))
	an = aX * 12
	J = *(*int32)(unsafe.Add(b, uint32(an)+uint32(_consts[28])))
	fS = *(*int32)(unsafe.Add(b, uint32(an)+uint32(_consts[29])))
	if uint32(fS) <= uint32(J) {
		goto aZ
	}
	*(*int32)(unsafe.Add(b, uint32(an)+uint32(_consts[28]))) = J + aY
	fT = *(*int32)(unsafe.Add(b, _consts[30]))
	fU = 72
	*(*uint8)(unsafe.Add(b, uint32(fT+int32(uint32(J)>>4)))) = uint8(fU)
	k = J
a0:
	aZ = 0
	fW = *(*int32)(unsafe.Add(b, _consts[1]))
	K = fW + k
	*(*int32)(unsafe.Add(b, uint32(K)+12)) = aZ
	*(*int32)(unsafe.Add(b, uint32(K)+8)) = fR
	*(*int32)(unsafe.Add(b, uint32(K)+4)) = k + 16
	*(*int32)(unsafe.Add(b, uint32(K))) = aZ
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = k5
	Fn10109(m, k, 0, a+2720)
	b = m.M
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = k7
	Fn10109(m, k, 1, a+2704)
	b = m.M
	cT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = cT
	ao = d + k
	fX = *(*int32)(unsafe.Add(b, uint32(ao)))
	if uint32(fX) < 2 {
		goto j
	}
	fY = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if uint32(fY) <= 1 {
		goto j
	}
	fZ = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fZ)+8))
	if q == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(q) {
		goto a1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = q
k:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = cV
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = k8
	if base.I32_wrap_i64(cV) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = base.F64_convert_i32_u(k)
	cW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = cW
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = k9
	Fn9424(m, a+6304, a+2688, 1)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = lb
a2:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = cX
	f1 = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if f1 == 0 {
		goto a3
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = c0
	c1 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c2
	Fn9303(m, a+6304, a+2672, a+2656, -378767545)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c3
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = lf
	Fn9870(m, a+6304, a+2640, a+2624, a+2608)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = lh
a4:
	f5 = *(*int32)(unsafe.Add(b, uint32(w)))
	X = f5
	Y = ad + 1
	Z = aa
	goto ac
aj:
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = base.F64_convert_i32_s(af)
	cF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cF
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = kt
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cF
	ku = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ku
	fv = Fn8894(m, a+2544, a+2528, ag)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(b, uint32(x)))
	ah = fx
	E = fv
	goto ak
c:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = cI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = kJ
	if base.I32_wrap_i64(cI) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_u(j)
	cJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = cJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = kK
	Fn9424(m, a+6304, a+2480, 1)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = kM
a5:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = cK
	lC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	fM = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(lC))+12))
	if fM == 0 {
		goto a6
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = cN
	cO = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cO
	cP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cP
	Fn9303(m, a+6304, a+2464, a+2448, -378767545)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = cQ
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = kQ
	Fn9870(m, a+6304, a+2432, a+2416, a+2400)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = kS
a7:
	fQ = *(*int32)(unsafe.Add(b, uint32(x)))
	ae = fQ
	af = ah
	ag = ak + 1
	goto ai
l:
	cH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cH
	goto c
ao:
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = kI
	goto d
an:
	if 18444492273895866367 < uint64(o) {
		goto a8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = o
V:
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = kA
	u = *(*int64)(unsafe.Add(b, uint32(aj)))
	if 18444492273895866367 < uint64(u) {
		goto a9
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = u
W:
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = kC
	fC = 2
	aT = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(aT<<1)+uint32(_consts[27]))))
	al = aT * 12
	F = *(*int32)(unsafe.Add(b, uint32(al)+uint32(_consts[28])))
	fD = *(*int32)(unsafe.Add(b, uint32(al)+uint32(_consts[29])))
	if uint32(fD) <= uint32(F) {
		goto ba
	}
	*(*int32)(unsafe.Add(b, uint32(al)+uint32(_consts[28]))) = F + aU
	fE = *(*int32)(unsafe.Add(b, _consts[30]))
	fF = 72
	*(*uint8)(unsafe.Add(b, uint32(fE+int32(uint32(F)>>4)))) = uint8(fF)
	j = F
bb:
	aV = 0
	fH = *(*int32)(unsafe.Add(b, _consts[1]))
	G = fH + j
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = aV
	*(*int32)(unsafe.Add(b, uint32(G)+8)) = fC
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = j + 16
	*(*int32)(unsafe.Add(b, uint32(G))) = aV
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = kE
	Fn10109(m, j, 0, a+2512)
	b = m.M
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = kG
	Fn10109(m, j, 1, a+2496)
	b = m.M
	cG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = cG
	am = d + j
	fI = *(*int32)(unsafe.Add(b, uint32(am)))
	if uint32(fI) < 2 {
		goto l
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if uint32(fJ) <= 1 {
		goto l
	}
	fK = *(*int32)(unsafe.Add(b, uint32(am)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+fK)+8))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto bc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = p
	goto c
a8:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto V
a9:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto W
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto W
ba:
	fG = Fn10019(m, aU, 72)
	b = m.M
	j = fG
	goto bb
bc:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto c
a6:
	H = Fn10049(m, fu, 72)
	b = m.M
	I = d + H
	*(*int64)(unsafe.Add(b, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(I)+4)) = H + 16
	aW = 0
	*(*int32)(unsafe.Add(b, uint32(I))) = aW
	kT = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = kU
	Fn10109(m, H, aW, a+2384)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(I))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = base.F64_convert_i32_u(H)
	cS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = cS
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = kX
	Fn9301(m, a+6304, a+2368, a+2352)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = kZ
	goto a7
aX:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto T
aY:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto U
aZ:
	fV = Fn10019(m, aY, 72)
	b = m.M
	k = fV
	goto a0
j:
	cU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cU
	goto k
a1:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
a3:
	L = Fn10049(m, ay, 72)
	b = m.M
	N = d + L
	*(*int64)(unsafe.Add(b, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(N)+4)) = L + 16
	a0 = 0
	*(*int32)(unsafe.Add(b, uint32(N))) = a0
	li = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = lj
	Fn10109(m, L, a0, a+2592)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(N))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = base.F64_convert_i32_u(L)
	c5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c5
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = lm
	Fn9301(m, a+6304, a+2576, a+2560)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = lo
	goto a4
}
func Fn5834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cY, b, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, ab, ac, d, de, df, dg, j, dh, di, dj, dk, dl, dm, dn, ad int32
	var ae, e, do, af, dp, dq, y, E, dr, g, ag, ds, dt, du, dv, dw int32
	var dx, dy, dz, ah, ai, N, aj, dA, ak, al, dB, dC, dD, dE, dF, dG int32
	var dH, dI, z, F, dJ, h, am, dK, dL, dM, dN, an, dO, dP, dQ, dR int32
	var ao, ap, r, dS, dT, aq, dU, dV, A, G, dW, i, ar, dX, dY, dZ int32
	var d0, as, at, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, au, v int32
	var av, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, aw, O, f, ax, em int32
	var en, eo, P, ep, eq, er, ay, az, es, et, eu, ev, ew, ex, aA, k int32
	var aB, ey, ez, eA, eB, eC, aC, l, aD, eD, eE, H, I, aE, eF, eG int32
	var B, w, eH, eI, eJ, eK, eL, eM, Q, R, eN, eO, aF, n, eP, eQ int32
	var aG, eR, eS, aH, s, eT, eU, aI, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, aJ, o, fa, aK, fb, fc, fd, fe, aL int32
	var p, ff, aM, fg, fh, J, K, aN, fi, fj, fk, aO, q, fl, aP, fm int32
	var fn, fo, fp int32
	var c, fq, fr, fs, ft, aQ, fu, fv, aR, aS, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, aT, fI, fJ, aU, aV, fK, fL, fM, fN, aW int64
	var aX, fO, fP, fQ, fR, fS, fT, fU, fV, aY, aZ, S, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, a0, a1 int64
	var ge, gf, gg, gh, gi, gj, a2, a3, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, L, gw, gx, gy, gz, gA, gB, a4, gC, gD, gE, gF, gG int64
	var a5, gH, gI, gJ, gK, gL, gM, gN, gO, gP, a6, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, a7, a8, a9, ba, gY, T, bb, bc, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, U, g7, g8, bd, be, g9, ha, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, hm, hn, ho, V, hp, hq, hr, bf, hs, ht, hu int64
	var hv, hw, bg, hx, hy, hz, hA, hB, hC, bh, bi, hD, hE, bj, bk, hF int64
	var hG, bl, bm, bn, bo, hH, hI, hJ, bp, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, bq, hT, hU, hV, hW, hX, hY, br, bs, hZ, h0, bt, bu, bv int64
	var bw, h1, W, bx, by, h2, h3, bz, bA, h4, h5, h6, h7, bB, bC, h8 int64
	var h9, ia, ib, bD, bE, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, bF, bG, ip, iq, bH, bI, ir, is, it, iu, bJ, iv, iw, ix, iy int64
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, bK, bL, bM int64
	var bN, iM, iN, bO, bP, iO, iP, iQ, iR, bQ, iS, iT, X, bR, bS, bT int64
	var iU, iV, bU, bV, t, iW, iX, iY, iZ, u, bW, bX, i0, i1, i2, i3 int64
	var i4, bY, bZ, b0, b1, i5, i6, i7, i8, i9, ja, jb, jc, b2, b3, jd int64
	var je, jf, jg, jh, ji, jj, b4, jk, jl, jm, jn, jo, jp, jq, jr, js int64
	var jt, ju, jv, jw, b5, b6, jx, jy, b7, b8, jz, jA, jB, jC, jD, jE int64
	var jF, b9, jG, jH, jI, jJ, jK, ca, jL, jM, jN, jO, jP, cb, cc, jQ int64
	var cd, jR, jS, jT, Y, Z, ce, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var aa, j3, j4, j5, j6, j7, cf, j8, j9, ka, cg, kb, kc, kd, ke, kf int64
	var kg, kh, ch, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int64
	var kv, kw, ci, cj, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, ck, cl int64
	var kH, kI, kJ, kK, kL, kM, kN, kO, cm, cn, kP, kQ, kR, kS, co, kT int64
	var cp, cq, cr, cs, kU, kV, kW, kX, ct, cu, kY, kZ, k0, k1, cv, k2 int64
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, cw, cx int64
	var lh, li, lj, lk, cy, ll, lm, ln, lo, lp, cz, lq, lr, ls, lt, lu int64
	var lv, lw, cA, cB, lx, ly, lz, lA, cC, lB, lC, lD, lE, lF, lG, lH int64
	var lI, lJ, lK, lL int64
	var cD, cE, cF, cG, cH, cI, lM, x, lN, lO, lP, cJ, C, lQ, lR, lS float64
	var lT, lU, lV, cK, cL, lW, lX, cM, cN, lY, lZ, cO, cP, l6, D, l7 float64
	var cQ, cR, l8, l9, ma, mb, mc, md, cS, cT, me, mf, mg, mh, mi, mj float64
	var mk, ml, mm, mn, mo, cU, cV, cW, mp, mq, cX, mr, ms, mt, mu, mv float64
	var mw, mx, my, mz, mA, mB, mC float64
	_ = dA
	cY = m.G0
	b = cY - 5712
	m.G0 = b
	if 33030144 <= uint32(b+3648) {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+3648)) < 131073 {
		goto n
	}
	Fn8678(m, b+3648)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
n:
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
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ft
	Fn5835(m, b+5696, l1, b+2696, b+2680)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if 1 < uint64(aQ+-1) {
		goto I
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto o
	}
p:
	fy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fB
	Fn10157(m, b+3600, b+2616, 455032, 5386920)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fD
	Fn10157(m, b+3584, b+2600, 594824, 5386992)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fH
	Fn5836(m, b+3632, l1, b+2584, b+2568)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if 1 < uint64(aT+-1) {
		goto J
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto q
	}
r:
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fR
	Fn10157(m, b+3616, b+2456, 134080, 5388144)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fV
	Fn10157(m, b+5696, b+2440, 455032, 5388216)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aY
	Fn10157(m, b+3552, b+2424, 704656, 5388288)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if S == 0 {
		goto s
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	if S != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(cH) == 0 {
		goto s
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = cH
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	x = base.F64_convert_i32_u(l1)
	d = dd
L:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f0
	Fn10157(m, b+3504, b+2408, 455032, 5388360)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f2
	Fn10157(m, b+3488, b+2392, 704688, 5388432)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f8
	Fn62(m, b+3568, b+2376, b+2360, b+2344)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = x
	j = d + l1
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1264)))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = f9
	lN = *(*float64)(unsafe.Add(a, uint32(j)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = lN
	ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gd
	Fn10157(m, b+5696, b+2328, 455032, 5388504)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a0
	ge = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gf
	Fn10157(m, b+3520, b+2312, 222304, 5388576)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gj
	Fn10157(m, b+5696, b+2296, 125304, 5388648)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = x
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = a3
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1360)))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = gm
	lO = *(*float64)(unsafe.Add(a, uint32(j)+1352))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = lO
	gn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gp
	Fn10157(m, b+3392, b+2280, 214592, 5389368)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gr
	Fn10157(m, b+3376, b+2264, 132024, 5389440)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gv
	Fn10157(m, b+3344, b+2248, 455032, 5389512)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = L
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gB
	Fn9876(m, b+3072, b+2232, b+2216, b+2200, b+2184)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if base.B2i32(a4 == 0) == 0 {
		goto M
	}
	cJ = float64(0)
N:
	ad = 6
	Fn9120(m, b+3328, ad)
	a = m.M
	C = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	ae = base.I32_trunc_sat_f64_u(C)
	e = d + ae
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = lQ
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(gC)
	lR = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = lR
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(gD)
	lS = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = lS
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(gE)
	lT = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = lT
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(gF)
	lU = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = lU
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(gG)
	do = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ad)
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if af != 0 {
		goto O
	}
	dp = Fn10115(m, 704784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(dp)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a5
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gJ
	Fn9394(m, b+5696, b+2168, 2464872, b+2152)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
P:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gL
	y = b + 3024
	E = b + 2136
	dr = m.G0
	g = dr - 48
	m.G0 = g
	ag = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ag == 6 {
		goto Q
	}
	if ag != 33 {
		goto R
	}
	gM = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gN
	Fn8721(m, g+32, g+16)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = gP
	Fn8779(m, y, g)
	a = m.M
t:
	m.G0 = g + 48
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(a6+-1) {
		goto S
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto u
	}
v:
	Fn10017(m, 42, 243456)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 5712
	return
o:
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c3 == 0 {
		goto T
	}
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aR
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aR
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fx
	Fn10004(m, l0, b+2648, b+2632)
	a = m.M
	goto b
I:
	if aQ == 0 {
		goto p
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fv
	c2 = Fn10003(m, b+2664)
	a = m.M
	if c2 == 0 {
		goto p
	}
	goto o
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
q:
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aU
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aV
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fM
	Fn5830(m, b+5696, l1, b+2536, b+2520, b+2504)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 0 {
		goto U
	}
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aW
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aW
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fP
	Fn10004(m, l0, b+2488, b+2472)
	a = m.M
	goto b
J:
	if aT == 0 {
		goto r
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fJ
	c7 = Fn10003(m, b+2552)
	a = m.M
	if c7 == 0 {
		goto r
	}
	goto q
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 37
	cI = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = cI
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = ab + l1
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = fW
	lM = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = lM
	x = cI
	d = ab
	goto L
M:
	lP = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cJ = base.F64_convert_i32_u(base.B2i32(a4 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(lP) != 0))
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(af)
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	lV = *(*float64)(unsafe.Add(a, uint32(E)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+base.I32_trunc_sat_f64_u(lV))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(int32(uint32(du)>>4) & 1)
	goto t
R:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	goto t
u:
	Fn9120(m, b+3312, 4)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gT
	Fn10157(m, b+3296, b+2104, 376, 5389584)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gX
	Fn9306(m, b+5696, b+2088, b+2072)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	a8 = a7 + -1
	if 3 < uint64(a8) {
		goto d
	}
	switch base.I32_wrap_i64(a8) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto V
	}
	a9 = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(a9) {
		goto W
	}
	ba = a9
X:
	T = ba
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bc
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bc
	Fn9895(m, b+3472, b+2056, b+2040, b+2024, 1, b+3016)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g3
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g6
	Fn5837(m, b+3280, l1, b+2008, b+1992, b+1976)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ah = 0
	ai = Fn10106(m, ah, 2)
	a = m.M
	N = d + ai
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3288)))
c:
	dA = base.B2i32(U != 72)
	if U != 72 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	lW = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ak = d + base.I32_trunc_sat_f64_u(lW)
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(al)
	if al == 0 {
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if dB == 0 {
		goto Z
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g8
	Fn10157(m, b+5696, b+1896, 212672, 5403336)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bd
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ha
	Fn9881(m, b+5696, b+1880, b+1864)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hc
aa:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hi
ab:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bK
	Fn10157(m, b+5696, b+1832, 667232, 5411760)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bM
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iN
	Fn10157(m, b+5696, b+1816, 621496, 5411832)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bP
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bO
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iR
	Fn5839(m, b+3232, l1, b+1800, b+1784, b+1768)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if bQ == 0 {
		goto c
	}
	if bQ != 7 {
		goto ac
	}
	mb = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.I32_trunc_sat_f64_u(mb) == 0 {
		goto c
	}
ac:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iT
	Fn10157(m, b+5696, b+1752, 702768, 5411904)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = X
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bR
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bR
	bT = X & 4294967295
	if bT == 72 {
		goto ad
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iV
	Fn9115(m, b+5696, b+1736)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bU
	Fn10116(m, b+1720)
	a = m.M
ad:
	mc = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	aw = base.I32_trunc_sat_f64_u(mc)
	O = d + aw
	f = 0
e:
	if bT != 72 {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if ax <= f {
		goto f
	}
	if uint32(ax) <= uint32(f) {
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(em) <= uint32(f) {
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(O)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+en+f<<3)))
	if t == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(t) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = t
h:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cc
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jQ
	if base.I32_wrap_i64(cc) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3000)) = base.F64_convert_i32_u(aw)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cd
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jR
	Fn9424(m, b+5696, b+1400, f)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jT
ag:
	B = b + 3504
	w = f + 1
i:
	Y = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = x
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	mn = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ce
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jU
	Fn10157(m, b+3456, b+1384, 487464, 5411976)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jY
	Fn10157(m, b+3424, b+1368, 667232, 5412048)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = j0
	Fn10157(m, b+3408, b+1352, 702768, 5412120)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+3416))
	if eK != 72 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	mo = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	eL = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mo))))
	cU = base.F64_convert_i32_u(eL)
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = cU
	cW = cU
ai:
	Q = base.F64_eq(cW, float64(0))
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(Q)
	R = Fn10106(m, 0, 2)
	a = m.M
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j5
	Fn10157(m, b+3360, b+1320, 667232, 5412192)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j7
	Fn10157(m, b+5696, b+1304, 128032, 5412264)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cf
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j8
	mp = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	aF = 3
	Fn9120(m, b+5696, aF)
	a = m.M
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ka
	mq = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	n = d + base.I32_trunc_sat_f64_u(mq)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cf)
	eP = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(eP)
	eQ = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(eQ)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = mp
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if aG != 0 {
		goto aj
	}
	eR = Fn10115(m, 707904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2968)) = base.F64_convert_i32_u(eR)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cg
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kd
	Fn9394(m, b+5696, b+1288, 2467248, b+1272)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
ak:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kf
	Fn10112(m, R, 0, b+1256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+R))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 72
	cX = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cX
	aH = 3
	Fn9120(m, b+5696, aH)
	a = m.M
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kh
	mr = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	s = d + base.I32_trunc_sat_f64_u(mr)
	eT = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(eT)
	eU = 18439
	*(*uint16)(unsafe.Add(a, uint32(s)+17)) = uint16(eU)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4694327717552717824
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(s)+40)) = cX
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if aI != 0 {
		goto al
	}
	eV = Fn10115(m, 707944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2952)) = base.F64_convert_i32_u(eV)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ch
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kk
	Fn9394(m, b+5696, b+1240, 2467320, b+1224)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
am:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ks
	Fn9876(m, b+5696, b+1208, b+1192, b+1176, b+1160)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kw
	Fn10157(m, b+5696, b+1144, 667232, 5415216)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ci
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ky
	Fn10157(m, b+3440, b+1128, 667232, 5415288)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kE
	Fn5832(m, b+3200, l1, b+1112, b+1096, b+1080)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kG
	Fn10157(m, b+5696, b+1064, 211104, 5415360)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kI
	Fn9881(m, b+5696, b+1048, b+1032)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kK
	Fn10157(m, b+5696, b+1016, 705696, 5415432)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kO
	Fn10157(m, b+5696, b+1000, 214592, 5415504)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = cn
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cm
	Fn9887(m, b+5696, b+984, b+968)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kS
	Fn10157(m, b+5696, b+952, 97528, 5415576)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = co
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kT
	if base.I32_wrap_i64(co) != 7 {
		goto an
	}
	ms = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	if base.I32_trunc_sat_f64_u(ms) == 0 {
		f = w
		goto e
	}
an:
	if U != 72 {
		goto ao
	}
	mt = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	e7 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mt))+12))
	if e7 == 0 {
		goto ap
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cp
	Fn10157(m, b+5696, b+824, 111680, 5415648)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cr
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kX
	Fn10157(m, b+5696, b+808, 97528, 5415720)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ct
	aJ = 3
	Fn9120(m, b+5696, aJ)
	a = m.M
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = kZ
	mu = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	o = d + base.I32_trunc_sat_f64_u(mu)
	fa = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(fa)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4694283943246036992
	mv = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = mv
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(k0)
	mw = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = mw
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(k1)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if aK != 0 {
		goto aq
	}
	fb = Fn10115(m, 708496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2936)) = base.F64_convert_i32_u(fb)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cv
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k4
	Fn9394(m, b+5696, b+792, 2467824, b+776)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
ar:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = la
	Fn9870(m, b+5696, b+760, b+744, b+728)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lc
as:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = lw
	f = w
	goto e
S:
	if a6 == 0 {
		goto v
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gR
	dv = Fn10003(m, b+2120)
	a = m.M
	if dv == 0 {
		goto v
	}
	goto u
d:
	T = a7<<43 | base.I64_extend_i32_u(ae) | -2251799813685248
	goto w
V:
	if base.F64_ge(C, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	gY = Fn9997(m, C)
	a = m.M
	T = gY
	goto w
W:
	ba = 9221120237041090560
	goto X
au:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iF
	Fn10157(m, b+3168, b+1944, 212672, 6288504)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iJ
	Fn9881(m, b+5696, b+1928, b+1912)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iL
	goto ab
x:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ho
	Fn10157(m, b+5696, b+616, 704760, 5416224)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = V
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hp
	if 1 < uint64(V+-1) {
		goto av
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto z
	}
A:
	ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ik = *(*int64)(unsafe.Add(a, uint32(l5)))
	il = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ij
	Fn5838(m, b+5696, l1, b+152, b+136, b+120, b+104)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = io
	Fn10157(m, b+5696, b+88, 707520, 5432640)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bF
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iq
	Fn10157(m, b+5696, b+72, 687072, 5432712)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bH
	au = 2
	Fn9120(m, b+5696, au)
	a = m.M
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = is
	l8 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	v = d + base.I32_trunc_sat_f64_u(l8)
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = l9
	it = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(it)
	ma = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = ma
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(iu)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if av != 0 {
		goto aw
	}
	ec = Fn10115(m, 709976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2712)) = base.F64_convert_i32_u(ec)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ix
	Fn9394(m, b+5696, b+56, 2469192, b+40)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
ax:
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ee == 0 {
		goto ay
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iB
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
Y:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hk
	Fn9872(m, b+5696, b+1960)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hm
	lX = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.F64_ne(lX, float64(0)) != 0 {
		goto au
	}
	goto x
Z:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = he
	Fn8737(m, b+5696, b+1848)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hg
	goto aa
z:
	dI = *(*int32)(unsafe.Add(a, uint32(N)))
	if dI == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = x
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	lY = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bf
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hs
	z = b + 2808
	F = b + 584
	dJ = m.G0
	h = dJ - 48
	m.G0 = h
	am = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if am == 6 {
		goto az
	}
	if am != 33 {
		goto aA
	}
	ht = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hu
	Fn8721(m, h+32, h+16)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = hw
	Fn8779(m, z, h)
	a = m.M
C:
	m.G0 = h + 48
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	if 1 < uint64(bg+-1) {
		goto aB
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2808))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto D
	}
E:
	Fn10017(m, 42, 243456)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if V == 0 {
		goto A
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hr
	dH = Fn10003(m, b+600)
	a = m.M
	if dH == 0 {
		goto A
	}
	goto z
j:
	Fn10017(m, 42, 243456)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d6 == 0 {
		goto aC
	}
	bD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = id
	Fn10004(m, l0, b+184, b+168)
	a = m.M
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	lZ = *(*float64)(unsafe.Add(a, uint32(F)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+base.I32_trunc_sat_f64_u(lZ))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(int32(uint32(dM)>>4) & 1)
	goto C
aA:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto C
D:
	an = b + 5696
	Fn9120(m, an, 4)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hC
	Fn10157(m, an, b+552, 376, 5416296)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bi
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	Fn9306(m, b+5696, b+536, b+520)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = -2251799813685248
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	Fn9895(m, b+3184, b+504, b+488, b+472, 0, b+2800)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	Fn10157(m, b+5696, b+456, 639584, 5416368)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bo
	hH = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hH
	l6 = *(*float64)(unsafe.Add(a, uint32(j)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = l6
	ao = 3
	Fn9120(m, b+5696, ao)
	a = m.M
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hJ
	D = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	ap = base.I32_trunc_sat_f64_u(D)
	r = d + ap
	dS = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(dS)
	dT = 1987
	*(*uint16)(unsafe.Add(a, uint32(r)+17)) = uint16(dT)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4694334658219868160
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 4693343929523765248
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ao)
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if aq != 0 {
		goto aD
	}
	dU = Fn10115(m, 708744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(dU)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bp
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hM
	Fn9394(m, b+5696, b+440, 2468112, b+424)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aE:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hO
	A = b + 2768
	G = b + 408
	dW = m.G0
	i = dW - 48
	m.G0 = i
	ar = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ar == 6 {
		goto aF
	}
	if ar != 33 {
		goto aG
	}
	hP = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hQ
	Fn8721(m, i+32, i+16)
	a = m.M
	hR = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = hS
	Fn8779(m, A, i)
	a = m.M
F:
	m.G0 = i + 48
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if 1 < uint64(bq+-1) {
		goto aH
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto G
	}
	goto j
aB:
	if bg == 0 {
		goto E
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hy
	dN = Fn10003(m, b+568)
	a = m.M
	if dN == 0 {
		goto E
	}
	goto D
aD:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(aq)
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	l7 = *(*float64)(unsafe.Add(a, uint32(G)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+base.I32_trunc_sat_f64_u(l7))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(dZ)>>4) & 1)
	goto F
aG:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto F
G:
	as = b + 5696
	Fn9120(m, as, 4)
	a = m.M
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hY
	at = 376
	Fn10157(m, as, b+at, at, 5416440)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bs
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	Fn9306(m, b+5696, b+360, b+344)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	bu = bt + -1
	if 3 < uint64(bu) {
		goto k
	}
	switch base.I32_wrap_i64(bu) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aI
	}
	bv = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(bv) {
		goto aJ
	}
	bw = bv
aK:
	W = bw
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = by
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	Fn9895(m, b+5696, b+328, b+312, b+296, 1, b+2760)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bA
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	Fn9870(m, b+5696, b+280, b+264, b+248)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bB
	bC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ib
	Fn5830(m, b+5696, l1, b+232, b+216, b+200)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto B
aH:
	if bq == 0 {
		goto j
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hU
	d0 = Fn10003(m, b+392)
	a = m.M
	if d0 == 0 {
		goto j
	}
	goto G
k:
	W = bt<<43 | base.I64_extend_i32_u(ap) | -2251799813685248
	goto H
aI:
	if base.F64_ge(D, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto k
	}
aL:
	h1 = Fn9997(m, D)
	a = m.M
	W = h1
	goto H
aJ:
	bw = 9221120237041090560
	goto aK
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aw:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(av)
	goto ax
ay:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iD
	goto b
g:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cb
	goto h
f:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if i2 != 0 {
		goto aM
	}
	me = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	if base.I32_trunc_sat_f64_u(me) == 0 {
		goto aN
	}
aM:
	Fn10117(m)
	a = m.M
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = i4
	Fn9116(m, b+5696, b+1672)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
aN:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if eu == 0 {
		goto aO
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bZ
	b0 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b1
	Fn9303(m, b+5696, b+1656, b+1640, -378767545)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i8
	Fn10157(m, b+3536, b+1624, 139696, 5415936)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jc
	Fn10157(m, b+5696, b+1608, 667232, 5416008)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = b2
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = je
	aA = 3
	Fn9120(m, b+5696, aA)
	a = m.M
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jg
	mf = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	k = d + base.I32_trunc_sat_f64_u(mf)
	mg = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = mg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(jh)
	mh = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = mh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ji)
	mi = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = mi
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(jj)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if aB != 0 {
		goto aP
	}
	ey = Fn10115(m, 708592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = base.F64_convert_i32_u(ey)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b4
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jm
	Fn9394(m, b+5696, b+1592, 2467968, b+1576)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
aQ:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = js
	Fn9870(m, b+5696, b+1560, b+1544, b+1528)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ju
	goto c
ae:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iX
	Fn9207(m, b+5696, b+1704)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iZ
	md = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	P = d + base.I32_trunc_sat_f64_u(md)
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ep) < 3 {
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(eq) <= 2 {
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+er)+16))
	if u == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(u) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = u
m:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	if 1 < uint64(bX+-1) {
		goto aS
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2984))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		B = b + 3168
		w = f
		goto i
	}
	goto f
af:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto h
l:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bW
	goto m
aR:
	if u&4398046511104 != 0 {
		ay = b + 2984
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2984)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto m
aS:
	az = b + 3168
	if bX == 0 {
		B = az
		w = f
		goto i
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = i1
	es = Fn10003(m, b+1688)
	a = m.M
	if es == 0 {
		B = az
		w = f
		goto i
	}
	goto f
aO:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jw
	Fn10157(m, b+5696, b+1512, 139696, 5416080)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = b5
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jy
	Fn10157(m, b+5696, b+1496, 667232, 5416152)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = b7
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jA
	aC = 3
	Fn9120(m, b+5696, aC)
	a = m.M
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jC
	mj = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	l = d + base.I32_trunc_sat_f64_u(mj)
	mk = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = mk
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(jD)
	ml = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = ml
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(jE)
	mm = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = mm
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(jF)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if aD != 0 {
		goto aT
	}
	eD = Fn10115(m, 708632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = base.F64_convert_i32_u(eD)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b9
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jI
	Fn9394(m, b+5696, b+1480, 2468040, b+1464)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
aU:
	H = Fn10049(m, aj, 72)
	a = m.M
	I = d + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + 16
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jK
	Fn10109(m, H, aE, b+1448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2824)) = base.F64_convert_i32_u(H)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ca
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jN
	Fn9301(m, b+5696, b+1432, b+1416)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jP
	goto c
aP:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aB)
	goto aQ
aT:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aD)
	goto aU
aV:
	if base.I32_wrap_i64(aa) != 1 {
		Q = 0
		goto y
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(cV) == 0)
	goto y
ah:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = j2
	Fn9872(m, b+5696, b+1336)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aa
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = j3
	cV = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	if aa != 1 {
		goto aV
	}
	cW = cV
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aG)
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aI)
	goto am
ao:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cA
	Fn10157(m, b+3152, b+936, 111680, 6288648)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ly
	mA = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	Fn10157(m, b+5696, b+920, 97528, 6288720)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	mB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	aO = 3
	Fn9120(m, b+3136, aO)
	a = m.M
	mC = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	q = d + base.I32_trunc_sat_f64_u(mC)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(lz)
	fl = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(lA)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4694283943246036992
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = mA
	*(*float64)(unsafe.Add(a, uint32(q)+40)) = mB
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if aP != 0 {
		goto aW
	}
	fm = Fn10115(m, 906160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = base.F64_convert_i32_u(fm)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cC
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = lD
	Fn9394(m, b+5696, b+904, 5415864, b+888)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
aX:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lJ
	Fn9870(m, b+5696, b+872, b+856, b+840)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = lL
	f = w
	goto e
ap:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lg
	Fn10157(m, b+5696, b+712, 97528, 5415792)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cw
	aL = 3
	Fn9120(m, b+5696, aL)
	a = m.M
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = li
	mx = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	p = d + base.I32_trunc_sat_f64_u(mx)
	ff = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ff)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4694283943246036992
	my = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = my
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(lj)
	mz = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = mz
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(lk)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if aM != 0 {
		goto aY
	}
	fg = Fn10115(m, 708536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = base.F64_convert_i32_u(fg)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ln
	Fn9394(m, b+5696, b+696, 2467896, b+680)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
aZ:
	J = Fn10049(m, aj, 72)
	a = m.M
	K = d + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lp
	Fn10109(m, J, aN, b+664)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2904)) = base.F64_convert_i32_u(J)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ls
	Fn9301(m, b+5696, b+648, b+632)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lu
	goto as
aq:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aK)
	goto ar
aY:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(aM)
	goto aZ
aW:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aP)
	goto aX
}
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, d, bc, eF, lx, ly, eG, lz, lA, eH, lB, lC, lD, lE, eI, lF int64
	var lG, lH, lI, ax, eJ, lJ, lK, eK, lL, lM, lN, eL, eM, lO, lP, lQ int64
	var lR, eN, eO, lS, lT, eP, lU, lV, eQ, lW, lX, lY, lZ, ay, eR, l3 int64
	var l4, l5, eS, eT, eU, l6, l7, az, l8, l9, ma, mb, eV, eW, mc, md int64
	var me, mf, eX, eY, mg, mh, mi, mj, mk, ml, mm, C, eZ, e0, mn, mo int64
	var aA, mp, mq, mr, ms, mt, mu, mv, e1, mw, mx, bd, my, mz, mA, mB int64
	var mC, mD, mE, e2, D, e3, mF, mG, mH, mI, e4, mJ, mK, mL, mM, mN int64
	var mO, mP, mQ, aB, mR, e5, mS, mT, mU, mV, mW, e6, E, e7, mX, mY int64
	var e8, mZ, m0, m1, m2, m3, m4, m5, e9, fa, m6, m7, fb, m8, m9, fc int64
	var fd, fe, na, nb, ff, fg, nc, nd, fh, ne, nf, fi, fj, fk, ng, nh int64
	var ni, nj, be, nk, w, fl, nl, nm, nn, no, fm, fn, np, nq, fo, nr int64
	var ns, fp, nt, nu, nv, nw, nx, fq, ny, nz, cs, fr, nA, nB, nC, nD int64
	var nE, nF, nG, ct, nH, nI, fs, aC, ft, fu, nJ, nK, fv, nL, nM, cu int64
	var nN, nO, nP, fw, F, fx, fy, nQ, nR, nS, nT, nU, nV, nW, fz, fA int64
	var nX, nY, nZ, cv, n0, fB, fC, n1, n2, fD, fE, n3, n4, fF, n5, n6 int64
	var fG, fH, fI, fJ, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, cw int64
	var oi, cx, x, fK, oj, ok, ol, om, fL, fM, on, oo, fN, op, oq, fO int64
	var or, os, ot, ou, ov, fP, ow, ox, cy, oy, oz, oA, cz, oB, oC, oD int64
	var oE, oF, oG, fQ, fR, oH, oI, fS, oJ, oK, oL, oM, aD, fT, oN, oO int64
	var oP, oQ, oR, oS, oT, oU, oV, oW, oX int64
	var oY, b, bf, l, e, s, fU, R, c, cA, fV, fW, fX, fY, fZ, cB int32
	var cC, aE, f0, f1, f2, f3, cD, bg, aF, f4, f5, f6, cE, cF, f7, f8 int32
	var f9, ga, gb, cG, bh, gc, gd, oZ, ge, bi, cH, o0, gf, G, gg, gh int32
	var i, t, gi, cI, aG, gj, gk, aH, cJ, o1, gl, o2, gm, cK, cL, bj int32
	var gn, gp, gq, bk, cM, bl, o3, gr, aI, gs, gt, o4, gu, gv, o5, gw int32
	var cN, o6, o7, gx, cO, gy, gz, aJ, gA, o8, o9, cP, cQ, cR, pa, gB int32
	var pb, aK, pc, gC, gD, gE, gF, S, pd, cS, cT, pe, gG, T, cU, gH int32
	var gI, bm, bn, cV, pf, gJ, bo, cW, U, pg, ph, pi, pj, pk, aL, gK int32
	var bp, cX, pl, gL, gM, gN, gO, pm, cY, gP, gQ, gR, gS, gT, gU, gV int32
	var pn, gW, gX, gY, cZ, po, bq, gZ, pp, g0, g1, pq, g2, g3, c0, c1 int32
	var H, br, g4, g5, g6, c2, pr, ps, pt, pu, pv, pw, g7, g8, g9, px int32
	var ha, py, c3, n, hb, c4, pz, c5, pA, bs, hc, bt, hd, pB, he, hf int32
	var c6, bu, pC, pD, pE, bv, pF, c7, hg, pG, pH, pI, pJ, hh, hi, pK int32
	var hj, hk, pL, pM, pN, hl, pO, pP, pQ, hm, hn, ho, pR, c8, pS, aM int32
	var hp, bw, hq, pT, hr, aN, c9, pU, hs, pV, ht, hu, pW, hv, bx, pX int32
	var da, db, by, hw, hx, pY, bz, dc, bA, pZ, hy, aO, hz, hA, p0, hB int32
	var hC, p1, hD, dd, p2, p3, hE, de, hF, hG, aP, hH, p4, p5, df, dg int32
	var dh, p6, hI, p7, aQ, p8, hJ, hK, hL, hM, V, p9, di, dj, qa, hN int32
	var W, dk, hO, hP, bB, bC, dl, qb, hQ, bD, dm, X, qc, qd, qe, qf int32
	var qg, aR, hR, bE, dn, qh, hS, hT, hU, hV, qi, do, hW, hX, hY, hZ int32
	var h0, h1, h2, qj, h3, h4, h5, dp, qk, bF, h6, ql, h7, h8, qm, h9 int32
	var ia, dq, dr, I, qn, qo, bG, ib, ds, dt, qp, qq, qr, qs, qt, qu int32
	var ic, id, ie, qv, qw, j, qx, ig, qy, ih, ii, qz, qA, qB, qC, qD int32
	var qE, qF, ij, qG, qH, qI, ik, qJ, qK, qL, qM, qN, qO, il, qP, qQ int32
	var qR, qS, du, Y, qT, bH, bI, im, in, io, aS, dv, ip, iq, dw, dx int32
	var ir, is, it, aT, qU, iu, Z, u, iv, dy, qV, qW, qX, qY, iw, bJ int32
	var ix, iy, qZ, iz, bK, q0, bL, bM, iA, aU, iB, iC, aV, dz, q1, dA int32
	var dB, q2, iD, iE, q3, q4, q5, J, q6, dC, aa, q7, q8, q9, iF, ab int32
	var ra, rb, rc, iG, rd, re, ac, bN, rf, p, rg, rh, ri, rj, rk, rl int32
	var iH, iI, dD, rm, rn, ro, rp, rq, rr, iJ, dE, iK, ad, bO, dF, iL int32
	var iM, iN, iO, iP, dG, aW, dH, iQ, iR, iS, iT, dI, bP, aX, iU, iV int32
	var iW, dJ, dK, iX, iY, iZ, i0, i1, dL, bQ, i2, i3, rs, i4, bR, dM int32
	var rt, i5, dN, i6, i7, aY, i8, i9, g, dO, ja, o, ae, bS, ru, dP int32
	var aZ, jb, jc, jd, je, bT, jf, rv, rw, jg, jh, a0, dQ, rx, ji, ry int32
	var jj, jk, rz, jl, bU, rA, dR, dS, bV, jm, jn, rB, bW, dT, bX, rC int32
	var jo, a1, jp, jq, rD, jr, js, rE, jt, dU, rF, rG, ju, dV, jv, jw int32
	var a2, jx, rH, rI, dW, dX, dY, rJ, jy, rK, af, rL, jz, rM, rN, rO int32
	var bY, dZ, rP, rQ, jA, jB, jC, jD, jE, ag, rR, d0, d1, rS, jF, ah int32
	var d2, jG, jH, bZ, b0, d3, rT, jI, b1, d4, ai, rU, rV, rW, rX, rY int32
	var a3, jJ, b2, d5, rZ, jK, jL, jM, jN, r0, d6, jO, jP, jQ, jR, jS int32
	var jT, jU, r1, jV, jW, jX, d7, r2, jY, b3, r3, jZ, j0, r4, j1, j2 int32
	var d8, j3, r5, r6, r7, r8, j4, r9, sa, sb, sc, j5, sd, se, sf, sg int32
	var j6, sh, si, sj, f, b4, K, sk, d9, ea, sl, sm, sn, j7, aj, v int32
	var j8, eb, so, sp, sq, sr, ss, ak, b5, st, q, su, sv, sw, sx, sy int32
	var j9, ka, ec, sz, sA, sB, sC, sD, kb, ed, sE, sF, sG, ee, al, b6 int32
	var sH, ef, a4, kc, kd, ke, kf, b7, kg, sI, sJ, kh, ki, a5, eg, sK int32
	var kj, sL, kk, kl, sM, km, b8, sN, eh, ei, b9, kn, ko, sO, ca, ej int32
	var cb, sP, kp, a6, kq, kr, sQ, ks, kt, sR, ku, ek, sS, sT, kv, el int32
	var kw, kx, a7, ky, sU, sV, em, en, eo, sW, kz, sX, am, sY, kA, sZ int32
	var s0, s1, cc, ep, s2, s3, kB, kC, kD, kE, kF, an, s4, eq, er, s5 int32
	var kG, ao, es, kH, kI, cd, ce, et, s6, kJ, cf, eu, ap, s7, s8, s9 int32
	var ta, tb, a8, kK, cg, ev, tc, kL, kM, kN, kO, td, ew, kP, kQ, kR int32
	var kS, kT, kU, kV, te, kW, kX, kY, ex, tf, kZ, ch, tg, k0, k1, th int32
	var k2, k3, ey, k4, ti, tj, tk, k5, tl, tm, k6, tn, to, tp, k7, y int32
	var L, aq, ci, k8, ez, eA, tq, tr, ts, tt, tu, tv, k9, la, lb, tw int32
	var tx, k, ty, lc, tz, ld, le, tA int32
	var cj, N, O, ar, tB, lf, tC, tD, lg, tE, a9, as, lh, tF, ck, tG float64
	var cl, tH, li, cm, tI, cn, h, tJ, P, co, at, r, lj, cp, tK, cq float64
	var z, tL, cr, eB, tM, lk, tN, ll, lm, ln, tO, lo, A, tP, ba, au float64
	var tQ, tR, tS, tT, lp, lq, av, eC, tU, lr, tV, ls, tW, lt, lu, tX float64
	var tY, tZ, eD, B, t0, bb, aw, t1, t2, t3, lv, eE, t4, lw, t5 float64
	Q = 0
	oY = m.G0
	b = oY - 1760
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Q
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = base.I32_wrap_i64(d)
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(cj)
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(bc)
	if e != 7 {
		goto j
	}
	if l == 0 {
		goto j
	}
	if bf&-129 != 67 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = base.I32_trunc_sat_f64_u(N)
	fU = 2147483647
	if uint32(s) < uint32(fU) {
		goto a4
	}
	R = fU
a5:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = *(*int32)(unsafe.Add(a, uint32(c+s)))
	if bf != 67 {
		goto a6
	}
	fV = 1
	fW = cA << (uint(fV) % 32)
	if fV <= fW {
		goto a7
	}
	G = 374761393
m:
	gg = (int32(uint32(G)>>15) ^ G) * -2048144777
	gh = (int32(uint32(gg)>>13) ^ gg) * -1028477379
	i = int32(uint32(gh)>>16) ^ gh
	t = c + l
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	switch gi {
	case 0:
		goto a8
	case 1:
		goto e
	default:
	}
	gC = *(*int32)(unsafe.Add(a, _consts[54]))
	gD = gi * 24
	gE = gC + gD
	gF = c + gE
	S = int32(*(*uint16)(unsafe.Add(a, uint32(gF)+6)))
	if 11 < uint32(S) {
		goto a9
	}
	if S == 0 {
		goto e
	}
	pd = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	cS = 0
	cT = c + pd + 8
ba:
	pe = *(*int32)(unsafe.Add(a, uint32(cT)))
	if pe == i {
		goto bb
	}
	gG = cS + 1
	if S == gG {
		goto e
	}
	cS = gG
	cT = cT + 12
	goto ba
b:
	m.G0 = b + 1760
	return
j:
	if e == 9 {
		goto bc
	}
	if e != 33 {
		goto bd
	}
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	if bf != 7 {
		az = d
		cl = ck
		goto P
	}
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		az = d
		cl = ck
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	eT = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eT
	eU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eU
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = l6
	Fn9293(m, b+1712, b+1216, b+1200)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	tG = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	az = l7
	cl = tG
P:
	ij = base.I32_wrap_i64(az)
	if ij != 5 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = cl
Q:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eW
	mc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eV
	me = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mf
	Fn9294(m, l0, b+1168, b+1152, b+1136)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	goto b
a4:
	R = s
	goto a5
a6:
	cG = R + cA
	if cA < 4 {
		bi = R
		cH = 374761393
		goto bf
	}
	bh = R
	gc = 374761393
bg:
	gd = bh + 4
	oZ = *(*int32)(unsafe.Add(a, uint32(c+4+bh)))
	ge = base.I32_rotl(oZ*-1028477379+gc, int32(17)) * 668265263
	if bh+8 <= cG {
		bh = gd
		gc = ge
		goto bg
	}
	bi = gd
	cH = ge
bf:
	if cG == bi {
		G = cH
		goto m
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(c+bi)+4))
	gf = -1
	G = base.I32_rotl(o0&int32(int64(gf<<(uint((cG-bi)<<3)%32))^int64(gf))*-1028477379+cH, int32(17)) * 668265263
	goto m
a7:
	fX = fW + R
	fY = 0
	fZ = fY
	cB = fY
	cC = 374761393
	aE = R + 2
bh:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aE+2))))
	f1 = int32(int64(f0&255<<(uint(cB)%32)) | int64(fZ))
	f2 = cB + 8
	if f2 != 32 {
		cD = f1
		bg = f2
		aF = cC
		goto bi
	}
	f3 = 0
	cD = f3
	bg = f3
	aF = base.I32_rotl(f1*-1028477379+cC, int32(17)) * 668265263
bi:
	f4 = int32(uint32(f0) >> 8)
	if f4 == 0 {
		cE = cD
		cF = bg
		goto bj
	}
	f5 = int32(int64(f4<<(uint(bg)%32)) | int64(cD))
	f6 = bg + 8
	if f6 == 32 {
		goto bk
	}
	cE = f5
	cF = f6
bj:
	if fX <= aE {
		goto bl
	}
	f9 = cE
	ga = cF
	gb = aF
bm:
	fZ = f9
	cB = ga
	cC = gb
	aE = aE + 2
	goto bh
bl:
	if cF == 0 {
		G = aF
		goto m
	}
	G = base.I32_rotl(cE*-1028477379+aF, int32(17)) * 668265263
	goto m
bk:
	f7 = base.I32_rotl(f5*-1028477379+aF, int32(17)) * 668265263
	f8 = 0
	if aE < fX {
		f9 = f8
		ga = f8
		gb = f7
		goto bm
	}
	G = f7
	goto m
e:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if ho != 7 {
		goto bn
	}
	pR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if pR != 0 {
		goto j
	}
	eL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	*(*int64)(unsafe.Add(a, uint32(l0))) = eL
	goto b
y:
	lD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lE
	H = c1 + -1
	tB = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	br = c + base.I32_trunc_sat_f64_u(tB)
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(br)+6)))
	if g4 != 0 {
		goto bo
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	g6 = H * 20
	c2 = c + g5 + g6
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(c2+16))))
	if pr&1 == 0 {
		goto bp
	}
	g7 = g5
	g8 = g6 + 8
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 6
	g9 = *(*int32)(unsafe.Add(a, uint32(c+g8+g7)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(g9)
	if g9 != 0 {
		goto br
	}
	eI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eI
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
	goto b
R:
	if c0 == 0 {
		goto e
	}
	c1 = c0
	goto y
S:
	if base.F64_lt(ar, float64(0)) != 0 {
		goto bs
	}
	g2 = 2147483647
bt:
	if base.F64_ne(ar, ar) != 0 {
		goto bu
	}
	g3 = g2
bv:
	c0 = g3
	goto R
a8:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if gj&8 != 0 {
		goto bw
	}
	gk = cI * 20
	if gk < 1 {
		goto e
	}
	aH = aG
bx:
	cJ = c + aH
	o1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if o1 != i {
		goto by
	}
	gl = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	if gl == s {
		aK = aH
		goto r
	}
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(cJ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gl)
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eF
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ly
	o2 = Fn10130(m, b+1504, b+1488)
	a = m.M
	if o2 != 0 {
		aK = aH
		goto r
	}
by:
	gm = aH + 20
	if gm < gk+aG {
		aH = gm
		goto bx
	}
	goto e
r:
	if aK == 0 {
		goto e
	}
	pc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ar = base.F64_add(base.F64_div(base.F64_convert_i32_s(aK-pc), float64(20)), float64(1))
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto S
	}
	c0 = base.I32_trunc_sat_f64_s(ar)
	goto R
bw:
	if gj&32 == 0 {
		goto bz
	}
	cK = c + aG
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+19)))
	bj = cL & 31
	gn = int32(1) << (uint(cL) % 32)
	if gn < 16 {
		bk = 0
		goto T
	}
	if 15 < uint32(bj) {
		goto bA
	}
	O = base.F64_convert_i32_u(int32(5) << (uint(bj) % 32))
bB:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto U
	}
	bk = base.I32_trunc_sat_f64_s(O)
T:
	cM = int32(int64(cK) + int64(int32(20)<<(uint(cL)%32)))
	if bk == 0 {
		goto bC
	}
	base.MemoryFill(m, cM, int32(0), bk)
bC:
	if cI < 1 {
		goto bD
	}
	bl = 0
bE:
	o3 = *(*int32)(unsafe.Add(a, uint32(cK+bl*20)))
	gr = o3
bF:
	aI = gr & int32(int64(int32(2)<<(uint(bj)%32))+int64(int32(-1)))
	if gn < 32769 {
		goto bG
	}
	gs = 2
	gt = cM + int32(uint32(aI)>>(uint(gs)%32))*20 + aI<<(uint(gs)%32)&12
	o4 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if o4 != 0 {
		goto V
	}
	gu = bl + 1
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	cN = gu
bH:
	if cN != cI {
		bl = cN
		goto bE
	}
bD:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	o7 = o6 & 223
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(o7)
bz:
	gx = c + aG
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+19)))
	gy = int32(int64(gx) + int64(int32(20)<<(uint(cO)%32)))
	gz = i
bI:
	aJ = gz & int32(int64(int32(2)<<(uint(cO)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cO)%32) < 32769 {
		goto bJ
	}
	gA = 2
	o8 = *(*int32)(unsafe.Add(a, uint32(gy+int32(uint32(aJ)>>(uint(gA)%32))*20+aJ<<(uint(gA)%32)&12)))
	cP = o8
bK:
	if cP == 0 {
		goto e
	}
	cQ = aG + -20 + cP*20
	cR = c + cQ
	pa = *(*int32)(unsafe.Add(a, uint32(cR)))
	if pa != i {
		goto bL
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if gB == s {
		aK = cQ
		goto r
	}
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(cR)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gB)
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eG
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lA
	pb = Fn10130(m, b+1536, b+1520)
	a = m.M
	if pb != 0 {
		aK = cQ
		goto r
	}
bL:
	gz = aJ + 1
	goto bI
U:
	if base.F64_lt(O, float64(0)) != 0 {
		goto bM
	}
	gp = 2147483647
bN:
	if base.F64_ne(O, O) != 0 {
		goto bO
	}
	gq = gp
bP:
	bk = gq
	goto T
bA:
	O = base.F64_convert_i32_s(int32(10) << (uint(bj) % 32))
	goto bB
bM:
	gp = -2147483648
	goto bN
bO:
	gq = 0
	goto bP
bQ:
	gw = bl + 1
	*(*uint16)(unsafe.Add(a, uint32(gv))) = uint16(gw)
	cN = gw
	goto bH
V:
	gr = aI + 1
	goto bF
bG:
	gv = cM + aI>>3*20 + aI<<1&14
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(gv))))
	if o5 == 0 {
		goto bQ
	}
	goto V
bJ:
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(gy+aJ>>3*20+aJ<<1&14))))
	cP = o9
	goto bK
W:
	pp = *(*int32)(unsafe.Add(a, uint32(c+gZ+gD)+8))
	g0 = c + pp + bq*12
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if g1 == s {
		c1 = bq
		goto y
	}
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(g0+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(g1)
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eH
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lC
	pq = Fn10130(m, b+1472, b+1456)
	a = m.M
	if pq == 0 {
		goto e
	}
	c1 = bq
	goto y
bb:
	bq = cS + 1
	gZ = gC
	goto W
a9:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = T + gE
	gH = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	bm = 32
bR:
	bn = bm << 1
	if bm < S<<1 {
		bm = bn
		goto bR
	}
	cV = bm + -1
	if gH != 0 {
		gP = gH
		goto bS
	}
	if uint32(bn) < 8193 {
		goto bT
	}
	pf = Fn10019(m, bn, 0)
	a = m.M
	aL = pf
z:
	gK = 2147483647
	if uint32(aL) < uint32(gK) {
		goto bU
	}
	bp = gK
bV:
	if S < 1 {
		goto bW
	}
	cX = 0
bX:
	pl = *(*int32)(unsafe.Add(a, uint32(T+gI+8+cX*12)))
	gL = pl
bY:
	gM = gL & cV
	gN = 1
	gO = T + bp + gM<<(uint(gN)%32)
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if pm != 0 {
		gL = gM + gN
		goto bY
	}
	cY = cX + 1
	*(*uint16)(unsafe.Add(a, uint32(gO))) = uint16(cY)
	if cY < S {
		cX = cY
		goto bX
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = bp
	gP = bp
bS:
	gQ = T + gP
	gR = i & cV
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(gQ+gR<<1))))
	if gS == 0 {
		goto X
	}
	gT = gS
	gU = gR
bZ:
	gV = gT & 65535
	pn = *(*int32)(unsafe.Add(a, uint32(T+gI+-4+gV*12)))
	if pn == i {
		goto b0
	}
	gW = 1
	gX = (gU + gW) & cV
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(gQ+gX<<(uint(gW)%32)))))
	if gY == 0 {
		goto X
	}
	gT = gY
	gU = gX
	goto bZ
Y:
	if cZ == 0 {
		goto e
	}
	po = *(*int32)(unsafe.Add(a, _consts[54]))
	bq = cZ
	gZ = po
	goto W
bT:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>3))+uint32(_consts[55]))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(gJ<<1)+uint32(_consts[27]))))
	cW = gJ * 12
	U = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[28])))
	pg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[29])))
	if uint32(pg) <= uint32(U) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[28]))) = U + bo
	ph = 0
	pi = *(*int32)(unsafe.Add(a, _consts[30]))
	pj = 254
	*(*uint8)(unsafe.Add(a, uint32(pi+int32(uint32(U)>>4)))) = uint8(pj)
	if bo == ph {
		aL = U
		goto z
	}
	base.MemoryFill(m, T+U, int32(0), bo)
	aL = U
	goto z
b1:
	pk = Fn10019(m, bo, 0)
	a = m.M
	aL = pk
	goto z
bU:
	bp = aL
	goto bV
X:
	cZ = 0
	goto Y
b0:
	cZ = gV
	goto Y
bs:
	g2 = -2147483648
	goto bt
bu:
	g3 = 0
	goto bv
b2:
	pQ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	hm = c + pQ
	hn = H << 3
	lN = int64(*(*uint8)(unsafe.Add(a, uint32(hm+H+hn&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lN
	tD = *(*float64)(unsafe.Add(a, uint32(hm+hn+H&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = tD
	goto b
bp:
	lf = *(*float64)(unsafe.Add(a, uint32(c2)+8))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c2)+17)))
	if ax != 58 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ax
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eJ
	ha = b + 1744
	py = m.G0
	c3 = py - 16
	m.G0 = c3
	tC = *(*float64)(unsafe.Add(a, uint32(b+1408)))
	n = base.I32_trunc_sat_f64_u(tC)
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = n
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = hb + n
	pz = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hb+pz)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if pA != 0 {
		goto n
	}
	if c5 != 0 {
		goto b4
	}
	bs = 195
b5:
	hc = *(*int32)(unsafe.Add(a, uint32(c4)))
	bt = hc << (uint(c5) % 32)
	hd = int32(int64(bt) + int64(int32(4)))
	if uint32(hd) < 8193 {
		goto b6
	}
	pB = Fn10019(m, hd, bs)
	a = m.M
	bv = pB
Z:
	pF = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	hg = c7 + bv
	*(*int32)(unsafe.Add(a, uint32(hg))) = hc
	if bt == pF {
		goto b7
	}
	pG = *(*int32)(unsafe.Add(a, uint32(c7+n)+4))
	base.MemoryCopy(m, hg+4, c7+pG+12, bt)
b7:
	pH = 0
	pI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(pI+n)+8)) = bv
	if n == pH {
		goto n
	}
	pJ = 0
	hh = *(*int32)(unsafe.Add(a, _consts[56]))
	if hh == pJ {
		goto n
	}
	hi = int32(uint32(n) >> 4)
	if uint32(n) < uint32(hh) {
		goto b8
	}
	pK = *(*int32)(unsafe.Add(a, _consts[57]))
	hj = int32(uint32(n) >> 5)
	hk = pK + hj&134217472 + hj&224
	lJ = *(*int64)(unsafe.Add(a, uint32(hk)))
	lK = *(*int64)(unsafe.Add(a, uint32(hk)+16))
	if lJ&(int64(1)<<(uint(base.I64_extend_i32_u(hi))%64))&(lK^-1) == 0 {
		goto b9
	}
b8:
	pL = *(*int32)(unsafe.Add(a, _consts[58]))
	pM = 1
	*(*uint8)(unsafe.Add(a, uint32(pL+int32(uint32(n)>>9)))) = uint8(pM)
b9:
	pN = *(*int32)(unsafe.Add(a, _consts[30]))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(pN+hi))))
	if hl == 58 {
		goto n
	}
	if hl == 246 {
		goto n
	}
	Fn10053(m, n, 58)
	a = m.M
n:
	if c5 != 0 {
		goto ca
	}
	eK = 195
cb:
	*(*int64)(unsafe.Add(a, uint32(ha)+8)) = eK
	pO = *(*int32)(unsafe.Add(a, _consts[1]))
	pP = *(*int32)(unsafe.Add(a, uint32(pO+n)+8))
	*(*float64)(unsafe.Add(a, uint32(ha))) = base.F64_convert_i32_u(pP)
	m.G0 = c3 + 16
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lM
	goto b
bo:
	ps = 0
	pt = *(*int32)(unsafe.Add(a, _consts[54]))
	pu = *(*int32)(unsafe.Add(a, uint32(c+pt+g4*24)+8))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(c+pu+H*12+16))))
	if pv&1 == ps {
		goto b2
	}
	pw = *(*int32)(unsafe.Add(a, uint32(br)+12))
	g7 = pw
	g8 = H<<3 + H&-8 + 8
	goto bq
br:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lI
	Fn9881(m, l0, b+1440, b+1424)
	a = m.M
	px = m.ExcPending
	if px == 0 {
		goto b
	}
a:
	return
b3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*float64)(unsafe.Add(a, uint32(l0))) = lf
	goto b
b4:
	bs = 67
	goto b5
b6:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bt)+int64(int32(11))))>>3))+uint32(_consts[55]))))
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(he<<1)+uint32(_consts[27]))))
	c6 = he * 12
	bu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[28])))
	pC = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[29])))
	if !(uint32(pC) <= uint32(bu)) {
		*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[28]))) = bu + hf
		pD = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*uint8)(unsafe.Add(a, uint32(pD+int32(uint32(bu)>>4)))) = uint8(bs)
		bv = bu
		goto Z
	}
	pE = Fn10019(m, hf, bs)
	a = m.M
	bv = pE
	goto Z
ca:
	eK = 67
	goto cb
bn:
	if i == 212292208 {
		goto j
	}
	if ho != 0 {
		goto j
	}
	c8 = Fn9364(m)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 7
	lg = base.F64_convert_i32_u(c8)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = lg
	if c8 == 0 {
		goto f
	}
	aM = c + c8
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+6)))
	switch hp {
	case 0:
		goto cc
	case 1:
		goto f
	default:
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[54]))
	hK = hp * 24
	hL = hJ + hK
	hM = c + hL
	V = int32(*(*uint16)(unsafe.Add(a, uint32(hM)+6)))
	if 11 < uint32(V) {
		goto cd
	}
	if V == 0 {
		goto f
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	di = 0
	dj = c + p9 + 8
ce:
	qa = *(*int32)(unsafe.Add(a, uint32(dj)))
	if qa == i {
		goto cf
	}
	hN = di + 1
	if V != hN {
		di = hN
		dj = dj + 12
		goto ce
	}
f:
	qz = Fn9364(m)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(c+qz)+5)))
	qC = Fn9364(m)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if qB == 0 {
		goto cg
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c+qC)+8))
	if qE != 0 {
		goto j
	}
cg:
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(l0))) = eS
	goto b
A:
	I = dr + -1
	qn = Fn9364(m)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	bG = c + qn
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+6)))
	if ib != 0 {
		goto ch
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	dt = I * 20
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(c+ds+dt+16))))
	if qp&1 == 0 {
		goto ci
	}
	ic = ds
	id = dt + 8
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 6
	ie = *(*int32)(unsafe.Add(a, uint32(c+id+ic)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(ie)
	if ie != 0 {
		goto ck
	}
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
	goto b
aa:
	if dq == 0 {
		goto f
	}
	dr = dq
	goto A
ab:
	if base.F64_lt(as, float64(0)) != 0 {
		goto cl
	}
	h9 = 2147483647
cm:
	if base.F64_ne(as, as) != 0 {
		goto cn
	}
	ia = h9
co:
	dq = ia
	goto aa
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = lg
	bw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if hq&8 != 0 {
		goto cp
	}
	pT = *(*int32)(unsafe.Add(a, uint32(aM)))
	hr = pT * 20
	if hr < 1 {
		goto f
	}
	aN = bw
cq:
	c9 = c + aN
	pU = *(*int32)(unsafe.Add(a, uint32(c9)))
	if pU != i {
		goto cr
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	if hs == s {
		aQ = aN
		goto s
	}
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(c9+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hs)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eM
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lP
	pV = Fn10130(m, b+1344, b+1328)
	a = m.M
	if pV != 0 {
		aQ = aN
		goto s
	}
cr:
	ht = aN + 20
	if ht < hr+bw {
		aN = ht
		goto cq
	}
	goto f
s:
	if aQ == 0 {
		goto f
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	as = base.F64_add(base.F64_div(base.F64_convert_i32_s(aQ-p8), float64(20)), float64(1))
	if base.F64_gt(as, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(as, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	dq = base.I32_trunc_sat_f64_s(as)
	goto aa
cp:
	if hq&32 == 0 {
		goto cs
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lR
	hu = b + 1744
	pW = 0
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	tE = *(*float64)(unsafe.Add(a, uint32(b+1392)))
	bx = hv + base.I32_trunc_sat_f64_u(tE)
	pX = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	da = hv + pX
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+19)))
	by = db & 31
	hw = *(*int32)(unsafe.Add(a, uint32(bx)))
	hx = int32(1) << (uint(db) % 32)
	if hx < 16 {
		bz = pW
		goto ac
	}
	if 15 < uint32(by) {
		goto ct
	}
	a9 = base.F64_convert_i32_u(int32(5) << (uint(by) % 32))
cu:
	if base.F64_gt(a9, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(a9, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	bz = base.I32_trunc_sat_f64_s(a9)
ac:
	dc = int32(int64(da) + int64(int32(20)<<(uint(db)%32)))
	if bz == 0 {
		goto cv
	}
	base.MemoryFill(m, dc, int32(0), bz)
cv:
	if hw < 1 {
		goto cw
	}
	bA = 0
cx:
	pZ = *(*int32)(unsafe.Add(a, uint32(da+bA*20)))
	hy = pZ
cy:
	aO = hy & int32(int64(int32(2)<<(uint(by)%32))+int64(int32(-1)))
	if hx < 32769 {
		goto cz
	}
	hz = 2
	hA = dc + int32(uint32(aO)>>(uint(hz)%32))*20 + aO<<(uint(hz)%32)&12
	p0 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if p0 != 0 {
		goto ae
	}
	hB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	dd = hB
cA:
	if dd != hw {
		bA = dd
		goto cx
	}
cw:
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(hu))) = eN
	*(*int64)(unsafe.Add(a, uint32(hu)+8)) = eN
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	p3 = p2 & 223
	*(*uint8)(unsafe.Add(a, uint32(bx)+4)) = uint8(p3)
cs:
	hE = c + bw
	de = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+19)))
	hF = int32(int64(hE) + int64(int32(20)<<(uint(de)%32)))
	hG = i
cB:
	aP = hG & int32(int64(int32(2)<<(uint(de)%32))+int64(int32(-1)))
	if int32(1)<<(uint(de)%32) < 32769 {
		goto cC
	}
	hH = 2
	p4 = *(*int32)(unsafe.Add(a, uint32(hF+int32(uint32(aP)>>(uint(hH)%32))*20+aP<<(uint(hH)%32)&12)))
	df = p4
cD:
	if df == 0 {
		goto f
	}
	dg = bw + -20 + df*20
	dh = c + dg
	p6 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if p6 != i {
		goto cE
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if hI == s {
		aQ = dg
		goto s
	}
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(dh)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hI)
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eO
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lT
	p7 = Fn10130(m, b+1376, b+1360)
	a = m.M
	if p7 != 0 {
		aQ = dg
		goto s
	}
cE:
	hG = aP + 1
	goto cB
ad:
	pY = Fn10005(m, a9)
	a = m.M
	bz = pY
	goto ac
ct:
	a9 = base.F64_convert_i32_s(int32(10) << (uint(by) % 32))
	goto cu
cF:
	hD = bA + 1
	*(*uint16)(unsafe.Add(a, uint32(hC))) = uint16(hD)
	dd = hD
	goto cA
ae:
	hy = aO + 1
	goto cy
cz:
	hC = dc + aO>>3*20 + aO<<1&14
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(hC))))
	if p1 == 0 {
		goto cF
	}
	goto ae
cC:
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(hF+aP>>3*20+aP<<1&14))))
	df = p5
	goto cD
af:
	ql = *(*int32)(unsafe.Add(a, uint32(c+h6+hK)+8))
	h7 = c + ql + bF*12
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if h8 == s {
		dr = bF
		goto A
	}
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(h7+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(h8)
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eP
	lU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lV
	qm = Fn10130(m, b+1312, b+1296)
	a = m.M
	if qm == 0 {
		goto f
	}
	dr = bF
	goto A
cf:
	bF = di + 1
	h6 = hJ
	goto af
cd:
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	dk = W + hL
	hO = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	bB = 32
cG:
	bC = bB << 1
	if bB < V<<1 {
		bB = bC
		goto cG
	}
	dl = bB + -1
	if hO != 0 {
		hW = hO
		goto cH
	}
	if uint32(bC) < 8193 {
		goto cI
	}
	qb = Fn10019(m, bC, 0)
	a = m.M
	aR = qb
B:
	hR = 2147483647
	if uint32(aR) < uint32(hR) {
		goto cJ
	}
	bE = hR
cK:
	if V < 1 {
		goto cL
	}
	dn = 0
cM:
	qh = *(*int32)(unsafe.Add(a, uint32(W+hP+8+dn*12)))
	hS = qh
cN:
	hT = hS & dl
	hU = 1
	hV = W + bE + hT<<(uint(hU)%32)
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	if qi != 0 {
		hS = hT + hU
		goto cN
	}
	do = dn + 1
	*(*uint16)(unsafe.Add(a, uint32(hV))) = uint16(do)
	if do < V {
		dn = do
		goto cM
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = bE
	hW = bE
cH:
	hX = W + hW
	hY = i & dl
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(hX+hY<<1))))
	if hZ == 0 {
		goto ag
	}
	h0 = hZ
	h1 = hY
cO:
	h2 = h0 & 65535
	qj = *(*int32)(unsafe.Add(a, uint32(W+hP+-4+h2*12)))
	if qj == i {
		goto cP
	}
	h3 = 1
	h4 = (h1 + h3) & dl
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(hX+h4<<(uint(h3)%32)))))
	if h5 == 0 {
		goto ag
	}
	h0 = h5
	h1 = h4
	goto cO
ah:
	if dp == 0 {
		goto f
	}
	qk = *(*int32)(unsafe.Add(a, _consts[54]))
	bF = dp
	h6 = qk
	goto af
cI:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>3))+uint32(_consts[55]))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(hQ<<1)+uint32(_consts[27]))))
	dm = hQ * 12
	X = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[28])))
	qc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[29])))
	if uint32(qc) <= uint32(X) {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[28]))) = X + bD
	qd = 0
	qe = *(*int32)(unsafe.Add(a, _consts[30]))
	qf = 254
	*(*uint8)(unsafe.Add(a, uint32(qe+int32(uint32(X)>>4)))) = uint8(qf)
	if bD == qd {
		aR = X
		goto B
	}
	base.MemoryFill(m, W+X, int32(0), bD)
	aR = X
	goto B
cQ:
	qg = Fn10019(m, bD, 0)
	a = m.M
	aR = qg
	goto B
cJ:
	bE = aR
	goto cK
ag:
	dp = 0
	goto ah
cP:
	dp = h2
	goto ah
cl:
	h9 = -2147483648
	goto cm
cn:
	ia = 0
	goto co
cR:
	qy = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ih = c + qy
	ii = I << 3
	l5 = int64(*(*uint8)(unsafe.Add(a, uint32(ih+I+ii&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l5
	tF = *(*float64)(unsafe.Add(a, uint32(ih+ii+I&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = tF
	goto b
ci:
	qw = m.G0
	j = qw - 48
	m.G0 = j
	qx = *(*int32)(unsafe.Add(a, _consts[1]))
	ig = qx + (ds + dt)
	lh = *(*float64)(unsafe.Add(a, uint32(ig)+8))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(ig)+17)))
	if ay != 58 {
		goto cS
	}
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ay
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = lh
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ay
	eR = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = eR
	*(*int64)(unsafe.Add(a, uint32(j))) = eR
	Fn10127(m, j+32, j)
	a = m.M
	l3 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l4
cT:
	m.G0 = j + 48
	goto b
ch:
	qq = 0
	qr = *(*int32)(unsafe.Add(a, _consts[54]))
	qs = *(*int32)(unsafe.Add(a, uint32(c+qr+ib*24)+8))
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(c+qs+I*12+16))))
	if qt&1 == qq {
		goto cR
	}
	qu = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ic = qu
	id = I<<3 + I&-8 + 8
	goto cj
ck:
	lW = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = lZ
	Fn9881(m, l0, b+1280, b+1264)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	goto b
cS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*float64)(unsafe.Add(a, uint32(l0))) = lh
	goto cT
h:
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iJ == 5 {
		g = 0
		goto ai
	}
	tO = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = base.I32_trunc_sat_f64_u(tO)
	iK = 2147483647
	if uint32(dE) < uint32(iK) {
		goto cU
	}
	ad = iK
cV:
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	dF = *(*int32)(unsafe.Add(a, uint32(bO+dE)))
	if iJ != 67 {
		goto cW
	}
	iL = 1
	iM = dF << (uint(iL) % 32)
	if iL <= iM {
		goto cX
	}
	aY = 374761393
C:
	i8 = (int32(uint32(aY)>>15) ^ aY) * -2048144777
	i9 = (int32(uint32(i8)>>13) ^ i8) * -1028477379
	g = int32(uint32(i9)>>16) ^ i9
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = C
	ng = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = nj
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = be
	nk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = C
	dO = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if base.I32_wrap_i64(C) != 7 {
		goto c
	}
	lo = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ja = base.I32_trunc_sat_f64_u(lo)
	if ja == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	A = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = o + ja
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+6)))
	if bS != 0 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = lo
	ru = *(*int32)(unsafe.Add(a, uint32(ae)))
	dP = ru * 20
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jb = dP + aZ
	if base.I32_wrap_i64(w) != 5 {
		goto cZ
	}
	if dP < 1 {
		goto c
	}
	jc = base.I32_trunc_sat_f64_u(A)
	jd = 2147483647
	if uint32(jc) < uint32(jd) {
		goto c0
	}
	je = jd
c1:
	bT = aZ
c2:
	jf = o + bT
	rv = *(*int32)(unsafe.Add(a, uint32(jf+4)))
	if rv != je {
		goto c3
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(jf+18))))
	if rw&255 == 5 {
		af = bT
		goto o
	}
c3:
	jg = bT + 20
	if jg < jb {
		bT = jg
		goto c2
	}
c:
	if dO != 7 {
		goto c4
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fp
	nt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = nt
	j3 = base.I32_wrap_i64(fp)
	if j3 == 7 {
		goto aj
	}
	if j3 != 33 {
		goto c5
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nv
	Fn9297(m, b+1728, b+704)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
ak:
	nz = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nz
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cs
	if base.I32_wrap_i64(cs) != 0 {
		aC = cs
		goto al
	}
	sa = Fn9364(m)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(sa)
	aC = 7
al:
	lq = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if aC != 7 {
		goto am
	}
	if base.I32_trunc_sat_f64_u(lq) != 0 {
		goto am
	}
c6:
	ft = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
	goto b
c7:
	Fn10017(m, 42, 320)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cm = *(*float64)(unsafe.Add(a, uint32(l2)))
	if bf != 7 {
		aA = d
		cn = cm
		goto ao
	}
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		aA = d
		cn = cm
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	eZ = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eZ
	e0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e0
	mn = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mn
	Fn9293(m, b+1712, b+1088, b+1072)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	tI = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	mo = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	aA = mo
	cn = tI
ao:
	il = base.I32_wrap_i64(aA)
	if il != 5 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = cn
ap:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = mu
	if 11 < uint32(e+-80) {
		goto c9
	}
	mv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mv&4294967167 == 67 {
		goto da
	}
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e1
db:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bd
	my = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = my
	if base.I32_wrap_i64(bd) != 1 {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bd
	if bd == 1 {
		P = h
		goto dc
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mA
	Fn9067(m, b+1744, b+112)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	tJ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	P = tJ
dc:
	if base.F64_gt(P, float64(0)) == 0 {
		goto aq
	}
	if base.F64_le(P, float64(2.147483647e+09)) == 0 {
		goto aq
	}
	if base.F64_eq(P, base.F64_trunc(P)) != 0 {
		goto dd
	}
aq:
	if base.F64_ne(base.F64_sub(P, base.F64_trunc(P)), float64(0)) != 0 {
		goto D
	}
dd:
	co = float64(0)
	qS = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = du + l
	qT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(du+(qT-bH)+-4)))
	if bI < qS {
		r = co
		goto t
	}
	im = *(*int32)(unsafe.Add(a, uint32(Y)))
	if -1 < im {
		dx = im
		goto ar
	}
	if 83 <= uint32(e) {
		goto de
	}
	aS = 1
E:
	dv = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if -1 < dv {
		goto df
	}
	if bI < bH {
		r = co
		goto t
	}
	at = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bI-bH), base.F64_convert_i32_u(aS)))
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto as
	}
	dw = base.I32_trunc_sat_f64_s(at)
dg:
	if dw < 0 {
		r = co
		goto t
	}
	dx = dw
ar:
	r = base.F64_convert_i32_u(dx)
t:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto at
	}
	it = base.I32_trunc_sat_f64_s(r)
dh:
	if base.F64_ge(h, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(h, base.F64_convert_i32_s(it)) == 0 {
		goto D
	}
	aT = e & 255
	if 80 < aT {
		goto di
	}
	if aT == 67 {
		goto au
	}
	if aT != 72 {
		goto av
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto aw
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto aw
	}
	Z = base.I32_trunc_sat_f64_u(h)
dj:
	if 2147483646 < uint32(Z) {
		goto ax
	}
	if base.F64_ne(h, base.F64_convert_i32_u(Z)) != 0 {
		goto ax
	}
	u = b + 1744
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = iv + l
	qV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(qV) <= uint32(Z) {
		goto dk
	}
	qW = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	if uint32(Z) < uint32(qW) {
		goto dl
	}
dk:
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = e2
	*(*int64)(unsafe.Add(a, uint32(u))) = e2
k:
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	tL = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	aB = mQ
	cr = tL
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aB
	mR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mR
dm:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mT
	goto b
ay:
	tH = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	mm = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	li = tH
	C = mm
	goto an
dn:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ml
	Fn8778(m, b+1728, b+1120)
	a = m.M
	goto ay
G:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mj
	Fn9295(m, b+1728, b+1104)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto ay
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = cj
	goto G
bd:
	if e != 7 {
		goto do
	}
	if l != 0 {
		li = cj
		C = bc
		goto an
	}
	Fn10017(m, 42, 320)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	if d&4294967167 != 67 {
		goto H
	}
	qI = *(*int32)(unsafe.Add(a, _consts[1]))
	ik = qI + l
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+20)))
	if qJ&255 != 0 {
		goto H
	}
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eX
	eY = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eY
	mg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eX
	qK = Fn10130(m, b+1248, b+1232)
	a = m.M
	if qK == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	qL = *(*int32)(unsafe.Add(a, uint32(ik)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(qL)
	goto b
be:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = cl
	if ij&-129 == 67 {
		l8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = l8
		l9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = l9
		goto Q
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mb
	Fn9072(m, b+1728, b+1184)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto Q
do:
	if e == 0 {
		goto c7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = cj
	if uint32(e+-38) < 11 {
		goto G
	}
	switch e + -6 {
	case 0, 3:
		goto G
	default:
		goto dn
	}
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = cn
	if il&-129 == 67 {
		mp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mp
		mq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mq
		goto ap
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ms
	Fn9072(m, b+1728, b+1056)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	goto ap
c9:
	if 71 < e {
		goto dp
	}
	if e == 36 {
		goto I
	}
	if e == 67 {
		goto I
	}
	goto h
da:
	mw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mx
	Fn8938(m, b+1744, b+864)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	goto db
D:
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e5
	goto dm
de:
	if !(85 <= uint32(e)) {
		aS = 2
		goto E
	}
	if !(87 <= uint32(e)) {
		aS = 4
		goto E
	}
	if e == 90 {
		goto dq
	}
	in = 8
dr:
	if e == 89 {
		goto ds
	}
	io = in
dt:
	aS = io
	goto E
dq:
	in = 4
	goto dr
ds:
	io = 2
	goto dt
as:
	if base.F64_lt(at, float64(0)) != 0 {
		goto du
	}
	ip = 2147483647
dv:
	if base.F64_ne(at, at) != 0 {
		goto dw
	}
	iq = ip
dx:
	dw = iq
	goto dg
df:
	if dv*aS+bH <= bI {
		dx = dv
		goto ar
	}
	r = co
	goto t
du:
	ip = -2147483648
	goto dv
dw:
	iq = 0
	goto dx
at:
	if base.F64_lt(r, float64(0)) != 0 {
		goto dy
	}
	ir = 2147483647
dz:
	if base.F64_ne(r, r) != 0 {
		goto dA
	}
	is = ir
dB:
	it = is
	goto dh
dy:
	ir = -2147483648
	goto dz
dA:
	is = 0
	goto dB
av:
	mM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mP
	Fn9290(m, b+1744, b+16, b)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	goto k
dC:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto az
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto az
	}
	bJ = base.I32_trunc_sat_f64_u(h)
dD:
	e4 = 0
	lj = float64(0)
	if base.F64_ne(h, base.F64_convert_i32_u(bJ)) != 0 {
		aB = e4
		cr = lj
		goto F
	}
	ix = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ix != -1 {
		iE = ix
		goto dE
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mK
	iy = b + 96
	cp = float64(0)
	qZ = 0
	iz = *(*int32)(unsafe.Add(a, _consts[1]))
	tK = *(*float64)(unsafe.Add(a, uint32(iy)))
	bK = iz + base.I32_trunc_sat_f64_u(tK)
	q0 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(iz+(q0-bL)+-4)))
	if bM < qZ {
		z = cp
		goto u
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if -1 < iA {
		dB = iA
		goto aA
	}
	mL = *(*int64)(unsafe.Add(a, uint32(iy)+8))
	aU = base.I32_wrap_i64(mL)
	if 83 <= aU {
		goto dF
	}
	aV = 1
J:
	dz = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if -1 < dz {
		goto dG
	}
	if bM < bL {
		z = cp
		goto u
	}
	cq = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bM-bL), base.F64_convert_i32_u(aV)))
	if base.F64_gt(cq, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(cq, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	dA = base.I32_trunc_sat_f64_s(cq)
dH:
	if dA < 0 {
		z = cp
		goto u
	}
	dB = dA
aA:
	z = base.F64_convert_i32_u(dB)
u:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto aC
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto aC
	}
	iD = base.I32_trunc_sat_f64_s(z)
dI:
	iE = iD
dE:
	if uint32(iE) <= uint32(bJ) {
		aB = e4
		cr = lj
		goto F
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(du+q3+bJ)+4)))
	aB = 1
	cr = base.F64_convert_i32_u(q4)
	goto F
aw:
	if base.F64_gt(h, float64(0)) != 0 {
		goto dJ
	}
	iu = 0
dK:
	Z = iu
	goto dj
au:
	mB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mE
	Fn9060(m, b+1744, b+80, b+64)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	goto k
di:
	if aT == 81 {
		goto dC
	}
	if aT != 195 {
		goto av
	}
	goto au
dJ:
	iu = -1
	goto dK
ax:
	mF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mI
	Fn9290(m, b+1744, b+48, b+32)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	goto k
dl:
	qX = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	D = *(*int64)(unsafe.Add(a, uint32(iv+qX+Z<<3)))
	if D == 0 {
		e3 = 0
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = e3
		*(*int64)(unsafe.Add(a, uint32(u))) = e3
		goto k
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(u))) = D
		goto k
	}
	if D&4398046511104 != 0 {
		Fn9998(m, u, D)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto k
az:
	if base.F64_gt(h, float64(0)) != 0 {
		goto dL
	}
	iw = 0
dM:
	bJ = iw
	goto dD
dL:
	iw = -1
	goto dM
dF:
	if !(85 <= uint32(aU)) {
		aV = 2
		goto J
	}
	if !(87 <= uint32(aU)) {
		aV = 4
		goto J
	}
	if aU == 90 {
		goto dN
	}
	iB = 8
dO:
	if aU == 89 {
		goto dP
	}
	iC = iB
dQ:
	aV = iC
	goto J
dN:
	iB = 4
	goto dO
dP:
	iC = 2
	goto dQ
aB:
	q1 = Fn10005(m, cq)
	a = m.M
	dA = q1
	goto dH
dG:
	if dz*aV+bL <= bM {
		dB = dz
		goto aA
	}
	z = cp
	goto u
aC:
	q2 = Fn10005(m, z)
	a = m.M
	iD = q2
	goto dI
I:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ll = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 0
	iH = *(*int32)(unsafe.Add(a, _consts[1]))
	iI = *(*int32)(unsafe.Add(a, uint32(iH+l)))
	m8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = m9
	dD = Fn9209(m, b+1040)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	if dD == -1 {
		goto dR
	}
	if dD < iI {
		goto dS
	}
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fc
v:
	ln = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if base.I32_wrap_i64(fk) != 0 {
		goto dT
	}
	if base.I32_trunc_sat_f64_u(ln) == 0 {
		goto h
	}
dT:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	*(*float64)(unsafe.Add(a, uint32(l0))) = ln
	goto b
dp:
	if e == 195 {
		goto I
	}
	if e != 72 {
		goto h
	}
	mU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mV
	J = Fn9209(m, b+928)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	if J == -1 {
		goto dU
	}
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = dC + l
	q7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(q7) <= uint32(J) {
		goto h
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(q8) <= uint32(J) {
		goto h
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mW = *(*int64)(unsafe.Add(a, uint32(dC+q9+J<<3)))
	if mW == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(l)
	eB = base.F64_convert_i32_s(J)
	if -1 < J {
		ab = J
		goto dV
	}
	if base.F64_gt(eB, float64(0)) != 0 {
		goto dW
	}
	iF = 0
dX:
	ab = iF
dV:
	if 2147483646 < uint32(ab) {
		goto aD
	}
	if base.F64_ne(eB, base.F64_convert_i32_u(ab)) != 0 {
		goto aD
	}
	ra = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ra) <= uint32(ab) {
		goto dY
	}
	rb = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(ab) < uint32(rb) {
		goto dZ
	}
dY:
	e6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e6
w:
	mX = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mY
d0:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m3
	goto b
dU:
	re = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if re != 195 {
		goto h
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = m5
	ac = b + 1744
	bN = b + 880
	rf = m.G0
	p = rf - 48
	m.G0 = p
	rg = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if rg == 195 {
		goto d1
	}
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
aE:
	m.G0 = p + 48
	tN = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(tN, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	rk = *(*int32)(unsafe.Add(a, _consts[1]))
	rl = *(*int32)(unsafe.Add(a, uint32(rk+l)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(rl)
	goto b
dW:
	iF = -1
	goto dX
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = eB
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e8
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e8
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = m1
	Fn9290(m, b+1584, b+912, b+896)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	goto d0
dZ:
	rc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	E = *(*int64)(unsafe.Add(a, uint32(dC+rc+ab<<3)))
	if E == 0 {
		e7 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e7
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e7
		goto w
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = E
		goto w
	}
	if E&4398046511104 != 0 {
		iG = b + 1744
		*(*int64)(unsafe.Add(a, uint32(iG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(iG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto w
d1:
	rh = *(*int32)(unsafe.Add(a, _consts[1]))
	tM = *(*float64)(unsafe.Add(a, uint32(bN)))
	ri = *(*int32)(unsafe.Add(a, uint32(rh+base.I32_trunc_sat_f64_u(tM))))
	if ri != 6 {
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(ac))) = 0
		goto aE
	}
	e9 = 195
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = e9
	fa = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fa
	m6 = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = m7
	*(*int64)(unsafe.Add(a, uint32(p))) = fa
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = e9
	rj = Fn10130(m, p+16, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	if rj != 0 {
		goto d2
	}
	lk = float64(0)
d3:
	*(*float64)(unsafe.Add(a, uint32(ac))) = lk
	goto aE
d2:
	lk = float64(1)
	goto d3
dR:
	if base.I32_wrap_i64(fb) != 195 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fb
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = ll
	rp = *(*int32)(unsafe.Add(a, uint32(iH+base.I32_trunc_sat_f64_u(ll))))
	if rp != 6 {
		goto K
	}
	fh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fh
	ne = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nf
	fi = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fh
	rq = Fn10130(m, b+960, b+944)
	a = m.M
	if rq == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(iI)
	goto v
dS:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(l)
	lm = base.F64_convert_i32_s(dD)
	if e != 195 {
		goto d4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = lm
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fd
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fe
	na = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fe
	nb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = nb
	Fn9060(m, b+1728, b+992, b+976)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto v
d4:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = lm
	ff = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ff
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fg
	nc = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fg
	nd = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nd
	Fn9060(m, b+1728, b+1024, b+1008)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	goto v
K:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fj
	goto v
cU:
	ad = dE
	goto cV
cW:
	dL = ad + dF
	if dF < 4 {
		bR = ad
		dM = 374761393
		goto d5
	}
	bQ = ad
	i2 = 374761393
d6:
	i3 = bQ + 4
	rs = *(*int32)(unsafe.Add(a, uint32(bO+4+bQ)))
	i4 = base.I32_rotl(rs*-1028477379+i2, int32(17)) * 668265263
	if bQ+8 <= dL {
		bQ = i3
		i2 = i4
		goto d6
	}
	bR = i3
	dM = i4
d5:
	if dL == bR {
		dN = dM
		goto d7
	}
	rt = *(*int32)(unsafe.Add(a, uint32(bO+bR)+4))
	i5 = -1
	dN = base.I32_rotl(rt&int32(int64(i5<<(uint((dL-bR)<<3)%32))^int64(i5))*-1028477379+dM, int32(17)) * 668265263
d7:
	i6 = (int32(uint32(dN)>>15) ^ dN) * -2048144777
	i7 = (int32(uint32(i6)>>13) ^ i6) * -1028477379
	g = int32(uint32(i7)>>16) ^ i7
	goto ai
cX:
	iN = iM + ad
	iO = 0
	iP = iO
	dG = iO
	aW = ad + 2
	dH = 374761393
d8:
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(bO+aW+2))))
	iR = int32(int64(iQ&255<<(uint(dG)%32)) | int64(iP))
	iS = dG + 8
	if iS != 32 {
		dI = iR
		bP = iS
		aX = dH
		goto d9
	}
	iT = 0
	dI = iT
	bP = iT
	aX = base.I32_rotl(iR*-1028477379+dH, int32(17)) * 668265263
d9:
	iU = int32(uint32(iQ) >> 8)
	if iU == 0 {
		dJ = dI
		dK = bP
		goto ea
	}
	iV = int32(int64(iU<<(uint(bP)%32)) | int64(dI))
	iW = bP + 8
	if iW == 32 {
		goto eb
	}
	dJ = iV
	dK = iW
ea:
	if iN <= aW {
		goto ec
	}
	iZ = dJ
	i0 = dK
	i1 = aX
ed:
	iP = iZ
	dG = i0
	aW = aW + 2
	dH = i1
	goto d8
ec:
	if dK == 0 {
		aY = aX
		goto C
	}
	aY = base.I32_rotl(dJ*-1028477379+aX, int32(17)) * 668265263
	goto C
eb:
	iX = base.I32_rotl(iV*-1028477379+aX, int32(17)) * 668265263
	iY = 0
	if aW < iN {
		iZ = iY
		i0 = iY
		i1 = iX
		goto ed
	}
	aY = iX
	goto C
l:
	oW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oX
	goto b
ee:
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oV
	Fn9294(m, l0, b+160, b+144, b+128)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	goto b
i:
	oH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = oI
	L = y + -1
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	t4 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ci = aq + base.I32_trunc_sat_f64_u(t4)
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(ci)+6)))
	if k8 != 0 {
		goto ef
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	eA = L * 20
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(aq+ez+eA+16))))
	if tq&1 == 0 {
		goto eg
	}
	k9 = eA + 8
	la = ez
eh:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 6
	lb = *(*int32)(unsafe.Add(a, uint32(aq+k9+la)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(lb)
	if lb != 0 {
		goto ei
	}
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	*(*int64)(unsafe.Add(a, uint32(l0))) = fS
	goto b
ej:
	y = dZ + 1
	goto i
aF:
	if d8 != 0 {
		y = d8
		goto i
	}
	goto c
aG:
	if base.F64_lt(au, float64(0)) != 0 {
		goto ek
	}
	j1 = 2147483647
el:
	if base.F64_ne(au, au) != 0 {
		goto em
	}
	j2 = j1
en:
	d8 = j2
	goto aF
cY:
	if base.I32_wrap_i64(w) != 5 {
		goto eo
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if jz == 0 {
		goto c
	}
	rM = 0
	rN = *(*int32)(unsafe.Add(a, _consts[54]))
	rO = *(*int32)(unsafe.Add(a, uint32(o+rN+bS*24)+8))
	bY = rO + o + 17
	dZ = rM
ep:
	rP = *(*int32)(unsafe.Add(a, uint32(bY+-5)))
	if rP != base.I32_trunc_sat_f64_u(A) {
		goto eq
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if rQ&255 == 5 {
		goto ej
	}
eq:
	jA = dZ + 1
	if jz != jA {
		bY = bY + 12
		dZ = jA
		goto ep
	}
	goto c
o:
	if af == 0 {
		goto c
	}
	rL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	au = base.F64_add(base.F64_div(base.F64_convert_i32_s(af-rL), float64(20)), float64(1))
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto aG
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto aG
	}
	d8 = base.I32_trunc_sat_f64_s(au)
	goto aF
cZ:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if jh&8 != 0 {
		goto er
	}
	if dP < 1 {
		goto c
	}
	a0 = aZ
es:
	dQ = o + a0
	rx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if rx != g {
		goto et
	}
	ji = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	if ji == base.I32_trunc_sat_f64_u(A) {
		af = a0
		goto o
	}
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(dQ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(ji)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fl
	nl = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nm
	ry = Fn10130(m, b+768, b+752)
	a = m.M
	if ry != 0 {
		af = a0
		goto o
	}
et:
	jj = a0 + 20
	if jj < jb {
		a0 = jj
		goto es
	}
	goto c
c0:
	je = jc
	goto c1
er:
	if jh&32 == 0 {
		goto eu
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = no
	jk = b + 1744
	rz = 0
	jl = *(*int32)(unsafe.Add(a, _consts[1]))
	tP = *(*float64)(unsafe.Add(a, uint32(b+816)))
	bU = jl + base.I32_trunc_sat_f64_u(tP)
	rA = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	dR = jl + rA
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+19)))
	bV = dS & 31
	jm = *(*int32)(unsafe.Add(a, uint32(bU)))
	jn = int32(1) << (uint(dS) % 32)
	if jn < 16 {
		bW = rz
		goto aH
	}
	if 15 < uint32(bV) {
		goto ev
	}
	ba = base.F64_convert_i32_u(int32(5) << (uint(bV) % 32))
ew:
	if base.F64_gt(ba, float64(-2.147483649e+09)) == 0 {
		goto aI
	}
	if base.F64_lt(ba, float64(2.147483648e+09)) == 0 {
		goto aI
	}
	bW = base.I32_trunc_sat_f64_s(ba)
aH:
	dT = int32(int64(dR) + int64(int32(20)<<(uint(dS)%32)))
	if bW == 0 {
		goto ex
	}
	base.MemoryFill(m, dT, int32(0), bW)
ex:
	if jm < 1 {
		goto ey
	}
	bX = 0
ez:
	rC = *(*int32)(unsafe.Add(a, uint32(dR+bX*20)))
	jo = rC
eA:
	a1 = jo & int32(int64(int32(2)<<(uint(bV)%32))+int64(int32(-1)))
	if jn < 32769 {
		goto eB
	}
	jp = 2
	jq = dT + int32(uint32(a1)>>(uint(jp)%32))*20 + a1<<(uint(jp)%32)&12
	rD = *(*int32)(unsafe.Add(a, uint32(jq)))
	if rD != 0 {
		goto aJ
	}
	jr = bX + 1
	*(*int32)(unsafe.Add(a, uint32(jq))) = jr
	dU = jr
eC:
	if dU != jm {
		bX = dU
		goto ez
	}
ey:
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(jk))) = fm
	*(*int64)(unsafe.Add(a, uint32(jk)+8)) = fm
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	rG = rF & 223
	*(*uint8)(unsafe.Add(a, uint32(bU)+4)) = uint8(rG)
eu:
	ju = o + aZ
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+19)))
	jv = int32(int64(ju) + int64(int32(20)<<(uint(dV)%32)))
	jw = g
eD:
	a2 = jw & int32(int64(int32(2)<<(uint(dV)%32))+int64(int32(-1)))
	if int32(1)<<(uint(dV)%32) < 32769 {
		goto eE
	}
	jx = 2
	rH = *(*int32)(unsafe.Add(a, uint32(jv+int32(uint32(a2)>>(uint(jx)%32))*20+a2<<(uint(jx)%32)&12)))
	dW = rH
eF:
	if dW == 0 {
		goto c
	}
	dX = aZ + -20 + dW*20
	dY = o + dX
	rJ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if rJ != g {
		goto eG
	}
	jy = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if jy == base.I32_trunc_sat_f64_u(A) {
		af = dX
		goto o
	}
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(dY)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(jy)
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fn
	np = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nq
	rK = Fn10130(m, b+800, b+784)
	a = m.M
	if rK != 0 {
		af = dX
		goto o
	}
eG:
	jw = a2 + 1
	goto eD
aI:
	rB = Fn10005(m, ba)
	a = m.M
	bW = rB
	goto aH
ev:
	ba = base.F64_convert_i32_s(int32(10) << (uint(bV) % 32))
	goto ew
eH:
	jt = bX + 1
	*(*uint16)(unsafe.Add(a, uint32(js))) = uint16(jt)
	dU = jt
	goto eC
aJ:
	jo = a1 + 1
	goto eA
eB:
	js = dT + a1>>3*20 + a1<<1&14
	rE = int32(*(*uint16)(unsafe.Add(a, uint32(js))))
	if rE == 0 {
		goto eH
	}
	goto aJ
eE:
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(jv+a2>>3*20+a2<<1&14))))
	dW = rI
	goto eF
eo:
	if bS == 1 {
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, _consts[54]))
	jC = bS * 24
	jD = jB + jC
	jE = o + jD
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(jE)+6)))
	if 11 < uint32(ag) {
		goto eI
	}
	if ag == 0 {
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(jE)+8))
	d0 = o + rR + 8
	d1 = 0
eJ:
	rS = *(*int32)(unsafe.Add(a, uint32(d0)))
	if rS == g {
		goto eK
	}
	jF = d1 + 1
	if ag != jF {
		d0 = d0 + 12
		d1 = jF
		goto eJ
	}
	goto c
aK:
	r3 = *(*int32)(unsafe.Add(a, uint32(o+jY+jC)+8))
	jZ = o + r3 + b3*12
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if j0 == base.I32_trunc_sat_f64_u(A) {
		y = b3
		goto i
	}
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(jZ+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(j0)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fo
	nr = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ns
	r4 = Fn10130(m, b+848, b+832)
	a = m.M
	if r4 == 0 {
		goto c
	}
	y = b3
	goto i
eK:
	jY = jB
	b3 = d1 + 1
	goto aK
eI:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = ah + jD
	jG = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	bZ = 32
eL:
	b0 = bZ << 1
	if bZ < ag<<1 {
		bZ = b0
		goto eL
	}
	d3 = bZ + -1
	if jG != 0 {
		jO = jG
		goto eM
	}
	if uint32(b0) < 8193 {
		goto eN
	}
	rT = Fn10019(m, b0, 0)
	a = m.M
	a3 = rT
L:
	jJ = 2147483647
	if uint32(a3) < uint32(jJ) {
		goto eO
	}
	b2 = jJ
eP:
	if ag < 1 {
		goto eQ
	}
	d5 = 0
eR:
	rZ = *(*int32)(unsafe.Add(a, uint32(ah+jH+8+d5*12)))
	jK = rZ
eS:
	jL = jK & d3
	jM = 1
	jN = ah + b2 + jL<<(uint(jM)%32)
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(jN))))
	if r0 != 0 {
		jK = jL + jM
		goto eS
	}
	d6 = d5 + 1
	*(*uint16)(unsafe.Add(a, uint32(jN))) = uint16(d6)
	if d6 < ag {
		d5 = d6
		goto eR
	}
eQ:
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = b2
	jO = b2
eM:
	jP = ah + jO
	jQ = g & d3
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(jP+jQ<<1))))
	if jR == 0 {
		goto aL
	}
	jS = jR
	jT = jQ
eT:
	jU = jS & 65535
	r1 = *(*int32)(unsafe.Add(a, uint32(ah+jH+-4+jU*12)))
	if r1 == g {
		goto eU
	}
	jV = 1
	jW = (jT + jV) & d3
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(jP+jW<<(uint(jV)%32)))))
	if jX == 0 {
		goto aL
	}
	jS = jX
	jT = jW
	goto eT
aM:
	if d7 == 0 {
		goto c
	}
	r2 = *(*int32)(unsafe.Add(a, _consts[54]))
	jY = r2
	b3 = d7
	goto aK
eN:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b0)>>3))+uint32(_consts[55]))))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(jI<<1)+uint32(_consts[27]))))
	d4 = jI * 12
	ai = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[28])))
	rU = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[29])))
	if uint32(rU) <= uint32(ai) {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[28]))) = ai + b1
	rV = 0
	rW = *(*int32)(unsafe.Add(a, _consts[30]))
	rX = 254
	*(*uint8)(unsafe.Add(a, uint32(rW+int32(uint32(ai)>>4)))) = uint8(rX)
	if b1 == rV {
		a3 = ai
		goto L
	}
	base.MemoryFill(m, ah+ai, int32(0), b1)
	a3 = ai
	goto L
eV:
	rY = Fn10019(m, b1, 0)
	a = m.M
	a3 = rY
	goto L
eO:
	b2 = a3
	goto eP
aL:
	d7 = 0
	goto aM
eU:
	d7 = jU
	goto aM
ek:
	j1 = -2147483648
	goto el
em:
	j2 = 0
	goto en
am:
	if g != 212292208 {
		goto aN
	}
	fu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fu
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nK
	fv = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fu
	sj = Fn10130(m, b+672, b+656)
	a = m.M
	if sj == 0 {
		goto aN
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nM
	goto b
c4:
	if C == 0 {
		goto eW
	}
	if C != 7 {
		goto aO
	}
	tR = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.I32_trunc_sat_f64_u(tR) != 0 {
		goto aO
	}
eW:
	Fn9435(m, b+1696, dO)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
eX:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if fs == 0 {
		goto c6
	}
	aC = fs
	goto al
aj:
	r8 = *(*int32)(unsafe.Add(a, _consts[1]))
	tQ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	j4 = r8 + base.I32_trunc_sat_f64_u(tQ)
	ny = int64(*(*uint8)(unsafe.Add(a, uint32(j4)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ny
	r9 = *(*int32)(unsafe.Add(a, uint32(j4)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(r9)
	goto ak
c5:
	nw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nx
	Fn9295(m, b+1744, b+688)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if r7 == 7 {
		goto aj
	}
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fq
	goto ak
aO:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fr
	nA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = nA
	j5 = base.I32_wrap_i64(fr)
	if j5 == 7 {
		goto aP
	}
	if j5 != 33 {
		goto eY
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nC
	Fn9297(m, b+1728, b+736)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	tS = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	ct = nD
	lp = tS
eZ:
	if base.I32_wrap_i64(ct) == 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = lp
e0:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nI
	goto eX
aQ:
	Fn9435(m, b+1744, dO)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	goto e0
aP:
	sg = *(*int32)(unsafe.Add(a, _consts[1]))
	tT = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	j6 = sg + base.I32_trunc_sat_f64_u(tT)
	nG = int64(*(*uint8)(unsafe.Add(a, uint32(j6)+5)))
	sh = *(*int32)(unsafe.Add(a, uint32(j6)+8))
	ct = nG
	lp = base.F64_convert_i32_s(sh)
	goto eZ
eY:
	nE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nF
	Fn9295(m, b+1744, b+720)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	sf = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if sf != 7 {
		goto aQ
	}
	goto aP
aN:
	if base.I32_wrap_i64(aC) == 33 {
		goto ee
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = aC
	av = lq
e1:
	b4 = base.I32_wrap_i64(cu)
	if b4 == 7 {
		cx = cu
		eD = av
		goto aR
	}
	if b4 == 36 {
		goto e2
	}
	if b4 != 72 {
		goto g
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nO
	K = Fn9209(m, b+464)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	if K == -1 {
		goto e3
	}
	d9 = base.I32_trunc_sat_f64_u(av)
	ea = f + d9
	sl = *(*int32)(unsafe.Add(a, uint32(ea)))
	if uint32(sl) <= uint32(K) {
		goto g
	}
	sm = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if uint32(sm) <= uint32(K) {
		goto g
	}
	sn = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	nP = *(*int64)(unsafe.Add(a, uint32(f+sn+K<<3)))
	if nP == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(d9)
	eC = base.F64_convert_i32_s(K)
	if -1 < K {
		aj = K
		goto e4
	}
	if base.F64_gt(eC, float64(0)) != 0 {
		goto e5
	}
	j7 = 0
e6:
	aj = j7
e4:
	if 2147483646 < uint32(aj) {
		goto aS
	}
	if base.F64_ne(eC, base.F64_convert_i32_u(aj)) != 0 {
		goto aS
	}
	v = b + 1664
	j8 = *(*int32)(unsafe.Add(a, _consts[1]))
	eb = j8 + d9
	so = *(*int32)(unsafe.Add(a, uint32(eb)))
	if uint32(so) <= uint32(aj) {
		goto e7
	}
	sp = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if uint32(aj) < uint32(sp) {
		goto e8
	}
e7:
	fw = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = fw
	*(*int64)(unsafe.Add(a, uint32(v))) = fw
p:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nU
	goto b
e9:
	y = ep + 1
	goto i
M:
	fR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fR
	*(*int64)(unsafe.Add(a, uint32(l0))) = fR
	goto b
aR:
	ee = base.I32_trunc_sat_f64_u(eD)
	if cx != 7 {
		goto fa
	}
	if ee == 0 {
		goto M
	}
fa:
	if ee == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	B = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	al = f + ee
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(al)+6)))
	if b6 != 0 {
		goto fb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = eD
	sH = *(*int32)(unsafe.Add(a, uint32(al)))
	ef = sH * 20
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	kc = ef + a4
	if base.I32_wrap_i64(x) != 5 {
		goto fc
	}
	if ef < 1 {
		goto d
	}
	kd = base.I32_trunc_sat_f64_u(B)
	ke = 2147483647
	if uint32(kd) < uint32(ke) {
		goto fd
	}
	kf = ke
fe:
	b7 = a4
ff:
	kg = f + b7
	sI = *(*int32)(unsafe.Add(a, uint32(kg+4)))
	if sI != kf {
		goto fg
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(kg+18))))
	if sJ&255 == 5 {
		am = b7
		goto q
	}
fg:
	kh = b7 + 20
	if kh < kc {
		b7 = kh
		goto ff
	}
d:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fO
	or = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = or
	k4 = base.I32_wrap_i64(fO)
	if k4 == 7 {
		goto aT
	}
	if k4 != 33 {
		goto fh
	}
	os = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ot
	Fn9297(m, b+1728, b+240)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
aU:
	ox = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ox
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cy
	if base.I32_wrap_i64(cy) != 0 {
		cz = cy
		goto fi
	}
	Fn9435(m, b+1744, b4)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	oy = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oz
	t2 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	k6 = base.I32_trunc_sat_f64_u(av)
	if base.I32_trunc_sat_f64_u(t2) == k6 {
		goto fj
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	cz = oA
fi:
	if base.I32_wrap_i64(cz) == 33 {
		goto fk
	}
	t3 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fQ = cz
	eE = t3
	k7 = base.I32_trunc_sat_f64_u(av)
fl:
	if k7 != base.I32_trunc_sat_f64_u(eE) {
		cu = fQ
		av = eE
		goto e1
	}
	goto M
g:
	og = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = oh
	Fn9295(m, b+1744, b+400)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cw
	oi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oi
	if cw == 0 {
		goto M
	}
	tZ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	cx = cw
	eD = tZ
	goto aR
e2:
	ls = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	nZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1704)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	tW = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 0
	j9 = base.I32_trunc_sat_f64_u(tW)
	ka = *(*int32)(unsafe.Add(a, uint32(f+j9)))
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cv
	ec = Fn9209(m, b+640)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	if ec == -1 {
		goto fm
	}
	if ka <= ec {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(j9)
	lt = base.F64_convert_i32_s(ec)
	if nZ != 195 {
		goto fn
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = lt
	fB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fB
	fC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fC
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fC
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n2
	Fn9060(m, b+1632, b+592, b+576)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
N:
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fI
	lu = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if fJ != 1 {
		goto fo
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if n7 != 1 {
		goto l
	}
	tX = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_ne(lu, tX) != 0 {
		goto l
	}
	goto g
e3:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if ss != 195 {
		goto g
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nW
	ak = b + 1744
	b5 = b + 416
	st = m.G0
	q = st - 48
	m.G0 = q
	su = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if su == 195 {
		goto fp
	}
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(ak))) = 0
aV:
	m.G0 = q + 48
	tV = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(tV, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	sy = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(av))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(sy)
	goto b
e5:
	j7 = -1
	goto e6
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = eC
	fy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fy
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fy
	nS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nS
	Fn9290(m, b+1664, b+448, b+432)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	goto p
e8:
	sq = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	F = *(*int64)(unsafe.Add(a, uint32(j8+sq+aj<<3)))
	if F == 0 {
		fx = 0
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = fx
		*(*int64)(unsafe.Add(a, uint32(v))) = fx
		goto p
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(v))) = F
		goto p
	}
	if F&4398046511104 != 0 {
		Fn9998(m, v, F)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto p
fp:
	sv = *(*int32)(unsafe.Add(a, _consts[1]))
	tU = *(*float64)(unsafe.Add(a, uint32(b5)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv+base.I32_trunc_sat_f64_u(tU))))
	if sw != 6 {
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(ak))) = 0
		goto aV
	}
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = fz
	fA = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = fA
	nX = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = nY
	*(*int64)(unsafe.Add(a, uint32(q))) = fA
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fz
	sx = Fn10130(m, q+16, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	if sx != 0 {
		goto fq
	}
	lr = float64(0)
fr:
	*(*float64)(unsafe.Add(a, uint32(ak))) = lr
	goto aV
fq:
	lr = float64(1)
	goto fr
x:
	fH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fH
	goto N
fm:
	if base.I32_wrap_i64(cv) != 195 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = ls
	sC = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ls))))
	if sC != 6 {
		goto x
	}
	fF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fF
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n6
	fG = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fF
	sD = Fn10130(m, b+560, b+544)
	a = m.M
	if sD == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(ka)
	goto N
fn:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = lt
	fD = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fD
	fE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fE
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fE
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n4
	Fn9060(m, b+1632, b+624, b+608)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	goto N
fo:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	ed = base.I32_wrap_i64(fJ)
	if ed&-129 != 67 {
		goto fs
	}
	if kb&-129 == 67 {
		goto ft
	}
fs:
	if ed != kb {
		goto l
	}
	if ed != 4 {
		goto fu
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ob
	sE = Fn10146(m, b+528, b+512)
	a = m.M
	if sE != 0 {
		goto l
	}
	goto g
fu:
	tY = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.I32_trunc_sat_f64_u(lu) != base.I32_trunc_sat_f64_u(tY) {
		goto l
	}
	goto g
ft:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = of
	sF = Fn10130(m, b+496, b+480)
	a = m.M
	if sF != 0 {
		goto g
	}
	goto l
aW:
	if ey != 0 {
		y = ey
		goto i
	}
	goto d
aX:
	if base.F64_lt(aw, float64(0)) != 0 {
		goto fv
	}
	k2 = 2147483647
fw:
	if base.F64_ne(aw, aw) != 0 {
		goto fx
	}
	k3 = k2
fy:
	ey = k3
	goto aW
fb:
	if base.I32_wrap_i64(x) != 5 {
		goto fz
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if kA == 0 {
		goto d
	}
	sZ = 0
	s0 = *(*int32)(unsafe.Add(a, _consts[54]))
	s1 = *(*int32)(unsafe.Add(a, uint32(f+s0+b6*24)+8))
	cc = f + 17 + s1
	ep = sZ
fA:
	s2 = *(*int32)(unsafe.Add(a, uint32(cc+-5)))
	if s2 != base.I32_trunc_sat_f64_u(B) {
		goto fB
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if s3&255 == 5 {
		goto e9
	}
fB:
	kB = ep + 1
	if kA != kB {
		cc = cc + 12
		ep = kB
		goto fA
	}
	goto d
q:
	if am == 0 {
		goto d
	}
	sY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aw = base.F64_add(base.F64_div(base.F64_convert_i32_s(am-sY), float64(20)), float64(1))
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto aX
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto aX
	}
	ey = base.I32_trunc_sat_f64_s(aw)
	goto aW
fc:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ki&8 != 0 {
		goto fC
	}
	if ef < 1 {
		goto d
	}
	a5 = a4
fD:
	eg = f + a5
	sK = *(*int32)(unsafe.Add(a, uint32(eg)))
	if sK != g {
		goto fE
	}
	kj = *(*int32)(unsafe.Add(a, uint32(eg+4)))
	if kj == base.I32_trunc_sat_f64_u(B) {
		am = a5
		goto q
	}
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(eg+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(kj)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fK
	oj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ok
	sL = Fn10130(m, b+304, b+288)
	a = m.M
	if sL != 0 {
		am = a5
		goto q
	}
fE:
	kk = a5 + 20
	if kk < kc {
		a5 = kk
		goto fD
	}
	goto d
fd:
	kf = kd
	goto fe
fC:
	if ki&32 == 0 {
		goto fF
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = om
	kl = b + 1744
	sM = 0
	km = *(*int32)(unsafe.Add(a, _consts[1]))
	t0 = *(*float64)(unsafe.Add(a, uint32(b+352)))
	b8 = km + base.I32_trunc_sat_f64_u(t0)
	sN = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	eh = km + sN
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+19)))
	b9 = ei & 31
	kn = *(*int32)(unsafe.Add(a, uint32(b8)))
	ko = int32(1) << (uint(ei) % 32)
	if ko < 16 {
		ca = sM
		goto aY
	}
	if 15 < uint32(b9) {
		goto fG
	}
	bb = base.F64_convert_i32_u(int32(5) << (uint(b9) % 32))
fH:
	if base.F64_gt(bb, float64(-2.147483649e+09)) == 0 {
		goto aZ
	}
	if base.F64_lt(bb, float64(2.147483648e+09)) == 0 {
		goto aZ
	}
	ca = base.I32_trunc_sat_f64_s(bb)
aY:
	ej = int32(int64(eh) + int64(int32(20)<<(uint(ei)%32)))
	if ca == 0 {
		goto fI
	}
	base.MemoryFill(m, ej, int32(0), ca)
fI:
	if kn < 1 {
		goto fJ
	}
	cb = 0
fK:
	sP = *(*int32)(unsafe.Add(a, uint32(eh+cb*20)))
	kp = sP
fL:
	a6 = kp & int32(int64(int32(2)<<(uint(b9)%32))+int64(int32(-1)))
	if ko < 32769 {
		goto fM
	}
	kq = 2
	kr = ej + int32(uint32(a6)>>(uint(kq)%32))*20 + a6<<(uint(kq)%32)&12
	sQ = *(*int32)(unsafe.Add(a, uint32(kr)))
	if sQ != 0 {
		goto a0
	}
	ks = cb + 1
	*(*int32)(unsafe.Add(a, uint32(kr))) = ks
	ek = ks
fN:
	if ek != kn {
		cb = ek
		goto fK
	}
fJ:
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(kl))) = fL
	*(*int64)(unsafe.Add(a, uint32(kl)+8)) = fL
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+4)))
	sT = sS & 223
	*(*uint8)(unsafe.Add(a, uint32(b8)+4)) = uint8(sT)
fF:
	kv = f + a4
	el = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+19)))
	kw = int32(int64(kv) + int64(int32(20)<<(uint(el)%32)))
	kx = g
fO:
	a7 = kx & int32(int64(int32(2)<<(uint(el)%32))+int64(int32(-1)))
	if int32(1)<<(uint(el)%32) < 32769 {
		goto fP
	}
	ky = 2
	sU = *(*int32)(unsafe.Add(a, uint32(kw+int32(uint32(a7)>>(uint(ky)%32))*20+a7<<(uint(ky)%32)&12)))
	em = sU
fQ:
	if em == 0 {
		goto d
	}
	en = a4 + -20 + em*20
	eo = f + en
	sW = *(*int32)(unsafe.Add(a, uint32(eo)))
	if sW != g {
		goto fR
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if kz == base.I32_trunc_sat_f64_u(B) {
		am = en
		goto q
	}
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(eo)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(kz)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fM
	on = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oo
	sX = Fn10130(m, b+336, b+320)
	a = m.M
	if sX != 0 {
		am = en
		goto q
	}
fR:
	kx = a7 + 1
	goto fO
aZ:
	sO = Fn10005(m, bb)
	a = m.M
	ca = sO
	goto aY
fG:
	bb = base.F64_convert_i32_s(int32(10) << (uint(b9) % 32))
	goto fH
fS:
	ku = cb + 1
	*(*uint16)(unsafe.Add(a, uint32(kt))) = uint16(ku)
	ek = ku
	goto fN
a0:
	kp = a6 + 1
	goto fL
fM:
	kt = ej + a6>>3*20 + a6<<1&14
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(kt))))
	if sR == 0 {
		goto fS
	}
	goto a0
fP:
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(kw+a7>>3*20+a7<<1&14))))
	em = sV
	goto fQ
fz:
	if b6 == 1 {
		goto d
	}
	kC = *(*int32)(unsafe.Add(a, _consts[54]))
	kD = b6 * 24
	kE = kC + kD
	kF = f + kE
	an = int32(*(*uint16)(unsafe.Add(a, uint32(kF)+6)))
	if 11 < uint32(an) {
		goto fT
	}
	if an == 0 {
		goto d
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	eq = f + s4 + 8
	er = 0
fU:
	s5 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if s5 == g {
		goto fV
	}
	kG = er + 1
	if an != kG {
		eq = eq + 12
		er = kG
		goto fU
	}
	goto d
a1:
	tg = *(*int32)(unsafe.Add(a, uint32(f+kZ+kD)+8))
	k0 = f + tg + ch*12
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if k1 == base.I32_trunc_sat_f64_u(B) {
		y = ch
		goto i
	}
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(k0+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(k1)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fN
	op = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oq
	th = Fn10130(m, b+384, b+368)
	a = m.M
	if th == 0 {
		goto d
	}
	y = ch
	goto i
fV:
	kZ = kC
	ch = er + 1
	goto a1
fT:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	es = ao + kE
	kH = *(*int32)(unsafe.Add(a, uint32(es)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(es)+8))
	cd = 32
fW:
	ce = cd << 1
	if cd < an<<1 {
		cd = ce
		goto fW
	}
	et = cd + -1
	if kH != 0 {
		kP = kH
		goto fX
	}
	if uint32(ce) < 8193 {
		goto fY
	}
	s6 = Fn10019(m, ce, 0)
	a = m.M
	a8 = s6
O:
	kK = 2147483647
	if uint32(a8) < uint32(kK) {
		goto fZ
	}
	cg = kK
f0:
	if an < 1 {
		goto f1
	}
	ev = 0
f2:
	tc = *(*int32)(unsafe.Add(a, uint32(ao+kI+8+ev*12)))
	kL = tc
f3:
	kM = kL & et
	kN = 1
	kO = ao + cg + kM<<(uint(kN)%32)
	td = int32(*(*uint16)(unsafe.Add(a, uint32(kO))))
	if td != 0 {
		kL = kM + kN
		goto f3
	}
	ew = ev + 1
	*(*uint16)(unsafe.Add(a, uint32(kO))) = uint16(ew)
	if ew < an {
		ev = ew
		goto f2
	}
f1:
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = cg
	kP = cg
fX:
	kQ = ao + kP
	kR = g & et
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(kQ+kR<<1))))
	if kS == 0 {
		goto a2
	}
	kT = kS
	kU = kR
f4:
	kV = kT & 65535
	te = *(*int32)(unsafe.Add(a, uint32(ao+kI+-4+kV*12)))
	if te == g {
		goto f5
	}
	kW = 1
	kX = (kU + kW) & et
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(kQ+kX<<(uint(kW)%32)))))
	if kY == 0 {
		goto a2
	}
	kT = kY
	kU = kX
	goto f4
a3:
	if ex == 0 {
		goto d
	}
	tf = *(*int32)(unsafe.Add(a, _consts[54]))
	kZ = tf
	ch = ex
	goto a1
fY:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ce)>>3))+uint32(_consts[55]))))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(kJ<<1)+uint32(_consts[27]))))
	eu = kJ * 12
	ap = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[28])))
	s7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[29])))
	if uint32(s7) <= uint32(ap) {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[28]))) = ap + cf
	s8 = 0
	s9 = *(*int32)(unsafe.Add(a, _consts[30]))
	ta = 254
	*(*uint8)(unsafe.Add(a, uint32(s9+int32(uint32(ap)>>4)))) = uint8(ta)
	if cf == s8 {
		a8 = ap
		goto O
	}
	base.MemoryFill(m, ao+ap, int32(0), cf)
	a8 = ap
	goto O
f6:
	tb = Fn10019(m, cf, 0)
	a = m.M
	a8 = tb
	goto O
fZ:
	cg = a8
	goto f0
a2:
	ex = 0
	goto a3
f5:
	ex = kV
	goto a3
fv:
	k2 = -2147483648
	goto fw
fx:
	k3 = 0
	goto fy
aT:
	t1 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	k5 = f + base.I32_trunc_sat_f64_u(t1)
	ow = int64(*(*uint8)(unsafe.Add(a, uint32(k5)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ow
	tl = *(*int32)(unsafe.Add(a, uint32(k5)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(tl)
	goto aU
fh:
	ou = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ov
	Fn9295(m, b+1744, b+224)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	tk = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if tk == 7 {
		goto aT
	}
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fP
	goto aU
fj:
	to = Fn9364(m)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 7
	lv = base.F64_convert_i32_u(to)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = lv
	fQ = 7
	eE = lv
	k7 = k6
	goto fl
fk:
	oB = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oG
	Fn9294(m, l0, b+208, b+192, b+176)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	goto b
f7:
	tz = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ld = aq + tz
	le = L << 3
	oP = int64(*(*uint8)(unsafe.Add(a, uint32(ld+L+le&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oP
	t5 = *(*float64)(unsafe.Add(a, uint32(ld+le+L&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = t5
	goto b
eg:
	tx = m.G0
	k = tx - 48
	m.G0 = k
	ty = *(*int32)(unsafe.Add(a, _consts[1]))
	lc = ty + (ez + eA)
	lw = *(*float64)(unsafe.Add(a, uint32(lc)+8))
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(lc)+17)))
	if aD != 58 {
		goto f8
	}
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aD
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = lw
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = aD
	fT = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fT
	*(*int64)(unsafe.Add(a, uint32(k))) = fT
	Fn10127(m, k+32, k)
	a = m.M
	oN = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oO
f9:
	m.G0 = k + 48
	goto b
ef:
	tr = 0
	ts = *(*int32)(unsafe.Add(a, _consts[54]))
	tt = *(*int32)(unsafe.Add(a, uint32(aq+ts+k8*24)+8))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(aq+tt+L*12+16))))
	if tu&1 == tr {
		goto f7
	}
	tv = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	k9 = L<<3 + L&-8 + 8
	la = tv
	goto eh
ei:
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oM
	Fn9881(m, l0, b+272, b+256)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto b
f8:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*float64)(unsafe.Add(a, uint32(l0))) = lw
	goto f9
}
