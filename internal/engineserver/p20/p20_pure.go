package p20

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p19"
	"math"
	"unsafe"
)

func Fn89(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var eb, b, ec, ed, ee, ef, eg, eh, Z, a6, a7, a8, ei, ej, ek, el int32
	var aa, em, en, a9, l, ab, eo, ep, eq, er, ac, ba, bb, es, et, eu int32
	var ev, ew, ad, bc, bd, ex, ey, ez, eA, ae, be, bf, eB, eC, eD, eE int32
	var af, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ag, bt int32
	var bu, bv, bw, ah, bx, by, bz, bA, bB, U, bC, bD, bE, bF, bG, eF int32
	var eG, bH, eH, eI, eJ, eK, ai, bI, bJ, bK, eL, eM, bL, eN, eO, eP int32
	var eQ, aj, bM, bN, ak, eR, eS, bO, eT, eU, eV, eW, al, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, eX, eY, eZ, b2, b3, e0 int32
	var b4, b5, b6, am, b7, b8, b9, ca, an, cb, cc, cd, ce, cf, cg, ch int32
	var V, ci, cj, ck, cl, ao, cm, cn, co, cp, cq, cr, cs, W, ct, cu int32
	var cv, cw, cx, e1, e2, e3 int32
	var c, o, e4, e5, e6, e7, e8, e9, fa, cy, fb, fc, fd, s, ap, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, cz int64
	var fK, fL, fM, fN, fO, fP, fQ, cA, fR, fS, fT, fU, fV, fW, fX, cB int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var f8, t, cC, aq, cD, f9, cE, ga, cF, gb, p, u, v, cG, ar, cH float64
	var R, w, cI, as, cJ, S, x, cK, at, cL, T, y, cM, au, cN, cO float64
	var cP, z, cQ, av, cR, A, cS, aw, cT, cU, cV, B, cW, ax, cX, C float64
	var cY, ay, cZ, c0, az, c1, e, c2, aA, c3, c4, aB, c5, f, c6, aC float64
	var c7, c8, aD, c9, da, D, db, aE, dc, aF, g, dd, aG, de, df, aH float64
	var dg, dh, di, n, q, X, gc, E, dj, aI, dk, Y, gd, F, dl, aJ float64
	var dm, ge, G, dn, aK, do, dp, H, dq, aL, dr, I, ds, aM, dt, du float64
	var aN, dv, dw, J, dx, aO, dy, K, dz, aP, dA, r, gf, dB, aQ, dC float64
	var L, dD, aR, dE, h, dF, aS, dG, dH, aT, dI, i, dJ, aU, dK, dL float64
	var aV, dM, dN, dO, N, dP, aW, dQ, O, dR, aX, dS, j, dT, aY, dU float64
	var dV, aZ, dW, k, dX, a0, dY, dZ, a1, d0, d1, d2, P, d3, a2, d4 float64
	var Q, d5, a3, d6, d, d7, a4, d8, d9, a5, ea float64
	_ = es
	eb = m.G0
	b = eb - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ec-(b+576)) < 131073 {
		goto i
	}
	Fn465(m, b+576)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if o != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	f8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+base.I32_trunc_sat_f64_u(f8))))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ef)
	Z = b + 560
j:
	t = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
z:
	a8 = a7 & 3
	if o != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	f9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(f9))))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ej)
	aa = b + 560
k:
	cE = float64(0)
	ga = *(*float64)(unsafe.Add(a, uint32(aa)))
	cF = base.F64_sub(ga, base.F64_convert_i32_u(a8))
	if base.F64_gt(cF, cE) == 0 {
		n = l2
		q = cE
		goto B
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = s & 4294967295
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = base.I32_trunc_sat_f64_u(gb)
	l = en + a9
	ab = base.B2i32(s != 7) | base.B2i32(a9 != em) ^ 1
	p = l2
	u = float64(0)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = u
	if base.F64_ge(u, float64(0)) == 0 {
		goto b
	}
	if o != 195 {
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(u, base.F64_convert_i32_s(eo)) == 0 {
		goto b
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(u))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ep)
	ac = b + 544
l:
	v = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
E:
	es = base.B2i32(s == 0)
	if s == 0 {
		goto m
	}
	if ab != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	R = base.F64_add(u, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = R
	if base.F64_ge(R, float64(0)) == 0 {
		goto c
	}
	if ap != 195 {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(R, base.F64_convert_i32_s(et)) == 0 {
		goto c
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(R))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(eu)
	ad = b + 512
n:
	w = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
G:
	if s == 0 {
		goto o
	}
	if ab != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	S = base.F64_add(R, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = S
	if base.F64_ge(S, float64(0)) == 0 {
		goto d
	}
	if ap != 195 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(S, base.F64_convert_i32_s(ex)) == 0 {
		goto d
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(S))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ey)
	ae = b + 480
p:
	x = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
I:
	if s == 0 {
		goto q
	}
	if ab != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	T = base.F64_add(S, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = T
	if base.F64_ge(T, float64(0)) == 0 {
		goto e
	}
	if ap != 195 {
		goto e
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(T, base.F64_convert_i32_s(eB)) == 0 {
		goto e
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(T))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(eC)
	af = b + 448
r:
	y = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
K:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	cO = float64(3.432918353e+09)
	cP = base.F64_mul(base.F64_convert_i32_u(bd<<8&65280|bb&255), cO)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cP
	z = base.F64_mul(base.F64_convert_i32_u(int32(uint32(bh<<24|bf<<16&16711680)>>16)), cO)
	if base.F64_lt(z, float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
M:
	A = base.F64_add(cP, base.F64_convert_i32_s(bj<<16))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
O:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	bm = base.I32_rotl(bl, int32(15))
	cU = float64(4.61845907e+08)
	cV = base.F64_mul(base.F64_convert_i32_u(bm&65535), cU)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cV
	B = base.F64_mul(base.F64_convert_i32_u(int32(uint32(bm)>>16)), cU)
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
Q:
	C = base.F64_add(cV, base.F64_convert_i32_s(bo<<16))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
S:
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
U:
	ag = bs ^ bq
	e = base.F64_convert_i32_s(ag)
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		bv = ag
		bw = ag
		goto V
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bt = 0
		goto W
	}
	c2 = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), c2)), e)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto X
	}
	c3 = aA
Y:
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bu = 0
		goto Z
	}
	c4 = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), c4)), e)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto aa
	}
	c5 = aB
ab:
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c5))
Z:
	bv = bt
	bw = bu
V:
	ah = bv<<13 | int32(uint32(bw)>>19)
	f = base.F64_convert_i32_s(ah)
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) != 0 {
		bz = ah
		bA = ah
		goto ac
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		bx = 0
		goto ad
	}
	c6 = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), c6)), f)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto ae
	}
	c7 = aC
af:
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		by = 0
		goto ag
	}
	c8 = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), c8)), f)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto ah
	}
	c9 = aD
ai:
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
ag:
	bz = bx
	bA = by
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	da = base.F64_convert_i32_u(bz & 65535 * 5)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = da
	D = base.F64_add(da, base.F64_convert_i32_s(int32(uint32(bA)>>16)*327680))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
ak:
	aF = base.F64_add(T, float64(1))
	g = base.F64_convert_i32_s(U)
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		bE = U
		bF = U
		goto al
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bC = 0
		goto am
	}
	dd = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), dd)), g)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto an
	}
	de = aG
ao:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(de))
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bD = 0
		goto ap
	}
	df = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), df)), g)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto aq
	}
	dg = aH
ar:
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dg))
ap:
	bE = bC
	bF = bD
al:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	dh = base.F64_convert_i32_u(bE&65535 + 27492)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = dh
	di = base.F64_add(dh, base.F64_convert_i32_s(bF&-65536+-430702592))
	if base.F64_lt(aF, cF) != 0 {
		p = di
		u = aF
		goto C
	}
	n = di
	q = aF
B:
	bG = 0
	switch a8 {
	default:
		r = n
	case 1:
		ak = bG
		goto s
	case 2:
		bK = bG
		goto t
	case 3:
		goto as
	}
at:
	if o != 72 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	gf = *(*float64)(unsafe.Add(a, uint32(l1)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+base.I32_trunc_sat_f64_u(gf))))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(eY)
av:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
ax:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if f5 == 1 {
		b4 = b + 560
		goto ay
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = f7
	Fn773(m, b+432, b)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b4 = b + 432
ay:
	L = *(*float64)(unsafe.Add(a, uint32(b4)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto az
	}
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
aA:
	am = b6 ^ b3
	h = base.F64_convert_i32_s(am)
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) != 0 {
		b9 = am
		ca = am
		goto aB
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		b7 = 0
		goto aC
	}
	dF = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), dF)), h)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto aD
	}
	dG = aS
aE:
	b7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dG))
aC:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		b8 = 0
		goto aF
	}
	dH = float64(4.294967296e+09)
	aT = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), dH)), h)
	if base.F64_lt(aT, float64(0)) != 0 {
		goto aG
	}
	dI = aT
aH:
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
aF:
	b9 = b7
	ca = b8
aB:
	an = int32(uint32(ca)>>16) ^ b9
	i = base.F64_convert_i32_s(an)
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) != 0 {
		cd = an
		ce = an
		goto aI
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		cb = 0
		goto aJ
	}
	dJ = float64(4.294967296e+09)
	aU = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), dJ)), i)
	if base.F64_lt(aU, float64(0)) != 0 {
		goto aK
	}
	dK = aU
aL:
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dK))
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		cc = 0
		goto aM
	}
	dL = float64(4.294967296e+09)
	aV = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), dL)), i)
	if base.F64_lt(aV, float64(0)) != 0 {
		goto aN
	}
	dM = aV
aO:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dM))
aM:
	cd = cb
	ce = cc
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	dN = float64(2.246822507e+09)
	dO = base.F64_mul(base.F64_convert_i32_u(cd&65535), dN)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = dO
	N = base.F64_mul(base.F64_convert_i32_u(int32(uint32(ce)>>16)), dN)
	if base.F64_lt(N, float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
aQ:
	O = base.F64_add(dO, base.F64_convert_i32_s(cg<<16))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
aS:
	j = base.F64_convert_i32_s(V)
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) != 0 {
		ck = V
		cl = V
		goto aT
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ci = 0
		goto aU
	}
	dT = float64(4.294967296e+09)
	aY = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), dT)), j)
	if base.F64_lt(aY, float64(0)) != 0 {
		goto aV
	}
	dU = aY
aW:
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dU))
aU:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		cj = 0
		goto aX
	}
	dV = float64(4.294967296e+09)
	aZ = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), dV)), j)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto aY
	}
	dW = aZ
aZ:
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dW))
aX:
	ck = ci
	cl = cj
aT:
	ao = int32(uint32(cl)>>13) ^ ck
	k = base.F64_convert_i32_s(ao)
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) != 0 {
		co = ao
		cp = ao
		goto a0
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		cm = 0
		goto a1
	}
	dX = float64(4.294967296e+09)
	a0 = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), dX)), k)
	if base.F64_lt(a0, float64(0)) != 0 {
		goto a2
	}
	dY = a0
a3:
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dY))
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		cn = 0
		goto a4
	}
	dZ = float64(4.294967296e+09)
	a1 = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), dZ)), k)
	if base.F64_lt(a1, float64(0)) != 0 {
		goto a5
	}
	d0 = a1
a6:
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d0))
a4:
	co = cm
	cp = cn
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	d1 = float64(3.266489909e+09)
	d2 = base.F64_mul(base.F64_convert_i32_u(co&65535), d1)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = d2
	P = base.F64_mul(base.F64_convert_i32_u(int32(uint32(cp)>>16)), d1)
	if base.F64_lt(P, float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
a8:
	Q = base.F64_add(d2, base.F64_convert_i32_s(cr<<16))
	if base.F64_lt(base.F64_abs(Q), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	d = base.F64_convert_i32_s(W)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = d
	ct = base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18))
	if ct != 0 {
		cv = W
		goto bb
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		cu = 0
		goto bc
	}
	d7 = float64(4.294967296e+09)
	a4 = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), d7)), d)
	if base.F64_lt(a4, float64(0)) != 0 {
		goto bd
	}
	d8 = a4
be:
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d8))
bc:
	cv = cu
bb:
	if ct != 0 {
		cx = W
		goto bf
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		cw = 0
		goto bg
	}
	d9 = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), d9)), d)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto bh
	}
	ea = a5
bi:
	cw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ea))
bg:
	cx = cw
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(cx)>>16) ^ cv)
	m.G0 = b + 2624
	return
a:
	return
x:
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e5
	Fn1299(m, b+560, b+416)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if e6 == 1 {
		Z = b + 560
		goto j
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e8
	Fn773(m, b+432, b+400)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Z = b + 432
	goto j
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		a6 = 0
		goto bj
	}
	cC = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cC)), t)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto bk
	}
	cD = aq
bl:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
bj:
	a7 = a6
	goto z
bk:
	cD = base.F64_add(aq, cC)
	goto bl
A:
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fa
	Fn1299(m, b+432, b+384)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cy
	fb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fb
	if cy == 1 {
		aa = b + 560
		goto k
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fd
	Fn773(m, b+432, b+368)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aa = b + 432
	goto k
q:
	Fn1983(m, 42, 73624)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1983(m, 42, 73624)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1983(m, 42, 73624)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fh
	Fn1307(m, b+544, b+352, b+336)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if fi == 1 {
		ac = b + 544
		goto l
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fk
	Fn773(m, b+432, b+320)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ac = b + 432
	goto l
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		ba = 0
		goto bm
	}
	cG = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cG)), v)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto bn
	}
	cH = ar
bo:
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
bm:
	bb = ba
	goto E
bn:
	cH = base.F64_add(ar, cG)
	goto bo
c:
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fo
	Fn1307(m, b+512, b+304, b+288)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if fp == 1 {
		ad = b + 512
		goto n
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fr
	Fn773(m, b+432, b+272)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ad = b + 432
	goto n
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bc = 0
		goto bp
	}
	cI = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), cI)), w)
	if base.F64_lt(as, float64(0)) != 0 {
		goto bq
	}
	cJ = as
br:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cJ))
bp:
	bd = bc
	goto G
bq:
	cJ = base.F64_add(as, cI)
	goto br
d:
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fv
	Fn1307(m, b+480, b+256, b+240)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if fw == 1 {
		ae = b + 480
		goto p
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fy
	Fn773(m, b+432, b+224)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ae = b + 432
	goto p
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		be = 0
		goto bs
	}
	cK = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cK)), x)
	if base.F64_lt(at, float64(0)) != 0 {
		goto bt
	}
	cL = at
bu:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
bs:
	bf = be
	goto I
bt:
	cL = base.F64_add(at, cK)
	goto bu
e:
	fz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fC
	Fn1307(m, b+448, b+208, b+192)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if fD == 1 {
		af = b + 448
		goto r
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fF
	Fn773(m, b+432, b+176)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	af = b + 432
	goto r
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		bg = 0
		goto bv
	}
	cM = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), cM)), y)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bw
	}
	cN = au
bx:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cN))
bv:
	bh = bg
	goto K
bw:
	cN = base.F64_add(au, cM)
	goto bx
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		bi = 0
		goto by
	}
	cQ = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), cQ)), z)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bz
	}
	cR = av
bA:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
by:
	bj = bi
	goto M
bz:
	cR = base.F64_add(av, cQ)
	goto bA
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		bk = 0
		goto bB
	}
	cS = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), cS)), A)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto bC
	}
	cT = aw
bD:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
bB:
	bl = bk
	goto O
bC:
	cT = base.F64_add(aw, cS)
	goto bD
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bn = 0
		goto bE
	}
	cW = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), cW)), B)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bF
	}
	cX = ax
bG:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
bE:
	bo = bn
	goto Q
bF:
	cX = base.F64_add(ax, cW)
	goto bG
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bp = 0
		goto bH
	}
	cY = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), cY)), C)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto bI
	}
	cZ = ay
bJ:
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
bH:
	bq = bp
	goto S
bI:
	cZ = base.F64_add(ay, cY)
	goto bJ
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		br = 0
		goto bK
	}
	c0 = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), c0)), p)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bL
	}
	c1 = az
bM:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
bK:
	bs = br
	goto U
bL:
	c1 = base.F64_add(az, c0)
	goto bM
X:
	c3 = base.F64_add(aA, c2)
	goto Y
aa:
	c5 = base.F64_add(aB, c4)
	goto ab
ae:
	c7 = base.F64_add(aC, c6)
	goto af
ah:
	c9 = base.F64_add(aD, c8)
	goto ai
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		bB = 0
		goto bN
	}
	db = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), db)), D)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bO
	}
	dc = aE
bP:
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
bN:
	U = bB
	goto ak
bO:
	dc = base.F64_add(aE, db)
	goto bP
an:
	de = base.F64_add(aG, dd)
	goto ao
aq:
	dg = base.F64_add(aH, df)
	goto ar
s:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = q
	if base.F64_ge(q, float64(0)) == 0 {
		goto f
	}
	if o != 195 {
		goto f
	}
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[1]))
	ge = *(*float64)(unsafe.Add(a, uint32(l1)))
	bO = eS + base.I32_trunc_sat_f64_u(ge)
	eT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if base.F64_lt(q, base.F64_convert_i32_s(eT)) == eR {
		goto f
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bO+base.I32_trunc_sat_f64_u(q))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(eU)
	al = b + 544
u:
	G = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto bQ
	}
	bQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
bR:
	dp = float64(3.432918353e+09)
	H = base.F64_mul(base.F64_convert_i32_u(int32(uint32(ak)>>16)), dp)
	if base.F64_lt(H, float64(9.223372036854776e+18)) == 0 {
		goto bS
	}
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
bT:
	I = base.F64_add(base.F64_mul(base.F64_convert_i32_u(bQ&255^ak&65535), dp), base.F64_convert_i32_s(bS<<16))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto bU
	}
	bU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
bV:
	bV = base.I32_rotl(bU, int32(15))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bW
	}
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bX:
	dw = float64(4.61845907e+08)
	J = base.F64_mul(base.F64_convert_i32_u(int32(uint32(bV)>>16)), dw)
	if base.F64_lt(J, float64(9.223372036854776e+18)) == 0 {
		goto bY
	}
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
bZ:
	K = base.F64_add(base.F64_mul(base.F64_convert_i32_u(bV&65535), dw), base.F64_convert_i32_s(bZ<<16))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto b0
	}
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
b1:
	r = base.F64_convert_i32_s(b1 ^ bX)
	goto at
t:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	Y = base.F64_add(q, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = Y
	if base.F64_ge(Y, float64(0)) == 0 {
		goto g
	}
	if o != 195 {
		goto g
	}
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	gd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = eM + base.I32_trunc_sat_f64_u(gd)
	eN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if base.F64_lt(Y, base.F64_convert_i32_s(eN)) == eL {
		goto g
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bL+base.I32_trunc_sat_f64_u(Y))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(eO)
	aj = b + 544
v:
	F = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto b2
	}
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
b3:
	ak = bN<<8&65280 | bK
	goto s
as:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	X = base.F64_add(q, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = X
	if base.F64_ge(X, float64(0)) == 0 {
		goto h
	}
	if o != 195 {
		goto h
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	gc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = eG + base.I32_trunc_sat_f64_u(gc)
	eH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if base.F64_lt(X, base.F64_convert_i32_s(eH)) == eF {
		goto h
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(X))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(eI)
	ai = b + 544
w:
	E = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto b4
	}
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
b5:
	bK = bJ << 16 & 16711680
	goto t
h:
	fG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fJ
	Fn1307(m, b+432, b+160, b+144)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cz
	fK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fK
	if cz == 1 {
		ai = b + 544
		goto w
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fM
	Fn773(m, b+432, b+128)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ai = b + 432
	goto w
b4:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		bI = 0
		goto b6
	}
	dj = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), dj)), E)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto b7
	}
	dk = aI
b8:
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dk))
b6:
	bJ = bI
	goto b5
b7:
	dk = base.F64_add(aI, dj)
	goto b8
g:
	fN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fQ
	Fn1307(m, b+432, b+112, b+96)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cA
	fR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fR
	if cA == 1 {
		aj = b + 544
		goto v
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	Fn773(m, b+432, b+80)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aj = b + 432
	goto v
b2:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		bM = 0
		goto b9
	}
	dl = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), dl)), F)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto ca
	}
	dm = aJ
cb:
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dm))
b9:
	bN = bM
	goto b3
ca:
	dm = base.F64_add(aJ, dl)
	goto cb
f:
	fU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fX
	Fn1307(m, b+432, b+64, b+48)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	fY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fY
	if cB == 1 {
		al = b + 544
		goto u
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	Fn773(m, b+432, b+32)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	al = b + 432
	goto u
bQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		bP = 0
		goto cc
	}
	dn = float64(4.294967296e+09)
	aK = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), dn)), G)
	if base.F64_lt(aK, float64(0)) != 0 {
		goto cd
	}
	do = aK
ce:
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(do))
cc:
	bQ = bP
	goto bR
cd:
	do = base.F64_add(aK, dn)
	goto ce
bS:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		bR = 0
		goto cf
	}
	dq = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), dq)), H)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto cg
	}
	dr = aL
ch:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dr))
cf:
	bS = bR
	goto bT
cg:
	dr = base.F64_add(aL, dq)
	goto ch
bU:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		bT = 0
		goto ci
	}
	ds = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), ds)), I)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto cj
	}
	dt = aM
ck:
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dt))
ci:
	bU = bT
	goto bV
cj:
	dt = base.F64_add(aM, ds)
	goto ck
bW:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bW = 0
		goto cl
	}
	du = float64(4.294967296e+09)
	aN = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), du)), n)
	if base.F64_lt(aN, float64(0)) != 0 {
		goto cm
	}
	dv = aN
cn:
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dv))
cl:
	bX = bW
	goto bX
cm:
	dv = base.F64_add(aN, du)
	goto cn
bY:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		bY = 0
		goto co
	}
	dx = float64(4.294967296e+09)
	aO = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), dx)), J)
	if base.F64_lt(aO, float64(0)) != 0 {
		goto cp
	}
	dy = aO
cq:
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dy))
co:
	bZ = bY
	goto bZ
cp:
	dy = base.F64_add(aO, dx)
	goto cq
b0:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		b0 = 0
		goto cr
	}
	dz = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), dz)), K)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto cs
	}
	dA = aP
ct:
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dA))
cr:
	b1 = b0
	goto b1
cs:
	dA = base.F64_add(aP, dz)
	goto ct
au:
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f2
	Fn1299(m, b+432, b+16)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f4
	goto av
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		b2 = 0
		goto cu
	}
	dB = float64(4.294967296e+09)
	aQ = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), dB)), r)
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto cv
	}
	dC = aQ
cw:
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dC))
cu:
	b3 = b2
	goto ax
cv:
	dC = base.F64_add(aQ, dB)
	goto cw
az:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		b5 = 0
		goto cx
	}
	dD = float64(4.294967296e+09)
	aR = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), dD)), L)
	if base.F64_lt(aR, float64(0)) != 0 {
		goto cy
	}
	dE = aR
cz:
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dE))
cx:
	b6 = b5
	goto aA
cy:
	dE = base.F64_add(aR, dD)
	goto cz
aD:
	dG = base.F64_add(aS, dF)
	goto aE
aG:
	dI = base.F64_add(aT, dH)
	goto aH
aK:
	dK = base.F64_add(aU, dJ)
	goto aL
aN:
	dM = base.F64_add(aV, dL)
	goto aO
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		cf = 0
		goto cA
	}
	dP = float64(4.294967296e+09)
	aW = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), dP)), N)
	if base.F64_lt(aW, float64(0)) != 0 {
		goto cB
	}
	dQ = aW
cC:
	cf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dQ))
cA:
	cg = cf
	goto aQ
cB:
	dQ = base.F64_add(aW, dP)
	goto cC
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		ch = 0
		goto cD
	}
	dR = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), dR)), O)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto cE
	}
	dS = aX
cF:
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dS))
cD:
	V = ch
	goto aS
cE:
	dS = base.F64_add(aX, dR)
	goto cF
aV:
	dU = base.F64_add(aY, dT)
	goto aW
aY:
	dW = base.F64_add(aZ, dV)
	goto aZ
a2:
	dY = base.F64_add(a0, dX)
	goto a3
a5:
	d0 = base.F64_add(a1, dZ)
	goto a6
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(P)&9223372036854775807 {
		cq = 0
		goto cG
	}
	d3 = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), d3)), P)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto cH
	}
	d4 = a2
cI:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d4))
cG:
	cr = cq
	goto a8
cH:
	d4 = base.F64_add(a2, d3)
	goto cI
a9:
	if 9218868437227405311 < base.I64_reinterpret_f64(Q)&9223372036854775807 {
		cs = 0
		goto cJ
	}
	d5 = float64(4.294967296e+09)
	a3 = base.F64_copysign(base.F64_sub(Q, base.F64_mul(base.F64_trunc(base.F64_mul(Q, float64(2.3283064365386963e-10))), d5)), Q)
	if base.F64_lt(a3, float64(0)) != 0 {
		goto cK
	}
	d6 = a3
cL:
	cs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d6))
cJ:
	W = cs
	goto ba
cK:
	d6 = base.F64_add(a3, d5)
	goto cL
bd:
	d8 = base.F64_add(a4, d7)
	goto be
bh:
	ea = base.F64_add(a5, d9)
	goto bi
}
func Fn97(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cT, b, cU, cV, cW, w, c, cX, aI, cY, aJ, aK, cZ, c0, c1, c2 int32
	var aL, c3, aM, aN, c4, c5, T, U, c6, c7, c8, x, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, aO, aP, V, y, dk, dl, dm, dn, n int32
	var aQ, do, z, aR, dp, aS, dq, W, aT, aU, dr, ds, aV, aW, dt, aX int32
	var du, X, aY, aZ, dv, a0, dw, Y, Z, aa, dx, a1, a2, ab, A, dy int32
	var dz, dA, dB, o, a3, dC, B, dD, a4, dE, ac, ad, ae, dF, C, a5 int32
	var dG, a6, p, dH, dI, d, a7, af, dJ, dK, dL, a8, a9, ba, bb, ag int32
	var dM, ah, ai, dN, dO, s, dP, dQ, dR, t, dS, bc, bd, dT, be, bf int32
	var aj, D, dU, dV, dW, dX, E, dY, dZ, F, bg, bh, bi, u, d0, d1 int32
	var bj, d2, d3, j, d4, v, ak, bk, al, d5, d6, d7, am, an, ao, d8 int32
	var d9, bl, bm, ea, eb, ap, ec, ed, ee, G, ef, eg, eh, ei, ej, ek int32
	var bn, bo, bp, aq, H, el, em, en, q, I, bq, eo, br, ep, ar, bs int32
	var bt, eq, er, bu, bv, es, bw, et, as, bx, by, eu, bz, ev, ew, ex int32
	var bA, bB, at, J, ey, ez, eA, eB, r, bC, eC, K, eD, bD, eE, au int32
	var av, aw int32
	var e, bE, eF, eG, bF, eH, eI, eJ, eK, ax, bG, eL, bH, bI, bJ, bK int64
	var ay, eM, eN, eO, bL, eP, eQ, eR, bM, eS, eT, eU, eV, eW, eX, eY int64
	var bN, bO, L, eZ, e0, e1, e2, e3, e4, e5, e6, az, bP, bQ, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, bR, bS, bT, bU, bV, N, bW, ff, fg, bX int64
	var bY, bZ, b0, b1, O, b2, fh, fi, fj, fk, fl, fm, fn, fo, b3, fp int64
	var b4, b5, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, b6, fA, fB, fC int64
	var fD, fE, fF, b7, k, b8, b9, fG, fH, fI, fJ, fK, ca, fL, fM, fN int64
	var fO, P, fP, fQ, fR, fS, Q, fT, fU, fV, fW, fX, fY, fZ, f0, cb int64
	var cc, cd, f1, f2, f3, f4, f5, f6, f7, f8, ce, cf, cg, f9, ch, ga int64
	var gb, gc, gd, ge, gf, gg, aA, aB, ci, gh, gi, cj, gj, gk, aC, gl int64
	var gm, ck, cl, cm, gn, gp, gq, gr, gs, gt, gu, gv, gw, cn, co, cp int64
	var cq, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, cr, cs, ct, cu int64
	var cv, R, cw, gI, gJ, cx, cy, cz, cA, cB, S, cC, cD, cE, cF, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, cG, gT, cH, cI, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3 int64
	var g4, l, g5, aD, cJ, cK, cL, aE, g6, cM, g7, g8, g9, ha, hb, f float64
	var g, hc, hd, he, aF, cN, hf, hg, hh, cO, aG, hi, hj, hk, hl, hm float64
	var cP, cQ, cR, cS, aH, hn, ho, hp, hq, h, i, hr, hs float64
	cT = m.G0
	b = cT - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cU-(b+1360)) < 131073 {
		goto o
	}
	Fn465(m, b+1360)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
o:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	Fn96(m, b+1328, l1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	c = w + l1
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(c)+2360)) = g4
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+2368)) = uint8(bE)
	l = base.F64_convert_i32_u(l1)
	if uint32(base.I32_wrap_i64(bE)) < 3 {
		goto f
	}
	cX = 0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if aI == cX {
		goto f
	}
	if uint32(l1) < uint32(aI) {
		goto I
	}
	cY = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = int32(uint32(l1) >> 5)
	aK = cY + aJ&134217472 + aJ&224
	eF = *(*int64)(unsafe.Add(a, uint32(aK)))
	eG = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if eF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eG^-1) == 0 {
		goto f
	}
I:
	cZ = *(*int32)(unsafe.Add(a, _consts[4]))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(l1)>>9)))) = uint8(c0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = l
	Fn251(m, b+1328, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = g5
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(bF)
	if uint32(base.I32_wrap_i64(bF)) < 3 {
		goto g
	}
	c2 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	if aL == c2 {
		goto g
	}
	if uint32(l1) < uint32(aL) {
		goto J
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = int32(uint32(l1) >> 5)
	aN = c3 + aM&134217472 + aM&224
	eH = *(*int64)(unsafe.Add(a, uint32(aN)))
	eI = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eI^-1) == 0 {
		goto g
	}
J:
	c4 = *(*int32)(unsafe.Add(a, _consts[4]))
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c4+int32(uint32(l1)>>9)))) = uint8(c5)
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2432)))
	aD = *(*float64)(unsafe.Add(a, uint32(c)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(T) & 255
	if 1 < uint32((T+-1)&255) {
		goto K
	}
	cJ = float64(0)
	if base.F64_gt(aD, cJ)|base.F64_lt(aD, cJ) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = l
	aF = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = aF
	cN = *(*float64)(unsafe.Add(a, uint32(l4)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if b6 != 1 {
		goto L
	}
	if C != 1 {
		goto b
	}
	if base.F64_ne(cN, aF) != 0 {
		goto b
	}
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if a6 != 33 {
		goto M
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fF
	p = b + 1184
	dH = 0
	dI = m.G0
	d = dI - 48
	m.G0 = d
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	hf = *(*float64)(unsafe.Add(a, uint32(b+608)))
	af = a7 + base.I32_trunc_sat_f64_u(hf)
	dJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if dJ == dH {
		goto N
	}
	dK = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if dK != 0 {
		goto O
	}
N:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = b7
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = b7
d:
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b9
	fG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fG
	a8 = base.I32_wrap_i64(b9)
	if a8 == 33 {
		goto P
	}
	if a8 != 6 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665131079630323712
s:
	m.G0 = d + 48
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fK
	a9 = b + 592
	ba = 7648
	bb = 8
	ca = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if ca&-129 == 67 {
		goto R
	}
	s = 0
e:
	aG = base.F64_convert_i32_s(s)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = aG
	if base.F64_eq(aG, float64(0)) != 0 {
		goto T
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = P
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	Fn1302(m, b+1280, b+576, b+560)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	t = b + 1280
h:
	cb = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cb
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	hj = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cd
	if cd == 0 {
		goto U
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f4
	Fn718(m, b+3408, b+496, 99784, b+480, 1137744, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = l
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	hk = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = base.I64_extend_i32_u(bc) & 255
	bd = b + 3408
	dT = 2
	be = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[6]))))
	aj = be * 12
	D = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	dU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[8])))
	if uint32(dU) <= uint32(D) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7]))) = D + bf
	dV = *(*int32)(unsafe.Add(a, _consts[9]))
	dW = 7
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(D)>>4)))) = uint8(dW)
	E = D
W:
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_convert_i32_u(E)
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	F = dZ + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(dT)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dY)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	bg = E + 16
	bh = 2147483647
	if uint32(bg) < uint32(bh) {
		goto X
	}
	bi = bh
Y:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bi
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f8
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	u = w + base.I32_trunc_sat_f64_u(hl)
	d0 = 1799
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(d0)
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = ce
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ce
	d1 = 2
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(d1)
	bj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	if bj != 0 {
		goto Z
	}
	d2 = 0
	d3 = m.G0
	j = d3 - 32
	m.G0 = j
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[11])))
	ak = Fn2053(m, v, v)
	a = m.M
	bk = v << 3
	if bk == d2 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = *(*int32)(unsafe.Add(a, uint32(al+ak)+4))
	base.MemoryCopy(m, al+d5, al+99888, bk)
aa:
	if v < 1 {
		goto ab
	}
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = 99888
	an = d6
	ao = d7
ac:
	cf = *(*int64)(unsafe.Add(a, uint32(ao+am)))
	if cf&-8796093022208 != -1618481116086272 {
		bl = ao
		goto ad
	}
	d8 = Fn2062(m, base.I32_wrap_i64(cf))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(d8)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cg
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cg
	f9 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = f9
	Fn2059(m, ak, an, j)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = d9
ad:
	bm = an + 1
	if v != bm {
		am = am + 8
		an = bm
		ao = bl
		goto ac
	}
ab:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(ak)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ch
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gc
	Fn994(m, b+3408, b+464, 1056816, b+448)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
ae:
	if bc&255 == 0 {
		goto af
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gg
	Fn718(m, b+3408, b+432, 99520, b+416, 1137816, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aB
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l4))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aA
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2560)))
	hm = *(*float64)(unsafe.Add(a, uint32(c)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ci
	if ci != 6 {
		goto ag
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gi
	Fn572(m, b+1120, b+304)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(cj+-1) {
		goto ah
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto t
	}
u:
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gF
	hq = *(*float64)(unsafe.Add(a, uint32(c)+2360))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = hq
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bo = 72
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[6]))))
	aq = bn * 12
	H = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	el = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	if uint32(el) <= uint32(H) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7]))) = H + bp
	em = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(H)>>4)))) = uint8(bo)
	q = H
aj:
	I = w + q
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gH
	bq = b + 176
	h = *(*float64)(unsafe.Add(a, uint32(bq)))
	cr = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto i
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ak
	}
	ct = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ct) {
		goto al
	}
	cu = ct
am:
	R = cu
v:
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = er + q
	*(*int32)(unsafe.Add(a, uint32(bu))) = 1
	if R == 0 {
		goto an
	}
	cw = R
ao:
	*(*int64)(unsafe.Add(a, uint32(bu+eq)+16)) = cw
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gJ
	bv = b + 160
	i = *(*float64)(unsafe.Add(a, uint32(bv)))
	cx = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto j
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ap
	}
	cz = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cz) {
		goto aq
	}
	cA = cz
ar:
	S = cA
w:
	eu = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = eu + q
	*(*int32)(unsafe.Add(a, uint32(bz))) = 2
	if S == 0 {
		goto as
	}
	cC = S
at:
	*(*int64)(unsafe.Add(a, uint32(bz+8)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(I))) = 2
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(q)
	cE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cE
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gM
	Fn661(m, b+1264, b+144, b+128, b+112)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
au:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gO
av:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gS
	Fn718(m, l4, b+96, 99848, b+80, 1056960, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = 2
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[6]))))
	at = bA * 12
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	ey = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
	if uint32(ey) <= uint32(J) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7]))) = J + bB
	ez = *(*int32)(unsafe.Add(a, _consts[9]))
	eA = 72
	*(*uint8)(unsafe.Add(a, uint32(ez+int32(uint32(J)>>4)))) = uint8(eA)
	r = J
ax:
	bC = 0
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	K = eC + r
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	hr = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gT
	Fn2092(m, b+3408, b+64, 99784, 1138176)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	bD = 0
	Fn2059(m, r, bD, b+48)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gV
	Fn2059(m, r, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(r)
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eE == bD {
		goto ay
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gZ
	au = b + 16
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av < 6 {
		goto x
	}
	if av&2147483519 == 67 {
		goto x
	}
	hs = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.B2i32(av != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hs) != 0) != 0 {
		aw = au
		goto az
	}
x:
	aw = b
az:
	g0 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g1
c:
	m.G0 = b + 3424
	return
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = l
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	g6 = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bG
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eL
	Fn2092(m, b+1280, b+1024, 99520, 1137240)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bH
	Fn2092(m, b+3408, b+1008, 99848, 1137312)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bK
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l5))) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	cM = *(*float64)(unsafe.Add(a, uint32(c)+2520))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2528)))
	if ay != 7 {
		goto aA
	}
	if base.I32_trunc_sat_f64_u(cM) == 0 {
		goto y
	}
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ay
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eO
	Fn1289(m, l6, b+992, b+976)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if dc != 0 {
		goto aB
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(g7) == 0 {
		goto y
	}
aB:
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2528)))
	g8 = *(*float64)(unsafe.Add(a, uint32(c)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bL
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eR
	Fn1316(m, b+3408, b+960, b+944)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	g9 = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bM
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eS
	Fn2092(m, b+1264, b+928, 99784, 1137384)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eU
z:
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eY
	Fn2092(m, b+3408, b+912, 85776, 1137456)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bO
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = L
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bN
	Fn1298(m, b+3408, b+896, b+880, b+864, b+848)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	Fn2092(m, b+3408, b+832, 4208, 1137528)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = az
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bP
	*(*int64)(unsafe.Add(a, uint32(l6))) = bP
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = az
	ha = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_wrap_i64(az) != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(ha) != 0 {
		goto z
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bQ
	hb = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = hb
	if bQ == 0 {
		goto aC
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fa
	Fn718(m, b+3408, b+816, 99784, b+800, 1137600, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fc
	dj = 2
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[6]))))
	V = aO * 12
	y = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	dk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	if uint32(dk) <= uint32(y) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7]))) = y + aP
	dl = *(*int32)(unsafe.Add(a, _consts[9]))
	dm = 72
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(y)>>4)))) = uint8(dm)
	n = y
aE:
	aQ = 0
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	z = do + n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fe
	aR = b + 784
	f = *(*float64)(unsafe.Add(a, uint32(aR)))
	bR = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto k
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aF
	}
	bT = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bT) {
		goto aG
	}
	bU = bT
aH:
	N = bU
A:
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = ds + n
	*(*int32)(unsafe.Add(a, uint32(aV))) = 1
	if N == 0 {
		goto aI
	}
	bW = N
aJ:
	*(*int64)(unsafe.Add(a, uint32(aV+dr)+16)) = bW
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fg
	aW = b + 768
	g = *(*float64)(unsafe.Add(a, uint32(aW)))
	bX = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	bY = bX + -1
	if 3 < uint64(bY) {
		goto l
	}
	switch base.I32_wrap_i64(bY) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aK
	}
	bZ = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bZ) {
		goto aL
	}
	b0 = bZ
aM:
	O = b0
B:
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = dv + n
	*(*int32)(unsafe.Add(a, uint32(a0))) = 2
	if O == 0 {
		goto aN
	}
	b2 = O
aO:
	*(*int64)(unsafe.Add(a, uint32(a0+8)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(n)
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dw == 0 {
		goto aP
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fk
	Y = b + 752
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z < 6 {
		goto C
	}
	if Z&2147483519 == 67 {
		goto C
	}
	hc = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(Z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hc) != 0) != 0 {
		aa = Y
		goto aQ
	}
C:
	aa = b + 736
aQ:
	fl = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto c
K:
	if T&255 == 0 {
		goto q
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eK
	U = b + 1040
	ax = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if ax != 1 {
		goto aR
	}
	cK = *(*float64)(unsafe.Add(a, uint32(U)))
	cL = float64(0)
	x = base.F64_gt(cK, cL) | base.F64_lt(cK, cL)
m:
	if x == 0 {
		goto q
	}
	goto p
aR:
	aE = *(*float64)(unsafe.Add(a, uint32(U)))
	if ax&-129 == 67 {
		c6 = 0
		c7 = *(*int32)(unsafe.Add(a, _consts[1]))
		c8 = *(*int32)(unsafe.Add(a, uint32(c7+base.I32_trunc_sat_f64_u(aE))))
		x = base.B2i32(c8 != c6)
		goto m
	}
	if ax == 4 {
		x = base.F64_ne(aE, float64(0))
		goto m
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto m
aC:
	Fn1983(m, 42, 72808)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dx = 2
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[6]))))
	ab = a1 * 12
	A = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	dy = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8])))
	if uint32(dy) <= uint32(A) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7]))) = A + a2
	dz = *(*int32)(unsafe.Add(a, _consts[9]))
	dA = 72
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(A)>>4)))) = uint8(dA)
	o = A
aT:
	a3 = 0
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	B = dC + o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = l
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	hd = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b3
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fp
	Fn2092(m, b+3408, b+720, 99784, 1137672)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b4
	a4 = 0
	Fn2059(m, o, a4, b+704)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fr
	Fn2059(m, o, 1, b+688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(o)
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dE == a4 {
		goto aU
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fv
	ac = b + 672
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad < 6 {
		goto D
	}
	if ad&2147483519 == 67 {
		goto D
	}
	he = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(he) != 0) != 0 {
		ae = ac
		goto aV
	}
D:
	ae = b + 656
aV:
	fw = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fx
	goto c
aD:
	dn = Fn1985(m, aP, 72)
	a = m.M
	n = dn
	goto aE
k:
	N = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto A
aF:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto k
	}
aW:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	aU = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aX:
	N = base.I64_extend_i32_u(aU) | -2212217395085312
	goto A
aG:
	bU = 9221120237041090560
	goto aH
E:
	dp = 0
	aS = Fn1963(m, dp, 4)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aS + dq
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(f, float64(0))
	if uint64(bV) < 4294967296 {
		goto aY
	}
	aT = 2
aZ:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aT
	aU = aS
	goto aX
aY:
	aT = 1
	goto aZ
aI:
	bW = -2243003720663040
	goto aJ
l:
	O = bX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto B
aK:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
a0:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	aZ = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a1:
	O = base.I64_extend_i32_u(aZ) | -2212217395085312
	goto B
aL:
	b0 = 9221120237041090560
	goto aM
F:
	dt = 0
	aX = Fn1963(m, dt, 4)
	a = m.M
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	X = aX + du
	b1 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(g, float64(0))
	if uint64(b1) < 4294967296 {
		goto a2
	}
	aY = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aY
	aZ = aX
	goto a1
a2:
	aY = 1
	goto a3
aN:
	b2 = -2243003720663040
	goto aO
aP:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto c
aS:
	dB = Fn1985(m, a2, 72)
	a = m.M
	o = dB
	goto aT
aU:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fz
	goto c
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if dQ != 0 {
		goto a4
	}
	hi = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(hi) == 0 {
		goto a5
	}
a4:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Q
	fT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	fX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fY
	Fn1291(m, b+1296, b+544, b+528, b+512)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	t = b + 1296
	goto h
L:
	a5 = base.I32_wrap_i64(b6)
	if a5&-129 != 67 {
		goto a6
	}
	if C&127 == 67 {
		goto a7
	}
a6:
	if a5 != C {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cN) == base.I32_trunc_sat_f64_u(aF) {
		goto r
	}
	goto b
a7:
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fD
	dG = Fn2075(m, b+640, b+624)
	a = m.M
	if dG == 0 {
		goto b
	}
	goto r
M:
	if a6 == 6 {
		goto a8
	}
	cO = float64(0)
a9:
	aG = cO
	goto S
O:
	dL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	k = *(*int64)(unsafe.Add(a, uint32(a7+dL)))
	if k == 0 {
		b8 = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = b8
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = b8
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn1964(m, d+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
Q:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665148671816368128
	goto s
P:
	fH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fI
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	hg = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hg))
	goto s
R:
	hh = *(*float64)(unsafe.Add(a, uint32(a9)))
	ag = base.I32_trunc_sat_f64_u(hh)
	if ba == ag {
		s = 1
		goto e
	}
	dM = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = ah + ag
	dN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dN != bb {
		goto ba
	}
	if ca == 195 {
		goto bb
	}
	dO = Fn2073(m, ba, ag, bb)
	a = m.M
	s = dO
	goto e
ba:
	s = dM
	goto e
bb:
	fL = *(*int64)(unsafe.Add(a, uint32(ai+4)))
	fM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	fN = *(*int64)(unsafe.Add(a, uint32(ai+4)))
	fO = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	s = base.B2i32(fL == fM) & base.B2i32(fN == fO)
	goto e
a8:
	cO = float64(1)
	goto a9
T:
	fR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fS
	t = b + 1280
	goto h
a5:
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f0
	t = b + 1296
	goto h
af:
	Fn1983(m, 42, 72808)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1983(m, 42, 72808)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dX = Fn1985(m, bf, 7)
	a = m.M
	E = dX
	goto W
X:
	bi = bg
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(bj)
	goto ae
ag:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gw
	Fn2092(m, b+3408, b+400, 74576, 1256400)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ho = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ho
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	hp = *(*float64)(unsafe.Add(a, uint32(c)+2360))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cn
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = co
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cp
	cq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cq
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cn
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gC
	Fn1921(m, b+3408, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gE
	goto av
t:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gm
	Fn2092(m, b+1248, b+272, 74576, 1138104)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hn = *(*float64)(unsafe.Add(a, uint32(c)+2360))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = hn
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ck
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cl
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cm
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gu
	Fn1921(m, b+1264, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto au
ah:
	if cj == 0 {
		goto u
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gk
	ap = b + 288
	aC = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if aC != 1 {
		goto bc
	}
	cR = *(*float64)(unsafe.Add(a, uint32(ap)))
	cS = float64(0)
	G = base.F64_gt(cR, cS) | base.F64_lt(cR, cS)
n:
	if G == 0 {
		goto u
	}
	goto t
bc:
	aH = *(*float64)(unsafe.Add(a, uint32(ap)))
	if aC&-129 == 67 {
		ec = 0
		ed = *(*int32)(unsafe.Add(a, _consts[1]))
		ee = *(*int32)(unsafe.Add(a, uint32(ed+base.I32_trunc_sat_f64_u(aH))))
		G = base.B2i32(ee != ec)
		goto n
	}
	if aC == 4 {
		G = base.F64_ne(aH, float64(0))
		goto n
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto n
ai:
	en = Fn1985(m, bp, bo)
	a = m.M
	q = en
	goto aj
i:
	R = cr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto v
ak:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
bd:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	bt = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
be:
	R = base.I64_extend_i32_u(bt) | -2212217395085312
	goto v
al:
	cu = 9221120237041090560
	goto am
G:
	eo = 0
	br = Fn1963(m, eo, 4)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = br + ep
	cv = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(h, float64(0))
	if uint64(cv) < 4294967296 {
		goto bf
	}
	bs = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bs
	bt = br
	goto be
bf:
	bs = 1
	goto bg
an:
	cw = -2243003720663040
	goto ao
j:
	S = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ap:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
bh:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	by = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bi:
	S = base.I64_extend_i32_u(by) | -2212217395085312
	goto w
aq:
	cA = 9221120237041090560
	goto ar
H:
	es = 0
	bw = Fn1963(m, es, 4)
	a = m.M
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	as = bw + et
	cB = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(i, float64(0))
	if uint64(cB) < 4294967296 {
		goto bj
	}
	bx = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bx
	by = bw
	goto bi
bj:
	bx = 1
	goto bk
as:
	cC = -2243003720663040
	goto at
aw:
	eB = Fn1985(m, bB, 72)
	a = m.M
	r = eB
	goto ax
ay:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g3
	goto c
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cK, b, cL, cM, cN, aD, aE, aF, aG, T, z, cO, cP, cQ, u, A int32
	var aH, cR, aI, cS, U, aJ, aK, cT, cU, aL, cV, cW, cX, cY, d, aM int32
	var v, aN, B, cZ, c0, c1, c2, c3, c4, C, c5, c6, c7, c8, c9, da int32
	var db, aO, V, D, W, dc, aP, aQ, X, Y, Z, k, l, aa, ab, dd int32
	var de, df, aR, dg, dh, di, dj, dk, ac, dl, dm, dn, E, ad, do, dp int32
	var dq, F, dr, ds, dt, du, dv, ae, dw, dx, dy, G, dz, dA, dB, dC int32
	var r, dD, e, aS, aT, dE, af, dF, aU, aV, aW, o, dG, dH, dI, aX int32
	var dJ, dK, dL, dM, aY, aZ, a0, ag, dN, ah, ai, dO, dP, w, a1, a2 int32
	var a3, aj, dQ, a4, a5, dR, dS, ak, al, am, a6, a7, a8, a9, an, H int32
	var dT, ba, I, dU, bb, bc, bd, ao, J, dV, dW, dX, x, K, be, dY int32
	var bf, dZ, ap, bg, bh, d0, d1, bi, d2, d3, d4, bj, bk, bl, aq, L int32
	var d5, d6, d7, s, N, bm, d8, bn, d9, ar, bo, bp, ea, eb, bq, br int32
	var ec, bs, ed, as, bt, bu, ee, bv, ef, eg, eh, ei int32
	var c, O, ej, bw, bx, ek, el, by, bz, bA, bB, bC, P, bD, bE, em int64
	var en, eo, ep, eq, bF, bG, er, es, et, eu, ev, ew, bH, ex, bI, ey int64
	var ez, eA, eB, eC, eD, p, bJ, bK, eE, eF, eG, eH, eI, eJ, bL, eK int64
	var eL, at, bM, au, eM, eN, bN, eO, eP, av, bO, bP, eQ, eR, bQ, eS int64
	var eT, eU, eV, eW, bR, bS, eX, eY, eZ, e0, e1, e2, e3, e4, bT, bU int64
	var e5, e6, e7, e8, e9, fa, fb, fc, bV, fd, fe, aw, ff, fg, y, bW int64
	var fh, fi, fj, fk, fl, q, fm, ax, bX, fn, fo, ay, fp, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, bY, fH int64
	var fI, bZ, fJ, fK, fL, fM, fN, fO, b0, fP, fQ, fR, fS, fT, fU, fV int64
	var fW, fX, b1, b2, b3, b4, b5, Q, b6, b7, fY, fZ, f0, f1, f2, b8 int64
	var b9, ca, f3, f4, f5, cb, cc, cd, ce, cf, cg, ch, R, ci, cj, ck int64
	var cl, cm, cn, co, cp, S, cq, n, cr, cs, ct, f6, cu, cv, f, f7 int64
	var f8 int64
	var f9, g, ga, gb, gc, gd, cw, cx, cy, cz, az, ge, t, cA, cB, cC float64
	var cD, aA, gf, cE, cF, cG, cH, aB, gg, cI, gh, gi, cJ, gj, aC, gk float64
	var gl, gm, gn, h, gp, i, j float64
	_, _ = c1, c8
	cK = m.G0
	b = cK - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cL-(b+1392)) < 131073 {
		goto t
	}
	Fn465(m, b+1392)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = O
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ej
	if O == c {
		goto u
	}
	if O != 7 {
		goto L
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(f9) == 0 {
		goto u
	}
L:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bw
	bx = 4680663880395915264
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	Fn226(m, b+1360, l1, b+944)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if base.I32_wrap_i64(O) != 72 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aF = 72
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[6]))))
	T = aE * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	cO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[8])))
	if uint32(cO) <= uint32(z) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7]))) = z + aG
	cP = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(z)>>4)))) = uint8(aF)
	u = z
O:
	A = aD + u
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = el
	aH = b + 864
	g = *(*float64)(unsafe.Add(a, uint32(aH)))
	by = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	bz = by + -1
	if 3 < uint64(bz) {
		goto h
	}
	switch base.I32_wrap_i64(bz) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	bA = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bA) {
		goto Q
	}
	bB = bA
R:
	P = bB
v:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = cU + u
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	if P == 0 {
		goto S
	}
	bD = P
T:
	*(*int64)(unsafe.Add(a, uint32(aL+cT)+16)) = bD
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(u)
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = em
	Fn660(m, b+1344, b+848, b+832)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	d = aD
U:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bH
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ex
	aM = 0
	bI = bH & 4294967295
	if bI != 7 {
		C = aM
		goto i
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	v = base.I32_trunc_sat_f64_u(ga)
	aN = d + v
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	if B == 0 {
		C = v
		goto i
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ez
	cZ = Fn706(m, b+816)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		C = v
		goto i
	}
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = *(*int32)(unsafe.Add(a, _consts[14]))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+c3+B*24)+22)))
	if c4 == 0 {
		goto V
	}
	C = v
i:
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eB
	Fn848(m, b+1184, b+800)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eD
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	c6 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gb))))
	aO = aM
	V = C
	D = 65536
	W = c6
W:
	dc = *(*int32)(unsafe.Add(a, _consts[15]))
	if W == 0 {
		goto X
	}
	aP = d + l1
	aQ = d + V
	gc = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = base.I32_trunc_sat_f64_u(gc)
	Y = d + X
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = aO + d + 9
	l = 0
	aa = d
Y:
	if D != 65536 {
		goto Z
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	ab = d + base.I32_trunc_sat_f64_u(gd)
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(dd) <= uint32(l) {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(de) <= uint32(l) {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aa+df)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p
k:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eF
ab:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+6)))
	if D == di {
		goto d
	}
	if bI != 7 {
		goto ac
	}
	dj = *(*int32)(unsafe.Add(a, _consts[15]))
	if dj == dc {
		goto d
	}
ac:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eJ
	Fn623(m, b+1168, b+784, b+768)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(bL+-1) {
		goto ad
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto d
	}
b:
	ba = l + 1
	if W != ba {
		k = k + 12
		l = ba
		aa = aa + 8
		goto Y
	}
X:
	I = d + l1
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dU != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(l1)
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(I)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fV
	gn = *(*float64)(unsafe.Add(a, uint32(I)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gn
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bc = 72
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[6]))))
	ao = bb * 12
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[8])))
	if uint32(dV) <= uint32(J) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7]))) = J + bd
	dW = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(J)>>4)))) = uint8(bc)
	x = J
ag:
	K = d + x
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	be = b + 32
	h = *(*float64)(unsafe.Add(a, uint32(be)))
	b1 = *(*int64)(unsafe.Add(a, uint32(be)+8))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto l
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ah
	}
	b3 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(b3) {
		goto ai
	}
	b4 = b3
aj:
	Q = b4
w:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = d1 + x
	*(*int32)(unsafe.Add(a, uint32(bi))) = 1
	if Q == 0 {
		goto ak
	}
	b6 = Q
al:
	*(*int64)(unsafe.Add(a, uint32(bi+d0)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(x)
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fY
	Fn660(m, b+1376, b+16, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 3440
	return
a:
	return
u:
	Fn1983(m, 42, 73624)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eq
	Fn2092(m, b+1328, b+928, 108416, 1251288)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bF
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = er
	Fn1291(m, b+1184, b+912, b+896, b+880)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ew
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	d = cY
	goto U
N:
	cQ = Fn1985(m, aG, aF)
	a = m.M
	u = cQ
	goto O
h:
	P = by<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto v
P:
	if base.F64_ge(g, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
an:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ao:
	P = base.I64_extend_i32_u(aK) | -2212217395085312
	goto v
Q:
	bB = 9221120237041090560
	goto R
x:
	cR = 0
	aI = Fn1963(m, cR, 4)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aI + cS
	bC = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(g, float64(0))
	if uint64(bC) < 4294967296 {
		goto ap
	}
	aJ = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aJ
	aK = aI
	goto ao
ap:
	aJ = 1
	goto aq
S:
	bD = -2243003720663040
	goto T
V:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	da = *(*int32)(unsafe.Add(a, _consts[14]))
	db = *(*int32)(unsafe.Add(a, uint32(c9+da+B*24)+8))
	aO = db + 8
	V = v
	D = B
	W = c7
	goto W
y:
	bj = 72
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[6]))))
	aq = bk * 12
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	if uint32(d5) <= uint32(L) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7]))) = L + bl
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(L)>>4)))) = uint8(bj)
	s = L
as:
	N = d + s
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	cb = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	bm = b + 320
	i = *(*float64)(unsafe.Add(a, uint32(bm)))
	cd = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	ce = cd + -1
	if 3 < uint64(ce) {
		goto m
	}
	switch base.I32_wrap_i64(ce) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto at
	}
	cf = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cf) {
		goto au
	}
	cg = cf
av:
	R = cg
z:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = eb + s
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	if R == 0 {
		goto aw
	}
	ci = R
ax:
	*(*int64)(unsafe.Add(a, uint32(bq+ea)+16)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cj
	ck = 4680663880395915264
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	br = b + 304
	j = *(*float64)(unsafe.Add(a, uint32(br)))
	cl = *(*int64)(unsafe.Add(a, uint32(br)+8))
	cm = cl + -1
	if 3 < uint64(cm) {
		goto n
	}
	switch base.I32_wrap_i64(cm) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ay
	}
	cn = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cn) {
		goto az
	}
	co = cn
aA:
	S = co
A:
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = ee + s
	*(*int32)(unsafe.Add(a, uint32(bv))) = 2
	if S == 0 {
		goto aB
	}
	cq = S
aC:
	*(*int64)(unsafe.Add(a, uint32(bv+8)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(N))) = 2
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = n
	cr = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(s)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f6
	Fn232(m, b+1184, b+288, b+272, b+256, b+240)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cv
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	Fn742(m, b+1024, b+224, b+208, b+192, b+176)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f8
	Fn1981(m, b+160)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bK
	goto k
Z:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1))))
	if dg&4 == 0 {
		goto b
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bJ == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bJ
	dh = *(*int32)(unsafe.Add(a, uint32(k+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(dh)
	goto ab
aa:
	if p&4398046511104 != 0 {
		aR = b + 1184
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
d:
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bM
	ge = *(*float64)(unsafe.Add(a, uint32(aP)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ge
	au = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	t = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if bM != 6 {
		goto aD
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eN
	Fn572(m, b+1152, b+656)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(bN+-1) {
		goto aE
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto B
	}
C:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e5
	Fn1291(m, b+1184, b+544, b+528, b+512)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fa
aF:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fc
aG:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bV+-1) {
		goto aH
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto D
	}
	goto b
ad:
	if bL == 0 {
		goto b
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eL
	ac = b + 752
	at = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if at != 1 {
		goto aI
	}
	cy = *(*float64)(unsafe.Add(a, uint32(ac)))
	cz = float64(0)
	E = base.F64_gt(cy, cz) | base.F64_lt(cy, cz)
o:
	if E == 0 {
		goto b
	}
	goto d
aI:
	az = *(*float64)(unsafe.Add(a, uint32(ac)))
	if at&-129 == 67 {
		dl = 0
		dm = *(*int32)(unsafe.Add(a, _consts[1]))
		dn = *(*int32)(unsafe.Add(a, uint32(dm+base.I32_trunc_sat_f64_u(az))))
		E = base.B2i32(dn != dl)
		goto o
	}
	if at == 4 {
		E = base.F64_ne(az, float64(0))
		goto o
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(az) != 0)
	goto o
aD:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	Fn2092(m, b+1248, b+736, 72288, 1251360)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e1
	Fn1298(m, b+1312, b+720, b+704, b+688, b+672)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aG
B:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	Fn2092(m, b+1184, b+624, 72288, 1089432)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = gf
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eW
	Fn1298(m, b+1296, b+608, b+592, b+576, b+560)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aF
aE:
	if bN == 0 {
		goto C
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eP
	ad = b + 640
	av = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if av != 1 {
		goto aJ
	}
	cC = *(*float64)(unsafe.Add(a, uint32(ad)))
	cD = float64(0)
	F = base.F64_gt(cC, cD) | base.F64_lt(cC, cD)
p:
	if F == 0 {
		goto C
	}
	goto B
aJ:
	aA = *(*float64)(unsafe.Add(a, uint32(ad)))
	if av&-129 == 67 {
		do = 0
		dp = *(*int32)(unsafe.Add(a, _consts[1]))
		dq = *(*int32)(unsafe.Add(a, uint32(dp+base.I32_trunc_sat_f64_u(aA))))
		F = base.B2i32(dq != do)
		goto p
	}
	if av == 4 {
		F = base.F64_ne(aA, float64(0))
		goto p
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto p
D:
	if Z == 72 {
		goto aK
	}
	if Z != 7 {
		goto aL
	}
	if V != X {
		goto c
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+6)))
	if D != dz {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(k+-5)))
	if dA != base.I32_trunc_sat_f64_u(t) {
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.I32_wrap_i64(au) != dB {
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1))))
	if dC&1 != 0 {
		goto c
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fg
	r = b + 1184
	dD = m.G0
	e = dD - 48
	m.G0 = e
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	gg = *(*float64)(unsafe.Add(a, uint32(b+432)))
	aT = aS + base.I32_trunc_sat_f64_u(gg)
	dE = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	af = aS + dE
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+6)))
	if dF != 0 {
		goto aM
	}
	aU = af + l*20
	cI = *(*float64)(unsafe.Add(a, uint32(aU)+8))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+17)))
	if y != 58 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cI
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = y
	bW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bW
	*(*int64)(unsafe.Add(a, uint32(e))) = bW
	Fn2072(m, e+32, e)
	a = m.M
	fh = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r))) = fi
E:
	m.G0 = e + 48
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fl
aO:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if bY == 0 {
		goto b
	}
	if bY != 7 {
		goto aP
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(gk) == 0 {
		goto b
	}
aP:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fI
	aY = b + 352
	aZ = 74728
	a0 = 8
	bZ = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if bZ&-129 == 67 {
		goto aQ
	}
	w = 0
e:
	if w != 0 {
		goto y
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fO
	a1 = b + 336
	a2 = 86264
	a3 = 23
	b0 = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	if b0&-129 == 67 {
		goto aR
	}
	H = 0
q:
	if H != 0 {
		goto y
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fU
	Fn223(m, b+1184, l1, b+144, b+128, b+112)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto b
aH:
	if bV == 0 {
		goto b
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fe
	ae = b + 496
	aw = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if aw != 1 {
		goto aS
	}
	cG = *(*float64)(unsafe.Add(a, uint32(ae)))
	cH = float64(0)
	G = base.F64_gt(cG, cH) | base.F64_lt(cG, cH)
r:
	if G == 0 {
		goto b
	}
	goto D
aS:
	aB = *(*float64)(unsafe.Add(a, uint32(ae)))
	if aw&-129 == 67 {
		dw = 0
		dx = *(*int32)(unsafe.Add(a, _consts[1]))
		dy = *(*int32)(unsafe.Add(a, uint32(dx+base.I32_trunc_sat_f64_u(aB))))
		G = base.B2i32(dy != dw)
		goto r
	}
	if aw == 4 {
		G = base.F64_ne(aB, float64(0))
		goto r
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto r
f:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fG
	goto aO
c:
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fC
	Fn1292(m, b+1184, b+416, b+400)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fE
	goto f
aL:
	if Z&-129 != 67 {
		goto c
	}
	if au != 1 {
		goto c
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fw
	Fn688(m, b+1184, b+384, b+368)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fy
	goto f
aK:
	if au != 1 {
		goto c
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto F
	}
	o = base.I32_trunc_sat_f64_u(t)
aT:
	if 2147483646 < uint32(o) {
		goto G
	}
	if base.F64_ne(t, base.F64_convert_i32_u(o)) != 0 {
		goto G
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(dG) <= uint32(o) {
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dH) <= uint32(o) {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dI+o<<3)))
	if q == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto aU
	}
	ay = 1
	aC = base.F64_reinterpret_i64(q)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aC
	goto f
aM:
	aV = l << 3
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(af+l+aV&-64))))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fj
	gh = *(*float64)(unsafe.Add(a, uint32(af+aV+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(r))) = gh
	goto E
aN:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(r))) = cI
	goto E
F:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aV
	}
	aW = 0
aW:
	o = aW
	goto aT
aV:
	aW = -1
	goto aW
G:
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fs
	Fn1292(m, b+1280, b+480, b+464)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto f
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(X)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fn
	Fn1086(m, b+1184, b+448, o)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ay = fo
	aC = gj
	goto H
aU:
	if q&4398046511104 == 0 {
		goto aX
	}
	aX = b + 1184
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ax = fm
	cJ = gi
aY:
	if base.I32_wrap_i64(ax) != 0 {
		ay = ax
		aC = cJ
		goto H
	}
	goto g
aX:
	ax = int64(uint64(q)>>43) & 255
	cJ = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto aY
aQ:
	gl = *(*float64)(unsafe.Add(a, uint32(aY)))
	ag = base.I32_trunc_sat_f64_u(gl)
	if aZ == ag {
		w = 1
		goto e
	}
	dN = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = ah + ag
	dO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dO != a0 {
		goto aZ
	}
	if bZ == 195 {
		goto a0
	}
	dP = Fn2073(m, aZ, ag, a0)
	a = m.M
	w = dP
	goto e
aZ:
	w = dN
	goto e
a0:
	fJ = *(*int64)(unsafe.Add(a, uint32(ai+4)))
	fK = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	fL = *(*int64)(unsafe.Add(a, uint32(ai+4)))
	fM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	w = base.B2i32(fJ == fK) & base.B2i32(fL == fM)
	goto e
aR:
	gm = *(*float64)(unsafe.Add(a, uint32(a1)))
	aj = base.I32_trunc_sat_f64_u(gm)
	if a2 == aj {
		H = 1
		goto q
	}
	dQ = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = a4 + aj
	dR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if dR != a3 {
		an = dQ
		goto s
	}
	if b0 == 195 {
		goto a1
	}
	dS = Fn2073(m, a2, aj, a3)
	a = m.M
	H = dS
	goto q
s:
	H = an
	goto q
a1:
	ak = a5 + 4
	al = a4 + 86268
	am = 22
a2:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a8 = base.B2i32(a6 == a7)
	if a6 != a7 {
		an = a8
		goto s
	}
	a9 = 1
	if am != 0 {
		ak = ak + a9
		al = al + a9
		am = am + -1
		goto a2
	}
	an = a8
	goto s
ae:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f2
	Fn2092(m, b+1184, b+96, 108416, 1252872)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b9
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(I)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ca
	gp = *(*float64)(unsafe.Add(a, uint32(I)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f3
	Fn1291(m, b+1376, b+80, b+64, b+48)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto am
af:
	dX = Fn1985(m, bd, bc)
	a = m.M
	x = dX
	goto ag
l:
	Q = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto w
ah:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
a3:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	bh = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a4:
	Q = base.I64_extend_i32_u(bh) | -2212217395085312
	goto w
ai:
	b4 = 9221120237041090560
	goto aj
I:
	dY = 0
	bf = Fn1963(m, dY, 4)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = bf + dZ
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(h, float64(0))
	if uint64(b5) < 4294967296 {
		goto a5
	}
	bg = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bg
	bh = bf
	goto a4
a5:
	bg = 1
	goto a6
ak:
	b6 = -2243003720663040
	goto al
ar:
	d7 = Fn1985(m, bl, bj)
	a = m.M
	s = d7
	goto as
m:
	R = cd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
at:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
a7:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a8:
	R = base.I64_extend_i32_u(bp) | -2212217395085312
	goto z
au:
	cg = 9221120237041090560
	goto av
J:
	d8 = 0
	bn = Fn1963(m, d8, 4)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = bn + d9
	ch = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(i, float64(0))
	if uint64(ch) < 4294967296 {
		goto a9
	}
	bo = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bo
	bp = bn
	goto a8
a9:
	bo = 1
	goto ba
aw:
	ci = -2243003720663040
	goto ax
n:
	S = cl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto A
ay:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto n
	}
bb:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	bu = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bc:
	S = base.I64_extend_i32_u(bu) | -2212217395085312
	goto A
az:
	co = 9221120237041090560
	goto aA
K:
	ec = 0
	bs = Fn1963(m, ec, 4)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	as = bs + ed
	cp = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(j, float64(0))
	if uint64(cp) < 4294967296 {
		goto bd
	}
	bt = 2
be:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bt
	bu = bs
	goto bc
bd:
	bt = 1
	goto be
aB:
	cq = -2243003720663040
	goto aC
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cG, b, cH, cI, cJ, aD, aE, aF, aG, T, z, cK, cL, cM, u, A int32
	var aH, cN, aI, cO, U, aJ, aK, cP, cQ, aL, cR, cS, cT, cU, d, aM int32
	var v, aN, B, cV, cW, cX, cY, cZ, c0, C, c1, c2, c3, c4, c5, c6 int32
	var c7, aO, V, D, W, c8, aP, aQ, X, Y, Z, k, l, aa, ab, c9 int32
	var da, db, aR, dc, dd, de, df, dg, ac, dh, di, dj, E, ad, dk, dl int32
	var dm, F, dn, do, dp, dq, dr, ae, ds, dt, du, G, dv, dw, dx, dy int32
	var r, dz, e, aS, aT, dA, af, dB, aU, aV, aW, o, dC, dD, dE, aX int32
	var dF, dG, dH, dI, aY, aZ, a0, ag, dJ, ah, ai, dK, dL, w, a1, a2 int32
	var a3, aj, dM, a4, a5, dN, dO, ak, al, am, a6, a7, a8, a9, an, H int32
	var dP, ba, dQ, I, dR, bb, bc, bd, ao, J, dS, dT, dU, x, K, be int32
	var dV, bf, dW, ap, bg, bh, dX, dY, bi, dZ, d0, d1, bj, bk, bl, aq int32
	var L, d2, d3, d4, s, N, bm, d5, bn, d6, ar, bo, bp, d7, d8, bq int32
	var br, d9, bs, ea, as, bt, bu, eb, bv, ec, ed, ee, ef int32
	var c, O, eg, eh, ei, ej, ek, bw, bx, by, bz, bA, P, bB, bC, el int64
	var em, en, eo, ep, bD, bE, eq, er, es, et, eu, ev, bF, ew, bG, ex int64
	var ey, ez, eA, eB, eC, p, bH, bI, eD, eE, eF, eG, eH, eI, bJ, eJ int64
	var eK, at, bK, au, eL, eM, bL, eN, eO, av, bM, bN, eP, eQ, bO, eR int64
	var eS, eT, eU, eV, bP, bQ, eW, eX, eY, eZ, e0, e1, e2, e3, bR, bS int64
	var e4, e5, e6, e7, e8, e9, fa, fb, bT, fc, fd, aw, fe, ff, y, bU int64
	var fg, fh, fi, fj, fk, q, fl, ax, bV, fm, fn, ay, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bW, fG int64
	var fH, bX, fI, fJ, fK, fL, fM, fN, bY, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, bZ, b0, b1, b2, b3, Q, b4, b5, f1, f2 int64
	var f3, f4, f5, b6, b7, b8, f6, f7, f8, b9, ca, cb, cc, cd, ce, cf int64
	var R, cg, f9, ga, ch, ci, cj, ck, cl, S, cm, n, cn, co, cp, gb int64
	var cq, cr, f, gc, gd int64
	var ge, g, gf, gg, gh, gi, cs, ct, cu, cv, az, gj, t, cw, cx, cy float64
	var cz, aA, gk, cA, cB, cC, cD, aB, gl, cE, gm, gn, cF, gp, aC, gq float64
	var gr, gs, gt, h, gu, i, j float64
	_, _ = cX, c4
	cG = m.G0
	b = cG - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cH-(b+1392)) < 131073 {
		goto t
	}
	Fn465(m, b+1392)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = O
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eg
	if O == c {
		goto u
	}
	if O != 7 {
		goto L
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(ge) == 0 {
		goto u
	}
L:
	eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ei
	Fn226(m, b+1360, l1, b+976)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if base.I32_wrap_i64(O) != 72 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aF = 72
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[6]))))
	T = aE * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	cK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[8])))
	if uint32(cK) <= uint32(z) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7]))) = z + aG
	cL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(z)>>4)))) = uint8(aF)
	u = z
O:
	A = aD + u
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	aH = b + 896
	g = *(*float64)(unsafe.Add(a, uint32(aH)))
	bw = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	bx = bw + -1
	if 3 < uint64(bx) {
		goto h
	}
	switch base.I32_wrap_i64(bx) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	by = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(by) {
		goto Q
	}
	bz = by
R:
	P = bz
v:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = cQ + u
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	if P == 0 {
		goto S
	}
	bB = P
T:
	*(*int64)(unsafe.Add(a, uint32(aL+cP)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(u)
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	en = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = el
	Fn660(m, b+1344, b+880, b+864)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	d = aD
U:
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bF
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ew
	aM = 0
	bG = bF & 4294967295
	if bG != 7 {
		C = aM
		goto i
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	v = base.I32_trunc_sat_f64_u(gf)
	aN = d + v
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	if B == 0 {
		C = v
		goto i
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ey
	cV = Fn706(m, b+848)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		C = v
		goto i
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = *(*int32)(unsafe.Add(a, _consts[14]))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cY+cZ+B*24)+22)))
	if c0 == 0 {
		goto V
	}
	C = v
i:
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eA
	Fn848(m, b+1200, b+832)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eC
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	c2 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gg))))
	aO = aM
	V = C
	D = 65536
	W = c2
W:
	c8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if W == 0 {
		goto X
	}
	aP = d + l1
	aQ = d + V
	gh = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = base.I32_trunc_sat_f64_u(gh)
	Y = d + X
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = aO + d + 9
	l = 0
	aa = d
Y:
	if D != 65536 {
		goto Z
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	ab = d + base.I32_trunc_sat_f64_u(gi)
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(c9) <= uint32(l) {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(da) <= uint32(l) {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aa+db)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p
k:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eE
ab:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+6)))
	if D == de {
		goto d
	}
	if bG != 7 {
		goto ac
	}
	df = *(*int32)(unsafe.Add(a, _consts[15]))
	if df == c8 {
		goto d
	}
ac:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eI
	Fn623(m, b+1184, b+816, b+800)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(bJ+-1) {
		goto ad
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto d
	}
b:
	ba = l + 1
	if W != ba {
		k = k + 12
		l = ba
		aa = aa + 8
		goto Y
	}
X:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fX
	Fn233(m, b+1200, l1, b+128, b+112)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	I = d + l1
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dR != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(l1)
	fY = int64(*(*uint8)(unsafe.Add(a, uint32(I)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fY
	gt = *(*float64)(unsafe.Add(a, uint32(I)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gt
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bc = 72
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[6]))))
	ao = bb * 12
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	dS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[8])))
	if uint32(dS) <= uint32(J) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7]))) = J + bd
	dT = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dT+int32(uint32(J)>>4)))) = uint8(bc)
	x = J
ag:
	K = d + x
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	be = b + 32
	h = *(*float64)(unsafe.Add(a, uint32(be)))
	bZ = *(*int64)(unsafe.Add(a, uint32(be)+8))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto l
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ah
	}
	b1 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(b1) {
		goto ai
	}
	b2 = b1
aj:
	Q = b2
w:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = dY + x
	*(*int32)(unsafe.Add(a, uint32(bi))) = 1
	if Q == 0 {
		goto ak
	}
	b4 = Q
al:
	*(*int64)(unsafe.Add(a, uint32(bi+dX)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(x)
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f1
	Fn660(m, b+1376, b+16, b)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 3440
	return
a:
	return
u:
	Fn1983(m, 42, 73624)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ep
	Fn2092(m, b+1328, b+960, 108416, 1262448)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bD
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	es = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eq
	Fn1291(m, b+1200, b+944, b+928, b+912)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ev
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	d = cU
	goto U
N:
	cM = Fn1985(m, aG, aF)
	a = m.M
	u = cM
	goto O
h:
	P = bw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto v
P:
	if base.F64_ge(g, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
an:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ao:
	P = base.I64_extend_i32_u(aK) | -2212217395085312
	goto v
Q:
	bz = 9221120237041090560
	goto R
x:
	cN = 0
	aI = Fn1963(m, cN, 4)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aI + cO
	bA = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(g, float64(0))
	if uint64(bA) < 4294967296 {
		goto ap
	}
	aJ = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aJ
	aK = aI
	goto ao
ap:
	aJ = 1
	goto aq
S:
	bB = -2243003720663040
	goto T
V:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*int32)(unsafe.Add(a, _consts[14]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c5+c6+B*24)+8))
	aO = c7 + 8
	V = v
	D = B
	W = c3
	goto W
y:
	bj = 72
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[6]))))
	aq = bk * 12
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	if uint32(d2) <= uint32(L) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7]))) = L + bl
	d3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(L)>>4)))) = uint8(bj)
	s = L
as:
	N = d + s
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	b9 = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b9
	bm = b + 352
	i = *(*float64)(unsafe.Add(a, uint32(bm)))
	cb = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	cc = cb + -1
	if 3 < uint64(cc) {
		goto m
	}
	switch base.I32_wrap_i64(cc) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto at
	}
	cd = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cd) {
		goto au
	}
	ce = cd
av:
	R = ce
z:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = d8 + s
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	if R == 0 {
		goto aw
	}
	cg = R
ax:
	*(*int64)(unsafe.Add(a, uint32(bq+d7)+16)) = cg
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ga
	br = b + 336
	j = *(*float64)(unsafe.Add(a, uint32(br)))
	ch = *(*int64)(unsafe.Add(a, uint32(br)+8))
	ci = ch + -1
	if 3 < uint64(ci) {
		goto n
	}
	switch base.I32_wrap_i64(ci) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ay
	}
	cj = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cj) {
		goto az
	}
	ck = cj
aA:
	S = ck
A:
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = eb + s
	*(*int32)(unsafe.Add(a, uint32(bv))) = 2
	if S == 0 {
		goto aB
	}
	cm = S
aC:
	*(*int64)(unsafe.Add(a, uint32(bv+8)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(N))) = 2
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = n
	cn = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(s)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cp
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gb
	Fn232(m, b+1200, b+320, b+304, b+288, b+272)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cr
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	Fn742(m, b+1056, b+256, b+240, b+224, b+208)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gd
	Fn1981(m, b+192)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bI
	goto k
Z:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1))))
	if dc&4 == 0 {
		goto b
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bH == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bH
	dd = *(*int32)(unsafe.Add(a, uint32(k+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(dd)
	goto ab
aa:
	if p&4398046511104 != 0 {
		aR = b + 1200
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
d:
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bK
	gj = *(*float64)(unsafe.Add(a, uint32(aP)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = gj
	au = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	t = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if bK != 6 {
		goto aD
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eM
	Fn572(m, b+1168, b+688)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(bL+-1) {
		goto aE
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto B
	}
C:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bR
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e4
	Fn1291(m, b+1200, b+576, b+560, b+544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e9
aF:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fb
aG:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bT+-1) {
		goto aH
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto D
	}
	goto b
ad:
	if bJ == 0 {
		goto b
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eK
	ac = b + 784
	at = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if at != 1 {
		goto aI
	}
	cu = *(*float64)(unsafe.Add(a, uint32(ac)))
	cv = float64(0)
	E = base.F64_gt(cu, cv) | base.F64_lt(cu, cv)
o:
	if E == 0 {
		goto b
	}
	goto d
aI:
	az = *(*float64)(unsafe.Add(a, uint32(ac)))
	if at&-129 == 67 {
		dh = 0
		di = *(*int32)(unsafe.Add(a, _consts[1]))
		dj = *(*int32)(unsafe.Add(a, uint32(di+base.I32_trunc_sat_f64_u(az))))
		E = base.B2i32(dj != dh)
		goto o
	}
	if at == 4 {
		E = base.F64_ne(az, float64(0))
		goto o
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(az) != 0)
	goto o
aD:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	Fn2092(m, b+1248, b+768, 72288, 1262520)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e0
	Fn1298(m, b+1312, b+752, b+736, b+720, b+704)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aG
B:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	Fn2092(m, b+1200, b+656, 72288, 1166256)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = gk
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eQ
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eV
	Fn1298(m, b+1296, b+640, b+624, b+608, b+592)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aF
aE:
	if bL == 0 {
		goto C
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eO
	ad = b + 672
	av = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if av != 1 {
		goto aJ
	}
	cy = *(*float64)(unsafe.Add(a, uint32(ad)))
	cz = float64(0)
	F = base.F64_gt(cy, cz) | base.F64_lt(cy, cz)
p:
	if F == 0 {
		goto C
	}
	goto B
aJ:
	aA = *(*float64)(unsafe.Add(a, uint32(ad)))
	if av&-129 == 67 {
		dk = 0
		dl = *(*int32)(unsafe.Add(a, _consts[1]))
		dm = *(*int32)(unsafe.Add(a, uint32(dl+base.I32_trunc_sat_f64_u(aA))))
		F = base.B2i32(dm != dk)
		goto p
	}
	if av == 4 {
		F = base.F64_ne(aA, float64(0))
		goto p
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto p
D:
	if Z == 72 {
		goto aK
	}
	if Z != 7 {
		goto aL
	}
	if V != X {
		goto c
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+6)))
	if D != dv {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k+-5)))
	if dw != base.I32_trunc_sat_f64_u(t) {
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.I32_wrap_i64(au) != dx {
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1))))
	if dy&1 != 0 {
		goto c
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ff
	r = b + 1200
	dz = m.G0
	e = dz - 48
	m.G0 = e
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	gl = *(*float64)(unsafe.Add(a, uint32(b+464)))
	aT = aS + base.I32_trunc_sat_f64_u(gl)
	dA = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	af = aS + dA
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+6)))
	if dB != 0 {
		goto aM
	}
	aU = af + l*20
	cE = *(*float64)(unsafe.Add(a, uint32(aU)+8))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+17)))
	if y != 58 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cE
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = y
	bU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(e))) = bU
	Fn2072(m, e+32, e)
	a = m.M
	fg = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r))) = fh
E:
	m.G0 = e + 48
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fk
aO:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if bW == 0 {
		goto b
	}
	if bW != 7 {
		goto aP
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(gq) == 0 {
		goto b
	}
aP:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fH
	aY = b + 384
	aZ = 74728
	a0 = 8
	bX = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if bX&-129 == 67 {
		goto aQ
	}
	w = 0
e:
	if w != 0 {
		goto y
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fN
	a1 = b + 368
	a2 = 86264
	a3 = 23
	bY = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	if bY&-129 == 67 {
		goto aR
	}
	H = 0
q:
	if H != 0 {
		goto y
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fT
	Fn223(m, b+1200, l1, b+176, b+160, b+144)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
aH:
	if bT == 0 {
		goto b
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fd
	ae = b + 528
	aw = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if aw != 1 {
		goto aS
	}
	cC = *(*float64)(unsafe.Add(a, uint32(ae)))
	cD = float64(0)
	G = base.F64_gt(cC, cD) | base.F64_lt(cC, cD)
r:
	if G == 0 {
		goto b
	}
	goto D
aS:
	aB = *(*float64)(unsafe.Add(a, uint32(ae)))
	if aw&-129 == 67 {
		ds = 0
		dt = *(*int32)(unsafe.Add(a, _consts[1]))
		du = *(*int32)(unsafe.Add(a, uint32(dt+base.I32_trunc_sat_f64_u(aB))))
		G = base.B2i32(du != ds)
		goto r
	}
	if aw == 4 {
		G = base.F64_ne(aB, float64(0))
		goto r
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto r
f:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fF
	goto aO
c:
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fB
	Fn1292(m, b+1200, b+448, b+432)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fD
	goto f
aL:
	if Z&-129 != 67 {
		goto c
	}
	if au != 1 {
		goto c
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fv
	Fn688(m, b+1200, b+416, b+400)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fx
	goto f
aK:
	if au != 1 {
		goto c
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto F
	}
	o = base.I32_trunc_sat_f64_u(t)
aT:
	if 2147483646 < uint32(o) {
		goto G
	}
	if base.F64_ne(t, base.F64_convert_i32_u(o)) != 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(dC) <= uint32(o) {
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dD) <= uint32(o) {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dE+o<<3)))
	if q == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto aU
	}
	ay = 1
	aC = base.F64_reinterpret_i64(q)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aC
	goto f
aM:
	aV = l << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(af+l+aV&-64))))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fi
	gm = *(*float64)(unsafe.Add(a, uint32(af+aV+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(r))) = gm
	goto E
aN:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(r))) = cE
	goto E
F:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aV
	}
	aW = 0
aW:
	o = aW
	goto aT
aV:
	aW = -1
	goto aW
G:
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fr
	Fn1292(m, b+1280, b+512, b+496)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto f
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(X)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fm
	Fn1086(m, b+1200, b+480, o)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ay = fn
	aC = gp
	goto H
aU:
	if q&4398046511104 == 0 {
		goto aX
	}
	aX = b + 1200
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ax = fl
	cF = gn
aY:
	if base.I32_wrap_i64(ax) != 0 {
		ay = ax
		aC = cF
		goto H
	}
	goto g
aX:
	ax = int64(uint64(q)>>43) & 255
	cF = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto aY
aQ:
	gr = *(*float64)(unsafe.Add(a, uint32(aY)))
	ag = base.I32_trunc_sat_f64_u(gr)
	if aZ == ag {
		w = 1
		goto e
	}
	dJ = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = ah + ag
	dK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dK != a0 {
		goto aZ
	}
	if bX == 195 {
		goto a0
	}
	dL = Fn2073(m, aZ, ag, a0)
	a = m.M
	w = dL
	goto e
aZ:
	w = dJ
	goto e
a0:
	fI = *(*int64)(unsafe.Add(a, uint32(ai+4)))
	fJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	fK = *(*int64)(unsafe.Add(a, uint32(ai+4)))
	fL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	w = base.B2i32(fI == fJ) & base.B2i32(fK == fL)
	goto e
aR:
	gs = *(*float64)(unsafe.Add(a, uint32(a1)))
	aj = base.I32_trunc_sat_f64_u(gs)
	if a2 == aj {
		H = 1
		goto q
	}
	dM = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = a4 + aj
	dN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if dN != a3 {
		an = dM
		goto s
	}
	if bY == 195 {
		goto a1
	}
	dO = Fn2073(m, a2, aj, a3)
	a = m.M
	H = dO
	goto q
s:
	H = an
	goto q
a1:
	ak = a5 + 4
	al = a4 + 86268
	am = 22
a2:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a8 = base.B2i32(a6 == a7)
	if a6 != a7 {
		an = a8
		goto s
	}
	a9 = 1
	if am != 0 {
		ak = ak + a9
		al = al + a9
		am = am + -1
		goto a2
	}
	an = a8
	goto s
ae:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f5
	Fn2092(m, b+1200, b+96, 108416, 1262592)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b7
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(I)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b8
	gu = *(*float64)(unsafe.Add(a, uint32(I)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	Fn1291(m, b+1376, b+80, b+64, b+48)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto am
af:
	dU = Fn1985(m, bd, bc)
	a = m.M
	x = dU
	goto ag
l:
	Q = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto w
ah:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
a3:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	bh = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a4:
	Q = base.I64_extend_i32_u(bh) | -2212217395085312
	goto w
ai:
	b2 = 9221120237041090560
	goto aj
I:
	dV = 0
	bf = Fn1963(m, dV, 4)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = bf + dW
	b3 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(h, float64(0))
	if uint64(b3) < 4294967296 {
		goto a5
	}
	bg = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bg
	bh = bf
	goto a4
a5:
	bg = 1
	goto a6
ak:
	b4 = -2243003720663040
	goto al
ar:
	d4 = Fn1985(m, bl, bj)
	a = m.M
	s = d4
	goto as
m:
	R = cb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
at:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
a7:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a8:
	R = base.I64_extend_i32_u(bp) | -2212217395085312
	goto z
au:
	ce = 9221120237041090560
	goto av
J:
	d5 = 0
	bn = Fn1963(m, d5, 4)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = bn + d6
	cf = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(i, float64(0))
	if uint64(cf) < 4294967296 {
		goto a9
	}
	bo = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bo
	bp = bn
	goto a8
a9:
	bo = 1
	goto ba
aw:
	cg = -2243003720663040
	goto ax
n:
	S = ch<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto A
ay:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto n
	}
bb:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	bu = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bc:
	S = base.I64_extend_i32_u(bu) | -2212217395085312
	goto A
az:
	ck = 9221120237041090560
	goto aA
K:
	d9 = 0
	bs = Fn1963(m, d9, 4)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	as = bs + ea
	cl = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(j, float64(0))
	if uint64(cl) < 4294967296 {
		goto bd
	}
	bt = 2
be:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bt
	bu = bs
	goto bc
bd:
	bt = 1
	goto be
aB:
	cm = -2243003720663040
	goto aC
}
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dW, b, dX, dY, dZ, r, aH, aI, ah, I, d0, d1, d2, d3, F, d4 int32
	var aJ, J, aK, K, aL, aM, L, d5, d6, d7, d8, d9, aN, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, aO, ej, ek, el, em, en, eo, ep, eq, aP int32
	var aQ, aR, er, aS, es, et, aT, aU, ai, N, eu, ev, ew, G, O, aV int32
	var ex, aW, ey, aj, aX, aY, ez, eA, aZ, eB, eC, eD, eE, eF, a0, a1 int32
	var a2, eG, a3, a4, a5, a6, a7, ak, P, eH, eI, eJ, u, Q, a8, eK int32
	var a9, eL, al, ba, bb, eM, eN, bc, bd, eO, be, eP, am, bf, bg, eQ int32
	var bh, eR, eS, eT, eU, eV, bi, bj, bk, eW, bl, bm, bn, eX, bo, bp int32
	var bq, br, bs, an, R, eY, eZ, e0, t, S, bt, e1, bu, e2, ao, bv int32
	var bw, e3, e4, bx, by, e5, bz, e6, ap, bA, bB, e7, bC, bD, e8, bE int32
	var e9, aq, bF, bG, fa, bH, fb, fc, fd, bI, bJ, bK, fe, bL, bM, bN int32
	var ff, bO, bP, bQ, fg, bR, bS, bT, bU, bV, ar, T, fh, fi, fj, s int32
	var U, bW, fk, bX, fl, as, bY, bZ, fm, fn, b0, b1, fo, b2, fp, at int32
	var b3, b4, fq, b5, b6, fr, b7, fs, au, b8, b9, ft, ca, cb, fu, cc int32
	var fv, av, cd, ce, fw, cf, fx, fy int32
	var d, fz, fA, cg, ch, fB, fC, fD, fE, fF, fG, fH, fI, ci, fJ, cj int64
	var fK, fL, fM, fN, ck, fO, fP, fQ, fR, fS, cl, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, cm, f4, cn, f5, f6, f7, f8, co, f9, ga int64
	var gb, gc, gd, ge, gf, gg, cp, gh, gi, gj, cq, gk, gl, gm, gn, gp int64
	var gq, gr, cr, cs, ct, cu, cv, V, cw, cx, gs, gt, gu, cy, gv, gw int64
	var gx, gy, gz, aw, gA, gB, gC, gD, gE, gF, cz, cA, cB, cC, cD, W int64
	var cE, gG, gH, cF, cG, cH, cI, cJ, X, cK, cL, gI, gJ, gK, cM, gL int64
	var gM, gN, gO, gP, Y, gQ, gR, gS, gT, gU, gV, cN, gW, gX, cO, cP int64
	var cQ, cR, cS, Z, cT, gY, gZ, cU, cV, cW, cX, cY, aa, cZ, g0, g1 int64
	var c0, c1, c2, c3, c4, ab, c5, c6, g2, g3, g4, H, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, c7, c8, c9, da, db, ac, dc, hf, hg, dd int64
	var de, df, dg, dh, ad, di, hh, hi, dj, dk, dl, dm, dn, ae, do, hj int64
	var hk, dp, dq, dr, ds, dt, af, du, dv, hl, hm, hn, dw, e, dx, dy int64
	var ho, hp int64
	var c, hq, dz, dA, hr, hs, ht, hu, ag, hv, hw, hx, hy, v, dB, ax float64
	var dC, dD, hz, f, hA, g, hB, w, dE, ay, dF, x, dG, az, dH, h float64
	var i, hC, y, dI, aA, dJ, z, dK, aB, dL, A, dM, aC, dN, j, k float64
	var l, B, dO, aD, dP, C, dQ, aE, dR, D, dS, aF, dT, E, dU, aG float64
	var dV, n, o, p, q float64
	_, _, _, _ = d5, eE, eU, fc
	dW = m.G0
	b = dW - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dX-(b+1152)) < 131073 {
		goto q
	}
	Fn465(m, b+1152)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	dZ = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[6]))))
	ah = aH * 12
	I = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	if uint32(d0) <= uint32(I) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7]))) = I + aI
	d1 = *(*int32)(unsafe.Add(a, _consts[9]))
	d2 = 72
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(I)>>4)))) = uint8(d2)
	F = I
U:
	d4 = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aJ + F
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 4
	aK = F + 16
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	base.MemoryFill(m, aJ+aK, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(r+F))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(F)
	K = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d5 = base.B2i32(L != 195)
	c = float64(0)
c:
	if L != 72 {
		goto V
	}
	hq = *(*float64)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(hq))))
	dA = base.F64_convert_i32_u(d6)
W:
	if base.F64_lt(c, dA) != 0 {
		goto r
	}
X:
	dw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dw
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	dx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	dy = 4678818899884507136
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dx
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	Fn1130(m, l0, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	fy = m.ExcPending
	if fy == 0 {
		m.G0 = b + 3232
		return
	}
a:
	return
T:
	d3 = Fn1985(m, aI, 72)
	a = m.M
	F = d3
	goto U
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c
	if L != 195 {
		goto d
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto d
	}
	hr = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = r + base.I32_trunc_sat_f64_u(hr)
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(c, base.F64_convert_i32_s(ea)) == 0 {
		goto d
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(eb)
Y:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ci
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4677832637954392064
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cj
	if ci != cj {
		goto Z
	}
	hs = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_ge(hs, float64(55296)) != 0 {
		goto s
	}
	f = c
b:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4638707616191610880
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cq
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if gk != cq {
		goto aa
	}
	hA = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_lt(hA, float64(128)) != 0 {
		goto t
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4656722014701092864
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cy
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if gv != cy {
		goto ac
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_lt(hB, float64(2048)) != 0 {
		goto u
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4679240012837945344
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cM
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if gL != cM {
		goto ae
	}
	hC = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_lt(hC, float64(65536)) != 0 {
		goto v
	}
af:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	fc = base.B2i32(H == 1)
	if H == 1 {
		bI = b + 1120
		goto ag
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g6
	Fn773(m, b+3216, b+416)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	bI = b + 3216
ag:
	B = *(*float64)(unsafe.Add(a, uint32(bI)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(bK>>18 | 240)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	if H == 1 {
		bL = b + 1120
		goto aj
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g8
	Fn773(m, b+3216, b+400)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bL = b + 3216
aj:
	C = *(*float64)(unsafe.Add(a, uint32(bL)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(int32(uint32(bN)>>12)&63 | 128)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	if H == 1 {
		bO = b + 1120
		goto am
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ha
	Fn773(m, b+3216, b+384)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bO = b + 3216
am:
	D = *(*float64)(unsafe.Add(a, uint32(bO)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	bQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(int32(uint32(bQ)>>6)&63 | 128)
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	if H == 1 {
		bR = b + 1120
		goto ap
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hc
	Fn773(m, b+3216, b+368)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bR = b + 3216
ap:
	E = *(*float64)(unsafe.Add(a, uint32(bR)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bT&63 | 128)
	bU = 72
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[6]))))
	ar = aM * 12
	T = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	fh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
	if uint32(fh) <= uint32(T) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7]))) = T + bV
	fi = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(fi+int32(uint32(T)>>4)))) = uint8(bU)
	s = T
at:
	U = r + s
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = he
	bW = b + 352
	n = *(*float64)(unsafe.Add(a, uint32(bW)))
	c7 = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	c8 = c7 + -1
	if 3 < uint64(c8) {
		goto e
	}
	switch base.I32_wrap_i64(c8) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto au
	}
	c9 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(c9) {
		goto av
	}
	da = c9
aw:
	ac = da
w:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = fn + s
	*(*int32)(unsafe.Add(a, uint32(b0))) = 1
	if ac == 0 {
		goto ax
	}
	dc = ac
ay:
	*(*int64)(unsafe.Add(a, uint32(b0+fm)+16)) = dc
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hg
	b1 = b + 336
	o = *(*float64)(unsafe.Add(a, uint32(b1)))
	dd = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	de = dd + -1
	if 3 < uint64(de) {
		goto f
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto az
	}
	df = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(df) {
		goto aA
	}
	dg = df
aB:
	ad = dg
x:
	fq = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = fq + s
	*(*int32)(unsafe.Add(a, uint32(b5))) = 2
	if ad == 0 {
		goto aC
	}
	di = ad
aD:
	*(*int64)(unsafe.Add(a, uint32(b5+8)+16)) = di
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hi
	b6 = b + 320
	p = *(*float64)(unsafe.Add(a, uint32(b6)))
	dj = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	dk = dj + -1
	if 3 < uint64(dk) {
		goto g
	}
	switch base.I32_wrap_i64(dk) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aE
	}
	dl = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(dl) {
		goto aF
	}
	dm = dl
aG:
	ae = dm
y:
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = ft + s
	*(*int32)(unsafe.Add(a, uint32(ca))) = 3
	if ae == 0 {
		goto aH
	}
	do = ae
aI:
	*(*int64)(unsafe.Add(a, uint32(ca+16)+16)) = do
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hk
	cb = b + 304
	q = *(*float64)(unsafe.Add(a, uint32(cb)))
	dp = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	dq = dp + -1
	if 3 < uint64(dq) {
		goto h
	}
	switch base.I32_wrap_i64(dq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aJ
	}
	dr = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(dr) {
		goto aK
	}
	ds = dr
aL:
	af = ds
z:
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = fw + s
	*(*int32)(unsafe.Add(a, uint32(cf))) = 4
	if af == 0 {
		goto aM
	}
	du = af
aN:
	*(*int64)(unsafe.Add(a, uint32(cf+24)+16)) = du
	*(*int32)(unsafe.Add(a, uint32(U))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(s)
	dv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dv
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hn
	Fn660(m, b+3216, b+288, b+272)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	c = base.F64_add(f, float64(1))
	goto c
aO:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fE
	d8 = Fn2087(m, b+880, b+864)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != -1 {
		goto X
	}
	goto r
V:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fA
	Fn1299(m, b+3216, b+896)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = dz
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ch
	if cg != ch {
		goto aO
	}
	dA = dz
	goto W
d:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fI
	Fn1307(m, b+1088, b+768, b+752)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto Y
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4678114112931102720
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ck
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if fO != ck {
		goto aP
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_lt(ht, float64(57344)) != 0 {
		goto A
	}
	f = c
	goto b
Z:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fN
	ed = Fn2087(m, b+736, b+720)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if 1 < uint32(ed) {
		f = c
		goto b
	}
	goto s
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4677973375442747392
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cl
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if fT != cl {
		goto aQ
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_lt(hu, float64(56320)) != 0 {
		goto B
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 0
aS:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cm
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4677973375442747392
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cn
	if cm != cn {
		goto aT
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_ge(hw, float64(56320)) != 0 {
		goto C
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4679239600521084928
	f = c
	goto b
aP:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fS
	ef = Fn2087(m, b+704, b+688)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != -1 {
		f = c
		goto b
	}
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	ag = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ag
	if L != 195 {
		goto j
	}
	if base.F64_ge(ag, float64(0)) == 0 {
		goto j
	}
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = r + base.I32_trunc_sat_f64_u(hv)
	ej = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(ag, base.F64_convert_i32_s(ej)) == 0 {
		goto j
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(ag))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(ek)
aU:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f3
	goto aS
aQ:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fX
	eh = Fn2087(m, b+672, b+656)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh != -1 {
		goto aR
	}
	goto B
j:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f1
	Fn1307(m, b+1056, b+640, b+624)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aU
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4678114112931102720
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = co
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if f9 != co {
		goto aV
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_lt(hx, float64(57344)) == 0 {
		goto i
	}
aW:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if ge == 1 {
		aP = b + 1120
		goto aX
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gg
	Fn773(m, b+3216, b+544)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	aP = b + 3216
aX:
	hy = *(*float64)(unsafe.Add(a, uint32(aP)))
	v = base.F64_add(hy, float64(-55296))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
aZ:
	dD = base.F64_add(base.F64_convert_i32_s(aR<<10), float64(65536))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dD
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cp
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if gh == cp {
		aS = b + 1072
		goto a0
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gj
	Fn773(m, b+3216, b+528)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aS = b + 3216
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	hz = *(*float64)(unsafe.Add(a, uint32(aS)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_add(dD, base.F64_add(hz, float64(-56320)))
	f = base.F64_add(c, float64(1))
	goto b
aT:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f8
	em = Fn2087(m, b+608, b+592)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if 1 < uint32(em) {
		goto i
	}
	goto C
aV:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gd
	eo = Fn2087(m, b+576, b+560)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != -1 {
		goto i
	}
	goto aW
aY:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aQ = 0
		goto a1
	}
	dB = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), dB)), v)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto a2
	}
	dC = ax
a3:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dC))
a1:
	aR = aQ
	goto aZ
a2:
	dC = base.F64_add(ax, dB)
	goto a3
t:
	aT = 72
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[6]))))
	ai = K * 12
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	eu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8])))
	if uint32(eu) <= uint32(N) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7]))) = N + aU
	ev = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(ev+int32(uint32(N)>>4)))) = uint8(aT)
	G = N
a5:
	O = r + G
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gr
	aV = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(aV)))
	cr = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto k
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto a6
	}
	ct = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ct) {
		goto a7
	}
	cu = ct
a8:
	V = cu
D:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = eA + G
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 1
	if V == 0 {
		goto a9
	}
	cw = V
ba:
	*(*int64)(unsafe.Add(a, uint32(aZ+ez)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(G)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = gu
	Fn660(m, b+3216, b+16, b)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c = base.F64_add(f, float64(1))
	goto c
aa:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gp
	es = Fn2087(m, b+512, b+496)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != -1 {
		goto ab
	}
	goto t
a4:
	ew = Fn1985(m, aU, aT)
	a = m.M
	G = ew
	goto a5
k:
	V = cr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto D
a6:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
bb:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	aY = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bc:
	V = base.I64_extend_i32_u(aY) | -2212217395085312
	goto D
a7:
	cu = 9221120237041090560
	goto a8
E:
	ex = 0
	aW = Fn1963(m, ex, 4)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = aW + ey
	cv = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(g, float64(0))
	if uint64(cv) < 4294967296 {
		goto bd
	}
	aX = 2
be:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	aY = aW
	goto bc
bd:
	aX = 1
	goto be
a9:
	cw = -2243003720663040
	goto ba
u:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	eE = base.B2i32(aw == 1)
	if aw == 1 {
		a0 = b + 1120
		goto bf
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gB
	Fn773(m, b+3216, b+128)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	a0 = b + 3216
bf:
	w = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bh:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(a2>>6 | 192)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	if aw == 1 {
		a3 = b + 1120
		goto bi
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gD
	Fn773(m, b+3216, b+112)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	a3 = b + 3216
bi:
	x = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bj
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(a5&63 | 128)
	a6 = 72
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[6]))))
	ak = K * 12
	P = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	eH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	if uint32(eH) <= uint32(P) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7]))) = P + a7
	eI = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(P)>>4)))) = uint8(a6)
	u = P
bm:
	Q = r + u
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gF
	a8 = b + 96
	h = *(*float64)(unsafe.Add(a, uint32(a8)))
	cz = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	cA = cz + -1
	if 3 < uint64(cA) {
		goto l
	}
	switch base.I32_wrap_i64(cA) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bn
	}
	cB = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cB) {
		goto bo
	}
	cC = cB
bp:
	W = cC
F:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = eN + u
	*(*int32)(unsafe.Add(a, uint32(bc))) = 1
	if W == 0 {
		goto bq
	}
	cE = W
br:
	*(*int64)(unsafe.Add(a, uint32(bc+eM)+16)) = cE
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gH
	bd = b + 80
	i = *(*float64)(unsafe.Add(a, uint32(bd)))
	cF = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	cG = cF + -1
	if 3 < uint64(cG) {
		goto m
	}
	switch base.I32_wrap_i64(cG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bs
	}
	cH = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cH) {
		goto bt
	}
	cI = cH
bu:
	X = cI
G:
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = eQ + u
	*(*int32)(unsafe.Add(a, uint32(bh))) = 2
	if X == 0 {
		goto bv
	}
	cK = X
bw:
	*(*int64)(unsafe.Add(a, uint32(bh+8)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(u)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gK
	Fn660(m, b+3216, b+64, b+48)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	c = base.F64_add(f, float64(1))
	goto c
ac:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gz
	eC = Fn2087(m, b+480, b+464)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != -1 {
		goto ad
	}
	goto u
bg:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		a1 = 0
		goto bx
	}
	dE = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), dE)), w)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto by
	}
	dF = ay
bz:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dF))
bx:
	a2 = a1
	goto bh
by:
	dF = base.F64_add(ay, dE)
	goto bz
bj:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		a4 = 0
		goto bA
	}
	dG = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), dG)), x)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bB
	}
	dH = az
bC:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dH))
bA:
	a5 = a4
	goto bk
bB:
	dH = base.F64_add(az, dG)
	goto bC
bl:
	eJ = Fn1985(m, a7, a6)
	a = m.M
	u = eJ
	goto bm
l:
	W = cz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto F
bn:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
bD:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	bb = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bE:
	W = base.I64_extend_i32_u(bb) | -2212217395085312
	goto F
bo:
	cC = 9221120237041090560
	goto bp
H:
	eK = 0
	a9 = Fn1963(m, eK, 4)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, _consts[1]))
	al = a9 + eL
	cD = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(h, float64(0))
	if uint64(cD) < 4294967296 {
		goto bF
	}
	ba = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ba
	bb = a9
	goto bE
bF:
	ba = 1
	goto bG
bq:
	cE = -2243003720663040
	goto br
m:
	X = cF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto G
bs:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
bH:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	bg = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bI:
	X = base.I64_extend_i32_u(bg) | -2212217395085312
	goto G
bt:
	cI = 9221120237041090560
	goto bu
I:
	eO = 0
	be = Fn1963(m, eO, 4)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	am = be + eP
	cJ = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(am))) = base.F64_lt(i, float64(0))
	if uint64(cJ) < 4294967296 {
		goto bJ
	}
	bf = 2
bK:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bf
	bg = be
	goto bI
bJ:
	bf = 1
	goto bK
bv:
	cK = -2243003720663040
	goto bw
v:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	eU = base.B2i32(Y == 1)
	if Y == 1 {
		bi = b + 1120
		goto bL
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gR
	Fn773(m, b+3216, b+256)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bi = b + 3216
bL:
	y = *(*float64)(unsafe.Add(a, uint32(bi)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto bM
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
bN:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(bk>>12 | 224)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	if Y == 1 {
		bl = b + 1120
		goto bO
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gT
	Fn773(m, b+3216, b+240)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bl = b + 3216
bO:
	z = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto bP
	}
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(int32(uint32(bn)>>6)&63 | 128)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	if Y == 1 {
		bo = b + 1120
		goto bR
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gV
	Fn773(m, b+3216, b+224)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bo = b + 3216
bR:
	A = *(*float64)(unsafe.Add(a, uint32(bo)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bS
	}
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(bq&63 | 128)
	br = 72
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[6]))))
	an = aL * 12
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	if uint32(eY) <= uint32(R) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7]))) = R + bs
	eZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(eZ+int32(uint32(R)>>4)))) = uint8(br)
	t = R
bV:
	S = r + t
	cN = 3
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gX
	bt = b + 208
	j = *(*float64)(unsafe.Add(a, uint32(bt)))
	cO = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	cP = cO + -1
	if uint64(cN) < uint64(cP) {
		goto n
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bW
	}
	cQ = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cQ) {
		goto bX
	}
	cR = cQ
bY:
	Z = cR
J:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = e4 + t
	*(*int32)(unsafe.Add(a, uint32(bx))) = 1
	if Z == 0 {
		goto bZ
	}
	cT = Z
b0:
	*(*int64)(unsafe.Add(a, uint32(bx+e3)+16)) = cT
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gZ
	by = b + 192
	k = *(*float64)(unsafe.Add(a, uint32(by)))
	cU = *(*int64)(unsafe.Add(a, uint32(by)+8))
	cV = cU + -1
	if 3 < uint64(cV) {
		goto o
	}
	switch base.I32_wrap_i64(cV) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto b1
	}
	cW = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cW) {
		goto b2
	}
	cX = cW
b3:
	aa = cX
K:
	e7 = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = e7 + t
	*(*int32)(unsafe.Add(a, uint32(bC))) = 2
	if aa == 0 {
		goto b4
	}
	cZ = aa
b5:
	*(*int64)(unsafe.Add(a, uint32(bC+8)+16)) = cZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g1
	bD = b + 176
	l = *(*float64)(unsafe.Add(a, uint32(bD)))
	c0 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto p
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto b6
	}
	c2 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(c2) {
		goto b7
	}
	c3 = c2
b8:
	ab = c3
L:
	fa = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = fa + t
	*(*int32)(unsafe.Add(a, uint32(bH))) = 3
	if ab == 0 {
		goto b9
	}
	c5 = ab
ca:
	*(*int64)(unsafe.Add(a, uint32(bH+16)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(S))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(t)
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c6
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g4
	Fn660(m, b+3216, b+160, b+144)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	c = base.F64_add(f, float64(1))
	goto c
ae:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gP
	eS = Fn2087(m, b+448, b+432)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS != -1 {
		goto af
	}
	goto v
bM:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		bj = 0
		goto cb
	}
	dI = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), dI)), y)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto cc
	}
	dJ = aA
cd:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dJ))
cb:
	bk = bj
	goto bN
cc:
	dJ = base.F64_add(aA, dI)
	goto cd
bP:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		bm = 0
		goto ce
	}
	dK = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), dK)), z)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto cf
	}
	dL = aB
cg:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dL))
ce:
	bn = bm
	goto bQ
cf:
	dL = base.F64_add(aB, dK)
	goto cg
bS:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		bp = 0
		goto ch
	}
	dM = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), dM)), A)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto ci
	}
	dN = aC
cj:
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dN))
ch:
	bq = bp
	goto bT
ci:
	dN = base.F64_add(aC, dM)
	goto cj
bU:
	e0 = Fn1985(m, bs, br)
	a = m.M
	t = e0
	goto bV
n:
	Z = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto J
bW:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ck
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto n
	}
ck:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	bw = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
cl:
	Z = base.I64_extend_i32_u(bw) | -2212217395085312
	goto J
bX:
	cR = 9221120237041090560
	goto bY
M:
	e1 = 0
	bu = Fn1963(m, e1, 4)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = bu + e2
	cS = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(j, float64(0))
	if uint64(cS) < 4294967296 {
		goto cm
	}
	bv = 2
cn:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bv
	bw = bu
	goto cl
cm:
	bv = 1
	goto cn
bZ:
	cT = -2243003720663040
	goto b0
o:
	aa = cU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto K
b1:
	if base.F64_ge(k, float64(0)) == 0 {
		goto co
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto o
	}
co:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	bB = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
cp:
	aa = base.I64_extend_i32_u(bB) | -2212217395085312
	goto K
b2:
	cX = 9221120237041090560
	goto b3
N:
	e5 = 0
	bz = Fn1963(m, e5, 4)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = bz + e6
	cY = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(k, float64(0))
	if uint64(cY) < 4294967296 {
		goto cq
	}
	bA = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bA
	bB = bz
	goto cp
cq:
	bA = 1
	goto cr
b4:
	cZ = -2243003720663040
	goto b5
p:
	ab = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto L
b6:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cs
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto p
	}
cs:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bG = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
ct:
	ab = base.I64_extend_i32_u(bG) | -2212217395085312
	goto L
b7:
	c3 = 9221120237041090560
	goto b8
O:
	e8 = 0
	bE = Fn1963(m, e8, 4)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = bE + e9
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(l, float64(0))
	if uint64(c4) < 4294967296 {
		goto cu
	}
	bF = 2
cv:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bF
	bG = bE
	goto ct
cu:
	bF = 1
	goto cv
b9:
	c5 = -2243003720663040
	goto ca
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bJ = 0
		goto cw
	}
	dO = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), dO)), B)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto cx
	}
	dP = aD
cy:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dP))
cw:
	bK = bJ
	goto ai
cx:
	dP = base.F64_add(aD, dO)
	goto cy
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bM = 0
		goto cz
	}
	dQ = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), dQ)), C)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto cA
	}
	dR = aE
cB:
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dR))
cz:
	bN = bM
	goto al
cA:
	dR = base.F64_add(aE, dQ)
	goto cB
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		bP = 0
		goto cC
	}
	dS = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), dS)), D)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto cD
	}
	dT = aF
cE:
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dT))
cC:
	bQ = bP
	goto ao
cD:
	dT = base.F64_add(aF, dS)
	goto cE
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		bS = 0
		goto cF
	}
	dU = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), dU)), E)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto cG
	}
	dV = aG
cH:
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dV))
cF:
	bT = bS
	goto ar
cG:
	dV = base.F64_add(aG, dU)
	goto cH
as:
	fj = Fn1985(m, bV, bU)
	a = m.M
	s = fj
	goto at
e:
	ac = c7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto w
au:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cI
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto e
	}
cI:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	bZ = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cJ:
	ac = base.I64_extend_i32_u(bZ) | -2212217395085312
	goto w
av:
	da = 9221120237041090560
	goto aw
P:
	fk = 0
	bX = Fn1963(m, fk, 4)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	as = bX + fl
	db = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(n, float64(0))
	if uint64(db) < 4294967296 {
		goto cK
	}
	bY = 2
cL:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bY
	bZ = bX
	goto cJ
cK:
	bY = 1
	goto cL
ax:
	dc = -2243003720663040
	goto ay
f:
	ad = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto x
az:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cM
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
cM:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	b4 = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cN:
	ad = base.I64_extend_i32_u(b4) | -2212217395085312
	goto x
aA:
	dg = 9221120237041090560
	goto aB
Q:
	fo = 0
	b2 = Fn1963(m, fo, 4)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	at = b2 + fp
	dh = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(at))) = base.F64_lt(o, float64(0))
	if uint64(dh) < 4294967296 {
		goto cO
	}
	b3 = 2
cP:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = b3
	b4 = b2
	goto cN
cO:
	b3 = 1
	goto cP
aC:
	di = -2243003720663040
	goto aD
g:
	ae = dj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto y
aE:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cQ
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
cQ:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	b9 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cR:
	ae = base.I64_extend_i32_u(b9) | -2212217395085312
	goto y
aF:
	dm = 9221120237041090560
	goto aG
R:
	fr = 0
	b7 = Fn1963(m, fr, 4)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, _consts[1]))
	au = b7 + fs
	dn = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(p, float64(0))
	if uint64(dn) < 4294967296 {
		goto cS
	}
	b8 = 2
cT:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = b8
	b9 = b7
	goto cR
cS:
	b8 = 1
	goto cT
aH:
	do = -2243003720663040
	goto aI
h:
	af = dp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto z
aJ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cU
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto h
	}
cU:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	ce = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cV:
	af = base.I64_extend_i32_u(ce) | -2212217395085312
	goto z
aK:
	ds = 9221120237041090560
	goto aL
S:
	fu = 0
	cc = Fn1963(m, fu, 4)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, _consts[1]))
	av = cc + fv
	dt = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(q, float64(0))
	if uint64(dt) < 4294967296 {
		goto cW
	}
	cd = 2
cX:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cd
	ce = cc
	goto cV
cW:
	cd = 1
	goto cX
aM:
	du = -2243003720663040
	goto aN
}
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ci, b, cj, ck, g, ag, ah, N, x, cl, cm, cn, co, e, cp, ai int32
	var cq, aj, cr, c, cs, ak, ct, al, am, cu, cv, cw, cx, an, ao, ap int32
	var O, y, cy, cz, cA, n, z, aq, cB, ar, cC, P, as, at, cD, cE int32
	var au, cF, cG, cH, o, av, cI, aw, ax, ay, az, cJ, cK, aA, aB, cL int32
	var cM, aC, cN, aD, aE, cO, cP, cQ, aF, aG, aH, Q, cR, R, S, cS int32
	var cT, p, aI, aJ, aK, T, cU, U, V, cV, cW, q, cX, r, l, cY int32
	var j, aL, aM, cZ, A, c0, c1, c2, W, aN, aO, c3, c4, c5, aP, c6 int32
	var c7, c8, aQ, aR, c9, aS, da, aT, db, aU, dc, dd, de, s, df, aV int32
	var aW, aX, X, dg, Y, Z, dh, di, t, aY, aZ, a0, aa, dj, ab, ac int32
	var dk, dl, u, v, a1, a2, dm, a3, dn, a4, a5, do, dp, dq, a6, dr int32
	var ds, a7, a8, a9, ad, B, dt, du, dv, w, C, ba, dw, bb, dx, ae int32
	var bc, bd, dy, dz, be, dA, dB, dC, dD, dE, dF, dG, dH int32
	var d, bf, dI, dJ, dK, dL, dM, dN, dO, dP, af, dQ, dR, dS, bg, bh int64
	var bi, bj, bk, D, bl, bm, dT, dU, dV, dW, dX, dY, dZ, bn, bo, d0 int64
	var d1, d2, d3, bp, bq, d4, d5, d6, d7, br, E, bs, d8, d9, ea, eb int64
	var bt, bu, bv, bw, F, bx, ec, ed, ee, ef, eg, eh, by, ei, bz, ej int64
	var bA, ek, el, em, en, eo, ep, bB, eq, er, es, et, eu, ev, ew, ex int64
	var G, ey, ez, bC, eA, eB, eC, eD, eE, bD, bE, bF, eF, eG, eH, eI int64
	var eJ, bG, eK, H, eL, eM, eN, eO, eP, eQ, bH, bI, I, eR, eS, eT int64
	var eU, bJ, bK, eV, eW, eX, eY, J, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, bL, fg, fh, fi, bM, fj, bN int64
	var fk, fl, fm, fn, fo, fp, bO, fq, fr, fs, ft, fu, fv, bP, fw, bQ int64
	var fx, fy, bR, bS, bT, bU, bV, bW, bX, K, bY, k, bZ, b0, b1, fz int64
	var f, fA, fB, fC, fD, b2, fE, b3, b4, b5, fF, b6, b7 int64
	var fG, b8, fH, h, fI, fJ, L, b9, fK, ca, cb, cc, cd, ce, fL, fM float64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, cf, cg, ch, fX, fY, fZ float64
	var f0, f1, f2, f3, f4, f5, i, f6, f7 float64
	ci = m.G0
	b = ci - 3552
	m.G0 = b
	if 33030144 <= uint32(b+1488) {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cj-(b+1488)) < 131073 {
		goto n
	}
	Fn465(m, b+1488)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[6]))))
	N = ag * 12
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	if uint32(cl) <= uint32(x) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7]))) = x + ah
	cm = *(*int32)(unsafe.Add(a, _consts[9]))
	cn = 37
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(x)>>4)))) = uint8(cn)
	e = x
y:
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cp+e))) = l1
	ai = 0
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = cq + e + ai
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(ai)
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cr+e)+4)) = 1
	c = g + e
	fG = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = fG
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bf)
	if uint32(base.I32_wrap_i64(bf)) < 3 {
		goto h
	}
	cs = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak == cs {
		goto h
	}
	if uint32(e) < uint32(ak) {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	al = int32(uint32(e) >> 5)
	am = ct + al&134217472 + al&224
	dI = *(*int64)(unsafe.Add(a, uint32(am)))
	dJ = *(*int64)(unsafe.Add(a, uint32(am)+16))
	if dI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(dJ^-1) == 0 {
		goto h
	}
z:
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(e)>>9)))) = uint8(cv)
h:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dN
	Fn1292(m, b+3536, b+1024, b+1008)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dP
	b8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if af != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(b8) != 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cx != 72 {
		goto A
	}
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dQ
	fH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fH
	an = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ao = 72
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[6]))))
	O = an * 12
	y = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	if uint32(cy) <= uint32(y) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7]))) = y + ap
	cz = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(y)>>4)))) = uint8(ao)
	n = y
C:
	z = g + n
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dS
	aq = b + 768
	h = *(*float64)(unsafe.Add(a, uint32(aq)))
	bg = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	bh = bg + -1
	if 3 < uint64(bh) {
		goto i
	}
	switch base.I32_wrap_i64(bh) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto D
	}
	bi = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bi) {
		goto E
	}
	bj = bi
F:
	D = bj
p:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	au = cE + n
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	if D == 0 {
		goto G
	}
	bl = D
H:
	*(*int64)(unsafe.Add(a, uint32(au+cD)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(n)
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dT
	Fn660(m, b+3536, b+752, b+736)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
b:
	fL = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fL
	by = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ei
	Fn2092(m, b+3536, b+720, 73776, 1135512)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = fM
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ej
	aF = b + 704
	aG = 73792
	aH = 9
	bA = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if bA&-129 == 67 {
		goto I
	}
	p = 0
c:
	if p != 0 {
		goto J
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ep
	aI = b + 672
	aJ = 73808
	aK = 8
	bB = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if bB&-129 == 67 {
		goto K
	}
	q = 0
d:
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eu
	fP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fP
	if q == 0 {
		goto L
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ew
	Fn2092(m, b+3536, b+656, 73824, 1135656)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ex
	*(*float64)(unsafe.Add(a, uint32(l2))) = fQ
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ez
	r = b + 640
	l = b + 624
	cY = m.G0
	j = cY - 32
	m.G0 = j
	bC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if bC != 1 {
		goto M
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	fR = *(*float64)(unsafe.Add(a, uint32(r)))
	fS = *(*float64)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(eA == 1) & base.F64_eq(fR, fS)
j:
	m.G0 = j + 32
	if A == 0 {
		goto N
	}
	fV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = fV
	bD = 4679809559861133312
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bE
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eF
	Fn604(m, b+3536, b+608, b+592)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if base.F64_eq(fW, float64(0)) != 0 {
		goto O
	}
N:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eH
	Fn1981(m, b+416)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	co = Fn1985(m, ah, 37)
	a = m.M
	e = co
	goto y
o:
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bp = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = L
	b9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bq != 1 {
		goto P
	}
	if o != 1 {
		goto e
	}
	if base.F64_ne(b9, L) != 0 {
		goto e
	}
	goto b
A:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dZ
	Fn2092(m, b+3536, b+832, 108416, 1256112)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fI
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bn
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bo
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bo
	Fn1291(m, b+3536, b+816, b+800, b+784)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
B:
	cA = Fn1985(m, ap, ao)
	a = m.M
	n = cA
	goto C
i:
	D = bg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto p
D:
	if base.F64_ge(h, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
Q:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
R:
	D = base.I64_extend_i32_u(at) | -2212217395085312
	goto p
E:
	bj = 9221120237041090560
	goto F
q:
	cB = 0
	ar = Fn1963(m, cB, 4)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	P = ar + cC
	bk = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(h, float64(0))
	if uint64(bk) < 4294967296 {
		goto S
	}
	as = 2
T:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = as
	at = ar
	goto R
S:
	as = 1
	goto T
G:
	bl = -2243003720663040
	goto H
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = ca
	if ax&255 != 32 {
		goto U
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = g + ay
	E = int64(*(*uint8)(unsafe.Add(a, uint32(az)+2304)))
	cb = *(*float64)(unsafe.Add(a, uint32(az)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = cb
	bs = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bs
	cc = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = E
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = E
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eb
	Fn1038(m, b+3536, b+880, b+864, b+848)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
V:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = b8
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto b
	}
	cM = 0
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if aC == cM {
		goto s
	}
	if uint32(e) < uint32(aC) {
		goto W
	}
	cN = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = int32(uint32(e) >> 5)
	aE = cN + aD&134217472 + aD&224
	eg = *(*int64)(unsafe.Add(a, uint32(aE)))
	eh = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if eg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(eh^-1) == 0 {
		goto s
	}
W:
	cO = *(*int32)(unsafe.Add(a, _consts[4]))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(e)>>9)))) = uint8(cP)
s:
	goto b
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ax = aw
	br = base.I64_extend_i32_u(aw) & 255
	ca = fK
	goto r
P:
	av = base.I32_wrap_i64(bq)
	if av&-129 != 67 {
		goto X
	}
	if o&127 == 67 {
		goto Y
	}
X:
	if av != o {
		ax = o
		br = bp
		ca = L
		goto r
	}
	if base.I32_trunc_sat_f64_u(b9) != base.I32_trunc_sat_f64_u(L) {
		goto e
	}
	goto b
Y:
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d7
	cI = Fn2075(m, b+992, b+976)
	a = m.M
	if cI != 0 {
		goto b
	}
	goto e
U:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bt
	Fn2092(m, b+1424, b+960, 31320, 1256184)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bw
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = g + aA
	F = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+2304)))
	cd = *(*float64)(unsafe.Add(a, uint32(aB)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cd
	bx = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bx
	ce = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ef
	Fn1298(m, b+3536, b+944, b+928, b+912, b+896)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto V
t:
	m.G0 = b + 3552
	return
Z:
	f7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = f7
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fF
	Fn2092(m, b+3536, b+32, 73824, 1136448)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	Fn1981(m, b+16)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	f6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = f6
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fE
	Fn2092(m, b+3536, b+64, 4392, 1136376)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto t
u:
	Fn1983(m, 42, 73624)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn1983(m, 42, 72808)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a7 = 72
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[6]))))
	ad = a8 * 12
	B = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	dt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	if uint32(dt) <= uint32(B) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7]))) = B + a9
	du = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(B)>>4)))) = uint8(a7)
	w = B
ad:
	C = g + w
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	bR = 4648488871632306176
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bR
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bR
	ba = b + 576
	i = *(*float64)(unsafe.Add(a, uint32(ba)))
	bT = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	bU = bT + -1
	if 3 < uint64(bU) {
		goto k
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ae
	}
	bV = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bV) {
		goto af
	}
	bW = bV
ag:
	K = bW
v:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	be = dz + w
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	if K == 0 {
		goto ah
	}
	bY = K
ai:
	*(*int64)(unsafe.Add(a, uint32(be+dy)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k
	bZ = 4648488871632306176
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(w)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fz
	Fn232(m, b+1456, b+560, b+544, b+528, b+512)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fB
	Fn742(m, b+1120, b+496, b+480, b+464, b+448)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fD
	Fn1981(m, b+432)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	f4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fx
	Fn2092(m, b+3536, b+688, 4392, 1135584)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	*(*float64)(unsafe.Add(a, uint32(l0))) = f5
	goto t
I:
	fN = *(*float64)(unsafe.Add(a, uint32(aF)))
	Q = base.I32_trunc_sat_f64_u(fN)
	if aG == Q {
		p = 1
		goto c
	}
	cR = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + Q
	cS = *(*int32)(unsafe.Add(a, uint32(S)))
	if cS != aH {
		goto aj
	}
	if bA == 195 {
		goto ak
	}
	cT = Fn2073(m, aG, Q, aH)
	a = m.M
	p = cT
	goto c
aj:
	p = cR
	goto c
ak:
	ek = *(*int64)(unsafe.Add(a, uint32(S+4)))
	el = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	em = *(*int64)(unsafe.Add(a, uint32(S+5)))
	en = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	p = base.B2i32(ek == el) & base.B2i32(em == en)
	goto c
K:
	fO = *(*float64)(unsafe.Add(a, uint32(aI)))
	T = base.I32_trunc_sat_f64_u(fO)
	if aJ == T {
		q = 1
		goto d
	}
	cU = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = U + T
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if cV != aK {
		goto al
	}
	if bB == 195 {
		goto am
	}
	cW = Fn2073(m, aJ, T, aK)
	a = m.M
	q = cW
	goto d
al:
	q = cU
	goto d
am:
	eq = *(*int64)(unsafe.Add(a, uint32(V+4)))
	er = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	es = *(*int64)(unsafe.Add(a, uint32(V+4)))
	et = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	q = base.B2i32(eq == er) & base.B2i32(es == et)
	goto d
L:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eJ
	Fn2092(m, b+3536, b+400, 73776, 1135728)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bG = base.I64_extend_i32_u(W) & 255
	cf = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if eK&4294967167 != 67 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cf
	if W&255 != 32 {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = g + aN
	H = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+2304)))
	cg = *(*float64)(unsafe.Add(a, uint32(aO)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = H
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eO
	Fn1038(m, b+1408, b+144, b+128, b+112)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	s = b + 1408
l:
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fY
	fg = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fi
	Fn2092(m, b+3536, b+96, 73776, 1136304)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fZ
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fj
	aV = b + 80
	aW = 73792
	aX = 9
	bN = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if bN&-129 == 67 {
		goto ap
	}
	t = 0
f:
	if t != 0 {
		goto aa
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fp
	aY = b + 48
	aZ = 73808
	a0 = 8
	bO = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if bO&-129 == 67 {
		goto aq
	}
	u = 0
g:
	if u != 0 {
		goto Z
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = g + v
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*uint8)(unsafe.Add(a, uint32(a1)+2320)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(a1)+2312)) = f2
	if uint32(a2) < 3 {
		goto m
	}
	dm = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a3 == dm {
		goto m
	}
	if uint32(v) < uint32(a3) {
		goto ar
	}
	dn = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = int32(uint32(v) >> 5)
	a5 = dn + a4&134217472 + a4&224
	fu = *(*int64)(unsafe.Add(a, uint32(a5)))
	fv = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	if fu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(v)>>4)))%64))&(fv^-1) == 0 {
		goto m
	}
ar:
	do = *(*int32)(unsafe.Add(a, _consts[4]))
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(v)>>9)))) = uint8(dp)
m:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = g + dq
	f3 = *(*float64)(unsafe.Add(a, uint32(a6)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = f3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b))) = fw
	Fn1981(m, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = base.I32_wrap_i64(bC)
	if aM&-129 != 67 {
		goto as
	}
	if aL&-129 == 67 {
		eB = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(j))) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = eE
		cZ = Fn2075(m, j+16, j)
		a = m.M
		A = cZ
		goto j
	}
as:
	if aM != aL {
		A = 0
		goto j
	}
	fT = *(*float64)(unsafe.Add(a, uint32(r)))
	fU = *(*float64)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(fT) == base.I32_trunc_sat_f64_u(fU))
	goto j
an:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bG
	*(*float64)(unsafe.Add(a, uint32(l2))) = cf
	if W&255 == 0 {
		goto ab
	}
	bJ = 4679810659372761088
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bK
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bK
	Fn718(m, b+3536, b+384, 73776, b+368, 1135800, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eY
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = J
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eZ
	if J == 0 {
		goto u
	}
	if J != 7 {
		goto at
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.I32_trunc_sat_f64_u(fX) == 0 {
		goto u
	}
at:
	c8 = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	aR = Fn1963(m, c8, 6)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = aR + c9
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aS))) = aQ + 204
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aR)
	da = 0
	aT = Fn1963(m, da, 6)
	a = m.M
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = aT + db
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ + 205
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(aT)
	if base.I32_wrap_i64(J) != 32 {
		goto au
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	Fn1038(m, b+1344, b+272, b+256, b+240)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	s = b + 1344
	goto l
ao:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eQ
	Fn2092(m, b+1360, b+224, 31320, 1256256)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bI
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = g + c5
	I = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+2304)))
	ch = *(*float64)(unsafe.Add(a, uint32(aP)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = I
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	Fn1298(m, b+1408, b+208, b+192, b+176, b+160)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	s = b + 1408
	goto l
au:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e7
	Fn2092(m, b+1296, b+352, 31320, 1256328)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fa
	Fn1298(m, b+1344, b+336, b+320, b+304, b+288)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	s = b + 1344
	goto l
ap:
	f0 = *(*float64)(unsafe.Add(a, uint32(aV)))
	X = base.I32_trunc_sat_f64_u(f0)
	if aW == X {
		t = 1
		goto f
	}
	dg = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = Y + X
	dh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dh != aX {
		goto av
	}
	if bN == 195 {
		goto aw
	}
	di = Fn2073(m, aW, X, aX)
	a = m.M
	t = di
	goto f
av:
	t = dg
	goto f
aw:
	fk = *(*int64)(unsafe.Add(a, uint32(Z+4)))
	fl = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	fm = *(*int64)(unsafe.Add(a, uint32(Z+5)))
	fn = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	t = base.B2i32(fk == fl) & base.B2i32(fm == fn)
	goto f
aq:
	f1 = *(*float64)(unsafe.Add(a, uint32(aY)))
	aa = base.I32_trunc_sat_f64_u(f1)
	if aZ == aa {
		u = 1
		goto g
	}
	dj = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = ab + aa
	dk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dk != a0 {
		goto ax
	}
	if bO == 195 {
		goto ay
	}
	dl = Fn2073(m, aZ, aa, a0)
	a = m.M
	u = dl
	goto g
ax:
	u = dj
	goto g
ay:
	fq = *(*int64)(unsafe.Add(a, uint32(ac+4)))
	fr = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	fs = *(*int64)(unsafe.Add(a, uint32(ac+4)))
	ft = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	u = base.B2i32(fq == fr) & base.B2i32(fs == ft)
	goto g
ac:
	dv = Fn1985(m, a9, a7)
	a = m.M
	w = dv
	goto ad
k:
	K = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
ae:
	if base.F64_ge(i, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto k
	}
az:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aA:
	K = base.I64_extend_i32_u(bd) | -2212217395085312
	goto v
af:
	bW = 9221120237041090560
	goto ag
w:
	dw = 0
	bb = Fn1963(m, dw, 4)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bb + dx
	bX = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(ae))) = base.F64_lt(i, float64(0))
	if uint64(bX) < 4294967296 {
		goto aB
	}
	bc = 2
aC:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bc
	bd = bb
	goto aA
aB:
	bc = 1
	goto aC
ah:
	bY = -2243003720663040
	goto ai
}
func Fn523(m *base.Module) {
	a := m.M
	var gw, b, bs, bt, aI, T, gx, gy, gz, gA, e, gB, bu, gC, bv, gD int32
	var bw, gE, bx, by, aJ, U, gF, gG, gH, gI, V, gJ, gK, W, bz, bA int32
	var bB, gL, f, F, gM, gN, v, gO, O, aK, bC, aL, gP, gQ, gR, aM int32
	var aN, aO, gS, gT, bD, bE, gU, bF, d, bG, gV, bH, bI, bJ, gW, bK int32
	var bL, bM, gX, bN, bO, bP, gY, bQ, bR, bS, gZ, bT, bU, bV, g0, bW int32
	var bX, bY, g1, bZ, b0, b1, g2, b2, b3, b4, g3, b5, b6, b7, g4, b8 int32
	var b9, g5, ca, cb, aP, X, g6, g7, g8, g9, Y, ha, hb, Z, cc, cd int32
	var ce, c, hc, hd, he, hf, w, hg, P, aQ, cf, aR, hh, hi, hj, aS int32
	var aT, aU, hk, hl, cg, ch, hm, hn, ho, hp, x, hq, Q, R, ci, aV int32
	var hr, hs, ht, aW, aX, aY, hu, hv, cj, ck, aa, B, hw, g, cl, aZ int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, cm, hK, cn int32
	var co, hL, hM, hN, hO, hP, cp, cq, a0, ab, hQ, hR, hS, hT, G, hU int32
	var cr, hV, cs, hW, ct, hX, cu, hY, cv, cw, hZ, cx, cy, a1, ac, h0 int32
	var h1, h2, h3, ad, h4, h5, ae, cz, cA, cB, C, h6, cC, h7, h8, y int32
	var h9, S, a2, cD, a3, ia, ib, ic, a4, a5, a6, id, ie, cE, cF, ig int32
	var ih, ii, ij, ik, il, cG, cH, im, cI, in, io, ip, iq, cJ, cK, a7 int32
	var af, ir, is, it, iu, z, cL, iv, ag, iw, cM, cN, a8, ah, ix, iy int32
	var iz, iA, H, cO, iB, ai, cP, iC, cQ, iD, a9, cR, cS, iE, iF, cT int32
	var cU, iG, cV, iH, ba, cW, cX, iI, cY, iJ, cZ, c0, bb, aj, iK, iL int32
	var iM, iN, I, c1, iO, ak, c2, iP, c3, iQ, bc, c4, c5, iR, iS, c6 int32
	var c7, iT, c8, iU, bd, c9, da, iV, db, iW, dc, dd, be, al, iX, iY int32
	var iZ, i0, J, de, i1, am, df, i2, dg, i3, bf, dh, di, i4, i5, dj int32
	var dk, i6, dl, i7, bg, dm, dn, i8, do, dp, dq, dr, bh, an, i9, ja int32
	var jb, jc, K, ds, jd, ao, dt, je, du, jf, bi, dv, dw, jg, jh, dx int32
	var dy, ji, dz, jj, bj, dA, dB, jk, dC, jl, jm, jn, jo, jp, jq, dD int32
	var dE, dF, bk, ap, jr, js, jt, D, aq, dG, ju, dH, jv, bl, dI, dJ int32
	var jw, jx, dK, dL, jy, dM, jz, bm, dN, dO, jA, dP, dQ, jB, dR, jC int32
	var bn, dS, dT, jD, dU, jE, dV, dW, dX, bo, ar, jF, jG, jH, L, as int32
	var dY, jI, dZ, jJ, bp, d0, d1, jK, jL, d2, d3, jM, d4, jN, bq, d5 int32
	var d6, jO, d7, jP int32
	var jQ, d8, d9, ea, eb, ec, jR, ed, jS, jT, jU, jV, h, i, j, k float64
	var l, n, o, p, q, r, s, t, u float64
	var at, ee, ef, jW, eg, jX, jY, jZ, j0, j1, eh, ei, j2, ej, j3, j4 int64
	var j5, j6, j7, ek, el, j8, em, E, en, eo, ep, j9, ka, br, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int64
	var eq, er, es, kt, et, ku, kv, kw, kx, ky, kz, kA, kB, kC, N, eu int64
	var ev, ew, ex, ey, kD, kE, kF, kG, ez, eA, eB, kH, kI, kJ, eC, eD int64
	var eE, eF, kK, kL, eG, eH, eI, eJ, eK, au, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, av, eT, eU, kM, kN, kO, eV, eW, eX, eY, eZ, aw, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, ax, e8, e9, kP, kQ, kR, fa, fb, fc, fd int64
	var fe, ay, ff, fg, fh, fi, fj, fk, fl, fm, az, fn, fo, kS, kT, kU int64
	var fp, fq, fr, fs, ft, aA, fu, fv, fw, fx, fy, fz, fA, fB, aB, fC int64
	var aC, kV, fD, fE, fF, fG, kW, kX, kY, A, fH, fI, fJ, fK, fL, kZ int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, aD, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, aE, f4, f5, f6, f7, f8, f9, ga, gb, aF, gc, gd, k0 int64
	var k1, k2, ge, gf, gg, gh, gi, gj, gk, aG, gl, gm, gn, gp, gq, gr int64
	var gs, gt, aH, gu, gv, k3, k4, k5 int64
	_, _, _, _, _, _, _, _, _ = hn, hG, hH, ii, ij, jm, jn, jp, jq
	gw = m.G0
	b = gw - 1376
	m.G0 = b
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[6]))))
	aI = bs * 12
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7])))
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[8])))
	if uint32(gx) <= uint32(T) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7]))) = T + bt
	gy = *(*int32)(unsafe.Add(a, _consts[9]))
	gz = 37
	*(*uint8)(unsafe.Add(a, uint32(gy+int32(uint32(T)>>4)))) = uint8(gz)
	e = T
R:
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gB+e))) = 0
	bu = 0
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = gC + e + bu
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+16)) = uint8(bu)
	gD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gD+e)+4)) = 1
	bw = b + 1360
	gE = 4
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[6]))))
	aJ = bx * 12
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[8])))
	if uint32(gF) <= uint32(U) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7]))) = U + by
	gG = *(*int32)(unsafe.Add(a, _consts[9]))
	gH = 7
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(U)>>4)))) = uint8(gH)
	V = U
T:
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_convert_i32_u(V)
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	W = gK + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(gE)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(gJ)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bz = V + 16
	bA = 2147483647
	if uint32(bz) < uint32(bA) {
		goto U
	}
	bB = bA
V:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bB
	gL = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	F = f + base.I32_trunc_sat_f64_u(jQ)
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 33686018
	gM = 4
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gM)
	gN = m.G0
	v = gN - 32
	m.G0 = v
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[24])))
	aK = Fn2053(m, O, O)
	a = m.M
	bC = O << 3
	if bC == gL {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	gP = *(*int32)(unsafe.Add(a, uint32(aL+aK)+4))
	base.MemoryCopy(m, aL+gP, aL+69264, bC)
W:
	if O < 1 {
		goto X
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = 69264
	aN = gQ
	aO = gR
Y:
	ee = *(*int64)(unsafe.Add(a, uint32(aO+aM)))
	if ee&-8796093022208 != -1618481116086272 {
		bD = aO
		goto Z
	}
	gS = Fn2062(m, base.I32_wrap_i64(ee))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(gS)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ef
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ef
	jW = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = jW
	Fn2059(m, aK, aN, v)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = gT
Z:
	bE = aN + 1
	if O != bE {
		aM = aM + 8
		aN = bE
		aO = bD
		goto Y
	}
X:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aK)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eg
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jZ
	Fn994(m, b+1344, b+784, 1049960, b+768)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	bF = 0
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, _consts[25])) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, _consts[26])) = j1
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	bG = Fn1963(m, bF, 6)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = bG + gV
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH))) = d + 23
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 6
	d8 = base.F64_convert_i32_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = d8
	bI = 0
	bJ = Fn1963(m, bI, 6)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = bJ + gW
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK))) = d + 28
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 6
	d9 = base.F64_convert_i32_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d9
	bL = 0
	bM = Fn1963(m, bL, 6)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = bM + gX
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN))) = d + 29
	bO = 0
	bP = Fn1963(m, bO, 6)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = bP + gY
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d + 30
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 6
	ea = base.F64_convert_i32_u(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ea
	bR = 0
	bS = Fn1963(m, bR, 6)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = bS + gZ
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = d + 31
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 6
	eb = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eb
	bU = 0
	bV = Fn1963(m, bU, 6)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = bV + g0
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW))) = d + 32
	bX = 0
	bY = Fn1963(m, bX, 6)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = bY + g1
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d + 33
	b0 = 0
	b1 = Fn1963(m, b0, 6)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = b1 + g2
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d + 34
	b3 = 0
	b4 = Fn1963(m, b3, 6)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = b4 + g3
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5))) = d + 36
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	ec = base.F64_convert_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ec
	b6 = 0
	b7 = Fn1963(m, b6, 6)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = b7 + g4
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8))) = d + 37
	b9 = b + 1280
	g5 = 16
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[6]))))
	aP = ca * 12
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[8])))
	if uint32(g6) <= uint32(X) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7]))) = X + cb
	g7 = *(*int32)(unsafe.Add(a, _consts[9]))
	g8 = 7
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(X)>>4)))) = uint8(g8)
	Y = X
ab:
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_convert_i32_u(Y)
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = hb + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(g5)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ha)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	cc = Y + 16
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto ac
	}
	ce = cd
ad:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ce
	jR = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	c = f + base.I32_trunc_sat_f64_u(jR)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d9
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d8
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ea
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = eb
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(bV)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(bY)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(b1)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = ec
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(b7)
	hc = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(hc)
	hd = 10
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(hd)
	he = 0
	hf = m.G0
	w = hf - 32
	m.G0 = w
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[29])))
	aQ = Fn2053(m, P, P)
	a = m.M
	cf = P << 3
	if cf == he {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	hh = *(*int32)(unsafe.Add(a, uint32(aR+aQ)+4))
	base.MemoryCopy(m, aR+hh, aR+69848, cf)
ae:
	if P < 1 {
		goto af
	}
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = 69848
	aT = hi
	aU = hj
ag:
	eh = *(*int64)(unsafe.Add(a, uint32(aU+aS)))
	if eh&-8796093022208 != -1618481116086272 {
		cg = aU
		goto ah
	}
	hk = Fn2062(m, base.I32_wrap_i64(eh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(hk)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ei
	j2 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = j2
	Fn2059(m, aQ, aT, w)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = hl
ah:
	ch = aT + 1
	if P != ch {
		aS = aS + 8
		aT = ch
		aU = cg
		goto ag
	}
af:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aQ)
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ej
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j5
	Fn994(m, b+1232, b+752, 1049960, b+736)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = 8
	*(*int64)(unsafe.Add(a, _consts[30])) = 6
	ho = 0
	*(*int64)(unsafe.Add(a, _consts[31])) = 4679682566268125184
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, _consts[32])) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, _consts[33])) = j7
	hp = m.G0
	x = hp - 32
	m.G0 = x
	hq = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[34])))
	R = Fn2053(m, Q, Q)
	a = m.M
	ci = Q << 3
	if ci == ho {
		goto ai
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	hr = *(*int32)(unsafe.Add(a, uint32(aV+R)+4))
	base.MemoryCopy(m, aV+hr, aV+70024, ci)
ai:
	if Q < 1 {
		goto aj
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = 70024
	aX = hs
	aY = ht
ak:
	ek = *(*int64)(unsafe.Add(a, uint32(aY+aW)))
	if ek&-8796093022208 != -1618481116086272 {
		cj = aY
		goto al
	}
	hu = Fn2062(m, base.I32_wrap_i64(ek))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(hu)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = el
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = el
	j8 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = j8
	Fn2059(m, R, aX, x)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = hv
al:
	ck = aX + 1
	if Q != ck {
		aW = aW + 8
		aX = ck
		aY = cj
		goto ak
	}
aj:
	m.G0 = x + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 72
	ed = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ed
	aa = f + e
	B = 0
am:
	hw = *(*int32)(unsafe.Add(a, uint32(f+R)))
	if hw <= B {
		goto an
	}
	g = b + 1232
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = cl + R
	hx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(hx) <= uint32(B) {
		goto ao
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if uint32(B) < uint32(hy) {
		goto ap
	}
ao:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = em
	*(*int64)(unsafe.Add(a, uint32(g))) = em
b:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_wrap_i64(eo) != 0 {
		br = eo
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ed
	ep = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j9
	Fn1086(m, b+1232, b+144, B)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	br = ka
aq:
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[35])) = br
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = jS
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, _consts[36])) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = br
	hB = Fn968(m)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(hB)
	hD = *(*int32)(unsafe.Add(a, _consts[35]))
	if hD != 1 {
		goto ar
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kd
	ke = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kf
	Fn647(m, b+1312, b+96, b+80)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
as:
	hG = 0
	km = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, _consts[37])) = km
	hH = 8
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, _consts[38])) = kn
	jT = *(*float64)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = jT
	ko = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(ko)
	hI = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(hI) < 3 {
		goto c
	}
	hJ = 0
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	if cm == hJ {
		goto c
	}
	if uint32(e) < uint32(cm) {
		goto at
	}
	hK = *(*int32)(unsafe.Add(a, _consts[3]))
	cn = int32(uint32(e) >> 5)
	co = hK + cn&134217472 + cn&224
	kp = *(*int64)(unsafe.Add(a, uint32(co)))
	kq = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if kp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(kq^-1) == 0 {
		goto c
	}
at:
	hL = *(*int32)(unsafe.Add(a, _consts[4]))
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(hL+int32(uint32(e)>>9)))) = uint8(hM)
c:
	hN = Fn968(m)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kr
	ks = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(hN)
	jU = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[6]))))
	a0 = cp * 12
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[8])))
	if uint32(hQ) <= uint32(ab) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7]))) = ab + cq
	hR = *(*int32)(unsafe.Add(a, _consts[9]))
	hS = 37
	*(*uint8)(unsafe.Add(a, uint32(hR+int32(uint32(ab)>>4)))) = uint8(hS)
	G = ab
av:
	hU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hU+G))) = e
	cr = 0
	hV = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = hV + G + cr
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cs)+16)) = uint8(cr)
	hW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hW+G)+4)) = 1
	ct = f + G
	*(*uint8)(unsafe.Add(a, uint32(ct)+16)) = uint8(hP)
	*(*float64)(unsafe.Add(a, uint32(ct)+8)) = jU
	hX = 0
	cu = Fn1963(m, hX, 6)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = cu + hY
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(cv))) = d + 40
	cw = b + 1296
	hZ = 4
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[6]))))
	a1 = cx * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7])))
	h0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	if uint32(h0) <= uint32(ac) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7]))) = ac + cy
	h1 = *(*int32)(unsafe.Add(a, _consts[9]))
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(ac)>>4)))) = uint8(h2)
	ad = ac
ax:
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_convert_i32_u(ad)
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = h5 + ad
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(hZ)
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = 65536
	cz = ad + 16
	cA = 2147483647
	if uint32(cz) < uint32(cA) {
		goto ay
	}
	cB = cA
az:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cB
	jV = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	C = f + base.I32_trunc_sat_f64_u(jV)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 33686022
	eq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = eq
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = base.F64_convert_i32_u(cu)
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = eq
	h6 = 4
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(h6)
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	if cC != 0 {
		goto aA
	}
	h7 = 0
	h8 = m.G0
	y = h8 - 32
	m.G0 = y
	h9 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[40])))
	a2 = Fn2053(m, S, S)
	a = m.M
	cD = S << 3
	if cD == h7 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ia = *(*int32)(unsafe.Add(a, uint32(a3+a2)+4))
	base.MemoryCopy(m, a3+ia, a3+70072, cD)
aB:
	if S < 1 {
		goto aC
	}
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = 70072
	a5 = ib
	a6 = ic
aD:
	er = *(*int64)(unsafe.Add(a, uint32(a6+a4)))
	if er&-8796093022208 != -1618481116086272 {
		cE = a6
		goto aE
	}
	id = Fn2062(m, base.I32_wrap_i64(er))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(id)
	es = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = es
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = es
	kt = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = kt
	Fn2059(m, a2, a5, y)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, _consts[1]))
	cE = ie
aE:
	cF = a5 + 1
	if S != cF {
		a4 = a4 + 8
		a5 = cF
		a6 = cE
		goto aD
	}
aC:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(a2)
	et = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kw
	Fn994(m, b+1232, b+64, 1050400, b+48)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
aF:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kC
	Fn663(m, b+1232, b+32, b+16, b)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	B = B + 1
	goto am
Q:
	gA = Fn1985(m, bt, 37)
	a = m.M
	e = gA
	goto R
S:
	gI = Fn1985(m, by, 7)
	a = m.M
	V = gI
	goto T
U:
	bB = bz
	goto V
a:
	return
aa:
	g9 = Fn1985(m, cb, 7)
	a = m.M
	Y = g9
	goto ab
ac:
	ce = cc
	goto ad
an:
	ii = 8
	N = 6
	*(*int64)(unsafe.Add(a, _consts[41])) = N
	ij = 0
	*(*int64)(unsafe.Add(a, _consts[42])) = 4679684215535566848
	*(*int64)(unsafe.Add(a, _consts[43])) = N
	*(*int64)(unsafe.Add(a, _consts[44])) = 4679685864803008512
	*(*int64)(unsafe.Add(a, _consts[45])) = N
	*(*int64)(unsafe.Add(a, _consts[46])) = 4679686414558822400
	*(*int64)(unsafe.Add(a, _consts[47])) = N
	*(*int64)(unsafe.Add(a, _consts[48])) = 4679686964314636288
	eu = 4682462681418956800
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = N
	ev = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ev
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ew
	Fn662(m, b+1344, b+720, b+704, 132808088)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ex
	ey = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ex
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kG
	Fn715(m, b+1232, b+688, b+672, b+656, 0)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cG = 0
	cH = Fn1963(m, cG, 6)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[1]))
	cI = cH + im
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(cI))) = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cH)
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ez
	eA = 4679517639523958784
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eA
	eB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eB
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kJ
	Fn1026(m, b+1232, b+640, b+624, b+608)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eC = 4679691912116961280
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eC
	eD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eD
	Fn515(m, b+1232, b+592)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eE = 4679568766814650368
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eE
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eF
	Fn516(m, b+1232, b+576)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = 4
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[6]))))
	a7 = cJ * 12
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	ir = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[8])))
	if uint32(ir) <= uint32(af) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7]))) = af + cK
	is = *(*int32)(unsafe.Add(a, _consts[9]))
	it = 72
	*(*uint8)(unsafe.Add(a, uint32(is+int32(uint32(af)>>4)))) = uint8(it)
	z = af
aH:
	cL = 0
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = iv + z
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	iw = 2
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[6]))))
	a8 = cM * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7])))
	ix = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[8])))
	if uint32(ix) <= uint32(ah) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7]))) = ah + cN
	iy = *(*int32)(unsafe.Add(a, _consts[9]))
	iz = 72
	*(*uint8)(unsafe.Add(a, uint32(iy+int32(uint32(ah)>>4)))) = uint8(iz)
	H = ah
aJ:
	cO = 0
	iB = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = iB + H
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	kK = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kK
	kL = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kL
	cP = b + 560
	h = *(*float64)(unsafe.Add(a, uint32(cP)))
	eG = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	eH = eG + -1
	if 3 < uint64(eH) {
		goto d
	}
	switch base.I32_wrap_i64(eH) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aK
	}
	eI = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(eI) {
		goto aL
	}
	eJ = eI
aM:
	au = eJ
q:
	iE = 0
	iF = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = iF + H
	*(*int32)(unsafe.Add(a, uint32(cT))) = 1
	if au == 0 {
		goto aN
	}
	eL = au
aO:
	*(*int64)(unsafe.Add(a, uint32(cT+iE)+16)) = eL
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eM
	eN = 4679500047337914368
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eM
	cU = b + 544
	i = *(*float64)(unsafe.Add(a, uint32(cU)))
	eO = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	eP = eO + -1
	if 3 < uint64(eP) {
		goto e
	}
	switch base.I32_wrap_i64(eP) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aP
	}
	eQ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(eQ) {
		goto aQ
	}
	eR = eQ
aR:
	av = eR
r:
	iI = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = iI + H
	*(*int32)(unsafe.Add(a, uint32(cY))) = 2
	if av == 0 {
		goto aS
	}
	eT = av
aT:
	*(*int64)(unsafe.Add(a, uint32(cY+8)+16)) = eT
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	eU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eU
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kM
	Fn2059(m, z, 0, b+528)
	a = m.M
	iJ = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<1)+uint32(_consts[6]))))
	bb = cZ * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
	iK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	if uint32(iK) <= uint32(aj) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7]))) = aj + c0
	iL = *(*int32)(unsafe.Add(a, _consts[9]))
	iM = 72
	*(*uint8)(unsafe.Add(a, uint32(iL+int32(uint32(aj)>>4)))) = uint8(iM)
	I = aj
aV:
	c1 = 0
	iO = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = iO + I
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = iJ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	kN = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kN
	kO = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kO
	c2 = b + 512
	j = *(*float64)(unsafe.Add(a, uint32(c2)))
	eV = *(*int64)(unsafe.Add(a, uint32(c2)+8))
	eW = eV + -1
	if 3 < uint64(eW) {
		goto f
	}
	switch base.I32_wrap_i64(eW) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aW
	}
	eX = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(eX) {
		goto aX
	}
	eY = eX
aY:
	aw = eY
s:
	iR = 0
	iS = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = iS + I
	*(*int32)(unsafe.Add(a, uint32(c6))) = 1
	if aw == 0 {
		goto aZ
	}
	e0 = aw
a0:
	*(*int64)(unsafe.Add(a, uint32(c6+iR)+16)) = e0
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e1
	e2 = 4679573164861161472
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e1
	c7 = b + 496
	k = *(*float64)(unsafe.Add(a, uint32(c7)))
	e3 = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	e4 = e3 + -1
	if 3 < uint64(e4) {
		goto g
	}
	switch base.I32_wrap_i64(e4) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto a1
	}
	e5 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(e5) {
		goto a2
	}
	e6 = e5
a3:
	ax = e6
t:
	iV = *(*int32)(unsafe.Add(a, _consts[1]))
	db = iV + I
	*(*int32)(unsafe.Add(a, uint32(db))) = 2
	if ax == 0 {
		goto a4
	}
	e8 = ax
a5:
	*(*int64)(unsafe.Add(a, uint32(db+8)+16)) = e8
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(I)
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e9
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kP
	Fn2059(m, z, 1, b+480)
	a = m.M
	iW = 2
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(dc<<1)+uint32(_consts[6]))))
	be = dc * 12
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	iX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8])))
	if uint32(iX) <= uint32(al) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7]))) = al + dd
	iY = *(*int32)(unsafe.Add(a, _consts[9]))
	iZ = 72
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(al)>>4)))) = uint8(iZ)
	J = al
a7:
	de = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = i1 + J
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	kQ = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kQ
	kR = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kR
	df = b + 464
	l = *(*float64)(unsafe.Add(a, uint32(df)))
	fa = *(*int64)(unsafe.Add(a, uint32(df)+8))
	fb = fa + -1
	if 3 < uint64(fb) {
		goto h
	}
	switch base.I32_wrap_i64(fb) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto a8
	}
	fc = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(fc) {
		goto a9
	}
	fd = fc
ba:
	ay = fd
u:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = i5 + J
	*(*int32)(unsafe.Add(a, uint32(dj))) = 1
	if ay == 0 {
		goto bb
	}
	ff = ay
bc:
	*(*int64)(unsafe.Add(a, uint32(dj+i4)+16)) = ff
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fg
	fh = 4679576463396044800
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fg
	dk = b + 448
	n = *(*float64)(unsafe.Add(a, uint32(dk)))
	fi = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	fj = fi + -1
	if 3 < uint64(fj) {
		goto i
	}
	switch base.I32_wrap_i64(fj) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bd
	}
	fk = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(fk) {
		goto be
	}
	fl = fk
bf:
	az = fl
v:
	i8 = *(*int32)(unsafe.Add(a, _consts[1]))
	do = i8 + J
	*(*int32)(unsafe.Add(a, uint32(do))) = 2
	if az == 0 {
		goto bg
	}
	fn = az
bh:
	*(*int64)(unsafe.Add(a, uint32(do+8)+16)) = fn
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(J)
	fo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fo
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kS
	dp = 2
	Fn2059(m, z, dp, b+432)
	a = m.M
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq<<1)+uint32(_consts[6]))))
	bh = dq * 12
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[7])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[8])))
	if uint32(i9) <= uint32(an) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[7]))) = an + dr
	ja = *(*int32)(unsafe.Add(a, _consts[9]))
	jb = 72
	*(*uint8)(unsafe.Add(a, uint32(ja+int32(uint32(an)>>4)))) = uint8(jb)
	K = an
bj:
	ds = 0
	jd = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = jd + K
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	kT = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kT
	kU = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kU
	dt = b + 416
	o = *(*float64)(unsafe.Add(a, uint32(dt)))
	fp = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	fq = fp + -1
	if 3 < uint64(fq) {
		goto j
	}
	switch base.I32_wrap_i64(fq) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bk
	}
	fr = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(fr) {
		goto bl
	}
	fs = fr
bm:
	aA = fs
w:
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = jh + K
	*(*int32)(unsafe.Add(a, uint32(dx))) = 1
	if aA == 0 {
		goto bn
	}
	fu = aA
bo:
	*(*int64)(unsafe.Add(a, uint32(dx+jg)+16)) = fu
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fv
	fw = 4679577562907672576
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fv
	dy = b + 400
	p = *(*float64)(unsafe.Add(a, uint32(dy)))
	fx = *(*int64)(unsafe.Add(a, uint32(dy)+8))
	fy = fx + -1
	if 3 < uint64(fy) {
		goto k
	}
	switch base.I32_wrap_i64(fy) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bp
	}
	fz = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(fz) {
		goto bq
	}
	fA = fz
br:
	aB = fA
x:
	jk = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = jk + K
	*(*int32)(unsafe.Add(a, uint32(dC))) = 2
	if aB == 0 {
		goto bs
	}
	fC = aB
bt:
	*(*int64)(unsafe.Add(a, uint32(dC+8)+16)) = fC
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(K)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	kV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kV
	Fn2059(m, z, 3, b+384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aC
	fD = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fD
	fE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fE
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fF
	fG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kW
	Fn744(m, b+1232, b+368, b+352, b+336)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = 8
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[57])) = kX
	jn = 0
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[58])) = kY
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	fH = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fH
	fI = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = A
	fJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	fK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	Fn1298(m, b+1232, b+320, b+304, b+288, b+272)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	jp = 8
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[59])) = fL
	jq = 0
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[60])) = kZ
	fM = 1
	*(*int64)(unsafe.Add(a, _consts[61])) = fM
	fN = -4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[62])) = fN
	*(*int64)(unsafe.Add(a, _consts[63])) = fM
	*(*int64)(unsafe.Add(a, _consts[64])) = fN
	*(*uint32)(unsafe.Add(a, _consts[65])) = uint32(fL)
	dD = 72
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[6]))))
	bk = dE * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	jr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	if uint32(jr) <= uint32(ap) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7]))) = ap + dF
	js = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(js+int32(uint32(ap)>>4)))) = uint8(dD)
	D = ap
bv:
	aq = f + D
	fO = 3
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	fP = 4679581960954183680
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	fQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fP
	dG = b + 256
	q = *(*float64)(unsafe.Add(a, uint32(dG)))
	fR = *(*int64)(unsafe.Add(a, uint32(dG)+8))
	fS = fR + -1
	if uint64(fO) < uint64(fS) {
		goto l
	}
	switch base.I32_wrap_i64(fS) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bw
	}
	fT = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(fT) {
		goto bx
	}
	fU = fT
by:
	aD = fU
y:
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = jx + D
	*(*int32)(unsafe.Add(a, uint32(dK))) = 1
	if aD == 0 {
		goto bz
	}
	fW = aD
bA:
	*(*int64)(unsafe.Add(a, uint32(dK+jw)+16)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fX
	fY = 4679562169744883712
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fX
	dL = b + 240
	r = *(*float64)(unsafe.Add(a, uint32(dL)))
	fZ = *(*int64)(unsafe.Add(a, uint32(dL)+8))
	f0 = fZ + -1
	if 3 < uint64(f0) {
		goto m
	}
	switch base.I32_wrap_i64(f0) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bB
	}
	f1 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(f1) {
		goto bC
	}
	f2 = f1
bD:
	aE = f2
z:
	jA = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = jA + D
	*(*int32)(unsafe.Add(a, uint32(dP))) = 2
	if aE == 0 {
		goto bE
	}
	f4 = aE
bF:
	*(*int64)(unsafe.Add(a, uint32(dP+8)+16)) = f4
	f5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f5
	f6 = 4679582510709997568
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f5
	dQ = b + 224
	s = *(*float64)(unsafe.Add(a, uint32(dQ)))
	f7 = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	f8 = f7 + -1
	if 3 < uint64(f8) {
		goto n
	}
	switch base.I32_wrap_i64(f8) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bG
	}
	f9 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(f9) {
		goto bH
	}
	ga = f9
bI:
	aF = ga
A:
	jD = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = jD + D
	*(*int32)(unsafe.Add(a, uint32(dU))) = 3
	if aF == 0 {
		goto bJ
	}
	gc = aF
bK:
	*(*int64)(unsafe.Add(a, uint32(dU+16)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(aq))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(D)
	gd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gd
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k0
	Fn517(m, b+1232, b+208)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[66])) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[67])) = k2
	dV = 72
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1)+uint32(_consts[6]))))
	bo = dW * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7])))
	jF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[8])))
	if uint32(jF) <= uint32(ar) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7]))) = ar + dX
	jG = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(jG+int32(uint32(ar)>>4)))) = uint8(dV)
	L = ar
bM:
	as = f + L
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	ge = 4679581960954183680
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ge
	gf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ge
	dY = b + 192
	t = *(*float64)(unsafe.Add(a, uint32(dY)))
	gg = *(*int64)(unsafe.Add(a, uint32(dY)+8))
	gh = gg + -1
	if 3 < uint64(gh) {
		goto o
	}
	switch base.I32_wrap_i64(gh) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bN
	}
	gi = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(gi) {
		goto bO
	}
	gj = gi
bP:
	aG = gj
B:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = jL + L
	*(*int32)(unsafe.Add(a, uint32(d2))) = 1
	if aG == 0 {
		goto bQ
	}
	gl = aG
bR:
	*(*int64)(unsafe.Add(a, uint32(d2+jK)+16)) = gl
	gm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gm
	gn = 4679584159977439232
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gm
	d3 = b + 176
	u = *(*float64)(unsafe.Add(a, uint32(d3)))
	gp = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	gq = gp + -1
	if 3 < uint64(gq) {
		goto p
	}
	switch base.I32_wrap_i64(gq) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bS
	}
	gr = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(gr) {
		goto bT
	}
	gs = gr
bU:
	aH = gs
C:
	jO = *(*int32)(unsafe.Add(a, _consts[1]))
	d7 = jO + L
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2
	if aH == 0 {
		goto bV
	}
	gu = aH
bW:
	*(*int64)(unsafe.Add(a, uint32(d7+8)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(as))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(L)
	gv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k3
	Fn517(m, b+1232, b+160)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[68])) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[69])) = k5
	m.G0 = b + 1376
	return
ap:
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cl+hz+B<<3)))
	if E == 0 {
		en = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = en
		*(*int64)(unsafe.Add(a, uint32(g))) = en
		goto b
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = E
		goto b
	}
	if E&4398046511104 != 0 {
		Fn1964(m, g, E)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto b
ar:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kh
	ki = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kj
	Fn647(m, b+1232, b+128, b+112)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kl
	goto as
au:
	hT = Fn1985(m, cq, 37)
	a = m.M
	G = hT
	goto av
aw:
	h3 = Fn1985(m, cy, 7)
	a = m.M
	ad = h3
	goto ax
ay:
	cB = cz
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(cC)
	goto aF
aG:
	iu = Fn1985(m, cK, 72)
	a = m.M
	z = iu
	goto aH
aI:
	iA = Fn1985(m, cN, 72)
	a = m.M
	H = iA
	goto aJ
d:
	au = eG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
aK:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
bX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	cS = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bY:
	au = base.I64_extend_i32_u(cS) | -2212217395085312
	goto q
aL:
	eJ = 9221120237041090560
	goto aM
D:
	iC = 0
	cQ = Fn1963(m, iC, 4)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = cQ + iD
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(h, float64(0))
	if uint64(eK) < 4294967296 {
		goto bZ
	}
	cR = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cR
	cS = cQ
	goto bY
bZ:
	cR = 1
	goto b0
aN:
	eL = -2243003720663040
	goto aO
e:
	av = eO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
aP:
	if base.F64_ge(i, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
b1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	cX = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
b2:
	av = base.I64_extend_i32_u(cX) | -2212217395085312
	goto r
aQ:
	eR = 9221120237041090560
	goto aR
E:
	iG = 0
	cV = Fn1963(m, iG, 4)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = cV + iH
	eS = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.F64_lt(i, float64(0))
	if uint64(eS) < 4294967296 {
		goto b3
	}
	cW = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cW
	cX = cV
	goto b2
b3:
	cW = 1
	goto b4
aS:
	eT = -2243003720663040
	goto aT
aU:
	iN = Fn1985(m, c0, 72)
	a = m.M
	I = iN
	goto aV
f:
	aw = eV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
aW:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
b5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	c5 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b6:
	aw = base.I64_extend_i32_u(c5) | -2212217395085312
	goto s
aX:
	eY = 9221120237041090560
	goto aY
F:
	iP = 0
	c3 = Fn1963(m, iP, 4)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = c3 + iQ
	eZ = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(j, float64(0))
	if uint64(eZ) < 4294967296 {
		goto b7
	}
	c4 = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c4
	c5 = c3
	goto b6
b7:
	c4 = 1
	goto b8
aZ:
	e0 = -2243003720663040
	goto a0
g:
	ax = e3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
a1:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
b9:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	da = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
ca:
	ax = base.I64_extend_i32_u(da) | -2212217395085312
	goto t
a2:
	e6 = 9221120237041090560
	goto a3
G:
	iT = 0
	c8 = Fn1963(m, iT, 4)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = c8 + iU
	e7 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(k, float64(0))
	if uint64(e7) < 4294967296 {
		goto cb
	}
	c9 = 2
cc:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = c9
	da = c8
	goto ca
cb:
	c9 = 1
	goto cc
a4:
	e8 = -2243003720663040
	goto a5
a6:
	i0 = Fn1985(m, dd, 72)
	a = m.M
	J = i0
	goto a7
h:
	ay = fa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
a8:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cd
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
cd:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	di = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
ce:
	ay = base.I64_extend_i32_u(di) | -2212217395085312
	goto u
a9:
	fd = 9221120237041090560
	goto ba
H:
	i2 = 0
	dg = Fn1963(m, i2, 4)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = dg + i3
	fe = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(l, float64(0))
	if uint64(fe) < 4294967296 {
		goto cf
	}
	dh = 2
cg:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dh
	di = dg
	goto ce
cf:
	dh = 1
	goto cg
bb:
	ff = -2243003720663040
	goto bc
i:
	az = fi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto v
bd:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ch
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
ch:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	dn = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ci:
	az = base.I64_extend_i32_u(dn) | -2212217395085312
	goto v
be:
	fl = 9221120237041090560
	goto bf
I:
	i6 = 0
	dl = Fn1963(m, i6, 4)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = dl + i7
	fm = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.F64_lt(n, float64(0))
	if uint64(fm) < 4294967296 {
		goto cj
	}
	dm = 2
ck:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dm
	dn = dl
	goto ci
cj:
	dm = 1
	goto ck
bg:
	fn = -2243003720663040
	goto bh
bi:
	jc = Fn1985(m, dr, 72)
	a = m.M
	K = jc
	goto bj
j:
	aA = fp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
bk:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
cl:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	dw = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cm:
	aA = base.I64_extend_i32_u(dw) | -2212217395085312
	goto w
bl:
	fs = 9221120237041090560
	goto bm
J:
	je = 0
	du = Fn1963(m, je, 4)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = du + jf
	ft = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.F64_lt(o, float64(0))
	if uint64(ft) < 4294967296 {
		goto cn
	}
	dv = 2
co:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dv
	dw = du
	goto cm
cn:
	dv = 1
	goto co
bn:
	fu = -2243003720663040
	goto bo
k:
	aB = fx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
bp:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
cp:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	dB = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cq:
	aB = base.I64_extend_i32_u(dB) | -2212217395085312
	goto x
bq:
	fA = 9221120237041090560
	goto br
K:
	ji = 0
	dz = Fn1963(m, ji, 4)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dz + jj
	fB = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(p, float64(0))
	if uint64(fB) < 4294967296 {
		goto cr
	}
	dA = 2
cs:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dA
	dB = dz
	goto cq
cr:
	dA = 1
	goto cs
bs:
	fC = -2243003720663040
	goto bt
bu:
	jt = Fn1985(m, dF, dD)
	a = m.M
	D = jt
	goto bv
l:
	aD = fR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto y
bw:
	if base.F64_ge(q, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto l
	}
ct:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	dJ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cu:
	aD = base.I64_extend_i32_u(dJ) | -2212217395085312
	goto y
bx:
	fU = 9221120237041090560
	goto by
L:
	ju = 0
	dH = Fn1963(m, ju, 4)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = dH + jv
	fV = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.F64_lt(q, float64(0))
	if uint64(fV) < 4294967296 {
		goto cv
	}
	dI = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = dI
	dJ = dH
	goto cu
cv:
	dI = 1
	goto cw
bz:
	fW = -2243003720663040
	goto bA
m:
	aE = fZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto z
bB:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto m
	}
cx:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	dO = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cy:
	aE = base.I64_extend_i32_u(dO) | -2212217395085312
	goto z
bC:
	f2 = 9221120237041090560
	goto bD
M:
	jy = 0
	dM = Fn1963(m, jy, 4)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = dM + jz
	f3 = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(bm))) = base.F64_lt(r, float64(0))
	if uint64(f3) < 4294967296 {
		goto cz
	}
	dN = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = dN
	dO = dM
	goto cy
cz:
	dN = 1
	goto cA
bE:
	f4 = -2243003720663040
	goto bF
n:
	aF = f7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto A
bG:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cB
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto n
	}
cB:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	dT = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cC:
	aF = base.I64_extend_i32_u(dT) | -2212217395085312
	goto A
bH:
	ga = 9221120237041090560
	goto bI
N:
	jB = 0
	dR = Fn1963(m, jB, 4)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = dR + jC
	gb = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(bn))) = base.F64_lt(s, float64(0))
	if uint64(gb) < 4294967296 {
		goto cD
	}
	dS = 2
cE:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dS
	dT = dR
	goto cC
cD:
	dS = 1
	goto cE
bJ:
	gc = -2243003720663040
	goto bK
bL:
	jH = Fn1985(m, dX, dV)
	a = m.M
	L = jH
	goto bM
o:
	aG = gg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto B
bN:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto o
	}
cF:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	d1 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cG:
	aG = base.I64_extend_i32_u(d1) | -2212217395085312
	goto B
bO:
	gj = 9221120237041090560
	goto bP
O:
	jI = 0
	dZ = Fn1963(m, jI, 4)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = dZ + jJ
	gk = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.F64_lt(t, float64(0))
	if uint64(gk) < 4294967296 {
		goto cH
	}
	d0 = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = d0
	d1 = dZ
	goto cG
cH:
	d0 = 1
	goto cI
bQ:
	gl = -2243003720663040
	goto bR
p:
	aH = gp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto C
bS:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
cJ:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	d6 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cK:
	aH = base.I64_extend_i32_u(d6) | -2212217395085312
	goto C
bT:
	gs = 9221120237041090560
	goto bU
P:
	jM = 0
	d4 = Fn1963(m, jM, 4)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = d4 + jN
	gt = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.F64_lt(u, float64(0))
	if uint64(gt) < 4294967296 {
		goto cL
	}
	d5 = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = d5
	d6 = d4
	goto cK
cL:
	d5 = 1
	goto cM
bV:
	gu = -2243003720663040
	goto bW
}
func Fn558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ag, ah, ai, bI, bJ, O, bK, aj, bL, bM, P, ak, al, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, am, an, ao, bV, bW, ap, j, aq, ar, bX int64
	var as, bY, bZ, at, b0, b1, b2, b3, b4, b5, b6, au, b7, av, k, aw int64
	var ax, b8, b9, ca, cb, cc, ay, l, az, aA, cd, ce, cf, cg, ch, aB int64
	var n, aC, aD, ci, cj, ck, cl, cm, aE, o, aF, aG, cn, co, cp, cq int64
	var cr, aH, p, aI, aJ, cs, ct, cu, cv, cw, aK, q, aL, aM, cx, cy int64
	var cz, cA, cB, aN, r, aO, aP, cC, cD, cE, cF, cG, Q, cH, aQ, w int64
	var cI, cJ, cK, aR, s, cL, cM, cN, f, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, aS, cW, aT, cX, cY, R, aU, aV, cZ, c0, c1, c2, c3, c4 int64
	var c5, b, c6, S, c7, D, c8, aW, c9, da, T, db, dc, dd, E, de int32
	var U, aX, df, e, c, t, V, dg, F, dh, aY, di, dj, dk, dl, aZ int32
	var dm, dn, do, dp, dq, dr, ds, a0, dt, du, dv, dw, a1, dx, dy, dz int32
	var dA, a2, dB, dC, dD, dE, a3, dF, dG, dH, dI, a4, dJ, dK, dL, dM int32
	var a5, dN, dO, dP, dQ, a6, dR, G, u, dS, g, a7, dT, W, a8, a9 int32
	var X, ba, bb, dU, dV, dW, h, dX, dY, dZ, d0, d1, bc, bd, be, Y int32
	var H, d2, d3, d4, Z, aa, d5, d6, d7, I, d8, ab, bf, d9 int32
	var bg, bh, bi, bj, ac, ea, eb, ec, ed, ee, ef, bk, v, eg, J, K float64
	var bl, L, bm, bn, bo, ad, bp, bq, eh, x, y, z, A, B, br, bs float64
	var C, bt, bu, ei, ae, bv, bw, i, bx, by, bz, N, bA, ej, bB, ek float64
	var bC, bD, bE, bF, bG, bH, af, el, em float64
	_ = dT
	d = 0
	c5 = m.G0
	b = c5 - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c6 != 0 {
		goto v
	}
	S = b + 768
	c7 = m.G0
	D = c7 - 16
	m.G0 = D
	c8 = *(*int32)(unsafe.Add(a, _consts[70]))
	aW = Fn544(m, c8, 1, D+8)
	a = m.M
	if aW == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = aW
x:
	m.G0 = D + 16
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+776))
	da = base.I32_div_s(c9, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bJ), float64(1000)), base.F64_convert_i32_s(da))
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	Fn559(m, b+688, b+80)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(O) < uint64(aj+-1) {
		goto y
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto q
	}
b:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
z:
	m.G0 = b + 784
	return
v:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = e + base.I32_trunc_sat_f64_u(ec)
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dr != 0 {
		goto C
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
e:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b8
	if base.I32_wrap_i64(ax) != 1 {
		goto D
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ca
E:
	v = *(*float64)(unsafe.Add(a, uint32(b)+768))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(du) < 2 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(dv) {
		goto G
	}
F:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ay
f:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cd
	if base.I32_wrap_i64(aA) != 1 {
		goto H
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cf
I:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+768))
	J = float64(0)
	if t < 3 {
		x = float64(1)
		y = J
		z = J
		A = J
		B = J
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dy) < 3 {
		goto J
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(dz) {
		goto K
	}
J:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
h:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ci
	if base.I32_wrap_i64(aD) != 1 {
		goto L
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
M:
	K = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 3 {
		goto N
	}
	bl = float64(0)
	bm = bl
	bn = bl
O:
	bo = float64(0)
	x = K
	y = bm
	z = bn
	A = bo
	B = bo
g:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = v
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	cH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cH
	G = b + 768
	u = b + 336
	dS = m.G0
	g = dS - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(u)+8)))
	if aQ == Q {
		goto P
	}
	br = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(G))) = br
	if aQ != 1 {
		goto R
	}
	bs = *(*float64)(unsafe.Add(a, uint32(u)))
	w = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = w
	cI = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cK
	a7 = Fn2088(m, g+16, g)
	a = m.M
	if a7 != 2 {
		h = a7
		goto c
	}
	dT = base.B2i32(base.I32_wrap_i64(w) == 2)
	if base.I32_wrap_i64(w) == 2 {
		goto S
	}
	C = bs
T:
	if base.I32_wrap_i64(w) == 2 {
		goto U
	}
	aR = w
V:
	W = base.I32_wrap_i64(aR)
	a8 = W & -129
	if a8 != 67 {
		goto r
	}
	if W != 1 {
		goto r
	}
	if base.F64_eq(C, float64(0)) != 0 {
		goto W
	}
	h = 0
c:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	if h != 0 {
		goto X
	}
	bt = float64(1)
Y:
	*(*float64)(unsafe.Add(a, uint32(G))) = bt
R:
	m.G0 = g + 32
	bu = math.Float64frombits(uint64(0x7ff8000000000000))
	ei = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_ne(ei, float64(0)) != 0 {
		bz = bu
		goto Z
	}
	ae = float64(0)
	if base.F64_gt(v, ae)|base.F64_lt(v, ae) != 1 {
		i = ae
		goto n
	}
	if base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aa
	}
	i = v
n:
	if base.F64_le(i, float64(99)) != 0 {
		goto ab
	}
	bx = i
ac:
	if base.F64_ge(i, float64(0)) != 0 {
		goto ad
	}
	by = i
ae:
	bz = by
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = eg
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = x
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	cL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	Fn735(m, b+640, b+320, b+304, b+288)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = B
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	cO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	Fn562(m, b+560, b+272, b+256, b+240, b+224)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	Fn563(m, b+768, b+208, b+192)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bA = base.F64_sub(N, N)
	if base.F64_ne(bA, bA) != 0 {
		bB = bu
		goto af
	}
	ej = Fn1978(m, N, 0)
	a = m.M
	bB = base.F64_sub(N, ej)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bB
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	cW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	Fn843(m, b+768, b+176)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
ag:
	ek = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bC = ek
ah:
	d1 = 1
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	bd = 10
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<(uint(d1)%32))+uint32(_consts[6]))))
	Y = bc * 12
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	if uint32(d2) <= uint32(H) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7]))) = H + be
	d3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(H)>>4)))) = uint8(bd)
	Z = H
aj:
	*(*float64)(unsafe.Add(a, uint32(e+Z))) = bC
	bD = base.F64_convert_i32_u(Z)
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aT+-1) {
		goto ak
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto s
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*float64)(unsafe.Add(a, uint32(l0))) = bD
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 0
	ag = *(*int64)(unsafe.Add(a, uint32(D)+8))
	ah = 1000000000
	ai = base.I64_div_u_s(ag, ah)
	*(*int64)(unsafe.Add(a, uint32(S))) = ai
	bI = ag - ai*ah
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(bI)
	goto x
q:
	ea = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ea) == 62320 {
		goto b
	}
	ak = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn662(m, b+768, b+48, b+32, 132808088)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if U&-129 == 67 {
		goto b
	}
	if U < 6 {
		goto b
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aX = 0
	if base.B2i32(U != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eb) != aX) == aX {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn672(m, b+736, b+16, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
y:
	if aj == 0 {
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	T = b + 64
	P = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if P != 1 {
		goto al
	}
	bi = *(*float64)(unsafe.Add(a, uint32(T)))
	bj = float64(0)
	E = base.F64_gt(bi, bj) | base.F64_lt(bi, bj)
o:
	if E == 0 {
		goto b
	}
	goto q
al:
	ac = *(*float64)(unsafe.Add(a, uint32(T)))
	if P&-129 == 67 {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[1]))
		dd = *(*int32)(unsafe.Add(a, uint32(dc+base.I32_trunc_sat_f64_u(ac))))
		E = base.B2i32(dd != db)
		goto o
	}
	if P == 4 {
		E = base.F64_ne(ac, float64(0))
		goto o
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0)
	goto o
a:
	return
B:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dk != 0 {
		goto am
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ap
i:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
	if base.I32_wrap_i64(ar) != 10 {
		goto an
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ee = *(*float64)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ed))))
	bk = ee
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bk
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	Fn843(m, b+768, b+464)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ag
A:
	V = b + 768
	dg = m.G0
	F = dg - 16
	m.G0 = F
	dh = *(*int32)(unsafe.Add(a, _consts[70]))
	aY = Fn544(m, dh, 1, F+8)
	a = m.M
	if aY == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = aY
aq:
	m.G0 = F + 16
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	di = *(*int32)(unsafe.Add(a, uint32(b)+776))
	dj = base.I32_div_s(di, int32(1000000))
	bC = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bW), float64(1000)), base.F64_convert_i32_s(dj))
	goto ah
ap:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 0
	am = *(*int64)(unsafe.Add(a, uint32(F)+8))
	an = 1000000000
	ao = base.I64_div_u_s(am, an)
	*(*int64)(unsafe.Add(a, uint32(V))) = ao
	bV = am - ao*an
	*(*uint32)(unsafe.Add(a, uint32(V)+8)) = uint32(bV)
	goto aq
am:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+dl)))
	if j == 0 {
		aq = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aq
		goto i
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
		goto i
	}
	if j&4398046511104 != 0 {
		aZ = b + 768
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
an:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bZ
	at = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	Fn651(m, b+672, b+528, b+512)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if b0&4294967167 != 67 {
		goto ar
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b2
	Fn560(m, b+768, b+480)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
t:
	ef = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bk = ef
	goto ao
ar:
	do = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if do == 1 {
		b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = b3
		b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = b4
		goto t
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	Fn740(m, b+768, b+496)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto t
C:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+ds)))
	if k == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
		goto e
	}
	if k&4398046511104 != 0 {
		a0 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
D:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	Fn740(m, b+768, b+448)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto E
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+dw)+8))
	if l == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = az
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = az
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
		goto f
	}
	if l&4398046511104 != 0 {
		a1 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
H:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ch
	Fn740(m, b+768, b+432)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto I
K:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+dA)+16))
	if n == 0 {
		aC = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
		goto h
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
		goto h
	}
	if n&4398046511104 != 0 {
		a2 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
L:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cm
	Fn740(m, b+768, b+416)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto M
as:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dG) < 5 {
		goto at
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(dH) {
		goto au
	}
at:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aH
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	cs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cs
	if base.I32_wrap_i64(aJ) != 1 {
		goto av
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
aw:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 5 {
		goto ax
	}
	bp = float64(0)
	x = K
	y = bp
	z = L
	A = ad
	B = bp
	goto g
N:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dC) < 4 {
		goto ay
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(dD) {
		goto az
	}
ay:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aE
k:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	if base.I32_wrap_i64(aG) != 1 {
		goto aA
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
aB:
	L = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 5 <= uint32(t) {
		goto as
	}
	bm = float64(0)
	bn = L
	goto O
az:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dE)+24))
	if o == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aF
		goto k
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
		goto k
	}
	if o&4398046511104 != 0 {
		a3 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
aA:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cr
	Fn740(m, b+768, b+400)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aB
au:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+dI)+32))
	if p == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
		goto j
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
		goto j
	}
	if p&4398046511104 != 0 {
		a4 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
av:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cw
	Fn740(m, b+768, b+384)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto aw
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dK) < 6 {
		goto aC
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 < uint32(dL) {
		goto aD
	}
aC:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
l:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	if base.I32_wrap_i64(aM) != 1 {
		goto aE
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
aF:
	bq = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 7 <= uint32(t) {
		goto aG
	}
	x = K
	y = bq
	z = L
	A = ad
	B = float64(0)
	goto g
aD:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+dM)+40))
	if q == 0 {
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
		goto l
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
		goto l
	}
	if q&4398046511104 != 0 {
		a5 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
aE:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	Fn740(m, b+768, b+368)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto aF
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dO) < 7 {
		goto aH
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 6 < uint32(dP) {
		goto aI
	}
aH:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aN
m:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	cC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	if base.I32_wrap_i64(aP) != 1 {
		goto aJ
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
aK:
	eh = *(*float64)(unsafe.Add(a, uint32(b)+768))
	x = K
	y = bq
	z = L
	A = ad
	B = eh
	goto g
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+dQ)+48))
	if r == 0 {
		aO = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aO
		goto m
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
		goto m
	}
	if r&4398046511104 != 0 {
		a6 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
aJ:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cG
	Fn740(m, b+768, b+352)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto aK
P:
	br = float64(1)
	goto Q
S:
	C = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bs))
	goto T
u:
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+bb)))
	h = base.B2i32(dW == dU)
	goto c
r:
	X = 0
	if W != 1 {
		h = X
		goto c
	}
	if a8 != 67 {
		h = X
		goto c
	}
	if base.F64_ne(C, float64(0)) != 0 {
		h = X
		goto c
	}
	ba = base.I32_trunc_sat_f64_u(C)
	if ba != 0 {
		bb = ba
		goto u
	}
	h = 1
	goto c
U:
	aR = 1
	goto V
W:
	a9 = base.I32_trunc_sat_f64_u(C)
	if a9 != 0 {
		bb = a9
		goto u
	}
	h = 1
	goto c
X:
	bt = float64(0)
	goto Y
aa:
	bv = float64(0)
	bw = base.F64_trunc(v)
	if base.F64_eq(bw, bv) != 0 {
		i = bv
		goto n
	}
	i = bw
	goto n
ab:
	bx = base.F64_add(i, float64(1900))
	goto ac
ad:
	by = bx
	goto ae
ai:
	d4 = Fn1985(m, be, bd)
	a = m.M
	Z = d4
	goto aj
s:
	el = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(el) == 62320 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 10
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bD
	aU = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn662(m, b+768, b+144, b+128, 132808088)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if ab&-129 == 67 {
		goto d
	}
	if ab < 6 {
		goto d
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bf = 0
	if base.B2i32(ab != 7)|base.B2i32(base.I32_trunc_sat_f64_u(em) != bf) == bf {
		goto d
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	Fn672(m, b+736, b+112, b+96)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto d
ak:
	if aT == 0 {
		goto d
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	aa = b + 160
	R = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if R != 1 {
		goto aL
	}
	bG = *(*float64)(unsafe.Add(a, uint32(aa)))
	bH = float64(0)
	I = base.F64_gt(bG, bH) | base.F64_lt(bG, bH)
p:
	if I == 0 {
		goto d
	}
	goto s
aL:
	af = *(*float64)(unsafe.Add(a, uint32(aa)))
	if R&-129 == 67 {
		d5 = 0
		d6 = *(*int32)(unsafe.Add(a, _consts[1]))
		d7 = *(*int32)(unsafe.Add(a, uint32(d6+base.I32_trunc_sat_f64_u(af))))
		I = base.B2i32(d7 != d5)
		goto p
	}
	if R == 4 {
		I = base.F64_ne(af, float64(0))
		goto p
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(af) != 0)
	goto p
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, X, aJ, aK, cI, cJ, cK, s, cL, cM, cN, cO, f, cP, Y, cQ int64
	var aL, Z, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, aM, c6, c7, aN, c8, c9, aO, da, db, aP, dc, dd, de, df, dg int64
	var aa, aQ, dh, di, dj, dk, dl, dm, ab, dn, C, do, dp, dq, dr, aR int64
	var ds, dt, aS, du, dv, dw, aT, aU, aV, aW, aX, aY, aZ, D, a0, a1 int64
	var a2, dx, dy, dz, dA, dB, dC, dD, dE, dF, ac, a3, a4, dG, dH, dI int64
	var dJ, dK, dL, dM, dN int64
	var dO, b, dP, a5, dQ, a6, ad, a7, l, E, ae, a8, a9, ba, bb, af int32
	var t, bc, ag, bd, be, bf, bg, F, ah, u, bh, bi, bj, ai, aj, bk int32
	var bl, bm, bn, bo, ak, bp, G, bq, dR, br, al, H, dS, bs, am, bt int32
	var bu, v, bv, bw, j, n, bx, by, c, bz, bA, dT, dU, dV, dW, bB int32
	var d, w, an, ao, o, bC, I, bD, dX, dY, bE, bF, x, ap, dZ, bG int32
	var d0, bH, aq, ar, J, bI, bJ, bK, K, as, L, d1, bL, y, bM, bN int32
	var d2, bO, bP, d3, bQ, at, d4, d5, bR, au, bS, bT, z, bU, d6, d7 int32
	var av, aw, ax, d8, bV, d9, p, ea, bW, eb, ec, ed, N, ay, ee, ef int32
	var bX, bY, bZ, b0, b1, O, eg, az, aA, eh, b2, b3, ei, P, b4, ej int32
	var b5, b6, ek, b7, b8, aB, aC, el, A, b9, ca, cb, cc, cd, em, en int32
	var ce, cf, eo, cg, ch, ci, ep, cj, eq, er, es, ck, et, eu, aD, cl int32
	var aE, ev, ew, ex, ey, B, cm, cn, co, aF, Q, ez, eA, eB, R, q int32
	var cp, cq, cr, cs, ct, eC, cu, eD, aG, cv, cw, cx, eE, eF, i, cy int32
	var cz, cA, aH, S, eG, eH, eI, T, e, eJ, eK, cB, cC, cD, cE, eL int32
	var eM, eN int32
	var aI, eO, U, eP, V, eQ, cF, eR, cG, k, r, eS, eT, cH, eU, W float64
	var eV, eW, eX, eY, eZ, g, e0 float64
	h = 0
	dO = m.G0
	b = dO - 752
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(X) != 7 {
		U = aI
		s = X
		goto j
	}
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		U = aI
		s = X
		goto j
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	aK = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aK
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	Fn651(m, b+720, b+560, b+544)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	eO = *(*float64)(unsafe.Add(a, uint32(b)+720))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	U = eO
	s = cK
j:
	a5 = base.I32_wrap_i64(s)
	if a5 != 5 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = U
k:
	f = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	cP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cP
	a6 = base.I32_wrap_i64(f)
	if a6 == 5 {
		j = 0
		goto l
	}
	eP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = base.I32_trunc_sat_f64_u(eP)
	a7 = 2147483647
	if uint32(ad) < uint32(a7) {
		goto z
	}
	l = a7
A:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(E+ad)))
	if a6 != 67 {
		goto B
	}
	a8 = 1
	a9 = ae << (uint(a8) % 32)
	if a8 <= a9 {
		goto C
	}
	v = 374761393
f:
	bv = (int32(uint32(v)>>15) ^ v) * -2048144777
	bw = (int32(uint32(bv)>>13) ^ bv) * -1028477379
	j = int32(uint32(bw)>>16) ^ bw
l:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cQ
	if Y == 0 {
		goto e
	}
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_trunc_sat_f64_u(V)
	bx = 2147483647
	if uint32(n) < uint32(bx) {
		goto D
	}
	by = bx
E:
	aL = f & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	cF = eQ
	Z = Y
F:
	bz = base.I32_trunc_sat_f64_u(cF)
	if Z != 7 {
		goto G
	}
	if bz == 0 {
		goto e
	}
G:
	bA = base.I32_wrap_i64(Z)
	switch bA + -33 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	}
J:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	Fn653(m, b+736, b+416)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bB = base.I32_trunc_sat_f64_u(cG)
	if bB == 0 {
		goto b
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	d = c + bB
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if w != 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = an * 20
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = ao + o
	if aL != 5 {
		goto L
	}
	if ao < 1 {
		goto b
	}
	I = o
M:
	bD = c + I
	dX = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if dX != by {
		goto N
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bD+18))))
	if dY&255 == 5 {
		p = I
		goto d
	}
N:
	bE = I + 20
	if bE < bC {
		I = bE
		goto M
	}
b:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aQ
	cj = base.I32_wrap_i64(aa)
	if cj == 7 {
		goto m
	}
	if cj != 33 {
		goto O
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	Fn655(m, b+720, b+256)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	eS = *(*float64)(unsafe.Add(a, uint32(b)+720))
	cH = eS
	ab = dj
P:
	if base.I32_wrap_i64(ab) != 0 {
		W = cH
		C = ab
		goto Q
	}
R:
	Fn1030(m, b+736, bA)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	eU = *(*float64)(unsafe.Add(a, uint32(b)+736))
	W = eU
	C = dn
Q:
	if base.I32_trunc_sat_f64_u(W) == bz {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	if C != 0 {
		cF = W
		Z = C
		goto F
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aD&-129 == 67 {
		goto n
	}
	if aD < 6 {
		goto n
	}
	eV = *(*float64)(unsafe.Add(a, uint32(l4)))
	cl = 0
	if base.B2i32(aD == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eV) == cl) == cl {
		goto S
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 752
	return
a:
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = U
	if a5&-129 == 67 {
		cL = *(*int64)(unsafe.Add(a, uint32(b)+744))
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = cL
		cM = *(*int64)(unsafe.Add(a, uint32(b)+736))
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = cM
		goto k
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cO
	Fn566(m, b+720, b+528)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto k
z:
	l = ad
	goto A
B:
	ak = l + ae
	if ae < 4 {
		al = 374761393
		H = l
		goto T
	}
	bp = 374761393
	G = l
U:
	bq = G + 4
	dR = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	br = base.I32_rotl(dR*-1028477379+bp, int32(17)) * 668265263
	if G+8 <= ak {
		bp = br
		G = bq
		goto U
	}
	al = br
	H = bq
T:
	if ak == H {
		am = al
		goto V
	}
	dS = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	bs = -1
	am = base.I32_rotl(dS&int32(int64(bs<<(uint((ak-H)<<3)%32))^int64(bs))*-1028477379+al, int32(17)) * 668265263
V:
	bt = (int32(uint32(am)>>15) ^ am) * -2048144777
	bu = (int32(uint32(bt)>>13) ^ bt) * -1028477379
	j = int32(uint32(bu)>>16) ^ bu
	goto l
C:
	ba = a9 + l
	bb = 0
	af = bb
	t = l + 2
	bc = bb
	ag = 374761393
W:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(E+t+2))))
	be = int32(int64(bd&255<<(uint(af)%32)) | int64(bc))
	bf = af + 8
	if bf != 32 {
		F = bf
		ah = be
		u = ag
		goto X
	}
	bg = 0
	F = bg
	ah = bg
	u = base.I32_rotl(be*-1028477379+ag, int32(17)) * 668265263
X:
	bh = int32(uint32(bd) >> 8)
	if bh == 0 {
		ai = F
		aj = ah
		goto Y
	}
	bi = int32(int64(bh<<(uint(F)%32)) | int64(ah))
	bj = F + 8
	if bj == 32 {
		goto Z
	}
	ai = bj
	aj = bi
Y:
	if ba <= t {
		goto aa
	}
	bm = ai
	bn = aj
	bo = u
ab:
	af = bm
	t = t + 2
	bc = bn
	ag = bo
	goto W
aa:
	if ai == 0 {
		v = u
		goto f
	}
	v = base.I32_rotl(aj*-1028477379+u, int32(17)) * 668265263
	goto f
Z:
	bk = base.I32_rotl(bi*-1028477379+u, int32(17)) * 668265263
	bl = 0
	if t < ba {
		bm = bl
		bn = bl
		bo = bk
		goto ab
	}
	v = bk
	goto f
g:
	Fn1983(m, 42, 40064)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	by = n
	goto E
I:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c2
	Fn951(m, b+640, b+512, b+496)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if dV != 0 {
		goto ac
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(eR) == 0 {
		goto J
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
H:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	Fn656(m, l0, b+480, b+464, b+448, b+432)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cG
	ca = b9 & 65535
	if ca != 0 {
		goto ad
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = A * 20
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+cb+cc+16))))
	if cd&1 == 0 {
		cf = cd
		goto p
	}
	cg = cc + 8
	ch = cb
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(c+cg+ch)+4))
	if ci != 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	A = aC + -1
	b9 = el
	goto o
q:
	if aB == 0 {
		goto b
	}
	aC = aB
	goto h
r:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ag
	}
	b7 = 2147483647
ah:
	if base.F64_ne(r, r) != 0 {
		goto ai
	}
	b8 = b7
aj:
	aB = b8
	goto q
K:
	if aL != 5 {
		goto ak
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bW == 0 {
		goto b
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[14]))
	ed = *(*int32)(unsafe.Add(a, uint32(c+ec+w*24)+8))
	N = c + 17 + ed
	ay = eb
al:
	ee = *(*int32)(unsafe.Add(a, uint32(N+-5)))
	if ee != n {
		goto am
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ef&255 == 5 {
		A = ay
		b9 = w
		goto o
	}
am:
	bX = ay + 1
	if bW != bX {
		N = N + 12
		ay = bX
		goto al
	}
	goto b
d:
	if p == 0 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-ea), float64(20)), float64(1))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aB = base.I32_trunc_sat_f64_s(r)
	goto q
L:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bF&8 != 0 {
		goto an
	}
	if ao < 1 {
		goto b
	}
	x = o
ao:
	ap = c + x
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dZ != j {
		goto ap
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bG == n {
		p = x
		goto d
	}
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(ap+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bG)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aM
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c7
	d0 = Fn2075(m, b+336, b+320)
	a = m.M
	if d0 != 0 {
		p = x
		goto d
	}
ap:
	bH = x + 20
	if bH < bC {
		x = bH
		goto ao
	}
	goto b
an:
	if bF&32 == 0 {
		goto aq
	}
	aq = c + o
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+19)))
	J = ar & 31
	bI = int32(1) << (uint(ar) % 32)
	if bI < 16 {
		K = 0
		goto s
	}
	if 15 < uint32(J) {
		goto ar
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(J) % 32))
as:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto t
	}
	K = base.I32_trunc_sat_f64_s(k)
s:
	as = int32(int64(aq) + int64(int32(20)<<(uint(ar)%32)))
	if K == 0 {
		goto at
	}
	base.MemoryFill(m, as, int32(0), K)
at:
	if an < 1 {
		goto au
	}
	L = 0
av:
	d1 = *(*int32)(unsafe.Add(a, uint32(aq+L*20)))
	bL = d1
aw:
	y = bL & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if bI < 32769 {
		goto ax
	}
	bM = 2
	bN = as + int32(uint32(y)>>(uint(bM)%32))*20 + y<<(uint(bM)%32)&12
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if d2 != 0 {
		goto u
	}
	bO = L + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	at = bO
ay:
	if at != an {
		L = at
		goto av
	}
au:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	d5 = d4 & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(d5)
aq:
	bR = c + o
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+19)))
	bS = int32(int64(bR) + int64(int32(20)<<(uint(au)%32)))
	bT = j
az:
	z = bT & int32(int64(int32(2)<<(uint(au)%32))+int64(int32(-1)))
	if int32(1)<<(uint(au)%32) < 32769 {
		goto aA
	}
	bU = 2
	d6 = *(*int32)(unsafe.Add(a, uint32(bS+int32(uint32(z)>>(uint(bU)%32))*20+z<<(uint(bU)%32)&12)))
	av = d6
aB:
	if av == 0 {
		goto b
	}
	aw = o + -20 + av*20
	ax = c + aw
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if d8 != j {
		goto aC
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bV == n {
		p = aw
		goto d
	}
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c9
	d9 = Fn2075(m, b+368, b+352)
	a = m.M
	if d9 != 0 {
		p = aw
		goto d
	}
aC:
	bT = z + 1
	goto az
t:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aD
	}
	bJ = 2147483647
aE:
	if base.F64_ne(k, k) != 0 {
		goto aF
	}
	bK = bJ
aG:
	K = bK
	goto s
ar:
	k = base.F64_convert_i32_s(int32(10) << (uint(J) % 32))
	goto as
aD:
	bJ = -2147483648
	goto aE
aF:
	bK = 0
	goto aG
aH:
	bQ = L + 1
	*(*uint16)(unsafe.Add(a, uint32(bP))) = uint16(bQ)
	at = bQ
	goto ay
u:
	bL = y + 1
	goto aw
ax:
	bP = as + y>>3*20 + y<<1&14
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if d3 == 0 {
		goto aH
	}
	goto u
aA:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(bS+z>>3*20+z<<1&14))))
	av = d7
	goto aB
ak:
	if w == 1 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, _consts[14]))
	bZ = w * 24
	b0 = bY + bZ
	b1 = c + b0
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+6)))
	if 11 < uint32(O) {
		goto aI
	}
	if O == 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	az = c + eg + 8
	aA = 0
aJ:
	eh = *(*int32)(unsafe.Add(a, uint32(az)))
	if eh == j {
		goto aK
	}
	b2 = aA + 1
	if O != b2 {
		az = az + 12
		aA = b2
		goto aJ
	}
	goto b
v:
	ej = *(*int32)(unsafe.Add(a, uint32(c+b4+bZ)+8))
	b5 = c + ej + P*12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b6 == n {
		aC = P
		goto h
	}
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(b5+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(b6)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aO
	da = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	ek = Fn2075(m, b+400, b+384)
	a = m.M
	if ek == 0 {
		goto b
	}
	aC = P
	goto h
aK:
	P = aA + 1
	b4 = bY
	goto v
aI:
	b3 = Fn1179(m, b0, O, j)
	a = m.M
	if b3 == 0 {
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, _consts[14]))
	P = b3
	b4 = ei
	goto v
ag:
	b7 = -2147483648
	goto ah
ai:
	b8 = 0
	goto aj
aL:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = A<<3 + A&-8 + 8
	ch = eo
	goto ae
p:
	if cf&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ad:
	em = *(*int32)(unsafe.Add(a, _consts[14]))
	en = *(*int32)(unsafe.Add(a, uint32(c+em+ca*24)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c+en+A*12+16))))
	if ce&1 != 0 {
		goto aL
	}
	cf = ce
	goto p
af:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ci)
	aP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	dc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dg
	Fn1291(m, b+736, b+304, b+288, b+272)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
m:
	eT = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ck = c + base.I32_trunc_sat_f64_u(eT)
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(ck)+5)))
	et = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cH = base.F64_convert_i32_s(et)
	ab = dm
	goto P
O:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	Fn653(m, b+736, b+240)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if es != 7 {
		goto R
	}
	goto m
S:
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aE&-129 == 67 {
		goto g
	}
	if aE < 6 {
		goto g
	}
	eW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eW) == 0) != 0 {
		goto g
	}
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	Fn664(m, b+672, b+224, b+208)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if ew != 0 {
		goto aM
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(eX) == 0 {
		goto aN
	}
aM:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aR
	ds = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	aS = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	Fn662(m, b+688, b+192, b+176, 1217607948)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ey != 2 {
		goto aO
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(eY) == 1 {
		goto aP
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aN:
	e0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = 7
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1)+uint32(_consts[6]))))
	aH = cz * 12
	S = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	eG = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8])))
	if uint32(eG) <= uint32(S) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7]))) = S + cA
	eH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(eH+int32(uint32(S)>>4)))) = uint8(cy)
	T = S
aR:
	e = i + T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 281474976972804
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dF)
	eJ = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(eJ)
	eK = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(eK)
	cB = T + 16
	cC = 2147483647
	if uint32(cB) < uint32(cC) {
		goto aS
	}
	cD = cC
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cD
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = e0
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(T)
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	if cE != 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[74]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[75]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[76]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[77]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78]))) = 4
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = 4507550997282820
	a3 = 4697258293997862912
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	dG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	Fn994(m, b+736, b+64, 1049376, b+48)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
aV:
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dN
	Fn778(m, l0, b+32, b+16, b)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto c
aP:
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dv
	eZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	cn = 7
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[6]))))
	aF = cm * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	ez = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	if uint32(ez) <= uint32(Q) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7]))) = Q + co
	eA = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(Q)>>4)))) = uint8(cn)
	R = Q
aX:
	q = B + R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 281474976841729
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(dw)
	cp = R + 16
	cq = 2147483647
	if uint32(cp) < uint32(cq) {
		goto aY
	}
	cr = cq
aZ:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cr
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(R)
	cs = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	if cs != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81]))) = 2
	*(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[82]))) = 4507413558329344
	aT = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	ct = b + 160
	g = *(*float64)(unsafe.Add(a, uint32(ct)))
	aV = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	aW = aV + -1
	if 3 < uint64(aW) {
		goto i
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto a1
	}
	aX = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aX) {
		goto a2
	}
	aY = aX
a3:
	D = aY
w:
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[82]))) = 1
	if D == 0 {
		goto a4
	}
	a0 = D
a5:
	*(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[83]))) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82]))) = 1
	a1 = 4697258156558909440
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	dx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	Fn994(m, b+736, b+144, 1049304, b+128)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
a6:
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dE
	Fn778(m, l0, b+112, b+96, b+80)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto c
aW:
	eB = Fn1985(m, co, cn)
	a = m.M
	R = eB
	goto aX
aY:
	cr = cp
	goto aZ
a0:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(cs)
	goto a6
i:
	D = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
a1:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto i
	}
a7:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	cw = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a8:
	D = base.I64_extend_i32_u(cw) | -2212217395085312
	goto w
a2:
	aY = 9221120237041090560
	goto a3
x:
	eC = 0
	cu = Fn1963(m, eC, 4)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = cu + eD
	aZ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(g, float64(0))
	if uint64(aZ) < 4294967296 {
		goto a9
	}
	cv = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cv
	cw = cu
	goto a8
a9:
	cv = 1
	goto ba
a4:
	a0 = -2243003720663040
	goto a5
aQ:
	eI = Fn1985(m, cA, cy)
	a = m.M
	T = eI
	goto aR
aS:
	cD = cB
	goto aT
aU:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(cE)
	goto aV
}
func Fn842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, ea, bU, bV, bW, bX, eb, ec, ed, ar, bc, ak, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, bd, be, bf, bg, b9, ca, bh, bi, aC int64
	var bj, cb, bk, cc, as, bl, al, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, bm, bn, bo, bp, co, cp, bq, br, aD, bs, cq, bt, cr, am int64
	var ee, ef, eg, aa, eh, ei, bu, ej, ek, bv, el, em, en, eo, ep, eq int64
	var er, es, cs, et, ct, eu int64
	var ev, b, bw, cu, aE, ew, ab, ex, cv, cw, N, cx, cy, cz, cA, R int32
	var z, d, n, bx, ae, aF, by, cB, O, cC, cD, V, ey, cE, cF, ez int32
	var cG, aG, at, cH, cI, aH, bz, au, cJ, cK, cL, T, aI, cM, cN, bA int32
	var aJ, U, an, eA, cO, cP, X, eB, cQ, cR, av, aK, bB, ao, eC, eD int32
	var eE, eF, eG, eH, cS, eI, eJ, cT, cU, bC, eK, cV, cW, eL, ac, aL int32
	var bD, cX, cY, cZ, ap, c0, eM, c1, aM, bE, c2, c3, c4, aN, c5, c6 int32
	var c7, c8, bF, aO, aP, c9, da, bG, db, dc, aQ, aw, ax, eN, dd, de int32
	var aR, o, i, A, p, bH, eO, df, aS, bI, dg, dh, di, aT, dj, dk int32
	var dl, dm, bJ, aU, aV, dn, do, bK, dp, dq, aW, eP, eQ, dr, eR, eS int32
	var ds, eT, eU, dt, eV, eW int32
	var eX, aq, W, aX, J, B, K, G, L, H, q, I, F, r, C, s float64
	var t, u, du, bL, dv, S, Y, dw, dx, dy, dz, Z, af, ag, eY, bM float64
	var bN, dA, dB, bO, dC, dD, aY, aZ, a0, ah, ad, a1, dE, dF, a2, dG float64
	var dH, a3, bP, dI, dJ, eZ, a4, dK, dL, dM, bQ, a5, dN, dO, dP, dQ float64
	var bR, Q, a6, dR, dS, a7, dT, dU, ay, D, E, v, w, x, y, j float64
	var g, h, c, k, l, f, e, dV, dW, az, aA, ai, bS, a8, dX, dY float64
	var aB, dZ, a9, ba, bb, e0, e1, d0, d1, d2, e2, e3, d3, d4, d5, d6 float64
	var bT, d7, aj, d8, e4, d9 float64
	_, _ = ey, ez
	P = 0
	ev = m.G0
	b = ev - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	eX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = base.I32_trunc_sat_f64_u(eX)
	cu = 2147483647
	if uint32(bw) < uint32(cu) {
		goto Q
	}
	aE = cu
R:
	ew = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ex = *(*int32)(unsafe.Add(a, uint32(ab+bw)))
	aq = base.F64_add(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(ex))
	if base.F64_gt(aq, float64(-2.147483649e+09)) == ew {
		goto m
	}
	if base.F64_lt(aq, float64(2.147483648e+09)) == 0 {
		goto m
	}
	N = base.I32_trunc_sat_f64_s(aq)
S:
	if N <= aE {
		goto n
	}
	cx = ab + 4
	cy = -1
	cz = ab + 5
	W = float64(0)
	aX = float64(1)
	cA = 0
	R = aE
	J = W
	B = W
	K = W
	G = W
	L = aX
	H = W
	z = cy
	d = cA
	q = W
	I = W
	F = W
	r = W
	C = W
	n = cA
	s = aX
	t = aX
	u = aX
T:
	bx = ab + R
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	if 9 < uint32((ae+-48)&255) {
		goto U
	}
	du = float64(32)
	if N <= R {
		O = R
		S = float64(0)
		Y = du
		goto o
	}
	aF = R
	bL = float64(0)
V:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cx+aF))))
	if uint32((by+-58)&255) < 246 {
		goto W
	}
	dv = base.F64_add(base.F64_mul(bL, float64(10)), base.F64_convert_i32_u(by+-48))
	cB = aF + 1
	if N != cB {
		aF = cB
		bL = dv
		goto V
	}
	O = N
	S = dv
	Y = du
o:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Y
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto p
	}
	V = base.I32_trunc_sat_f64_s(Y)
X:
	if V != 58 {
		goto Y
	}
	if uint32(d) < 3 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
b:
	m.G0 = b + 368
	return
m:
	if base.F64_lt(aq, float64(0)) != 0 {
		goto aa
	}
	cv = 2147483647
ab:
	if base.F64_ne(aq, aq) != 0 {
		goto ac
	}
	cw = cv
ad:
	N = cw
	goto S
Q:
	aE = bw
	goto R
aa:
	cv = -2147483648
	goto ab
ac:
	cw = 0
	goto ad
ae:
	bH = base.F64_lt(e, float64(1)) | base.F64_gt(e, float64(31))
	if base.F64_gt(k, float64(0)) == 0 {
		goto af
	}
	if bH != 0 {
		goto ag
	}
	dV = f
ah:
	if bH != 0 {
		goto ai
	}
	dW = e
aj:
	az = dW
	aA = k
	ai = dV
q:
	if base.F64_lt(ai, float64(50)) == 0 {
		goto ak
	}
	bS = base.F64_add(ai, float64(2000))
r:
	if base.F64_gt(az, float64(31)) != 0 {
		goto g
	}
	if base.F64_lt(aA, float64(1)) != 0 {
		goto g
	}
	if base.F64_gt(aA, float64(12)) != 0 {
		goto g
	}
	if base.F64_lt(az, float64(1)) == 0 {
		goto al
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
am:
	if p != 0 {
		goto ae
	}
	goto n
a:
	if o < N {
		R = o
		J = D
		B = E
		K = v
		G = w
		L = x
		H = y
		z = i
		d = A
		q = j
		I = g
		F = h
		r = c
		C = k
		n = p
		s = l
		t = f
		u = e
		goto T
	}
	goto am
U:
	T = ae | 32
	if 25 < uint32((T+-97)&255) {
		goto an
	}
	if N <= R {
		aJ = 0
		U = R
		goto s
	}
	aI = R
ao:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cx+aI))))
	cN = base.B2i32(uint32((cM|32+-123)&255) < 230)
	if uint32((cM|32+-123)&255) < 230 {
		aJ = cN
		U = aI
		goto s
	}
	bA = aI + 1
	if bA < N {
		aI = bA
		goto ao
	}
	aJ = cN
	U = bA
s:
	an = U - R
	if an < 2 {
		ah = float64(0)
		goto ap
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+5)))
	ah = base.F64_convert_i32_u(eA | 32)
ap:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto t
	}
	X = base.I32_trunc_sat_f64_s(ah)
aq:
	if an < 3 {
		ad = float64(0)
		goto ar
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+6)))
	ad = base.F64_convert_i32_u(eB | 32)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ad
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto u
	}
	av = base.I32_trunc_sat_f64_s(ad)
as:
	aK = 2
	a1 = float64(0)
	bB = -36
at:
	ao = ab + bB
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[84]))))
	if av == eC {
		goto au
	}
	dE = a1
av:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[85]))))
	if X == eD {
		goto aw
	}
	dF = a1
ax:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[86]))))
	if eE == T {
		goto ay
	}
	a2 = a1
az:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[87]))))
	if av == eF {
		goto aA
	}
	dG = a2
aB:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[88]))))
	if X == eG {
		goto aC
	}
	dH = a2
aD:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[89]))))
	if eH == T {
		goto aE
	}
	a3 = a2
aF:
	cS = bB + 6
	if cS != 0 {
		aK = aK + 2
		a1 = a3
		bB = cS
		goto at
	}
	if base.F64_gt(a3, float64(0)) == 0 {
		goto aG
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ab+U)+4)))
	o = U + aJ&base.B2i32(eI == 45)
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = a3
	p = n
	l = s
	f = t
	e = u
	goto a
W:
	O = aF
	S = bL
	Y = base.F64_convert_i32_u(by)
	goto o
p:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aH
	}
	cC = 2147483647
aI:
	if base.F64_ne(Y, Y) != 0 {
		goto aJ
	}
	cD = cC
aK:
	V = cD
	goto X
aH:
	cC = -2147483648
	goto aI
aJ:
	cD = 0
	goto aK
Y:
	Z = float64(1)
	if base.F64_eq(B, float64(0)) != 0 {
		goto aL
	}
	o = O
	D = Z
	E = float64(0)
	v = S
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
Z:
	if d != 0 {
		goto aM
	}
	dw = S
aN:
	if d != 0 {
		goto aO
	}
	dx = F
aP:
	ey = base.B2i32(d == 2)
	if d == 2 {
		goto aQ
	}
	dy = dx
aR:
	cE = O + 1
	if cE < O {
		goto aS
	}
	cF = cE
aT:
	if d == 2 {
		goto aU
	}
	dz = I
aV:
	o = cF
	D = float64(1)
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d + 1
	j = q
	g = dz
	h = dy
	c = dw
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
aM:
	dw = r
	goto aN
aO:
	dx = S
	goto aP
aQ:
	dy = F
	goto aR
aS:
	cF = 2147483647
	goto aT
aU:
	dz = S
	goto aV
aL:
	if base.B2i32(uint32(d+-1) < 2)&base.F64_lt(S, float64(60)) == 0 {
		goto aW
	}
	ez = base.B2i32(d == 1)
	if d == 1 {
		goto aX
	}
	af = S
aY:
	if d == 1 {
		goto aZ
	}
	ag = F
a0:
	if d != 2 {
		goto v
	}
	if V != 46 {
		goto v
	}
	cG = O + 1
	if cG < O {
		goto a1
	}
	aG = cG
a2:
	if N <= aG {
		goto w
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+312))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+304))
	at = aG
	bM = float64(100)
	bN = q
	bU = ea
	dA = eY
a3:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ab+at)+4)))
	if uint32((cH+-58)&255) < 246 {
		bz = at
		dC = bN
		bW = bU
		dD = dA
		goto a4
	}
	dB = base.F64_add(base.F64_mul(base.F64_convert_i32_u(cH+-48), bM), bN)
	bO = base.F64_div(bM, float64(10))
	bV = 1
	cI = at + 1
	if cI < at {
		goto a5
	}
	aH = cI
a6:
	if aH < N {
		at = aH
		bM = base.F64_floor(bO)
		bN = dB
		bU = bV
		dA = bO
		goto a3
	}
	bz = aH
	dC = dB
	bW = bV
	dD = bO
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dD
	if bz == aG {
		goto w
	}
	o = bz
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = 4
	j = dC
	g = af
	h = ag
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
aW:
	switch n {
	case 0:
		aY = s
		aZ = t
		a0 = S
		goto h
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
aX:
	af = I
	goto aY
aZ:
	ag = S
	goto a0
v:
	au = 4
	if V < 33 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if 121 < V {
		goto a9
	}
	switch V + -43 {
	case 0, 2:
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	case 1:
		goto i
	default:
	}
	if V != 90 {
		goto i
	}
	o = O
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = au
	j = q
	g = af
	h = ag
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
a1:
	aG = 2147483647
	goto a2
a5:
	aH = 2147483647
	goto a6
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
a9:
	if V == 122 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if V == 160 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	goto i
h:
	cJ = n + 1
	if V == 45 {
		goto ba
	}
	o = O
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = cJ
	l = aY
	f = aZ
	e = a0
	goto a
a7:
	aY = s
	aZ = S
	a0 = u
	goto h
a8:
	aY = S
	aZ = t
	a0 = u
	goto h
ba:
	cK = O + 1
	if cK < O {
		goto bb
	}
	cL = cK
bc:
	o = cL
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = cJ
	l = aY
	f = aZ
	e = a0
	goto a
bb:
	cL = 2147483647
	goto bc
an:
	ac = R + 1
	switch ae + -43 {
	case 0, 2:
		goto bd
	default:
	}
	if base.F64_eq(J, float64(0)) != 0 {
		goto x
	}
	if ae != 41 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
t:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto be
	}
	cO = 2147483647
bf:
	if base.F64_ne(ah, ah) != 0 {
		goto bg
	}
	cP = cO
bh:
	X = cP
	goto aq
be:
	cO = -2147483648
	goto bf
bg:
	cP = 0
	goto bh
u:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bi
	}
	cQ = 2147483647
bj:
	if base.F64_ne(ad, ad) != 0 {
		goto bk
	}
	cR = cQ
bl:
	av = cR
	goto as
bi:
	cQ = -2147483648
	goto bj
bk:
	cR = 0
	goto bl
au:
	dE = base.F64_convert_i32_u(aK + -1)
	goto av
aw:
	dF = dE
	goto ax
ay:
	a2 = dF
	goto az
aA:
	dG = base.F64_convert_i32_u(aK)
	goto aB
aC:
	dH = dG
	goto aD
aE:
	a3 = dH
	goto aF
aG:
	eJ = base.B2i32(T == 112)
	if d < 1 {
		goto d
	}
	if base.B2i32(T == 97)|eJ == 0 {
		goto d
	}
	if an != 2 {
		goto d
	}
	if X != 109 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	if T == 112 {
		goto bm
	}
	bP = float64(0)
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bP
	o = U
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = base.I32_trunc_sat_f64_s(bP)
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
d:
	switch T + -99 {
	case 0:
		goto bo
	default:
	case 2:
		goto bp
	case 10:
		dJ = float64(7)
		goto bq
	}
	if T == 112 {
		goto br
	}
	dI = float64(0)
bs:
	dJ = dI
bq:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = dJ
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	eb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
bt:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ed
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	a4 = eZ
bu:
	cT = 116
	cU = base.B2i32(av == cT)
	bC = base.B2i32(an == 3)
	eK = base.B2i32(X == 100)
	cV = cU & (bC & ((base.B2i32(X == 115) | eK) & base.F64_ne(a4, float64(0))))
	cW = 1
	if cV|(base.B2i32(T == 103)&bC&base.B2i32(X == 109)&cU|(base.B2i32(T == 122)&base.B2i32(an == cW)|base.B2i32(T == 117)&base.B2i32(X == cT)&(base.B2i32(an == 2)|bC&base.B2i32(av == 99)))) != cW {
		goto y
	}
	if base.I32_trunc_sat_f64_s(J)&1 == 0 {
		goto y
	}
	if cV != 0 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4607182418800017408
	dK = float64(0)
	dL = float64(1)
	o = U
	D = J
	E = B
	v = dK
	w = dK
	x = dL
	y = dL
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bm:
	bP = float64(1)
	goto bn
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4618441417868443648
	goto bt
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4617315517961601024
	a4 = float64(5)
	goto bu
br:
	dI = float64(8)
	goto bs
y:
	if base.F64_eq(J, float64(0)) != 0 {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	dM = float64(-1)
	if X == 100 {
		goto bx
	}
	bQ = a4
by:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bQ
	o = U
	D = J
	E = B
	v = float64(0)
	w = bQ
	x = dM
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bx:
	bQ = base.F64_add(a4, dM)
	goto by
bw:
	if aJ == 0 {
		o = U
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ab+U)+4)))
	if 9 < uint32((eL+-48)&255) {
		o = U
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
z:
	o = aw + 2
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bz:
	o = cZ
	D = J
	E = float64(1)
	v = float64(0)
	w = a5
	x = bR
	y = dQ
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bd:
	if d != 0 {
		goto A
	}
	if base.F64_eq(H, float64(0)) != 0 {
		goto B
	}
	if base.F64_ne(G, float64(0)) != 0 {
		goto B
	}
	if base.F64_eq(K, float64(0)) != 0 {
		goto A
	}
B:
	if base.F64_ne(J, float64(0)) != 0 {
		goto bA
	}
	o = ac
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = 0
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
A:
	if N <= ac {
		cY = ac
		dO = float64(0)
		goto bB
	}
	aL = R
	a5 = float64(0)
bC:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aL))))
	if uint32((bD+-58)&255) < 246 {
		goto bD
	}
	dN = base.F64_add(base.F64_mul(a5, float64(10)), base.F64_convert_i32_u(bD+-48))
	cX = aL + 1
	if N+cy != cX {
		aL = cX
		a5 = dN
		goto bC
	}
	cY = N
	dO = dN
bB:
	if ae == 45 {
		goto bE
	}
	dP = float64(1)
bF:
	ap = cY
	Q = dO
	a6 = dP
bG:
	c0 = ap - ac
	if 1 < uint32(c0+-3) {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	dR = base.F64_div(Q, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dR
	dS = base.F64_floor(dR)
	if base.F64_gt(Q, float64(0)) == 0 {
		goto j
	}
	if base.F64_le(Q, float64(2.147483647e+09)) == 0 {
		goto j
	}
	if base.F64_ne(Q, base.F64_trunc(Q)) != 0 {
		goto j
	}
	eM = base.I32_rem_s(base.I32_trunc_sat_f64_s(Q), int32(100))
	o = ap
	D = J
	E = B
	v = base.F64_convert_i32_s(eM)
	w = dS
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
bD:
	dQ = float64(1)
	if ae == 45 {
		goto bI
	}
	bR = dQ
bJ:
	cZ = aL + 1
	if bD == 58 {
		goto bz
	}
	ap = cZ
	Q = a5
	a6 = bR
	goto bG
bE:
	dP = float64(-1)
	goto bF
bI:
	bR = float64(-1)
	goto bJ
bH:
	if ap == ac {
		goto C
	}
	if 5 <= c0 {
		goto C
	}
	o = ap
	D = J
	E = B
	v = float64(0)
	w = Q
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
j:
	a7 = float64(100)
	ar = base.I64_reinterpret_f64(a7)
	bc = ar << 1
	if bc == 0 {
		goto D
	}
	if base.F64_ne(a7, a7) != 0 {
		goto D
	}
	ak = base.I64_reinterpret_f64(Q)
	c1 = 2047
	aM = base.I32_wrap_i64(int64(uint64(ak)>>52)) & c1
	if aM != c1 {
		goto bK
	}
D:
	dT = base.F64_mul(Q, a7)
	ay = base.F64_div(dT, dT)
e:
	o = ap
	D = J
	E = B
	v = ay
	w = dS
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bK:
	bY = ak << 1
	if uint64(bc) < uint64(bY) {
		goto bL
	}
	if bY == bc {
		goto bM
	}
	dU = Q
bN:
	ay = dU
	goto e
bL:
	bE = base.I32_wrap_i64(int64(uint64(ar)>>52)) & 2047
	if aM != 0 {
		goto bO
	}
	c2 = 0
	bZ = ak << 12
	if bZ < 0 {
		aN = c2
		goto bP
	}
	b0 = bZ
	c3 = c2
bQ:
	c4 = c3 + -1
	b1 = b0 << 1
	if -1 < b1 {
		b0 = b1
		c3 = c4
		goto bQ
	}
	aN = c4
bP:
	b2 = ak << (uint(base.I64_extend_i32_u(1-aN)) % 64)
	if bE != 0 {
		b4 = b2
		c5 = aN
		goto E
	}
	b5 = b2
	c6 = aN
bR:
	b6 = ar << 12
	if 0 <= b6 {
		goto bS
	}
	bF = 0
bT:
	bd = ar << (uint(base.I64_extend_i32_u(1-bF)) % 64)
	be = b5
	aO = c6
	aP = bF
bU:
	if aO <= aP {
		bh = be
		bG = aO
		goto F
	}
	bf = be
	c9 = aO
bV:
	bg = bf - bd
	if bg <= -1 {
		b9 = bf
		goto G
	}
	if bg != 0 {
		b9 = bg
		goto G
	}
	ay = base.F64_mul(Q, float64(0))
	goto e
bM:
	dU = base.F64_mul(Q, float64(0))
	goto bN
E:
	bd = ar&4503599627370495 | 4503599627370496
	be = b4
	aO = c5
	aP = bE
	goto bU
bO:
	b3 = ak&4503599627370495 | 4503599627370496
	if bE == 0 {
		b5 = b3
		c6 = aM
		goto bR
	}
	b4 = b3
	c5 = aM
	goto E
bS:
	b7 = b6
	c7 = 0
bW:
	c8 = c7 + -1
	b8 = b7 << 1
	if -1 < b8 {
		b7 = b8
		c7 = c8
		goto bW
	}
	bF = c8
	goto bT
F:
	bi = bh - bd
	if bi <= -1 {
		aC = bh
		goto H
	}
	if bi != 0 {
		aC = bi
		goto H
	}
	ay = base.F64_mul(Q, float64(0))
	goto e
bX:
	bh = ca
	bG = aP
	goto F
G:
	ca = b9 << 1
	da = c9 + -1
	if aP < da {
		bf = ca
		c9 = da
		goto bV
	}
	goto bX
H:
	if 4503599627370495 < uint64(aC) {
		bk = aC
		aQ = bG
		goto bY
	}
	bj = aC
	db = bG
bZ:
	dc = db + -1
	cb = bj << 1
	if uint64(bj) < 2251799813685248 {
		bj = cb
		db = dc
		goto bZ
	}
	bk = cb
	aQ = dc
bY:
	if aQ <= 0 {
		goto b0
	}
	cc = bk + -4503599627370496 | base.I64_extend_i32_u(aQ)<<52
b1:
	ay = base.F64_reinterpret_i64(cc | ak&int64(-9223372036854775807-1))
	goto e
b0:
	cc = int64(uint64(bk) >> (uint(base.I64_extend_i32_u(1-aQ)) % 64))
	goto b1
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
x:
	if ae != 40 {
		o = ac
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if !(ac < N) {
		o = ac
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	aw = R
	ax = 1
b2:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aw))))
	switch eN + -40 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
		aR = ax
	}
I:
	if N <= aw+2 {
		goto z
	}
	if aR <= 0 {
		goto z
	}
	aw = aw + 1
	ax = aR
	goto b2
b4:
	aR = ax + -1
	goto I
b3:
	dd = ax + 1
	if dd < ax {
		goto b5
	}
	de = dd
b6:
	aR = de
	goto I
b5:
	de = 2147483647
	goto b6
af:
	if bH == 0 {
		goto b7
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	az = l
	aA = f
	ai = e
	goto q
ag:
	dV = e
	goto ah
ai:
	dW = f
	goto aj
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	az = f
	aA = e
	ai = l
	goto q
ak:
	if base.F64_lt(ai, float64(100)) == 0 {
		bS = ai
		goto r
	}
	bS = base.F64_add(ai, float64(1900))
	goto r
al:
	if i < 0 {
		a9 = c
		goto J
	}
	if base.F64_gt(c, float64(12)) == 0 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
J:
	if base.F64_gt(base.F64_add(base.F64_add(h, g), j), float64(0))&base.F64_eq(a9, float64(24)) != 0 {
		goto k
	}
	if base.F64_gt(g, float64(59)) != 0 {
		goto k
	}
	if base.F64_gt(h, float64(59)) != 0 {
		goto k
	}
	if base.F64_gt(a9, float64(24)) == 0 {
		goto b9
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
b8:
	if base.F64_gt(c, float64(0)) == 0 {
		goto l
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto l
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto l
	}
	eO = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(12))
	dZ = base.F64_convert_i32_s(eO)
ca:
	a9 = base.F64_add(dZ, base.F64_convert_i32_s(i*12))
	goto J
l:
	a8 = float64(12)
	as = base.I64_reinterpret_f64(a8)
	bl = as << 1
	if bl == 0 {
		goto K
	}
	if base.F64_ne(a8, a8) != 0 {
		goto K
	}
	al = base.I64_reinterpret_f64(c)
	df = 2047
	aS = base.I32_wrap_i64(int64(uint64(al)>>52)) & df
	if aS != df {
		goto cb
	}
K:
	dX = base.F64_mul(c, a8)
	aB = base.F64_div(dX, dX)
f:
	dZ = aB
	goto ca
cb:
	cd = al << 1
	if uint64(bl) < uint64(cd) {
		goto cc
	}
	if cd == bl {
		goto cd
	}
	dY = c
ce:
	aB = dY
	goto f
cc:
	bI = base.I32_wrap_i64(int64(uint64(as)>>52)) & 2047
	if aS != 0 {
		goto cf
	}
	dg = 0
	ce = al << 12
	if ce < 0 {
		aT = dg
		goto cg
	}
	cf = ce
	dh = dg
ch:
	di = dh + -1
	cg = cf << 1
	if -1 < cg {
		cf = cg
		dh = di
		goto ch
	}
	aT = di
cg:
	ch = al << (uint(base.I64_extend_i32_u(1-aT)) % 64)
	if bI != 0 {
		cj = ch
		dj = aT
		goto L
	}
	ck = ch
	dk = aT
ci:
	cl = as << 12
	if 0 <= cl {
		goto cj
	}
	bJ = 0
ck:
	bm = as << (uint(base.I64_extend_i32_u(1-bJ)) % 64)
	bn = ck
	aU = dk
	aV = bJ
cl:
	if aU <= aV {
		bq = bn
		bK = aU
		goto M
	}
	bo = bn
	dn = aU
cm:
	bp = bo - bm
	if bp <= -1 {
		co = bo
		goto N
	}
	if bp != 0 {
		co = bp
		goto N
	}
	aB = base.F64_mul(c, float64(0))
	goto f
cd:
	dY = base.F64_mul(c, float64(0))
	goto ce
L:
	bm = as&4503599627370495 | 4503599627370496
	bn = cj
	aU = dj
	aV = bI
	goto cl
cf:
	ci = al&4503599627370495 | 4503599627370496
	if bI == 0 {
		ck = ci
		dk = aS
		goto ci
	}
	cj = ci
	dj = aS
	goto L
cj:
	cm = cl
	dl = 0
cn:
	dm = dl + -1
	cn = cm << 1
	if -1 < cn {
		cm = cn
		dl = dm
		goto cn
	}
	bJ = dm
	goto ck
M:
	br = bq - bm
	if br <= -1 {
		aD = bq
		goto O
	}
	if br != 0 {
		aD = br
		goto O
	}
	aB = base.F64_mul(c, float64(0))
	goto f
co:
	bq = cp
	bK = aV
	goto M
N:
	cp = co << 1
	do = dn + -1
	if aV < do {
		bo = cp
		dn = do
		goto cm
	}
	goto co
O:
	if 4503599627370495 < uint64(aD) {
		bt = aD
		aW = bK
		goto cp
	}
	bs = aD
	dp = bK
cq:
	dq = dp + -1
	cq = bs << 1
	if uint64(bs) < 2251799813685248 {
		bs = cq
		dp = dq
		goto cq
	}
	bt = cq
	aW = dq
cp:
	if aW <= 0 {
		goto cr
	}
	cr = bt + -4503599627370496 | base.I64_extend_i32_u(aW)<<52
cs:
	aB = base.F64_reinterpret_i64(cr | al&int64(-9223372036854775807-1))
	goto f
cr:
	cr = int64(uint64(bt) >> (uint(base.I64_extend_i32_u(1-aW)) % 64))
	goto cs
b9:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_add(aA, float64(-1))
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	ee = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	Fn735(m, b+352, b+192, b+176, b+160)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	eh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ei
	ba = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ej = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ek = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ek
	Fn562(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+352))
	dr = 1
	if base.I32_wrap_i64(bu) != dr {
		ds = dr
		goto ct
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	if bu != 1 {
		goto cu
	}
	d0 = ba
	d1 = ba
cv:
	d2 = base.F64_sub(d1, d0)
	ds = base.F64_ne(d2, d2)
ct:
	if base.I32_wrap_i64(bv) != 1 {
		dt = 1
		goto cw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	if bv != 1 {
		goto cx
	}
	d3 = bb
	d4 = bb
cy:
	d5 = base.F64_sub(d4, d3)
	dt = base.F64_ne(d5, d5)
cw:
	d6 = math.Float64frombits(uint64(0x7ff8000000000000))
	if dt|ds != 0 {
		aj = d6
		goto P
	}
	bT = base.F64_add(base.F64_mul(ba, float64(8.64e+07)), bb)
	d7 = base.F64_sub(bT, bT)
	if base.F64_ne(d7, d7) != 0 {
		aj = d6
		goto P
	}
	aj = bT
P:
	if base.F64_ne(y, float64(0)) != 0 {
		goto cz
	}
	d8 = base.F64_sub(aj, aj)
	if base.F64_eq(d8, d8) != 0 {
		goto cA
	}
	d9 = math.Float64frombits(uint64(0x7ff8000000000000))
cB:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = d9
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	et = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	Fn843(m, l0, b+16)
	a = m.M
	eV = m.ExcPending
	if eV == 0 {
		goto b
	}
c:
	return
cu:
	el = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	Fn773(m, b+352, b+80)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto c
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eo
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn773(m, b+336, b+64)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto c
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d0 = e1
	d1 = e0
	goto cv
cx:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eq
	Fn773(m, b+352, b+48)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto c
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = es
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn773(m, b+336, b+32)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto c
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d3 = e3
	d4 = e2
	goto cy
cz:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_add(aj, base.F64_mul(base.F64_mul(x, base.F64_add(base.F64_mul(w, float64(60)), v)), float64(-60000)))
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	eu = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	Fn843(m, l0, b)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto c
	}
	goto b
cA:
	e4 = Fn1978(m, aj, 0)
	a = m.M
	d9 = base.F64_sub(aj, e4)
	goto cB
}
func Fn851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, bF, A, X, ax, k, ay, bG, bH, az, aA, bI, bJ, Y, aB int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, aC, aD, aE, o, aF, Z int64
	var l, bU, bV, bW, bX, bY, p, aG, aa, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, q, b9, ca, aH, cb, cc, cd, ce, cf, aI, E, cg, ch int64
	var ci, cj, aJ, ck, cl, aK, cm, cn, ab, co, cp, cq, cr, cs, ct, n int64
	var aL, cu, cv, cw, cx, cy, aM, cz, cA, cB, cC, cD, cE, cF, cG, aN int64
	var cH, cI, cJ, cK, cL, aO, aP, cM, cN, aQ, cO int64
	var cP, b, c, r, cQ, cR, cS, aR, cT, cU, cV, aS, cW, F, cX, cY int32
	var cZ, g, aT, f, aU, c0, G, H, aV, aW, B, ac, aX, aY, ad, aZ int32
	var a0, a1, I, a2, a3, ae, J, c1, c2, c3, c4, s, c5, a4, K, a5 int32
	var c6, af, a6, t, c7, c8, c9, a7, da, a8, L, a9, db, N, O, ag int32
	var ba, bb, bc, bd, ah, dc, dd, de, df, ai, be, dg, dh, bf, di, dj int32
	var dk, aj, bg, dl, ak, dm, dn, do, P, dp, dq, dr, Q, ds, dt, bh int32
	var bi, C, du, D, u, bj, v, dv, dw, dx, bk, dy, dz, al, bl, dA int32
	var dB, bm, dC, dD, R, dE, dF, bn, bo, bp, bq, S, br, am, dG, bs int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, T, an, bt, dT, dU, dV, U, w, h, bu, ao, dW, ap, bv float64
	var aq, ar, e, as, dX, x, bw, V, i, at, au, bx, dY, by, bz, bA float64
	var bB, av, dZ, y, aw, bC, z, d0, d1, W, d2, d3, bD, bE float64
	d = 0
	cP = m.G0
	b = cP - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = c + base.I32_trunc_sat_f64_u(dR)
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cQ) < 2 {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(cR) < 2 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+cS)+8))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto L
	}
	an = base.F64_reinterpret_i64(j)
	X = 1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = an
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if cT == 0 {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cU != 0 {
		goto N
	}
M:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ax
d:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bH
	az = 4675809536559284224
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aA
	Fn1182(m, b+880, b+608, b+592)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+880))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+888))
	aB = Y & 4294967295
	if aB != 0 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(bt) != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if F&-129 == 67 {
		goto h
	}
	if F < 6 {
		goto h
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dT) == 0) != 0 {
		goto h
	}
	if F != 33 {
		goto O
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	Fn851(m, b+880, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	dU = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dU))
Q:
	m.G0 = b + 896
	return
b:
	Fn1983(m, 42, 7248)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if j&4398046511104 == 0 {
		goto R
	}
	aR = b + 880
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	dS = *(*float64)(unsafe.Add(a, uint32(b)+880))
	T = dS
	A = bF
S:
	if A == 0 {
		goto b
	}
	if A != 7 {
		an = T
		X = A
		goto r
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto b
	}
	an = T
	X = A
	goto r
R:
	T = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	A = int64(uint64(j)>>43) & 255
	goto S
N:
	cV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+cV)))
	if k == 0 {
		ay = 0
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = ay
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = ay
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		aS = b + 880
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
a:
	return
h:
	Fn1983(m, 42, 31784)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1983(m, 42, 52728)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1983(m, 42, 52800)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1983(m, 42, 52848)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1983(m, 42, 52920)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1983(m, 42, 31784)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1983(m, 42, 53136)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1983(m, 42, 53056)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1983(m, 42, 52976)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if aB != 6 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	bO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	Fn1291(m, b+768, b+576, b+560, b+544)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
	aC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	g = base.I32_wrap_i64(aC)
	if g&-129 == 67 {
		goto i
	}
	if g < 6 {
		goto i
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aT = base.I32_trunc_sat_f64_u(dV)
	if base.B2i32(g == 7)&base.B2i32(aT == 0) != 0 {
		goto i
	}
	f = c + aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU != -1 {
		I = aU
		goto t
	}
	U = float64(0)
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c+(c0-G)+-4)))
	if H < 0 {
		h = U
		goto e
	}
	if 83 <= uint32(g) {
		goto Z
	}
	B = 1
k:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < ac {
		goto aa
	}
	if H < G {
		h = U
		goto e
	}
	w = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(B)))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ad = base.I32_trunc_sat_f64_s(w)
ab:
	if ad < 0 {
		h = U
		goto e
	}
	aZ = ad
ac:
	h = base.F64_convert_i32_u(aZ)
e:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto v
	}
	I = base.I32_trunc_sat_f64_s(h)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	bu = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bu
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[6]))))
	ae = a2 * 12
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	if uint32(c1) <= uint32(J) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7]))) = J + a3
	c2 = *(*int32)(unsafe.Add(a, _consts[9]))
	c3 = 72
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(J)>>4)))) = uint8(c3)
	s = J
ae:
	c5 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = a4 + s
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	a5 = s + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, a4+a5, int32(0), int32(32))
	aD = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	aE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	ao = float64(0)
	Fn1125(m, b+880, b+528, b+512, b+496)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+880))
	af = base.I32_trunc_sat_f64_u(dW)
	ap = base.F64_convert_i32_u(af)
	bv = float64(0)
	if I != 0 {
		goto af
	}
	aq = bv
ag:
	if base.F64_lt(aq, float64(0)) != 0 {
		goto ah
	}
	ar = aq
ai:
	if base.F64_gt(ar, float64(0)) == 0 {
		goto aj
	}
	e = float64(0)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = e
	switch g + -67 {
	case 0:
		goto w
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto al
	case 5:
		goto am
	case 14:
		goto an
	default:
	}
	if g == 195 {
		goto w
	}
al:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	Fn647(m, b+880, b+416, b+400)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b4
l:
	au = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ai = base.I32_wrap_i64(q)
	if ai == 5 {
		goto x
	}
	if ai == 67 {
		goto x
	}
	if ai != 195 {
		goto U
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = au
	be = *(*int32)(unsafe.Add(a, uint32(c+af)+8))
	if be == 0 {
		goto y
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	dg = Fn590(m, b+384)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(dg)
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	cb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cf
	bf = Fn591(m, b+368, b+352, b+336)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if bf == -1 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+be+bf<<2)))
	if dj != 0 {
		goto V
	}
y:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = au
	aI = 11
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	cg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ch
	Fn845(m, b+864, b+320, b+304, b+288)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	Fn2067(m, b+880, s, b+272)
	a = m.M
	bx = base.F64_add(e, float64(1))
	if base.F64_lt(bx, ar) != 0 {
		e = bx
		goto ak
	}
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if aj&-129 == 67 {
		z = ao
		goto m
	}
	if aj < 6 {
		z = ao
		goto m
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(aj == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dY) == 0) != 0 {
		z = ao
		goto m
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cj
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aJ
	bg = base.I32_wrap_i64(aJ)
	if bg == 7 {
		goto z
	}
	if bg != 33 {
		goto ao
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	Fn782(m, b+880, b+256)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(aK+-1) {
		goto ap
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bz = float64(0)
	y = base.F64_convert_i32_u(base.F64_gt(by, bz) | base.F64_lt(by, bz) ^ 1)
f:
	aw = float64(0)
	if base.F64_gt(y, aw)|base.F64_lt(y, aw) != 0 {
		goto aq
	}
	bC = float64(1)
ar:
	z = bC
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if Q&-129 == 67 {
		goto j
	}
	if Q < 6 {
		goto j
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(Q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d0) == 0) != 0 {
		goto j
	}
	if Q != 33 {
		goto as
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	Fn851(m, b+880, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
at:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bh = base.I32_trunc_sat_f64_u(d1)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(c+s)))
	C = c + bh
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	if du == 0 {
		bs = bi
		goto au
	}
	D = 0
	W = float64(0)
	u = bi
av:
	if -1 < D {
		v = D
		goto aw
	}
	if base.F64_gt(W, float64(0)) != 0 {
		goto ax
	}
	bj = 0
ay:
	v = bj
aw:
	if 2147483646 < uint32(v) {
		goto A
	}
	if base.F64_ne(W, base.F64_convert_i32_u(v)) != 0 {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(dv) <= uint32(v) {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(dw) <= uint32(v) {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+dx+v<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
o:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cA
aA:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	Fn664(m, b+720, b+144, b+128)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ap
	al = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c+af)+8))
	if bl == al {
		R = al
		goto B
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	dA = Fn590(m, b+112)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(dA)
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	cH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	bm = Fn591(m, b+96, b+80, b+64)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if bm == -1 {
		R = al
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c+bl+bm<<2)))
	R = base.B2i32(dD != 0)
B:
	aO = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	cM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn662(m, b+880, b+48, b+32, 378559351)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aQ
	cO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cO
	if base.I32_wrap_i64(aQ) != 2 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+728))
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if dF|base.I32_trunc_sat_f64_u(d2) == 0 {
		goto p
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(d3) != 0 {
		goto p
	}
	if R == 0 {
		goto Y
	}
	bn = -2147483648
	if u == bn {
		goto aB
	}
	bo = u + -1
aC:
	S = bo
C:
	br = D + 1
	if br < D {
		goto aD
	}
	am = br
aE:
	bD = base.F64_convert_i32_s(am)
	dG = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(bD, base.F64_convert_i32_u(dG)) != 0 {
		D = am
		W = bD
		u = S
		goto av
	}
	bs = S
au:
	bE = float64(0)
	if base.F64_gt(z, bE)|base.F64_lt(z, bE) != 0 {
		goto aF
	}
	if bs != 0 {
		goto W
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	goto Q
O:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	Fn669(m, b+880, b+16, 3)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto P
Z:
	if !(85 <= uint32(g)) {
		B = 2
		goto k
	}
	if !(87 <= uint32(g)) {
		B = 4
		goto k
	}
	if g == 90 {
		goto aG
	}
	aV = 8
aH:
	if g == 89 {
		goto aI
	}
	aW = aV
aJ:
	B = aW
	goto k
aG:
	aV = 4
	goto aH
aI:
	aW = 2
	goto aJ
u:
	if base.F64_lt(w, float64(0)) != 0 {
		goto aK
	}
	aX = 2147483647
aL:
	if base.F64_ne(w, w) != 0 {
		goto aM
	}
	aY = aX
aN:
	ad = aY
	goto ab
aa:
	if ac*B+G <= H {
		aZ = ac
		goto ac
	}
	h = U
	goto e
aK:
	aX = -2147483648
	goto aL
aM:
	aY = 0
	goto aN
v:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aO
	}
	a0 = 2147483647
aP:
	if base.F64_ne(h, h) != 0 {
		goto aQ
	}
	a1 = a0
aR:
	I = a1
	goto t
aO:
	a0 = -2147483648
	goto aP
aQ:
	a1 = 0
	goto aR
ad:
	c4 = Fn1985(m, a3, 72)
	a = m.M
	s = c4
	goto ae
af:
	aq = bu
	goto ag
ah:
	ar = bv
	goto ai
w:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b8
	Fn688(m, b+752, b+480, b+464)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto l
an:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto D
	}
	L = base.I32_trunc_sat_f64_u(e)
aS:
	bw = float64(0)
	aG = 0
	if base.F64_ne(e, base.F64_convert_i32_u(L)) != 0 {
		aa = aG
		at = bw
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 != -1 {
		ah = a9
		goto F
	}
	V = float64(0)
	db = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c+(db-N)+-4)))
	if O < 0 {
		i = V
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < ag {
		goto aT
	}
	if O < N {
		i = V
		goto g
	}
	ba = O - N
	if 0 <= ba {
		bb = ba
		goto G
	}
	i = V
g:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto H
	}
	ah = base.I32_trunc_sat_f64_s(i)
F:
	if uint32(ah) <= uint32(L) {
		aa = aG
		at = bw
		goto E
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c+dc+L)+4)))
	aa = 1
	at = base.F64_convert_i32_u(dd)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = at
	goto l
am:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto I
	}
	t = base.I32_trunc_sat_f64_u(e)
aU:
	if 2147483646 < uint32(t) {
		goto J
	}
	if base.F64_ne(e, base.F64_convert_i32_u(t)) != 0 {
		goto J
	}
	as = float64(0)
	Z = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(c7) <= uint32(t) {
		p = Z
		x = as
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(c8) <= uint32(t) {
		p = Z
		x = as
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+c9+t<<3)))
	if l == 0 {
		p = Z
		x = as
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto aV
	}
	p = 1
	x = base.F64_reinterpret_i64(l)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = x
	goto l
I:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aW
	}
	a6 = 0
aX:
	t = a6
	goto aU
aW:
	a6 = -1
	goto aX
K:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+880))
	p = bY
	x = dX
	goto c
J:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	Fn647(m, b+880, b+448, b+432)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto K
aV:
	if l&4398046511104 != 0 {
		a7 = b + 880
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto K
	}
	p = int64(uint64(l)>>43) & 255
	x = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto c
D:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aY
	}
	a8 = 0
aZ:
	L = a8
	goto aS
aY:
	a8 = -1
	goto aZ
G:
	i = base.F64_convert_i32_u(bb)
	goto g
aT:
	if O < ag+N {
		i = V
		goto g
	}
	bb = ag
	goto G
H:
	if base.F64_lt(i, float64(0)) != 0 {
		goto a0
	}
	bc = 2147483647
a1:
	if base.F64_ne(i, i) != 0 {
		goto a2
	}
	bd = bc
a3:
	ah = bd
	goto F
a0:
	bc = -2147483648
	goto a1
a2:
	bd = 0
	goto a3
z:
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dZ))+4)))
	y = base.F64_convert_i32_u(dr & 1)
	goto f
ao:
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	Fn653(m, b+864, b+224)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if dq != 7 {
		y = float64(0)
		goto f
	}
	goto z
ap:
	if base.B2i32(aK == 0) != 0 {
		y = base.F64_convert_i32_u(int32(1))
		goto f
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	ak = b + 240
	ab = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if ab != 1 {
		goto a4
	}
	bA = *(*float64)(unsafe.Add(a, uint32(ak)))
	bB = float64(0)
	P = base.F64_gt(bA, bB) | base.F64_lt(bA, bB)
q:
	y = base.F64_convert_i32_u(base.B2i32(P == 0))
	goto f
a4:
	av = *(*float64)(unsafe.Add(a, uint32(ak)))
	if ab&-129 == 67 {
		dm = 0
		dn = *(*int32)(unsafe.Add(a, _consts[1]))
		do = *(*int32)(unsafe.Add(a, uint32(dn+base.I32_trunc_sat_f64_u(av))))
		P = base.B2i32(do != dm)
		goto q
	}
	if ab == 4 {
		P = base.F64_ne(av, float64(0))
		goto q
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(av) != 0)
	goto q
aq:
	bC = aw
	goto ar
as:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ct
	Fn669(m, b+880, b+208, 3)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto at
ax:
	bj = -1
	goto ay
n:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aM
	goto o
A:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = W
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aL
	cu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	cw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cw
	Fn647(m, b+880, b+176, b+160)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cy
	goto aA
az:
	if n&4398046511104 != 0 {
		bk = b + 880
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
p:
	if base.F64_ne(z, float64(0)) != 0 {
		S = u
		goto C
	}
	if R == 0 {
		goto X
	}
	bp = -2147483648
	if u == bp {
		goto a5
	}
	bq = u + -1
a6:
	S = bq
	goto C
aB:
	bo = bn
	goto aC
a5:
	bq = bp
	goto a6
aD:
	am = 2147483647
	goto aE
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c6, c7, c8, c9, da, db, bd, aD, dc, dd, be, bf, aE, bg, aF int64
	var bh, bi, T, bj, bk, bl, de, df, dg, bm, aG, dh, di, bn, bo, aH int64
	var bp, aI, bq, br, U, bs, bt, bu, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, bv, dt, du, dv, dw, dx, dy, dz, dA, bw, dB, bx, V, dC int64
	var dD, dE, by, W, dF, dG, dH, bz, bA, dI, dJ, bB, X, dK, dL, dM int64
	var bC, Y, dN, dO, dP, bD, bE, Z, dQ, dR, bF, bG, bH, bI, dS, dT int64
	var bJ, bK, dU, dV, dW, dX, dY, dZ, bL, bM, bN, d0, d1, bO, bP, d2 int64
	var d3, d4, d5, aa, d6, d7, bQ, d8, ab, d9, ea, bR, eb, ac, ec, ed int64
	var bS, bT, bU, ee, ef, bV, bW, eg, eh, ei, ej, bX, bY, ek, el, em int64
	var en, eo, ep int64
	var eq, b, r, s, e, bZ, g, h, aJ, b0, J, t, u, b1, v, aK int32
	var er, b2, b3, ad, b4, aL, b5, b6, b7, o, es, w, K, et, eu, ev int32
	var aM, ew, ae, aN, x, ex, ey, ez, eA, eB, aO, eC, eD, eE, eF, b8 int32
	var af, aP, y, eG, eH, eI, eJ, eK, z, L, eL, eM, eN, aQ, eO, ag int32
	var aR, A, eP, eQ, eR, eS, eT, aS, eU, eV, eW, eX, N, eY, b9, ca int32
	var aT, cb, eZ, cc, cd, e0, aU, d, ce, cf, aV, cg, O, B, c, aW int32
	var aX, e1, ch, p, e2, ci, P, e3, C, ah, cj, e4, ck, aY, aZ, a0 int32
	var e5, cl, D, Q, a1, e6, e7, cm, cn, a2, co, f, cp, e8, E, e9 int32
	var fa, cq, R, ai, F, fb, fc, cr, a3, aj, fd, ak, al, cs, am, an int32
	var ct, fe, cu, cv, a4, ao, ff, fg, fh, fi, G, cw, cx, ap, cy, fj int32
	var fk, aq, cz, cA, cB, fl, fm, cC, fn, fo, fp, ar, fq, fr, a5, as int32
	var cD, at, au, cE, fs, cF, cG, a6, av, ft, fu, fv, fw, k, cH, cI int32
	var aw, cJ, cK, cL, a7, ax, fx, fy, fz, fA, H, fB, cM, ay, cN, a8 int32
	var cO, az, cP, cQ, cR, cS, a9, aA, fC, fD, fE, fF, I, fG, cT, aB int32
	var cU, ba, cV, fH, fI, fJ, fK int32
	var fL, fM, cW, cX, fN, l, cY, cZ, bb, c0, c1, c2, fO, n, fP, S float64
	var i, q, c3, bc, aC, fQ, c4, c5, fR, fS float64
	_, _, _, _, _, _, _ = eu, eC, eF, eM, eU, eX, eY
	j = 0
	eq = m.G0
	b = eq - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(fL)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	fM = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	if h == 67 {
		goto w
	}
	cW = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cW
	aJ = base.I32_trunc_sat_f64_u(fM)
	b0 = 2147483647
	if uint32(aJ) < uint32(b0) {
		goto y
	}
	J = b0
z:
	t = r + J
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	b1 = g & 144
	if b1 != 0 {
		goto A
	}
	cX = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cX
	if b1 == 0 {
		goto C
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c7
C:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c9
	v = r + bZ
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	b4 = (ad+e)<<3 + 1536
	aL = *(*int32)(unsafe.Add(a, _consts[90]))
	if aL < b4 {
		goto D
	}
	fN = *(*float64)(unsafe.Add(a, _consts[91]))
	cZ = fN
E:
	*(*int32)(unsafe.Add(a, _consts[92])) = base.I32_trunc_sat_f64_u(cZ)
	if u < l4+b3 {
		goto b
	}
	aT = bZ + 40
	if g&32 == 0 {
		goto F
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dn
	cb = Fn1093(m, aT, J, u, b+800, b+784, g, e, ad, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if cb == -1 {
		goto b
	}
	ai = l4
	F = cb
k:
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = ai
	if g&33 == fb {
		cr = ai
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	fc = *(*int32)(unsafe.Add(a, _consts[93]))
	cr = fc
G:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dA
	Fn858(m, b+1104, b+704, b+688, cr, F, e)
	a = m.M
	switch l3 + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	a3 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[92]))
	fd = *(*int32)(unsafe.Add(a, _consts[93]))
	ak = e + 1
	if a3 < ak {
		goto J
	}
	al = a3
K:
	cs = 4
	if cs < al {
		goto L
	}
	am = cs
M:
	if 16777217 <= al {
		goto N
	}
	an = am << 3
	ct = an + 16
	if uint32(ct) < 8193 {
		goto O
	}
	fe = Fn1985(m, ct, 72)
	a = m.M
	G = fe
l:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = cx + G
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = am
	cy = G + 16
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3
	if an == cw {
		goto P
	}
	base.MemoryFill(m, cx+cy, int32(0), an)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(G)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bw
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	c3 = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	bc = base.F64_convert_i32_s(F)
	aC = base.F64_convert_i32_s(fd)
	if h != 195 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bc
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dE
	Fn1145(m, b+944, b+624, b+608, b+592)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
R:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn2067(m, b+1104, base.I32_trunc_sat_f64_u(fQ), b+576)
	a = m.M
	if e == 0 {
		goto S
	}
	aq = r + aj
	cz = e
T:
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cA == -1 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if cB == -1 {
		goto m
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	c4 = base.F64_convert_i32_s(cB)
	c5 = base.F64_convert_i32_s(cA)
	if h != 195 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c4
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dM
	Fn1145(m, b+944, b+496, b+480, b+464)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
V:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn2067(m, b+1104, base.I32_trunc_sat_f64_u(fR), b+448)
	a = m.M
W:
	cC = cz + -1
	if cC != 0 {
		aq = aq + 8
		cz = cC
		goto T
	}
S:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	Fn653(m, b+1104, b+432)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aC
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fS))
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	bG = 4674235035908308992
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bH
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	Fn946(m, b+1104, b+416, b+400, b+384, 14)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bJ = 4674239433954820096
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	dU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dX
	Fn946(m, b+1104, b+368, b+352, b+336, 14)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dZ
	if ar != 0 {
		goto X
	}
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bL
Y:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	bP = 4674243832001331200
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bP
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bO
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	Fn946(m, b+1104, b+288, b+272, b+256, 14)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if g&64 == 0 {
		goto Z
	}
	a5 = 0
	if a5 < ak {
		goto aa
	}
	as = a5
ab:
	cD = 4
	if cD < as {
		goto ac
	}
	at = cD
ad:
	if 16777217 <= as {
		goto ae
	}
	au = at << 3
	cE = au + 16
	if uint32(cE) < 8193 {
		goto af
	}
	fs = Fn1985(m, cE, 72)
	a = m.M
	k = fs
n:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cI + k
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	cJ = k + 16
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5
	if au == cH {
		goto ag
	}
	base.MemoryFill(m, cI+cJ, int32(0), au)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(k)
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[6]))))
	a7 = cK * 12
	ax = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	fx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[8])))
	if uint32(fx) <= uint32(ax) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7]))) = ax + cL
	fy = *(*int32)(unsafe.Add(a, _consts[9]))
	fz = 72
	*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(ax)>>4)))) = uint8(fz)
	H = ax
ai:
	fB = 0
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = cM + H
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 4
	cN = H + 16
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	base.MemoryFill(m, cM+cN, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d6
	a8 = b + 1104
	Fn2067(m, a8, H, b+240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn2067(m, a8, H, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	Fn2067(m, a8, k, b+208)
	a = m.M
	if e == 0 {
		goto aj
	}
	cO = e
	az = r + aj
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if cP == -1 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if cQ == -1 {
		goto o
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[6]))))
	a9 = cR * 12
	aA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8])))
	if uint32(fC) <= uint32(aA) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7]))) = aA + cS
	fD = *(*int32)(unsafe.Add(a, _consts[9]))
	fE = 72
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(aA)>>4)))) = uint8(fE)
	I = aA
am:
	fG = 0
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cT + I
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 4
	cU = I + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	base.MemoryFill(m, cT+cU, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cP)
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	ba = b + 1104
	Fn2067(m, ba, I, b+176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ea
	Fn2067(m, ba, I, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(I)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	Fn2067(m, ba, k, b+144)
	a = m.M
an:
	cV = cO + -1
	if cV != 0 {
		cO = cV
		az = az + 8
		goto ak
	}
aj:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	Fn653(m, b+1024, b+128)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if ar != 0 {
		goto ao
	}
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bS
p:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	bW = 4674243832001331200
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	Fn946(m, b+1104, b+80, b+64, b+48, 14)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bX = 4674248230047842304
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	ek = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	Fn946(m, b+1104, b+32, b+16, b, 14)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
Z:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
d:
	m.G0 = b + 1120
	return
w:
	cW = float64(1)
	goto x
y:
	J = aJ
	goto z
A:
	cX = float64(1)
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	if aL != 0 {
		goto ap
	}
	l = float64(1024)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = l
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b7 = base.I32_trunc_sat_f64_s(l)
ar:
	o = b7
as:
	if o < b4 {
		o = o << 1
		goto as
	}
	if uint32(o) < 8193 {
		goto at
	}
	es = m.G0
	w = es - 32
	m.G0 = w
	K = o
r:
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	if et != 0 {
		goto au
	}
	Fn1987(m)
	a = m.M
	goto r
ap:
	l = base.F64_convert_i32_s(aL)
	goto aq
q:
	if base.F64_lt(l, float64(0)) != 0 {
		goto av
	}
	b5 = 2147483647
aw:
	if base.F64_ne(l, l) != 0 {
		goto ax
	}
	b6 = b5
ay:
	b7 = b6
	goto ar
av:
	b5 = -2147483648
	goto aw
ax:
	b6 = 0
	goto ay
e:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = o
	b9 = 2147483647
	if uint32(N) < uint32(b9) {
		goto az
	}
	ca = b9
aA:
	cY = base.F64_convert_i32_u(ca)
	*(*float64)(unsafe.Add(a, _consts[91])) = cY
	cZ = cY
	goto E
at:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[95]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[6]))))
	aP = b8 * 12
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	eG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[8])))
	if uint32(eG) <= uint32(y) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7]))) = y + af
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[9]))
	eJ = 254
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(y)>>4)))) = uint8(eJ)
	if af == eH {
		N = y
		goto e
	}
	base.MemoryFill(m, r+y, int32(0), af)
	N = y
	goto e
aC:
	N = aO
	goto e
aD:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = eD
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	de = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(de) >> 20)
	eE = *(*int32)(unsafe.Add(a, _consts[98]))
	eF = Fn1957(m, eE, 33561946, w)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = w + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7]))) = x + ae
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	ez = -2
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(x)>>4)))) = uint8(ez)
	if ae == 0 {
		aO = x
		goto h
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eB+x, eA, ae)
	aO = x
	goto h
au:
	eu = 0
	da = *(*int64)(unsafe.Add(a, _consts[99]))
	db = *(*int64)(unsafe.Add(a, _consts[100]))
	bd = da + db
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	dc = *(*int64)(unsafe.Add(a, _consts[102]))
	if dc < 51 {
		aF = aD
		goto aF
	}
	dd = *(*int64)(unsafe.Add(a, _consts[103]))
	be = dd << 1
	bf = 134217728
	if be < bf {
		goto aG
	}
	aE = bf
aH:
	if aD < aE {
		goto aI
	}
	bg = aD
aJ:
	aF = bg
aF:
	bh = 134217728
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(bi) < uint64(bh) {
		goto aK
	}
	T = 0
aL:
	bj = 1048576
	if uint64(bj) < uint64(T) {
		goto aM
	}
	bk = bj
aN:
	if uint64(T) < uint64(aF) {
		goto aO
	}
	bl = aF
aP:
	if bd < bl {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn2006(m, bd)
	a = m.M
aQ:
	if uint32(K) < 8193 {
		goto aR
	}
	ev = Fn2007(m, K, 0)
	a = m.M
	aO = ev
	goto h
aG:
	aE = be
	goto aH
aI:
	bg = aE
	goto aJ
aK:
	T = int64(uint64(bh-bi) >> 2)
	goto aL
aM:
	bk = T
	goto aN
aO:
	bl = bk
	goto aP
aR:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[95]))))
	ew = Fn2005(m, aM)
	a = m.M
	if ew == 0 {
		goto aD
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[6]))))
	aN = aM * 12
	x = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	ex = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[8])))
	if uint32(ex) <= uint32(x) {
		K = ae
		goto r
	}
	goto aE
aB:
	eK = m.G0
	z = eK - 32
	m.G0 = z
	L = af
s:
	eL = *(*int32)(unsafe.Add(a, _consts[2]))
	if eL != 0 {
		goto aS
	}
	Fn1987(m)
	a = m.M
	goto s
aT:
	N = aS
	goto e
aU:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eV
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	dj = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(dj) >> 20)
	eW = *(*int32)(unsafe.Add(a, _consts[98]))
	eX = Fn1957(m, eW, 33561946, z)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = z + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7]))) = A + ag
	eQ = *(*int32)(unsafe.Add(a, _consts[9]))
	eR = -2
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(A)>>4)))) = uint8(eR)
	if ag == 0 {
		aS = A
		goto i
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eT+A, eS, ag)
	aS = A
	goto i
aS:
	eM = 0
	df = *(*int64)(unsafe.Add(a, _consts[99]))
	dg = *(*int64)(unsafe.Add(a, _consts[100]))
	bm = df + dg
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	dh = *(*int64)(unsafe.Add(a, _consts[102]))
	if dh < 51 {
		aI = aG
		goto aW
	}
	di = *(*int64)(unsafe.Add(a, _consts[103]))
	bn = di << 1
	bo = 134217728
	if bn < bo {
		goto aX
	}
	aH = bo
aY:
	if aG < aH {
		goto aZ
	}
	bp = aG
a0:
	aI = bp
aW:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(br) < uint64(bq) {
		goto a1
	}
	U = 0
a2:
	bs = 1048576
	if uint64(bs) < uint64(U) {
		goto a3
	}
	bt = bs
a4:
	if uint64(U) < uint64(aI) {
		goto a5
	}
	bu = aI
a6:
	if bm < bu {
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn2006(m, bm)
	a = m.M
a7:
	if uint32(L) < 8193 {
		goto a8
	}
	eN = Fn2007(m, L, 0)
	a = m.M
	aS = eN
	goto i
aX:
	aH = bn
	goto aY
aZ:
	bp = aH
	goto a0
a1:
	U = int64(uint64(bq-br) >> 2)
	goto a2
a3:
	bt = U
	goto a4
a5:
	bu = bt
	goto a6
a8:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[95]))))
	eO = Fn2005(m, aQ)
	a = m.M
	if eO == 0 {
		goto aU
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[6]))))
	aR = aQ * 12
	A = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[8])))
	if uint32(eP) <= uint32(A) {
		L = ag
		goto s
	}
	goto aV
az:
	ca = N
	goto aA
b:
	if g&33 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
a9:
	switch l3 + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
F:
	if g&4 != 0 {
		goto t
	}
	if b2&255 != 1 {
		goto t
	}
	if l4 != 0 {
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dr
	cc = 0
	cd = Fn1093(m, aT, J, u, b+736, b+720, g, e, ad, cc)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if cd != -1 {
		ai = cc
		F = cd
		goto k
	}
	goto b
a:
	return
t:
	aU = b2 & 255
	if aU != 2 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	n = float64(2)
bd:
	d = u - b3
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aV = base.I32_trunc_sat_f64_s(n)
be:
	if d < l4 {
		goto b
	}
	cg = v + 8
	O = t + 4
	B = d + 1
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	c = l4
	S = n
bf:
	switch aV + -2 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	if aV != 1 {
		f = c
		q = S
		goto c
	}
	if c == 0 {
		f = c
		q = S
		goto c
	}
	if d < c {
		goto b
	}
	Q = c
	a1 = t + 2 + c<<1
bi:
	if h != 67 {
		goto bj
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	i = base.F64_convert_i32_u(e6)
bk:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto v
	}
	a2 = base.I32_trunc_sat_f64_s(i)
bl:
	switch a2 + -10 {
	case 0, 3:
		f = Q
		q = i
		goto c
	case 1, 2:
		goto bm
	default:
	}
	if uint32(a2+-8232) < 2 {
		f = Q
		q = i
		goto c
	}
bm:
	co = Q + 1
	if B != co {
		Q = co
		a1 = a1 + 2
		goto bi
	}
	goto b
bc:
	if aU == 1 {
		goto bn
	}
	bb = float64(0)
bo:
	if er&255 != 0 {
		goto bp
	}
	c0 = float64(3)
bq:
	if h == 67 {
		goto br
	}
	c1 = float64(3)
bs:
	if aU == 3 {
		goto bt
	}
	c2 = bb
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = c2
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ds
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bv
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	n = fO
	goto bd
bn:
	bb = float64(1)
	goto bo
bp:
	c0 = bb
	goto bq
br:
	c1 = c0
	goto bs
bt:
	c2 = c1
	goto bu
u:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bv
	}
	ce = 2147483647
bw:
	if base.F64_ne(n, n) != 0 {
		goto bx
	}
	cf = ce
by:
	aV = cf
	goto be
bv:
	ce = -2147483648
	goto bw
bx:
	cf = 0
	goto by
c:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dw
	cp = Fn1093(m, aT, J, u, b+768, b+752, g, e, ad, f)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if cp == -1 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = q
	ai = f
	F = cp
	goto k
bh:
	if h == 67 {
		goto bA
	}
	if d < c {
		D = c
		goto f
	}
	ah = c
bB:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O+ah))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(cj)>>3)))))
	if int32(uint32(e4)>>(uint(cj&7)%32))&1 != 0 {
		D = ah
		goto f
	}
	ck = ah + 1
	if B != ck {
		ah = ck
		goto bB
	}
bC:
	D = B
f:
	if d < D {
		goto b
	}
	f = D
	q = S
	goto c
bg:
	if h != 67 {
		goto bD
	}
	if d < c {
		C = c
		goto g
	}
	aW = c
	aX = O + c<<1
bE:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if e1 == aK {
		C = aW
		goto g
	}
	ch = aW + 1
	if B != ch {
		aW = ch
		aX = aX + 2
		goto bE
	}
bF:
	C = B
g:
	if C <= d {
		f = C
		q = S
		goto c
	}
	goto b
bD:
	p = c
bG:
	if d < p+3 {
		goto bH
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O+p)))
	ci = e2 ^ aK*16843009
	if (ci^-1)&(ci+-16843009)&-2139062144 == 0 {
		p = p + 4
		goto bG
	}
bH:
	if !(p <= d) {
		C = p
		goto g
	}
	P = p
bI:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	if aK == e3 {
		C = P
		goto g
	}
	if P < d {
		P = P + 1
		goto bI
	}
	goto bF
bA:
	if d < c {
		D = c
		goto f
	}
	aY = c
	aZ = O + c<<1
bJ:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if 255 < uint32(a0) {
		goto bK
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(a0)>>3)))))
	if int32(uint32(e5)>>(uint(a0&7)%32))&1 != 0 {
		D = aY
		goto f
	}
bK:
	cl = aY + 1
	if B != cl {
		aY = cl
		aZ = aZ + 2
		goto bJ
	}
	goto bC
bj:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+3+Q))))
	i = base.F64_convert_i32_u(e7)
	goto bk
v:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bL
	}
	cm = 2147483647
bM:
	if base.F64_ne(i, i) != 0 {
		goto bN
	}
	cn = cm
bO:
	a2 = cn
	goto bl
bL:
	cm = -2147483648
	goto bM
bN:
	cn = 0
	goto bO
bz:
	E = f + 1
	if base.F64_ne(fP, float64(0)) != 0 {
		goto bP
	}
	R = E
j:
	if R <= d {
		c = R
		S = q
		goto bf
	}
	goto b
bP:
	if !(E < u) {
		R = E
		goto j
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(t+E<<1)+4)))
	if e9&64512 != 56320 {
		R = E
		goto j
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(t+f<<1)+4)))
	if fa&64512 == 55296 {
		goto bQ
	}
	cq = E
bR:
	R = cq
	goto j
bQ:
	cq = f + 2
	goto bR
bb:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto d
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(F)
	goto d
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
J:
	al = ak
	goto K
L:
	am = al
	goto M
N:
	Fn2052(m, base.I64_extend_i32_u(am))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+23)>>3))+uint32(_consts[95]))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[6]))))
	a4 = cu * 12
	ao = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	ff = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[8])))
	if !(uint32(ff) <= uint32(ao)) {
		*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7]))) = ao + cv
		fg = *(*int32)(unsafe.Add(a, _consts[9]))
		fh = 72
		*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(ao)>>4)))) = uint8(fh)
		G = ao
		goto l
	}
	fi = Fn1985(m, cv, 72)
	a = m.M
	G = fi
	goto l
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bc
	by = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = by
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dH
	Fn1186(m, b+944, b+672, b+656, b+640)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto R
m:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	Fn2067(m, b+1104, G, b+560)
	a = m.M
	goto W
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c4
	bC = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bC
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	Fn1186(m, b+944, b+544, b+528, b+512)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto V
X:
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bN
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	Fn856(m, b+1008, ar, aj, b+320, h, b+304)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto Y
aa:
	as = ak
	goto ab
ac:
	at = as
	goto ad
ae:
	Fn2052(m, base.I64_extend_i32_u(at))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+23)>>3))+uint32(_consts[95]))))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF<<1)+uint32(_consts[6]))))
	a6 = cF * 12
	av = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7])))
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8])))
	if !(uint32(ft) <= uint32(av)) {
		*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7]))) = av + cG
		fu = *(*int32)(unsafe.Add(a, _consts[9]))
		fv = 72
		*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(av)>>4)))) = uint8(fv)
		k = av
		goto n
	}
	fw = Fn1985(m, cG, 72)
	a = m.M
	k = fw
	goto n
ah:
	fA = Fn1985(m, cL, 72)
	a = m.M
	H = fA
	goto ai
o:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn2067(m, b+1104, k, b+192)
	a = m.M
	goto an
al:
	fF = Fn1985(m, cS, 72)
	a = m.M
	I = fF
	goto am
ao:
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn856(m, b+1008, ar, aj, b+112, h, b+96)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bz, bA, dq, dr, ds, dt, du, ap, dv, dw, dx, bB, aq, dy, dz, bC int64
	var bD, ar, bE, as, bF, bG, H, bH, bI, bJ, dA, dB, dC, bK, at, dD int64
	var dE, bL, bM, au, bN, av, bO, bP, I, bQ, bR, bS, dF, bT, J, dG int64
	var dH, dI, dJ, k, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, aw, bU, dX, dY, dZ, d0, bV, d1, d2, d3, bW, bX, bY, ax, d4 int64
	var d5, d6, d7, K, d8, d9, ea, eb, bZ, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, b0, el, em, en, L, eo, ep, eq, er, b1, es, N, et, eu int64
	var ev, ew, b2, ex, ey, ez, b3, b4, eA, eB, eC, eD, l, b5, eE, eF int64
	var b6, eG, eH, eI, O, eJ, eK, eL, eM, b7, eN, P, eO, eP, eQ, eR int64
	var b8, eS int64
	var eT, b, b9, eU, eV, eW, n, ay, o, ca, cb, cc, eX, p, y, eY int32
	var eZ, e0, az, e1, cd, aA, Q, e2, e3, ce, e4, e5, e6, e7, cf, cg int32
	var aB, R, e8, e9, fa, ch, fb, q, z, fc, fd, fe, aC, ff, ci, aD int32
	var S, fg, fh, cj, fi, fj, fk, fl, r, ck, cl, aE, aF, T, U, V int32
	var fm, cm, fn, cn, fo, fp, aG, aH, co, aI, aJ, cp, fq, cq, s, cr int32
	var fr, cs, fs, ct, ft, cu, cv, aK, W, fu, fv, fw, fx, c, fy, cw int32
	var X, cx, cy, fz, Y, Z, aL, aM, aN, cz, cA, fA, cB, fB, aO, aa int32
	var ab, aP, aQ, aR, cC, cD, fC, fD, aS, fE, cE, fF, aT, cF, cG, cH int32
	var fG, fH, ac, ad, aU, aV, aW, cI, cJ, fI, cK, fJ, aX, ae, aY, h int32
	var i, cL, fK, af, ag, A, cM, cN, B, aZ, cO, cP, a0, cQ, cR, cS int32
	var e, cT, cU, a1, a2, a3, fL, cV, a4, cW, fM, fN, fO, fP, fQ, cX int32
	var cY, cZ, a5, a6, C, ah, a7, fR, fS, c0, t, ai, a8, a9, ba, c1 int32
	var c2, fT, fU, bb, fV, bc, bd, c3, be, fW, bf, bg, c4, c5, c6, c7 int32
	var c8, D, E, F, G, bh, fX, fY, fZ, f0, c9, da, db, f1, dc, dd int32
	var bi, f2, de, u, aj, bj, bk, bl, df, dg, f3, f4, bm, f5, dh, bn int32
	var di, bo, ak, bp, f6, f, dj, v, al, bq, br, bs, dk, dl, f7, f8 int32
	var bt, f9 int32
	var ga, gb, gc, bu, bv, bw, dm, bx, dn, by, do, am, g, w, gd, ge float64
	var an, x, d, gf, gg, gh, j, gi, gj, dp, gk, gl, gm, gn, ao, gp float64
	var gq, gr, gs float64
	_, _, _, _, _, _ = eZ, e4, e7, fd, fi, fl
	bz = 0
	eT = m.G0
	b = eT - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = base.I32_wrap_i64(bA)
	switch b9 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6:
		goto p
	case 7:
		goto O
	default:
	}
	if b9 == 67 {
		J = bA
		goto g
	}
p:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dq&4294967167 != 67 {
		goto P
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ds
Q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	dv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dv
	if base.I32_wrap_i64(ap) != 195 {
		J = ap
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(gb)
	o = *(*int32)(unsafe.Add(a, uint32(n+ay)))
	ca = o << 1
	cb = ca + 6
	if uint32(cb) < 8193 {
		goto R
	}
	cc = 67
	eX = m.G0
	p = eX - 32
	m.G0 = p
	y = cb
q:
	eY = *(*int32)(unsafe.Add(a, _consts[2]))
	if eY != 0 {
		goto S
	}
	Fn1987(m)
	a = m.M
	goto q
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s&-129 == 67 {
		goto c
	}
	if s < 6 {
		goto c
	}
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gc) != cr) == cr {
		goto c
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dJ
	Fn570(m, b+960, b+688, b+672)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+960))
	k = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if k == 1 {
		goto h
	}
	if base.I32_wrap_i64(k) != 6 {
		goto T
	}
	cs = base.I32_trunc_sat_f64_u(bu)
	if cs != 67944 {
		ct = cs
		goto r
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	Fn929(m, l0, b+96, b+80, b+64)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
i:
	m.G0 = b + 976
	return
O:
	ga = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ga) != 0 {
		goto p
	}
	Fn1983(m, 42, 40680)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1983(m, 42, 40680)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
P:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	Fn566(m, b+960, b+704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto Q
j:
	*(*int32)(unsafe.Add(a, uint32(n+r))) = o
	if o == 0 {
		goto s
	}
	ck = o & 3
	if uint32(o) < 4 {
		aH = 0
		goto U
	}
	cl = 0
	aE = r
	aF = ay
V:
	T = n + aE
	U = 4
	V = n + aF
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(V+U))))
	*(*uint16)(unsafe.Add(a, uint32(T+U))) = uint16(fm)
	cm = 6
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	*(*uint16)(unsafe.Add(a, uint32(T+cm))) = uint16(fn)
	cn = 8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(V+cm))))
	*(*uint16)(unsafe.Add(a, uint32(T+cn))) = uint16(fo)
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(V+7))))
	*(*uint16)(unsafe.Add(a, uint32(T+10))) = uint16(fp)
	aG = cl + U
	if o&-4 != aG {
		cl = aG
		aE = aE + cn
		aF = aF + U
		goto V
	}
	if ck == 0 {
		goto s
	}
	aH = aG
U:
	co = 4
	aI = aH + ay + n + co
	aJ = r + aH<<1 + n + co
	cp = ck
W:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(fq)
	cq = cp + -1
	if cq != 0 {
		aI = aI + 1
		aJ = aJ + 2
		cp = cq
		goto W
	}
s:
	bT = 67
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bT
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(r)
	J = bT
	goto g
R:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ca+13)>>3))+uint32(_consts[95]))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[6]))))
	aB = cf * 12
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[7])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[8])))
	if uint32(e8) <= uint32(R) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[7]))) = R + cg
	e9 = *(*int32)(unsafe.Add(a, _consts[9]))
	fa = 67
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(R)>>4)))) = uint8(fa)
	r = R
	goto j
Y:
	r = ce
	goto j
Z:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = e5
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	dA = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(dA) >> 20)
	e6 = *(*int32)(unsafe.Add(a, _consts[98]))
	e7 = Fn1957(m, e6, 33561946, p)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7]))) = Q + cd
	e3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(Q)>>4)))) = uint8(cc)
	ce = Q
	goto t
S:
	eZ = 0
	dw = *(*int64)(unsafe.Add(a, _consts[99]))
	dx = *(*int64)(unsafe.Add(a, _consts[100]))
	bB = dw + dx
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	dy = *(*int64)(unsafe.Add(a, _consts[102]))
	if dy < 51 {
		as = aq
		goto ab
	}
	dz = *(*int64)(unsafe.Add(a, _consts[103]))
	bC = dz << 1
	bD = 134217728
	if bC < bD {
		goto ac
	}
	ar = bD
ad:
	if aq < ar {
		goto ae
	}
	bE = aq
af:
	as = bE
ab:
	bF = 134217728
	bG = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(bG) < uint64(bF) {
		goto ag
	}
	H = 0
ah:
	bH = 1048576
	if uint64(bH) < uint64(H) {
		goto ai
	}
	bI = bH
aj:
	if uint64(H) < uint64(as) {
		goto ak
	}
	bJ = as
al:
	if bB < bJ {
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn2006(m, bB)
	a = m.M
am:
	if uint32(y) < 8193 {
		goto an
	}
	e0 = Fn2007(m, y, cc)
	a = m.M
	ce = e0
	goto t
ac:
	ar = bC
	goto ad
ae:
	bE = ar
	goto af
ag:
	H = int64(uint64(bF-bG) >> 2)
	goto ah
ai:
	bI = H
	goto aj
ak:
	bJ = bI
	goto al
an:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[95]))))
	e1 = Fn2005(m, az)
	a = m.M
	if e1 == 0 {
		goto Z
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[6]))))
	aA = az * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[8])))
	if uint32(e2) <= uint32(Q) {
		y = cd
		goto q
	}
	goto aa
X:
	ch = 67
	fb = m.G0
	q = fb - 32
	m.G0 = q
	z = cg
u:
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	if fc != 0 {
		goto ao
	}
	Fn1987(m)
	a = m.M
	goto u
ap:
	r = cj
	goto j
aq:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fj
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	dF = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(dF) >> 20)
	fk = *(*int32)(unsafe.Add(a, _consts[98]))
	fl = Fn1957(m, fk, 33561946, q)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7]))) = S + ci
	fh = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(S)>>4)))) = uint8(ch)
	cj = S
	goto v
ao:
	fd = 0
	dB = *(*int64)(unsafe.Add(a, _consts[99]))
	dC = *(*int64)(unsafe.Add(a, _consts[100]))
	bK = dB + dC
	at = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	dD = *(*int64)(unsafe.Add(a, _consts[102]))
	if dD < 51 {
		av = at
		goto as
	}
	dE = *(*int64)(unsafe.Add(a, _consts[103]))
	bL = dE << 1
	bM = 134217728
	if bL < bM {
		goto at
	}
	au = bM
au:
	if at < au {
		goto av
	}
	bN = at
aw:
	av = bN
as:
	bO = 134217728
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if uint64(bP) < uint64(bO) {
		goto ax
	}
	I = 0
ay:
	bQ = 1048576
	if uint64(bQ) < uint64(I) {
		goto az
	}
	bR = bQ
aA:
	if uint64(I) < uint64(av) {
		goto aB
	}
	bS = av
aC:
	if bK < bS {
		goto aD
	}
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn2006(m, bK)
	a = m.M
aD:
	if uint32(z) < 8193 {
		goto aE
	}
	fe = Fn2007(m, z, ch)
	a = m.M
	cj = fe
	goto v
at:
	au = bL
	goto au
av:
	bN = au
	goto aw
ax:
	I = int64(uint64(bO-bP) >> 2)
	goto ay
az:
	bR = I
	goto aA
aB:
	bS = bR
	goto aC
aE:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[95]))))
	ff = Fn2005(m, aC)
	a = m.M
	if ff == 0 {
		goto aq
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[6]))))
	aD = aC * 12
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[8])))
	if uint32(fg) <= uint32(S) {
		z = ci
		goto u
	}
	goto ar
aF:
	Fn1983(m, 42, 40744)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[6]))))
	aK = cu * 12
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[7])))
	fu = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[8])))
	if uint32(fu) <= uint32(W) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[7]))) = W + cv
	fv = *(*int32)(unsafe.Add(a, _consts[9]))
	fw = 72
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(W)>>4)))) = uint8(fw)
	c = W
aH:
	fy = 0
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	X = cw + c
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	cx = c + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, cw+cx, int32(0), int32(32))
	bv = base.F64_convert_i32_u(c)
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bU = aw & 4294967295
	if bU != 0 {
		goto aI
	}
	cy = base.I32_trunc_sat_f64_u(bw)
	if cy == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if cy == 0 {
		goto aK
	}
aL:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d0
	Fn740(m, b+960, b+656)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
aM:
	dm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if 9218868437227405311 < base.I64_reinterpret_f64(dm)&9223372036854775807 {
		am = float64(0)
		goto aN
	}
	bx = base.F64_trunc(dm)
	dn = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(bx, base.F64_mul(base.F64_trunc(base.F64_mul(bx, float64(2.3283064365386963e-10))), dn)), bx)
	if base.F64_lt(by, float64(0)) != 0 {
		goto aO
	}
	do = by
aP:
	am = do
aN:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = am
	if s != 0 {
		w = am
		goto w
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = Z + c
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(aM) <= uint32(Y) {
		aO = Z
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(aN) <= uint32(Y) {
		aO = Z
		goto x
	}
	if uint32(aM) < uint32(aN) {
		goto aQ
	}
	cz = aN
aR:
	cA = (cz - Y) << 3
	if cA == 0 {
		goto aS
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cB = 0
	base.MemoryFill(m, Z+fA+cB, cB, cA)
aS:
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = fB
x:
	*(*int32)(unsafe.Add(a, uint32(aO+c))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	goto i
h:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	Fn1298(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto i
r:
	if k != 7 {
		goto h
	}
	if ct == 0 {
		goto c
	}
	goto h
T:
	if k == 0 {
		goto c
	}
	ct = base.I32_trunc_sat_f64_u(bu)
	goto r
aG:
	fx = Fn1985(m, cv, 72)
	a = m.M
	c = fx
	goto aH
y:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d7
	if base.F64_ne(w, float64(0)) != 0 {
		goto aT
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = ad + c
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aV) <= uint32(ac) {
		aX = ad
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(aW) <= uint32(ac) {
		aX = ad
		goto z
	}
	if uint32(aV) < uint32(aW) {
		goto aU
	}
	cI = aW
aV:
	cJ = (cI - ac) << 3
	if cJ == 0 {
		goto aW
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cK = 0
	base.MemoryFill(m, ad+fI+cK, cK, cJ)
aW:
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = fJ
z:
	*(*int32)(unsafe.Add(a, uint32(aX+c))) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aX:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d5
	Fn566(m, b+960, b+640)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto y
l:
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	fG = *(*int32)(unsafe.Add(a, uint32(cH+c)+4))
	*(*int64)(unsafe.Add(a, uint32(cH+fG))) = ax
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto i
m:
	ax = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
aY:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aZ:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a0:
	ax = base.I64_extend_i32_u(cG) | -2212217395085312
	goto l
a1:
	bW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bW) {
		goto a2
	}
	bX = bW
a3:
	ax = bX
	goto l
w:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1&4294967167 != 67 {
		goto aX
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	goto y
k:
	aa = 1
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = ab + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(aa) {
		aS = ab
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(aa) {
		aS = ab
		goto B
	}
	if uint32(aQ) < uint32(aR) {
		goto a4
	}
	cC = aR
a5:
	cD = (cC - aa) << 3
	if cD == 0 {
		goto a6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, ab+fC+8, int32(0), cD)
a6:
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = fD
B:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = aa
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = J + -1
	if 3 < uint64(bV) {
		goto m
	}
	switch base.I32_wrap_i64(bV) {
	default:
		goto a1
	case 1, 2:
		goto m
	case 3:
		goto aY
	}
C:
	w = float64(4.294967295e+09)
	goto w
aJ:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s == 0 {
		goto k
	}
	goto C
aK:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s != 0 {
		goto C
	}
	goto k
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if bU != 1 {
		goto aL
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dY
	goto aM
aO:
	do = base.F64_add(by, dn)
	goto aP
aQ:
	cz = aM
	goto aR
a4:
	cC = aQ
	goto a5
a2:
	bX = 9221120237041090560
	goto a3
A:
	fE = 0
	cE = Fn1963(m, fE, 4)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = cE + fF
	bY = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(g, float64(0))
	if uint64(bY) < 4294967296 {
		goto a7
	}
	cF = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cF
	cG = cE
	goto a0
a7:
	cF = 1
	goto a8
aT:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	gd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = ae + base.I32_trunc_sat_f64_u(gd)
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = ae + base.I32_trunc_sat_f64_u(ge)
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL != -1 {
		e = cL
		goto D
	}
	an = float64(0)
	fK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+(fK-af)+-4)))
	if ag < 0 {
		d = an
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= A {
		goto a9
	}
	B = 1
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < aZ {
		goto ba
	}
	if ag < af {
		d = an
		goto e
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ag-af), base.F64_convert_i32_u(B)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto E
	}
	a0 = base.I32_trunc_sat_f64_s(x)
bb:
	if a0 < 0 {
		d = an
		goto e
	}
	cQ = a0
bc:
	d = base.F64_convert_i32_u(cQ)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto F
	}
	e = base.I32_trunc_sat_f64_s(d)
D:
	switch e {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if e <= h {
		goto bf
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ez
	Fn2067(m, b+960, c, b+112)
	a = m.M
	gm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gm)
b:
	dj = 0
	if dj < f {
		goto bg
	}
	v = dj
bh:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = al + c
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(br) <= uint32(v) {
		bt = al
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(bs) <= uint32(v) {
		bt = al
		goto G
	}
	if uint32(br) < uint32(bs) {
		goto bi
	}
	dk = bs
bj:
	dl = (dk - v) << 3
	if dl == 0 {
		goto bk
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	base.MemoryFill(m, al+f7+v<<3, int32(0), dl)
bk:
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = f8
G:
	*(*int32)(unsafe.Add(a, uint32(bt+c))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aU:
	cI = aV
	goto aV
a9:
	if !(85 <= uint32(A)) {
		B = 2
		goto n
	}
	if !(87 <= uint32(A)) {
		B = 4
		goto n
	}
	if A == 90 {
		goto bl
	}
	cM = 8
bm:
	if A == 89 {
		goto bn
	}
	cN = cM
bo:
	B = cN
	goto n
bl:
	cM = 4
	goto bm
bn:
	cN = 2
	goto bo
E:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bp
	}
	cO = 2147483647
bq:
	if base.F64_ne(x, x) != 0 {
		goto br
	}
	cP = cO
bs:
	a0 = cP
	goto bb
ba:
	if aZ*B+af <= ag {
		cQ = aZ
		goto bc
	}
	d = an
	goto e
bp:
	cO = -2147483648
	goto bq
br:
	cP = 0
	goto bs
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bt
	}
	cR = 2147483647
bu:
	if base.F64_ne(d, d) != 0 {
		goto bv
	}
	cS = cR
bw:
	e = cS
	goto D
bt:
	cR = -2147483648
	goto bu
bv:
	cS = 0
	goto bw
be:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW == 67 {
		goto bx
	}
	if cW != 195 {
		goto by
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if fM < 1 {
		goto bz
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	j = base.F64_convert_i32_u(fN)
bA:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto H
	}
	cZ = base.I32_trunc_sat_f64_s(j)
bB:
	if 1 <= h {
		goto bC
	}
	be = 0
	dp = float64(0)
bD:
	if base.F64_gt(w, base.F64_convert_i32_s(be)) == 0 {
		f = be
		goto b
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(h)
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	ew = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = et
	Fn1186(m, b+960, b+400, b+384, b+368)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	ex = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	Fn2067(m, b+960, c, b+352)
	a = m.M
	gl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gl)
	goto b
bd:
	cT = 0
	if h < 1 {
		f = cT
		goto b
	}
	if base.F64_gt(w, float64(0)) == 0 {
		f = cT
		goto b
	}
	cU = 0
	a1 = cU
	a2 = cU
bE:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a1)
	a3 = a1 + 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a3)
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	eb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	Fn1186(m, b+960, b+624, b+608, b+592)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gf = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ec
	Fn2067(m, b+960, c, b+576)
	a = m.M
	if h <= a3 {
		goto bF
	}
	cV = a2 + 1
	if cV < a2 {
		goto bG
	}
	a4 = cV
bH:
	if base.F64_gt(w, base.F64_convert_i32_s(a4)) != 0 {
		a1 = a3
		a2 = a4
		goto bE
	}
bF:
	gg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gg)
	goto b
bG:
	a4 = 2147483647
	goto bH
I:
	gh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = gh
	goto bA
bx:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ek
	Fn567(m, b+960, b+560, b+544)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto I
by:
	Fn1983(m, 42, 40744)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eg
	Fn585(m, b+960, b+528, b+512)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto I
H:
	if base.F64_lt(j, float64(0)) != 0 {
		goto bI
	}
	cX = 2147483647
bJ:
	if base.F64_ne(j, j) != 0 {
		goto bK
	}
	cY = cX
bL:
	cZ = cY
	goto bB
bI:
	cX = -2147483648
	goto bJ
bK:
	cY = 0
	goto bL
bC:
	a5 = 0
	a6 = aY + 4
	C = a5
	ah = a5
	a7 = a5
bM:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if cZ != fR {
		bc = C
		bd = a7
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(C)
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	el = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	fS = Fn2086(m, b+496, b+480)
	a = m.M
	if 1 < uint32(fS) {
		goto bN
	}
	c0 = 0
	if c0 < C {
		goto bO
	}
	t = c0
bP:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = ai + c
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(a9) <= uint32(t) {
		bb = ai
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(ba) <= uint32(t) {
		bb = ai
		goto K
	}
	if uint32(a9) < uint32(ba) {
		goto bQ
	}
	c1 = ba
bR:
	c2 = (c1 - t) << 3
	if c2 == 0 {
		goto bS
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	base.MemoryFill(m, ai+fT+t<<3, int32(0), c2)
bS:
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = fU
K:
	*(*int32)(unsafe.Add(a, uint32(bb+c))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
bT:
	be = bc
	dp = base.F64_convert_i32_s(bd)
	goto bD
J:
	c3 = ah + 1
	if c3 < h {
		a6 = a6 + 2
		C = bc
		ah = c3
		a7 = bd
		goto bM
	}
	goto bT
bN:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ah)
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	er = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	Fn1186(m, b+960, b+464, b+448, b+432)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	Fn2067(m, b+960, c, b+416)
	a = m.M
	gj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bc = base.I32_trunc_sat_f64_s(gj)
	bd = ah + 1
	goto J
bO:
	t = C
	goto bP
bQ:
	c1 = a9
	goto bR
bf:
	bf = 0
	bg = h - e
	if bg < bf {
		ak = bf
		bp = bf
		goto o
	}
	c4 = 1
	if c4 < e {
		goto bU
	}
	c5 = c4
bV:
	c6 = 4
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = c7
	E = c7
bW:
	F = E
bX:
	if 1 <= e {
		goto bY
	}
	bi = E
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(D)
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	eG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	f2 = Fn2086(m, b+272, b+256)
	a = m.M
	if 1 < uint32(f2) {
		goto b0
	}
	de = 0
	if de < D {
		goto b1
	}
	u = de
b2:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = aj + c
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(bk) <= uint32(u) {
		bm = aj
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(bl) <= uint32(u) {
		bm = aj
		goto L
	}
	if uint32(bk) < uint32(bl) {
		goto b3
	}
	df = bl
b4:
	dg = (df - u) << 3
	if dg == 0 {
		goto b5
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	base.MemoryFill(m, aj+f3+u<<3, int32(0), dg)
b5:
	f4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = f4
L:
	*(*int32)(unsafe.Add(a, uint32(bm+c))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
o:
	if base.F64_gt(w, base.F64_convert_i32_s(ak)) == 0 {
		f = ak
		goto b
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(h)
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	eR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	Fn1186(m, b+960, b+176, b+160, b+144)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	eS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eS
	Fn2067(m, b+960, c, b+128)
	a = m.M
	gs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gs)
	goto b
bU:
	c5 = e
	goto bV
b6:
	ak = D
	bp = E
	goto o
f:
	di = F + 1
	if di < F {
		goto b7
	}
	bo = di
b8:
	if bo <= bg {
		F = bo
		goto bX
	}
	goto b6
bY:
	if base.B2i32(c8|128 == 195) == 0 {
		goto aF
	}
	G = 0
	bh = aY + c6 + F<<1
b9:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if c8 != 195 {
		goto ca
	}
	b3 = 1
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if fY <= G {
		l = b3
		ao = math.Float64frombits(uint64(0x7ff8000000000000))
		goto M
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+c6+G))))
	l = b3
	ao = base.F64_convert_i32_u(fZ)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ao
	c9 = fX & 65535
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(c9)
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b5
	eE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eF
	da = Fn2088(m, b+304, b+288)
	a = m.M
	if da != 2 {
		dc = da
		goto cb
	}
	if base.I32_wrap_i64(l) == 2 {
		goto f
	}
	if l&4294967167 != 67 {
		goto f
	}
	if c9 != 0 {
		goto f
	}
	db = base.I32_trunc_sat_f64_u(ao)
	if db == 0 {
		goto cc
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae+db)))
	dc = base.B2i32(f1 == 0)
cb:
	if dc == 0 {
		goto f
	}
cc:
	dd = G + 1
	if c5 != dd {
		G = dd
		bh = bh + 2
		goto b9
	}
	bi = F
	goto bZ
ca:
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(G)
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eA
	Fn567(m, b+960, b+336, b+320)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gn = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = eD
	ao = gn
	goto M
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bv
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(E)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bi)
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	eM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	Fn1186(m, b+960, b+240, b+224, b+208)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	eN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	Fn2067(m, b+960, c, b+192)
	a = m.M
	gq = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dh = base.I32_trunc_sat_f64_s(gq)
	bn = bi + e
	if bn <= bg {
		D = dh
		E = bn
		goto bW
	}
	ak = dh
	bp = bn
	goto o
b1:
	u = D
	goto b2
b3:
	df = bk
	goto b4
b7:
	bo = 2147483647
	goto b8
bg:
	v = f
	goto bh
bi:
	dk = br
	goto bj
}
func Fn1325(m *base.Module) {
	a := m.M
	var ar, b, as, at, w, au, x, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, c, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, D, E, C, y, a0, a1, a2, a3, z int32
	var a4, F, a5, G, a6, a7, a8, a9, ba, bb int32
	var h, H, I, bc, bd, i, J, K, be, bf, j, L, N, bg, bh, k int64
	var O, P, bi, bj, l, Q, R, bk, bl, n, S, T, bm, bn, o, U int64
	var V, bo, bp, A, d, e, W, X, Y, bq, br, p, Z, aa, bs, bt int64
	var q, ab, ac, bu, bv, ad, f, ae, af, bw, bx, r, ag, ah, B, g int64
	var by, bz, ai, bA, bB, bC, s, aj, ak, bD, bE, t, al, am, bF, bG int64
	var u, an, ao, bH, bI, v, ap, aq, bJ, bK int64
	_, _, _, _, _, _, _, _, _, _, _ = aw, ay, aC, aE, aH, aJ, aN, aR, aT, aV, aX
	ar = m.G0
	b = ar - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+1648)) < 131073 {
		goto b
	}
	Fn465(m, b+1648)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = w
	*(*int32)(unsafe.Add(a, _consts[14])) = w
	*(*int32)(unsafe.Add(a, _consts[107])) = w
	*(*int32)(unsafe.Add(a, _consts[108])) = w
	*(*int32)(unsafe.Add(a, _consts[109])) = w
	*(*int32)(unsafe.Add(a, _consts[110])) = w
	*(*int32)(unsafe.Add(a, _consts[111])) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h
	H = 4658287719259045888
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H
	Fn1129(m, b+1632, b+800, b+784, b+768)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = 0
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[55])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[56])) = bd
	*(*int32)(unsafe.Add(a, _consts[112])) = x
	*(*int32)(unsafe.Add(a, _consts[113])) = x
	*(*int32)(unsafe.Add(a, _consts[114])) = x
	*(*int32)(unsafe.Add(a, _consts[115])) = x
	*(*int32)(unsafe.Add(a, _consts[15])) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i
	J = 4661357555723796480
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	Fn1129(m, b+1632, b+752, b+736, b+720)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	be = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[49])) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[50])) = bf
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	L = 4679498398070472704
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	Fn1129(m, b+1632, b+704, b+688, b+672)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[116])) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[117])) = bh
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	O = 4662729746235260928
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = O
	Fn1129(m, b+1632, b+656, b+640, b+624)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[118])) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[119])) = bj
	*(*int32)(unsafe.Add(a, _consts[120])) = aA
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l
	Q = 4663336676653793280
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	Fn1129(m, b+1632, b+608, b+592, b+576)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[121])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[122])) = bl
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = n
	S = 4679571515593719808
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	Fn1129(m, b+1632, b+560, b+544, b+528)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[51])) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[52])) = bn
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	U = 4679574814128603136
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	Fn1129(m, b+1632, b+512, b+496, b+480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = 0
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[53])) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[54])) = bp
	A = 2
	*(*int64)(unsafe.Add(a, _consts[123])) = A
	d = 0
	*(*int64)(unsafe.Add(a, _consts[124])) = d
	e = 1
	*(*int64)(unsafe.Add(a, _consts[125])) = e
	*(*int64)(unsafe.Add(a, _consts[126])) = d
	*(*int64)(unsafe.Add(a, _consts[127])) = A
	*(*int64)(unsafe.Add(a, _consts[128])) = d
	*(*int64)(unsafe.Add(a, _consts[129])) = e
	*(*int64)(unsafe.Add(a, _consts[130])) = d
	*(*int64)(unsafe.Add(a, _consts[131])) = d
	*(*int64)(unsafe.Add(a, _consts[132])) = e
	*(*int64)(unsafe.Add(a, _consts[133])) = d
	*(*int64)(unsafe.Add(a, _consts[134])) = e
	*(*int32)(unsafe.Add(a, _consts[135])) = c
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	*(*int32)(unsafe.Add(a, _consts[137])) = c
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	*(*int32)(unsafe.Add(a, _consts[139])) = c
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	*(*int32)(unsafe.Add(a, _consts[142])) = c
	*(*int32)(unsafe.Add(a, _consts[143])) = c
	*(*int32)(unsafe.Add(a, _consts[144])) = c
	*(*int64)(unsafe.Add(a, _consts[145])) = e
	*(*int64)(unsafe.Add(a, _consts[146])) = d
	*(*int64)(unsafe.Add(a, _consts[147])) = e
	*(*int64)(unsafe.Add(a, _consts[148])) = d
	*(*int64)(unsafe.Add(a, _consts[149])) = e
	*(*int64)(unsafe.Add(a, _consts[150])) = d
	*(*int64)(unsafe.Add(a, _consts[151])) = e
	*(*int64)(unsafe.Add(a, _consts[152])) = d
	*(*int64)(unsafe.Add(a, _consts[153])) = e
	*(*int64)(unsafe.Add(a, _consts[154])) = d
	*(*int32)(unsafe.Add(a, _consts[155])) = c
	*(*int32)(unsafe.Add(a, _consts[156])) = c
	*(*int32)(unsafe.Add(a, _consts[157])) = c
	*(*int32)(unsafe.Add(a, _consts[158])) = c
	*(*int32)(unsafe.Add(a, _consts[159])) = c
	*(*int32)(unsafe.Add(a, _consts[160])) = 1
	*(*int64)(unsafe.Add(a, _consts[161])) = e
	*(*int64)(unsafe.Add(a, _consts[162])) = d
	*(*int32)(unsafe.Add(a, _consts[163])) = c
	*(*int32)(unsafe.Add(a, _consts[164])) = c
	*(*int64)(unsafe.Add(a, _consts[165])) = e
	*(*int64)(unsafe.Add(a, _consts[166])) = d
	*(*int64)(unsafe.Add(a, _consts[167])) = e
	*(*int64)(unsafe.Add(a, _consts[168])) = d
	*(*int32)(unsafe.Add(a, _consts[169])) = c
	*(*int32)(unsafe.Add(a, _consts[170])) = c
	*(*int64)(unsafe.Add(a, _consts[171])) = e
	*(*int64)(unsafe.Add(a, _consts[172])) = d
	*(*int32)(unsafe.Add(a, _consts[173])) = c
	*(*int32)(unsafe.Add(a, _consts[174])) = c
	*(*int64)(unsafe.Add(a, _consts[175])) = e
	*(*int64)(unsafe.Add(a, _consts[176])) = d
	*(*int64)(unsafe.Add(a, _consts[177])) = e
	*(*int64)(unsafe.Add(a, _consts[178])) = d
	*(*int64)(unsafe.Add(a, _consts[179])) = e
	*(*int64)(unsafe.Add(a, _consts[180])) = d
	*(*int32)(unsafe.Add(a, _consts[181])) = c
	*(*int64)(unsafe.Add(a, _consts[182])) = A
	*(*int64)(unsafe.Add(a, _consts[183])) = d
	*(*int64)(unsafe.Add(a, _consts[184])) = e
	*(*int64)(unsafe.Add(a, _consts[185])) = d
	*(*int64)(unsafe.Add(a, _consts[186])) = A
	*(*int64)(unsafe.Add(a, _consts[187])) = d
	*(*int64)(unsafe.Add(a, _consts[188])) = e
	*(*int64)(unsafe.Add(a, _consts[189])) = d
	*(*int32)(unsafe.Add(a, _consts[190])) = c
	*(*int32)(unsafe.Add(a, _consts[191])) = c
	*(*int32)(unsafe.Add(a, _consts[192])) = c
	*(*int32)(unsafe.Add(a, _consts[193])) = c
	*(*int64)(unsafe.Add(a, _consts[194])) = e
	*(*int64)(unsafe.Add(a, _consts[195])) = d
	*(*int32)(unsafe.Add(a, _consts[196])) = c
	*(*int32)(unsafe.Add(a, _consts[197])) = c
	*(*int32)(unsafe.Add(a, _consts[198])) = c
	*(*int64)(unsafe.Add(a, _consts[199])) = e
	*(*int64)(unsafe.Add(a, _consts[200])) = d
	*(*int32)(unsafe.Add(a, _consts[201])) = c
	*(*int64)(unsafe.Add(a, _consts[202])) = e
	*(*int64)(unsafe.Add(a, _consts[203])) = d
	*(*int64)(unsafe.Add(a, _consts[94])) = e
	*(*int64)(unsafe.Add(a, _consts[91])) = d
	*(*int32)(unsafe.Add(a, _consts[204])) = c
	*(*int32)(unsafe.Add(a, _consts[90])) = c
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	*(*int32)(unsafe.Add(a, _consts[93])) = c
	*(*int64)(unsafe.Add(a, _consts[205])) = 72
	*(*int64)(unsafe.Add(a, _consts[206])) = 4697255029822717952
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	X = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = X
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	Fn744(m, b+1632, b+464, b+448, b+432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[207])) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[208])) = br
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p
	Z = 4674569287443152896
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	Fn1129(m, b+1632, b+416, b+400, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[209])) = -1
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[210])) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[211])) = bt
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = q
	ab = 4674904638489624576
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	Fn1129(m, b+1632, b+368, b+352, b+336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[105])) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[104])) = bv
	ad = 1
	*(*int64)(unsafe.Add(a, _consts[212])) = ad
	f = 0
	*(*int64)(unsafe.Add(a, _consts[213])) = f
	*(*int64)(unsafe.Add(a, _consts[214])) = ad
	*(*int64)(unsafe.Add(a, _consts[215])) = f
	*(*int32)(unsafe.Add(a, _consts[216])) = -1
	*(*int64)(unsafe.Add(a, _consts[217])) = 2
	*(*int64)(unsafe.Add(a, _consts[218])) = f
	*(*int64)(unsafe.Add(a, _consts[219])) = f
	*(*int64)(unsafe.Add(a, _consts[220])) = f
	*(*int32)(unsafe.Add(a, _consts[221])) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ae
	af = 4676608881512677376
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	Fn1129(m, b+1632, b+320, b+304, b+288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[222])) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[223])) = bx
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	ag = 4676876062838226944
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn1129(m, b+1632, b+272, b+256, b+240)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	B = 195
	*(*int64)(unsafe.Add(a, _consts[224])) = B
	g = 0
	*(*int64)(unsafe.Add(a, _consts[225])) = g
	*(*int64)(unsafe.Add(a, _consts[226])) = B
	*(*int64)(unsafe.Add(a, _consts[227])) = g
	*(*int64)(unsafe.Add(a, _consts[228])) = 1
	*(*int64)(unsafe.Add(a, _consts[229])) = g
	by = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[230])) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[231])) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int32)(unsafe.Add(a, _consts[232])) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	ai = 4677080572000993280
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ai
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn1129(m, b+1632, b+224, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[233])) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[234])) = bC
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = s
	aj = 4677086069559132160
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn1129(m, b+1632, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[235])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[236])) = bE
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	al = 4677100363210293248
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn1129(m, b+1632, b+128, b+112, b+96)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[237])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[238])) = bG
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	an = 4677105860768432128
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn1129(m, b+1632, b+80, b+64, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[239])) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[240])) = bI
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	ap = 4677111358326571008
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn1129(m, b+1632, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[241])) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[242])) = bK
	D = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[6]))))
	C = D * 12
	y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	if uint32(a0) <= uint32(y) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = y + E
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = 37
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(y)>>4)))) = uint8(a2)
	z = y
d:
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a4+z))) = aZ
	F = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	G = a5 + z + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(F)
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a6+z)+4)) = 1
	Fn522(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn523(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn524(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn384(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn850(m, b+1632)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		m.G0 = b + 3696
		return
	}
a:
	return
c:
	a3 = Fn1985(m, E, 37)
	a = m.M
	z = a3
	goto d
}
