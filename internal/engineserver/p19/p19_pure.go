package p19

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p18"
	"math"
	"unsafe"
)

func Fn79(m *base.Module, l0 int32, l1 int32, l2 float64) {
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
	Fn390(m, b+576)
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
	Fn489(m, b+432, b)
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
	Fn1167(m, b+560, b+416)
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
	Fn489(m, b+432, b+400)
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
	Fn1167(m, b+432, b+384)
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
	Fn489(m, b+432, b+368)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aa = b + 432
	goto k
q:
	Fn1758(m, 42, 68032)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1758(m, 42, 68032)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1758(m, 42, 68032)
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
	Fn1175(m, b+544, b+352, b+336)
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
	Fn489(m, b+432, b+320)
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
	Fn1175(m, b+512, b+304, b+288)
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
	Fn489(m, b+432, b+272)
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
	Fn1175(m, b+480, b+256, b+240)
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
	Fn489(m, b+432, b+224)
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
	Fn1175(m, b+448, b+208, b+192)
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
	Fn489(m, b+432, b+176)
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
	Fn1175(m, b+432, b+160, b+144)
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
	Fn489(m, b+432, b+128)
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
	Fn1175(m, b+432, b+112, b+96)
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
	Fn489(m, b+432, b+80)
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
	Fn1175(m, b+432, b+64, b+48)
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
	Fn489(m, b+432, b+32)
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
	Fn1167(m, b+432, b+16)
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
func Fn93(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn390(m, b+1360)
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
	Fn92(m, b+1328, l1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	c = w + l1
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(c)+1176)) = g4
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+1184)) = uint8(bE)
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
	Fn233(m, b+1328, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(c)+1208)) = g5
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+1216)) = uint8(bF)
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1248)))
	aD = *(*float64)(unsafe.Add(a, uint32(c)+1240))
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
	aF = *(*float64)(unsafe.Add(a, uint32(c)+1352))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1360)))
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
	Fn1170(m, b+1280, b+576, b+560)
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
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	hj = *(*float64)(unsafe.Add(a, uint32(c)+1208))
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
	Fn529(m, b+3408, b+496, 92792, b+480, 1149312, 1)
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	hk = *(*float64)(unsafe.Add(a, uint32(c)+1208))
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
	ak = Fn1828(m, v, v)
	a = m.M
	bk = v << 3
	if bk == d2 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = *(*int32)(unsafe.Add(a, uint32(al+ak)+4))
	base.MemoryCopy(m, al+d5, al+92896, bk)
aa:
	if v < 1 {
		goto ab
	}
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = 92896
	an = d6
	ao = d7
ac:
	cf = *(*int64)(unsafe.Add(a, uint32(ao+am)))
	if cf&-8796093022208 != -1618481116086272 {
		bl = ao
		goto ad
	}
	d8 = Fn1837(m, base.I32_wrap_i64(cf))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(d8)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cg
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cg
	f9 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = f9
	Fn1834(m, ak, an, j)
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
	Fn721(m, b+3408, b+464, 1056720, b+448)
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
	Fn529(m, b+3408, b+432, 92528, b+416, 1149384, 1)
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
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1376)))
	hm = *(*float64)(unsafe.Add(a, uint32(c)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ci
	if ci != 6 {
		goto ag
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gi
	Fn993(m, b+1120, b+304)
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
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1184)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gF
	hq = *(*float64)(unsafe.Add(a, uint32(c)+1176))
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
	Fn806(m, b+1264, b+144, b+128, b+112)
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
	Fn529(m, l4, b+96, 92856, b+80, 1056864, 1)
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
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	hr = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gT
	Fn1867(m, b+3408, b+64, 92792, 1149744)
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
	Fn1834(m, r, bD, b+48)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gV
	Fn1834(m, r, 1, b+32)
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
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	g6 = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bG
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eL
	Fn1867(m, b+1280, b+1024, 92528, 1148808)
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
	Fn1867(m, b+3408, b+1008, 92856, 1148880)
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
	cM = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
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
	Fn1157(m, l6, b+992, b+976)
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
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
	g8 = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bL
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eR
	Fn1184(m, b+3408, b+960, b+944)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	g9 = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bM
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eS
	Fn1867(m, b+1264, b+928, 92792, 1148952)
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
	Fn1867(m, b+3408, b+912, 80048, 1149024)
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
	Fn1166(m, b+3408, b+896, b+880, b+864, b+848)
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
	Fn1867(m, b+3408, b+832, 4208, 1149096)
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
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bQ
	hb = *(*float64)(unsafe.Add(a, uint32(c)+1208))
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
	Fn529(m, b+3408, b+816, 92792, b+800, 1149168, 1)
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
	Fn1758(m, 42, 67216)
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
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	hd = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b3
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fp
	Fn1867(m, b+3408, b+720, 92792, 1149240)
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
	Fn1834(m, o, a4, b+704)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fr
	Fn1834(m, o, 1, b+688)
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
	dn = Fn1760(m, aP, 72)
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
	aS = Fn1738(m, dp, 4)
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
	aX = Fn1738(m, dt, 4)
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
	dB = Fn1760(m, a2, 72)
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
	Fn1159(m, b+1296, b+544, b+528, b+512)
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
	dG = Fn1850(m, b+640, b+624)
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
		Fn1739(m, d+32, k)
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
	Fn732(m, d+32, d)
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
	dO = Fn1848(m, ba, ag, bb)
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
	Fn1758(m, 42, 67216)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1758(m, 42, 67216)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dX = Fn1760(m, bf, 7)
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
	Fn1867(m, b+3408, b+400, 68992, 1273512)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ho = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ho
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	hp = *(*float64)(unsafe.Add(a, uint32(c)+1176))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cn
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1184)))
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
	Fn1696(m, b+3408, b+384, b+368, b+352, b+336, b+320)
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
	Fn1867(m, b+1248, b+272, 68992, 1149672)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hn = *(*float64)(unsafe.Add(a, uint32(c)+1176))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = hn
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ck
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cl
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1184)))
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
	Fn1696(m, b+1264, b+256, b+240, b+224, b+208, b+192)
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
	en = Fn1760(m, bp, bo)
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
	br = Fn1738(m, eo, 4)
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
	bw = Fn1738(m, es, 4)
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
	eB = Fn1760(m, bB, 72)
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
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cx, b, cy, cz, aw, cA, cB, Q, cC, cD, cE, ax, ay, az, R, x int32
	var cF, cG, cH, s, y, aA, cI, aB, cJ, S, aC, aD, cK, cL, aE, cM int32
	var cN, cO, cP, d, aF, t, aG, z, cQ, cR, cS, cT, cU, cV, A, cW int32
	var cX, cY, cZ, c0, c1, c2, aH, T, B, U, c3, aI, aJ, V, W, X int32
	var j, k, Y, Z, c4, c5, c6, aK, c7, c8, c9, da, db, aa, dc, dd int32
	var de, C, ab, df, dg, dh, D, di, dj, dk, dl, dm, ac, dn, do, dp int32
	var E, dq, dr, ds, dt, du, q, dv, e, aL, aM, dw, ad, dx, aN, aO int32
	var aP, n, dy, dz, dA, aQ, dB, dC, dD, dE, aR, aS, aT, ae, dF, af int32
	var ag, dG, dH, u, aU, aV, aW, ah, dI, aX, aY, dJ, dK, ai, aj, ak int32
	var aZ, a0, a1, a2, al, F, dL, a3, dM, dN, dO, dP, a4, a5, a6, am int32
	var G, dQ, dR, dS, H, I, a7, dT, dU, dV, a8, a9, ba, an, J, dW int32
	var dX, dY, r, K, bb, dZ, bc, d0, ao, bd, be, d1, d2, bf, bg, d3 int32
	var bh, d4, ap, bi, bj, d5, bk, d6, d7, d8, d9 int32
	var c, L, ea, bl, bm, eb, ec, ed, ee, bn, bo, ef, eg, eh, ei, ej int64
	var ek, bp, bq, br, bs, bt, N, bu, bv, el, em, en, eo, ep, eq, er int64
	var es, bw, bx, et, eu, ev, ew, by, ex, bz, ey, ez, eA, eB, o, bA int64
	var bB, eC, eD, eE, eF, eG, eH, bC, eI, eJ, aq, eK, eL, bD, eM, eN int64
	var bE, eO, eP, ar, bF, bG, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, bH, bI, fa, fb, fc, fd int64
	var fe, ff, fg, fh, bJ, fi, fj, as, fk, fl, v, bK, fm, fn, fo, fp int64
	var fq, fr, p, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, bL, bM, fL, bN, fM, fN, fO, fP, fQ, fR int64
	var fS, bO, fT, fU, bP, fV, fW, fX, fY, fZ, f0, bQ, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, bR, bS, bT, gb, gc, gd, bU, ge, gf, gg int64
	var gh, gi, bV, bW, bX, bY, gj, gk, bZ, b0, b1, b2, b3, b4, b5, O int64
	var b6, b7, b8, b9, ca, cb, cc, cd, P, ce, l, cf, cg, ch, gl, ci int64
	var cj, f, gm, gn int64
	var gp, g, gq, gr, gs, gt, gu, ck, cl, cm, cn, at, gv, co, cp, cq float64
	var cr, au, cs, ct, cu, cv, av, gw, gx, cw, gy, w, gz, gA, gB, gC float64
	var gD, h, i float64
	_, _ = cS, cZ
	cx = m.G0
	b = cx - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cy-(b+1536)) < 131073 {
		goto t
	}
	Fn390(m, b+1536)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = L
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ea
	if L == c {
		goto u
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aw = base.I32_trunc_sat_f64_u(gp)
	if L != 7 {
		goto J
	}
	if aw == 0 {
		goto u
	}
J:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bl
	bm = 4680269155721543680
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bl
	Fn223(m, b+1504, l1, b+1056)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if base.I32_wrap_i64(L) != 72 {
		goto K
	}
	cB = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*int32)(unsafe.Add(a, uint32(Q+aw)+12))
	if cC == cB {
		goto L
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ee
	Fn1867(m, b+1456, b+976, 68168, 1086816)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bn
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ef
	Fn1159(m, b+1344, b+960, b+944, b+928)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
M:
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eo
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gq
	d = Q
N:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = by
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ex
	aF = 0
	bz = by & 4294967295
	if bz != 7 {
		A = aF
		goto h
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	t = base.I32_trunc_sat_f64_u(gr)
	aG = d + t
	z = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+6)))
	if z == 0 {
		A = t
		goto h
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ez
	cQ = Fn826(m, b+864)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		A = t
		goto h
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = *(*int32)(unsafe.Add(a, _consts[14]))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU+z*24)+22)))
	if cV == 0 {
		goto O
	}
	A = t
h:
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eB
	Fn846(m, b+1504, b+848)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cX = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gs))))
	aH = aF
	T = A
	B = 65536
	U = cX
P:
	c3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if U == 0 {
		goto Q
	}
	aI = d + l1
	aJ = d + T
	gt = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = base.I32_trunc_sat_f64_u(gt)
	W = d + V
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = aH + d + 9
	k = 0
	Y = d
R:
	if B != 65536 {
		goto S
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	Z = d + base.I32_trunc_sat_f64_u(gu)
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(c4) <= uint32(k) {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(c5) <= uint32(k) {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	o = *(*int64)(unsafe.Add(a, uint32(Y+c6)))
	if o == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(o) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o
j:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eD
U:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+6)))
	if B == c9 {
		goto d
	}
	if bz != 7 {
		goto V
	}
	da = *(*int32)(unsafe.Add(a, _consts[15]))
	if da == c3 {
		goto d
	}
V:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eH
	Fn713(m, b+1312, b+832, b+816)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bC+-1) {
		goto W
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto d
	}
b:
	a3 = k + 1
	if U != a3 {
		j = j + 12
		k = a3
		Y = Y + 8
		goto R
	}
Q:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dM != 72 {
		goto X
	}
	gC = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gC))+12))
	if dN == 0 {
		goto Y
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ga
	Fn1867(m, b+1344, b+80, 68168, 1088256)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gD
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	bT = 4680383504930832384
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gc
	Fn1159(m, b+1344, b+64, b+48, b+32)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 3584
	return
a:
	return
u:
	Fn1758(m, 42, 68032)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = es
	Fn1867(m, b+1408, b+1040, 68168, 1255656)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bx
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = et
	Fn1159(m, b+1488, b+1024, b+1008, b+992)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	d = cP
	goto N
L:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ay = 72
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[6]))))
	R = ax * 12
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	cF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	if uint32(cF) <= uint32(x) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7]))) = x + az
	cG = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(x)>>4)))) = uint8(ay)
	s = x
aa:
	y = Q + s
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ek
	aA = b + 912
	g = *(*float64)(unsafe.Add(a, uint32(aA)))
	bp = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto k
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ab
	}
	br = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(br) {
		goto ac
	}
	bs = br
ad:
	N = bs
w:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = cL + s
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	if N == 0 {
		goto ae
	}
	bu = N
af:
	*(*int64)(unsafe.Add(a, uint32(aE+cK)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(s)
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	en = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	Fn804(m, b+1344, b+896, b+880)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto M
Z:
	cH = Fn1760(m, az, ay)
	a = m.M
	s = cH
	goto aa
k:
	N = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ab:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
ag:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	aD = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ah:
	N = base.I64_extend_i32_u(aD) | -2212217395085312
	goto w
ac:
	bs = 9221120237041090560
	goto ad
x:
	cI = 0
	aB = Fn1738(m, cI, 4)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aB + cJ
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(g, float64(0))
	if uint64(bt) < 4294967296 {
		goto ai
	}
	aC = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aC
	aD = aB
	goto ah
ai:
	aC = 1
	goto aj
ae:
	bu = -2243003720663040
	goto af
O:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*int32)(unsafe.Add(a, _consts[14]))
	c2 = *(*int32)(unsafe.Add(a, uint32(c0+c1+z*24)+8))
	aH = c2 + 8
	T = t
	B = z
	U = cY
	goto P
y:
	a8 = 72
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[6]))))
	an = a9 * 12
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	dW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	if uint32(dW) <= uint32(J) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7]))) = J + ba
	dX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(J)>>4)))) = uint8(a8)
	r = J
al:
	K = d + r
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	bZ = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bZ
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	bb = b + 368
	h = *(*float64)(unsafe.Add(a, uint32(bb)))
	b1 = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto l
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto am
	}
	b3 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(b3) {
		goto an
	}
	b4 = b3
ao:
	O = b4
z:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = d2 + r
	*(*int32)(unsafe.Add(a, uint32(bf))) = 1
	if O == 0 {
		goto ap
	}
	b6 = O
aq:
	*(*int64)(unsafe.Add(a, uint32(bf+d1)+16)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b7
	b8 = 4680269155721543680
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	bg = b + 352
	i = *(*float64)(unsafe.Add(a, uint32(bg)))
	b9 = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	ca = b9 + -1
	if 3 < uint64(ca) {
		goto m
	}
	switch base.I32_wrap_i64(ca) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ar
	}
	cb = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cb) {
		goto as
	}
	cc = cb
at:
	P = cc
A:
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = d5 + r
	*(*int32)(unsafe.Add(a, uint32(bk))) = 2
	if P == 0 {
		goto au
	}
	ce = P
av:
	*(*int64)(unsafe.Add(a, uint32(bk+8)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(K))) = 2
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = l
	cf = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cf
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(r)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gl
	Fn214(m, b+1344, b+336, b+320, b+304, b+288)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cj
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	Fn471(m, b+1168, b+272, b+256, b+240, b+224)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gn
	Fn1756(m, b+208)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bB
	goto j
S:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if c7&4 == 0 {
		goto b
	}
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bA == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bA
	c8 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(c8)
	goto U
T:
	if o&4398046511104 != 0 {
		aK = b + 1344
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
d:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eL
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bD
	gv = *(*float64)(unsafe.Add(a, uint32(aI)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gv
	if bD != 6 {
		goto aw
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eN
	Fn993(m, b+1296, b+704)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(bE+-1) {
		goto ax
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto B
	}
C:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bH
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fa
	Fn1159(m, b+1344, b+592, b+576, b+560)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ff
ay:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fh
az:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bJ+-1) {
		goto aA
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto D
	}
	goto b
W:
	if bC == 0 {
		goto b
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eJ
	aa = b + 800
	aq = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if aq != 1 {
		goto aB
	}
	cm = *(*float64)(unsafe.Add(a, uint32(aa)))
	cn = float64(0)
	C = base.F64_gt(cm, cn) | base.F64_lt(cm, cn)
n:
	if C == 0 {
		goto b
	}
	goto d
aB:
	at = *(*float64)(unsafe.Add(a, uint32(aa)))
	if aq&-129 == 67 {
		dc = 0
		dd = *(*int32)(unsafe.Add(a, _consts[1]))
		de = *(*int32)(unsafe.Add(a, uint32(dd+base.I32_trunc_sat_f64_u(at))))
		C = base.B2i32(de != dc)
		goto n
	}
	if aq == 4 {
		C = base.F64_ne(at, float64(0))
		goto n
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto n
aw:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eZ
	Fn1867(m, b+1376, b+784, 66696, 1255728)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e4
	Fn1166(m, b+1344, b+768, b+752, b+736, b+720)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e9
	goto az
B:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bF
	Fn1867(m, b+1392, b+672, 66696, 1086888)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eU
	Fn1166(m, b+1440, b+656, b+640, b+624, b+608)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ay
ax:
	if bE == 0 {
		goto C
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eP
	ab = b + 688
	ar = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if ar != 1 {
		goto aC
	}
	cq = *(*float64)(unsafe.Add(a, uint32(ab)))
	cr = float64(0)
	D = base.F64_gt(cq, cr) | base.F64_lt(cq, cr)
o:
	if D == 0 {
		goto C
	}
	goto B
aC:
	au = *(*float64)(unsafe.Add(a, uint32(ab)))
	if ar&-129 == 67 {
		df = 0
		dg = *(*int32)(unsafe.Add(a, _consts[1]))
		dh = *(*int32)(unsafe.Add(a, uint32(dg+base.I32_trunc_sat_f64_u(au))))
		D = base.B2i32(dh != df)
		goto o
	}
	if ar == 4 {
		D = base.F64_ne(au, float64(0))
		goto o
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	goto o
D:
	if X == 72 {
		goto aD
	}
	if X != 7 {
		goto aE
	}
	if T != V {
		goto c
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+6)))
	if B != dq {
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if dr != base.I32_trunc_sat_f64_u(gw) {
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ds != dt {
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if du&1 != 0 {
		goto c
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fl
	q = b + 1344
	dv = m.G0
	e = dv - 48
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	gx = *(*float64)(unsafe.Add(a, uint32(b+480)))
	aM = aL + base.I32_trunc_sat_f64_u(gx)
	dw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ad = aL + dw
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+6)))
	if dx != 0 {
		goto aF
	}
	aN = ad + k*20
	cw = *(*float64)(unsafe.Add(a, uint32(aN)+8))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+17)))
	if v != 58 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = v
	bK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = bK
	Fn1847(m, e+32, e)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = fn
E:
	m.G0 = e + 48
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fq
aH:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if bO == 0 {
		goto b
	}
	if bO != 7 {
		goto aI
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(gz) == 0 {
		goto b
	}
aI:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fU
	aR = b + 400
	aS = 69144
	aT = 8
	bP = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if bP&-129 == 67 {
		goto aJ
	}
	u = 0
e:
	if u != 0 {
		goto y
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f0
	aU = b + 384
	aV = 80520
	aW = 23
	bQ = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if bQ&-129 == 67 {
		goto aK
	}
	F = 0
p:
	if F != 0 {
		goto y
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f6
	Fn221(m, b+1344, l1, b+192, b+176, b+160)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
aA:
	if bJ == 0 {
		goto b
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fj
	ac = b + 544
	as = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if as != 1 {
		goto aL
	}
	cu = *(*float64)(unsafe.Add(a, uint32(ac)))
	cv = float64(0)
	E = base.F64_gt(cu, cv) | base.F64_lt(cu, cv)
q:
	if E == 0 {
		goto b
	}
	goto D
aL:
	av = *(*float64)(unsafe.Add(a, uint32(ac)))
	if as&-129 == 67 {
		dn = 0
		do = *(*int32)(unsafe.Add(a, _consts[1]))
		dp = *(*int32)(unsafe.Add(a, uint32(do+base.I32_trunc_sat_f64_u(av))))
		E = base.B2i32(dp != dn)
		goto q
	}
	if as == 4 {
		E = base.F64_ne(av, float64(0))
		goto q
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(av) != 0)
	goto q
f:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fS
	goto aH
g:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bM
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fL
	if base.I32_wrap_i64(bM) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(V)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fM
	Fn1040(m, b+1344, b+496, n)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fO
aM:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fQ
	goto f
r:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bL
	goto g
c:
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fI
	Fn1160(m, b+1344, b+464, b+448)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fK
	goto f
aE:
	if X&-129 != 67 {
		goto c
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if fy != 1 {
		goto c
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fC
	Fn584(m, b+1344, b+432, b+416)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fE
	goto f
aD:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if fr != 1 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto F
	}
	n = base.I32_trunc_sat_f64_u(w)
aN:
	if 2147483646 < uint32(n) {
		goto G
	}
	if base.F64_ne(w, base.F64_convert_i32_u(n)) != 0 {
		goto G
	}
	dy = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(dy) <= uint32(n) {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dz) <= uint32(n) {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dA+n<<3)))
	if p == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(p) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = p
	goto g
aF:
	aO = k << 3
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(ad+k+aO&-64))))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fo
	gy = *(*float64)(unsafe.Add(a, uint32(ad+aO+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(q))) = gy
	goto E
aG:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(q))) = cw
	goto E
F:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aP
	}
	aP = 0
aQ:
	n = aP
	goto aN
aP:
	aP = -1
	goto aQ
G:
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fv
	Fn1160(m, b+1344, b+528, b+512)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fx
	goto f
aO:
	if p&4398046511104 != 0 {
		aQ = b + 1344
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto g
aJ:
	gA = *(*float64)(unsafe.Add(a, uint32(aR)))
	ae = base.I32_trunc_sat_f64_u(gA)
	if aS == ae {
		u = 1
		goto e
	}
	dF = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = af + ae
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dG != aT {
		goto aR
	}
	if bP == 195 {
		goto aS
	}
	dH = Fn1848(m, aS, ae, aT)
	a = m.M
	u = dH
	goto e
aR:
	u = dF
	goto e
aS:
	fV = *(*int64)(unsafe.Add(a, uint32(ag+4)))
	fW = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	fX = *(*int64)(unsafe.Add(a, uint32(ag+4)))
	fY = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	u = base.B2i32(fV == fW) & base.B2i32(fX == fY)
	goto e
aK:
	gB = *(*float64)(unsafe.Add(a, uint32(aU)))
	ah = base.I32_trunc_sat_f64_u(gB)
	if aV == ah {
		F = 1
		goto p
	}
	dI = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = aX + ah
	dJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dJ != aW {
		al = dI
		goto s
	}
	if bQ == 195 {
		goto aT
	}
	dK = Fn1848(m, aV, ah, aW)
	a = m.M
	F = dK
	goto p
s:
	F = al
	goto p
aT:
	ai = aY + 4
	aj = aX + 80524
	ak = 22
aU:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a1 = base.B2i32(aZ == a0)
	if aZ != a0 {
		al = a1
		goto s
	}
	a2 = 1
	if ak != 0 {
		ai = ai + a2
		aj = aj + a2
		ak = ak + -1
		goto aU
	}
	al = a1
	goto s
X:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gi
	Fn1867(m, b+1344, b+144, 68168, 1257240)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bX
	bY = 4680383504930832384
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gj
	Fn1159(m, b+1520, b+128, b+112, b+96)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto v
Y:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a5 = 72
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[6]))))
	am = a4 * 12
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	dQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	if uint32(dQ) <= uint32(G) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7]))) = G + a6
	dR = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(G)>>4)))) = uint8(a5)
	H = G
aW:
	I = d + H
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = -536561674272512
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + a7
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b))) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ge
	Fn804(m, b+1344, b+a7, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto v
aV:
	dS = Fn1760(m, a6, a5)
	a = m.M
	H = dS
	goto aW
ak:
	dY = Fn1760(m, ba, a8)
	a = m.M
	r = dY
	goto al
l:
	O = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
am:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
aX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	be = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aY:
	O = base.I64_extend_i32_u(be) | -2212217395085312
	goto z
an:
	b4 = 9221120237041090560
	goto ao
H:
	dZ = 0
	bc = Fn1738(m, dZ, 4)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = bc + d0
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(h, float64(0))
	if uint64(b5) < 4294967296 {
		goto aZ
	}
	bd = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	be = bc
	goto aY
aZ:
	bd = 1
	goto a0
ap:
	b6 = -2243003720663040
	goto aq
m:
	P = b9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto A
ar:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
a1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	bj = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a2:
	P = base.I64_extend_i32_u(bj) | -2212217395085312
	goto A
as:
	cc = 9221120237041090560
	goto at
I:
	d3 = 0
	bh = Fn1738(m, d3, 4)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = bh + d4
	cd = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(i, float64(0))
	if uint64(cd) < 4294967296 {
		goto a3
	}
	bi = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bi
	bj = bh
	goto a2
a3:
	bi = 1
	goto a4
au:
	ce = -2243003720663040
	goto av
}
func Fn224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ct, b, cu, cv, aw, cw, cx, Q, cy, cz, cA, ax, ay, az, R, x int32
	var cB, cC, cD, s, y, aA, cE, aB, cF, S, aC, aD, cG, cH, aE, cI int32
	var cJ, cK, cL, d, aF, t, aG, z, cM, cN, cO, cP, cQ, cR, A, cS int32
	var cT, cU, cV, cW, cX, cY, aH, T, B, U, cZ, aI, aJ, V, W, X int32
	var j, k, Y, Z, c0, c1, c2, aK, c3, c4, c5, c6, c7, aa, c8, c9 int32
	var da, C, ab, db, dc, dd, D, de, df, dg, dh, di, ac, dj, dk, dl int32
	var E, dm, dn, do, dp, dq, q, dr, e, aL, aM, ds, ad, dt, aN, aO int32
	var aP, n, du, dv, dw, aQ, dx, dy, dz, dA, aR, aS, aT, ae, dB, af int32
	var ag, dC, dD, u, aU, aV, aW, ah, dE, aX, aY, dF, dG, ai, aj, ak int32
	var aZ, a0, a1, a2, al, F, dH, a3, dI, dJ, dK, dL, dM, a4, a5, a6 int32
	var am, G, dN, dO, dP, H, I, a7, dQ, dR, dS, a8, a9, ba, an, J int32
	var dT, dU, dV, r, K, bb, dW, bc, dX, ao, bd, be, dY, dZ, bf, bg int32
	var d0, bh, d1, ap, bi, bj, d2, bk, d3, d4, d5, d6 int32
	var c, L, d7, d8, d9, ea, eb, ec, ed, bl, bm, ee, ef, eg, eh, ei int64
	var ej, bn, bo, bp, bq, br, N, bs, bt, ek, el, em, en, eo, ep, eq int64
	var er, bu, bv, es, et, eu, ev, bw, ew, bx, ex, ey, ez, eA, o, by int64
	var bz, eB, eC, eD, eE, eF, eG, bA, eH, eI, aq, eJ, eK, bB, eL, eM int64
	var bC, eN, eO, ar, bD, bE, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bF, bG, e9, fa, fb, fc int64
	var fd, fe, ff, fg, bH, fh, fi, as, fj, fk, v, bI, fl, fm, fn, fo int64
	var fp, fq, p, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, bJ, bK, fK, bL, fL, fM, fN, fO, fP, fQ int64
	var fR, bM, fS, fT, bN, fU, fV, fW, fX, fY, fZ, bO, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bP, bQ, bR, ge, gf, gg int64
	var bS, gh, gi, gj, gk, gl, bT, bU, bV, bW, gm, gn, bX, bY, bZ, b0 int64
	var b1, b2, b3, O, b4, gp, gq, b5, b6, b7, b8, b9, P, ca, l, cb int64
	var cc, cd, gr, ce, cf, f, gs, gt int64
	var gu, g, gv, gw, gx, gy, gz, cg, ch, ci, cj, at, gA, ck, cl, cm float64
	var cn, au, co, cp, cq, cr, av, gB, gC, cs, gD, w, gE, gF, gG, gH float64
	var gI, h, i float64
	_, _ = cO, cV
	ct = m.G0
	b = ct - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cu-(b+1536)) < 131073 {
		goto t
	}
	Fn390(m, b+1536)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = L
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d7
	if L == c {
		goto u
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aw = base.I32_trunc_sat_f64_u(gu)
	if L != 7 {
		goto J
	}
	if aw == 0 {
		goto u
	}
J:
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d9
	Fn223(m, b+1504, l1, b+1088)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if base.I32_wrap_i64(L) != 72 {
		goto K
	}
	cx = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*int32)(unsafe.Add(a, uint32(Q+aw)+12))
	if cy == cx {
		goto L
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ed
	Fn1867(m, b+1456, b+1008, 68168, 1181064)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bl
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ee
	Fn1159(m, b+1360, b+992, b+976, b+960)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
M:
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	en = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = en
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gv
	d = Q
N:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bw
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ew
	aF = 0
	bx = bw & 4294967295
	if bx != 7 {
		A = aF
		goto h
	}
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	t = base.I32_trunc_sat_f64_u(gw)
	aG = d + t
	z = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+6)))
	if z == 0 {
		A = t
		goto h
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ey
	cM = Fn826(m, b+896)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		A = t
		goto h
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = *(*int32)(unsafe.Add(a, _consts[14]))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cP+cQ+z*24)+22)))
	if cR == 0 {
		goto O
	}
	A = t
h:
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eA
	Fn846(m, b+1504, b+880)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cT = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gx))))
	aH = aF
	T = A
	B = 65536
	U = cT
P:
	cZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if U == 0 {
		goto Q
	}
	aI = d + l1
	aJ = d + T
	gy = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = base.I32_trunc_sat_f64_u(gy)
	W = d + V
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = aH + d + 9
	k = 0
	Y = d
R:
	if B != 65536 {
		goto S
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	Z = d + base.I32_trunc_sat_f64_u(gz)
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(c0) <= uint32(k) {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(c1) <= uint32(k) {
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	o = *(*int64)(unsafe.Add(a, uint32(Y+c2)))
	if o == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(o) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o
j:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eC
U:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+6)))
	if B == c5 {
		goto d
	}
	if bx != 7 {
		goto V
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c6 == cZ {
		goto d
	}
V:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eG
	Fn713(m, b+1328, b+864, b+848)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(bA+-1) {
		goto W
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto d
	}
b:
	a3 = k + 1
	if U != a3 {
		j = j + 12
		k = a3
		Y = Y + 8
		goto R
	}
Q:
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f9
	Fn217(m, b+1360, l1, b+176, b+160)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dJ != 72 {
		goto X
	}
	gH = *(*float64)(unsafe.Add(a, uint32(l2)))
	dK = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gH))+12))
	if dK == 0 {
		goto Y
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	Fn1867(m, b+1360, b+80, 68168, 1181208)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gI
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bQ
	bR = 4680383504930832384
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gf
	Fn1159(m, b+1360, b+64, b+48, b+32)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 3584
	return
a:
	return
u:
	Fn1758(m, 42, 68032)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = er
	Fn1867(m, b+1408, b+1072, 68168, 1279560)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = es
	Fn1159(m, b+1488, b+1056, b+1040, b+1024)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	d = cL
	goto N
L:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ay = 72
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[6]))))
	R = ax * 12
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	if uint32(cB) <= uint32(x) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7]))) = x + az
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(x)>>4)))) = uint8(ay)
	s = x
aa:
	y = Q + s
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ej
	aA = b + 944
	g = *(*float64)(unsafe.Add(a, uint32(aA)))
	bn = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	bo = bn + -1
	if 3 < uint64(bo) {
		goto k
	}
	switch base.I32_wrap_i64(bo) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ab
	}
	bp = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bp) {
		goto ac
	}
	bq = bp
ad:
	N = bq
w:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = cH + s
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	if N == 0 {
		goto ae
	}
	bs = N
af:
	*(*int64)(unsafe.Add(a, uint32(aE+cG)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(s)
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ek
	Fn804(m, b+1360, b+928, b+912)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto M
Z:
	cD = Fn1760(m, az, ay)
	a = m.M
	s = cD
	goto aa
k:
	N = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ab:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
ag:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	aD = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ah:
	N = base.I64_extend_i32_u(aD) | -2212217395085312
	goto w
ac:
	bq = 9221120237041090560
	goto ad
x:
	cE = 0
	aB = Fn1738(m, cE, 4)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aB + cF
	br = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(g, float64(0))
	if uint64(br) < 4294967296 {
		goto ai
	}
	aC = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aC
	aD = aB
	goto ah
ai:
	aC = 1
	goto aj
ae:
	bs = -2243003720663040
	goto af
O:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = *(*int32)(unsafe.Add(a, _consts[14]))
	cY = *(*int32)(unsafe.Add(a, uint32(cW+cX+z*24)+8))
	aH = cY + 8
	T = t
	B = z
	U = cU
	goto P
y:
	a8 = 72
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[6]))))
	an = a9 * 12
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	dT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	if uint32(dT) <= uint32(J) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7]))) = J + ba
	dU = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dU+int32(uint32(J)>>4)))) = uint8(a8)
	r = J
al:
	K = d + r
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	bX = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bX
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	bb = b + 400
	h = *(*float64)(unsafe.Add(a, uint32(bb)))
	bZ = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto l
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto am
	}
	b1 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(b1) {
		goto an
	}
	b2 = b1
ao:
	O = b2
z:
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = dZ + r
	*(*int32)(unsafe.Add(a, uint32(bf))) = 1
	if O == 0 {
		goto ap
	}
	b4 = O
aq:
	*(*int64)(unsafe.Add(a, uint32(bf+dY)+16)) = b4
	gp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gq
	bg = b + 384
	i = *(*float64)(unsafe.Add(a, uint32(bg)))
	b5 = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto m
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ar
	}
	b7 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(b7) {
		goto as
	}
	b8 = b7
at:
	P = b8
A:
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = d2 + r
	*(*int32)(unsafe.Add(a, uint32(bk))) = 2
	if P == 0 {
		goto au
	}
	ca = P
av:
	*(*int64)(unsafe.Add(a, uint32(bk+8)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(K))) = 2
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = l
	cb = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(r)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gr
	Fn214(m, b+1360, b+368, b+352, b+336, b+320)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cf
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	Fn471(m, b+1200, b+304, b+288, b+272, b+256)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gt
	Fn1756(m, b+240)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bz
	goto j
S:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if c3&4 == 0 {
		goto b
	}
	by = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if by == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = by
	c4 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(c4)
	goto U
T:
	if o&4398046511104 != 0 {
		aK = b + 1360
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
d:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eK
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bB
	gA = *(*float64)(unsafe.Add(a, uint32(aI)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gA
	if bB != 6 {
		goto aw
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eM
	Fn993(m, b+1312, b+736)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bC+-1) {
		goto ax
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto B
	}
C:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e9
	Fn1159(m, b+1360, b+624, b+608, b+592)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fe
ay:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fg
az:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bH+-1) {
		goto aA
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto D
	}
	goto b
W:
	if bA == 0 {
		goto b
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eI
	aa = b + 832
	aq = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if aq != 1 {
		goto aB
	}
	ci = *(*float64)(unsafe.Add(a, uint32(aa)))
	cj = float64(0)
	C = base.F64_gt(ci, cj) | base.F64_lt(ci, cj)
n:
	if C == 0 {
		goto b
	}
	goto d
aB:
	at = *(*float64)(unsafe.Add(a, uint32(aa)))
	if aq&-129 == 67 {
		c8 = 0
		c9 = *(*int32)(unsafe.Add(a, _consts[1]))
		da = *(*int32)(unsafe.Add(a, uint32(c9+base.I32_trunc_sat_f64_u(at))))
		C = base.B2i32(da != c8)
		goto n
	}
	if aq == 4 {
		C = base.F64_ne(at, float64(0))
		goto n
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto n
aw:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eY
	Fn1867(m, b+1376, b+816, 66696, 1279632)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e3
	Fn1166(m, b+1360, b+800, b+784, b+768, b+752)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e8
	goto az
B:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bD
	Fn1867(m, b+1392, b+704, 66696, 1181136)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eT
	Fn1166(m, b+1440, b+688, b+672, b+656, b+640)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ay
ax:
	if bC == 0 {
		goto C
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eO
	ab = b + 720
	ar = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if ar != 1 {
		goto aC
	}
	cm = *(*float64)(unsafe.Add(a, uint32(ab)))
	cn = float64(0)
	D = base.F64_gt(cm, cn) | base.F64_lt(cm, cn)
o:
	if D == 0 {
		goto C
	}
	goto B
aC:
	au = *(*float64)(unsafe.Add(a, uint32(ab)))
	if ar&-129 == 67 {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[1]))
		dd = *(*int32)(unsafe.Add(a, uint32(dc+base.I32_trunc_sat_f64_u(au))))
		D = base.B2i32(dd != db)
		goto o
	}
	if ar == 4 {
		D = base.F64_ne(au, float64(0))
		goto o
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	goto o
D:
	if X == 72 {
		goto aD
	}
	if X != 7 {
		goto aE
	}
	if T != V {
		goto c
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+6)))
	if B != dm {
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	gB = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if dn != base.I32_trunc_sat_f64_u(gB) {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if do != dp {
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if dq&1 != 0 {
		goto c
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fk
	q = b + 1360
	dr = m.G0
	e = dr - 48
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	gC = *(*float64)(unsafe.Add(a, uint32(b+512)))
	aM = aL + base.I32_trunc_sat_f64_u(gC)
	ds = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ad = aL + ds
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+6)))
	if dt != 0 {
		goto aF
	}
	aN = ad + k*20
	cs = *(*float64)(unsafe.Add(a, uint32(aN)+8))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+17)))
	if v != 58 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = v
	bI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bI
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	Fn1847(m, e+32, e)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = fm
E:
	m.G0 = e + 48
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fp
aH:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if bM == 0 {
		goto b
	}
	if bM != 7 {
		goto aI
	}
	gE = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(gE) == 0 {
		goto b
	}
aI:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fT
	aR = b + 432
	aS = 69144
	aT = 8
	bN = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if bN&-129 == 67 {
		goto aJ
	}
	u = 0
e:
	if u != 0 {
		goto y
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fZ
	aU = b + 416
	aV = 80520
	aW = 23
	bO = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if bO&-129 == 67 {
		goto aK
	}
	F = 0
p:
	if F != 0 {
		goto y
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f5
	Fn221(m, b+1360, l1, b+224, b+208, b+192)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
aA:
	if bH == 0 {
		goto b
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fi
	ac = b + 576
	as = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if as != 1 {
		goto aL
	}
	cq = *(*float64)(unsafe.Add(a, uint32(ac)))
	cr = float64(0)
	E = base.F64_gt(cq, cr) | base.F64_lt(cq, cr)
q:
	if E == 0 {
		goto b
	}
	goto D
aL:
	av = *(*float64)(unsafe.Add(a, uint32(ac)))
	if as&-129 == 67 {
		dj = 0
		dk = *(*int32)(unsafe.Add(a, _consts[1]))
		dl = *(*int32)(unsafe.Add(a, uint32(dk+base.I32_trunc_sat_f64_u(av))))
		E = base.B2i32(dl != dj)
		goto q
	}
	if as == 4 {
		E = base.F64_ne(av, float64(0))
		goto q
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(av) != 0)
	goto q
f:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fR
	goto aH
g:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bK
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fK
	if base.I32_wrap_i64(bK) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(V)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fL
	Fn1040(m, b+1360, b+528, n)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fN
aM:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fP
	goto f
r:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bJ
	goto g
c:
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fH
	Fn1160(m, b+1360, b+496, b+480)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fJ
	goto f
aE:
	if X&-129 != 67 {
		goto c
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if fx != 1 {
		goto c
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fB
	Fn584(m, b+1360, b+464, b+448)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fD
	goto f
aD:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if fq != 1 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto F
	}
	n = base.I32_trunc_sat_f64_u(w)
aN:
	if 2147483646 < uint32(n) {
		goto G
	}
	if base.F64_ne(w, base.F64_convert_i32_u(n)) != 0 {
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(du) <= uint32(n) {
		goto r
	}
	dv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dv) <= uint32(n) {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dw+n<<3)))
	if p == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(p) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = p
	goto g
aF:
	aO = k << 3
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(ad+k+aO&-64))))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fn
	gD = *(*float64)(unsafe.Add(a, uint32(ad+aO+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(q))) = gD
	goto E
aG:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(q))) = cs
	goto E
F:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aP
	}
	aP = 0
aQ:
	n = aP
	goto aN
aP:
	aP = -1
	goto aQ
G:
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fu
	Fn1160(m, b+1360, b+560, b+544)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fw
	goto f
aO:
	if p&4398046511104 != 0 {
		aQ = b + 1360
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto g
aJ:
	gF = *(*float64)(unsafe.Add(a, uint32(aR)))
	ae = base.I32_trunc_sat_f64_u(gF)
	if aS == ae {
		u = 1
		goto e
	}
	dB = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = af + ae
	dC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dC != aT {
		goto aR
	}
	if bN == 195 {
		goto aS
	}
	dD = Fn1848(m, aS, ae, aT)
	a = m.M
	u = dD
	goto e
aR:
	u = dB
	goto e
aS:
	fU = *(*int64)(unsafe.Add(a, uint32(ag+4)))
	fV = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	fW = *(*int64)(unsafe.Add(a, uint32(ag+4)))
	fX = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	u = base.B2i32(fU == fV) & base.B2i32(fW == fX)
	goto e
aK:
	gG = *(*float64)(unsafe.Add(a, uint32(aU)))
	ah = base.I32_trunc_sat_f64_u(gG)
	if aV == ah {
		F = 1
		goto p
	}
	dE = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = aX + ah
	dF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dF != aW {
		al = dE
		goto s
	}
	if bO == 195 {
		goto aT
	}
	dG = Fn1848(m, aV, ah, aW)
	a = m.M
	F = dG
	goto p
s:
	F = al
	goto p
aT:
	ai = aY + 4
	aj = aX + 80524
	ak = 22
aU:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a1 = base.B2i32(aZ == a0)
	if aZ != a0 {
		al = a1
		goto s
	}
	a2 = 1
	if ak != 0 {
		ai = ai + a2
		aj = aj + a2
		ak = ak + -1
		goto aU
	}
	al = a1
	goto s
X:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gl
	Fn1867(m, b+1360, b+144, 68168, 1279704)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bV
	bW = 4680383504930832384
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gm
	Fn1159(m, b+1520, b+128, b+112, b+96)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto v
Y:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a5 = 72
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[6]))))
	am = a4 * 12
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	dN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	if uint32(dN) <= uint32(G) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7]))) = G + a6
	dO = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(G)>>4)))) = uint8(a5)
	H = G
aW:
	I = d + H
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = -536561674272512
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + a7
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(H)
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gh
	Fn804(m, b+1360, b+a7, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto v
aV:
	dP = Fn1760(m, a6, a5)
	a = m.M
	H = dP
	goto aW
ak:
	dV = Fn1760(m, ba, a8)
	a = m.M
	r = dV
	goto al
l:
	O = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
am:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
aX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	be = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aY:
	O = base.I64_extend_i32_u(be) | -2212217395085312
	goto z
an:
	b2 = 9221120237041090560
	goto ao
H:
	dW = 0
	bc = Fn1738(m, dW, 4)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = bc + dX
	b3 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(h, float64(0))
	if uint64(b3) < 4294967296 {
		goto aZ
	}
	bd = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	be = bc
	goto aY
aZ:
	bd = 1
	goto a0
ap:
	b4 = -2243003720663040
	goto aq
m:
	P = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto A
ar:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
a1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	bj = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a2:
	P = base.I64_extend_i32_u(bj) | -2212217395085312
	goto A
as:
	b8 = 9221120237041090560
	goto at
I:
	d0 = 0
	bh = Fn1738(m, d0, 4)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = bh + d1
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(i, float64(0))
	if uint64(b9) < 4294967296 {
		goto a3
	}
	bi = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bi
	bj = bh
	goto a2
a3:
	bi = 1
	goto a4
au:
	ca = -2243003720663040
	goto av
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bM, b, bN, bO, al, bP, bQ, G, bR, bS, bT, am, an, ao, H, s int32
	var bU, bV, bW, n, t, ap, bX, aq, bY, I, ar, as, bZ, b0, at, b1 int32
	var b2, b3, b4, e, au, o, av, u, b5, b6, b7, b8, b9, ca, v, cb int32
	var cc, cd, ce, cf, cg, ch, aw, J, w, K, ci, ax, ay, L, N, O int32
	var g, h, P, Q, cj, ck, cl, az, cm, cn, co, cp, cq, R, cr, cs int32
	var ct, x, S, cu, cv, cw, y, cx, cy, cz, cA, cB, T, cC, cD, cE int32
	var z, cF, cG, cH, cI, cJ, l, cK, d, aA, aB, cL, U, cM, aC, aD int32
	var aE, i, cN, cO, cP, aF, cQ, cR, cS, cT, aG, aH, aI, V, cU, W int32
	var X, cV, cW, p, aJ, aK, aL, Y, cX, aM, aN, cY, cZ, Z, aa, ab int32
	var aO, aP, aQ, aR, ac, A, c0, aS, c1, c2, c3, c4, c5, aT, aU, aV int32
	var ad, B, c6, c7, c8, C, D, c9, da, db, dc, dd int32
	var c, E, de, df, dg, dh, di, dj, dk, aW, aX, dl, dm, dn, do, dp int64
	var dq, aY, aZ, a0, a1, a2, F, a3, a4, dr, ds, dt, du, dv, dw, dx int64
	var dy, a5, a6, dz, dA, dB, dC, ae, a7, dD, a8, a9, dE, dF, dG, dH int64
	var j, ba, bb, dI, dJ, dK, dL, dM, dN, bc, dO, dP, af, dQ, dR, bd int64
	var dS, dT, be, dU, dV, ag, bf, bg, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, bh, bi, eg, eh int64
	var ei, ej, ek, el, em, en, bj, eo, ep, ah, eq, er, q, bk, es, et int64
	var eu, ev, ew, ex, k, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, bl, bm, eR, bn, eS, eT, eU, eV int64
	var eW, eX, eY, bo, eZ, e0, bp, e1, e2, e3, e4, e5, e6, bq, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var br, bs, bt, fp, fq, fr, fs, ft, bu, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, bv, bw, bx, by, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, f, fO, fP, fQ, fR, fS, bz, bA, bB, bC, ai, fT, bD, bE, bF float64
	var bG, aj, bH, bI, bJ, bK, ak, fU, fV, bL, fW, r, fX, fY, fZ, f0 float64
	var f1 float64
	_, _ = b7, ce
	bM = m.G0
	b = bM - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bN-(b+1280)) < 131073 {
		goto r
	}
	Fn390(m, b+1280)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = E
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = de
	if E == c {
		goto s
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	al = base.I32_trunc_sat_f64_u(fN)
	if E != 7 {
		goto B
	}
	if al == 0 {
		goto s
	}
B:
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dg
	Fn223(m, b+1248, l1, b+960)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if base.I32_wrap_i64(E) != 72 {
		goto C
	}
	bQ = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*int32)(unsafe.Add(a, uint32(G+al)+12))
	if bR == bQ {
		goto D
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dk
	Fn1867(m, b+1200, b+880, 68168, 1185960)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aW
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dl
	Fn1159(m, b+1088, b+864, b+848, b+832)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
E:
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	du = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = fO
	e = G
F:
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ae
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ae
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dD
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	au = 0
	a9 = a8 & 4294967295
	if a9 != ae {
		v = au
		goto h
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	o = base.I32_trunc_sat_f64_u(fP)
	av = e + o
	u = int32(*(*uint16)(unsafe.Add(a, uint32(av)+6)))
	if u == 0 {
		v = o
		goto h
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dF
	b5 = Fn826(m, b+768)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		v = o
		goto h
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*int32)(unsafe.Add(a, _consts[14]))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b8+b9+u*24)+22)))
	if ca == 0 {
		goto G
	}
	v = o
h:
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dH
	Fn846(m, b+1248, b+752)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	cc = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fQ))))
	aw = au
	J = v
	w = 65536
	K = cc
H:
	ci = *(*int32)(unsafe.Add(a, _consts[15]))
	if K == 0 {
		goto I
	}
	ax = e + l1
	ay = e + J
	fR = *(*float64)(unsafe.Add(a, uint32(l3)))
	L = base.I32_trunc_sat_f64_u(fR)
	N = e + L
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = aw + e + 9
	h = 0
	P = e
J:
	if w != 65536 {
		goto K
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	Q = e + base.I32_trunc_sat_f64_u(fS)
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cj) <= uint32(h) {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(ck) <= uint32(h) {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(P+cl)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j
j:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dJ
M:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+6)))
	if w == co {
		goto d
	}
	if a9 != 7 {
		goto N
	}
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	if cp == ci {
		goto d
	}
N:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dN
	Fn713(m, b+1056, b+736, b+720)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(bc+-1) {
		goto O
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto d
	}
b:
	aS = h + 1
	if K != aS {
		g = g + 12
		h = aS
		P = P + 8
		goto J
	}
I:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fk
	Fn217(m, b+1088, l1, b+224, b+208)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c2 != 72 {
		goto P
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(f0))+12))
	if c3 == 0 {
		goto Q
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fo
	Fn1867(m, b+1088, b+128, 68168, 1186104)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = f1
	br = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bs
	bt = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	Fn1159(m, b+1088, b+112, b+96, b+80)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ft
R:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fA
S:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fK
	Fn125(m, b+1088, l1, b+32, b+16, b)
	a = m.M
	dc = m.ExcPending
	if dc == 0 {
		fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fL
		fM = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = fM
		m.G0 = b + 3328
		return
	}
a:
	return
s:
	Fn1758(m, 42, 68032)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dy
	Fn1867(m, b+1136, b+944, 68168, 1280424)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a6
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dz
	Fn1159(m, b+1232, b+928, b+912, b+896)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	e = b4
	goto F
D:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	an = 72
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[6]))))
	H = am * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	if uint32(bU) <= uint32(s) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7]))) = s + ao
	bV = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(s)>>4)))) = uint8(an)
	n = s
U:
	t = G + n
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dq
	ap = b + 816
	f = *(*float64)(unsafe.Add(a, uint32(ap)))
	aY = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto k
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto V
	}
	a0 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(a0) {
		goto W
	}
	a1 = a0
X:
	F = a1
t:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	at = b0 + n
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	if F == 0 {
		goto Y
	}
	a3 = F
Z:
	*(*int64)(unsafe.Add(a, uint32(at+bZ)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(n)
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dr
	Fn804(m, b+1088, b+800, b+784)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto E
T:
	bW = Fn1760(m, ao, an)
	a = m.M
	n = bW
	goto U
k:
	F = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
V:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto k
	}
aa:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	as = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ab:
	F = base.I64_extend_i32_u(as) | -2212217395085312
	goto t
W:
	a1 = 9221120237041090560
	goto X
u:
	bX = 0
	aq = Fn1738(m, bX, 4)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aq + bY
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(f, float64(0))
	if uint64(a2) < 4294967296 {
		goto ac
	}
	ar = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ar
	as = aq
	goto ab
ac:
	ar = 1
	goto ad
Y:
	a3 = -2243003720663040
	goto Z
G:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*int32)(unsafe.Add(a, _consts[14]))
	ch = *(*int32)(unsafe.Add(a, uint32(cf+cg+u*24)+8))
	aw = ch + 8
	J = o
	w = u
	K = cd
	goto H
i:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bb
	goto j
K:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if cm&4 == 0 {
		goto b
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ba == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ba
	cn = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(cn)
	goto M
L:
	if j&4398046511104 != 0 {
		az = b + 1088
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
d:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dR
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bd
	fT = *(*float64)(unsafe.Add(a, uint32(ax)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fT
	if bd != 6 {
		goto ae
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dT
	Fn993(m, b+1040, b+608)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(be+-1) {
		goto af
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto v
	}
w:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eg
	Fn1159(m, b+1088, b+496, b+480, b+464)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = el
ag:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = en
ah:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(bj+-1) {
		goto ai
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto x
	}
	goto b
O:
	if bc == 0 {
		goto b
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dP
	R = b + 704
	af = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if af != 1 {
		goto aj
	}
	bB = *(*float64)(unsafe.Add(a, uint32(R)))
	bC = float64(0)
	x = base.F64_gt(bB, bC) | base.F64_lt(bB, bC)
l:
	if x == 0 {
		goto b
	}
	goto d
aj:
	ai = *(*float64)(unsafe.Add(a, uint32(R)))
	if af&-129 == 67 {
		cr = 0
		cs = *(*int32)(unsafe.Add(a, _consts[1]))
		ct = *(*int32)(unsafe.Add(a, uint32(cs+base.I32_trunc_sat_f64_u(ai))))
		x = base.B2i32(ct != cr)
		goto l
	}
	if af == 4 {
		x = base.F64_ne(ai, float64(0))
		goto l
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	goto l
ae:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d5
	Fn1867(m, b+1104, b+688, 66696, 1280496)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ea
	Fn1166(m, b+1088, b+672, b+656, b+640, b+624)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ef
	goto ah
v:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	Fn1867(m, b+1120, b+576, 66696, 1186032)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d0
	Fn1166(m, b+1184, b+560, b+544, b+528, b+512)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto ag
af:
	if be == 0 {
		goto w
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	S = b + 592
	ag = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if ag != 1 {
		goto ak
	}
	bF = *(*float64)(unsafe.Add(a, uint32(S)))
	bG = float64(0)
	y = base.F64_gt(bF, bG) | base.F64_lt(bF, bG)
m:
	if y == 0 {
		goto w
	}
	goto v
ak:
	aj = *(*float64)(unsafe.Add(a, uint32(S)))
	if ag&-129 == 67 {
		cu = 0
		cv = *(*int32)(unsafe.Add(a, _consts[1]))
		cw = *(*int32)(unsafe.Add(a, uint32(cv+base.I32_trunc_sat_f64_u(aj))))
		y = base.B2i32(cw != cu)
		goto m
	}
	if ag == 4 {
		y = base.F64_ne(aj, float64(0))
		goto m
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto m
x:
	if O == 72 {
		goto al
	}
	if O != 7 {
		goto am
	}
	if J != L {
		goto c
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+6)))
	if w != cF {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if cG != base.I32_trunc_sat_f64_u(fU) {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cH != cI {
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if cJ&1 != 0 {
		goto c
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = er
	l = b + 1088
	cK = m.G0
	d = cK - 48
	m.G0 = d
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	fV = *(*float64)(unsafe.Add(a, uint32(b+384)))
	aB = aA + base.I32_trunc_sat_f64_u(fV)
	cL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = aA + cL
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+6)))
	if cM != 0 {
		goto an
	}
	aC = U + h*20
	bL = *(*float64)(unsafe.Add(a, uint32(aC)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if q != 58 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	bk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	Fn1847(m, d+32, d)
	a = m.M
	es = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = et
y:
	m.G0 = d + 48
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ew
ap:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if bo == 0 {
		goto b
	}
	if bo != 7 {
		goto aq
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(fX) == 0 {
		goto b
	}
aq:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e0
	aG = b + 304
	aH = 69144
	aI = 8
	bp = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if bp&-129 == 67 {
		goto ar
	}
	p = 0
e:
	if p != 0 {
		goto as
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e6
	aJ = b + 288
	aK = 80520
	aL = 23
	bq = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	if bq&-129 == 67 {
		goto at
	}
	A = 0
n:
	if A == 0 {
		goto au
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e8
	goto b
ai:
	if bj == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ep
	T = b + 448
	ah = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if ah != 1 {
		goto av
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(T)))
	bK = float64(0)
	z = base.F64_gt(bJ, bK) | base.F64_lt(bJ, bK)
o:
	if z == 0 {
		goto b
	}
	goto x
av:
	ak = *(*float64)(unsafe.Add(a, uint32(T)))
	if ah&-129 == 67 {
		cC = 0
		cD = *(*int32)(unsafe.Add(a, _consts[1]))
		cE = *(*int32)(unsafe.Add(a, uint32(cD+base.I32_trunc_sat_f64_u(ak))))
		z = base.B2i32(cE != cC)
		goto o
	}
	if ah == 4 {
		z = base.F64_ne(ak, float64(0))
		goto o
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto o
f:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eY
	goto ap
g:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bm
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eR
	if base.I32_wrap_i64(bm) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(L)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	Fn1040(m, b+1088, b+400, i)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eU
aw:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eW
	goto f
p:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bl
	goto g
c:
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eO
	Fn1160(m, b+1088, b+368, b+352)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eQ
	goto f
am:
	if O&-129 != 67 {
		goto c
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if eE != 1 {
		goto c
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eI
	Fn584(m, b+1088, b+336, b+320)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eK
	goto f
al:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if ex != 1 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto z
	}
	i = base.I32_trunc_sat_f64_u(r)
ax:
	if 2147483646 < uint32(i) {
		goto A
	}
	if base.F64_ne(r, base.F64_convert_i32_u(i)) != 0 {
		goto A
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(cN) <= uint32(i) {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cO) <= uint32(i) {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+cP+i<<3)))
	if k == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(k) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k
	goto g
an:
	aD = h << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(U+h+aD&-64))))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eu
	fW = *(*float64)(unsafe.Add(a, uint32(U+aD+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l))) = fW
	goto y
ao:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l))) = bL
	goto y
z:
	if base.F64_gt(r, float64(0)) != 0 {
		goto az
	}
	aE = 0
aA:
	i = aE
	goto ax
az:
	aE = -1
	goto aA
A:
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eB
	Fn1160(m, b+1088, b+432, b+416)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eD
	goto f
ay:
	if k&4398046511104 != 0 {
		aF = b + 1088
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
as:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fg
	goto b
ar:
	fY = *(*float64)(unsafe.Add(a, uint32(aG)))
	V = base.I32_trunc_sat_f64_u(fY)
	if aH == V {
		p = 1
		goto e
	}
	cU = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = W + V
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if cV != aI {
		goto aB
	}
	if bp == 195 {
		goto aC
	}
	cW = Fn1848(m, aH, V, aI)
	a = m.M
	p = cW
	goto e
aB:
	p = cU
	goto e
aC:
	e1 = *(*int64)(unsafe.Add(a, uint32(X+4)))
	e2 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	e3 = *(*int64)(unsafe.Add(a, uint32(X+4)))
	e4 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	p = base.B2i32(e1 == e2) & base.B2i32(e3 == e4)
	goto e
au:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fe
	Fn221(m, b+1088, l1, b+272, b+256, b+240)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
at:
	fZ = *(*float64)(unsafe.Add(a, uint32(aJ)))
	Y = base.I32_trunc_sat_f64_u(fZ)
	if aK == Y {
		A = 1
		goto n
	}
	cX = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = aM + Y
	cY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cY != aL {
		ac = cX
		goto q
	}
	if bq == 195 {
		goto aD
	}
	cZ = Fn1848(m, aK, Y, aL)
	a = m.M
	A = cZ
	goto n
q:
	A = ac
	goto n
aD:
	Z = aN + 4
	aa = aM + 80524
	ab = 22
aE:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aQ = base.B2i32(aO == aP)
	if aO != aP {
		ac = aQ
		goto q
	}
	aR = 1
	if ab != 0 {
		Z = Z + aR
		aa = aa + aR
		ab = ab + -1
		goto aE
	}
	ac = aQ
	goto q
P:
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fC
	Fn1867(m, b+1088, b+192, 68168, 1280568)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bx
	by = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fD
	Fn1159(m, b+1264, b+176, b+160, b+144)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto S
Q:
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aU = 72
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[6]))))
	ad = aT * 12
	B = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	if uint32(c6) <= uint32(B) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7]))) = B + aV
	c7 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(B)>>4)))) = uint8(aU)
	C = B
aG:
	D = e + C
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = -536561674272240
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(C)
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fu
	Fn804(m, b+1088, b+64, b+48)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fy
	goto R
aF:
	c8 = Fn1760(m, aV, aU)
	a = m.M
	C = c8
	goto aG
}
func Fn271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cf, b, cg, ch, j, d, K, L, ci, cj, ck, p, N, cl, cm, cn int32
	var q, co, cp, O, cq, cr, cs, r, P, ct, cu, cv, s, cw, cx, aF int32
	var aG, aH, Q, cy, R, S, cz, cA, cB, cC, cD, cE, k, cF, cG, cH int32
	var T, cI, cJ, cK, t, cL, cM, cN, cO, U, cP, cQ, cR, u, cS, cT int32
	var cU, cV, V, cW, cX, cY, v, cZ, aI, c0, aJ, aK, W, w, c1, c2 int32
	var c3, c4, x, c5, c6, y, aL, aM, aN, c7, c8, aO, aP, X, z, c9 int32
	var da, db, dc, l, dd, aQ, A, aR, de, aS, aT, Y, B, df, dg, dh int32
	var di, n, dj, aU, C, aV, dk, Z, dl, dm, dn, D, do, dp, dq, aW int32
	var aX, aa, E, dr, ds, dt, du, f, aY, dv, F, dw, dx, dy, dz, dA int32
	var dB, aZ, dC, a0, a1, ab, G, dD, dE, dF, dG, H, dH, dI, I, a2 int32
	var a3, a4, g, dJ, dK, a5, dL, dM, e, dN, o, ac, a6, ad, dO, dP int32
	var dQ, ae, af, ag, dR, dS, a7, a8, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1 int32
	var c, d2, d3, ah, d4, h, d5, d6, d7, ai, d8, d9, ea, eb, ec, ed int64
	var a9, ba, bb, ee, ef, aj, bc, eg, eh, ak, ei, ej, bd, ek, el, em int64
	var en, eo, be, bf, bg, ep, eq, al, am, bh, bi, er, es, et, eu, an int64
	var ev, ew, ex, ao, ey, ez, bj, eA, eB, bk, bl, eC, eD, eE, eF, eG int64
	var eH, ap, eI, eJ, eK, aq, eL, eM, eN, eO, eP, eQ, eR, eS, bm, bn int64
	var eT, eU, eV, eW, ar, eX, eY, eZ, as, e0, e1, bo, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, bp, fc, fd, fe, ff, fg, fh, fi, bq, br int64
	var fj, fk, bs, fl, fm, at, fn, fo, bt, fp, fq, fr, fs, ft, fu, fv int64
	var bu, bv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bw, bx int64
	var by, bz, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, bA, bB, fS, bC int64
	var fT, fU, fV, fW, fX, J, fY, fZ, f0, f1, bD, bE, f2, f3, f4, f5 int64
	var bF, bG, f6, f7, f8, f9, bH, ga, bI, bJ, gb, gc, gd, ge, gf, gg int64
	var gh, gi, bK int64
	var i, au, av, bL, bM, aw, gj, ax, bN, bO, bP, bQ, ay, bR, bS, bT float64
	var bU, az, bV, bW, bX, bY, aA, gk, bZ, b0, b1, b2, aB, b3, b4, b5 float64
	var b6, aC, b7, b8, b9, ca, aD, gl, cb, cc, cd, ce, aE, gm, gn, gp float64
	var gq, gr float64
	cf = m.G0
	b = cf - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cg-(b+1328)) < 131073 {
		goto p
	}
	Fn390(m, b+1328)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	au = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto E
	}
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto q
	}
	ax = av
	h = 7
r:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d5
	if 1 < uint64(h+-1) {
		goto F
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = i
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	gr = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ga
	Fn1867(m, b+1264, b+64, 70640, 1143120)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gg
	Fn1166(m, b+3376, b+48, b+32, b+16, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 0 {
		goto G
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gi
b:
	m.G0 = b + 3392
	return
a:
	return
u:
	ax = float64(0)
	h = 7
	goto r
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = i
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	gj = *(*float64)(unsafe.Add(a, uint32(d)+600))
	ax = gj
	h = d4
	goto r
E:
	if K&255 == 0 {
		goto u
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d3
	L = b + 1088
	ah = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if ah != 1 {
		goto H
	}
	bL = *(*float64)(unsafe.Add(a, uint32(L)))
	bM = float64(0)
	p = base.F64_gt(bL, bM) | base.F64_lt(bL, bM)
e:
	if p == 0 {
		goto u
	}
	goto q
H:
	aw = *(*float64)(unsafe.Add(a, uint32(L)))
	if ah&-129 == 67 {
		ci = 0
		cj = *(*int32)(unsafe.Add(a, _consts[1]))
		ck = *(*int32)(unsafe.Add(a, uint32(cj+base.I32_trunc_sat_f64_u(aw))))
		p = base.B2i32(ck != ci)
		goto e
	}
	if ah == 4 {
		p = base.F64_ne(aw, float64(0))
		goto e
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(aw) != 0)
	goto e
s:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d9
	Fn1867(m, b+1296, b+1056, 80112, 1141968)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ed
	Fn1867(m, b+3376, b+1040, 80136, 1142040)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a9
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bb+-1) {
		goto I
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l4)))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto v
	}
	goto c
F:
	if h == 0 {
		goto t
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d7
	N = b + 1072
	ai = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if ai != 1 {
		goto J
	}
	bP = *(*float64)(unsafe.Add(a, uint32(N)))
	bQ = float64(0)
	q = base.F64_gt(bP, bQ) | base.F64_lt(bP, bQ)
f:
	if q == 0 {
		goto t
	}
	goto s
J:
	ay = *(*float64)(unsafe.Add(a, uint32(N)))
	if ai&-129 == 67 {
		cl = 0
		cm = *(*int32)(unsafe.Add(a, _consts[1]))
		cn = *(*int32)(unsafe.Add(a, uint32(cm+base.I32_trunc_sat_f64_u(ay))))
		q = base.B2i32(cn != cl)
		goto f
	}
	if ai == 4 {
		q = base.F64_ne(ay, float64(0))
		goto f
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(ay) != 0)
	goto f
v:
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bc+-1) {
		goto K
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto w
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4679640784826269696
L:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	aF = b + 960
	aG = 71368
	aH = 6
	bg = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if bg&-129 == 67 {
		goto M
	}
	k = 0
d:
	if k == 0 {
		goto N
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eq
	Fn1867(m, b+3376, b+944, 91720, 1142256)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = al
	Fn1867(m, b+1200, b+928, 66672, 1272288)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bh
	er = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eu
	Fn1159(m, b+3376, b+912, b+896, b+880)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ev
	if 1 < uint64(an+-1) {
		goto O
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto x
	}
y:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[6]))))
	Y = aS * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	df = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	if uint32(df) <= uint32(B) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7]))) = B + aT
	dg = *(*int32)(unsafe.Add(a, _consts[9]))
	dh = 72
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(B)>>4)))) = uint8(dh)
	n = B
Q:
	dj = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aU + n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	aV = n + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(j+n))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(n)
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fi
	Fn1867(m, b+3376, b+848, 91720, 1142328)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bq
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fk
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bs+-1) {
		goto R
	}
	cb = *(*float64)(unsafe.Add(a, uint32(l5)))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto z
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = i
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ft
	gm = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = gm
S:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fC
	Fn1162(m, b+3376, b+720, b+704, b+688)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fH
	Fn1867(m, b+3376, b+672, 91496, 1142688)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	Fn1867(m, b+3376, b+656, 91752, 1142760)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fI
	Fn1164(m, b+3376, b+640, b+624, b+608)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = i
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fM
	gn = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = gn
	fN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fO
	aZ = b + 3376
	dC = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[6]))))
	ab = a0 * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8])))
	if uint32(dD) <= uint32(G) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7]))) = G + a1
	dE = *(*int32)(unsafe.Add(a, _consts[9]))
	dF = 7
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(G)>>4)))) = uint8(dF)
	H = G
V:
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_convert_i32_u(H)
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	I = dI + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(dC)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(dH)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	a2 = H + 16
	a3 = 2147483647
	if uint32(a2) < uint32(a3) {
		goto W
	}
	a4 = a3
X:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a4
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fQ
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	g = j + base.I32_trunc_sat_f64_u(gp)
	dJ = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(dJ)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681045410930753536
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = gq
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(fR)
	dK = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dK)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if a5 != 0 {
		goto Y
	}
	dL = 0
	dM = m.G0
	e = dM - 32
	m.G0 = e
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[19])))
	ac = Fn1828(m, o, o)
	a = m.M
	a6 = o << 3
	if a6 == dL {
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	dO = *(*int32)(unsafe.Add(a, uint32(ad+ac)+4))
	base.MemoryCopy(m, ad+dO, ad+91848, a6)
Z:
	if o < 1 {
		goto aa
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = 91848
	af = dP
	ag = dQ
ab:
	bA = *(*int64)(unsafe.Add(a, uint32(ag+ae)))
	if bA&-8796093022208 != -1618481116086272 {
		a7 = ag
		goto ac
	}
	dR = Fn1837(m, base.I32_wrap_i64(bA))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(dR)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bB
	fS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = fS
	Fn1834(m, ac, af, e)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = dS
ac:
	a8 = af + 1
	if o != a8 {
		ae = ae + 8
		af = a8
		ag = a7
		goto ab
	}
aa:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ac)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fV
	Fn721(m, b+3376, b+256, 1055712, b+240)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
ad:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f1
	Fn1166(m, b+3376, b+224, b+208, b+192, b+176)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bE
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	Fn222(m, b+3376, l1, b+160, b+144)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f5
	Fn1867(m, b+3376, b+128, 82784, 1143048)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f7
	Fn1179(m, b+3376, b+112, b+96)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
	Fn267(m, b+3376, l1, b+80)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto c
I:
	if bb == 0 {
		goto c
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ef
	O = b + 1024
	aj = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if aj != 1 {
		goto ae
	}
	bT = *(*float64)(unsafe.Add(a, uint32(O)))
	bU = float64(0)
	r = base.F64_gt(bT, bU) | base.F64_lt(bT, bU)
i:
	if r == 0 {
		goto c
	}
	goto v
ae:
	az = *(*float64)(unsafe.Add(a, uint32(O)))
	if aj&-129 == 67 {
		cq = 0
		cr = *(*int32)(unsafe.Add(a, _consts[1]))
		cs = *(*int32)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(az))))
		r = base.B2i32(cs != cq)
		goto i
	}
	if aj == 4 {
		r = base.F64_ne(az, float64(0))
		goto i
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(az) != 0)
	goto i
w:
	ei = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ej
	Fn1867(m, b+3376, b+992, 71240, 1142112)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bd
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ek
	if bd&4294967167 != 67 {
		goto g
	}
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = em
	Fn1867(m, b+1280, b+976, 71240, 1142184)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eo
	goto L
K:
	if bc == 0 {
		goto g
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eh
	P = b + 1008
	ak = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if ak != 1 {
		goto af
	}
	bX = *(*float64)(unsafe.Add(a, uint32(P)))
	bY = float64(0)
	s = base.F64_gt(bX, bY) | base.F64_lt(bX, bY)
j:
	if s == 0 {
		goto g
	}
	goto w
af:
	aA = *(*float64)(unsafe.Add(a, uint32(P)))
	if ak&-129 == 67 {
		ct = 0
		cu = *(*int32)(unsafe.Add(a, _consts[1]))
		cv = *(*int32)(unsafe.Add(a, uint32(cu+base.I32_trunc_sat_f64_u(aA))))
		s = base.B2i32(cv != ct)
		goto j
	}
	if ak == 4 {
		s = base.F64_ne(aA, float64(0))
		goto j
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto j
N:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eB
	Fn1867(m, b+3376, b+592, 91776, 1142832)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	Fn1867(m, b+1136, b+576, 66672, 1272360)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eH
	Fn1159(m, b+3376, b+560, b+544, b+528)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ap
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eI
	if 1 < uint64(ap+-1) {
		goto ag
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto A
	}
B:
	aI = b + 1264
	c0 = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[6]))))
	W = aJ * 12
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	if uint32(c1) <= uint32(w) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7]))) = w + aK
	c2 = *(*int32)(unsafe.Add(a, _consts[9]))
	c3 = 7
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(w)>>4)))) = uint8(c3)
	x = w
ai:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(x)
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	y = c6 + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(c0)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(c5)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aL = x + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto aj
	}
	aN = aM
ak:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aN
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e5
	Fn1867(m, b+1200, b+368, 91776, 1142976)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	Fn1162(m, b+3376, b+352, b+336, b+320)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
k:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[6]))))
	X = aO * 12
	z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	c9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	if uint32(c9) <= uint32(z) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7]))) = z + aP
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	db = 72
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(z)>>4)))) = uint8(db)
	l = z
am:
	dd = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	A = aQ + l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	aR = l + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(j+l))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(l)
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	gl = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	Fn1162(m, b+3376, b+304, b+288, b+272)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto T
M:
	gk = *(*float64)(unsafe.Add(a, uint32(aF)))
	Q = base.I32_trunc_sat_f64_u(gk)
	if aG == Q {
		k = 1
		goto d
	}
	cy = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + Q
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if cz != aH {
		goto an
	}
	if bg == 195 {
		goto ao
	}
	cA = Fn1848(m, aG, Q, aH)
	a = m.M
	k = cA
	goto d
an:
	k = cy
	goto d
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(S+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	cD = *(*int32)(unsafe.Add(a, uint32(S+6)))
	cE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	k = base.B2i32(cB == cC) & base.B2i32(cD == cE)
	goto d
x:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cL == 0 {
		goto ap
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ez
	goto b
O:
	if an == 0 {
		goto y
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ex
	T = b + 864
	ao = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if ao != 1 {
		goto aq
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(T)))
	b2 = float64(0)
	t = base.F64_gt(b1, b2) | base.F64_lt(b1, b2)
l:
	if t == 0 {
		goto y
	}
	goto x
aq:
	aB = *(*float64)(unsafe.Add(a, uint32(T)))
	if ao&-129 == 67 {
		cI = 0
		cJ = *(*int32)(unsafe.Add(a, _consts[1]))
		cK = *(*int32)(unsafe.Add(a, uint32(cJ+base.I32_trunc_sat_f64_u(aB))))
		t = base.B2i32(cK != cI)
		goto l
	}
	if ao == 4 {
		t = base.F64_ne(aB, float64(0))
		goto l
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto l
ap:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto b
A:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eM
	Fn1867(m, b+1264, b+496, 91776, 1142904)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eQ
	Fn1160(m, b+1152, b+480, b+464)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eS
	Fn1867(m, b+3376, b+448, 66672, 1272432)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bm
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	Fn1159(m, b+3376, b+432, b+416, b+400)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ar
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eX
	if 1 < uint64(ar+-1) {
		goto ar
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto C
	}
	goto k
ag:
	if ap == 0 {
		goto B
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eK
	U = b + 512
	aq = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aq != 1 {
		goto as
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(U)))
	b6 = float64(0)
	u = base.F64_gt(b5, b6) | base.F64_lt(b5, b6)
m:
	if u == 0 {
		goto B
	}
	goto A
as:
	aC = *(*float64)(unsafe.Add(a, uint32(U)))
	if aq&-129 == 67 {
		cP = 0
		cQ = *(*int32)(unsafe.Add(a, _consts[1]))
		cR = *(*int32)(unsafe.Add(a, uint32(cQ+base.I32_trunc_sat_f64_u(aC))))
		u = base.B2i32(cR != cP)
		goto m
	}
	if aq == 4 {
		u = base.F64_ne(aC, float64(0))
		goto m
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto m
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 0 {
		goto at
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e1
	goto b
ar:
	if ar == 0 {
		goto k
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eZ
	V = b + 384
	as = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if as != 1 {
		goto au
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(V)))
	ca = float64(0)
	v = base.F64_gt(b9, ca) | base.F64_lt(b9, ca)
n:
	if v == 0 {
		goto k
	}
	goto C
au:
	aD = *(*float64)(unsafe.Add(a, uint32(V)))
	if as&-129 == 67 {
		cW = 0
		cX = *(*int32)(unsafe.Add(a, _consts[1]))
		cY = *(*int32)(unsafe.Add(a, uint32(cX+base.I32_trunc_sat_f64_u(aD))))
		v = base.B2i32(cY != cW)
		goto n
	}
	if as == 4 {
		v = base.F64_ne(aD, float64(0))
		goto n
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto n
at:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto b
ah:
	c4 = Fn1760(m, aK, 7)
	a = m.M
	x = c4
	goto ai
aj:
	aN = aL
	goto ak
al:
	dc = Fn1760(m, aP, 72)
	a = m.M
	l = dc
	goto am
P:
	di = Fn1760(m, aT, 72)
	a = m.M
	n = di
	goto Q
D:
	dq = 2
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[6]))))
	aa = aW * 12
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	if uint32(dr) <= uint32(E) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7]))) = E + aX
	ds = *(*int32)(unsafe.Add(a, _consts[9]))
	dt = 72
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(E)>>4)))) = uint8(dt)
	f = E
aw:
	aY = 0
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	F = dv + f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	fu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fv
	Fn1867(m, b+3376, b+784, 71168, 1142544)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	Fn1834(m, f, 0, b+768)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fx
	Fn1867(m, b+1168, b+752, 71256, 1142616)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fz
	Fn1834(m, f, 1, b+736)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(f)
	goto S
z:
	fn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fo
	Fn1867(m, b+3376, b+816, 71168, 1142400)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bt
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fp
	if bt&4294967167 == 67 {
		goto D
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fr
	Fn1867(m, b+1184, b+800, 71256, 1142472)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if fs&4294967167 == 67 {
		goto D
	}
	goto h
R:
	if bs == 0 {
		goto h
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fm
	Z = b + 832
	at = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if at != 1 {
		goto ax
	}
	cd = *(*float64)(unsafe.Add(a, uint32(Z)))
	ce = float64(0)
	D = base.F64_gt(cd, ce) | base.F64_lt(cd, ce)
o:
	if D == 0 {
		goto h
	}
	goto z
ax:
	aE = *(*float64)(unsafe.Add(a, uint32(Z)))
	if at&-129 == 67 {
		dl = 0
		dm = *(*int32)(unsafe.Add(a, _consts[1]))
		dn = *(*int32)(unsafe.Add(a, uint32(dm+base.I32_trunc_sat_f64_u(aE))))
		D = base.B2i32(dn != dl)
		goto o
	}
	if at == 4 {
		D = base.F64_ne(aE, float64(0))
		goto o
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto o
av:
	du = Fn1760(m, aX, 72)
	a = m.M
	f = du
	goto aw
U:
	dG = Fn1760(m, a1, 7)
	a = m.M
	H = dG
	goto V
W:
	a4 = a2
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a5)
	goto ad
G:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto b
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ct, b, cu, cv, g, ai, aj, N, x, cw, cx, cy, cz, e, cA, ak int32
	var cB, al, cC, c, cD, am, cE, an, ao, cF, cG, cH, cI, cJ, cK, cL int32
	var ap, aq, ar, O, y, cM, cN, cO, o, z, as, cP, at, cQ, P, au int32
	var av, cR, cS, aw, cT, cU, cV, p, ax, cW, ay, az, aA, aB, cX, cY int32
	var aC, aD, cZ, c0, aE, c1, aF, aG, c2, c3, c4, aH, aI, aJ, Q, c5 int32
	var R, S, c6, c7, q, aK, aL, aM, T, c8, U, V, c9, da, r, db int32
	var s, l, dc, j, aN, aO, dd, A, de, df, dg, W, aP, aQ, dh, di int32
	var dj, aR, dk, dl, dm, aS, aT, dn, aU, do, aV, dp, aW, dq, dr, ds int32
	var t, dt, aX, aY, aZ, X, du, Y, Z, dv, dw, u, a0, a1, a2, aa int32
	var dx, ab, ac, dy, dz, v, n, ad, a3, dA, a4, dB, a5, a6, dC, dD int32
	var a7, a8, dE, dF, a9, ba, bb, ae, B, dG, dH, dI, w, C, bc, dJ int32
	var bd, dK, af, be, bf, dL, dM, bg, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var ag int32
	var d, bh, dV, dW, dX, dY, dZ, d0, d1, d2, ah, d3, d4, d5, d6, bi int64
	var bj, bk, d7, d8, d9, ea, eb, ec, bl, bm, bn, bo, bp, D, bq, br int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, bs, bt, bu, em, en, eo, bv int64
	var bw, ep, eq, er, es, bx, by, E, et, eu, ev, ew, bz, bA, bB, F int64
	var bC, bD, ex, ey, ez, eA, eB, eC, eD, eE, bE, eF, bF, eG, bG, eH int64
	var eI, eJ, eK, eL, eM, bH, eN, eO, eP, eQ, eR, eS, eT, bI, bJ, G int64
	var bK, eU, eV, eW, eX, eY, bL, bM, bN, eZ, e0, e1, e2, e3, bO, e4 int64
	var bP, H, e5, e6, e7, e8, e9, fa, fb, fc, bQ, bR, I, fd, fe, ff int64
	var fg, fh, fi, bS, bT, fj, fk, J, fl, fm, fn, fo, fp, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, bU, fE, bV, bW, bX int64
	var fF, fG, fH, fI, fJ, fK, bY, fL, fM, fN, fO, fP, fQ, bZ, fR, b0 int64
	var fS, fT, fU, b1, b2, b3, b4, b5, b6, b7, K, b8, k, b9, ca, cb int64
	var fV, cc, cd, f, fW, fX, ce, fY, fZ, f0, cf, f1, cg, ch, f2, f3 int64
	var f4, ci, f5, f6, f7, h, f8, L, cj, f9, ck, cl, cm, cn, co, ga float64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, cp, cq, cr, gl, gm, gn float64
	var gp, cs, gq, gr, i, gs, gt float64
	ct = m.G0
	b = ct - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cu-(b+1552)) < 131073 {
		goto n
	}
	Fn390(m, b+1552)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[6]))))
	N = ai * 12
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	cw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	if uint32(cw) <= uint32(x) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7]))) = x + aj
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	cy = 37
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(x)>>4)))) = uint8(cy)
	e = x
y:
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cA+e))) = l1
	ak = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	al = cB + e + ak
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(ak)
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cC+e)+4)) = 1
	c = g + e
	f4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = f4
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bh)
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto h
	}
	cD = 0
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	if am == cD {
		goto h
	}
	if uint32(e) < uint32(am) {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, _consts[3]))
	an = int32(uint32(e) >> 5)
	ao = cE + an&134217472 + an&224
	dV = *(*int64)(unsafe.Add(a, uint32(ao)))
	dW = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if dV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(dW^-1) == 0 {
		goto h
	}
z:
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(e)>>9)))) = uint8(cG)
h:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d0
	Fn1160(m, b+3600, b+1088, b+1072)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(l4))) = d2
	ci = *(*float64)(unsafe.Add(a, uint32(l4)))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if ah != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(ci) != 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cI != 72 {
		goto A
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(f5))+12))
	if cJ == 0 {
		goto B
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d6
	Fn1867(m, b+1488, b+832, 68168, 1147008)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bj
	f6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = f6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bk
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d7
	Fn1159(m, b+1520, b+816, b+800, b+784)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
b:
	ga = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = ga
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eF
	Fn1867(m, b+3600, b+720, 68192, 1147080)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gb
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eG
	aH = b + 704
	aI = 68208
	aJ = 9
	bG = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if bG&-129 == 67 {
		goto C
	}
	q = 0
c:
	if q != 0 {
		goto D
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eM
	aK = b + 672
	aL = 68224
	aM = 8
	bH = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	if bH&-129 == 67 {
		goto E
	}
	r = 0
d:
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eR
	ge = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = ge
	if r == 0 {
		goto F
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eT
	Fn1867(m, b+3600, b+656, 68240, 1147224)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bJ
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	s = b + 640
	l = b + 624
	dc = m.G0
	j = dc - 32
	m.G0 = j
	bK = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if bK != 1 {
		goto G
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l)+8))
	gf = *(*float64)(unsafe.Add(a, uint32(s)))
	gg = *(*float64)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(eU == 1) & base.F64_eq(gf, gg)
i:
	m.G0 = j + 32
	if A == 0 {
		goto H
	}
	gj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = gj
	bL = 4679425830303039488
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bM
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bM
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eZ
	Fn616(m, b+3600, b+608, b+592)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if base.F64_eq(gk, float64(0)) != 0 {
		goto I
	}
H:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e1
	Fn1756(m, b+416)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	cz = Fn1760(m, aj, 37)
	a = m.M
	e = cz
	goto y
o:
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bv = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = L
	cj = *(*float64)(unsafe.Add(a, uint32(l4)))
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bw != 1 {
		goto J
	}
	if p != 1 {
		goto e
	}
	if base.F64_ne(cj, L) != 0 {
		goto e
	}
	goto b
A:
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	Fn1867(m, b+1456, b+896, 68168, 1273224)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bt
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	f8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bt
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bu
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eo
	Fn1159(m, b+3600, b+880, b+864, b+848)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
B:
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ea
	f7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = f7
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aq = 72
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[6]))))
	O = ap * 12
	y = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	cM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	if uint32(cM) <= uint32(y) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7]))) = y + ar
	cN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(y)>>4)))) = uint8(aq)
	o = y
L:
	z = g + o
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ec
	as = b + 768
	h = *(*float64)(unsafe.Add(a, uint32(as)))
	bl = *(*int64)(unsafe.Add(a, uint32(as)+8))
	bm = bl + -1
	if 3 < uint64(bm) {
		goto j
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto M
	}
	bn = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bn) {
		goto N
	}
	bo = bn
O:
	D = bo
p:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cS + o
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	if D == 0 {
		goto P
	}
	bq = D
Q:
	*(*int64)(unsafe.Add(a, uint32(aw+cR)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(o)
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ed
	Fn804(m, b+3600, b+752, b+736)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eh
	goto b
K:
	cO = Fn1760(m, ar, aq)
	a = m.M
	o = cO
	goto L
j:
	D = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto p
M:
	if base.F64_ge(h, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
R:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	av = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
S:
	D = base.I64_extend_i32_u(av) | -2212217395085312
	goto p
N:
	bo = 9221120237041090560
	goto O
q:
	cP = 0
	at = Fn1738(m, cP, 4)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	P = at + cQ
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(h, float64(0))
	if uint64(bp) < 4294967296 {
		goto T
	}
	au = 2
U:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = au
	av = at
	goto S
T:
	au = 1
	goto U
P:
	bq = -2243003720663040
	goto Q
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = ck
	if az&255 != 32 {
		goto V
	}
	by = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = by
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cl
	aB = g + aA
	E = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+1120)))
	cm = *(*float64)(unsafe.Add(a, uint32(aB)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	et = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = E
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ew
	Fn734(m, b+1504, b+944, b+928, b+912)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
W:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ci
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto b
	}
	c0 = 0
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE == c0 {
		goto s
	}
	if uint32(e) < uint32(aE) {
		goto X
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = int32(uint32(e) >> 5)
	aG = c1 + aF&134217472 + aF&224
	eD = *(*int64)(unsafe.Add(a, uint32(aG)))
	eE = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if eD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(eE^-1) == 0 {
		goto s
	}
X:
	c2 = *(*int32)(unsafe.Add(a, _consts[4]))
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(e)>>9)))) = uint8(c3)
s:
	goto b
e:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	az = ay
	bx = base.I64_extend_i32_u(ay) & 255
	ck = f9
	goto r
J:
	ax = base.I32_wrap_i64(bw)
	if ax&-129 != 67 {
		goto Y
	}
	if p&127 == 67 {
		goto Z
	}
Y:
	if ax != p {
		az = p
		bx = bv
		ck = L
		goto r
	}
	if base.I32_trunc_sat_f64_u(cj) != base.I32_trunc_sat_f64_u(L) {
		goto e
	}
	goto b
Z:
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = es
	cW = Fn1850(m, b+1056, b+1040)
	a = m.M
	if cW != 0 {
		goto b
	}
	goto e
V:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bz
	Fn1867(m, b+1456, b+1024, 31320, 1273296)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bB = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bB
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cn
	aD = g + aC
	F = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+1120)))
	co = *(*float64)(unsafe.Add(a, uint32(aD)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = F
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eA
	Fn1166(m, b+3600, b+1008, b+992, b+976, b+960)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eC
	goto W
t:
	f2 = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f3
	m.G0 = b + 3616
	return
aa:
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gt = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f1
	Fn1867(m, b+3600, b+32, 68240, 1148016)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	Fn1756(m, b+16)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fY
	Fn1867(m, b+3600, b+64, 4392, 1147944)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f0
	ag = b + 1472
	goto t
u:
	Fn1758(m, 42, 68032)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn1758(m, 42, 67216)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a9 = 72
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[6]))))
	ae = ba * 12
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	dG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	if uint32(dG) <= uint32(B) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7]))) = B + bb
	dH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(B)>>4)))) = uint8(a9)
	w = B
ae:
	C = g + w
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	b1 = 4648488871632306176
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b1
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b1
	bc = b + 576
	i = *(*float64)(unsafe.Add(a, uint32(bc)))
	b3 = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	b4 = b3 + -1
	if 3 < uint64(b4) {
		goto k
	}
	switch base.I32_wrap_i64(b4) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto af
	}
	b5 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(b5) {
		goto ag
	}
	b6 = b5
ah:
	K = b6
v:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = dM + w
	*(*int32)(unsafe.Add(a, uint32(bg))) = 1
	if K == 0 {
		goto ai
	}
	b8 = K
aj:
	*(*int64)(unsafe.Add(a, uint32(bg+dL)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = k
	b9 = 4648488871632306176
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(w)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cb
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fV
	Fn214(m, b+3600, b+560, b+544, b+528, b+512)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cd
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	Fn471(m, b+1184, b+496, b+480, b+464, b+448)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fX
	Fn1756(m, b+432)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fS
	Fn1867(m, b+3600, b+688, 4392, 1147152)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fU
	ag = b + 1504
	goto t
C:
	gc = *(*float64)(unsafe.Add(a, uint32(aH)))
	Q = base.I32_trunc_sat_f64_u(gc)
	if aI == Q {
		q = 1
		goto c
	}
	c5 = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + Q
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if c6 != aJ {
		goto ak
	}
	if bG == 195 {
		goto al
	}
	c7 = Fn1848(m, aI, Q, aJ)
	a = m.M
	q = c7
	goto c
ak:
	q = c5
	goto c
al:
	eH = *(*int64)(unsafe.Add(a, uint32(S+4)))
	eI = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[23])))
	eJ = *(*int64)(unsafe.Add(a, uint32(S+5)))
	eK = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	q = base.B2i32(eH == eI) & base.B2i32(eJ == eK)
	goto c
E:
	gd = *(*float64)(unsafe.Add(a, uint32(aK)))
	T = base.I32_trunc_sat_f64_u(gd)
	if aL == T {
		r = 1
		goto d
	}
	c8 = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = U + T
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if c9 != aM {
		goto am
	}
	if bH == 195 {
		goto an
	}
	da = Fn1848(m, aL, T, aM)
	a = m.M
	r = da
	goto d
am:
	r = c8
	goto d
an:
	eN = *(*int64)(unsafe.Add(a, uint32(V+4)))
	eO = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	eP = *(*int64)(unsafe.Add(a, uint32(V+4)))
	eQ = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	r = base.B2i32(eN == eO) & base.B2i32(eP == eQ)
	goto d
F:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e3
	Fn1867(m, b+3600, b+400, 68192, 1147296)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bO
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bP = base.I64_extend_i32_u(W) & 255
	cp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if bO&4294967167 != 67 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cp
	if W&255 != 32 {
		goto ap
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = g + aP
	H = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+1120)))
	cq = *(*float64)(unsafe.Add(a, uint32(aQ)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = H
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e8
	Fn734(m, b+3600, b+144, b+128, b+112)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fa
	t = b + 1456
l:
	fC = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fD
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bU
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fE
	Fn1867(m, b+3600, b+96, 68192, 1147872)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	aX = b + 80
	aY = 68208
	aZ = 9
	bX = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if bX&-129 == 67 {
		goto aq
	}
	u = 0
f:
	if u != 0 {
		goto ab
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fK
	a0 = b + 48
	a1 = 68224
	a2 = 8
	bY = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if bY&-129 == 67 {
		goto ar
	}
	v = 0
g:
	if v != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(n)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cs
	a3 = g + n
	*(*float64)(unsafe.Add(a, uint32(a3)+1128)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = base.I64_extend_i32_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(a3)+1136)) = uint8(ad)
	if uint32(ad) < 3 {
		goto m
	}
	dA = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a4 == dA {
		goto m
	}
	if uint32(n) < uint32(a4) {
		goto as
	}
	dB = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = int32(uint32(n) >> 5)
	a6 = dB + a5&134217472 + a5&224
	fP = *(*int64)(unsafe.Add(a, uint32(a6)))
	fQ = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	if fP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(fQ^-1) == 0 {
		goto m
	}
as:
	dC = *(*int32)(unsafe.Add(a, _consts[4]))
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(n)>>9)))) = uint8(dD)
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(a7)
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 37
	a8 = g + a7
	gq = *(*float64)(unsafe.Add(a, uint32(a8)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = gq
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b))) = fR
	Fn1756(m, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = base.I32_wrap_i64(bK)
	if aO&-129 != 67 {
		goto at
	}
	if aN&-129 == 67 {
		eV = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(j))) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = eY
		dd = Fn1850(m, j+16, j)
		a = m.M
		A = dd
		goto i
	}
at:
	if aO != aN {
		A = 0
		goto i
	}
	gh = *(*float64)(unsafe.Add(a, uint32(s)))
	gi = *(*float64)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(gh) == base.I32_trunc_sat_f64_u(gi))
	goto i
ao:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bP
	*(*float64)(unsafe.Add(a, uint32(l2))) = cp
	if W&255 == 0 {
		goto ac
	}
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bS
	bT = 4679426929814667264
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bT
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bS
	Fn529(m, b+1472, b+384, 68192, b+368, 1147368, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = J
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fl
	if J == 0 {
		goto u
	}
	if J != 7 {
		goto au
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.I32_trunc_sat_f64_u(gl) == 0 {
		goto u
	}
au:
	dm = 0
	aS = *(*int32)(unsafe.Add(a, _consts[26]))
	aT = Fn1738(m, dm, 6)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = aT + dn
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aU))) = aS + 190
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aT)
	do = 0
	aV = Fn1738(m, do, 6)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = aV + dp
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS + 191
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(aV)
	if base.I32_wrap_i64(J) != 32 {
		goto av
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fr
	Fn734(m, b+1392, b+272, b+256, b+240)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	t = b + 1392
	goto l
ap:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fc
	Fn1867(m, b+1408, b+224, 31320, 1273368)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bR
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = g + dj
	cr = *(*float64)(unsafe.Add(a, uint32(aR)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = cr
	I = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+1120)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = I
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fg
	Fn1166(m, b+3600, b+208, b+192, b+176, b+160)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fi
	t = b + 1456
	goto l
av:
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ft
	Fn1867(m, b+1360, b+352, 31320, 1273440)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fw
	Fn1166(m, b+1392, b+336, b+320, b+304, b+288)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	t = b + 1392
	goto l
aq:
	gn = *(*float64)(unsafe.Add(a, uint32(aX)))
	X = base.I32_trunc_sat_f64_u(gn)
	if aY == X {
		u = 1
		goto f
	}
	du = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = Y + X
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dv != aZ {
		goto aw
	}
	if bX == 195 {
		goto ax
	}
	dw = Fn1848(m, aY, X, aZ)
	a = m.M
	u = dw
	goto f
aw:
	u = du
	goto f
ax:
	fF = *(*int64)(unsafe.Add(a, uint32(Z+4)))
	fG = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	fH = *(*int64)(unsafe.Add(a, uint32(Z+5)))
	fI = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	u = base.B2i32(fF == fG) & base.B2i32(fH == fI)
	goto f
ar:
	gp = *(*float64)(unsafe.Add(a, uint32(a0)))
	aa = base.I32_trunc_sat_f64_u(gp)
	if a1 == aa {
		v = 1
		goto g
	}
	dx = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = ab + aa
	dy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dy != a2 {
		goto ay
	}
	if bY == 195 {
		goto az
	}
	dz = Fn1848(m, a1, aa, a2)
	a = m.M
	v = dz
	goto g
ay:
	v = dx
	goto g
az:
	fL = *(*int64)(unsafe.Add(a, uint32(ac+4)))
	fM = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	fN = *(*int64)(unsafe.Add(a, uint32(ac+4)))
	fO = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	v = base.B2i32(fL == fM) & base.B2i32(fN == fO)
	goto g
ad:
	dI = Fn1760(m, bb, a9)
	a = m.M
	w = dI
	goto ae
k:
	K = b3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
af:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	bf = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aB:
	K = base.I64_extend_i32_u(bf) | -2212217395085312
	goto v
ag:
	b6 = 9221120237041090560
	goto ah
w:
	dJ = 0
	bd = Fn1738(m, dJ, 4)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	af = bd + dK
	b7 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(i, float64(0))
	if uint64(b7) < 4294967296 {
		goto aC
	}
	be = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = be
	bf = bd
	goto aB
aC:
	be = 1
	goto aD
ai:
	b8 = -2243003720663040
	goto aj
}
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, bq, ey, ez, eA, eB, eC, eD, eE, br, e, bs, eF, eG, eH, eI int64
	var bt, bu, eJ, eK, bv, eL, eM, eN, eO, eP, eQ, bw, bx, eR, eS, eT int64
	var eU, eV, eW, eX, ax, U, eY, eZ, e0, e1, by, bz, bA, bB, bC, e2 int64
	var e3, e4, e5, bD, bE, e6, e7, bF, e8, e9, bG, fa, fb, fc, fd, A int64
	var bH, fe, ff, fg, fh, fi, fj, fk, bI, bJ, fl, fm, fn, fo, B, bK int64
	var fp, fq, fr, bL, fs, ft, fu, fv, fw, bM, fx, fy, ay, fz, fA, fB int64
	var fC, bN, fD, fE, fF, fG, fH, fI, bO, az, fJ, fK, bP, bQ, aA, bR int64
	var aB, bS, bT, V, bU, bV, bW, fL, aC, fM, fN, fO, fP, bX, aD, fQ int64
	var fR, bY, bZ, aE, b0, aF, b1, b2, W, b3, b4, b5, fS, b6, C, b7 int64
	var fT, fU, fV, fW, fX, fY, fZ int64
	var f0, b, aG, f1, b8, f2, aH, b9, f3, c, i, n, j, f4, aI, D int32
	var ca, cb, cc, cd, X, ce, f5, f6, cf, cg, E, aJ, f7, ch, f8, ci int32
	var cj, f9, ck, Y, ga, aK, aL, Z, cl, cm, gb, aa, aM, ab, gc, cn int32
	var F, co, cp, gd, cq, cr, ge, cs, aN, gf, gg, ct, aO, cu, cv, G int32
	var cw, gh, gi, aP, aQ, aR, gj, cx, gk, s, gl, cy, cz, gm, gn, gp int32
	var ac, aS, gq, gr, cA, cB, cC, cD, cE, ad, gs, aT, aU, gt, cF, cG int32
	var gu, ae, cH, gv, cI, cJ, gw, cK, aV, gx, cL, gy, gz, gA, cM, gB int32
	var gC, gD, cN, gE, gF, gG, gH, gI, o, cO, cP, H, d, af, gJ, aW int32
	var I, cQ, ag, cR, gK, gL, cS, cT, J, aX, gM, cU, gN, cV, cW, gO int32
	var cX, ah, gP, aY, aZ, ai, cY, cZ, gQ, aj, a0, ak, gR, c0, K, c1 int32
	var c2, gS, c3, c4, gT, c5, a1, gU, gV, c6, a2, c7, c8, L, c9, gW int32
	var gX, a3, a4, a5, gY, da, gZ, t, g0, db, dc, a6, dd, g1, g2, g3 int32
	var al, a7, g4, g5, de, df, dg, dh, di, am, g6, a8, a9, g7, dj, dk int32
	var g8, an, dl, g9, dm, dn, ha, p, q, do, ba, bb, hb, hc, hd, he int32
	var hf, hg, dp, dq, dr, hh, hi, f, hj, ds, hk, dt, du, hl, hm, bc int32
	var k, ao, hn, ho, hp, dv, dw, dx, hq, dy, dz, dA, hr, dB, hs, dC int32
	var dD, dE, dF, ht, dG, dH, dI, dJ, dK, dL, N, bd, dM, dN, dO, ap int32
	var dP, be, bf, hu, hv, hw, hx, hy, hz, dQ, dR, dS, hA, hB, g, hC int32
	var dT, hD, dU, dV, dW, hE, hF, hG, dX, hH, dY, hI, hJ, hK, dZ, hL int32
	var hM, hN, d0, hO, hP, u, O, hQ, hR, hS, bg, hT, aq, bh, v, hU int32
	var hV, hW, hX, hY, ar, hZ, h0, h1, h2, h3, h4, d1, d2, d3, d4, d5 int32
	var as, bi, d6, d7, d8, bj, h5, P, l, at, h6, d9, h7, ea, h8, eb int32
	var ec, h9, ia, w, Q, ib, ic, id, bk, ie, au, bl, x, ig, ih, ii int32
	var ij, ik, av, il, im, in, io, ip, iq, ed, ee, ef, eg, eh, R, ir int32
	var ei, ej, ek, el, bm, is, it, iu, iv, iw, ix, em, en, eo, iy, ep int32
	var eq, iz int32
	var bn, er, es, h, iA, S, y, iB, iC, et, bo, aw, bp, iD, T, z float64
	var eu, iE, iF, ev, iG, iH, ew, iI, ex, iJ float64
	_, _, _, _, _, _, _ = hM, hR, hZ, h2, ic, il, io
	r = 0
	f0 = m.G0
	b = f0 - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = base.I32_wrap_i64(bq)
	if aG != 6 {
		goto F
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ez
	Fn797(m, b+688, b+560)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto b
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	er = *(*float64)(unsafe.Add(a, uint32(b)+688))
	br = eA
	es = er
	aH = base.I32_trunc_sat_f64_u(er)
	b9 = 65536
G:
	f3 = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = c + aH
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	j = b9 | n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aH == f3 {
		goto d
	}
	if n != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = es
	f4 = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = f4 * 20
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ca = aI + D
	if base.I32_wrap_i64(e) != 5 {
		goto I
	}
	if aI < 1 {
		goto d
	}
	cb = base.I32_trunc_sat_f64_u(h)
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto J
	}
	cd = cc
K:
	X = D
L:
	ce = c + X
	f5 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	if f5 != cd {
		goto M
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ce+18))))
	if f6&255 == 5 {
		s = X
		goto e
	}
M:
	cf = X + 20
	if cf < ca {
		X = cf
		goto L
	}
d:
	if n != 0 {
		goto f
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	Fn807(m, l0, b+16, b, l3)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto b
	}
a:
	m.G0 = b + 704
	return
F:
	b8 = base.I32_trunc_sat_f64_u(bn)
	if b8 == 0 {
		goto N
	}
	if aG == 7 {
		br = bq
		es = bn
		aH = b8
		b9 = 0
		goto G
	}
N:
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eE
	Fn807(m, l0, b+592, b+576, l3)
	a = m.M
	f2 = m.ExcPending
	if f2 == 0 {
		goto a
	}
b:
	return
g:
	l = P + -1
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if n == 0 {
		ei = at
		goto l
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[14]))
	if at != 0 {
		goto O
	}
	d9 = i + 12
P:
	h7 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if at != 0 {
		goto Q
	}
	ea = 20
R:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h7+l*ea+16))))
	if h8&1 != 0 {
		eb = -2
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c+l4+n<<2&28))) = l | n<<16
	eb = -3
S:
	ec = *(*int32)(unsafe.Add(a, _consts[27]))
	if ec != 0 {
		ed = ec
		goto m
	}
	h9 = 0
	ia = m.G0
	w = ia - 32
	m.G0 = w
	Q = 81920
n:
	ib = *(*int32)(unsafe.Add(a, _consts[2]))
	if ib != 0 {
		goto T
	}
	Fn1762(m)
	a = m.M
	goto n
f:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	if aG != 6 {
		goto U
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eR
	cL = base.I32_wrap_i64(bx)
	if cL == 7 {
		goto o
	}
	if cL != 33 {
		goto V
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eT
	Fn799(m, b+672, b+384)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto b
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	iB = *(*float64)(unsafe.Add(a, uint32(b)+672))
	et = iB
	ax = eU
W:
	if base.I32_wrap_i64(ax) != 0 {
		aw = et
		U = ax
		goto X
	}
Y:
	gC = Fn655(m)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	bo = base.F64_convert_i32_u(gC)
p:
	aw = bo
	U = 7
X:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aw
	if base.I32_wrap_i64(U) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		goto Z
	}
q:
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e1
	Fn807(m, l0, b+48, b+32, l3)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto b
	}
	goto a
r:
	if base.F64_lt(y, float64(0)) != 0 {
		goto aa
	}
	cK = 2147483647
ab:
	if base.F64_ne(y, y) != 0 {
		goto ac
	}
	aV = cK
ad:
	if aV != 0 {
		P = aV
		goto g
	}
	goto d
H:
	if base.I32_wrap_i64(e) != 5 {
		goto ae
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cz == 0 {
		goto f
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[14]))
	gp = *(*int32)(unsafe.Add(a, uint32(c+gn+n*24)+8))
	ac = gp + c + 17
	aS = gm
af:
	gq = *(*int32)(unsafe.Add(a, uint32(ac+-5)))
	if gq != base.I32_trunc_sat_f64_u(h) {
		goto ag
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if gr&255 == 5 {
		goto ah
	}
ag:
	cA = aS + 1
	if cz != cA {
		ac = ac + 12
		aS = cA
		goto af
	}
	goto d
e:
	if s == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-gl), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto r
	}
	cy = base.I32_trunc_sat_f64_s(y)
	if cy != 0 {
		P = cy
		goto g
	}
	goto d
I:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cg&8 != 0 {
		goto ai
	}
	if aI < 1 {
		goto d
	}
	E = D
aj:
	aJ = c + E
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if f7 != l3 {
		goto ak
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if ch == base.I32_trunc_sat_f64_u(h) {
		s = E
		goto e
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ch)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	eF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eG
	f8 = Fn1850(m, b+464, b+448)
	a = m.M
	if f8 != 0 {
		s = E
		goto e
	}
ak:
	ci = E + 20
	if ci < ca {
		E = ci
		goto aj
	}
	goto d
J:
	cd = cb
	goto K
ai:
	if cg&32 == 0 {
		goto al
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eI
	cj = b + 688
	f9 = 0
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	iA = *(*float64)(unsafe.Add(a, uint32(b+512)))
	Y = ck + base.I32_trunc_sat_f64_u(iA)
	ga = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aK = ck + ga
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+19)))
	Z = aL & 31
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	cm = int32(1) << (uint(aL) % 32)
	if cm < 16 {
		aa = f9
		goto s
	}
	if 15 < uint32(Z) {
		goto am
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(Z) % 32))
an:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aa = base.I32_trunc_sat_f64_s(S)
s:
	aM = int32(int64(aK) + int64(int32(20)<<(uint(aL)%32)))
	if aa == 0 {
		goto ao
	}
	base.MemoryFill(m, aM, int32(0), aa)
ao:
	if cl < 1 {
		goto ap
	}
	ab = 0
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(aK+ab*20)))
	cn = gc
ar:
	F = cn & int32(int64(int32(2)<<(uint(Z)%32))+int64(int32(-1)))
	if cm < 32769 {
		goto as
	}
	co = 2
	cp = aM + int32(uint32(F)>>(uint(co)%32))*20 + F<<(uint(co)%32)&12
	gd = *(*int32)(unsafe.Add(a, uint32(cp)))
	if gd != 0 {
		goto u
	}
	cq = ab + 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	aN = cq
at:
	if aN != cl {
		ab = aN
		goto aq
	}
ap:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(cj))) = bt
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = bt
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	gg = gf & 223
	*(*uint8)(unsafe.Add(a, uint32(Y)+4)) = uint8(gg)
al:
	ct = c + D
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+19)))
	cu = int32(int64(ct) + int64(int32(20)<<(uint(aO)%32)))
	cv = l3
au:
	G = cv & int32(int64(int32(2)<<(uint(aO)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aO)%32) < 32769 {
		goto av
	}
	cw = 2
	gh = *(*int32)(unsafe.Add(a, uint32(cu+int32(uint32(G)>>(uint(cw)%32))*20+G<<(uint(cw)%32)&12)))
	aP = gh
aw:
	if aP == 0 {
		goto d
	}
	aQ = D + -20 + aP*20
	aR = c + aQ
	gj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if gj != l3 {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if cx == base.I32_trunc_sat_f64_u(h) {
		s = aQ
		goto e
	}
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cx)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eK
	gk = Fn1850(m, b+496, b+480)
	a = m.M
	if gk != 0 {
		s = aQ
		goto e
	}
ax:
	cv = G + 1
	goto au
t:
	gb = Fn1747(m, S)
	a = m.M
	aa = gb
	goto s
am:
	S = base.F64_convert_i32_s(int32(10) << (uint(Z) % 32))
	goto an
ay:
	cs = ab + 1
	*(*uint16)(unsafe.Add(a, uint32(cr))) = uint16(cs)
	aN = cs
	goto at
u:
	cn = F + 1
	goto ar
as:
	cr = aM + F>>3*20 + F<<1&14
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if ge == 0 {
		goto ay
	}
	goto u
av:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cu+G>>3*20+G<<1&14))))
	aP = gi
	goto aw
ah:
	P = aS + 1
	goto g
ae:
	if n == 1 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, _consts[14]))
	cC = n * 24
	cD = cB + cC
	cE = c + cD
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+6)))
	if 11 < uint32(ad) {
		goto az
	}
	if ad == 0 {
		goto f
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	aT = c + gs + 8
	aU = 0
aA:
	gt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if gt == l3 {
		goto aB
	}
	cF = aU + 1
	if ad != cF {
		aT = aT + 12
		aU = cF
		goto aA
	}
	goto d
v:
	gv = *(*int32)(unsafe.Add(a, uint32(c+cH+cC)+8))
	cI = c + gv + ae*12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ == base.I32_trunc_sat_f64_u(h) {
		P = ae
		goto g
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(cI+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cJ)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	eL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eM
	gw = Fn1850(m, b+544, b+528)
	a = m.M
	if gw != 0 {
		P = ae
		goto g
	}
	goto d
aB:
	ae = aU + 1
	cH = cB
	goto v
az:
	cG = Fn942(m, cD, ad, l3)
	a = m.M
	if cG == 0 {
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = cG
	cH = gu
	goto v
aa:
	cK = -2147483648
	goto ab
ac:
	aV = 0
	goto ad
Z:
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	o = base.I32_trunc_sat_f64_u(h)
	cO = 2147483647
	if uint32(o) < uint32(cO) {
		goto aC
	}
	cP = cO
aD:
	bA = e & 4294967295
	bp = aw
	bB = U
aE:
	H = base.I32_trunc_sat_f64_u(bp)
	if H == 0 {
		goto c
	}
	d = c + H
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if af != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bp
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = gJ * 20
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cQ = aW + I
	if bA != 5 {
		goto aG
	}
	if aW < 1 {
		goto c
	}
	ag = I
aH:
	cR = c + ag
	gK = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	if gK != cP {
		goto aI
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cR+18))))
	if gL&255 == 5 {
		t = ag
		goto h
	}
aI:
	cS = ag + 20
	if cS < cQ {
		ag = cS
		goto aH
	}
c:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	fs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fs
	dW = base.I32_wrap_i64(bL)
	if dW == 7 {
		goto w
	}
	if dW != 33 {
		goto aJ
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fu
	Fn799(m, b+672, b+144)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto b
	}
x:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fy
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	dY = base.I32_wrap_i64(ay)
	if dY != 0 {
		goto aK
	}
	hI = Fn663(m)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(hI)
	bN = 7
aL:
	ew = *(*float64)(unsafe.Add(a, uint32(b)+640))
	dZ = base.I32_trunc_sat_f64_u(ew)
	if dZ == 0 {
		goto aM
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if dZ != base.I32_trunc_sat_f64_u(iI) {
		goto aN
	}
aM:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fG
	Fn718(m, b+688, b+80, b+64)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto b
	}
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[28]))
	d0 = *(*int32)(unsafe.Add(a, _consts[27]))
	if d0 != 0 {
		d1 = d0
		goto y
	}
	hO = 0
	hP = m.G0
	u = hP - 32
	m.G0 = u
	O = 81920
z:
	hQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if hQ != 0 {
		goto aO
	}
	Fn1762(m)
	a = m.M
	goto z
U:
	cN = c + base.I32_trunc_sat_f64_u(bn)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+5)))
	switch gE {
	case 0:
		goto aP
	default:
		goto q
	case 7:
		goto aQ
	}
o:
	iC = *(*float64)(unsafe.Add(a, uint32(b)+688))
	cM = c + base.I32_trunc_sat_f64_u(iC)
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(cM)+5)))
	gB = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	et = base.F64_convert_i32_s(gB)
	ax = eX
	goto W
V:
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eW
	Fn797(m, b+688, b+368)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if gA != 7 {
		goto Y
	}
	goto o
aQ:
	gH = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	bo = base.F64_convert_i32_s(gH)
	goto p
aP:
	gF = Fn663(m)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	bo = base.F64_convert_i32_u(gF)
	goto p
aC:
	cP = o
	goto aD
i:
	if p < 65536 {
		goto aR
	}
	q = p + -1
	do = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if do != 0 {
		goto aS
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = q * 20
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c+ba+bb+16))))
	if hb&1 == 0 {
		goto aT
	}
	dp = ba
	dq = bb + 8
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	dr = *(*int32)(unsafe.Add(a, uint32(c+dq+dp)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dr)
	if dr != 0 {
		goto aV
	}
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto a
aF:
	if bA != 5 {
		goto aW
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if dd == 0 {
		goto c
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[14]))
	g3 = *(*int32)(unsafe.Add(a, uint32(c+g2+af*24)+8))
	al = c + 17 + g3
	a7 = g1
aX:
	g4 = *(*int32)(unsafe.Add(a, uint32(al+-5)))
	if g4 != o {
		goto aY
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if g5&255 == 5 {
		goto aZ
	}
aY:
	de = a7 + 1
	if dd != de {
		al = al + 12
		a7 = de
		goto aX
	}
	goto c
h:
	if t == 0 {
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(t-g0), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto A
	}
	db = base.I32_trunc_sat_f64_s(z)
	if db == 0 {
		goto c
	}
	p = db
	goto i
aG:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cT&8 != 0 {
		goto a0
	}
	if aW < 1 {
		goto c
	}
	J = I
a1:
	aX = c + J
	gM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if gM != l3 {
		goto a2
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if cU == o {
		t = J
		goto h
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(aX+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cU)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e3
	gN = Fn1850(m, b+272, b+256)
	a = m.M
	if gN != 0 {
		t = J
		goto h
	}
a2:
	cV = J + 20
	if cV < cQ {
		J = cV
		goto a1
	}
	goto c
a0:
	if cT&32 == 0 {
		goto a3
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e5
	cW = b + 688
	gO = 0
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	iD = *(*float64)(unsafe.Add(a, uint32(b+320)))
	ah = cX + base.I32_trunc_sat_f64_u(iD)
	gP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aY = cX + gP
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+19)))
	ai = aZ & 31
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	cZ = int32(1) << (uint(aZ) % 32)
	if cZ < 16 {
		aj = gO
		goto B
	}
	if 15 < uint32(ai) {
		goto a4
	}
	T = base.F64_convert_i32_u(int32(5) << (uint(ai) % 32))
a5:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aj = base.I32_trunc_sat_f64_s(T)
B:
	a0 = int32(int64(aY) + int64(int32(20)<<(uint(aZ)%32)))
	if aj == 0 {
		goto a6
	}
	base.MemoryFill(m, a0, int32(0), aj)
a6:
	if cY < 1 {
		goto a7
	}
	ak = 0
a8:
	gR = *(*int32)(unsafe.Add(a, uint32(aY+ak*20)))
	c0 = gR
a9:
	K = c0 & int32(int64(int32(2)<<(uint(ai)%32))+int64(int32(-1)))
	if cZ < 32769 {
		goto ba
	}
	c1 = 2
	c2 = a0 + int32(uint32(K)>>(uint(c1)%32))*20 + K<<(uint(c1)%32)&12
	gS = *(*int32)(unsafe.Add(a, uint32(c2)))
	if gS != 0 {
		goto D
	}
	c3 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	a1 = c3
bb:
	if a1 != cY {
		ak = a1
		goto a8
	}
a7:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(cW))) = bD
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = bD
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	gV = gU & 223
	*(*uint8)(unsafe.Add(a, uint32(ah)+4)) = uint8(gV)
a3:
	c6 = c + I
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+19)))
	c7 = int32(int64(c6) + int64(int32(20)<<(uint(a2)%32)))
	c8 = l3
bc:
	L = c8 & int32(int64(int32(2)<<(uint(a2)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a2)%32) < 32769 {
		goto bd
	}
	c9 = 2
	gW = *(*int32)(unsafe.Add(a, uint32(c7+int32(uint32(L)>>(uint(c9)%32))*20+L<<(uint(c9)%32)&12)))
	a3 = gW
be:
	if a3 == 0 {
		goto c
	}
	a4 = I + -20 + a3*20
	a5 = c + a4
	gY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if gY != l3 {
		goto bf
	}
	da = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if da == o {
		t = a4
		goto h
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(da)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bE
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e7
	gZ = Fn1850(m, b+304, b+288)
	a = m.M
	if gZ != 0 {
		t = a4
		goto h
	}
bf:
	c8 = L + 1
	goto bc
C:
	gQ = Fn1747(m, T)
	a = m.M
	aj = gQ
	goto B
a4:
	T = base.F64_convert_i32_s(int32(10) << (uint(ai) % 32))
	goto a5
bg:
	c5 = ak + 1
	*(*uint16)(unsafe.Add(a, uint32(c4))) = uint16(c5)
	a1 = c5
	goto bb
D:
	c0 = K + 1
	goto a9
ba:
	c4 = a0 + K>>3*20 + K<<1&14
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	if gT == 0 {
		goto bg
	}
	goto D
bd:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c7+L>>3*20+L<<1&14))))
	a3 = gX
	goto be
A:
	if base.F64_lt(z, float64(0)) != 0 {
		goto bh
	}
	dc = 2147483647
bi:
	if base.F64_ne(z, z) != 0 {
		goto bj
	}
	a6 = dc
bk:
	if a6 == 0 {
		goto c
	}
	p = a6
	goto i
bh:
	dc = -2147483648
	goto bi
bj:
	a6 = 0
	goto bk
aZ:
	p = a7 + 1
	goto i
aW:
	if af == 1 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, _consts[14]))
	dg = af * 24
	dh = df + dg
	di = c + dh
	am = int32(*(*uint16)(unsafe.Add(a, uint32(di)+6)))
	if 11 < uint32(am) {
		goto bl
	}
	if am == 0 {
		goto c
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	a8 = c + g6 + 8
	a9 = 0
bm:
	g7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if g7 == l3 {
		goto bn
	}
	dj = a9 + 1
	if am != dj {
		a8 = a8 + 12
		a9 = dj
		goto bm
	}
	goto c
E:
	g9 = *(*int32)(unsafe.Add(a, uint32(c+dl+dg)+8))
	dm = c + g9 + an*12
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn == o {
		p = an
		goto i
	}
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(dm+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dn)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e9
	ha = Fn1850(m, b+352, b+336)
	a = m.M
	if ha == 0 {
		goto c
	}
	p = an
	goto i
bn:
	an = a9 + 1
	dl = df
	goto E
bl:
	dk = Fn942(m, dh, am, l3)
	a = m.M
	if dk == 0 {
		goto c
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[14]))
	an = dk
	dl = g8
	goto E
aR:
	iF = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if H == base.I32_trunc_sat_f64_u(iF) {
		bc = -1
		goto bo
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fk
	Fn718(m, b+688, b+240, b+224)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, _consts[28]))
	bc = hm
bo:
	k = p + -1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ao != 0 {
		goto bp
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dv = c + hn + k*20
	dw = 0
bq:
	dx = b + 688
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dv+16))))
	if hq&1 != 0 {
		goto br
	}
	dy = dw
bs:
	if ao != 0 {
		goto bt
	}
	dz = 0
bu:
	dA = dz | k
	hr = 0
	dB = *(*int32)(unsafe.Add(a, _consts[27]))
	if dB == hr {
		goto bv
	}
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	dG = dB
	dH = hs
bw:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(dx))) = bI
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = bI
	dI = 15
	dJ = l3 ^ j<<(uint(dI)%32)
	dK = (int32(uint32(dJ)>>(uint(dI)%32)) ^ dJ) * -2048144777
	dL = (int32(uint32(dK)>>13) ^ dK) * -1028477379
	N = dH + dG + (int32(uint32(dL)>>16)^dL)&4095*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	bd = l4 + 32
	dM = *(*int32)(unsafe.Add(a, uint32(c+bd)))
	if dM != 0 {
		goto bx
	}
	dN = bd
by:
	if dM != j {
		goto bz
	}
	dO = bd
bA:
	ap = c + dO
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ap))) = j
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if dP != 0 {
		goto bB
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = k * 20
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c+be+bf+16))))
	if hu&1 == 0 {
		goto bC
	}
	dQ = be
	dR = bf + 8
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	dS = *(*int32)(unsafe.Add(a, uint32(c+dR+dQ)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dS)
	if dS != 0 {
		goto bE
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto a
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = c + hk
	du = q << 3
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(dt+q+du&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	iE = *(*float64)(unsafe.Add(a, uint32(dt+du+q&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iE
	goto a
aT:
	hi = m.G0
	f = hi - 48
	m.G0 = f
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = hj + (ba + bb)
	eu = *(*float64)(unsafe.Add(a, uint32(ds)+8))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(ds)+17)))
	if A != 58 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = eu
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	bH = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(f))) = bH
	Fn1847(m, f+32, f)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
bH:
	m.G0 = f + 48
	goto a
aS:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[14]))
	he = *(*int32)(unsafe.Add(a, uint32(c+hd+do*24)+8))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c+he+q*12+16))))
	if hf&1 == hc {
		goto bF
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = hg
	dq = q<<3 + q&-8 + 8
	goto aU
aV:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fd
	Fn1170(m, l0, b+176, b+160)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	goto a
bG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = eu
	goto bH
bp:
	ho = *(*int32)(unsafe.Add(a, _consts[14]))
	hp = *(*int32)(unsafe.Add(a, uint32(c+ho+ao*24)+8))
	dv = c + hp + k*12
	dw = ao << 16
	goto bq
br:
	dy = 0
	goto bs
bt:
	dz = dy
	goto bu
bv:
	dC = 0
	dD = 81920
	dE = Fn1760(m, dD, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = dE
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dE+dF, dC, dD)
	ht = *(*int32)(unsafe.Add(a, _consts[27]))
	dG = ht
	dH = dF
	goto bw
bx:
	dN = l4 + 48
	goto by
bz:
	dO = dN
	goto bA
bI:
	hD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = c + hD
	dV = k << 3
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(dU+k+dV&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr
	iG = *(*float64)(unsafe.Add(a, uint32(dU+dV+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iG
	goto a
bC:
	hB = m.G0
	g = hB - 48
	m.G0 = g
	hC = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = hC + (be + bf)
	ev = *(*float64)(unsafe.Add(a, uint32(dT)+8))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(dT)+17)))
	if B != 58 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = B
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ev
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = B
	bK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(g))) = bK
	Fn1847(m, g+32, g)
	a = m.M
	fp = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fq
bK:
	m.G0 = g + 48
	goto a
bB:
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[14]))
	hx = *(*int32)(unsafe.Add(a, uint32(c+hw+dP*24)+8))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(c+hx+k*12+16))))
	if hy&1 == hv {
		goto bI
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dQ = hz
	dR = k<<3 + k&-8 + 8
	goto bD
bE:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fo
	Fn1170(m, l0, b+208, b+192)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto b
	}
	goto a
bJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = ev
	goto bK
w:
	iH = *(*float64)(unsafe.Add(a, uint32(b)+688))
	dX = c + base.I32_trunc_sat_f64_u(iH)
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(dX)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fx
	hH = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(hH)
	goto x
aJ:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fw
	Fn797(m, b+688, b+128)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if hG == 7 {
		goto w
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bM
	goto x
aK:
	if dY == 7 {
		bN = ay
		goto aL
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fC
	Fn807(m, l0, b+112, b+96, l3)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto b
	}
	goto a
aN:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fN
	bp = ew
	bB = bN
	goto aE
y:
	d2 = 15
	d3 = j<<(uint(d2)%32) ^ l3
	d4 = (int32(uint32(d3)>>(uint(d2)%32)) ^ d3) * -2048144777
	d5 = (int32(uint32(d4)>>13) ^ d4) * -1028477379
	as = c + d1 + (int32(uint32(d5)>>16)^d5)&4095*20
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = hN
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = j
	bi = l4 + 32
	d6 = *(*int32)(unsafe.Add(a, uint32(c+bi)))
	if d6 != 0 {
		goto bL
	}
	d7 = bi
bM:
	if d6 != j {
		goto bN
	}
	d8 = bi
bO:
	bj = c + d8
	h5 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = h5
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(bj)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bj))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto a
bP:
	*(*int32)(unsafe.Add(a, _consts[27])) = ar
	h3 = 0
	base.MemoryFill(m, c+ar, h3, int32(81920))
	h4 = *(*int32)(unsafe.Add(a, _consts[27]))
	d1 = h4
	goto y
bQ:
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = h0
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	fL = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(fL) >> 20)
	h1 = *(*int32)(unsafe.Add(a, _consts[31]))
	h2 = Fn1732(m, h1, 33561946, u)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = u + 32
	goto bP
bR:
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[7]))) = v + aq
	hV = *(*int32)(unsafe.Add(a, _consts[9]))
	hW = -2
	*(*uint8)(unsafe.Add(a, uint32(hV+int32(uint32(v)>>4)))) = uint8(hW)
	if aq == 0 {
		ar = v
		goto j
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hY+v, hX, aq)
	ar = v
	goto j
aO:
	hR = 0
	fH = *(*int64)(unsafe.Add(a, _consts[32]))
	fI = *(*int64)(unsafe.Add(a, _consts[33]))
	bO = fH + fI
	az = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	fJ = *(*int64)(unsafe.Add(a, _consts[35]))
	if fJ < 51 {
		aB = az
		goto bS
	}
	fK = *(*int64)(unsafe.Add(a, _consts[36]))
	bP = fK << 1
	bQ = 134217728
	if bP < bQ {
		goto bT
	}
	aA = bQ
bU:
	if az < aA {
		goto bV
	}
	bR = az
bW:
	aB = bR
bS:
	bS = 134217728
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if uint64(bT) < uint64(bS) {
		goto bX
	}
	V = 0
bY:
	bU = 1048576
	if uint64(bU) < uint64(V) {
		goto bZ
	}
	bV = bU
b0:
	if uint64(V) < uint64(aB) {
		goto b1
	}
	bW = aB
b2:
	if bO < bW {
		goto b3
	}
	*(*int64)(unsafe.Add(a, _consts[32])) = 0
	Fn1781(m, bO)
	a = m.M
b3:
	if uint32(O) < 8193 {
		goto b4
	}
	hS = Fn1782(m, O, hO)
	a = m.M
	ar = hS
	goto j
bT:
	aA = bP
	goto bU
bV:
	bR = aA
	goto bW
bX:
	V = int64(uint64(bS-bT) >> 2)
	goto bY
bZ:
	bV = V
	goto b0
b1:
	bW = bV
	goto b2
b4:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[37]))))
	hT = Fn1780(m, bg)
	a = m.M
	if hT == 0 {
		goto bQ
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[6]))))
	bh = bg * 12
	v = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[7])))
	hU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[8])))
	if uint32(hU) <= uint32(v) {
		O = aq
		goto z
	}
	goto bR
bL:
	d7 = l4 + 48
	goto bM
bN:
	d8 = d7
	goto bO
l:
	ej = ei & 65535
	if ej != 0 {
		goto b5
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+12))
	el = l * 20
	bm = c + ek + el
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	if is&1 == 0 {
		goto b6
	}
	em = ek
	en = el + 8
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	eo = *(*int32)(unsafe.Add(a, uint32(c+en+em)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(eo)
	if eo != 0 {
		goto b8
	}
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto a
O:
	d9 = c + h6 + at*24 + 8
	goto P
Q:
	ea = 12
	goto R
m:
	ee = 15
	ef = j<<(uint(ee)%32) ^ l3
	eg = (int32(uint32(ef)>>(uint(ee)%32)) ^ ef) * -2048144777
	eh = (int32(uint32(eg)>>13) ^ eg) * -1028477379
	R = c + ed + (int32(uint32(eh)>>16)^eh)&4095*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = base.I32_trunc_sat_f64_u(h)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	ei = ir
	goto l
b9:
	*(*int32)(unsafe.Add(a, _consts[27])) = av
	ip = 0
	base.MemoryFill(m, c+av, ip, int32(81920))
	iq = *(*int32)(unsafe.Add(a, _consts[27]))
	ed = iq
	goto m
ca:
	il = 0
	im = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = im
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	fS = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fS) >> 20)
	in = *(*int32)(unsafe.Add(a, _consts[31]))
	io = Fn1732(m, in, 33561946, w)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = w + 32
	goto b9
cb:
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[7]))) = x + au
	ih = *(*int32)(unsafe.Add(a, _consts[9]))
	ii = -2
	*(*uint8)(unsafe.Add(a, uint32(ih+int32(uint32(x)>>4)))) = uint8(ii)
	if au == 0 {
		av = x
		goto k
	}
	ij = 0
	ik = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ik+x, ij, au)
	av = x
	goto k
T:
	ic = 0
	fO = *(*int64)(unsafe.Add(a, _consts[32]))
	fP = *(*int64)(unsafe.Add(a, _consts[33]))
	bX = fO + fP
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	fQ = *(*int64)(unsafe.Add(a, _consts[35]))
	if fQ < 51 {
		aF = aD
		goto cc
	}
	fR = *(*int64)(unsafe.Add(a, _consts[36]))
	bY = fR << 1
	bZ = 134217728
	if bY < bZ {
		goto cd
	}
	aE = bZ
ce:
	if aD < aE {
		goto cf
	}
	b0 = aD
cg:
	aF = b0
cc:
	b1 = 134217728
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if uint64(b2) < uint64(b1) {
		goto ch
	}
	W = 0
ci:
	b3 = 1048576
	if uint64(b3) < uint64(W) {
		goto cj
	}
	b4 = b3
ck:
	if uint64(W) < uint64(aF) {
		goto cl
	}
	b5 = aF
cm:
	if bX < b5 {
		goto cn
	}
	*(*int64)(unsafe.Add(a, _consts[32])) = 0
	Fn1781(m, bX)
	a = m.M
cn:
	if uint32(Q) < 8193 {
		goto co
	}
	id = Fn1782(m, Q, h9)
	a = m.M
	av = id
	goto k
cd:
	aE = bY
	goto ce
cf:
	b0 = aE
	goto cg
ch:
	W = int64(uint64(b1-b2) >> 2)
	goto ci
cj:
	b4 = W
	goto ck
cl:
	b5 = b4
	goto cm
co:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[37]))))
	ie = Fn1780(m, bk)
	a = m.M
	if ie == 0 {
		goto ca
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[6]))))
	bl = bk * 12
	x = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[7])))
	ig = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[8])))
	if uint32(ig) <= uint32(x) {
		Q = au
		goto n
	}
	goto cb
b8:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fZ
	Fn1170(m, l0, b+432, b+416)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto b
	}
	goto a
cp:
	iy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ep = c + iy
	eq = l << 3
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(ep+l+eq&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	iJ = *(*float64)(unsafe.Add(a, uint32(ep+eq+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iJ
	goto a
b6:
	ex = *(*float64)(unsafe.Add(a, uint32(bm)+8))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(bm)+17)))
	if C != 58 {
		goto cq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b7
	Fn1847(m, b+688, b+400)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fU
	goto a
b5:
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[14]))
	iv = *(*int32)(unsafe.Add(a, uint32(c+iu+ej*24)+8))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c+iv+l*12+16))))
	if iw&1 == it {
		goto cp
	}
	ix = *(*int32)(unsafe.Add(a, uint32(i)+12))
	em = ix
	en = l<<3 + l&-8 + 8
	goto b7
cq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = ex
	goto a
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ac, aD, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, aE, ck int64
	var cl, aF, ad, aG, cm, cn, co, cp, cq, cr, aH, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, aI, aJ, cB, cC, cD, cE, cF, cG, cH, aK, aL, ae int64
	var cI, cJ, cK, af, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aM, cV int64
	var cW, aN, cX, cY, cZ, c0, c1, c2, ag, aO, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, aP, aQ, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, aR, dt, du, aS, dv, aT, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, aU, w, dG, dH, dI, aV, x, dJ, dK, dL int64
	var aW, aX, dM, dN, dO, dP, dQ, dR, aY, y, dS, dT, dU, aZ, z, dV int64
	var dW, dX, a0, a1 int64
	var dY, b, ah, a2, dZ, d0, d1, a3, d2, d3, d4, d5, d6, ai, d7, a4 int32
	var d8, a5, a6, aj, A, d9, ea, eb, ec, B, ed, a7, C, a8, ee, ef int32
	var eg, eh, ei, ak, ej, ek, el, D, em, en, eo, a9, ba, al, E, ep int32
	var eq, er, es, e, et, bb, F, bc, bd, eu, ev, h, G, am, H, be int32
	var ew, I, J, bf, bg, r, an, bh, bi, ao, bj, bk, bl, f, bm, ex int32
	var ey, K, ap, ez, bn, eA, eB, eC, eD, bo, L, eE, s, bp, bq, br int32
	var eF, bs, eG, eH, bt, bu, eI, eJ, bv, bw, eK, bx, eL, eM, eN, eO int32
	var by, N, eP, t, bz, bA, bB, eQ, bC, eR, eS, bD, bE, eT, eU, bF int32
	var bG, eV, eW, bH, bI, O, eX, P, eY, bJ, aq, u, ar, eZ, e0 int32
	var bK, e1, e2, e3, as, bL, at, bM, au, bN, v, bO, bP, bQ, bR, av float64
	var e4, Q, aw, bS, bT, ax, bU, ay, az, R, e5, S, l, d, e6, T float64
	var aA, bV, i, e7, e8, bW, U, n, e9, fa, V, bX, bY, W, fb, j float64
	var fc, fd, fe, o, aB, bZ, b0, X, b1, b2, p, g, b3, Y, q, ff float64
	var fg, Z, b4, b5, aa, fh, k, fi, b6, fj, b7, aC, fk, ab, b8 float64
	c = 0
	dY = m.G0
	b = dY - 1168
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = base.I32_wrap_i64(ac)
	if ah&-129 == 67 {
		goto f
	}
	if ah < 6 {
		goto f
	}
	aD = ac & 4294967295
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = base.I32_trunc_sat_f64_u(bK)
	if base.B2i32(aD == 7)&base.B2i32(a2 == 0) != 0 {
		goto f
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9&4294967167 != 67 {
		goto H
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cb
I:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	Fn536(m, b+1072, b+880)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if d1 != 6 {
		goto b
	}
	if ah != 9 {
		goto b
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(e1) != 57312 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bK
	if aD != 9 {
		goto b
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cj
	Fn993(m, b+1152, b+864)
	a = m.M
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a3 = base.I32_trunc_sat_f64_u(e2)
	if a3 == 0 {
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2+a3))))
	if d3 != 0 {
		goto b
	}
J:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aE
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cl
	aF = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aE
	Fn832(m, b+1136, b+848, b+832)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if d5 != 6 {
		goto b
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(e3) != 62544 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = d6 + a2
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if d7&32 != 0 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aG = ad & 4294967295
	if aG != 0 {
		goto K
	}
	a4 = base.I32_trunc_sat_f64_u(as)
	if a4 != 0 {
		goto L
	}
	v = float64(4.294967295e+09)
g:
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[6]))))
	aj = a5 * 12
	A = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[8])))
	if uint32(d9) <= uint32(A) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7]))) = A + a6
	ea = *(*int32)(unsafe.Add(a, _consts[9]))
	eb = 72
	*(*uint8)(unsafe.Add(a, uint32(ea+int32(uint32(A)>>4)))) = uint8(eb)
	B = A
N:
	ed = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	C = a7 + B
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ed
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	a8 = B + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, a7+a8, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(B)
	if base.F64_ne(v, float64(0)) != 0 {
		goto O
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
o:
	m.G0 = b + 1168
	return
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	goto o
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	am = base.I32_trunc_sat_f64_u(e5)
	H = G + am
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if be != -1 {
		f = be
		goto p
	}
	S = float64(0)
	ew = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	J = *(*int32)(unsafe.Add(a, uint32(G+(ew-I)+-4)))
	if J < 0 {
		d = S
		goto d
	}
	if 83 <= h {
		goto P
	}
	r = 1
i:
	an = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if -1 < an {
		goto Q
	}
	if J < I {
		d = S
		goto d
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(J-I), base.F64_convert_i32_u(r)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ao = base.I32_trunc_sat_f64_s(l)
R:
	if ao < 0 {
		d = S
		goto d
	}
	bj = ao
S:
	d = base.F64_convert_i32_u(bj)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto r
	}
	f = base.I32_trunc_sat_f64_s(d)
p:
	if f == 0 {
		goto T
	}
	bm = 0
	if bm < f {
		goto U
	}
	ar = bm
	ab = base.F64_convert_i32_s(f)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	b8 = base.F64_convert_i32_s(ar)
	if h != 195 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ab
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aY
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dU
	Fn1001(m, b+1104, b+176, b+160, b+144)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
t:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	Fn1842(m, b+1152, e, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
u:
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if 9218868437227405312 <= base.I64_reinterpret_f64(bT)&9223372036854775807 {
		goto W
	}
	ax = base.F64_trunc(bT)
	bU = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(ax, base.F64_mul(base.F64_trunc(base.F64_mul(ax, float64(2.3283064365386963e-10))), bU)), ax)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto X
	}
	az = ay
Y:
	if base.F64_ne(az, float64(0)) != 0 {
		R = az
		goto h
	}
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
v:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c6
	Fn477(m, b+1152, b+624)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto u
f:
	Fn1758(m, 42, 38104)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cd
	Fn694(m, b+1152, b+896)
	a = m.M
	dZ = m.ExcPending
	if dZ == 0 {
		goto I
	}
a:
	return
b:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aI
	aJ = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aJ
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	Fn832(m, b+1040, b+816, b+800)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if cD&4294967167 != 67 {
		goto Z
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cF
aa:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	Fn619(m, b+1152, b+768, 117)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cI
	if 1 < uint64(ae+-1) {
		goto ab
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto j
	}
w:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cS
	Fn619(m, b+1152, b+720, 121)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(e4, float64(0)) != 0 {
		goto ac
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cU
ad:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cZ
	Fn863(m, b+992, b+672, b+656, b+640)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[6]))))
	al = a9 * 12
	E = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	ep = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	if uint32(ep) <= uint32(E) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7]))) = E + ba
	eq = *(*int32)(unsafe.Add(a, _consts[9]))
	er = 72
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(E)>>4)))) = uint8(er)
	e = E
af:
	et = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	F = bb + e
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	bc = e + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, bb+bc, int32(0), int32(32))
	Q = base.F64_convert_i32_u(e)
	aw = *(*float64)(unsafe.Add(a, uint32(l3)))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aO = ag & 4294967295
	if aO != 0 {
		goto ag
	}
	bS = float64(4.294967295e+09)
	bd = base.I32_trunc_sat_f64_u(aw)
	if bd == 0 {
		R = bS
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aw
	if bd == 0 {
		R = bS
		goto h
	}
	goto v
x:
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I64_reinterpret_f64(bL)&9223372036854775807 <= 9218868437227405311 {
		goto ah
	}
	v = float64(0)
	goto g
y:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	Fn477(m, b+1152, b+64)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto x
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = as
	if aG != 1 {
		goto y
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cn
	goto x
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = as
	if a4 != 0 {
		goto y
	}
	v = float64(4.294967295e+09)
	goto g
ah:
	at = base.F64_trunc(bL)
	bM = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(at, base.F64_mul(base.F64_trunc(base.F64_mul(at, float64(2.3283064365386963e-10))), bM)), at)
	if base.F64_lt(au, float64(0)) != 0 {
		goto ai
	}
	bN = au
aj:
	v = bN
	goto g
ai:
	bN = base.F64_add(au, bM)
	goto aj
M:
	ec = Fn1760(m, a6, 72)
	a = m.M
	B = ec
	goto N
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = v
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	ee = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	Fn872(m, b+1152, b+48, b+32, b+16, b)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ee
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	goto o
Z:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cH
	Fn694(m, b+1152, b+784)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto aa
j:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cM
	Fn619(m, b+1152, b+736, 118)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cO
	goto w
ab:
	if ae == 0 {
		goto j
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cK
	ak = b + 752
	af = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if af != 1 {
		goto ak
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(ak)))
	bR = float64(0)
	D = base.F64_gt(bQ, bR) | base.F64_lt(bQ, bR)
k:
	if D != 0 {
		goto w
	}
	goto j
ak:
	av = *(*float64)(unsafe.Add(a, uint32(ak)))
	if af&-129 == 67 {
		ej = 0
		ek = *(*int32)(unsafe.Add(a, _consts[1]))
		el = *(*int32)(unsafe.Add(a, uint32(ek+base.I32_trunc_sat_f64_u(av))))
		D = base.B2i32(el != ej)
		goto k
	}
	if af == 4 {
		D = base.F64_ne(av, float64(0))
		goto k
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(av) != 0)
	goto k
ac:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aM
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cW
	aN = 4677993166652047360
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
	Fn739(m, b+1040, b+704, b+688)
	a = m.M
	goto ad
ae:
	es = Fn1760(m, ba, 72)
	a = m.M
	e = es
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aw
	if aO != 1 {
		goto v
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c4
	goto u
X:
	az = base.F64_add(ay, bU)
	goto Y
P:
	if !(85 <= uint32(h)) {
		r = 2
		goto i
	}
	if !(87 <= uint32(h)) {
		r = 4
		goto i
	}
	if h == 90 {
		goto al
	}
	bf = 8
am:
	if h == 89 {
		goto an
	}
	bg = bf
ao:
	r = bg
	goto i
al:
	bf = 4
	goto am
an:
	bg = 2
	goto ao
q:
	if base.F64_lt(l, float64(0)) != 0 {
		goto ap
	}
	bh = 2147483647
aq:
	if base.F64_ne(l, l) != 0 {
		goto ar
	}
	bi = bh
as:
	ao = bi
	goto R
Q:
	if an*r+I <= J {
		bj = an
		goto S
	}
	d = S
	goto d
ap:
	bh = -2147483648
	goto aq
ar:
	bi = 0
	goto as
r:
	if base.F64_lt(d, float64(0)) != 0 {
		goto at
	}
	bk = 2147483647
au:
	if base.F64_ne(d, d) != 0 {
		goto av
	}
	bl = bk
aw:
	f = bl
	goto p
at:
	bk = -2147483648
	goto au
av:
	bl = 0
	goto aw
U:
	T = base.F64_convert_i32_u(f)
	K = 0
ax:
	aA = base.F64_convert_i32_s(K)
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ap = K
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	i = base.F64_convert_i32_s(ap)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	ez = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if ez != 9 {
		goto z
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bn = G + base.I32_trunc_sat_f64_u(e7)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+20)))
	if eA != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ap
az:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dk
	Fn535(m, b+976, b+560, b+544)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if eD != 7 {
		goto A
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(e8) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i
	if base.F64_ne(bV, float64(0)) != 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bW = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bW
	j = bW
aB:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto B
	}
	u = base.I32_trunc_sat_f64_s(j)
l:
	if u < f {
		ap = u
		goto ay
	}
	ar = K
	ab = T
	goto s
T:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	Fn535(m, b+912, b+112, b+96)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if ey != 7 {
		goto aC
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(e6) == 0 {
		goto aD
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aD:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	Fn1842(m, b+1152, e, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
z:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aP
	aQ = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aQ
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	df = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dg
	Fn794(m, b+1136, b+608, b+592, b+576)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto az
A:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if eK != 9 {
		goto C
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bx = G + base.I32_trunc_sat_f64_u(fc)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+20)))
	if eL != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	eM = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(eM)
aE:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dv
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aT
	if base.I32_wrap_i64(aT) != 1 {
		goto aF
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	o = fd
aG:
	aB = float64(0)
	if base.F64_gt(o, aB)|base.F64_lt(o, aB) != 1 {
		p = aB
		goto e
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		X = o
		goto aH
	}
	bZ = float64(0)
	b0 = base.F64_trunc(o)
	if base.F64_eq(b0, bZ) != 0 {
		p = bZ
		goto e
	}
	X = b0
aH:
	b1 = float64(0)
	if base.F64_le(X, b1) != 0 {
		p = b1
		goto e
	}
	b2 = float64(9.007199254740991e+15)
	if base.F64_gt(X, b2) != 0 {
		p = b2
		goto e
	}
	p = X
e:
	if base.F64_gt(p, T) != 0 {
		goto aI
	}
	g = p
aJ:
	if base.F64_ne(g, aA) != 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i
	if base.F64_ne(bV, float64(0)) != 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	b3 = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b3
	k = b3
aM:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto D
	}
	u = base.I32_trunc_sat_f64_s(k)
	goto l
aA:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dq
	bo = b + 1136
	L = b + 272
	eE = m.G0
	s = eE - 16
	m.G0 = s
	U = *(*float64)(unsafe.Add(a, uint32(b+256)))
	n = base.F64_add(U, float64(1))
	e9 = *(*float64)(unsafe.Add(a, uint32(b+240)))
	if base.F64_eq(e9, float64(0)) != 0 {
		W = n
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	fa = *(*float64)(unsafe.Add(a, uint32(L)))
	bq = base.I32_trunc_sat_f64_u(fa)
	br = *(*int32)(unsafe.Add(a, uint32(bp+bq)))
	if br != -1 {
		bs = br
		goto aN
	}
	dr = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(s))) = ds
	eF = Fn580(m, s)
	a = m.M
	bs = eF
aN:
	if base.F64_ge(n, base.F64_convert_i32_s(bs)) != 0 {
		W = n
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eG != 67 {
		W = n
		goto m
	}
	V = base.F64_add(base.F64_add(U, U), base.F64_convert_i32_u(bq))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto E
	}
	bt = base.I32_trunc_sat_f64_s(V)
aO:
	bu = bp + bt
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+6)))
	if uint32((eI+8192)&65535) < 64512 {
		goto aP
	}
	bX = base.F64_add(U, float64(2))
aQ:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+4)))
	if eJ&64512 != 55296 {
		goto aR
	}
	bY = bX
aS:
	W = bY
m:
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(bo))) = W
	m.G0 = s + 16
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	j = fb
	goto aB
E:
	eH = Fn1747(m, V)
	a = m.M
	bt = eH
	goto aO
aP:
	bX = n
	goto aQ
aR:
	bY = n
	goto aS
B:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aT
	}
	bv = 2147483647
aU:
	if base.F64_ne(j, j) != 0 {
		goto aV
	}
	bw = bv
aW:
	u = bw
	goto l
aT:
	bv = -2147483648
	goto aU
aV:
	bw = 0
	goto aW
C:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aR
	dt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = du
	aS = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	Fn789(m, b+1136, b+528, b+512)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto aE
aF:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dx
	Fn477(m, b+1152, b+496)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	o = fe
	goto aG
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	if h != 195 {
		goto aX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aU
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dI
	Fn1001(m, b+1104, b+432, b+416, b+400)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
aY:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	Fn1842(m, b+1152, e, b+384)
	a = m.M
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(R, base.F64_trunc(fi)) != 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aI:
	g = T
	goto aJ
aL:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dD
	by = b + 1136
	N = b + 320
	eP = m.G0
	t = eP - 16
	m.G0 = t
	Y = *(*float64)(unsafe.Add(a, uint32(b+304)))
	q = base.F64_add(Y, float64(1))
	ff = *(*float64)(unsafe.Add(a, uint32(b+288)))
	if base.F64_eq(ff, float64(0)) != 0 {
		aa = q
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	fg = *(*float64)(unsafe.Add(a, uint32(N)))
	bA = base.I32_trunc_sat_f64_u(fg)
	bB = *(*int32)(unsafe.Add(a, uint32(bz+bA)))
	if bB != -1 {
		bC = bB
		goto a0
	}
	dE = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dF
	eQ = Fn580(m, t)
	a = m.M
	bC = eQ
a0:
	if base.F64_ge(q, base.F64_convert_i32_s(bC)) != 0 {
		aa = q
		goto n
	}
	eR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if eR != 67 {
		aa = q
		goto n
	}
	Z = base.F64_add(base.F64_add(Y, Y), base.F64_convert_i32_u(bA))
	if base.F64_gt(Z, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(Z, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bD = base.I32_trunc_sat_f64_s(Z)
a1:
	bE = bz + bD
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+6)))
	if uint32((eT+8192)&65535) < 64512 {
		goto a2
	}
	b4 = base.F64_add(Y, float64(2))
a3:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+4)))
	if eU&64512 != 55296 {
		goto a4
	}
	b5 = b4
a5:
	aa = b5
n:
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(by))) = aa
	m.G0 = t + 16
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	k = fh
	goto aM
F:
	eS = Fn1747(m, Z)
	a = m.M
	bD = eS
	goto a1
a2:
	b4 = q
	goto a3
a4:
	b5 = q
	goto a5
D:
	if base.F64_lt(k, float64(0)) != 0 {
		goto a6
	}
	bF = 2147483647
a7:
	if base.F64_ne(k, k) != 0 {
		goto a8
	}
	bG = bF
a9:
	u = bG
	goto l
a6:
	bF = -2147483648
	goto a7
a8:
	bG = 0
	goto a9
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aV = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aV
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dL
	Fn634(m, b+1104, b+480, b+464, b+448)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto aY
aZ:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto G
	}
	O = base.I32_trunc_sat_f64_s(g)
ba:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dN
	Fn790(m, b+1152, b+368)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	b6 = float64(0)
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	b7 = base.F64_add(fj, float64(-1))
	if base.F64_lt(b7, b6) != 0 {
		goto bb
	}
	aC = b7
bc:
	if base.F64_ge(aC, float64(1)) == 0 {
		goto bd
	}
	P = 1
be:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dP
	Fn1055(m, b+960, b+352, P)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dR
	Fn1842(m, b+1152, e, b+336)
	a = m.M
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(R, base.F64_trunc(fk)) != 0 {
		goto bf
	}
	bJ = P + 1
	if bJ < P {
		goto bg
	}
	aq = bJ
bh:
	if base.F64_ge(aC, base.F64_convert_i32_s(aq)) != 0 {
		P = aq
		goto be
	}
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Q
	if f <= O {
		ar = O
		ab = T
		goto s
	}
	K = O
	goto ax
G:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bi
	}
	bH = 2147483647
bj:
	if base.F64_ne(g, g) != 0 {
		goto bk
	}
	bI = bH
bl:
	O = bI
	goto ba
bi:
	bH = -2147483648
	goto bj
bk:
	bI = 0
	goto bl
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
bb:
	aC = b6
	goto bc
bg:
	aq = 2147483647
	goto bh
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ab
	aZ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aZ
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dX
	Fn634(m, b+1104, b+224, b+208, b+192)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, cO, b, bb, bc, au, W, cP, cQ, cR, cS, o, cT, bd, X, be int32
	var bf, bg, av, Y, cU, cV, cW, cX, e, cY, bh, Z, bi, f, aw, ax int32
	var cZ, bj, aa, bk, bl, k, r, c0, c1, c2, bm, bn, ab, bo, c3, J int32
	var bp, ay, x, c4, bq, ac, c5, ad, ae, br, bs, bt, K, az, bu, bv int32
	var aA, aB, bw, bx, aC, y, by, bz, af, bA, c6, aD, bB, p, c7, bC int32
	var z, bD, bE, ag, bF, c8, aE, bG, d, c9, da, db, bH, aF, L, aG int32
	var dc, dd, de, bI, df, bJ, c, l, dg, dh, di, s, aH, bK, aI, bL int32
	var A, aJ, dj, dk, dl, bM, dm, bN, bO, bP, bQ, aK, ah, g, B, N int32
	var dn, bR, do, dp, bS, bT, bU, dq, dr, bV, ds, bW, dt, O, du, bX int32
	var bY, ai, bZ, dv, q, P, b0, dw, Q, aL, b1, C, aM, aj, dx, dy int32
	var dz, b2, dA, b3, ak, b4, dB, aN, b5, al, b6, n, aO, am, R, dC int32
	var b7, dD, dE, b8, b9, ca, dF, dG, cb, dH, cc, dI, dJ, dK, cd, ce int32
	var an, cf, dL, S, cg, T, h, aP, ch, aQ, aR, ci, cj, ck, dM, dN int32
	var dO, aS, dP, cl, cm, cn, co, cp, ao, cq, dQ, D, cr, E, cs, F int32
	var ap, aT, aU, aV, ct, cu, dR, dS, aW int32
	var i, dT, aX, dU, cv, dV, dW, dX, dY, dZ, aY, d0, cw, d1, d2, d3 int64
	var d4, d5, aZ, d6, cx, d7, d8, d9, ea, eb, ec, ed, ee, ef, t, cy int64
	var cz, cA, aq, eg, eh, cB, u, cC, ei, ej, cD, ek, el, em, en, eo int64
	var cE, ep, eq, a0, er, cF, es, et, eu, ev, ew, ex, ey, v, cG, cH int64
	var cI, ar, ez, eA, eB, eC, eD, eE, eF, eG, cJ, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, cK, cL, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2 int64
	var cM, e3, a1, a2, as, e4, G, j, U, a3, e5, V, a4, e6, e7, a5 float64
	var e8, w, H, a6, cN, a7, I, a8, e9, a9, ba float64
	at = 0
	i = 0
	cO = m.G0
	b = cO - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[6]))))
	au = bb * 12
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
	if uint32(cP) <= uint32(W) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7]))) = W + bc
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(W)>>4)))) = uint8(cR)
	o = W
G:
	cT = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	X = bd + o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	be = o + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	base.MemoryFill(m, bd+be, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	cM = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cM
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[6]))))
	av = bf * 12
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7])))
	cU = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[8])))
	if uint32(cU) <= uint32(Y) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7]))) = Y + bg
	cV = *(*int32)(unsafe.Add(a, _consts[9]))
	cW = 72
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(Y)>>4)))) = uint8(cW)
	e = Y
I:
	cY = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bh + e
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 4
	bi = e + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	base.MemoryFill(m, bh+bi, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = l2 & 1
	ax = aw & int32(uint32(l2^-1)>>3)
	if ax == 0 {
		x = at
		goto q
	}
	if f != 72 {
		x = at
		goto q
	}
	cZ = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	e3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = bj + base.I32_trunc_sat_f64_u(e3)
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bk < 1 {
		p = cZ
		goto b
	}
	bl = 0
	k = bl
	r = bl
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c0) <= uint32(r) {
		J = k
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(c1) <= uint32(r) {
		J = k
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dT = *(*int64)(unsafe.Add(a, uint32(bj+c2+r<<3)))
	if dT == 0 {
		J = k
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a1 = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a1
	bm = k + 1
	if -1 < k {
		ab = k
		goto K
	}
	if base.F64_gt(a1, float64(0)) != 0 {
		goto L
	}
	bn = 0
M:
	ab = bn
K:
	if bm < k {
		goto N
	}
	bo = bm
O:
	a2 = base.F64_convert_i32_s(r)
	if 2147483646 < uint32(ab) {
		goto r
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(ab)) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a2
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	dU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dU
	Fn1834(m, e, ab, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a2
P:
	J = bo
h:
	bp = r + 1
	if bp < r {
		goto Q
	}
	ay = bp
R:
	if ay < bk {
		k = J
		r = ay
		goto J
	}
	x = J
q:
	if ax == 0 {
		p = x
		goto b
	}
	if uint32(f+-92) < 4294967284 {
		p = x
		goto b
	}
	as = float64(0)
	c4 = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = bq + base.I32_trunc_sat_f64_u(e4)
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(bq+(c5-ad)+-4)))
	if ae < c4 {
		j = as
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < br {
		aB = br
		goto s
	}
	if 83 <= uint32(f) {
		goto S
	}
	K = 1
i:
	az = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if -1 < az {
		goto T
	}
	if ae < ad {
		j = as
		goto c
	}
	G = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ae-ad), base.F64_convert_i32_u(K)))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aA = base.I32_trunc_sat_f64_s(G)
U:
	if aA < 0 {
		j = as
		goto c
	}
	aB = aA
s:
	j = base.F64_convert_i32_u(aB)
c:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aC = base.I32_trunc_sat_f64_s(j)
V:
	if aC < 1 {
		p = x
		goto b
	}
	y = x
	by = aC
	U = float64(0)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a3 = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a3
	if -1 < y {
		af = y
		goto X
	}
	if base.F64_gt(a3, float64(0)) != 0 {
		goto Y
	}
	bz = 0
Z:
	af = bz
X:
	bA = y + 1
	if 2147483646 < uint32(af) {
		goto v
	}
	if base.F64_ne(a3, base.F64_convert_i32_u(af)) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = U
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	Fn1834(m, e, af, b+480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = U
aa:
	if bA < y {
		goto ab
	}
	aD = bA
ac:
	bB = by + -1
	if bB != 0 {
		y = aD
		by = bB
		U = base.F64_add(U, float64(1))
		goto W
	}
	p = aD
b:
	if aw == 0 {
		d = p
		goto j
	}
	if base.B2i32(f == 36)|base.B2i32(f&-129 == 67) == 0 {
		d = p
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	e5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(c7+base.I32_trunc_sat_f64_u(e5))))
	if bC < 1 {
		d = p
		goto j
	}
	z = p
	bD = bC
	V = float64(0)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a4 = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a4
	if -1 < z {
		ag = z
		goto ae
	}
	if base.F64_gt(a4, float64(0)) != 0 {
		goto af
	}
	bE = 0
ag:
	ag = bE
ae:
	bF = z + 1
	if 2147483646 < uint32(ag) {
		goto w
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(ag)) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = V
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d6
	Fn1834(m, e, ag, b+416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = V
ah:
	if bF < z {
		goto ai
	}
	aE = bF
aj:
	bG = bD + -1
	if bG != 0 {
		z = aE
		bD = bG
		V = base.F64_add(V, float64(1))
		goto ad
	}
	d = aE
j:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ed
	Fn797(m, b+688, b+400)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if da == 7 {
		goto ak
	}
	if d < 1 {
		E = d
		goto d
	}
	db = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = bH + e
	L = db
	aG = bH
al:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ef
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(dc) <= uint32(L) {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(dd) <= uint32(L) {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aG+de)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
l:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cA
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn703(m, b+816, b+384, b+368)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eh
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn1834(m, base.I32_trunc_sat_f64_u(e6), L, b+352)
	a = m.M
	bJ = L + 1
	if d != bJ {
		L = bJ
		aG = aG + 8
		goto al
	}
	E = d
d:
	cs = 0
	if cs < E {
		goto an
	}
	F = cs
ao:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = ap + o
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(aU) <= uint32(F) {
		aW = ap
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(aV) <= uint32(F) {
		aW = ap
		goto x
	}
	if uint32(aU) < uint32(aV) {
		goto ap
	}
	ct = aV
aq:
	cu = (ct - F) << 3
	if cu == 0 {
		goto ar
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	base.MemoryFill(m, ap+dR+F<<3, int32(0), cu)
ar:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = dS
x:
	*(*int32)(unsafe.Add(a, uint32(aW+o))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 912
	return
F:
	cS = Fn1760(m, bc, 72)
	a = m.M
	o = cS
	goto G
H:
	cX = Fn1760(m, bg, 72)
	a = m.M
	e = cX
	goto I
L:
	bn = -1
	goto M
N:
	bo = 2147483647
	goto O
r:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a2
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	dV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cv
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dZ
	Fn794(m, b+848, b+592, b+576, b+560)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		goto P
	}
a:
	return
Q:
	ay = 2147483647
	goto R
S:
	if !(85 <= uint32(f)) {
		K = 2
		goto i
	}
	if !(87 <= uint32(f)) {
		K = 4
		goto i
	}
	if f == 90 {
		goto as
	}
	bs = 8
at:
	if f == 89 {
		goto au
	}
	bt = bs
av:
	K = bt
	goto i
as:
	bs = 4
	goto at
au:
	bt = 2
	goto av
t:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aw
	}
	bu = 2147483647
ax:
	if base.F64_ne(G, G) != 0 {
		goto ay
	}
	bv = bu
az:
	aA = bv
	goto U
T:
	if az*K+ad <= ae {
		aB = az
		goto s
	}
	j = as
	goto c
aw:
	bu = -2147483648
	goto ax
ay:
	bv = 0
	goto az
u:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aA
	}
	bw = 2147483647
aB:
	if base.F64_ne(j, j) != 0 {
		goto aC
	}
	bx = bw
aD:
	aC = bx
	goto V
aA:
	bw = -2147483648
	goto aB
aC:
	bx = 0
	goto aD
Y:
	bz = -1
	goto Z
v:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = U
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cw
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	Fn794(m, b+848, b+528, b+512, b+496)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aa
ab:
	aD = 2147483647
	goto ac
af:
	bE = -1
	goto ag
w:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = V
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cx
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	eb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eb
	Fn794(m, b+848, b+464, b+448, b+432)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto ah
ai:
	aE = 2147483647
	goto aj
ak:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = c + base.I32_trunc_sat_f64_u(e7)
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if dg != 0 {
		goto aE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	s = dh
aF:
	aH = int32(uint32(l2)>>2) & 1
	if ax != 0 {
		goto aG
	}
	Q = d
m:
	if 1 <= Q {
		goto aH
	}
	al = 0
aI:
	if aw == 0 {
		T = al
		goto y
	}
	if s < 1 {
		T = al
		goto y
	}
	b6 = l + 12
	n = al
	aO = c + 8
	am = 0
aJ:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if R != 0 {
		goto aK
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = c + dC + am*20
	b9 = b7 + 18
	ca = b7
aL:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(b9))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	dF = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dF)
	if cJ == 5 {
		S = n
		goto n
	}
	if aH == 0 {
		goto aM
	}
	dG = *(*int32)(unsafe.Add(a, _consts[14]))
	if R != 0 {
		goto aN
	}
	cb = b6
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if R != 0 {
		goto aP
	}
	cc = 20
aQ:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c+dH+am*cc+16))))
	if dI&4 == 0 {
		S = n
		goto n
	}
aM:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eI
	dJ = Fn609(m, b+128)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != -1 {
		S = n
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a9 = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a9
	cd = n + 1
	if -1 < n {
		an = n
		goto aR
	}
	if base.F64_gt(a9, float64(0)) != 0 {
		goto aS
	}
	ce = 0
aT:
	an = ce
aR:
	if cd < n {
		goto aU
	}
	cf = cd
aV:
	if 2147483646 < uint32(an) {
		goto z
	}
	if base.F64_ne(a9, base.F64_convert_i32_u(an)) != 0 {
		goto z
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	Fn1834(m, o, an, b+64)
	a = m.M
	eL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eM
aW:
	S = cf
n:
	cg = am + 1
	if s != cg {
		n = S
		aO = aO + 12
		am = cg
		goto aJ
	}
	T = S
y:
	if l2&2 == 0 {
		E = T
		goto d
	}
	if s < 1 {
		E = T
		goto d
	}
	h = T
	aP = 0
	ch = s
	aQ = c
	aR = c + 18
aX:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if ci != 0 {
		goto aY
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = aR + cj
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ck))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	dM = *(*int32)(unsafe.Add(a, uint32(ck+-14)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dM)
	if cK != 5 {
		D = h
		goto e
	}
	cl = c + cj + aP*20
aZ:
	cm = 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cl+cm))))
	if cn&cm != 0 {
		D = h
		goto e
	}
	if aH == 0 {
		goto a0
	}
	if cn&4 == 0 {
		D = h
		goto e
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	ba = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ba
	co = h + 1
	if -1 < h {
		ao = h
		goto a1
	}
	if base.F64_gt(ba, float64(0)) != 0 {
		goto a2
	}
	cp = 0
a3:
	ao = cp
a1:
	if co < h {
		goto a4
	}
	cq = co
a5:
	if 2147483646 < uint32(ao) {
		goto A
	}
	if base.F64_ne(ba, base.F64_convert_i32_u(ao)) != 0 {
		goto A
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	Fn1834(m, o, ao, b)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eW
a6:
	D = cq
e:
	cr = ch + -1
	if cr != 0 {
		h = D
		aP = aP + 1
		ch = cr
		aQ = aQ + 12
		aR = aR + 20
		goto aX
	}
	E = D
	goto d
k:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	goto l
am:
	if t&4398046511104 != 0 {
		bI = b + 688
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
aE:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	s = di
	goto aF
aG:
	if d != 0 {
		goto a7
	}
	w = float64(0)
a8:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bP = base.I32_trunc_sat_f64_s(w)
a9:
	if 1 <= s {
		goto ba
	}
	Q = d
	goto m
a7:
	bK = -1
	aI = d + bK
	a5 = base.F64_convert_i32_s(aI)
	if bK < aI {
		A = aI
		goto bb
	}
	if base.F64_gt(a5, float64(0)) != 0 {
		goto bc
	}
	bL = 0
bd:
	A = bL
bb:
	if 2147483646 < uint32(A) {
		goto C
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(A)) != 0 {
		goto C
	}
	aJ = c + e
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dj) <= uint32(A) {
		goto be
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(A) < uint32(dk) {
		goto bf
	}
be:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cB
f:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ej
bg:
	en = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eo
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	w = e8
	goto a8
bc:
	bL = -1
	goto bd
C:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a5
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cD
	ek = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	em = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = em
	Fn789(m, b+848, b+336, b+320)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto bg
bf:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+dl+A<<3)))
	if u == 0 {
		cC = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
		goto f
	}
	if u&4398046511104 != 0 {
		bM = b + 688
		*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
B:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bh
	}
	bN = 2147483647
bi:
	if base.F64_ne(w, w) != 0 {
		goto bj
	}
	bO = bN
bk:
	bP = bO
	goto a9
bh:
	bN = -2147483648
	goto bi
bj:
	bO = 0
	goto bk
ba:
	bQ = l + 12
	aK = c + 8
	H = float64(1)
	ah = 0
	g = d
	B = bP
bl:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if N != 0 {
		goto bm
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = c + dn + ah*20
	bT = bR + 18
	bU = bR
bn:
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(bT))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cE
	dq = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dq)
	if cE == 5 {
		I = H
		q = g
		P = B
		goto g
	}
	if aH == 0 {
		goto bo
	}
	dr = *(*int32)(unsafe.Add(a, _consts[14]))
	if N != 0 {
		goto bp
	}
	bV = bQ
bq:
	ds = *(*int32)(unsafe.Add(a, uint32(bV)))
	if N != 0 {
		goto br
	}
	bW = 20
bs:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c+ds+ah*bW+16))))
	if dt&4 == 0 {
		I = H
		q = g
		P = B
		goto g
	}
bo:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	O = Fn609(m, b+304)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if O == -1 {
		I = H
		q = g
		P = B
		goto g
	}
	if base.B2i32(f == 36)&base.B2i32(O < d) != 0 {
		I = H
		q = g
		P = B
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a6 = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a6
	bX = g + 1
	if -1 < g {
		ai = g
		goto bt
	}
	if base.F64_gt(a6, float64(0)) != 0 {
		goto bu
	}
	bY = 0
bv:
	ai = bY
bt:
	if bX < g {
		goto bw
	}
	bZ = bX
bx:
	if O < B {
		goto by
	}
	cN = H
bz:
	a7 = base.F64_convert_i32_s(O)
	if 2147483646 < uint32(ai) {
		goto D
	}
	if base.F64_ne(a6, base.F64_convert_i32_u(ai)) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a7
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	er = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = er
	Fn1834(m, e, ai, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a7
bA:
	I = cN
	q = bZ
	P = O
g:
	b0 = ah + 1
	if s != b0 {
		aK = aK + 12
		H = I
		ah = b0
		g = q
		B = P
		goto bl
	}
	if base.F64_ne(I, float64(0)) != 0 {
		Q = q
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c+e)+4))
	Fn367(m, c+dw, q, 8, 2)
	a = m.M
	Q = q
	goto m
bm:
	do = *(*int32)(unsafe.Add(a, _consts[14]))
	dp = *(*int32)(unsafe.Add(a, uint32(c+do+N*24)+8))
	bS = aK + dp
	bT = bS + 9
	bU = bS
	goto bn
bp:
	bV = c + dr + N*24 + 8
	goto bq
br:
	bW = 12
	goto bs
bu:
	bY = -1
	goto bv
bw:
	bZ = 2147483647
	goto bx
by:
	cN = float64(0)
	goto bz
D:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a7
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cF
	es = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	ew = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	Fn794(m, b+848, b+288, b+272, b+256)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto bA
aH:
	aL = c + e
	b1 = 0
	C = b1
	aM = c
	aj = b1
bB:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	a8 = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a8
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(dx) <= uint32(aj) {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(dy) <= uint32(aj) {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	v = *(*int64)(unsafe.Add(a, uint32(aM+dz)))
	if v == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(v) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
p:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn703(m, b+800, b+224, b+208)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if -1 < C {
		ak = C
		goto bD
	}
	if base.F64_gt(a8, float64(0)) != 0 {
		goto bE
	}
	b3 = 0
bF:
	ak = b3
bD:
	b4 = C + 1
	if 2147483646 < uint32(ak) {
		goto E
	}
	if base.F64_ne(a8, base.F64_convert_i32_u(ak)) != 0 {
		goto E
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	Fn1834(m, base.I32_trunc_sat_f64_u(e9), ak, b+144)
	a = m.M
bG:
	if b4 < C {
		goto bH
	}
	aN = b4
bI:
	b5 = aj + 1
	if Q != b5 {
		C = aN
		aM = aM + 8
		aj = b5
		goto bB
	}
	al = aN
	goto aI
o:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	goto p
bC:
	if v&4398046511104 != 0 {
		b2 = b + 688
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto p
bE:
	b3 = -1
	goto bF
E:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eG
	Fn794(m, b+688, b+192, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bG
bH:
	aN = 2147483647
	goto bI
aK:
	dD = *(*int32)(unsafe.Add(a, _consts[14]))
	dE = *(*int32)(unsafe.Add(a, uint32(c+dD+R*24)+8))
	b8 = aO + dE
	b9 = b8 + 9
	ca = b8
	goto aL
aN:
	cb = c + dG + R*24 + 8
	goto aO
aP:
	cc = 12
	goto aQ
aS:
	ce = -1
	goto aT
aU:
	cf = 2147483647
	goto aV
z:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	Fn794(m, b+848, b+112, b+96, b+80)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aW
aY:
	dN = *(*int32)(unsafe.Add(a, _consts[14]))
	dO = *(*int32)(unsafe.Add(a, uint32(c+dN+ci*24)+8))
	aS = aQ + dO
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aS+17))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cL
	dP = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dP)
	if cL != 5 {
		D = h
		goto e
	}
	cl = aS
	goto aZ
a2:
	cp = -1
	goto a3
a4:
	cq = 2147483647
	goto a5
A:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e2
	Fn794(m, b+848, b+48, b+32, b+16)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto a6
an:
	F = E
	goto ao
ap:
	ct = aU
	goto aq
}
func Fn846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, z, av, dD, dE, dF, dG, dH, dI, dJ, dK, l, bl, S, aw, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, ax, dW, ay, A, dX, dY int64
	var dZ, d0, az, n, bm, d1, d2, d3, d4, g, o, bn, d5, d6, d7, bo int64
	var d8, d9, bp, ea, eb, ec, ed, bq, ee, ef, br, eg, eh, bs, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, aA, ex, aB int64
	var ey, c, bt, bu, aC, T, ez, eA, eB, eC, U, eD, bv, V, bw, eE int32
	var eF, aD, eG, eH, eI, i, bx, by, bz, aE, W, eJ, eK, eL, B, X int32
	var bA, bB, bC, eM, Y, bD, bE, C, eN, eO, bF, bG, aF, bH, r, aG int32
	var bI, bJ, bK, bL, aH, bM, D, aI, bN, bO, bP, bQ, Z, aJ, E, bR int32
	var bS, bT, aK, aL, bU, bV, bW, bX, bY, aM, aa, bZ, b0, eP, b1, ab int32
	var aN, eQ, b2, aO, b3, b4, F, b5, b6, aP, eR, eS, b7, b8, aQ, eT int32
	var eU, eV, b9, eW, eX, ac, b, G, e, ad, j, ae, af, eY, ca, eZ int32
	var cb, H, e0, ag, cc, I, p, cd, s, e1, e2, e3, ce, e4, e5, cf int32
	var cg, t, e6, e7, e8, ch, e9, ci, cj, fa, ah, ck, ai, aR, cl, u int32
	var aS, cm, cn, co, cp, aT, cq, J, aU, cr, cs, ct, cu, aj, aV, K int32
	var cv, cw, cx, aW, aX, cy, cz, cA, cB, cC, aY, ak, cD, cE, fb, cF int32
	var al, aZ, fc, cG, a0, cH, cI, L, cJ, cK, k, cL, am, a1, a2, v int32
	var cM, cN, cO, cP, an, cQ, fd, fe, cR, cS, N, a3, ff, cT, fg, cU int32
	var a4, a5, ao, cV, cW, cX, ap, a6, aq, fh, cY, O, cZ, c0, fi, c1 int32
	var c2, fj, c3, a7, fk, fl, c4, a8, c5, c6, P, c7, fm, fn, a9, ba int32
	var bb, fo, c8, fp, w, fq, c9, fr, fs, ar, da, ft, fu, db, dc, dd int32
	var de, df, as, fv, bc, bd, fw, dg, dh, fx, di, dj, fy, dk, dl, fz int32
	var dm, dn, do, fA, fB, dp, dq, be, fC, bf, d, bg, bh, dr, ds, dt int32
	var du, bi, fD, fE, fF, dv, fG, fH, x, Q, R, fI int32
	var dw, fJ, fK, fL, fM, fN, fO, dx, dy, fP, fQ, at, bj, fR, f, au float64
	var dz, dA, bk, q, y, dB, fS, fT, dC float64
	_, _ = eR, fA
	h = 0
	ey = m.G0
	c = ey - 624
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = h
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == h {
		goto E
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if z != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(dw) != 0 {
		goto o
	}
E:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[6]))))
	aC = bt * 12
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	ez = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[8])))
	if uint32(ez) <= uint32(T) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7]))) = T + bu
	eA = *(*int32)(unsafe.Add(a, _consts[9]))
	eB = 72
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(T)>>4)))) = uint8(eB)
	U = T
G:
	eD = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bv + U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 4
	bw = U + 16
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	base.MemoryFill(m, bv+bw, int32(0), int32(32))
	x = l0
	Q = c
	R = U
f:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(R)
	m.G0 = Q + 624
	return
p:
	Fn1758(m, 42, 5760)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 0 {
		goto p
	}
	if av != 7 {
		goto H
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fJ) == 0 {
		goto p
	}
H:
	if base.I32_wrap_i64(av) != 33 {
		goto I
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = dE
	Fn847(m, c+608, c+400, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
J:
	fK = *(*float64)(unsafe.Add(a, uint32(c)+608))
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = dI
	aD = base.I32_trunc_sat_f64_u(fK)
	eG = Fn826(m, c+384)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		x = l0
		Q = c
		R = aD
		goto f
	}
	eI = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	by = 7
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[6]))))
	aE = bx * 12
	W = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	if uint32(eJ) <= uint32(W) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7]))) = W + bz
	eK = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(eK+int32(uint32(W)>>4)))) = uint8(by)
	B = W
L:
	X = i + B
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(X))) = 281474976841728
	bA = B + 16
	bB = 2147483647
	if uint32(bA) < uint32(bB) {
		goto M
	}
	bC = bB
N:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = 7
	*(*float64)(unsafe.Add(a, uint32(c)+560)) = base.F64_convert_i32_u(B)
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = dK
	Fn814(m, c+608, c+368, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	fL = *(*float64)(unsafe.Add(a, uint32(c)+608))
	Y = i + base.I32_trunc_sat_f64_u(fL)
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bD < 1 {
		goto O
	}
	bE = bD
	C = eI
P:
	if uint32(bE) <= uint32(C) {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(eN) <= uint32(C) {
		goto g
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(i+eO+C<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = l
h:
	S = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = S
	aw = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = S
	bG = base.I32_wrap_i64(S)
	if bG == 5 {
		aP = 0
		goto q
	}
	fM = *(*float64)(unsafe.Add(a, uint32(c)+512))
	aF = base.I32_trunc_sat_f64_u(fM)
	bH = 2147483647
	if uint32(aF) < uint32(bH) {
		goto R
	}
	r = bH
S:
	aG = *(*int32)(unsafe.Add(a, uint32(i+aF)))
	if bG != 67 {
		goto T
	}
	bI = 1
	bJ = aG << (uint(bI) % 32)
	if bI <= bJ {
		goto U
	}
	F = 374761393
i:
	b5 = (int32(uint32(F)>>15) ^ F) * -2048144777
	b6 = (int32(uint32(b5)>>13) ^ b5) * -1028477379
	aP = int32(uint32(b6)>>16) ^ b6
q:
	dL = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = dO
	eR = Fn502(m, c+352, c+336, aP, 14)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b7 = C + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b7 < b8 {
		bE = b8
		C = b7
		goto P
	}
O:
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+576)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = z
	dP = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = dP
	aQ = base.I32_wrap_i64(z)
	if aQ == 7 {
		goto r
	}
	if aQ != 33 {
		goto V
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = dR
	Fn799(m, c+592, c+320)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(c)+600))
	fN = *(*float64)(unsafe.Add(a, uint32(c)+592))
	dx = fN
	ax = dS
W:
	if base.I32_wrap_i64(ax) == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = ax
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = dx
X:
	dW = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = dW
	ay = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = ay
	if ay == 0 {
		x = l0
		Q = c
		R = aD
		goto f
	}
	ac = l0
	b = c
	A = ay
	G = aD
	e = i
	ad = B
	j = X
	ae = i + 17
	af = i + 4
Y:
	dy = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if A != 7 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		x = ac
		Q = b
		R = G
		goto f
	}
Z:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	Fn814(m, b+608, b+288, 1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	fP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ca = base.I32_trunc_sat_f64_u(fP)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ca)
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d0
	Fn814(m, b+608, b+272, 5)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	cb = base.I32_trunc_sat_f64_u(fQ)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(cb)
	H = e + ca
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if e0 == 0 {
		bf = ac
		d = b
		bg = G
		bh = e
		dr = ad
		ds = j
		dt = ae
		du = af
		goto aa
	}
	ag = e + cb
	cc = 0
	at = float64(0)
	I = cc
	p = cc
ab:
	if -1 < I {
		s = I
		goto ac
	}
	if base.F64_gt(at, float64(0)) != 0 {
		goto ad
	}
	cd = 0
ae:
	s = cd
ac:
	if 2147483646 < uint32(s) {
		goto t
	}
	if base.F64_ne(at, base.F64_convert_i32_u(s)) != 0 {
		goto t
	}
	bj = float64(0)
	az = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(e1) <= uint32(s) {
		f = bj
		g = az
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(e2) <= uint32(s) {
		f = bj
		g = az
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+e3+s<<3)))
	if n == 0 {
		f = bj
		g = az
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto af
	}
	f = base.F64_reinterpret_i64(n)
	g = 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = f
	au = base.F64_convert_i32_s(p)
	e5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	cf = base.F64_lt(au, base.F64_convert_i32_u(e5))
	if cf != 0 {
		goto ag
	}
	if cf != 0 {
		goto ah
	}
	dz = float64(0)
ai:
	bk = dz
aj:
	ck = p + 1
	ai = base.I32_wrap_i64(g)
	if ai == 5 {
		k = 0
		goto u
	}
	aR = base.I32_trunc_sat_f64_u(f)
	cl = 2147483647
	if uint32(aR) < uint32(cl) {
		goto ak
	}
	u = cl
al:
	aS = *(*int32)(unsafe.Add(a, uint32(e+aR)))
	if ai != 67 {
		goto am
	}
	cm = 1
	cn = aS << (uint(cm) % 32)
	if cm <= cn {
		goto an
	}
	L = 374761393
j:
	cJ = (int32(uint32(L)>>15) ^ L) * -2048144777
	cK = (int32(uint32(cJ)>>13) ^ cJ) * -1028477379
	k = int32(uint32(cK)>>16) ^ cK
u:
	if ck < p {
		goto ao
	}
	cL = ck
ap:
	if ad == 0 {
		goto b
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if am != 0 {
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = a1 * 20
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cM = a2 + v
	if ai != 5 {
		goto ar
	}
	if a2 < 1 {
		goto b
	}
	cN = base.I32_trunc_sat_f64_u(f)
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto as
	}
	cP = cO
at:
	an = v
au:
	cQ = e + an
	fd = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	if fd != cP {
		goto av
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+18))))
	if fe&255 == 5 {
		w = an
		goto d
	}
av:
	cR = an + 20
	if cR < cM {
		an = cR
		goto au
	}
b:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	fA = Fn502(m, b+64, b+48, k, 14)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if base.F64_eq(bk, float64(0)) != 0 {
		goto e
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ep
	Fn1842(m, b+608, G, b+32)
	a = m.M
e:
	if base.F64_ne(bk, float64(0)) != 0 {
		goto aw
	}
	dp = p
ax:
	dq = I + 1
	if dq < I {
		goto ay
	}
	be = dq
az:
	dB = base.F64_convert_i32_s(be)
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(dB, base.F64_convert_i32_u(fC)) != 0 {
		at = dB
		I = be
		p = dp
		goto ab
	}
	bf = ac
	d = b
	bg = G
	bh = e
	dr = ad
	ds = j
	dt = ae
	du = af
aa:
	*(*int64)(unsafe.Add(a, uint32(d)+584)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+576)) = dy
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = A
	eq = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+608)) = eq
	bi = base.I32_wrap_i64(A)
	if bi == 7 {
		goto k
	}
	if bi != 33 {
		goto aA
	}
	er = *(*int64)(unsafe.Add(a, uint32(d)+584))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = es
	Fn799(m, d+592, d+16)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(d)+600))
	fS = *(*float64)(unsafe.Add(a, uint32(d)+592))
	dC = fS
	aA = et
aB:
	if base.I32_wrap_i64(aA) == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = aA
	*(*float64)(unsafe.Add(a, uint32(d)+608)) = dC
aC:
	ex = *(*int64)(unsafe.Add(a, uint32(d)+608))
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = ex
	aB = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(d)+504)) = aB
	if aB != 0 {
		ac = bf
		b = d
		A = aB
		G = bg
		e = bh
		ad = dr
		j = ds
		ae = dt
		af = du
		goto Y
	}
	x = bf
	Q = d
	R = bg
	goto f
F:
	eC = Fn1760(m, bu, 72)
	a = m.M
	U = eC
	goto G
I:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = dG
	Fn814(m, c+608, c+416, 5)
	a = m.M
	eF = m.ExcPending
	if eF == 0 {
		goto J
	}
a:
	return
K:
	eL = Fn1760(m, bz, by)
	a = m.M
	B = eL
	goto L
M:
	bC = bA
	goto N
g:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = bl
	goto h
Q:
	if l&4398046511104 != 0 {
		bF = c + 608
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
R:
	r = aF
	goto S
T:
	aM = r + aG
	if aG < 4 {
		ab = r
		aN = 374761393
		goto aD
	}
	aa = r
	bZ = 374761393
aE:
	b0 = aa + 4
	eP = *(*int32)(unsafe.Add(a, uint32(i+4+aa)))
	b1 = base.I32_rotl(eP*-1028477379+bZ, int32(17)) * 668265263
	if aa+8 <= aM {
		aa = b0
		bZ = b1
		goto aE
	}
	ab = b0
	aN = b1
aD:
	if aM == ab {
		aO = aN
		goto aF
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i+ab)+4))
	b2 = -1
	aO = base.I32_rotl(eQ&int32(int64(b2<<(uint((aM-ab)<<3)%32))^int64(b2))*-1028477379+aN, int32(17)) * 668265263
aF:
	b3 = (int32(uint32(aO)>>15) ^ aO) * -2048144777
	b4 = (int32(uint32(b3)>>13) ^ b3) * -1028477379
	aP = int32(uint32(b4)>>16) ^ b4
	goto q
U:
	bK = r + bJ
	bL = 0
	aH = bL
	bM = bL
	D = r + 2
	aI = 374761393
aG:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i+D+2))))
	bO = int32(int64(bN&255<<(uint(aH)%32)) | int64(bM))
	bP = aH + 8
	if bP != 32 {
		Z = bP
		aJ = bO
		E = aI
		goto aH
	}
	bQ = 0
	Z = bQ
	aJ = bQ
	E = base.I32_rotl(bO*-1028477379+aI, int32(17)) * 668265263
aH:
	bR = int32(uint32(bN) >> 8)
	if bR == 0 {
		aK = Z
		aL = aJ
		goto aI
	}
	bS = int32(int64(bR<<(uint(Z)%32)) | int64(aJ))
	bT = Z + 8
	if bT == 32 {
		goto aJ
	}
	aK = bT
	aL = bS
aI:
	if bK <= D {
		goto aK
	}
	bW = aK
	bX = aL
	bY = E
aL:
	aH = bW
	bM = bX
	D = D + 2
	aI = bY
	goto aG
aK:
	if aK == 0 {
		F = E
		goto i
	}
	F = base.I32_rotl(aL*-1028477379+E, int32(17)) * 668265263
	goto i
aJ:
	bU = base.I32_rotl(bS*-1028477379+E, int32(17)) * 668265263
	bV = 0
	if D < bK {
		bW = bV
		bX = bV
		bY = bU
		goto aL
	}
	F = bU
	goto i
s:
	Fn714(m, c+608, aQ)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto X
r:
	fO = *(*float64)(unsafe.Add(a, uint32(c)+608))
	b9 = i + base.I32_trunc_sat_f64_u(fO)
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+5)))
	eW = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	dx = base.F64_convert_i32_s(eW)
	ax = dV
	goto W
V:
	dT = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dU
	Fn797(m, c+608, c+304)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+616))
	if eV != 7 {
		goto s
	}
	goto r
ad:
	cd = -1
	goto ae
w:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	fR = *(*float64)(unsafe.Add(a, uint32(b)+608))
	f = fR
	g = d4
	goto c
t:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = at
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	Fn789(m, b+608, b+256, b+240)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto w
af:
	if n&4398046511104 != 0 {
		ce = b + 608
		*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto w
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	g = int64(uint64(n)>>43) & 255
	goto c
ag:
	if -1 < p {
		t = p
		goto aM
	}
	if base.F64_gt(au, float64(0)) != 0 {
		goto aN
	}
	cg = 0
aO:
	t = cg
aM:
	if 2147483646 < uint32(t) {
		goto x
	}
	if base.F64_ne(au, base.F64_convert_i32_u(t)) != 0 {
		goto x
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(e6) <= uint32(t) {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(e7) <= uint32(t) {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+e8+t<<3)))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
m:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d9
aQ:
	dA = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bp != 1 {
		goto aR
	}
	ah = base.B2i32(g == 1) & base.F64_eq(dA, f)
n:
	bk = base.F64_convert_i32_s(ah)
	goto aj
ah:
	dz = float64(1)
	goto ai
aN:
	cg = -1
	goto aO
l:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	goto m
x:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d7
	Fn789(m, b+544, b+224, b+208)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aQ
aP:
	if o&4398046511104 != 0 {
		ch = b + 608
		*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
aR:
	ci = base.I32_wrap_i64(g)
	cj = base.I32_wrap_i64(bp)
	if cj&-129 != 67 {
		goto aS
	}
	if ci&-129 == 67 {
		ea = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
		ed = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = ed
		fa = Fn1850(m, b+192, b+176)
		a = m.M
		ah = fa
		goto n
	}
aS:
	if cj != ci {
		ah = 0
		goto n
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(dA) == base.I32_trunc_sat_f64_u(f))
	goto n
ak:
	u = aR
	goto al
am:
	aY = aS + u
	if aS < 4 {
		al = u
		aZ = 374761393
		goto aT
	}
	ak = u
	cD = 374761393
aU:
	cE = ak + 4
	fb = *(*int32)(unsafe.Add(a, uint32(af+ak)))
	cF = base.I32_rotl(fb*-1028477379+cD, int32(17)) * 668265263
	if ak+8 <= aY {
		ak = cE
		cD = cF
		goto aU
	}
	al = cE
	aZ = cF
aT:
	if aY == al {
		a0 = aZ
		goto aV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e+al)+4))
	cG = -1
	a0 = base.I32_rotl(fc&int32(int64(cG<<(uint((aY-al)<<3)%32))^int64(cG))*-1028477379+aZ, int32(17)) * 668265263
aV:
	cH = (int32(uint32(a0)>>15) ^ a0) * -2048144777
	cI = (int32(uint32(cH)>>13) ^ cH) * -1028477379
	k = int32(uint32(cI)>>16) ^ cI
	goto u
an:
	co = cn + u
	cp = 0
	aT = cp
	cq = cp
	J = u + 2
	aU = 374761393
aW:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e+J+2))))
	cs = int32(int64(cr&255<<(uint(aT)%32)) | int64(cq))
	ct = aT + 8
	if ct != 32 {
		aj = ct
		aV = cs
		K = aU
		goto aX
	}
	cu = 0
	aj = cu
	aV = cu
	K = base.I32_rotl(cs*-1028477379+aU, int32(17)) * 668265263
aX:
	cv = int32(uint32(cr) >> 8)
	if cv == 0 {
		aW = aj
		aX = aV
		goto aY
	}
	cw = int32(int64(cv<<(uint(aj)%32)) | int64(aV))
	cx = aj + 8
	if cx == 32 {
		goto aZ
	}
	aW = cx
	aX = cw
aY:
	if co <= J {
		goto a0
	}
	cA = aW
	cB = aX
	cC = K
a1:
	aT = cA
	cq = cB
	J = J + 2
	aU = cC
	goto aW
a0:
	if aW == 0 {
		L = K
		goto j
	}
	L = base.I32_rotl(aX*-1028477379+K, int32(17)) * 668265263
	goto j
aZ:
	cy = base.I32_rotl(cw*-1028477379+K, int32(17)) * 668265263
	cz = 0
	if J < co {
		cA = cz
		cB = cz
		cC = cy
		goto a1
	}
	L = cy
	goto j
ao:
	cL = 2147483647
	goto ap
y:
	if do != 0 {
		goto e
	}
	goto b
z:
	if base.F64_lt(y, float64(0)) != 0 {
		goto a2
	}
	dm = 2147483647
a3:
	if base.F64_ne(y, y) != 0 {
		goto a4
	}
	dn = dm
a5:
	do = dn
	goto y
aq:
	if ai != 5 {
		goto a6
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if c9 == 0 {
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, _consts[14]))
	fs = *(*int32)(unsafe.Add(a, uint32(e+fr+am*24)+8))
	ar = ae + fs
	da = c9
a7:
	ft = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if ft != base.I32_trunc_sat_f64_u(f) {
		goto a8
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fu&255 == 5 {
		goto e
	}
a8:
	db = da + -1
	if db == 0 {
		goto b
	}
	ar = ar + 12
	da = db
	goto a7
d:
	if w == 0 {
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(w-fq), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto z
	}
	do = base.I32_trunc_sat_f64_s(y)
	goto y
ar:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cS&8 != 0 {
		goto a9
	}
	if a2 < 1 {
		goto b
	}
	N = v
ba:
	a3 = e + N
	ff = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ff != k {
		goto bb
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if cT == base.I32_trunc_sat_f64_u(f) {
		w = N
		goto d
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(a3+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cT)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	ee = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ef
	fg = Fn1850(m, b+96, b+80)
	a = m.M
	if fg != 0 {
		w = N
		goto d
	}
bb:
	cU = N + 20
	if cU < cM {
		N = cU
		goto ba
	}
	goto b
as:
	cP = cN
	goto at
a9:
	if cS&32 == 0 {
		goto bc
	}
	a4 = e + v
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+19)))
	ao = a5 & 31
	cV = int32(1) << (uint(a5) % 32)
	if cV < 16 {
		ap = 0
		goto A
	}
	if 15 < uint32(ao) {
		goto bd
	}
	q = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
be:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ap = base.I32_trunc_sat_f64_s(q)
A:
	a6 = int32(int64(a4) + int64(int32(20)<<(uint(a5)%32)))
	if ap == 0 {
		goto bf
	}
	base.MemoryFill(m, a6, int32(0), ap)
bf:
	if a1 < 1 {
		goto bg
	}
	aq = 0
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(a4+aq*20)))
	cY = fh
bi:
	O = cY & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if cV < 32769 {
		goto bj
	}
	cZ = 2
	c0 = a6 + int32(uint32(O)>>(uint(cZ)%32))*20 + O<<(uint(cZ)%32)&12
	fi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if fi != 0 {
		goto C
	}
	c1 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	a7 = c1
bk:
	if a7 != a1 {
		aq = a7
		goto bh
	}
bg:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	fl = fk & 223
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(fl)
bc:
	c4 = e + v
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+19)))
	c5 = int32(int64(c4) + int64(int32(20)<<(uint(a8)%32)))
	c6 = k
bl:
	P = c6 & int32(int64(int32(2)<<(uint(a8)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a8)%32) < 32769 {
		goto bm
	}
	c7 = 2
	fm = *(*int32)(unsafe.Add(a, uint32(c5+int32(uint32(P)>>(uint(c7)%32))*20+P<<(uint(c7)%32)&12)))
	a9 = fm
bn:
	if a9 == 0 {
		goto b
	}
	ba = v + -20 + a9*20
	bb = e + ba
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fo != k {
		goto bo
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if c8 == base.I32_trunc_sat_f64_u(f) {
		w = ba
		goto d
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(c8)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	eg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eh
	fp = Fn1850(m, b+128, b+112)
	a = m.M
	if fp != 0 {
		w = ba
		goto d
	}
bo:
	c6 = P + 1
	goto bl
B:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bp
	}
	cW = 2147483647
bq:
	if base.F64_ne(q, q) != 0 {
		goto br
	}
	cX = cW
bs:
	ap = cX
	goto A
bd:
	q = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto be
bp:
	cW = -2147483648
	goto bq
br:
	cX = 0
	goto bs
bt:
	c3 = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(c3)
	a7 = c3
	goto bk
C:
	cY = O + 1
	goto bi
bj:
	c2 = a6 + O>>3*20 + O<<1&14
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	if fj == 0 {
		goto bt
	}
	goto C
bm:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c5+P>>3*20+P<<1&14))))
	a9 = fn
	goto bn
a6:
	if am == 1 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, _consts[14]))
	dd = am * 24
	de = dc + dd
	df = e + de
	as = int32(*(*uint16)(unsafe.Add(a, uint32(df)+6)))
	if 11 < uint32(as) {
		goto bu
	}
	if as == 0 {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bc = e + fv + 8
	bd = 0
bv:
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fw == k {
		goto bw
	}
	dg = bd + 1
	if as != dg {
		bc = bc + 12
		bd = dg
		goto bv
	}
	goto b
D:
	fy = *(*int32)(unsafe.Add(a, uint32(e+dj+dd)+8))
	dk = e + fy + di*12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl == base.I32_trunc_sat_f64_u(f) {
		goto e
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(dk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(dl)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	ei = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	fz = Fn1850(m, b+160, b+144)
	a = m.M
	if fz == 0 {
		goto b
	}
	goto e
bw:
	di = bd + 1
	dj = dc
	goto D
bu:
	dh = Fn942(m, de, as, k)
	a = m.M
	if dh == 0 {
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, _consts[14]))
	di = dh
	dj = fx
	goto D
a2:
	dm = -2147483648
	goto a3
a4:
	dn = 0
	goto a5
aw:
	dp = cL
	goto ax
ay:
	be = 2147483647
	goto az
v:
	Fn714(m, d+608, bi)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto aC
k:
	fT = *(*float64)(unsafe.Add(a, uint32(d)+608))
	dv = bh + base.I32_trunc_sat_f64_u(fT)
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(dv)+5)))
	fG = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	dC = base.F64_convert_i32_s(fG)
	aA = ew
	goto aB
aA:
	eu = *(*int64)(unsafe.Add(a, uint32(d)+584))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d))) = ev
	Fn797(m, d+608, d)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)+616))
	if fF != 7 {
		goto v
	}
	goto k
	goto k
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dk, dl, b, c, e, dm, a3, a4, Q, F, a5, ap, a6, a7, dn, u int32
	var G, do, dp, dq, aq, dr, a8, ar, R, ds, dt, a9, du, dv, dw, dx int32
	var ba, bb, as, S, dy, dz, dA, bc, dB, v, H, dC, dD, dE, at, dF int32
	var bd, au, T, dG, dH, be, dI, dJ, dK, dL, I, U, dM, bf, bg, bh int32
	var dN, bi, d, bj, V, dO, dP, bk, dQ, bl, bm, bn, bo, av, aw, bp int32
	var bq, ax, W, dR, dS, dT, dU, w, dV, br, X, bs, bt, dW, dX, dY int32
	var dZ, d0, bu, d1, bv, d2, d3, d4, bw, d5, d6, d7, d8, d9, bx, by int32
	var ay, bz, x, az, bA, bB, bC, bD, aA, bE, J, aB, bF, bG, bH, bI int32
	var Y, aC, K, bJ, bK, bL, aD, aE, bM, bN, bO, bP, bQ, aF, Z, bR int32
	var bS, ea, bT, aa, aG, eb, bU, aH, bV, bW, L, bX, bY, j, bZ, h int32
	var ab, aI, aJ, y, b0, b1, b2, b3, ac, b4, ec, ed, b5, b6, N, aK int32
	var ee, b7, ef, b8, aL, aM, ad, b9, ca, cb, ae, aN, af, eg, cc, O int32
	var cd, ce, eh, cf, cg, ei, ch, aO, ej, ek, ci, aP, cj, ck, P, cl int32
	var el, em, aQ, aR, aS, en, cm, eo, z, ep, cn, eq, er, ag, co, es int32
	var et, cp, cq, cr, cs, ct, ah, eu, aT, aU, ev, cu, cv, ew, cw, cx int32
	var ex, cy, cz, ey, cA, cB, cC, ez, eA, eB, cD, eC, eD, eE, cE, cF int32
	var i, eF, eG, cG, aV, eH, eI, cH, cI, aW, cJ, aX, cK, cL, ai, cM int64
	var cN, cO, eJ, eK, eL, cP, aY, eM, eN, cQ, cR, aZ, cS, a0, cT, cU int64
	var aj, cV, cW, cX, eO, ak, cY, eP, k, cZ, eQ, eR, eS, c0, eT, eU int64
	var al, eV, eW, c1, am, eX, eY, eZ, c2, an, e0, e1, e2, e3, e4, e5 int64
	var e6, l, c3, e7, e8, e9, fa, fb, n, c4, fc, fd, fe, c5, ff, c6 int64
	var fg, fh, fi, c7, o, fj, a1, p, c8, fk, f, A, c9, fl, fm, da int64
	var fn, fo, db, fp, fq, q, dc, fr, fs, ft, dd, fu, fv, ao, fw, fx int64
	var fy, fz, de, fA, fB, fC, fD, fE, fF, fG, fH int64
	var r, df, s, B, fI, fJ, dg, dh, fK, C, a2, di, fL, g, D, fM float64
	var t, E, dj float64
	_, _, _, _, _, _ = dp, du, dx, dD, dI, dL
	dk = 0
	i = 0
	dl = m.G0
	b = dl - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	r = base.F64_mul(base.F64_convert_i32_u(dm), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = r
	if base.F64_gt(r, float64(-2.147483649e+09)) == dk {
		goto p
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto p
	}
	Q = base.I32_trunc_sat_f64_s(r)
E:
	if 8 < Q {
		goto F
	}
	F = Q
G:
	a5 = 9
	if F < a5 {
		goto H
	}
	ap = F * a5
I:
	a6 = ap + 16
	if uint32(a6) < 8193 {
		goto J
	}
	a7 = 7
	dn = m.G0
	u = dn - 32
	m.G0 = u
	G = a6
q:
	do = *(*int32)(unsafe.Add(a, _consts[2]))
	if do != 0 {
		goto K
	}
	Fn1762(m)
	a = m.M
	goto q
p:
	if base.F64_lt(r, float64(0)) != 0 {
		goto L
	}
	a3 = 2147483647
M:
	if base.F64_ne(r, r) != 0 {
		goto N
	}
	a4 = a3
O:
	Q = a4
	goto E
L:
	a3 = -2147483648
	goto M
N:
	a4 = 0
	goto O
f:
	U = c + I
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(F)
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	bf = I + 16
	bg = 2147483647
	if uint32(bf) < uint32(bg) {
		goto P
	}
	bh = bg
Q:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bh
	df = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = df
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	eP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eP
	Fn816(m, b+768, b+496, b+480)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi == 0 {
		goto R
	}
	d = 0
	s = float64(0)
	bj = bi
S:
	V = d | 1
	if d == 2147483646 {
		goto T
	}
	if uint32(bj) <= uint32(V) {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dO) <= uint32(V) {
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+dP+V<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
h:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eU
V:
	B = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bn = base.I32_trunc_sat_f64_s(B)
W:
	bo = c + l2 + bn<<3
	av = *(*int32)(unsafe.Add(a, uint32(bo)))
	if av == -1 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if aw == -1 {
		goto s
	}
	fI = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(fI, float64(0)) != 0 {
		goto X
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[6]))))
	ax = bp * 12
	W = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	dR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	if uint32(dR) <= uint32(W) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7]))) = W + bq
	dS = *(*int32)(unsafe.Add(a, _consts[9]))
	dT = 72
	*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(W)>>4)))) = uint8(dT)
	w = W
Z:
	dV = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	X = br + w
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	bs = w + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, br+bs, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(av)
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	eV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	bt = b + 768
	Fn1842(m, bt, w, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	eW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eW
	Fn1842(m, bt, w, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(w)
aa:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e6
	if base.F64_ne(s, base.F64_convert_i32_u(d)) != 0 {
		goto ab
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dY) <= uint32(d) {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dZ) <= uint32(d) {
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+d0+d<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
j:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fB
ad:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fH
	Fn498(m, b+768, b+32, b+16, b, 14)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
c:
	cE = d + 2
	dj = base.F64_convert_i32_u(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(dj, base.F64_convert_i32_u(cF)) != 0 {
		d = cE
		s = dj
		bj = cF
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = df
	m.G0 = b + 784
	return
J:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+23)>>3))+uint32(_consts[37]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[6]))))
	as = ba * 12
	S = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[7])))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[8])))
	if uint32(dy) <= uint32(S) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[7]))) = S + bb
	dz = *(*int32)(unsafe.Add(a, _consts[9]))
	dA = 7
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(S)>>4)))) = uint8(dA)
	I = S
	goto f
F:
	F = (Q + 7) & 2147483640
	goto G
H:
	ap = F<<3 + 8
	goto I
af:
	I = a9
	goto f
ag:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = dv
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	eJ = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(eJ) >> 20)
	dw = *(*int32)(unsafe.Add(a, _consts[31]))
	dx = Fn1732(m, dw, 33561946, u)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = u + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7]))) = R + a8
	dt = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(R)>>4)))) = uint8(a7)
	a9 = R
	goto t
K:
	dp = 0
	eF = *(*int64)(unsafe.Add(a, _consts[32]))
	eG = *(*int64)(unsafe.Add(a, _consts[33]))
	cG = eF + eG
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	eH = *(*int64)(unsafe.Add(a, _consts[35]))
	if eH < 51 {
		aX = aV
		goto ai
	}
	eI = *(*int64)(unsafe.Add(a, _consts[36]))
	cH = eI << 1
	cI = 134217728
	if cH < cI {
		goto aj
	}
	aW = cI
ak:
	if aV < aW {
		goto al
	}
	cJ = aV
am:
	aX = cJ
ai:
	cK = 134217728
	cL = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if uint64(cL) < uint64(cK) {
		goto an
	}
	ai = 0
ao:
	cM = 1048576
	if uint64(cM) < uint64(ai) {
		goto ap
	}
	cN = cM
aq:
	if uint64(ai) < uint64(aX) {
		goto ar
	}
	cO = aX
as:
	if cG < cO {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[32])) = 0
	Fn1781(m, cG)
	a = m.M
at:
	if uint32(G) < 8193 {
		goto au
	}
	dq = Fn1782(m, G, a7)
	a = m.M
	a9 = dq
	goto t
aj:
	aW = cH
	goto ak
al:
	cJ = aW
	goto am
an:
	ai = int64(uint64(cK-cL) >> 2)
	goto ao
ap:
	cN = ai
	goto aq
ar:
	cO = cN
	goto as
au:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[37]))))
	dr = Fn1780(m, aq)
	a = m.M
	if dr == 0 {
		goto ag
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[6]))))
	ar = aq * 12
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
	if uint32(ds) <= uint32(R) {
		G = a8
		goto q
	}
	goto ah
ae:
	bc = 7
	dB = m.G0
	v = dB - 32
	m.G0 = v
	H = bb
u:
	dC = *(*int32)(unsafe.Add(a, _consts[2]))
	if dC != 0 {
		goto av
	}
	Fn1762(m)
	a = m.M
	goto u
aw:
	I = be
	goto f
ax:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = dJ
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	eO = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(eO) >> 20)
	dK = *(*int32)(unsafe.Add(a, _consts[31]))
	dL = Fn1732(m, dK, 33561946, v)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = v + 32
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7]))) = T + bd
	dH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(T)>>4)))) = uint8(bc)
	be = T
	goto v
av:
	dD = 0
	eK = *(*int64)(unsafe.Add(a, _consts[32]))
	eL = *(*int64)(unsafe.Add(a, _consts[33]))
	cP = eK + eL
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	eM = *(*int64)(unsafe.Add(a, _consts[35]))
	if eM < 51 {
		a0 = aY
		goto az
	}
	eN = *(*int64)(unsafe.Add(a, _consts[36]))
	cQ = eN << 1
	cR = 134217728
	if cQ < cR {
		goto aA
	}
	aZ = cR
aB:
	if aY < aZ {
		goto aC
	}
	cS = aY
aD:
	a0 = cS
az:
	cT = 134217728
	cU = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if uint64(cU) < uint64(cT) {
		goto aE
	}
	aj = 0
aF:
	cV = 1048576
	if uint64(cV) < uint64(aj) {
		goto aG
	}
	cW = cV
aH:
	if uint64(aj) < uint64(a0) {
		goto aI
	}
	cX = a0
aJ:
	if cP < cX {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[32])) = 0
	Fn1781(m, cP)
	a = m.M
aK:
	if uint32(H) < 8193 {
		goto aL
	}
	dE = Fn1782(m, H, bc)
	a = m.M
	be = dE
	goto v
aA:
	aZ = cQ
	goto aB
aC:
	cS = aZ
	goto aD
aE:
	aj = int64(uint64(cT-cU) >> 2)
	goto aF
aG:
	cW = aj
	goto aH
aI:
	cX = cW
	goto aJ
aL:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[37]))))
	dF = Fn1780(m, at)
	a = m.M
	if dF == 0 {
		goto ax
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[6]))))
	au = at * 12
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	dG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
	if uint32(dG) <= uint32(T) {
		H = bd
		goto u
	}
	goto ay
P:
	bh = bf
	goto Q
b:
	return
g:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	goto h
T:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(V)
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	eS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eS
	Fn789(m, b+688, b+464, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	goto V
U:
	if k&4398046511104 != 0 {
		bk = b + 768
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
r:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aM
	}
	bl = 2147483647
aN:
	if base.F64_ne(B, B) != 0 {
		goto aO
	}
	bm = bl
aP:
	bn = bm
	goto W
aM:
	bl = -2147483648
	goto aN
aO:
	bm = 0
	goto aP
i:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = de
	goto j
s:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fb
	bv = base.F64_ne(s, base.F64_convert_i32_u(d))
	if bv != 0 {
		goto aQ
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d2) <= uint32(d) {
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d3) <= uint32(d) {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+d4+d<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	fj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fj
	C = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a2 = float64(0)
	a1 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d7) <= uint32(d) {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d8) <= uint32(d) {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+d9+d<<3)))
	if p == 0 {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto aS
	}
	f = o
	g = C
	D = base.F64_reinterpret_i64(p)
	A = 1
d:
	by = base.I32_wrap_i64(A)
	if by == 5 {
		j = 0
		goto w
	}
	ay = base.I32_trunc_sat_f64_u(D)
	bz = 2147483647
	if uint32(ay) < uint32(bz) {
		goto aT
	}
	x = bz
aU:
	az = *(*int32)(unsafe.Add(a, uint32(c+ay)))
	if by != 67 {
		goto aV
	}
	bA = 1
	bB = az << (uint(bA) % 32)
	if bA <= bB {
		goto aW
	}
	L = 374761393
m:
	bX = (int32(uint32(L)>>15) ^ L) * -2048144777
	bY = (int32(uint32(bX)>>13) ^ bX) * -1028477379
	j = int32(uint32(bY)>>16) ^ bY
w:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bZ = base.I32_trunc_sat_f64_u(fM)
	if bZ == 0 {
		goto a
	}
	h = c + bZ
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if ab != 0 {
		goto aX
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = aI * 20
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = aJ + y
	if base.I32_wrap_i64(f) != 5 {
		goto aY
	}
	if aJ < 1 {
		goto a
	}
	b1 = base.I32_trunc_sat_f64_u(g)
	b2 = 2147483647
	if uint32(b1) < uint32(b2) {
		goto aZ
	}
	b3 = b2
a0:
	ac = y
a1:
	b4 = c + ac
	ec = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if ec != b3 {
		goto a2
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b4+18))))
	if ed&255 == 5 {
		z = ac
		goto e
	}
a2:
	b5 = ac + 20
	if b5 < b0 {
		ac = b5
		goto a1
	}
a:
	if bv != 0 {
		goto a3
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ez) <= uint32(d) {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eA) <= uint32(d) {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+eB+d<<3)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
o:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fv
a5:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	fw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn498(m, b+768, b+240, b+224, b+208, 14)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto b
	}
	goto c
X:
	fJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fJ))
	dg = base.F64_convert_i32_s(aw)
	dh = base.F64_convert_i32_s(av)
	if l4 != 195 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dg
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = am
	eX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	eY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	Fn1001(m, b+592, b+144, b+128, b+112)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
a7:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e4
	goto aa
Y:
	dU = Fn1760(m, bq, 72)
	a = m.M
	w = dU
	goto Z
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dg
	c2 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e2
	Fn634(m, b+592, b+192, b+176, b+160)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	goto a7
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = s
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c3
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c3
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e9
	Fn789(m, b+656, b+64, b+48)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	goto ad
ac:
	if l&4398046511104 != 0 {
		bu = b + 768
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
x:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = c8
	g = di
	D = fL
	A = fk
	goto d
k:
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	goto l
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = s
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	fc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	fe = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fe
	Fn789(m, b+768, b+432, b+416)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = s
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c5
	ff = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ff
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c6
	fg = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fi
	fK = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Fn789(m, b+768, b+400, b+384)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	c8 = c5
	di = fK
	goto x
aR:
	if n&4398046511104 != 0 {
		bw = b + 768
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
aS:
	if p&4398046511104 != 0 {
		bx = b + 768
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		c8 = o
		di = C
		goto x
	}
	f = o
	g = C
	D = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	A = int64(uint64(p)>>43) & 255
	goto d
aT:
	x = ay
	goto aU
aV:
	aF = az + x
	if az < 4 {
		aa = x
		aG = 374761393
		goto a8
	}
	Z = x
	bR = 374761393
a9:
	bS = Z + 4
	ea = *(*int32)(unsafe.Add(a, uint32(c+4+Z)))
	bT = base.I32_rotl(ea*-1028477379+bR, int32(17)) * 668265263
	if Z+8 <= aF {
		Z = bS
		bR = bT
		goto a9
	}
	aa = bS
	aG = bT
a8:
	if aF == aa {
		aH = aG
		goto ba
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+aa)+4))
	bU = -1
	aH = base.I32_rotl(eb&int32(int64(bU<<(uint((aF-aa)<<3)%32))^int64(bU))*-1028477379+aG, int32(17)) * 668265263
ba:
	bV = (int32(uint32(aH)>>15) ^ aH) * -2048144777
	bW = (int32(uint32(bV)>>13) ^ bV) * -1028477379
	j = int32(uint32(bW)>>16) ^ bW
	goto w
aW:
	bC = bB + x
	bD = 0
	aA = bD
	bE = bD
	J = x + 2
	aB = 374761393
bb:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+J+2))))
	bG = int32(int64(bF&255<<(uint(aA)%32)) | int64(bE))
	bH = aA + 8
	if bH != 32 {
		Y = bH
		aC = bG
		K = aB
		goto bc
	}
	bI = 0
	Y = bI
	aC = bI
	K = base.I32_rotl(bG*-1028477379+aB, int32(17)) * 668265263
bc:
	bJ = int32(uint32(bF) >> 8)
	if bJ == 0 {
		aD = Y
		aE = aC
		goto bd
	}
	bK = int32(int64(bJ<<(uint(Y)%32)) | int64(aC))
	bL = Y + 8
	if bL == 32 {
		goto be
	}
	aD = bL
	aE = bK
bd:
	if bC <= J {
		goto bf
	}
	bO = aD
	bP = aE
	bQ = K
bg:
	aA = bO
	bE = bP
	J = J + 2
	aB = bQ
	goto bb
bf:
	if aD == 0 {
		L = K
		goto m
	}
	L = base.I32_rotl(aE*-1028477379+K, int32(17)) * 668265263
	goto m
be:
	bM = base.I32_rotl(bK*-1028477379+K, int32(17)) * 668265263
	bN = 0
	if J < bC {
		bO = bN
		bP = bN
		bQ = bM
		goto bg
	}
	L = bM
	goto m
y:
	if cC != 0 {
		goto c
	}
	goto a
z:
	if base.F64_lt(E, float64(0)) != 0 {
		goto bh
	}
	cA = 2147483647
bi:
	if base.F64_ne(E, E) != 0 {
		goto bj
	}
	cB = cA
bk:
	cC = cB
	goto y
aX:
	if base.I32_wrap_i64(f) != 5 {
		goto bl
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if cn == 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, _consts[14]))
	er = *(*int32)(unsafe.Add(a, uint32(c+eq+ab*24)+8))
	ag = c + 17 + er
	co = cn
bm:
	es = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	if es != base.I32_trunc_sat_f64_u(g) {
		goto bn
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if et&255 == 5 {
		goto c
	}
bn:
	cp = co + -1
	if cp == 0 {
		goto a
	}
	ag = ag + 12
	co = cp
	goto bm
e:
	if z == 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = base.F64_add(base.F64_div(base.F64_convert_i32_s(z-ep), float64(20)), float64(1))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cC = base.I32_trunc_sat_f64_s(E)
	goto y
aY:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if b6&8 != 0 {
		goto bo
	}
	if aJ < 1 {
		goto a
	}
	N = y
bp:
	aK = c + N
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ee != j {
		goto bq
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if b7 == base.I32_trunc_sat_f64_u(g) {
		z = N
		goto e
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(aK+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(b7)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c9
	fl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fm
	ef = Fn1850(m, b+304, b+288)
	a = m.M
	if ef != 0 {
		z = N
		goto e
	}
bq:
	b8 = N + 20
	if b8 < b0 {
		N = b8
		goto bp
	}
	goto a
aZ:
	b3 = b1
	goto a0
bo:
	if b6&32 == 0 {
		goto br
	}
	aL = c + y
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+19)))
	ad = aM & 31
	b9 = int32(1) << (uint(aM) % 32)
	if b9 < 16 {
		ae = 0
		goto A
	}
	if 15 < uint32(ad) {
		goto bs
	}
	t = base.F64_convert_i32_u(int32(5) << (uint(ad) % 32))
bt:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ae = base.I32_trunc_sat_f64_s(t)
A:
	aN = int32(int64(aL) + int64(int32(20)<<(uint(aM)%32)))
	if ae == 0 {
		goto bu
	}
	base.MemoryFill(m, aN, int32(0), ae)
bu:
	if aI < 1 {
		goto bv
	}
	af = 0
bw:
	eg = *(*int32)(unsafe.Add(a, uint32(aL+af*20)))
	cc = eg
bx:
	O = cc & int32(int64(int32(2)<<(uint(ad)%32))+int64(int32(-1)))
	if b9 < 32769 {
		goto by
	}
	cd = 2
	ce = aN + int32(uint32(O)>>(uint(cd)%32))*20 + O<<(uint(cd)%32)&12
	eh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if eh != 0 {
		goto C
	}
	cf = af + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	aO = cf
bz:
	if aO != aI {
		af = aO
		goto bw
	}
bv:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ek = ej & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(ek)
br:
	ci = c + y
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+19)))
	cj = int32(int64(ci) + int64(int32(20)<<(uint(aP)%32)))
	ck = j
bA:
	P = ck & int32(int64(int32(2)<<(uint(aP)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aP)%32) < 32769 {
		goto bB
	}
	cl = 2
	el = *(*int32)(unsafe.Add(a, uint32(cj+int32(uint32(P)>>(uint(cl)%32))*20+P<<(uint(cl)%32)&12)))
	aQ = el
bC:
	if aQ == 0 {
		goto a
	}
	aR = y + -20 + aQ*20
	aS = c + aR
	en = *(*int32)(unsafe.Add(a, uint32(aS)))
	if en != j {
		goto bD
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cm == base.I32_trunc_sat_f64_u(g) {
		z = aR
		goto e
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(cm)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	fn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fo
	eo = Fn1850(m, b+336, b+320)
	a = m.M
	if eo != 0 {
		z = aR
		goto e
	}
bD:
	ck = P + 1
	goto bA
B:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bE
	}
	ca = 2147483647
bF:
	if base.F64_ne(t, t) != 0 {
		goto bG
	}
	cb = ca
bH:
	ae = cb
	goto A
bs:
	t = base.F64_convert_i32_s(int32(10) << (uint(ad) % 32))
	goto bt
bE:
	ca = -2147483648
	goto bF
bG:
	cb = 0
	goto bH
bI:
	ch = af + 1
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(ch)
	aO = ch
	goto bz
C:
	cc = O + 1
	goto bx
by:
	cg = aN + O>>3*20 + O<<1&14
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if ei == 0 {
		goto bI
	}
	goto C
bB:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(cj+P>>3*20+P<<1&14))))
	aQ = em
	goto bC
bl:
	if ab == 1 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	cr = ab * 24
	cs = cq + cr
	ct = c + cs
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+6)))
	if 11 < uint32(ah) {
		goto bJ
	}
	if ah == 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	aT = c + eu + 8
	aU = 0
bK:
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ev == j {
		goto bL
	}
	cu = aU + 1
	if ah != cu {
		aT = aT + 12
		aU = cu
		goto bK
	}
	goto a
D:
	ex = *(*int32)(unsafe.Add(a, uint32(c+cx+cr)+8))
	cy = c + ex + cw*12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == base.I32_trunc_sat_f64_u(g) {
		goto c
	}
	db = int64(*(*uint8)(unsafe.Add(a, uint32(cy+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(cz)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = db
	fp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fq
	ey = Fn1850(m, b+368, b+352)
	a = m.M
	if ey == 0 {
		goto a
	}
	goto c
bL:
	cw = aU + 1
	cx = cq
	goto D
bJ:
	cv = Fn942(m, cs, ah, j)
	a = m.M
	if cv == 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, _consts[14]))
	cw = cv
	cx = ew
	goto D
bh:
	cA = -2147483648
	goto bi
bj:
	cB = 0
	goto bk
n:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
	goto o
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = s
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	fr = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dc
	ft = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ft
	Fn789(m, b+640, b+272, b+256)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	goto a5
a4:
	if q&4398046511104 != 0 {
		cD = b + 768
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aL = *(*int32)(unsafe.Add(a, _consts[38]))
	if aL < b4 {
		goto D
	}
	fN = *(*float64)(unsafe.Add(a, _consts[39]))
	cZ = fN
E:
	*(*int32)(unsafe.Add(a, _consts[40])) = base.I32_trunc_sat_f64_u(cZ)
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
	cb = Fn946(m, aT, J, u, b+800, b+784, g, e, ad, l4)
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
	*(*int32)(unsafe.Add(a, _consts[41])) = ai
	if g&33 == fb {
		cr = ai
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	fc = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn856(m, b+1104, b+704, b+688, cr, F, e)
	a = m.M
	switch l3 + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	a3 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	fd = *(*int32)(unsafe.Add(a, _consts[41]))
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
	fe = Fn1760(m, ct, 72)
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
	Fn1001(m, b+944, b+624, b+608, b+592)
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
	Fn1842(m, b+1104, base.I32_trunc_sat_f64_u(fQ), b+576)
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
	Fn1001(m, b+944, b+496, b+480, b+464)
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
	Fn1842(m, b+1104, base.I32_trunc_sat_f64_u(fR), b+448)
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
	Fn797(m, b+1104, b+432)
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
	Fn646(m, b+1104, b+416, b+400, b+384, 14)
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
	Fn646(m, b+1104, b+368, b+352, b+336, 14)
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
	Fn646(m, b+1104, b+288, b+272, b+256, 14)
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
	fs = Fn1760(m, cE, 72)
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
	Fn1842(m, a8, H, b+240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn1842(m, a8, H, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	Fn1842(m, a8, k, b+208)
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
	Fn1842(m, ba, I, b+176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ea
	Fn1842(m, ba, I, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(I)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	Fn1842(m, ba, k, b+144)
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
	Fn797(m, b+1024, b+128)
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
	Fn646(m, b+1104, b+80, b+64, b+48, 14)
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
	Fn646(m, b+1104, b+32, b+16, b, 14)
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
	Fn1762(m)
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
	*(*int64)(unsafe.Add(a, _consts[42])) = 195
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = o
	b9 = 2147483647
	if uint32(N) < uint32(b9) {
		goto az
	}
	ca = b9
aA:
	cY = base.F64_convert_i32_u(ca)
	*(*float64)(unsafe.Add(a, _consts[39])) = cY
	cZ = cY
	goto E
at:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[37]))))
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
	eD = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = eD
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	de = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(de) >> 20)
	eE = *(*int32)(unsafe.Add(a, _consts[31]))
	eF = Fn1732(m, eE, 33561946, w)
	a = m.M
	Fn983(m)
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
	da = *(*int64)(unsafe.Add(a, _consts[32]))
	db = *(*int64)(unsafe.Add(a, _consts[33]))
	bd = da + db
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	dc = *(*int64)(unsafe.Add(a, _consts[35]))
	if dc < 51 {
		aF = aD
		goto aF
	}
	dd = *(*int64)(unsafe.Add(a, _consts[36]))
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
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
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
	*(*int64)(unsafe.Add(a, _consts[32])) = 0
	Fn1781(m, bd)
	a = m.M
aQ:
	if uint32(K) < 8193 {
		goto aR
	}
	ev = Fn1782(m, K, 0)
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[37]))))
	ew = Fn1780(m, aM)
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
	Fn1762(m)
	a = m.M
	goto s
aT:
	N = aS
	goto e
aU:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eV
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	dj = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(dj) >> 20)
	eW = *(*int32)(unsafe.Add(a, _consts[31]))
	eX = Fn1732(m, eW, 33561946, z)
	a = m.M
	Fn983(m)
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
	df = *(*int64)(unsafe.Add(a, _consts[32]))
	dg = *(*int64)(unsafe.Add(a, _consts[33]))
	bm = df + dg
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	dh = *(*int64)(unsafe.Add(a, _consts[35]))
	if dh < 51 {
		aI = aG
		goto aW
	}
	di = *(*int64)(unsafe.Add(a, _consts[36]))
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
	br = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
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
	*(*int64)(unsafe.Add(a, _consts[32])) = 0
	Fn1781(m, bm)
	a = m.M
a7:
	if uint32(L) < 8193 {
		goto a8
	}
	eN = Fn1782(m, L, 0)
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
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[37]))))
	eO = Fn1780(m, aQ)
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
	cd = Fn946(m, aT, J, u, b+736, b+720, g, e, ad, cc)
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
	cp = Fn946(m, aT, J, u, b+768, b+752, g, e, ad, f)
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
	Fn1827(m, base.I64_extend_i32_u(am))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+23)>>3))+uint32(_consts[37]))))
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
	fi = Fn1760(m, cv, 72)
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
	Fn634(m, b+944, b+672, b+656, b+640)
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
	Fn1842(m, b+1104, G, b+560)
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
	Fn634(m, b+944, b+544, b+528, b+512)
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
	Fn854(m, b+1008, ar, aj, b+320, h, b+304)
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
	Fn1827(m, base.I64_extend_i32_u(at))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+23)>>3))+uint32(_consts[37]))))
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
	fw = Fn1760(m, cG, 72)
	a = m.M
	k = fw
	goto n
ah:
	fA = Fn1760(m, cL, 72)
	a = m.M
	H = fA
	goto ai
o:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn1842(m, b+1104, k, b+192)
	a = m.M
	goto an
al:
	fF = Fn1760(m, cS, 72)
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
	Fn854(m, b+1008, ar, aj, b+112, h, b+96)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn1151(m *base.Module) {
	a := m.M
	var R, d, G, S, g, T, U, V, q, H, h, i, r, W, j, X int32
	var Y, s, Z, k, aa, ab, I, ac, J, ad, t, K, u, ae, l, af int32
	var ag, v, ah, n, ai, aj, w, ak, o, al, am, x, an, c, b, L int32
	var N, p, ao, ap, aq, ar, as, y, at, au, av, z, aw, ax, O, ay int32
	var az, aA, aB, aC, aD, e, aE, aF, P int32
	var aG, A, aH, aI, aJ, B, aK, aL, aM, C, aN, aO, aP, D, aQ, aR int64
	var aS, E, aT, aU, aV, F, aW, aX, aY, f, aZ, a0, Q int64
	_ = aA
	R = 0
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	G = *(*int32)(unsafe.Add(a, _consts[43]))
	if d == R {
		goto i
	}
	if d < 1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	g = S + int32(uint32(d)>>5)&67108832
	aG = *(*int64)(unsafe.Add(a, uint32(g)))
	A = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if aG&A == 0 {
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[44]))
	if U == T {
		goto m
	}
	aH = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if aH&A == 0 {
		goto b
	}
m:
	aI = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aI | A
b:
	if G < 5 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	q = d + 104
	H = G + -4
	h = V
n:
	i = h + q
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r < 1 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	j = W + int32(uint32(r)>>5)&67108832
	aJ = *(*int64)(unsafe.Add(a, uint32(j)))
	B = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(r)>>4))) % 64)
	if aJ&B == 0 {
		goto c
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	if Y == X {
		goto o
	}
	aK = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if aK&B == 0 {
		goto c
	}
o:
	aL = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aL | B
c:
	s = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if s < 1 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	k = Z + int32(uint32(s)>>5)&67108832
	aM = *(*int64)(unsafe.Add(a, uint32(k)))
	C = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(s)>>4))) % 64)
	if aM&C == 0 {
		goto d
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	if ab == aa {
		goto p
	}
	aN = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if aN&C == 0 {
		goto d
	}
p:
	aO = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aO | C
d:
	I = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(I) < uint32(ac) {
		t = h
		goto j
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+13))))
	if uint32(J) < 3 {
		t = h
		goto j
	}
	Fn1770(m, base.F64_convert_i32_u(I), J)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	t = ad
j:
	K = H + -1
	if K != 0 {
		q = q + 24
		H = K
		h = t
		goto n
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	if u < 1 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	l = ae + int32(uint32(u)>>5)&67108832
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	D = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(u)>>4))) % 64)
	if aP&D == 0 {
		goto e
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	if ag == af {
		goto q
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aQ&D == 0 {
		goto e
	}
q:
	aR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aR | D
e:
	v = *(*int32)(unsafe.Add(a, _consts[46]))
	if v < 1 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	n = ah + int32(uint32(v)>>5)&67108832
	aS = *(*int64)(unsafe.Add(a, uint32(n)))
	E = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if aS&E == 0 {
		goto f
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[44]))
	if aj == ai {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if aT&E == 0 {
		goto f
	}
r:
	aU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aU | E
f:
	w = *(*int32)(unsafe.Add(a, _consts[27]))
	if w < 1 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	o = ak + int32(uint32(w)>>5)&67108832
	aV = *(*int64)(unsafe.Add(a, uint32(o)))
	F = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(w)>>4))) % 64)
	if aV&F == 0 {
		goto g
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	if am == al {
		goto s
	}
	aW = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if aW&F == 0 {
		goto g
	}
s:
	aX = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aX | F
g:
	x = *(*int32)(unsafe.Add(a, _consts[47]))
	if x < 1 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	c = an
	b = x
t:
	L = int32(uint32(b) >> 5)
	aY = *(*int64)(unsafe.Add(a, uint32(c+L&67108608+L&224)))
	N = int32(uint32(b) >> 4)
	f = int64(1) << (uint(base.I64_extend_i32_u(N)) % 64)
	if aY&f == 0 {
		goto k
	}
	p = c + int32(uint32(b)>>8)&8388604<<3
	aZ = *(*int64)(unsafe.Add(a, uint32(p)))
	if aZ&f == 0 {
		goto h
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[44]))
	if ap == ao {
		goto u
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if a0&f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 1
u:
	Q = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if Q&f != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = Q | f
h:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if ar == aq {
		e = c
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	y = int32(uint32(b) >> 13)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+y))))
	switch at + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		e = c
	}
a:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aF+b)))
	if aE < P {
		c = e
		b = P
		goto t
	}
k:
	Fn1812(m, x)
	a = m.M
	return
l:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = 253
	*(*uint8)(unsafe.Add(a, uint32(aB+N))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	e = aD
	goto a
w:
	if b&8191 != 0 {
		e = c
		goto a
	}
	goto l
v:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[50]))
	z = av + y*12
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if aw&8 == au {
		O = y
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+8))
	O = ax
x:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	az = base.I32_rem_u_s(b-O<<13, ay)
	if az == 0 {
		goto l
	}
	e = c
	goto a
}
