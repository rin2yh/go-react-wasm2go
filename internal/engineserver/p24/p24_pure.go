package p24

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p23"
	"math"
	"unsafe"
)

func Fn54(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cW, b, cX, cY, cZ, c0, w, o, c1, c2, aN, c3, aO, aP, aQ, aR int32
	var aS, Z, c4, c5, c6, aT, c7, aU, D, aa, aV, aW, aX, E, aY, aZ int32
	var a0, a1, ab, F, G, a2, a3, ac, a4, a5, H, a6, a7, a8, a9, ba int32
	var c8, bb, bc, bd, be, c9, da, bf, bg, bh, f, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bi, bj, bk, bl int32
	var bm, bn, bo, ds, dt, bp, bq, du, br, bs, ad, I, dv, dw, dx, dy int32
	var J, dz, dA, K, bt, bu, bv, p, dB, dC, bw, dD, dE, g, dF, x int32
	var ae, bx, af, dG, dH, dI, ag, ah, ai, dJ, dK, by, bz, dL, bA, bB int32
	var h, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, bC, bD, bE, bF, bG, bH, bI, d3, bJ, bK, aj, L, d4, d5 int32
	var d6, d7, N, d8, d9, O, bL, bM, bN, q, ea, eb, bO, ec, ed, i int32
	var ee, y, ak, bP, al, ef, eg, eh, am, an, ao, ei, ej, bQ, bR, ek int32
	var z int32
	var r, el, em, en, eo, ep, eq, bS, bT, P, bU, er, es, et, eu, ev int64
	var ew, ex, ey, ez, bV, eA, bW, bX, eB, eC, eD, eE, bY, Q, eF, eG int64
	var eH, bZ, eI, eJ, eK, A, ap, s, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, aq, ar, as, at, cb, cc, au, av, R, aw, cd, ax, ce int64
	var eL, eM, S, cf, eN, cg, T, eO, eP, eQ, ch, eR, eS, eT, U, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, ci, cj, e2, ck, e3, e4, e5, V, e6 int64
	var e7, e8, e9, fa, cl, cm, fb, cn, fc, fd, fe, ff, fg int64
	var ay, fh, fi, c, t, co, az, cp, cq, cr, aA, cs, e, fj, fk, fl float64
	var j, W, ct, cu, B, cv, d, u, cw, aB, cx, cy, cz, aC, cA, cB float64
	var aD, cC, cD, aE, cE, fm, k, fn, v, cF, aF, cG, X, fo, l, cH float64
	var aG, cI, C, cJ, aH, cK, cL, aI, cM, fp, fq, fr, cN, fs, cO, aJ float64
	var cP, Y, ft, n, cQ, aK, cR, cS, aL, cT, cU, aM, cV, fu, fv float64
	cW = m.G0
	b = cW - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cX-(b+672)) < 131073 {
		goto e
	}
	Fn390(m, b+672)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = em
	Fn1867(m, b+640, b+416, 82880, 1166232)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eq
	Fn1867(m, b+624, b+400, 92600, 1166304)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(l2))) = bT
	ay = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	o = w + l1
	fh = *(*float64)(unsafe.Add(a, uint32(o)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = fh
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1072)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bU
	er = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	es = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = et
	Fn1159(m, b+608, b+384, b+368, b+352)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if eu == 1 {
		aN = b + 608
		goto l
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	Fn489(m, b+528, b+336)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aN = b + 528
l:
	fi = *(*float64)(unsafe.Add(a, uint32(aN)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if ex == 1 {
		aO = b + 656
		goto m
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ez
	Fn489(m, b+528, b+320)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aO = b + 528
m:
	c = base.F64_add(base.F64_sub(float64(32), fi), float64(-1))
	t = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
o:
	cq = base.F64_abs(c)
	if base.F64_lt(cq, float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
q:
	Z = aQ & base.I32_rotl(int32(-2), aS)
	e = base.F64_convert_i32_s(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = e
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eA != bV {
		goto r
	}
	fj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(fj, float64(1))
s:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	fk = *(*float64)(unsafe.Add(a, uint32(o)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = fk
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1072)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bY
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	eF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	Fn1159(m, b+528, b+272, b+256, b+240)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bZ
	eI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eI
	if bZ == 1 {
		aT = b + 608
		goto t
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eK
	Fn489(m, b+528, b+224)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aT = b + 528
t:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	fl = *(*float64)(unsafe.Add(a, uint32(aT)))
	j = base.F64_add(c, base.F64_sub(float64(32), fl))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = j
	if base.F64_gt(j, float64(30)) == 0 {
		goto u
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto c
	}
	c7 = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(5))
	cv = base.F64_convert_i32_s(c7)
v:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eM
	d = base.F64_sub(c, cv)
	u = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
x:
	cy = base.F64_abs(d)
	if base.F64_lt(cy, float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
z:
	ba = -1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(a7 & int32(int64(ba<<(uint(a9)%32))^int64(ba)))
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	cf = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	eN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eN
	Fn703(m, b+592, b+160, b+144)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		bc = Z
		goto A
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bb = 0
		goto B
	}
	cB = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), cB)), e)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto C
	}
	cC = aD
D:
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cC))
B:
	bc = bb
A:
	if base.F64_lt(cy, float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
F:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	fm = *(*float64)(unsafe.Add(a, uint32(o)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = fm
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1072)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cg
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	eO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eQ
	Fn1159(m, b+528, b+128, b+112, b+96)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ch
	eR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eR
	k = base.F64_sub(c, d)
	if ch == 1 {
		bf = b + 608
		goto G
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eT
	Fn489(m, b+528, b+80)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bf = b + 528
G:
	fn = *(*float64)(unsafe.Add(a, uint32(bf)))
	v = base.F64_add(k, base.F64_sub(float64(32), fn))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
I:
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if U&-129 != 67 {
		goto J
	}
	f = base.I32_trunc_sat_f64_u(X)
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	if db != f {
		goto K
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = dc
K:
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	if dd != f {
		goto L
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = de
L:
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	if df != f {
		goto M
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dg
M:
	dh = *(*int32)(unsafe.Add(a, _consts[8]))
	if dh != f {
		goto N
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = di
N:
	dj = *(*int32)(unsafe.Add(a, _consts[10]))
	if dj != f {
		goto O
	}
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dk
O:
	dl = *(*int32)(unsafe.Add(a, _consts[12]))
	if dl != f {
		goto P
	}
	dm = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dm
P:
	dn = *(*int32)(unsafe.Add(a, _consts[14]))
	if dn != f {
		goto Q
	}
	do = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = do
Q:
	dp = *(*int32)(unsafe.Add(a, _consts[16]))
	if dp != f {
		goto R
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dq
R:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = X
S:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	Fn489(m, b+528, b+64)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+528))
	l = fo
T:
	bi = bc >> (uint(be) % 32)
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
V:
	C = base.F64_convert_i32_s(bi)
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
X:
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) != 0 {
		bo = bi
		goto Y
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bn = 0
		goto Z
	}
	cL = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), cL)), C)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto aa
	}
	cM = aI
ab:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
Z:
	bo = bn
Y:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if eW != 1 {
		goto f
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eX != 1 {
		goto f
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+592))
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = 1
	cN = base.F64_add(fp, fq)
ac:
	bq = b + 560
	du = 2
	br = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[19]))))
	ad = br * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[20])))
	dv = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[21])))
	if uint32(dv) <= uint32(I) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[20]))) = I + bs
	dw = *(*int32)(unsafe.Add(a, _consts[22]))
	dx = 7
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(I)>>4)))) = uint8(dx)
	J = I
ae:
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_convert_i32_u(J)
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	K = dA + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(du)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(dz)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bt = J + 16
	bu = 2147483647
	if uint32(bt) < uint32(bu) {
		goto af
	}
	bv = bu
ag:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bv
	fs = *(*float64)(unsafe.Add(a, uint32(b)+560))
	p = w + base.I32_trunc_sat_f64_u(fs)
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dB)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(bp)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = cN
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = base.F64_convert_i32_s(int32(int64(bk<<(uint(bm)%32))|int64(int32(1)<<(uint(bh)%32))) | bo)
	dC = 2
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dC)
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	if bw != 0 {
		goto ah
	}
	dD = 0
	dE = m.G0
	g = dE - 32
	m.G0 = g
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[24])))
	ae = Fn1828(m, x, x)
	a = m.M
	bx = x << 3
	if bx == dD {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	dG = *(*int32)(unsafe.Add(a, uint32(af+ae)+4))
	base.MemoryCopy(m, af+dG, af+94600, bx)
ai:
	if x < 1 {
		goto aj
	}
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = 94600
	ah = dH
	ai = dI
ak:
	ci = *(*int64)(unsafe.Add(a, uint32(ai+ag)))
	if ci&-8796093022208 != -1618481116086272 {
		by = ai
		goto al
	}
	dJ = Fn1837(m, base.I32_wrap_i64(ci))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(dJ)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cj
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cj
	e2 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = e2
	Fn1834(m, ae, ah, g)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	by = dK
al:
	bz = ah + 1
	if x != bz {
		ag = ag + 8
		ah = bz
		ai = by
		goto ak
	}
aj:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ae)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = e5
	Fn721(m, b+528, b+16, 1058088, b)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	z = b + 560
d:
	ff = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
	m.G0 = b + 2720
	return
a:
	return
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aP = 0
		goto am
	}
	co = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), co)), t)
	if base.F64_lt(az, float64(0)) != 0 {
		goto an
	}
	cp = az
ao:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
am:
	aQ = aP
	goto o
an:
	cp = base.F64_add(az, co)
	goto ao
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		aR = 0
		goto ap
	}
	cr = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), cr)), c)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto aq
	}
	cs = aA
ar:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
ap:
	aS = aR
	goto q
aq:
	cs = base.F64_add(aA, cr)
	goto ar
r:
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	eB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eB
	Fn845(m, b+528, b+304, b+288)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eE
	goto s
u:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
at:
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if V&-129 != 67 {
		goto au
	}
	h = base.I32_trunc_sat_f64_u(Y)
	dM = *(*int32)(unsafe.Add(a, _consts[2]))
	if dM != h {
		goto av
	}
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = dN
av:
	dO = *(*int32)(unsafe.Add(a, _consts[4]))
	if dO != h {
		goto aw
	}
	dP = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = dP
aw:
	dQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if dQ != h {
		goto ax
	}
	dR = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dR
ax:
	dS = *(*int32)(unsafe.Add(a, _consts[8]))
	if dS != h {
		goto ay
	}
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = dT
ay:
	dU = *(*int32)(unsafe.Add(a, _consts[10]))
	if dU != h {
		goto az
	}
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dV
az:
	dW = *(*int32)(unsafe.Add(a, _consts[12]))
	if dW != h {
		goto aA
	}
	dX = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dX
aA:
	dY = *(*int32)(unsafe.Add(a, _consts[14]))
	if dY != h {
		goto aB
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dZ
aB:
	d0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if d0 != h {
		goto aC
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = d1
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = Y
aD:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e7
	Fn489(m, b+528, b+208)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+528))
	n = ft
aE:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aG:
	if base.F64_lt(cq, float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
aI:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		bH = Z
		goto aJ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bG = 0
		goto aK
	}
	cU = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), cU)), e)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto aL
	}
	cV = aM
aM:
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
aK:
	bH = bG
aJ:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e9
	bI = b + 576
	d3 = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[19]))))
	aj = bJ * 12
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	if uint32(d4) <= uint32(L) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20]))) = L + bK
	d5 = *(*int32)(unsafe.Add(a, _consts[22]))
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(L)>>4)))) = uint8(d6)
	N = L
aO:
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_convert_i32_u(N)
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = d9 + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	bL = N + 16
	bM = 2147483647
	if uint32(bL) < uint32(bM) {
		goto aP
	}
	bN = bM
aQ:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bN
	fu = *(*float64)(unsafe.Add(a, uint32(b)+576))
	q = w + base.I32_trunc_sat_f64_u(fu)
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ea)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = base.F64_convert_i32_s(int32(int64(bD<<(uint(bF)%32))|int64(int32(1)<<(uint(bB)%32))) | bH)
	fv = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = fv
	fa = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(fa)
	eb = 2
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(eb)
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	if bO != 0 {
		goto aR
	}
	ec = 0
	ed = m.G0
	i = ed - 32
	m.G0 = i
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[26])))
	ak = Fn1828(m, y, y)
	a = m.M
	bP = y << 3
	if bP == ec {
		goto aS
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = *(*int32)(unsafe.Add(a, uint32(al+ak)+4))
	base.MemoryCopy(m, al+ef, al+94632, bP)
aS:
	if y < 1 {
		goto aT
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	am = 94632
	an = eg
	ao = eh
aU:
	cl = *(*int64)(unsafe.Add(a, uint32(ao+am)))
	if cl&-8796093022208 != -1618481116086272 {
		bQ = ao
		goto aV
	}
	ei = Fn1837(m, base.I32_wrap_i64(cl))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(ei)
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cm
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cm
	fb = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = fb
	Fn1834(m, ak, an, i)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = ej
aV:
	bR = an + 1
	if y != bR {
		am = am + 8
		an = bR
		ao = bQ
		goto aU
	}
aT:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ak)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	fc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	Fn721(m, b+528, b+192, 1058160, b+176)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	z = b + 576
	goto d
c:
	W = float64(5)
	A = base.I64_reinterpret_f64(W)
	ap = A << 1
	if ap == 0 {
		goto g
	}
	if base.F64_ne(W, W) != 0 {
		goto g
	}
	s = base.I64_reinterpret_f64(c)
	aU = 2047
	D = base.I32_wrap_i64(int64(uint64(s)>>52)) & aU
	if D != aU {
		goto aW
	}
g:
	ct = base.F64_mul(c, W)
	B = base.F64_div(ct, ct)
b:
	cv = B
	goto v
aW:
	b0 = s << 1
	if uint64(ap) < uint64(b0) {
		goto aX
	}
	if b0 == ap {
		goto aY
	}
	cu = c
aZ:
	B = cu
	goto b
aX:
	aa = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if D != 0 {
		goto a0
	}
	aV = 0
	b1 = s << 12
	if b1 < 0 {
		E = aV
		goto a1
	}
	b2 = b1
	aW = aV
a2:
	aX = aW + -1
	b3 = b2 << 1
	if -1 < b3 {
		b2 = b3
		aW = aX
		goto a2
	}
	E = aX
a1:
	b4 = s << (uint(base.I64_extend_i32_u(1-E)) % 64)
	if aa != 0 {
		b6 = b4
		aY = E
		goto h
	}
	b7 = b4
	aZ = E
a3:
	b8 = A << 12
	if 0 <= b8 {
		goto a4
	}
	ab = 0
a5:
	aq = A << (uint(base.I64_extend_i32_u(1-ab)) % 64)
	ar = b7
	F = aZ
	G = ab
a6:
	if F <= G {
		au = ar
		ac = F
		goto i
	}
	as = ar
	a2 = F
a7:
	at = as - aq
	if at <= -1 {
		cb = as
		goto j
	}
	if at != 0 {
		cb = at
		goto j
	}
	B = base.F64_mul(c, float64(0))
	goto b
aY:
	cu = base.F64_mul(c, float64(0))
	goto aZ
h:
	aq = A&4503599627370495 | 4503599627370496
	ar = b6
	F = aY
	G = aa
	goto a6
a0:
	b5 = s&4503599627370495 | 4503599627370496
	if aa == 0 {
		b7 = b5
		aZ = D
		goto a3
	}
	b6 = b5
	aY = D
	goto h
a4:
	b9 = b8
	a0 = 0
a8:
	a1 = a0 + -1
	ca = b9 << 1
	if -1 < ca {
		b9 = ca
		a0 = a1
		goto a8
	}
	ab = a1
	goto a5
i:
	av = au - aq
	if av <= -1 {
		R = au
		goto k
	}
	if av != 0 {
		R = av
		goto k
	}
	B = base.F64_mul(c, float64(0))
	goto b
a9:
	au = cc
	ac = G
	goto i
j:
	cc = cb << 1
	a3 = a2 + -1
	if G < a3 {
		as = cc
		a2 = a3
		goto a7
	}
	goto a9
k:
	if 4503599627370495 < uint64(R) {
		ax = R
		H = ac
		goto ba
	}
	aw = R
	a4 = ac
bb:
	a5 = a4 + -1
	cd = aw << 1
	if uint64(aw) < 2251799813685248 {
		aw = cd
		a4 = a5
		goto bb
	}
	ax = cd
	H = a5
ba:
	if H <= 0 {
		goto bc
	}
	ce = ax + -4503599627370496 | base.I64_extend_i32_u(H)<<52
bd:
	B = base.F64_reinterpret_i64(ce | s&int64(-9223372036854775807-1))
	goto b
bc:
	ce = int64(uint64(ax) >> (uint(base.I64_extend_i32_u(1-H)) % 64))
	goto bd
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		a6 = 0
		goto be
	}
	cw = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cw)), u)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto bf
	}
	cx = aB
bg:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
be:
	a7 = a6
	goto x
bf:
	cx = base.F64_add(aB, cw)
	goto bg
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		a8 = 0
		goto bh
	}
	cz = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cz)), d)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto bi
	}
	cA = aC
bj:
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cA))
bh:
	a9 = a8
	goto z
bi:
	cA = base.F64_add(aC, cz)
	goto bj
C:
	cC = base.F64_add(aD, cB)
	goto D
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		bd = 0
		goto bk
	}
	cD = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cD)), d)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bl
	}
	cE = aE
bm:
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cE))
bk:
	be = bd
	goto F
bl:
	cE = base.F64_add(aE, cD)
	goto bm
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bg = 0
		goto bn
	}
	cF = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cF)), v)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto bo
	}
	cG = aF
bp:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
bn:
	bh = bg
	goto I
bo:
	cG = base.F64_add(aF, cF)
	goto bp
J:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	if U == 1 {
		l = X
		goto T
	}
	goto S
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bj = 0
		goto bq
	}
	cH = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cH)), l)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto br
	}
	cI = aG
bs:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cI))
bq:
	bk = bj
	goto V
br:
	cI = base.F64_add(aG, cH)
	goto bs
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bl = 0
		goto bt
	}
	cJ = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cJ)), k)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto bu
	}
	cK = aH
bv:
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
bt:
	bm = bl
	goto X
bu:
	cK = base.F64_add(aH, cJ)
	goto bv
aa:
	cM = base.F64_add(aI, cL)
	goto ab
f:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e1
	Fn1037(m, b+528, b+48, b+32)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	fr = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bp = dt
	cN = fr
	goto ac
ad:
	dy = Fn1760(m, bs, 7)
	a = m.M
	J = dy
	goto ae
af:
	bv = bt
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(bw)
	z = b + 560
	goto d
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bA = 0
		goto bw
	}
	cO = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cO)), j)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto bx
	}
	cP = aJ
by:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
bw:
	bB = bA
	goto at
bx:
	cP = base.F64_add(aJ, cO)
	goto by
au:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	if V == 1 {
		n = Y
		goto aE
	}
	goto aD
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bC = 0
		goto bz
	}
	cQ = float64(4.294967296e+09)
	aK = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cQ)), n)
	if base.F64_lt(aK, float64(0)) != 0 {
		goto bA
	}
	cR = aK
bB:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
bz:
	bD = bC
	goto aG
bA:
	cR = base.F64_add(aK, cQ)
	goto bB
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		bE = 0
		goto bC
	}
	cS = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), cS)), c)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto bD
	}
	cT = aL
bE:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
bC:
	bF = bE
	goto aI
bD:
	cT = base.F64_add(aL, cS)
	goto bE
aL:
	cV = base.F64_add(aM, cU)
	goto aM
aN:
	d7 = Fn1760(m, bK, 7)
	a = m.M
	N = d7
	goto aO
aP:
	bN = bL
	goto aQ
aR:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bO)
	z = b + 576
	goto d
}
func Fn134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aQ, b, R, S, aR, aS, aT, T, U, aU, aV, V, t, u, j, W int32
	var aW, aX, X, aY, Y, aZ, Z, aa, ab, a0, ac, v, a1, w, a2, a3 int32
	var a4, a5, ad, a6, a7, a8, a9, d, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, ae, x, br, bs, bt, l, e int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, y, bQ, bR, z, bS, bT, bU, bV, bW, n int32
	var af, ag, bX, ah, ai, A, o, bY, bZ, b0, b1, p, b2, b3, q, aj int32
	var ak, al, r, b4, am, b5, b6, f, b7, k, B, an, C, b8, b9, ca int32
	var D, E, F, cb, cc, ao, ap, cd, ce, cf, G, H, I, cg, aq, ar int32
	var J, as, at, ch, K, ci int32
	var c, au, cj, s, ck, cl, g, cm, cn, co, cp, av, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, h, cB, cC, L, cD, cE, cF, N, cG int64
	var cH, cI, cJ, aw, ax, cK, cL, cM, cN, ay, az, cO, cP, aA, aB, cQ int64
	var cR, cS, cT, aC, aD, cU, cV, cW, cX, cY, cZ, aE, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, aF, aG, dc, aH, dd, de, df, aI int64
	var aJ, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var O, dt, P, du, i, aK, aL, aM, aN, Q, dv, dw, dx, dy, aO, aP float64
	var dz, dA, dB, dC float64
	_, _, _, _, _, _, _ = aT, aV, aW, a9, bK, bM, bO
	aQ = m.G0
	b = aQ - 2944
	m.G0 = b
	R = -1
	S = 0
r:
	if R == 1 {
		ab = S
		goto f
	}
	if 33030144 <= uint32(b+896) {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+896)) < 131073 {
		goto g
	}
	Fn390(m, b+896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	c = 0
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
	aT = 0
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	U = T + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = U
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	aU = *(*int32)(unsafe.Add(a, _consts[28]))
	if T < aU {
		Y = U
		goto h
	}
	aV = 0
	V = *(*int32)(unsafe.Add(a, _consts[27]))
	t = *(*int32)(unsafe.Add(a, _consts[28]))
	if V <= t {
		W = t
		goto s
	}
	u = t
t:
	if u != 0 {
		goto u
	}
	j = 8
v:
	if j < V {
		u = j
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = j
	W = j
s:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[29]))
	X = Fn386(m, aX, W*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = X
	if X != 0 {
		goto w
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 2944
	return
x:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto i
a:
	cg = int32(m.ExcTag)
	dq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cg == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
f:
	if ab != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	O = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = O
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 0
	a0 = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	v = ac + l1
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cj
	dt = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dt
	a1 = *(*int32)(unsafe.Add(a, _consts[30]))
	w = a0
	s = au
	P = float64(0)
j:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	Fn1867(m, b+832, b+280, 68104, 1209072)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if w&1 == 0 {
		a3 = 0
		a4 = Fn1738(m, a3, 6)
		a = m.M
		a5 = *(*int32)(unsafe.Add(a, _consts[1]))
		ad = a4 + a5
		*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(ad))) = a1 + 240
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	Fn132(m, b+800, b+264, a6, b+248, b+232, b+216)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if s&4294967167 != 67 {
		goto B
	}
	if av&4294967167 != 67 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	Fn1843(m, b+784, b+168, b+152)
	a = m.M
k:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cA
	h = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	i = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a9 = base.B2i32(h&-129 != 67)
	if h&-129 != 67 {
		goto l
	}
	d = base.I32_trunc_sat_f64_u(i)
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	if ba != d {
		goto C
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = bb
C:
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	if bc != d {
		goto D
	}
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = bd
D:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	if be != d {
		goto E
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = bf
E:
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	if bg != d {
		goto F
	}
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bh
F:
	bi = *(*int32)(unsafe.Add(a, _consts[10]))
	if bi != d {
		goto G
	}
	bj = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = bj
G:
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	if bk != d {
		goto H
	}
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = bl
H:
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
	if bm != d {
		goto I
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = bn
I:
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
	if bo != d {
		goto l
	}
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bp
l:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	Fn1867(m, b+768, b+136, 94000, 1209144)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	cD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cD
	if 1 < uint64(L+-1) {
		goto J
	}
	ae = 1
	aK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == ae {
		w = ae
		s = h
		P = i
		goto j
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = O
	if h&-129 != 67 {
		goto n
	}
	e = base.I32_trunc_sat_f64_u(i)
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	if bu != e {
		goto K
	}
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = bv
K:
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	if bw != e {
		goto L
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = bx
L:
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	if by != e {
		goto M
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = bz
M:
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	if bA != e {
		goto N
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bB
N:
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	if bC != e {
		goto O
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = bD
O:
	bE = *(*int32)(unsafe.Add(a, _consts[12]))
	if bE != e {
		goto P
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = bF
P:
	bG = *(*int32)(unsafe.Add(a, _consts[14]))
	if bG != e {
		goto Q
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = bH
Q:
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	if bI != e {
		goto n
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bJ
n:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bL + -1
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	aP = O
	n = ac
R:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aP
	af = n + l1
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(af)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c6
	dz = *(*float64)(unsafe.Add(a, uint32(af)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dz
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c8
	ag = b + 560
	bX = 2
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[19]))))
	A = ah * 12
	o = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	if uint32(bY) <= uint32(o) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20]))) = o + ai
	bZ = *(*int32)(unsafe.Add(a, _consts[22]))
	b0 = 7
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(o)>>4)))) = uint8(b0)
	p = o
T:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(p)
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	q = b3 + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bX)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	aj = p + 16
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto U
	}
	al = ak
V:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = da
	dA = *(*float64)(unsafe.Add(a, uint32(b)+784))
	r = n + base.I32_trunc_sat_f64_u(dA)
	dB = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = dB
	db = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(db)
	b4 = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(b4)
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	if am != 0 {
		goto W
	}
	b5 = 0
	b6 = m.G0
	f = b6 - 32
	m.G0 = f
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[32])))
	B = Fn1828(m, k, k)
	a = m.M
	an = k << 3
	if an == b5 {
		goto X
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = *(*int32)(unsafe.Add(a, uint32(C+B)+4))
	base.MemoryCopy(m, C+b8, C+97832, an)
X:
	if k < 1 {
		goto Y
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	D = 97832
	E = b9
	F = ca
Z:
	aF = *(*int64)(unsafe.Add(a, uint32(F+D)))
	if aF&-8796093022208 != -1618481116086272 {
		ao = F
		goto aa
	}
	cb = Fn1837(m, base.I32_wrap_i64(aF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(cb)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aG
	dc = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dc
	Fn1834(m, B, E, f)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = cc
aa:
	ap = E + 1
	if k != ap {
		D = D + 8
		E = ap
		F = ao
		goto Z
	}
Y:
	m.G0 = f + 32
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(B)
	dd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn721(m, b+528, b+104, 1060320, b+88)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
ab:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	aJ = 4681203740605153280
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	dg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	di = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn808(m, b+496, b+72, b+56, b+40)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cf == 0 {
		goto x
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	G = b + 24
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H < 6 {
		goto o
	}
	if H&2147483519 == 67 {
		goto o
	}
	dC = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dC) != 0) != 0 {
		I = G
		goto ac
	}
o:
	I = b + 8
ac:
	do = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	goto i
h:
	aZ = *(*int32)(unsafe.Add(a, _consts[29]))
	Z = aZ + Y*164 + -164
	aa = b + 492
	if aa == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = 0
	goto f
w:
	aY = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = aY
	goto h
u:
	j = u << 1
	goto v
ad:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bN + -1
	cG = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cG
	bO = 8
	cH = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cH
	cI = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	cJ = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	Fn1867(m, b+848, b+472, 344, 1209216)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if y < 6 {
		goto c
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dv) == 0) != 0 {
		goto c
	}
	if y|128 == 195 {
		goto c
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aw
	ax = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ax
	cK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	Fn795(m, b+832, b+456, b+440)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
ae:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	az = 4681456078523727872
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	cO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	Fn740(m, b+800, b+424, b+408)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if z < 6 {
		goto d
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dw) == 0) != 0 {
		goto d
	}
	if z|128 == 195 {
		goto d
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aA
	aB = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aB
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	Fn795(m, b+784, b+392, b+376)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
af:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	aD = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	cU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	Fn740(m, b+768, b+360, b+344)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cX
	Fn1867(m, b+720, b+328, 97320, 1209288)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if cY != 1 {
		goto p
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cZ != 1 {
		goto p
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+768))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aO = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = aO
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
ag:
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = base.F64_convert_i32_u(l1)
	n = bW
	goto R
b:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	Fn845(m, b+672, b+200, b+184)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	goto k
B:
	if s != 1 {
		goto b
	}
	if av != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	du = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(P, du)
	goto k
J:
	if L == 0 {
		goto m
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	x = b + 120
	N = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if N != 1 {
		goto ah
	}
	aM = *(*float64)(unsafe.Add(a, uint32(x)))
	aN = float64(0)
	l = base.F64_gt(aM, aN) | base.F64_lt(aM, aN)
e:
	if l != 0 {
		w = 1
		s = h
		P = i
		goto j
	}
	goto m
ah:
	Q = *(*float64)(unsafe.Add(a, uint32(x)))
	if N&-129 == 67 {
		br = 0
		bs = *(*int32)(unsafe.Add(a, _consts[1]))
		bt = *(*int32)(unsafe.Add(a, uint32(bs+base.I32_trunc_sat_f64_u(Q))))
		l = base.B2i32(bt != br)
		goto e
	}
	if N == 4 {
		l = base.F64_ne(Q, float64(0))
		goto e
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto e
c:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	goto ae
d:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cT
	goto af
p:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c3
	Fn1037(m, b+576, b+312, b+296)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	goto ag
S:
	b1 = Fn1760(m, ai, 7)
	a = m.M
	p = b1
	goto T
U:
	al = aj
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(am)
	goto ab
y:
	aq = int32(dq)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 492
	at = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if at == 0 {
		goto q
	}
	if as == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if ch == as {
		goto ai
	}
	K = 0
aj:
	if K != 0 {
		goto ak
	}
	Fn22(m, J, ar)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	R = K
	S = ar
	goto r
q:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	K = at
	goto aj
}
func Fn175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, ar, as, at, o, au, av, aw, ax, ay int32
	var az, p, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, q, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, s, aY, aZ, a0 int32
	var t, u, v, l, g, a1, a2, a3, f, h, w, a4, x, a5, n, y int32
	var z, a6, a7, A, a8, a9, ba, bb, bc, bd int32
	var c, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, B, C, D int64
	var E, F, G, bq, br, H, I, J, K, L, N, bs, bt, bu, O, P int64
	var Q, R, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, S, T, bF, bG int64
	var bH, bI, bJ, bK, bL, U, bM, bN, bO, bP, bQ, bR, e, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, V, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, W, X, Y, Z, aa, i, ab, ac, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, ad int64
	var co, cp, ae, cq, af, cr, ag, cs, ct, cu, ah, cv, ai, j, aj, cw float64
	var k, ak, cx, d float64
	al = m.G0
	b = al - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+896)) < 131073 {
		goto e
	}
	Fn390(m, b+896)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	c = 0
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
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bf
	Fn1867(m, b+880, b+624, 83024, 1104600)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if ap != 72 {
		goto h
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*float64)(unsafe.Add(a, uint32(b)+880))
	as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(co))))
	o = aq
	ae = base.F64_convert_i32_u(as)
i:
	if o != 0 {
		goto b
	}
	if base.F64_ne(ae, float64(0)) != 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
	Fn1867(m, b+864, b+592, 69144, 1104672)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if av != 72 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	cq = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(cq))))
	af = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = af
	p = aw
	ag = af
k:
	if p != 0 {
		goto b
	}
	if base.F64_ne(ag, float64(1)) != 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	Fn1867(m, b+752, b+560, 69144, 1104744)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	Fn1160(m, b+752, b+544, b+528)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	Fn1867(m, b+752, b+512, 82840, 1104816)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aD != 7 {
		goto b
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(cs) != 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	Fn1867(m, b+752, b+496, 69144, 1104888)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = I
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	Fn1160(m, b+752, b+480, b+464)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	Fn1867(m, b+752, b+448, 82880, 1104960)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bs != 1 {
		goto b
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_ne(ct, float64(-1)) != 0 {
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	Fn1867(m, b+752, b+432, 69144, 1105032)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	Fn1160(m, b+832, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Fn1867(m, b+752, b+384, 82880, 1105104)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bA
	aK = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aK == 0 {
		goto l
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	Fn529(m, b+752, b+368, 82880, b+352, 1105176, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aM == 0 {
		goto m
	}
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = S
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	Fn529(m, b+752, b+336, 82856, b+320, 1105248, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	Fn1867(m, b+752, b+304, 68192, 1105320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bL
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	cu = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = base.B2i32(U != 1) | base.F64_ne(cu, float64(1))
	ah = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ah
	if q != 1 {
		j = ah
		goto n
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
	Fn1867(m, b+752, b+288, 68192, 1105392)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	bO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ai = base.F64_convert_i32_u(base.B2i32(bO != 1) | base.F64_ne(cv, float64(3)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ai
	j = ai
n:
	aj = float64(0)
	if base.F64_gt(j, aj)|base.F64_lt(j, aj) != 1 {
		k = j
		goto o
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	Fn1867(m, b+816, b+272, 68192, 1105464)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+816))
	k = base.F64_convert_i32_u(base.B2i32(bR != 1) | base.F64_ne(cw, float64(4)))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = k
	ak = float64(0)
	if base.F64_gt(k, ak)|base.F64_lt(k, ak) != 0 {
		goto c
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[30]))
	aT = Fn1738(m, aR, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aT + aU
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 288
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	bS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	Fn175(m, b+752, b+256, l2, b+240, b+224, b+208, b+192)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb == 0 {
		goto p
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
q:
	m.G0 = b + 2944
	return
a:
	return
h:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	Fn1167(m, b+752, b+608)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	cp = *(*float64)(unsafe.Add(a, uint32(b)+752))
	o = base.B2i32(bi != 1)
	ae = cp
	goto i
m:
	Fn1758(m, 42, 67216)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1758(m, 42, 67216)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	Fn1867(m, b+752, b+176, 83744, 1105536)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b0
	if base.I32_wrap_i64(V) != 72 {
		goto r
	}
	aX = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aY = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(cx))+12))
	if aY == aX {
		goto s
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	Fn1867(m, b+784, b+96, 68168, 1105608)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	Fn1159(m, b+752, b+80, b+64, b+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
j:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bm
	Fn1167(m, b+848, b+576)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	cr = *(*float64)(unsafe.Add(a, uint32(b)+848))
	p = base.B2i32(bn != 1)
	ag = cr
	goto k
r:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	Fn1867(m, b+768, b+160, 68168, 1259832)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	Fn1159(m, b+752, b+144, b+128, b+112)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
s:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	u = 72
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[19]))))
	l = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	if uint32(a1) <= uint32(g) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = g + v
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(g)>>4)))) = uint8(u)
	f = g
u:
	h = s + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	b9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	w = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(w)))
	W = *(*int64)(unsafe.Add(a, uint32(w)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto v
	}
	Y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(Y) {
		goto w
	}
	Z = Y
x:
	i = Z
f:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	A = a7 + f
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	if i == 0 {
		goto y
	}
	ab = i
z:
	*(*int64)(unsafe.Add(a, uint32(A+a6)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(f)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	Fn804(m, b+752, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto c
t:
	a3 = Fn1760(m, v, u)
	a = m.M
	f = a3
	goto u
d:
	i = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
A:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
B:
	i = base.I64_extend_i32_u(z) | -2212217395085312
	goto f
w:
	Z = 9221120237041090560
	goto x
g:
	a4 = 0
	x = Fn1738(m, a4, 4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	n = x + a5
	aa = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(aa) < 4294967296 {
		goto C
	}
	y = 2
D:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	z = x
	goto B
C:
	y = 1
	goto D
y:
	ab = -2243003720663040
	goto z
p:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto q
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, aB, c, j, aC, aD, aE, e, aF, aG, aH, aI, aJ int32
	var k, aK, aL, aM, f, l, aN, aO, aP, g, aQ, aR, aS, aT, aU, n int32
	var aV, aW, aX, h, aY, aZ, a0, o, a1, a2, a3, i, a4, a5 int32
	var d, F, a6, a7, G, a8, a9, p, H, I, J, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, K, L, bj, bk, bl, bm, bn, bo, N, bp, bq, br int64
	var bs, bt, q, bu, bv, r, O, bw, bx, P, by, bz, s, Q, R, S int64
	var T, U, bA, bB, bC, bD, bE, bF, bG, V, W, bH, bI, bJ, bK, bL int64
	var bM, X, bN, bO, bP, bQ, bR, t, bS, bT, u, Y, bU, bV, bW, bX int64
	var bY, bZ, Z, b0, b1, b2, b3, b4, v, b5, b6, w, aa, ab, ac, b7 int64
	var b8, b9, ad, ae, af, ca, cb, cc int64
	var cd, ag, ah, ai, aj, ak, x, ce, cf, cg, ch, y, al, am, an, z float64
	var ci, ao, ap, aq, ar, A, cj, ck, cl, cm, B, as, at, au, C, cn float64
	var co, D, av, aw, ax, E, cp, cq float64
	ay = m.G0
	b = ay - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+864)) < 131073 {
		goto h
	}
	Fn390(m, b+864)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aB + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	cd = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	ag = base.F64_convert_i32_u(l1)
	if F != 6 {
		goto u
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	Fn993(m, b+768, b+624)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(G+-1) {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto i
	}
j:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ch = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	bp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	Fn1159(m, b+2912, b+512, b+496, b+480)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	q = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	y = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = q
	if 1 < uint64(q+-1) {
		goto w
	}
	al = float64(0)
	if base.F64_gt(y, al)|base.F64_lt(y, al) == 1 {
		goto l
	}
m:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	ci = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ci
	if O != 6 {
		goto x
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	Fn993(m, b+752, b+368)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(P+-1) {
		goto y
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto n
	}
o:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	cm = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	Fn1159(m, b+2912, b+256, b+240, b+224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
p:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	B = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = t
	if 1 < uint64(t+-1) {
		goto z
	}
	as = float64(0)
	if base.F64_gt(B, as)|base.F64_lt(B, as) == 1 {
		goto q
	}
r:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	cn = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cn
	if Y != 9 {
		goto A
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn551(m, b+2912, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
B:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	D = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = v
	if 1 < uint64(v+-1) {
		goto C
	}
	av = float64(0)
	if base.F64_gt(D, av)|base.F64_lt(D, av) == 1 {
		goto s
	}
t:
	cq = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cq
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ad
	ae = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	Fn1162(m, b+2912, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 2928
	return
a:
	return
u:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	Fn1867(m, b+2912, b+704, 66696, 1256952)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cf
	K = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cg = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	Fn1166(m, b+2912, b+688, b+672, b+656, b+640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto k
i:
	H = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	Fn1867(m, b+816, b+592, 66696, 1088040)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ce
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	be = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	Fn1166(m, b+2912, b+576, b+560, b+544, b+528)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
v:
	if G == 0 {
		goto j
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	j = b + 608
	p = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if p != 1 {
		goto D
	}
	aj = *(*float64)(unsafe.Add(a, uint32(j)))
	ak = float64(0)
	e = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
c:
	if e == 0 {
		goto j
	}
	goto i
D:
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	if p&-129 == 67 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[1]))
		aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(x))))
		e = base.B2i32(aE != aC)
		goto c
	}
	if p == 4 {
		e = base.F64_ne(x, float64(0))
		goto c
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
w:
	if q == 0 {
		goto m
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bv
	k = b + 464
	r = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if r != 1 {
		goto E
	}
	am = *(*float64)(unsafe.Add(a, uint32(k)))
	an = float64(0)
	f = base.F64_gt(am, an) | base.F64_lt(am, an)
d:
	if f == 0 {
		goto m
	}
	goto l
E:
	z = *(*float64)(unsafe.Add(a, uint32(k)))
	if r&-129 == 67 {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[1]))
		aM = *(*int32)(unsafe.Add(a, uint32(aL+base.I32_trunc_sat_f64_u(z))))
		f = base.B2i32(aM != aK)
		goto d
	}
	if r == 4 {
		f = base.F64_ne(z, float64(0))
		goto d
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto d
x:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	Fn1867(m, b+2912, b+448, 66696, 1257024)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ck
	V = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cl = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	Fn1166(m, b+2912, b+432, b+416, b+400, b+384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
n:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	Fn1867(m, b+2912, b+336, 66696, 1088112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	cj = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cj
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	bA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	Fn1166(m, b+2912, b+320, b+304, b+288, b+272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto p
y:
	if P == 0 {
		goto o
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	l = b + 352
	s = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if s != 1 {
		goto F
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l)))
	ar = float64(0)
	g = base.F64_gt(aq, ar) | base.F64_lt(aq, ar)
e:
	if g == 0 {
		goto o
	}
	goto n
F:
	A = *(*float64)(unsafe.Add(a, uint32(l)))
	if s&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[1]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(A))))
		g = base.B2i32(aP != aN)
		goto e
	}
	if s == 4 {
		g = base.F64_ne(A, float64(0))
		goto e
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto e
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
z:
	if t == 0 {
		goto r
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	n = b + 208
	u = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if u != 1 {
		goto G
	}
	at = *(*float64)(unsafe.Add(a, uint32(n)))
	au = float64(0)
	h = base.F64_gt(at, au) | base.F64_lt(at, au)
f:
	if h == 0 {
		goto r
	}
	goto q
G:
	C = *(*float64)(unsafe.Add(a, uint32(n)))
	if u&-129 == 67 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[1]))
		aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(C))))
		h = base.B2i32(aX != aV)
		goto f
	}
	if u == 4 {
		h = base.F64_ne(C, float64(0))
		goto f
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(C) != 0)
	goto f
A:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	Fn1867(m, b+2912, b+192, 42576, 1257096)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = co
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	Fn1159(m, b+2912, b+176, b+160, b+144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto B
s:
	cp = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cp
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aa
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	Fn1162(m, l0, b+80, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
C:
	if v == 0 {
		goto t
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	o = b + 96
	w = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if w != 1 {
		goto H
	}
	aw = *(*float64)(unsafe.Add(a, uint32(o)))
	ax = float64(0)
	i = base.F64_gt(aw, ax) | base.F64_lt(aw, ax)
g:
	if i == 0 {
		goto t
	}
	goto s
H:
	E = *(*float64)(unsafe.Add(a, uint32(o)))
	if w&-129 == 67 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[1]))
		a3 = *(*int32)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(E))))
		i = base.B2i32(a3 != a1)
		goto g
	}
	if w == 4 {
		i = base.F64_ne(E, float64(0))
		goto g
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(E) != 0)
	goto g
}
func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, b, at, au, av, aw, v, w, x, h, ax, i, j, ay, az, aA int32
	var aB, aC, aD, g, aE, aF, aG, k, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, y, z, A, l, aS, n, o, aT, aU, aV, aW, aX, aY int32
	var d, aZ, a0, a1, B, C, D, p, a2, q, r, a3, a4, a5, a6, a7 int32
	var a8, e, a9, ba, bb, E, F, G, s, bc, t, u, bd, be, bf, bg int32
	var bh, bi, f, bj, bk, bl int32
	var c, bm, bn, H, bo, bp, bq, br, I, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, J, bD, bE, K, bF, bG, L, bH, bI, N, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, O, P, bR, bS, bT, bU, bV, bW, Q, bX int64
	var bY, bZ, b0, b1, b2, R, b3, b4, b5, b6, b7, b8, b9, ca, S, T int64
	var U, V, cb, cc, cd, ce, W, X, Y, cf, cg, ch, ci, Z, aa, ab int64
	var ac, cj, ck, cl, cm, ad, ae, af, cn, co, cp, cq, ag, ah, cr, cs int64
	var ct, cu, cv, cw, ai, aj, ak, cx, cy, al, am, cz, cA, cB, cC, an int64
	var ao, cD, cE, cF, cG, cH, cI, cJ, ap, cK, aq, cL, ar float64
	as = m.G0
	b = as - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+960)) < 131073 {
		goto g
	}
	Fn390(m, b+960)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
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
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	Fn1867(m, b+784, b+656, 94864, 1168176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+784))
	H = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l3))) = ao
	if base.I32_wrap_i64(H) != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto h
	}
l:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	Fn1867(m, b+944, b+640, 320, 1168248)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = br
	v = b + 624
	w = 95368
	x = 4
	I = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if I&-129 == 67 {
		goto m
	}
	g = 0
b:
	if g != 0 {
		goto n
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	Fn1867(m, b+912, b+608, 95392, 1168320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bw != 1 {
		goto i
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_ne(cE, float64(0)) != 0 {
		goto i
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	Fn1867(m, b+880, b+592, 320, 1168392)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
j:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	P = 4681290602023747584
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	bT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	Fn218(m, b+784, l1, b+448, b+432, b+416)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	Fn1867(m, b+784, b+400, 95392, 1168608)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bX
	if base.I32_wrap_i64(Q) != 1 {
		goto o
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bZ
p:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cI = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cI, float64(1))
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b2
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	if base.I32_wrap_i64(R) == 0 {
		goto q
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	Fn529(m, b+784, b+368, 95392, b+352, 1168680, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b8
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ca
	Fn1867(m, b+784, b+336, 95424, 1168752)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	U = 4681292801047003136
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	Fn218(m, b+784, l1, b+320, b+304, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	Fn1867(m, b+784, b+272, 95440, 1168824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	y = b + 256
	z = 95456
	A = 4
	Y = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if Y&-129 == 67 {
		goto r
	}
	d = 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	if d != 0 {
		goto s
	}
	ap = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ap
	if d != 0 {
		goto u
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	Fn1867(m, b+784, b+240, 95440, 1168896)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = 4681296649337700352
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	Fn218(m, b+880, l1, b+224, b+208, b+192)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
u:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	Fn1867(m, b+784, b+176, 95480, 1168968)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	B = b + 160
	C = 95456
	D = 4
	af = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if af&-129 == 67 {
		goto v
	}
	e = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	if e != 0 {
		goto w
	}
	aq = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aq
	if e != 0 {
		goto y
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	Fn1867(m, b+816, b+144, 95480, 1169040)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	ah = 4681298298605142016
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	Fn218(m, b+848, l1, b+128, b+112, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
y:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	Fn1867(m, b+784, b+80, 95504, 1169112)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	E = b + 64
	F = 95456
	G = 4
	ak = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if ak&-129 == 67 {
		goto z
	}
	f = 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	if f != 0 {
		goto A
	}
	ar = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ar
	if f != 0 {
		goto h
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cy
	Fn1867(m, b+800, b+48, 95504, 1169184)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	am = 4681300497628397568
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	cB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	Fn218(m, b+816, l1, b+32, b+16, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
h:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 3008
	return
a:
	return
q:
	Fn1758(m, 42, 67216)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cD = *(*float64)(unsafe.Add(a, uint32(v)))
	h = base.I32_trunc_sat_f64_u(cD)
	if w == h {
		g = 1
		goto b
	}
	ax = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = i + h
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ay != x {
		goto C
	}
	if I == 195 {
		goto D
	}
	az = Fn1848(m, w, h, x)
	a = m.M
	g = az
	goto b
C:
	g = ax
	goto b
D:
	aA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	g = base.B2i32(aA == aB) & base.B2i32(aC == aD)
	goto b
i:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	Fn1867(m, b+880, b+576, 320, 1168464)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if k < 6 {
		goto f
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cF) == 0) != 0 {
		goto f
	}
	if k|128 == 195 {
		goto f
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	bD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	K = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	Fn795(m, b+864, b+560, b+544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
E:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	N = 4680534687779651584
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	Fn740(m, b+848, b+528, b+512)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	Fn1867(m, b+832, b+496, 95392, 1168536)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bL != 1 {
		goto k
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if bM != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	cG = *(*float64)(unsafe.Add(a, uint32(b)+848))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_add(cG, cH)
	goto j
f:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bG
	goto E
k:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	Fn1037(m, b+896, b+480, b+464)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto j
o:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	Fn477(m, b+784, b+384)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto p
r:
	cJ = *(*float64)(unsafe.Add(a, uint32(y)))
	l = base.I32_trunc_sat_f64_u(cJ)
	if z == l {
		d = 1
		goto c
	}
	aS = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + l
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT != A {
		goto F
	}
	if Y == 195 {
		goto G
	}
	aU = Fn1848(m, z, l, A)
	a = m.M
	d = aU
	goto c
F:
	d = aS
	goto c
G:
	aV = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	aX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	d = base.B2i32(aV == aW) & base.B2i32(aX == aY)
	goto c
s:
	ap = float64(0)
	goto t
v:
	cK = *(*float64)(unsafe.Add(a, uint32(B)))
	p = base.I32_trunc_sat_f64_u(cK)
	if C == p {
		e = 1
		goto d
	}
	a2 = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + p
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a3 != D {
		goto H
	}
	if af == 195 {
		goto I
	}
	a4 = Fn1848(m, C, p, D)
	a = m.M
	e = a4
	goto d
H:
	e = a2
	goto d
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	e = base.B2i32(a5 == a6) & base.B2i32(a7 == a8)
	goto d
w:
	aq = float64(0)
	goto x
z:
	cL = *(*float64)(unsafe.Add(a, uint32(E)))
	s = base.I32_trunc_sat_f64_u(cL)
	if F == s {
		f = 1
		goto e
	}
	bc = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + s
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if bd != G {
		goto J
	}
	if ak == 195 {
		goto K
	}
	be = Fn1848(m, F, s, G)
	a = m.M
	f = be
	goto e
J:
	f = bc
	goto e
K:
	bf = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	bh = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	f = base.B2i32(bf == bg) & base.B2i32(bh == bi)
	goto e
A:
	ar = float64(0)
	goto B
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, w, f, g, am, an, ao, ap, aq, ar, as, at, au int32
	var x, h, y, q, av, aw, ax, z, ay, az, aA, A, i, B, r, aB int32
	var aC, aD, C, aE, aF, aG, aH, aI, aJ, aK, D, E, s, n, aL, aM int32
	var aN, l, o, F, aO, G, aP, t, H, I, aQ, aR, J, aS, aT, aU int32
	var K, aV, aW, aX, aY int32
	var d, aZ, a0, a1, u, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, j int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var k, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, L, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, N, O, bZ, P, b0, b1, b2, b3, b4, Q, R, S, T int64
	var U, p, V, W, b5, b6, b7, X, Y, b8, Z, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, aa, ci, ab, ac, cj, ck, ad, ae, af, ag, ah, cl int64
	var cm, cn, ai int64
	var c, co, cp, v, cq, cr, cs, e, ct float64
	_, _ = am, an
	aj = m.G0
	b = aj - 2864
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+800)) < 131073 {
		goto j
	}
	Fn390(m, b+800)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	w = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	am = base.B2i32(g != 72)
	an = base.B2i32(g&-129 != 67)
	c = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c
	if g != 72 {
		goto r
	}
	co = *(*float64)(unsafe.Add(a, uint32(l3)))
	ao = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(co))))
	v = base.F64_convert_i32_u(ao)
	u = 1
s:
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = u
	if u != 1 {
		goto t
	}
	if base.F64_lt(c, v) != 0 {
		goto k
	}
u:
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	K = base.I32_wrap_i64(aa)
	if K == 72 {
		goto v
	}
	if K == 0 {
		goto w
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cj
	Fn529(m, b+2848, b+448, 304, b+432, 1090200, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
x:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY == 0 {
		goto y
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
z:
	m.G0 = b + 2864
	return
a:
	return
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	Fn1167(m, b+2848, b+544)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	v = cp
	u = a1
	goto s
k:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 72 {
		goto A
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cq))+12))
	if at == 0 {
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	Fn1867(m, b+752, b+320, 68168, 1090128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	if g != 72 {
		goto C
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(c)
D:
	if 2147483646 < uint32(h) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto m
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = base.I32_trunc_sat_f64_u(cr)
	q = f + y
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(av) <= uint32(h) {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aw) <= uint32(h) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+ax+h<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = j
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b8
	if base.I32_wrap_i64(Y) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(y)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	Fn1040(m, b+688, b+208, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
F:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
g:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	Fn1159(m, b+2848, b+192, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto d
t:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	aq = Fn1862(m, b+528, b+512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto u
	}
	goto k
e:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = X
	goto f
b:
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[19]))))
	s = w * 12
	n = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	if uint32(aL) <= uint32(n) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20]))) = n + E
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(n)>>4)))) = uint8(D)
	l = n
H:
	o = f + l
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	F = b + 32
	e = *(*float64)(unsafe.Add(a, uint32(F)))
	Q = *(*int64)(unsafe.Add(a, uint32(F)+8))
	R = Q + -1
	if 3 < uint64(R) {
		goto h
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto I
	}
	S = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(S) {
		goto J
	}
	T = S
K:
	p = T
n:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aR + l
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	if p == 0 {
		goto L
	}
	V = p
M:
	*(*int64)(unsafe.Add(a, uint32(J+aQ)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	Fn804(m, b+2848, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto d
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bZ
	if base.I32_wrap_i64(O) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(B)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	Fn1040(m, b+736, b+48, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
N:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	goto b
i:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = N
	goto c
A:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	Fn1867(m, b+720, b+416, 68168, 1257744)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c
	bO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	Fn1160(m, b+672, b+400, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	Fn1159(m, b+2848, b+368, b+352, b+336)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto d
B:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = c
	if g != 72 {
		goto O
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	i = base.I32_trunc_sat_f64_u(c)
P:
	if 2147483646 < uint32(i) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto p
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = base.I32_trunc_sat_f64_u(cs)
	r = f + B
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aB) <= uint32(i) {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aC) <= uint32(i) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+aD+i<<3)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = k
	goto c
C:
	if g&-129 != 67 {
		goto R
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	Fn584(m, b+2848, b+272, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bl
	goto g
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto S
	}
	x = 0
T:
	h = x
	goto D
S:
	x = -1
	goto T
m:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn1160(m, b+704, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto g
E:
	if j&4398046511104 != 0 {
		z = b + 2848
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
R:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	Fn1160(m, b+2848, b+304, b+288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
	goto g
O:
	if g&-129 != 67 {
		goto U
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	Fn584(m, b+2848, b+112, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	goto b
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto V
	}
	A = 0
W:
	i = A
	goto P
V:
	A = -1
	goto W
p:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	Fn1160(m, b+2848, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bx
	goto b
Q:
	if k&4398046511104 != 0 {
		C = b + 2848
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
U:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	Fn1160(m, b+2848, b+144, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	goto b
G:
	aN = Fn1760(m, E, D)
	a = m.M
	l = aN
	goto H
h:
	p = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
I:
	if base.F64_ge(e, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
X:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
Y:
	p = base.I64_extend_i32_u(I) | -2212217395085312
	goto n
J:
	T = 9221120237041090560
	goto K
q:
	aO = 0
	G = Fn1738(m, aO, 4)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	t = G + aP
	U = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(U) < 4294967296 {
		goto Z
	}
	H = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	I = G
	goto Y
Z:
	H = 1
	goto aa
L:
	V = -2243003720663040
	goto M
w:
	Fn1758(m, 42, 67216)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ct = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ct))
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	cl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	Fn610(m, b+2848, b+496, b+480, b+464)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto x
y:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto z
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) {
	a := m.M
	var aT, b, aU, aV, h, J, K, v, l, aW, aX, aY, aZ, d, a0, n int32
	var L, N, a1, O, a2, P, Q, a3, o, a4, R, a5, S, T, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, U, V, bq, W, br, X, bs, Y, Z, bt, aa, ab, w, p int32
	var bu, bv, bw, bx, q, by, bz, r, ac, ad, ae, i, bA, bB, af, bC int32
	var bD, f, bE, j, x, ag, y, bF, bG, bH, z, A, B, bI, bJ, ah int32
	var ai, bK, aj, bL, ak, al, C, s, bM, bN, bO, bP, t, bQ, bR, u int32
	var am, an, ao, c, bS, bT, ap, bU, bV, g, bW, k, D, aq, E, bX int32
	var bY, bZ, F, G, H, b0, b1, ar, as, b2, b3, at, b4, au, av, b5 int32
	var b6, b7, b8, b9, ca, cb, cc int32
	var e, aw, ax, cd, ce, cf, cg, ay, ch, ci, cj, ck, cl, az, cm, cn int64
	var co, cp, aA, cq, cr, cs, ct, cu, cv, cw, aB, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, aC, cI, cJ, cK, cL, aD, cM, cN, aE, cO int64
	var cP, cQ, cR, cS, cT, aF, cU, cV, cW, cX, cY, cZ, aG, c0, c1, c2 int64
	var c3, c4, aH, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aI, aJ int64
	var dg, aK, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var aL, aM, aN, dv, aO, dw, dx, dy, dz, I, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, aP, dJ, dK, aQ, dL, dM, dN, dO, aR, aS, dP, dQ, dR float64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0 float64
	aT = m.G0
	b = aT - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+544)) < 131073 {
		goto d
	}
	Fn390(m, b+544)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[19]))))
	v = J * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	if uint32(aW) <= uint32(l) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))) = l + K
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	aY = 37
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(l)>>4)))) = uint8(aY)
	d = l
g:
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a0+d))) = l1
	n = d + 32
	L = 0
h:
	N = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = a1 + n
	*(*uint8)(unsafe.Add(a, uint32(O+-16))) = uint8(N)
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(O+-24))) = aw
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	P = a2 + n
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(P+-8))) = aw
	Q = L + 2
	if 2 != Q {
		n = n + 32
		L = Q
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a3+d)+4)) = 2
	o = h + d
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = dG
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto b
	}
	a4 = 0
	R = *(*int32)(unsafe.Add(a, _consts[38]))
	if R == a4 {
		goto b
	}
	if uint32(d) < uint32(R) {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[40]))
	S = int32(uint32(d) >> 5)
	T = a5 + S&134217472 + S&224
	cd = *(*int64)(unsafe.Add(a, uint32(T)))
	ce = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if cd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ce^-1) == 0 {
		goto b
	}
i:
	a6 = *(*int32)(unsafe.Add(a, _consts[39]))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(d)>>9)))) = uint8(a7)
b:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	Fn1867(m, b+2592, b+400, 83192, 1218864)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = dH
	if base.I32_wrap_i64(ay) != 1 {
		goto j
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ci
k:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	dI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(dI, float64(1))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	if base.I32_wrap_i64(az) == 0 {
		goto l
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	Fn529(m, b+496, b+368, 83192, b+352, 1218936, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l7)))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if aA != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto e
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cr
	Fn1867(m, b+528, b+272, 82296, 1219008)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if bc != 1 {
		goto m
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ct
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(dJ, float64(1))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	if base.I32_wrap_i64(aB) == 0 {
		goto o
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cA
	Fn529(m, b+2592, b+240, 82296, b+224, 1219080, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
p:
	aQ = *(*float64)(unsafe.Add(a, uint32(l14)))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(l14)+8)))
	if aD != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto r
	}
q:
	cM = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	Fn1867(m, b+2592, b+208, 83048, 1219296)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cO
	if base.I32_wrap_i64(aE) != 1 {
		goto s
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cQ
t:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	dL = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(dL, float64(1))
	cT = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cT
	aF = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	if base.I32_wrap_i64(aF) == 0 {
		goto u
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	Fn529(m, b+2592, b+176, 83048, b+160, 1219368, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
r:
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	Fn1867(m, b+2592, b+144, 83048, 1219440)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = dM
	if base.I32_wrap_i64(aG) != 1 {
		goto v
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	dN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(dN, float64(1))
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c4
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	if base.I32_wrap_i64(aH) == 0 {
		goto x
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c8
	Fn529(m, b+2592, b+112, 83048, b+96, 1219512, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dO = *(*float64)(unsafe.Add(a, uint32(l4)))
	bp = 0
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	V = Fn1738(m, bp, 6)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	W = V + bq
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(W))) = U + 251
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	aR = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aR
	br = 0
	X = Fn1738(m, br, 6)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = X + bs
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y))) = U + 252
	Z = b + 480
	bt = 2
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[19]))))
	w = aa * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	if uint32(bu) <= uint32(p) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20]))) = p + ab
	bv = *(*int32)(unsafe.Add(a, _consts[22]))
	bw = 7
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(p)>>4)))) = uint8(bw)
	q = p
z:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(q)
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bz + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bt)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ac = q + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto A
	}
	ae = ad
B:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	aS = *(*float64)(unsafe.Add(a, uint32(b)+480))
	i = h + base.I32_trunc_sat_f64_u(aS)
	bA = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(bA)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aR
	bB = 2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bB)
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if af != 0 {
		goto C
	}
	bC = 0
	bD = m.G0
	f = bD - 32
	m.G0 = f
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[42])))
	x = Fn1828(m, j, j)
	a = m.M
	ag = j << 3
	if ag == bC {
		goto D
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bF, y+98120, ag)
D:
	if j < 1 {
		goto E
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 98120
	A = bG
	B = bH
F:
	aI = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if aI&-8796093022208 != -1618481116086272 {
		ah = B
		goto G
	}
	bI = Fn1837(m, base.I32_wrap_i64(aI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bI)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aJ
	dg = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dg
	Fn1834(m, x, A, f)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = bJ
G:
	ai = A + 1
	if j != ai {
		z = z + 8
		A = ai
		B = ah
		goto F
	}
E:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(x)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	dh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	Fn721(m, b+2592, b+80, 1060680, b+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
H:
	dP = *(*float64)(unsafe.Add(a, uint32(l3)))
	dQ = *(*float64)(unsafe.Add(a, uint32(l15)))
	dR = *(*float64)(unsafe.Add(a, uint32(l13)))
	dS = *(*float64)(unsafe.Add(a, uint32(l12)))
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	dT = *(*float64)(unsafe.Add(a, uint32(l11)))
	dq = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	dU = *(*float64)(unsafe.Add(a, uint32(l10)))
	dr = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dV = *(*float64)(unsafe.Add(a, uint32(l9)))
	dW = *(*float64)(unsafe.Add(a, uint32(l8)))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aj = b + 464
	bL = 16
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[19]))))
	C = ak * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	if uint32(bM) <= uint32(s) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = s + al
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(s)>>4)))) = uint8(bO)
	t = s
J:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(t)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	u = bR + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	am = t + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto K
	}
	ao = an
L:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao
	dX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	c = h + base.I32_trunc_sat_f64_u(dX)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(df)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = dO
	dY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = dY
	dt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(dt)
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dZ
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aS
	du = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(du)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aP
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ds)
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aL
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = dW
	bS = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(bS)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = dV
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(dr)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dU
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(dq)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = dT
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(do)
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = dS
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = dR
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = aQ
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = dQ
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = dP
	bT = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bT)
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if ap != 0 {
		goto M
	}
	bU = 0
	bV = m.G0
	g = bV - 32
	m.G0 = g
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[45])))
	D = Fn1828(m, k, k)
	a = m.M
	aq = k << 3
	if aq == bU {
		goto N
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bX, E+98160, aq)
N:
	if k < 1 {
		goto O
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	F = 98160
	G = bY
	H = bZ
P:
	aM = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aM&-8796093022208 != -1618481116086272 {
		ar = H
		goto Q
	}
	b0 = Fn1837(m, base.I32_wrap_i64(aM))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(b0)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aN
	dv = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = dv
	Fn1834(m, D, G, g)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = b1
Q:
	as = G + 1
	if k != as {
		F = F + 8
		G = as
		H = ar
		goto P
	}
O:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(D)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	dw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	Fn721(m, b+2592, b+48, 1060752, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
R:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	I = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(I)
	d0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = d0
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto c
	}
	b3 = 0
	at = *(*int32)(unsafe.Add(a, _consts[38]))
	if at == b3 {
		goto c
	}
	if uint32(d) < uint32(at) {
		goto S
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[40]))
	au = int32(uint32(d) >> 5)
	av = b4 + au&134217472 + au&224
	dA = *(*int64)(unsafe.Add(a, uint32(av)))
	dB = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if dA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dB^-1) == 0 {
		goto c
	}
S:
	b5 = *(*int32)(unsafe.Add(a, _consts[39]))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(d)>>9)))) = uint8(b6)
c:
	dC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dF
	Fn1179(m, b+2592, b+16, b)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		m.G0 = b + 2608
		return
	}
a:
	return
f:
	aZ = Fn1760(m, K, 37)
	a = m.M
	d = aZ
	goto g
j:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	Fn477(m, b+448, b+384)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto k
x:
	Fn1758(m, 42, 67216)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1758(m, 42, 67216)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1758(m, 42, 67216)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1758(m, 42, 67216)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1758(m, 42, 67216)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	Fn1867(m, b+528, b+336, 83048, 1219152)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if bg != 1 {
		goto U
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cE
V:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	dK = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(dK, float64(1))
	cH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	if base.I32_wrap_i64(aC) == 0 {
		goto T
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cL
	Fn529(m, b+2592, b+304, 83048, b+288, 1219224, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto p
m:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	Fn477(m, b+2592, b+256)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
U:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	Fn477(m, b+2592, b+320)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto V
s:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cS
	Fn477(m, b+2592, b+192)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto t
v:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	Fn477(m, b+448, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto w
y:
	bx = Fn1760(m, ab, 7)
	a = m.M
	q = bx
	goto z
A:
	ae = ac
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(af)
	goto H
I:
	bP = Fn1760(m, al, 7)
	a = m.M
	t = bP
	goto J
K:
	ao = am
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ap)
	goto R
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, au, b, I, l, n, t, u, v, J, av, aw, ax, ay, i, o int32
	var p, q, az, w, x, aA, aB, K, L, aC, aD, N, y, z, k, O int32
	var aE, aF, P, aG, Q, aH, R, S, c, d, e, f, g, T, aI, aJ int32
	var aK, aL, A, aM, aN, aO, r, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, B, C, D, a6, U, V, E, W int32
	var X, a7, F, a8, a9, ba, bb, bc, bd int32
	var h, Y, be, bf, bg, Z, bh, aa, ab, ac, ad, ae, bi, bj, bk, bl int64
	var af, ag, ah, bm, bn, ai, bo, bp, G, s, bq, br, bs, bt, aj, ak int64
	var al, bu, bv, bw, bx, by, bz, am, bA, bB, bC, bD, an, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, ao, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var ap, bW, bX int64
	var bY, bZ, b0, b1, aq, ar, as, at, H, b2, b3, b4, b5 float64
	_, _, _, _, _ = aD, aE, aQ, aS, aU
	j = 0
	au = m.G0
	b = au - 2736
	m.G0 = b
	I = -1
	l = j
	n = j
	t = j
	u = j
	v = j
	J = j
l:
	if I == 1 {
		c = l
		d = n
		e = t
		f = u
		g = v
		T = J
		goto g
	}
	if 33030144 <= uint32(b+656) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+656)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = v
	Fn390(m, b+656)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ax
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	i = ay + l1
	bY = *(*float64)(unsafe.Add(a, uint32(i)+88))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = l
	o = b + 632
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	p = i + 96
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	q = i + 88
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	Fn1867(m, b+608, b+304, 67504, 1078176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(i)+112)))
	bZ = *(*float64)(unsafe.Add(a, uint32(i)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	w = i + 112
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = w
	x = i + 104
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	Fn1867(m, b+488, b+288, 70760, 1078248)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	K = *(*int32)(unsafe.Add(a, _consts[27]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = L
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[28]))
	if K < aC {
		Q = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	aD = 0
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	if N <= y {
		O = y
		goto m
	}
	z = y
n:
	if z != 0 {
		goto o
	}
	k = 8
p:
	if k < N {
		z = k
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = k
	O = k
m:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[29]))
	P = Fn386(m, aF, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = P
	if P != 0 {
		goto q
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 2736
	return
r:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto c
s:
	if ao == 0 {
		goto t
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto c
a:
	a6 = int32(m.ExcTag)
	bT = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a6 == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	if T != 0 {
		goto w
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	b0 = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b0
	if ac != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn1758(m, 42, 67216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
i:
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	R = aH + Q*164 + -164
	S = b + 324
	if S == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	c = x
	d = w
	e = o
	f = p
	g = q
	T = 0
	goto g
q:
	aG = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = aG
	goto i
o:
	k = z << 1
	goto p
y:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = al
	b2 = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b2
	if al != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn1758(m, 42, 67216)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
e:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = aV + -1
	goto d
w:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = aT + -1
	aj = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = 1
	goto d
x:
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	Fn529(m, b+472, b+272, 67504, b+256, 1078320, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	b1 = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = b1
	if af != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn1758(m, 42, 67216)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
A:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	ah = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	Fn529(m, b+440, b+240, 70760, b+224, 1078392, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ai+-1) {
		goto B
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto e
	}
C:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1170(m, b+408, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = aR + -1
	bs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = 2
	goto d
B:
	if ai == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	A = b + 208
	G = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if G != 1 {
		goto D
	}
	as = *(*float64)(unsafe.Add(a, uint32(A)))
	at = float64(0)
	r = base.F64_gt(as, at) | base.F64_lt(as, at)
f:
	if r == 0 {
		goto e
	}
	goto C
D:
	H = *(*float64)(unsafe.Add(a, uint32(A)))
	if G&-129 == 67 {
		aM = 0
		aN = *(*int32)(unsafe.Add(a, _consts[1]))
		aO = *(*int32)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(H))))
		r = base.B2i32(aO != aM)
		goto f
	}
	if G == 4 {
		r = base.F64_ne(H, float64(0))
		goto f
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn529(m, b+360, b+160, 67504, b+144, 1078464, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = am
	b3 = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = b3
	if am != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn1758(m, 42, 67216)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	Fn529(m, b+344, b+128, 70760, b+112, 1078536, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	b4 = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	Fn1867(m, b+520, b+96, 70752, 1078608)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	Fn1867(m, b+504, b+80, 70600, 1078680)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	Fn1170(m, b+328, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	if a3 != 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	Fn1756(m, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if a5 != 2 {
		goto s
	}
	if ao == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	B = b + 32
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto j
	}
	if C&2147483519 == 67 {
		goto j
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b5) != 0) != 0 {
		D = B
		goto G
	}
j:
	D = b + 16
G:
	bR = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto c
u:
	U = int32(bT)
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	E = *(*int32)(unsafe.Add(a, uint32(U)))
	W = b + 324
	X = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if X == 0 {
		goto k
	}
	if W == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a7 == W {
		goto H
	}
	F = 0
I:
	if F != 0 {
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+2732))
		a9 = *(*int32)(unsafe.Add(a, uint32(b)+2728))
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2724))
		bb = *(*int32)(unsafe.Add(a, uint32(b)+2720))
		bc = *(*int32)(unsafe.Add(a, uint32(b)+2716))
		I = F
		l = bb
		n = bc
		t = ba
		u = a9
		v = a8
		J = V
		goto l
	}
	Fn22(m, E, V)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	F = X
	goto I
t:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto c
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bZ, b, b0, b1, az, q, b2, b3, c, aA, Y, b4, b5, b6, aB, aC int32
	var aD, aE, Z, b7, aa, ab, b8, b9, ca, cb, cc, cd, x, ce, cf, aF int32
	var ac, cg, aG, ch, aH, aI, aJ, aK, ad, ci, ae, af, cj, ck, cl, cm int32
	var cn, co, y, cp, cq, aL, aM, aN, aO, ag, cr, ah, ai, cs, ct, cu int32
	var cv, cw, cx, z, aj, cy, cz, cA, J, cB, cC, aP, aQ, aR, aS, ak int32
	var cD, al, am, cE, cF, cG, cH, cI, cJ, A, aT, aU, aV, aW, an, K int32
	var cK, cL, cM, B, L, aX, cN, aY, cO, ao, aZ, a0, cP, cQ, a1, cR int32
	var cS, cT, a2, ap, a3, cU, C, r, cV, f, a4, a5, cW, N, a6, a7 int32
	var a8, aq, cX, ar, as, cY, cZ, c0, c1, c2, c3, D, c4, c5, a9, E int32
	var s, c6, g, ba, bb, c7, O, c8, c9, bc, F, t, da, h, bd, be int32
	var db, P, dc, G, u, dd, i, bf, bg, de, Q, df, dg, bh, dh, H int32
	var v, di, j, bi, bj, dj, R, dk, I, w, dl, k, bk, bl, dm, S int32
	var dn, do, dp, bm, at, dq, dr, bn, ds, bo, dt, du, bp int32
	var T, o, bq, dv, dw, br, p, bs, bt, dx, dy, dz, dA, d, dB, bu int64
	var dC, dD, bv, dE, dF, bw, bx, dG, dH, au, dI, dJ, by, dK, dL, bz int64
	var bA, bB, bC, bD, U, bE, l, bF, dM, dN, dO, V, dP, dQ, bG, dR int64
	var dS, dT, dU, dV, dW, dX, bH, bI, bJ, bK, dY, dZ, bL, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, bM, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, av, W, ej, bN, ek, el, em, en, eo, ep, eq, er, es, X, et int64
	var eu, bO, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, bP, eG, eH int64
	var eI, eJ, eK, eL, eM, bQ, eN, eO, eP, eQ, eR, bR int64
	var eS, eT, eU, n, eV, eW, eX, eY, eZ, e0, e1, e2, bS, bT, bU, bV float64
	var aw, ax, e3, e4, e, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff float64
	var fg, fh, fi, fj, fk, fl, ay, fm, fn, fo, fp, fq, fr, fs, ft, fu float64
	var fv, fw, fx, fy, bW, bX, bY, fz float64
	bZ = m.G0
	b = bZ - 4800
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b0-(b+704)) < 131073 {
		goto s
	}
	Fn390(m, b+704)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
s:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = T
	o = 195
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	az = base.I32_wrap_i64(bq)
	switch az {
	case 0:
		goto H
	case 1:
		n = float64(2784)
		d = o
		goto b
	case 2:
		goto I
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 33:
		goto M
	case 67:
		goto t
	default:
	}
	if az == 195 {
		goto t
	}
J:
	n = float64(7664)
	d = o
b:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	dB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dB
	aC = b + 496
	aD = 240
	aE = 6
	bu = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if bu&-129 == 67 {
		goto N
	}
	x = 0
d:
	if x == 0 {
		goto O
	}
	eW = *(*float64)(unsafe.Add(a, uint32(l1)))
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+2752) {
		goto u
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ce-(b+2752)) < 131073 {
		goto u
	}
	Fn390(m, b+2752)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
u:
	aF = 4
	ac = base.I32_trunc_sat_f64_u(eW) << (uint(aF) % 32)
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = cg + base.I32_trunc_sat_f64_u(eX)
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46]))) = ch
	if bq&4294967295 == 195 {
		goto P
	}
	aH = 5
Q:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47]))) = aH
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[48]))) = base.F64_convert_i32_u(aG + 4)
c:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	m.G0 = b + 4800
	return
a:
	return
t:
	n = float64(240)
	d = o
	goto b
M:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dw
	q = b + 2752
	b2 = 0
	b3 = m.G0
	c = b3 - 48
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	eS = *(*float64)(unsafe.Add(a, uint32(b+512)))
	Y = aA + base.I32_trunc_sat_f64_u(eS)
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b4 == b2 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if b5 != 0 {
		goto S
	}
R:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = br
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = br
e:
	bt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt
	dx = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dx
	aB = base.I32_wrap_i64(bt)
	if aB == 33 {
		goto T
	}
	if aB != 6 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
v:
	m.G0 = c + 48
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	eU = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	n = eU
	d = dA
	goto b
K:
	n = float64(63952)
	d = o
	goto b
L:
	n = float64(63936)
	d = o
	goto b
H:
	n = float64(2584)
	d = o
	goto b
I:
	n = float64(63920)
	d = o
	goto b
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aA+b6)))
	if p == 0 {
		bs = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bs
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bs
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn1739(m, c+32, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
U:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto v
T:
	dy = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dz
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	eT = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eT))
	goto v
O:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dD
	aI = b + 480
	aJ = 2784
	aK = 6
	bv = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if bv&-129 == 67 {
		goto V
	}
	y = 0
f:
	if y == 0 {
		goto W
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+2752) {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cp-(b+2752)) < 131073 {
		goto w
	}
	Fn390(m, b+2752)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
w:
	aL = base.I32_trunc_sat_f64_u(eZ) << 4
	*(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[47]))) = 3
	*(*float64)(unsafe.Add(a, uint32(aL)+uint32(_consts[48]))) = e0
	goto c
N:
	eV = *(*float64)(unsafe.Add(a, uint32(aC)))
	Z = base.I32_trunc_sat_f64_u(eV)
	if aD == Z {
		x = 1
		goto d
	}
	b7 = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aa + Z
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b8 != aE {
		goto X
	}
	if bu == 195 {
		goto Y
	}
	b9 = Fn1848(m, aD, Z, aE)
	a = m.M
	x = b9
	goto d
X:
	x = b7
	goto d
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(aa+244)))
	cc = *(*int32)(unsafe.Add(a, uint32(ab+6)))
	cd = *(*int32)(unsafe.Add(a, uint32(aa+246)))
	x = base.B2i32(ca == cb) & base.B2i32(cc == cd)
	goto d
P:
	aH = aF
	goto Q
W:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dF
	aM = b + 464
	aN = 63920
	aO = 7
	bw = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if bw&-129 == 67 {
		goto Z
	}
	z = 0
g:
	if z == 0 {
		goto aa
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bx+-1) {
		goto ab
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto j
	}
	ax = float64(1)
x:
	if 33030144 <= uint32(b+2752) {
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cB-(b+2752)) < 131073 {
		goto y
	}
	Fn390(m, b+2752)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
y:
	aP = base.I32_trunc_sat_f64_u(e2) << 4
	*(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[47]))) = 2
	*(*float64)(unsafe.Add(a, uint32(aP)+uint32(_consts[48]))) = ax
	goto c
V:
	eY = *(*float64)(unsafe.Add(a, uint32(aI)))
	ad = base.I32_trunc_sat_f64_u(eY)
	if aJ == ad {
		y = 1
		goto f
	}
	ci = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = ae + ad
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if cj != aK {
		goto ac
	}
	if bv == 195 {
		goto ad
	}
	ck = Fn1848(m, aJ, ad, aK)
	a = m.M
	y = ck
	goto f
ac:
	y = ci
	goto f
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(af+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(ae+2788)))
	cn = *(*int32)(unsafe.Add(a, uint32(af+6)))
	co = *(*int32)(unsafe.Add(a, uint32(ae+2790)))
	y = base.B2i32(cl == cm) & base.B2i32(cn == co)
	goto f
aa:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dJ
	aQ = b + 432
	aR = 63968
	aS = 6
	by = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if by&-129 == 67 {
		goto ae
	}
	A = 0
h:
	if A == 0 {
		goto af
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	aV = 72
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[19]))))
	an = aU * 12
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	cK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	if uint32(cK) <= uint32(K) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20]))) = K + aW
	cL = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(K)>>4)))) = uint8(aV)
	B = K
ah:
	L = aT + B
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	aX = b + 416
	e = *(*float64)(unsafe.Add(a, uint32(aX)))
	bz = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto k
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ai
	}
	bB = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bB) {
		goto aj
	}
	bC = bB
ak:
	U = bC
z:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = cQ + B
	*(*int32)(unsafe.Add(a, uint32(a1))) = 1
	if U == 0 {
		goto al
	}
	bE = U
am:
	*(*int64)(unsafe.Add(a, uint32(a1+cP)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(B)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	dO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn579(m, b+2752, b+400, b+384, b+368, b+352)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if 33030144 <= uint32(b+2752) {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cS-(b+2752)) < 131073 {
		goto A
	}
	Fn390(m, b+2752)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
A:
	a2 = 4
	ap = base.I32_trunc_sat_f64_u(e4) << (uint(a2) % 32)
	a3 = aT + base.I32_trunc_sat_f64_u(e5)
	cU = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[46]))) = cU
	*(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[48]))) = base.F64_convert_i32_u(a3 + a2)
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[47]))) = 11
	goto c
Z:
	e1 = *(*float64)(unsafe.Add(a, uint32(aM)))
	ag = base.I32_trunc_sat_f64_u(e1)
	if aN == ag {
		z = 1
		goto g
	}
	cr = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = ah + ag
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cs != aO {
		goto an
	}
	if bw == 195 {
		goto ao
	}
	ct = Fn1848(m, aN, ag, aO)
	a = m.M
	z = ct
	goto g
an:
	z = cr
	goto g
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	cw = *(*int32)(unsafe.Add(a, uint32(ai+7)))
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[50])))
	z = base.B2i32(cu == cv) & base.B2i32(cw == cx)
	goto g
j:
	ax = float64(0)
	goto x
ab:
	if bx == 0 {
		goto j
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dH
	aj = b + 448
	au = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if au != 1 {
		goto ap
	}
	bU = *(*float64)(unsafe.Add(a, uint32(aj)))
	bV = float64(0)
	J = base.F64_gt(bU, bV) | base.F64_lt(bU, bV)
l:
	if J == 0 {
		goto j
	}
	ax = float64(1)
	goto x
ap:
	aw = *(*float64)(unsafe.Add(a, uint32(aj)))
	if au&-129 == 67 {
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[1]))
		cA = *(*int32)(unsafe.Add(a, uint32(cz+base.I32_trunc_sat_f64_u(aw))))
		J = base.B2i32(cA != cy)
		goto l
	}
	if au == 4 {
		J = base.F64_ne(aw, float64(0))
		goto l
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aw) != 0)
	goto l
af:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	C = b + 336
	r = b + 320
	cV = m.G0
	f = cV - 32
	m.G0 = f
	bG = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if bG != 1 {
		goto aq
	}
	dR = *(*int64)(unsafe.Add(a, uint32(r)+8))
	e6 = *(*float64)(unsafe.Add(a, uint32(C)))
	e7 = *(*float64)(unsafe.Add(a, uint32(r)))
	N = base.B2i32(dR == 1) & base.F64_eq(e6, e7)
m:
	m.G0 = f + 32
	if N != 0 {
		goto ar
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dX
	a6 = b + 304
	a7 = 63952
	a8 = 6
	bH = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if bH&-129 == 67 {
		goto as
	}
	D = 0
i:
	if D == 0 {
		goto at
	}
ar:
	fb = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c4-(b+2752)) < 131073 {
		goto B
	}
	Fn390(m, b+2752)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
B:
	a9 = base.I32_trunc_sat_f64_u(fb) << 4
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[47]))) = bI
	*(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[48]))) = bI
	goto c
ae:
	e3 = *(*float64)(unsafe.Add(a, uint32(aQ)))
	ak = base.I32_trunc_sat_f64_u(e3)
	if aR == ak {
		A = 1
		goto h
	}
	cD = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = al + ak
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if cE != aS {
		goto au
	}
	if by == 195 {
		goto av
	}
	cF = Fn1848(m, aR, ak, aS)
	a = m.M
	A = cF
	goto h
au:
	A = cD
	goto h
av:
	cG = *(*int32)(unsafe.Add(a, uint32(am+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[51])))
	cI = *(*int32)(unsafe.Add(a, uint32(am+6)))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[52])))
	A = base.B2i32(cG == cH) & base.B2i32(cI == cJ)
	goto h
ag:
	cM = Fn1760(m, aW, aV)
	a = m.M
	B = cM
	goto ah
k:
	U = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto z
ai:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto k
	}
aw:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ax:
	U = base.I64_extend_i32_u(a0) | -2212217395085312
	goto z
aj:
	bC = 9221120237041090560
	goto ak
C:
	cN = 0
	aY = Fn1738(m, cN, 4)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = aY + cO
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(e, float64(0))
	if uint64(bD) < 4294967296 {
		goto ay
	}
	aZ = 2
az:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aZ
	a0 = aY
	goto ax
ay:
	aZ = 1
	goto az
al:
	bE = -2243003720663040
	goto am
at:
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	E = b + 288
	s = b + 272
	c6 = m.G0
	g = c6 - 32
	m.G0 = g
	bL = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if bL != 1 {
		goto aA
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	fc = *(*float64)(unsafe.Add(a, uint32(E)))
	fd = *(*float64)(unsafe.Add(a, uint32(s)))
	O = base.B2i32(d0 == 1) & base.F64_eq(fc, fd)
n:
	m.G0 = g + 32
	if O == 0 {
		goto aB
	}
	fg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c8-(b+2752)) < 131073 {
		goto D
	}
	Fn390(m, b+2752)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
D:
	bc = base.I32_trunc_sat_f64_u(fg) << 4
	*(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[47]))) = 1
	*(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[48]))) = 0
	goto c
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = base.I32_wrap_i64(bG)
	if a5&-129 != 67 {
		goto aC
	}
	if a4&-129 == 67 {
		dS = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dS
		dT = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f))) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dV
		cW = Fn1850(m, f+16, f)
		a = m.M
		N = cW
		goto m
	}
aC:
	if a5 != a4 {
		N = 0
		goto m
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(C)))
	e9 = *(*float64)(unsafe.Add(a, uint32(r)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(e8) == base.I32_trunc_sat_f64_u(e9))
	goto m
as:
	fa = *(*float64)(unsafe.Add(a, uint32(a6)))
	aq = base.I32_trunc_sat_f64_u(fa)
	if a7 == aq {
		D = 1
		goto i
	}
	cX = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	as = ar + aq
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	if cY != a8 {
		goto aD
	}
	if bH == 195 {
		goto aE
	}
	cZ = Fn1848(m, a7, aq, a8)
	a = m.M
	D = cZ
	goto i
aD:
	D = cX
	goto i
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[53])))
	c2 = *(*int32)(unsafe.Add(a, uint32(as+6)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	D = base.B2i32(c0 == c1) & base.B2i32(c2 == c3)
	goto i
aB:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d8
	F = b + 256
	t = b + 240
	da = m.G0
	h = da - 32
	m.G0 = h
	bM = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if bM != 1 {
		goto aF
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	fh = *(*float64)(unsafe.Add(a, uint32(F)))
	fi = *(*float64)(unsafe.Add(a, uint32(t)))
	P = base.B2i32(d9 == 1) & base.F64_eq(fh, fi)
o:
	m.G0 = h + 32
	if P == 0 {
		goto aG
	}
	ay = float64(0)
	av = 1
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	ej = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ej
	G = b + 192
	u = b + 176
	dd = m.G0
	i = dd - 32
	m.G0 = i
	bN = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if bN != 1 {
		goto aI
	}
	ek = *(*int64)(unsafe.Add(a, uint32(u)+8))
	fm = *(*float64)(unsafe.Add(a, uint32(G)))
	fn = *(*float64)(unsafe.Add(a, uint32(u)))
	Q = base.B2i32(ek == 1) & base.F64_eq(fm, fn)
p:
	m.G0 = i + 32
	if Q != 0 {
		goto aJ
	}
	fq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(df-(b+2752)) < 131073 {
		goto E
	}
	Fn390(m, b+2752)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
E:
	bh = base.I32_trunc_sat_f64_u(fq) << 4
	*(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[47]))) = 6
	*(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[48]))) = ay
	goto c
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = base.I32_wrap_i64(bL)
	if bb&-129 != 67 {
		goto aK
	}
	if ba&-129 == 67 {
		d1 = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = d1
		d2 = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g))) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = d4
		c7 = Fn1850(m, g+16, g)
		a = m.M
		O = c7
		goto n
	}
aK:
	if bb != ba {
		O = 0
		goto n
	}
	fe = *(*float64)(unsafe.Add(a, uint32(E)))
	ff = *(*float64)(unsafe.Add(a, uint32(s)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(fe) == base.I32_trunc_sat_f64_u(ff))
	goto n
aG:
	ee = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eh
	Fn1157(m, b+2752, b+224, b+208)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ay = fl
	av = ei
	goto aH
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = base.I32_wrap_i64(bM)
	if be&-129 != 67 {
		goto aL
	}
	if bd&-129 == 67 {
		ea = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ec
		ed = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ed
		db = Fn1850(m, h+16, h)
		a = m.M
		P = db
		goto o
	}
aL:
	if be != bd {
		P = 0
		goto o
	}
	fj = *(*float64)(unsafe.Add(a, uint32(F)))
	fk = *(*float64)(unsafe.Add(a, uint32(t)))
	P = base.B2i32(base.I32_trunc_sat_f64_u(fj) == base.I32_trunc_sat_f64_u(fk))
	goto o
aJ:
	ep = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = es
	Fn1157(m, b+656, b+160, b+144)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	et = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eu
	H = b + 128
	v = b + 112
	di = m.G0
	j = di - 32
	m.G0 = j
	bO = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if bO != 1 {
		goto aM
	}
	ev = *(*int64)(unsafe.Add(a, uint32(v)+8))
	fr = *(*float64)(unsafe.Add(a, uint32(H)))
	fs = *(*float64)(unsafe.Add(a, uint32(v)))
	R = base.B2i32(ev == 1) & base.F64_eq(fr, fs)
q:
	m.G0 = j + 32
	if R != 0 {
		goto aN
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eB
	Fn393(m, b+528, b+96)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	I = b + 80
	w = b + 64
	dl = m.G0
	k = dl - 32
	m.G0 = k
	bP = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if bP != 1 {
		goto aO
	}
	eG = *(*int64)(unsafe.Add(a, uint32(w)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(I)))
	fw = *(*float64)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(eG == 1) & base.F64_eq(fv, fw)
r:
	m.G0 = k + 32
	if S != 0 {
		goto aP
	}
aN:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	dn = Fn1886(m, b+48)
	a = m.M
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bQ
	bW = base.F64_convert_i32_u(dn)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bW
	eN = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	Fn1164(m, b+2752, b+32, b+16, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bY = bW
aQ:
	fz = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dt-(b+2752)) < 131073 {
		goto F
	}
	Fn390(m, b+2752)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
F:
	bp = base.I32_trunc_sat_f64_u(fz) << 4
	*(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[47]))) = 8
	*(*float64)(unsafe.Add(a, uint32(bp)+uint32(_consts[48]))) = bY
	goto c
aI:
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bg = base.I32_wrap_i64(bN)
	if bg&-129 != 67 {
		goto aR
	}
	if bf&-129 == 67 {
		el = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = el
		em = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = em
		en = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i))) = en
		eo = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = eo
		de = Fn1850(m, i+16, i)
		a = m.M
		Q = de
		goto p
	}
aR:
	if bg != bf {
		Q = 0
		goto p
	}
	fo = *(*float64)(unsafe.Add(a, uint32(G)))
	fp = *(*float64)(unsafe.Add(a, uint32(u)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(fo) == base.I32_trunc_sat_f64_u(fp))
	goto p
aP:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+656))
	dp = *(*int32)(unsafe.Add(a, _consts[61]))
	bm = dp + base.I32_trunc_sat_f64_u(bX)<<2
	at = *(*int32)(unsafe.Add(a, uint32(bm)))
	if at < 1 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, _consts[62]))
	if at == dq {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, _consts[63]))
	bn = dr + at<<2
	ds = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ds + bo
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
G:
	bY = bX
	goto aQ
aM:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bj = base.I32_wrap_i64(bO)
	if bj&-129 != 67 {
		goto aS
	}
	if bi&-129 == 67 {
		ew = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j))) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ez
		dj = Fn1850(m, j+16, j)
		a = m.M
		R = dj
		goto q
	}
aS:
	if bj != bi {
		R = 0
		goto q
	}
	ft = *(*float64)(unsafe.Add(a, uint32(H)))
	fu = *(*float64)(unsafe.Add(a, uint32(v)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(ft) == base.I32_trunc_sat_f64_u(fu))
	goto q
aO:
	bk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bl = base.I32_wrap_i64(bP)
	if bl&-129 != 67 {
		goto aT
	}
	if bk&-129 == 67 {
		eH = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = eH
		eI = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = eI
		eJ = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(k))) = eJ
		eK = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = eK
		dm = Fn1850(m, k+16, k)
		a = m.M
		S = dm
		goto r
	}
aT:
	if bl != bk {
		S = 0
		goto r
	}
	fx = *(*float64)(unsafe.Add(a, uint32(I)))
	fy = *(*float64)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(fx) == base.I32_trunc_sat_f64_u(fy))
	goto r
}
func Fn420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aM, b, aN, aO, S, aP, aQ, z, aR, aS, aT, q, aU, aV, aW, aX int32
	var aY, T, aZ, a0, U, a1, V, W, A, r, a2, a3, a4, a5, s, a6 int32
	var a7, t, X, Y, Z, a8, a9, e, ba, n, u, aa, B, bb, bc, bd int32
	var C, D, E, be, bf, ab, ac, v, w, ad, ae, F, af, o, ag, G int32
	var bg, bh, ah, bi, bj, ai, g, bk, bl, bm, aj, bn, bo, bp, bq, br int32
	var bs, bt, ak, al, bu, bv, bw, am, l, bx, by, c, an, H, bz, bA int32
	var bB, ao, ap, aq, ar, I, bC, J, K, bD, bE, p, bF, bG int32
	var d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, as, bR, bS, L, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, at, au, b5, h, b6 int64
	var N, av, b7, b8, i, aw, b9, ca, cb, cc, cd, ce, j, cf, O, ax int64
	var cg, ch, P, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ay, k, az, aA, cV, cW int64
	var cX, cY, cZ, aB, c0, c1, c2, c3, aC, x, c4, c5, c6, c7, c8, y int64
	var c9, da, db, dc, dd, de, df, dg int64
	var aD, aE, aF, aG, Q, dh, aH, di, dj, aI, dk, f, dl, dm, aJ, dn float64
	var R, do, dp, dq, dr, aK, aL float64
	_, _ = bu, bv
	aM = m.G0
	b = aM - 4944
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+832)) < 131073 {
		goto j
	}
	Fn390(m, b+832)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
	d = 0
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
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S != 5 {
		goto t
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	Fn808(m, b+2896, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4944
	return
a:
	return
t:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	Fn404(m, b+2896, b+624, b+608)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(as+-1) {
		goto u
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto k
	}
l:
	U = b + 800
	a1 = 2
	V = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[19]))))
	A = V * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	if uint32(a2) <= uint32(r) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20]))) = r + W
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	a4 = 7
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(r)>>4)))) = uint8(a4)
	s = r
w:
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_convert_i32_u(s)
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	t = a7 + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(a1)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	X = s + 16
	Y = 2147483647
	if uint32(X) < uint32(Y) {
		goto x
	}
	Z = Y
y:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Z
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b4
	a8 = 0
	a9 = m.G0
	e = a9 - 32
	m.G0 = e
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[64])))
	u = Fn1828(m, n, n)
	a = m.M
	aa = n << 3
	if aa == a8 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*int32)(unsafe.Add(a, uint32(B+u)+4))
	base.MemoryCopy(m, B+bb, B+64056, aa)
z:
	if n < 1 {
		goto A
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	C = 64056
	D = bc
	E = bd
B:
	at = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if at&-8796093022208 != -1618481116086272 {
		ab = E
		goto C
	}
	be = Fn1837(m, base.I32_wrap_i64(at))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(be)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = b5
	Fn1834(m, u, D, e)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = bf
C:
	ac = D + 1
	if n != ac {
		C = C + 8
		D = ac
		E = ab
		goto B
	}
A:
	m.G0 = e + 32
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	aH = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aH
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = u + v
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad < 1 {
		goto D
	}
	di = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = base.I32_trunc_sat_f64_u(di)
	F = v + ae
	af = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	o = 0
	ag = ad
	G = v
E:
	if uint32(ag) <= uint32(o) {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bg) <= uint32(o) {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(G+bh)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	i = 1
	f = base.F64_reinterpret_i64(h)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	aw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	Fn616(m, b+2896, b+480, b+464)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_eq(dl, float64(0)) != 0 {
		goto n
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	if af != 72 {
		goto G
	}
	if i != 1 {
		goto g
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(f)
H:
	if 2147483646 < uint32(g) {
		goto p
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bk) <= uint32(g) {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bl) <= uint32(g) {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(v+bm+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	P = 1
	R = base.F64_reinterpret_i64(j)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = R
h:
	br = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if br != 1 {
		goto J
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	Fn794(m, b+2896, b+288, b+272, b+256)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
n:
	ak = o + 1
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak < al {
		o = ak
		ag = al
		G = G + 8
		goto E
	}
D:
	bu = 8
	cK = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	bv = 0
	cL = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
	cN = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cR
	Fn789(m, b+2896, b+240, b+224)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	do = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = do
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 33 {
		goto K
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cU
	l = b + 672
	bx = 0
	by = m.G0
	c = by - 48
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(b+208)))
	H = an + base.I32_trunc_sat_f64_u(dp)
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if bz == bx {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bA != 0 {
		goto M
	}
L:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ay
d:
	aA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	cV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cV
	ao = base.I32_wrap_i64(aA)
	if ao == 33 {
		goto N
	}
	if ao != 6 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
r:
	m.G0 = c + 48
	cY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	ap = b + 192
	aq = 63936
	ar = 8
	aB = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if aB&-129 == 67 {
		goto P
	}
	p = 0
e:
	aL = base.F64_convert_i32_s(p)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aL
	aC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c8
	Fn1166(m, b+736, b+176, b+160, b+144, b+128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dg
	Fn1696(m, b+2896, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
k:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	Fn808(m, b+2896, b+576, b+560, b+544)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if S&-129 != 67 {
		goto f
	}
	if 33030144 <= uint32(b+2896) {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+2896)) < 131073 {
		goto s
	}
	Fn390(m, b+2896)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
s:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	Fn789(m, b+2880, b+528, b+512)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[71]))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	T = aY + base.I32_trunc_sat_f64_u(dh)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	a0 = aZ | 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a0)
	goto f
u:
	if as == 0 {
		goto l
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	z = b + 592
	L = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if L != 1 {
		goto R
	}
	aF = *(*float64)(unsafe.Add(a, uint32(z)))
	aG = float64(0)
	q = base.F64_gt(aF, aG) | base.F64_lt(aF, aG)
i:
	if q == 0 {
		goto l
	}
	goto k
R:
	Q = *(*float64)(unsafe.Add(a, uint32(z)))
	if L&-129 == 67 {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[1]))
		aT = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(Q))))
		q = base.B2i32(aT != aR)
		goto i
	}
	if L == 4 {
		q = base.F64_ne(Q, float64(0))
		goto i
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto i
v:
	a5 = Fn1760(m, W, 7)
	a = m.M
	s = a5
	goto w
x:
	Z = X
	goto y
b:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aH
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b7
	Fn1040(m, b+2896, b+496, o)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	i = b8
	f = dk
	goto m
F:
	if h&4398046511104 == 0 {
		goto S
	}
	ah = b + 2896
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	N = b6
	aI = dj
T:
	if base.I32_wrap_i64(N) != 0 {
		i = N
		f = aI
		goto m
	}
	goto b
S:
	N = int64(uint64(h)>>43) & 255
	aI = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto T
g:
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	Fn1160(m, b+2896, b+416, b+400)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	goto h
G:
	if af&-129 != 67 {
		goto g
	}
	if i != 1 {
		goto g
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	Fn584(m, b+2896, b+448, b+432)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	goto h
o:
	if base.F64_gt(f, float64(0)) != 0 {
		goto U
	}
	ai = 0
V:
	g = ai
	goto H
U:
	ai = -1
	goto V
p:
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	Fn1160(m, b+720, b+384, b+368)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ae)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	Fn1040(m, b+2896, b+352, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	P = ch
	R = dn
	goto q
I:
	if j&4398046511104 == 0 {
		goto W
	}
	aj = b + 2896
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	O = cf
	aJ = dm
X:
	if base.I32_wrap_i64(O) != 0 {
		P = O
		R = aJ
		goto q
	}
	goto c
W:
	O = int64(uint64(j)>>43) & 255
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto X
J:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	Fn794(m, b+2896, b+336, b+320, b+304)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto n
K:
	if am == 6 {
		goto Y
	}
	aK = float64(0)
Z:
	aL = aK
	goto Q
M:
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(an+bB)))
	if k == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = az
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn1739(m, c+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
O:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto r
N:
	cW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cX
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	dq = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dq))
	goto r
P:
	dr = *(*float64)(unsafe.Add(a, uint32(ap)))
	I = base.I32_trunc_sat_f64_u(dr)
	if aq == I {
		p = 1
		goto e
	}
	bC = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = J + I
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if bD != ar {
		goto aa
	}
	if aB == 195 {
		goto ab
	}
	bE = Fn1848(m, aq, I, ar)
	a = m.M
	p = bE
	goto e
aa:
	p = bC
	goto e
ab:
	c0 = *(*int64)(unsafe.Add(a, uint32(K+4)))
	c1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	c2 = *(*int64)(unsafe.Add(a, uint32(K+4)))
	c3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	p = base.B2i32(c0 == c1) & base.B2i32(c2 == c3)
	goto e
Y:
	aK = float64(1)
	goto Z
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, ac, ad, n, ae, by, bz, bA, bB, bC, bD, C, af, ag, bE, bF int64
	var ah, ai, bG, bH, bI, bJ, aj, o, bK, ak, al, p, bL, bM, bN, bO int64
	var am, bP, bQ, D, bR, bS, an, ao, ap, bT, bU, bV, aq, ar, as, at int64
	var bW, au, av, aw, bX, ax, ay, bY, bZ, b0, b1, b2, b3, az, aA, b4 int64
	var b5, b6, b7, aB int64
	var b8, b, E, aC, c, b9, ca, cb, cc, cd, F, ce, cf, aD, cg, aE int32
	var aF, G, q, ch, ci, cj, ck, r, cl, cm, s, aG, aH, aI, d, cn int32
	var co, cp, aJ, cq, cr, cs, ct, cu, t, cv, cw, H, cx, cy, cz, u int32
	var cA, cB, I, aK, J, aL, aM, v, cC, aN, aO, K, L, cD, aP, N int32
	var aQ, aR, f, g, aS, w, aT, cE, aU, h, O, cF, aV, cG, aW, aX int32
	var cH, aY, x, cI, P, Q, y, aZ, a0, cJ, z, R, A, cK, a1, i int32
	var a2, a3, cL, a4, a5, cM, a6, S, cN, cO, a7, T, a8, a9, j, ba int32
	var cP, cQ, U, V, W, cR, bb, cS, k, cT, bc, bd, be, bf, B, cU int32
	var X, Y, cV, bg, bh, cW, bi, bj, cX, bk, bl, cY, bm, bn, bo, cZ int32
	var c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, bp, bq, br, bs, Z, bt, bu, bv, bw, aa float64
	var dc, bx, dd, l, e, de float64
	ab = 0
	b8 = m.G0
	b = b8 - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = base.I32_wrap_i64(ac)
	if E&-129 == 67 {
		goto e
	}
	if E < 6 {
		goto e
	}
	ad = ac & 4294967295
	c6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = base.I32_trunc_sat_f64_u(c6)
	if base.B2i32(ad == 7)&base.B2i32(aC == 0) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c7))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(b9)
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ae
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	ca = Fn1863(m, b+464, b+448)
	a = m.M
	switch ca {
	case 0, 2:
		goto s
	default:
	}
	Fn1758(m, 42, 43536)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1758(m, 42, 43632)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 704
	return
b:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn497(m, b+688, b+256)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(de, float64(0)) != 0 {
		goto t
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	aA = 4676206460256911360
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	Fn498(m, b+688, b+240, b+224, b+208, 14)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
f:
	Fn1758(m, 42, 38264)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1758(m, 42, 43592)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1758(m, 42, 43480)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cc = Fn647(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if ad != 7 {
		goto v
	}
	if cc == aC {
		goto u
	}
v:
	if E != 33 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4676206460256911360
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F&-129 == 67 {
		goto f
	}
	if F < 6 {
		goto f
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(c8) == 0) != 0 {
		goto f
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	Fn809(m, b+608, b+192, b+176)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if cf != 0 {
		goto l
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(c9) != 0 {
		goto l
	}
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = b + 640
	cg = 4
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[19]))))
	G = aE * 12
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	if uint32(ch) <= uint32(q) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20]))) = q + aF
	ci = *(*int32)(unsafe.Add(a, _consts[22]))
	cj = 7
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(q)>>4)))) = uint8(cj)
	r = q
y:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(r)
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	s = cm + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cg)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	aG = r + 16
	aH = 2147483647
	if uint32(aG) < uint32(aH) {
		goto z
	}
	aI = aH
A:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aI
	db = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d = c + base.I32_trunc_sat_f64_u(db)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bD)
	cn = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cn)
	co = 514
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(co)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = da
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = C
	cp = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cp)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if aJ != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = 4508066393358340
	af = 4697258809393938432
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	Fn721(m, b+688, b+80, 1049528, b+64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
C:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	ai = 4676206460256911360
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	Fn494(m, b+576, b+48, b+32, b+16)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aj+-1) {
		goto D
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto g
	}
	goto c
a:
	return
w:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	Fn797(m, b+688, b+432)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	dc = *(*float64)(unsafe.Add(a, uint32(b)+688))
	I = base.I32_trunc_sat_f64_u(dc)
	bx = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bx
	aK = 43464
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	aL = J + aK
	if J < 4 {
		K = 374761393
		L = aK
		goto E
	}
	aM = 374761393
	v = 43468
F:
	cC = *(*int32)(unsafe.Add(a, uint32(c+v)))
	aN = base.I32_rotl(cC*-1028477379+aM, int32(17)) * 668265263
	aO = v + 4
	if aO <= aL {
		aM = aN
		v = aO
		goto F
	}
	K = aN
	L = v + 0
E:
	if L == aL {
		N = K
		goto G
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+L)+4))
	aP = -1
	N = base.I32_rotl(cD&int32(int64(aP<<(uint(J<<3)%32))^int64(aP))*-1028477379+K, int32(17)) * 668265263
G:
	if I == 0 {
		goto b
	}
	aQ = (int32(uint32(N)>>15) ^ N) * -2048144777
	aR = (int32(uint32(aQ)>>13) ^ aQ) * -1028477379
	f = int32(uint32(aR)>>16) ^ aR
	g = c + I
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	switch aS {
	case 0:
		goto H
	case 1:
		goto b
	default:
	}
	bc = *(*int32)(unsafe.Add(a, _consts[82]))
	bd = aS * 24
	be = bc + bd
	bf = c + be
	B = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+6)))
	if 11 < uint32(B) {
		goto I
	}
	if B == 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	X = 0
	Y = c + cU + 8
J:
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cV == f {
		goto K
	}
	bg = X + 1
	if B != bg {
		X = bg
		Y = Y + 12
		goto J
	}
	goto b
l:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	al = 4676206460256911360
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = al
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn495(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(am+-1) {
		goto L
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto h
	}
	goto c
x:
	ck = Fn1760(m, aF, 7)
	a = m.M
	r = ck
	goto y
z:
	aI = aG
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aJ)
	goto C
g:
	Fn1758(m, 42, 43632)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if aj == 0 {
		goto g
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	bK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	if o != 1 {
		goto M
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)))
	bs = float64(0)
	t = base.F64_gt(br, bs) | base.F64_lt(br, bs)
i:
	if t != 0 {
		goto c
	}
	goto g
M:
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	if o&-129 == 67 {
		cs = 0
		ct = *(*int32)(unsafe.Add(a, _consts[1]))
		cu = *(*int32)(unsafe.Add(a, uint32(ct+base.I32_trunc_sat_f64_u(Z))))
		t = base.B2i32(cu != cs)
		goto i
	}
	if o == 4 {
		t = base.F64_ne(Z, float64(0))
		goto i
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto i
h:
	Fn1758(m, 42, 56672)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if am == 0 {
		goto h
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	H = b + 96
	D = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if D != 1 {
		goto N
	}
	bv = *(*float64)(unsafe.Add(a, uint32(H)))
	bw = float64(0)
	u = base.F64_gt(bv, bw) | base.F64_lt(bv, bw)
j:
	if u != 0 {
		goto c
	}
	goto h
N:
	aa = *(*float64)(unsafe.Add(a, uint32(H)))
	if D&-129 == 67 {
		cx = 0
		cy = *(*int32)(unsafe.Add(a, _consts[1]))
		cz = *(*int32)(unsafe.Add(a, uint32(cy+base.I32_trunc_sat_f64_u(aa))))
		u = base.B2i32(cz != cx)
		goto j
	}
	if D == 4 {
		u = base.F64_ne(aa, float64(0))
		goto j
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0)
	goto j
k:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = 4676206460256911360
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	Fn794(m, b+688, b+304, b+288, b+272)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto c
m:
	if bo == 0 {
		goto b
	}
	goto k
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto O
	}
	bm = 2147483647
P:
	if base.F64_ne(e, e) != 0 {
		goto Q
	}
	bn = bm
R:
	bo = bn
	goto m
H:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bx
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aT&8 != 0 {
		goto S
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = cE * 20
	if aU < 1 {
		goto b
	}
	h = w
T:
	O = c + h
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if cF != f {
		goto U
	}
	aV = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if aV == 43464 {
		k = h
		goto d
	}
	an = int64(*(*uint8)(unsafe.Add(a, uint32(O+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(aV)
	ao = 4676206460256911360
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bT
	cG = Fn1850(m, b+368, b+352)
	a = m.M
	if cG != 0 {
		k = h
		goto d
	}
U:
	aW = h + 20
	if aW < aU+w {
		h = aW
		goto T
	}
	goto b
d:
	if k == 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-cT), float64(20)), float64(1))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	bo = base.I32_trunc_sat_f64_s(e)
	goto m
S:
	if aT&32 == 0 {
		goto V
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	aX = b + 688
	cH = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*float64)(unsafe.Add(a, uint32(b+416)))
	x = aY + base.I32_trunc_sat_f64_u(dd)
	cI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = aY + cI
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+19)))
	y = Q & 31
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = int32(1) << (uint(Q) % 32)
	if a0 < 16 {
		z = cH
		goto o
	}
	if 15 < uint32(y) {
		goto W
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(y) % 32))
X:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto p
	}
	z = base.I32_trunc_sat_f64_s(l)
o:
	R = int32(int64(P) + int64(int32(20)<<(uint(Q)%32)))
	if z == 0 {
		goto Y
	}
	base.MemoryFill(m, R, int32(0), z)
Y:
	if aZ < 1 {
		goto Z
	}
	A = 0
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(P+A*20)))
	a1 = cK
ab:
	i = a1 & int32(int64(int32(2)<<(uint(y)%32))+int64(int32(-1)))
	if a0 < 32769 {
		goto ac
	}
	a2 = 2
	a3 = R + int32(uint32(i)>>(uint(a2)%32))*20 + i<<(uint(a2)%32)&12
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cL != 0 {
		goto q
	}
	a4 = A + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	S = a4
ad:
	if S != aZ {
		A = S
		goto aa
	}
Z:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(aX))) = aq
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = aq
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	cO = cN & 223
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(cO)
V:
	a7 = c + w
	T = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+19)))
	a8 = int32(int64(a7) + int64(int32(20)<<(uint(T)%32)))
	a9 = f
ae:
	j = a9 & int32(int64(int32(2)<<(uint(T)%32))+int64(int32(-1)))
	if int32(1)<<(uint(T)%32) < 32769 {
		goto af
	}
	ba = 2
	cP = *(*int32)(unsafe.Add(a, uint32(a8+int32(uint32(j)>>(uint(ba)%32))*20+j<<(uint(ba)%32)&12)))
	U = cP
ag:
	if U == 0 {
		goto b
	}
	V = w + -20 + U*20
	W = c + V
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	if cR != f {
		goto ah
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bb == 43464 {
		k = V
		goto d
	}
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bb)
	as = 4676206460256911360
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	cS = Fn1850(m, b+400, b+384)
	a = m.M
	if cS != 0 {
		k = V
		goto d
	}
ah:
	a9 = j + 1
	goto ae
p:
	cJ = Fn1747(m, l)
	a = m.M
	z = cJ
	goto o
W:
	l = base.F64_convert_i32_s(int32(10) << (uint(y) % 32))
	goto X
ai:
	a6 = A + 1
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(a6)
	S = a6
	goto ad
q:
	a1 = i + 1
	goto ab
ac:
	a5 = R + i>>3*20 + i<<1&14
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if cM == 0 {
		goto ai
	}
	goto q
af:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(a8+j>>3*20+j<<1&14))))
	U = cQ
	goto ag
r:
	cX = *(*int32)(unsafe.Add(a, uint32(c+bj+bd)+8))
	bk = c + cX + bi*12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 43464 {
		goto k
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(bk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bl)
	av = 4676206460256911360
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	cY = Fn1850(m, b+336, b+320)
	a = m.M
	if cY == 0 {
		goto b
	}
	goto k
K:
	bi = X + 1
	bj = bc
	goto r
I:
	bh = Fn942(m, be, B, f)
	a = m.M
	if bh == 0 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, _consts[82]))
	bi = bh
	bj = cW
	goto r
O:
	bm = -2147483648
	goto P
Q:
	bn = 0
	goto R
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c8, c, b, e, a9, ba, A, bb, bc, bd, ae, be, w, af, bf, bg int32
	var bh, bi, bj, ag, B, ah, bk, bl, bm, bn, ai, P, C, bo, bp, bq int32
	var aj, ak, br, bs, bt, bu, bv, al, Q, bw, bx, c9, by, R, am, da int32
	var bz, an, bA, bB, D, bC, bD, S, bE, d, db, dc, bF, dd, de, df int32
	var bG, dg, bH, dh, ao, bI, ap, bJ, bK, bL, di, bM, bN, T, aq, bO int32
	var dj, ar, dk, dl, dm, dn, do, bP, bQ, bR, bS, bT, bU, bV, k, r int32
	var h, as, at, bW, bX, bY, j, s, U, V, dp, t, x, dq, W, E int32
	var bZ, au, b0, dr, ds, b1, b2, av, b3, dt, aw, F, b4, ax, du, dv int32
	var dw, dx, dy, dz, dA, b5, b6, dB, l, X, b7, ay, az, dC, dD, dE int32
	var dF, dG, dH, b8, b9, ca, dI, dJ, f, dK, cb, dL, cc, cd, dM, ce int32
	var cf, cg, ch, ci, cj, y, dN, dO, G, Y, ck, cl, aA, dP, cm, dQ int32
	var cn, co, cp, cq, aB, H, u, Z, aC, I, aa, aD, aE, ab, cr, dR int32
	var dS, dT, dU, dV, cs, ct, dW, cu, dX, dY, cv, z, J, dZ, aF, cw int32
	var d0, cx, cy, d1, d2, cz, cA, cB, ac, aG, v, ad, cC, aH, aI, d3 int32
	var d4, d5, d6, d7, d8, cD, cE, cF, d9, ea, g, eb, cG, ec, cH, cI int32
	var ed, ee, ef, n, o, aJ, aK, aL, eg, eh, aM, aN, aO, ei, ej, aP int32
	var aQ, aR, ek, el, aS, aT, aU, em, en, aV, aW, aX, eo, ep, aY, aZ int32
	var a0, eq, er, a1, a2, a3, es, et, a4, a5, a6, eu, ev, ew, p, i int32
	var q, cJ, cK, cL, cM, ex, cN, cO, cP, cQ, ey, cR, cS, cT, cU, cV int32
	var cW, K, cX, cY int32
	var ez, eA, L, eB, eC, cZ, c0, eD, eE, eF, eG, N, c1, eH, eI, eJ int64
	var eK, a7, c2, c3, eL, eM, eN, eO, O, c4, eP, eQ, eR, eS, eT, eU int64
	var eV, c5, eW int64
	var eX, eY, eZ, a8, e0, e1, e2, c6, e3, e4, e5, c7, e6, e7, e8 float64
	_ = dm
	c8 = m.G0
	c = c8 - 128
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	e = b + l3
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a9 != 0 {
		d = a9
		goto C
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = eA
	ba = c + 96
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = A + l3
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if bc != 0 {
		bE = bc
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bd == 5 {
		S = 0
		goto q
	}
	eX = *(*float64)(unsafe.Add(a, uint32(ba)))
	ae = base.I32_trunc_sat_f64_u(eX)
	be = 2147483647
	if uint32(ae) < uint32(be) {
		goto E
	}
	w = be
F:
	af = *(*int32)(unsafe.Add(a, uint32(A+ae)))
	if bd != 67 {
		goto G
	}
	bf = 1
	bg = af << (uint(bf) % 32)
	if bf <= bg {
		goto H
	}
	D = 374761393
g:
	bC = (int32(uint32(D)>>15) ^ D) * -2048144777
	bD = (int32(uint32(bC)>>13) ^ bC) * -1028477379
	S = int32(uint32(bD)>>16) ^ bD
q:
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = S
	bE = S
D:
	d = bE
C:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch db + -6 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
b:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eV
	Fn717(m, l0, c+16, c, d, l3)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto r
	}
a:
	m.G0 = c + 128
	return
E:
	w = ae
	goto F
G:
	al = w + af
	if af < 4 {
		R = w
		am = 374761393
		goto K
	}
	Q = w
	bw = 374761393
L:
	bx = Q + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(A+4+Q)))
	by = base.I32_rotl(c9*-1028477379+bw, int32(17)) * 668265263
	if Q+8 <= al {
		Q = bx
		bw = by
		goto L
	}
	R = bx
	am = by
K:
	if al == R {
		an = am
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(A+R)+4))
	bz = -1
	an = base.I32_rotl(da&int32(int64(bz<<(uint((al-R)<<3)%32))^int64(bz))*-1028477379+am, int32(17)) * 668265263
M:
	bA = (int32(uint32(an)>>15) ^ an) * -2048144777
	bB = (int32(uint32(bA)>>13) ^ bA) * -1028477379
	S = int32(uint32(bB)>>16) ^ bB
	goto q
H:
	bh = w + bg
	bi = 0
	bj = bi
	ag = bi
	B = w + 2
	ah = 374761393
N:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(A+B+2))))
	bl = int32(int64(bk&255<<(uint(ag)%32)) | int64(bj))
	bm = ag + 8
	if bm != 32 {
		ai = bl
		P = bm
		C = ah
		goto O
	}
	bn = 0
	ai = bn
	P = bn
	C = base.I32_rotl(bl*-1028477379+ah, int32(17)) * 668265263
O:
	bo = int32(uint32(bk) >> 8)
	if bo == 0 {
		aj = ai
		ak = P
		goto P
	}
	bp = int32(int64(bo<<(uint(P)%32)) | int64(ai))
	bq = P + 8
	if bq == 32 {
		goto Q
	}
	aj = bp
	ak = bq
P:
	if bh <= B {
		goto R
	}
	bt = aj
	bu = ak
	bv = C
S:
	bj = bt
	ag = bu
	B = B + 2
	ah = bv
	goto N
R:
	if ak == 0 {
		D = C
		goto g
	}
	D = base.I32_rotl(aj*-1028477379+C, int32(17)) * 668265263
	goto g
Q:
	br = base.I32_rotl(bp*-1028477379+C, int32(17)) * 668265263
	bs = 0
	if B < bh {
		bt = bs
		bu = bs
		bv = br
		goto S
	}
	D = br
	goto g
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if cJ != base.I32_trunc_sat_f64_u(e7) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = i | h<<16
	cK = c + 112
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[83]))
	if cM == cL {
		goto U
	}
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = cM
	cS = ex
V:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(cK))) = c5
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = c5
	cT = 15
	cU = d ^ j<<(uint(cT)%32)
	cV = (int32(uint32(cU)>>(uint(cT)%32)) ^ cU) * -2048144777
	cW = (int32(uint32(cV)>>13) ^ cV) * -1028477379
	K = cS + cR + (int32(uint32(cW)>>16)^cW)&4095*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = -3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(K))) = j
T:
	cX = b + as
	cY = i << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(cX+i+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	e8 = *(*float64)(unsafe.Add(a, uint32(cX+cY+p&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e8
	goto a
s:
	if k == 0 {
		goto b
	}
	r = b + k
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bU != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)))
	if int32(uint32(at)>>16) != h {
		goto t
	}
	bW = b + as
	bX = at & 65535
	bY = bX << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	e1 = *(*float64)(unsafe.Add(a, uint32(bW+bY+at&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e1
	goto a
J:
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = base.I32_trunc_sat_f64_u(e0)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto W
	}
	bT = bS
X:
	bU = 1
	bV = 0
	k = bT
	goto s
I:
	dc = 0
	bF = *(*int32)(unsafe.Add(a, _consts[84]))
	if bF == dc {
		goto b
	}
	dd = 0
	de = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if de&64 == dd {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+bF)))
	if df == 0 {
		goto b
	}
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, _consts[86]))
	if bG != 0 {
		bH = bG
		goto Y
	}
	Fn992(m, c+112)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[86]))
	bH = dg
Y:
	dh = *(*int32)(unsafe.Add(a, _consts[87]))
	ao = base.I32_trunc_sat_f64_u(eY)
	bI = 2147483647
	if uint32(ao) < uint32(bI) {
		goto Z
	}
	ap = bI
aa:
	bJ = (int32(uint32(ap)>>16) ^ ap) * 2146121005
	bK = (dh + -1) & (int32(uint32(bJ)>>15) ^ bJ ^ 6)
	bL = *(*int32)(unsafe.Add(a, uint32(b+bH+bK<<2)))
	if bL == 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[84]))
	bM = bL
	bN = bK
	T = di
ab:
	aq = b + T + bM<<4
	L = *(*int64)(unsafe.Add(a, uint32(aq+-8)))
	if 18444492273895866367 < uint64(L) {
		goto ac
	}
	a8 = base.F64_reinterpret_i64(L)
	ar = T
u:
	if base.I32_trunc_sat_f64_u(a8) != ao {
		goto v
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	if dk&255 != 6 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bU = 0
	bV = 65536
	k = dl
	goto s
Z:
	ap = ao
	goto aa
ac:
	if L&4398046511104 != 0 {
		bO = c + 112
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		dj = *(*int32)(unsafe.Add(a, _consts[84]))
		eZ = *(*float64)(unsafe.Add(a, uint32(c)+112))
		a8 = eZ
		ar = dj
		goto u
	}
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	ar = T
	goto u
v:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[86]))
	do = *(*int32)(unsafe.Add(a, _consts[87]))
	bP = (do + -1) & (bN + 1)
	bQ = *(*int32)(unsafe.Add(a, uint32(b+dn+bP<<2)))
	if bQ != 0 {
		bM = bQ
		bN = bP
		T = ar
		goto ab
	}
	goto b
W:
	bT = bR
	goto X
t:
	j = bV | h
	s = l3 + 32
	U = s
ad:
	V = b + U
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if dp == j {
		goto ae
	}
	if !(l3+48 <= U) {
		U = U + 16
		goto ad
	}
d:
	dM = 0
	ce = *(*int32)(unsafe.Add(a, _consts[83]))
	if ce == dM {
		goto f
	}
	cf = 15
	cg = j<<(uint(cf)%32) ^ d
	ch = (int32(uint32(cg)>>(uint(cf)%32)) ^ cg) * -2048144777
	ci = (int32(uint32(ch)>>13) ^ ch) * -1028477379
	cj = ce + (int32(uint32(ci)>>16)^ci)&4095*20
	y = b + cj
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if dN != j {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if dO != base.I32_trunc_sat_f64_u(e4) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if G != -3 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = Y | h<<16
	ck = b + as
	cl = Y << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(Y+ck+cl&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	e5 = *(*float64)(unsafe.Add(a, uint32(ck+cl+Y&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e5
	goto a
ae:
	t = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dq = base.B2i32(t == x)
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	E = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if E < 65536 {
		goto h
	}
	if W != -1 {
		goto h
	}
	bZ = 0
	if dq|base.B2i32(x == bZ) == bZ {
		goto h
	}
	au = E & 65535
	b0 = b + t
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+6)))
	if int32(uint32(E)>>16) != dr {
		b3 = au
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = b + ds
	b2 = au << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(b1+au+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	e2 = *(*float64)(unsafe.Add(a, uint32(b1+b2+E&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e2
	goto a
x:
	X = b + t
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if b7 != 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X)+12))
	az = l * 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+ay+az+16))))
	if dC&1 == 0 {
		goto ah
	}
	b8 = ay
	b9 = az + 8
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	ca = *(*int32)(unsafe.Add(a, uint32(b+b9+b8)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(ca)
	if ca != 0 {
		goto aj
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto a
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b5+b6*F)))
	if dB != d {
		goto d
	}
	l = F
	goto x
ak:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(dy) <= uint32(F) {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, _consts[82]))
	dA = *(*int32)(unsafe.Add(a, uint32(b+dz+aw&65535*24)+8))
	b5 = b + dA + 8
	b6 = 12
	goto y
al:
	dw = *(*int32)(unsafe.Add(a, _consts[88]))
	if W != dw {
		goto d
	}
	if x == 0 {
		goto am
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+x)+4)))
	if dx&16 == 0 {
		goto d
	}
am:
	if t != 0 {
		l = av
		goto x
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
z:
	ax = b + b4
	if aw&65535 != 0 {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if du <= F {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b5 = b + dv
	b6 = 20
	goto y
w:
	if t == x {
		goto an
	}
	if x != 0 {
		goto d
	}
an:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b+t)+6)))
	aw = dt
	F = b3
	b4 = t
	goto z
h:
	av = E & 65535
	if -1 < W {
		goto al
	}
	if W == -2 {
		aw = h
		F = av
		b4 = k
		goto z
	}
	b3 = av
	goto w
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cc = b + dL
	cd = l << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cc+l+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	e3 = *(*float64)(unsafe.Add(a, uint32(cc+cd+l&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e3
	goto a
ah:
	dJ = m.G0
	f = dJ - 48
	m.G0 = f
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = dK + (ay + az)
	c6 = *(*float64)(unsafe.Add(a, uint32(cb)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+17)))
	if N != 58 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = N
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(f))) = c1
	Fn1847(m, f+32, f)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
aq:
	m.G0 = f + 48
	goto a
ag:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[82]))
	dF = *(*int32)(unsafe.Add(a, uint32(b+dE+b7*24)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+dF+l*12+16))))
	if dG&1 == dD {
		goto ao
	}
	dH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b8 = dH
	b9 = l<<3 + l&65528 + 8
	goto ai
aj:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eG
	Fn1170(m, l0, c+80, c+64)
	a = m.M
	dI = m.ExcPending
	if dI == 0 {
		goto a
	}
r:
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = c6
	goto aq
f:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[82]))
	ef = *(*int32)(unsafe.Add(a, uint32(b+ee+h*24)+8))
	n = b + ef + 8
	o = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == ed {
		goto i
	}
	aK = aJ & 65535
	if uint32(o) <= uint32(aK) {
		goto i
	}
	aL = n + aK*12
	eg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eg != d {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if eh&1 == 0 {
		p = aJ
		i = aK
		q = aL
		goto c
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM == 0 {
		goto j
	}
	aN = aM & 65535
	if uint32(o) <= uint32(aN) {
		goto j
	}
	aO = n + aN*12
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ei != d {
		goto j
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if ej&1 == 0 {
		p = aM
		i = aN
		q = aO
		goto c
	}
j:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto k
	}
	aQ = aP & 65535
	if uint32(o) <= uint32(aQ) {
		goto k
	}
	aR = n + aQ*12
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ek != d {
		goto k
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if el&1 == 0 {
		p = aP
		i = aQ
		q = aR
		goto c
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aS == 0 {
		goto l
	}
	aT = aS & 65535
	if uint32(o) <= uint32(aT) {
		goto l
	}
	aU = n + aT*12
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if em != d {
		goto l
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if en&1 == 0 {
		p = aS
		i = aT
		q = aU
		goto c
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aV == 0 {
		goto m
	}
	aW = aV & 65535
	if uint32(o) <= uint32(aW) {
		goto m
	}
	aX = n + aW*12
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eo != d {
		goto m
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if ep&1 == 0 {
		p = aV
		i = aW
		q = aX
		goto c
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aY == 0 {
		goto n
	}
	aZ = aY & 65535
	if uint32(o) <= uint32(aZ) {
		goto n
	}
	a0 = n + aZ*12
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eq != d {
		goto n
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if er&1 == 0 {
		p = aY
		i = aZ
		q = a0
		goto c
	}
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a1 == 0 {
		goto o
	}
	a2 = a1 & 65535
	if uint32(o) <= uint32(a2) {
		goto o
	}
	a3 = n + a2*12
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if es != d {
		goto o
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if et&1 == 0 {
		p = a1
		i = a2
		q = a3
		goto c
	}
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 == 0 {
		goto b
	}
	a5 = a4 & 65535
	if uint32(o) <= uint32(a5) {
		goto b
	}
	a6 = n + a5*12
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eu != d {
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if ev&1 == 0 {
		p = a4
		i = a5
		q = a6
		goto c
	}
	goto b
af:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aA != 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[88]))
	if G != dP {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+cm)+4)))
	cn = 0
	if (int32(uint32(dQ)>>4)|base.B2i32(cm == cn))&1 == cn {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if co != 0 {
		goto ar
	}
	cp = s
as:
	if co != j {
		goto at
	}
	cq = s
au:
	aB = b + cq
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = G
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(aB))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto a
p:
	H = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(u+k)+8))
	aC = u + cj
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if -1 < aD {
		goto av
	}
	if aD == -2 {
		aE = k
		goto A
	}
	if aa != Z {
		goto aw
	}
	aE = aa
A:
	ab = u + aE
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if cr != 0 {
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dR <= I {
		z = H
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cs = u + dS
	ct = 20
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(cs+ct*I)))
	if dW == d {
		goto az
	}
	cu = 0
aA:
	J = cu
aB:
	if J == 0 {
		goto f
	}
	if G != -2 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[82]))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if aF != 0 {
		goto aD
	}
	cw = r + 12
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = J + -1
	if aF != 0 {
		goto aF
	}
	cy = 20
aG:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d0+cx*cy+16))))
	if d1&1 != 0 {
		aG = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = cx | h<<16
	aG = k
B:
	if J != -1 {
		goto aH
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto a
ar:
	cp = l3 + 48
	goto as
at:
	cq = cp
	goto au
e:
	J = z
	goto aB
av:
	dX = *(*int32)(unsafe.Add(a, _consts[88]))
	if aD != dX {
		z = H
		goto e
	}
	if Z == 0 {
		goto aI
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(u+Z)+4)))
	if dY&16 == 0 {
		z = H
		goto e
	}
aI:
	if aa != 0 {
		goto aJ
	}
	cv = -1
aK:
	z = cv
	goto e
aw:
	if Z != 0 {
		z = H
		goto e
	}
	aE = aa
	goto A
ax:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(dT) <= uint32(I) {
		z = H
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, _consts[82]))
	dV = *(*int32)(unsafe.Add(a, uint32(u+dU+cr*24)+8))
	cs = u + dV + 8
	ct = 12
	goto ay
az:
	cu = I + 1
	goto aA
aJ:
	cv = I + 1
	goto aK
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if cz != 0 {
		goto aL
	}
	cA = s
aM:
	if cz != j {
		goto aN
	}
	cB = s
aO:
	ac = b + cB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	aG = aA
	goto B
aD:
	cw = b + dZ + aF*24 + 8
	goto aE
aF:
	cy = 12
	goto aG
aL:
	cA = l3 + 48
	goto aM
aN:
	cB = cA
	goto aO
aH:
	v = J + -1
	ad = b + aG
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if cC != 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aI = v * 20
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH+aI+16))))
	if d3&1 == 0 {
		goto aQ
	}
	cD = aI + 8
	cE = aH
aR:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	cF = *(*int32)(unsafe.Add(a, uint32(b+cD+cE)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(cF)
	if cF != 0 {
		goto aS
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto a
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cH = b + ec
	cI = v << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(cH+v+cI&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	e6 = *(*float64)(unsafe.Add(a, uint32(cH+cI+v&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e6
	goto a
aQ:
	ea = m.G0
	g = ea - 48
	m.G0 = g
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = eb + (aH + aI)
	c7 = *(*float64)(unsafe.Add(a, uint32(cG)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+17)))
	if O != 58 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = c4
	*(*int64)(unsafe.Add(a, uint32(g))) = c4
	Fn1847(m, g+32, g)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
aV:
	m.G0 = g + 48
	goto a
aP:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[82]))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+d5+cC*24)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d6+v*12+16))))
	if d7&1 == d4 {
		goto aT
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cD = v<<3 + v&-8 + 8
	cE = d8
	goto aR
aS:
	eL = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eO
	Fn1170(m, l0, c+48, c+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto r
	}
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = c7
	goto aV
U:
	cN = 0
	cO = 81920
	cP = Fn1760(m, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[83])) = cP
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cP+cQ, cN, cO)
	ey = *(*int32)(unsafe.Add(a, _consts[83]))
	cR = ey
	cS = cQ
	goto V
}
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aG, c5, b, aH, g, aI, aJ, c6, c7, aK, aL, aM, aN, aO, c8, c9 int32
	var da, aP, db, J, aQ, d, Z, aR, aS, K, dc, aT, aU, aa, ab, dd int32
	var aV, ac, aW, aX, s, c, L, t, aY, N, aZ, de, a0, u, ad, df int32
	var a1, dg, a2, a3, dh, a4, O, di, ae, af, P, a5, a6, dj, Q, ag int32
	var R, dk, a7, v, a8, a9, dl, ba, bb, dm, bc, ah, dn, do, bd, ai int32
	var be, bf, w, bg, dp, dq, aj, ak, al, dr, bh, ds, x, dt, bi, bj int32
	var bk, bl, S, du, am, an, dv, bm, bn, dw, bo, bp, dx, bq, br, dy int32
	var bs, ao, bt, ap, e, bu, bv, l, bw, T, dz, n, bx, h, y, dA int32
	var by, bz, dB, dC, bA, bB, dD, bC, bD, dE, dF, dG, bE, aq, bF, bG int32
	var bH, bI, U, dH, o, bJ, i, z, dI, bK, bL, dJ, dK, bM, bN, dL int32
	var bO, bP, dM, dN, dO, bQ, ar, bR, bS, as, dP, bT, bU, dQ, dR, bV int32
	var at, au, A, bW, dS, dT, bX, dU, bY, dV, bZ, b0, p, b1, dW, dX int32
	var dY, dZ, d0, f, d1, b2, d2, d3, d4, b3, b4, d5, b5, b6, d6, d7 int32
	var d8, d9, ea, eb, b7, V, ec, q, b8, j, B, ed, b9, ca, ee, ef int32
	var cb, cc, eg, cd, ce, eh, ei, ej, cf, av, cg, ch, ek, ci, cj, aw int32
	var ck, cl, el, ax, em, en int32
	var W, C, X, eo, ep, eq, cm, cn, co, cp, cq, cr, Y, er, es, et int64
	var eu, ev, ew, cs, k, ct, cu, cv, ex, ey, ez, cw, cx, cy, cz, eA int64
	var cA, cB, cC, eB, cD, D, eC, eD, eE, eF, cE, cF, cG, cH, eG, ay int64
	var cI, eH, eI, eJ, eK, cJ, eL, eM, eN, eO, cK, cL, cM, cN, eP, az int64
	var cO, eQ, eR, eS, eT, cP, cQ, cR, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var aA, e2, cS, cT, cU, e3, aB, e4, e5, cV, e6, e7, e8, e9, fa, fb int64
	var fc, fd, cW, cX, cY, cZ, fe, aC, c0, ff, fg, fh, fi, c1, fj, c2 int64
	var c3, c4, aD, aE, fk, aF, fl, E, r, fm, F, fn, fo, G, H, fp float64
	var I float64
	_, _, _, _, _, _, _ = c6, c7, dP, dR, dS, dX, ea
	aG = 0
	c5 = m.G0
	b = c5 - 816
	m.G0 = b
	aH = -1
	g = aG
	aI = aG
K:
	if aH == 1 {
		p = g
		b1 = aI
		goto n
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	aJ = Fn1863(m, b+432, b+416)
	a = m.M
	if aJ != 2 {
		aP = aJ
		goto o
	}
	c6 = base.B2i32(base.I32_wrap_i64(X) == 2)
	if base.I32_wrap_i64(X) == 2 {
		goto L
	}
	aD = c4
M:
	c7 = base.B2i32(base.I32_wrap_i64(C) == 2)
	if base.I32_wrap_i64(C) == 2 {
		goto N
	}
	aE = c3
O:
	if base.I32_wrap_i64(X) == 2 {
		goto P
	}
	cm = X
Q:
	aK = base.I32_wrap_i64(cm)
	if base.I32_wrap_i64(C) == 2 {
		goto R
	}
	cn = C
S:
	aL = base.I32_wrap_i64(cn)
	if aL&-129 != 67 {
		goto p
	}
	if aK != 1 {
		goto p
	}
	if base.F64_ne(aD, float64(0)) != 0 {
		goto b
	}
	aM = base.I32_trunc_sat_f64_u(aE)
	if aM != 0 {
		aO = aM
		goto q
	}
r:
	co = 6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = co
	cp = 4678115212442730496
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	cr = 4674320797815275520
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cr
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	er = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn481(m, b+664, b+224, b+208, b+192, b+176)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	Fn881(m, b+568, b+160, b+144)
	a = m.M
c:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	m.G0 = b + 816
	return
s:
	ek = int32(m.ExcTag)
	fj = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ek == 0 {
		goto T
	}
	m.ExcPending = 1
U:
	return
n:
	if b1 != 0 {
		goto V
	}
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	cR = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = p
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	Fn789(m, b+520, b+96, b+80)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto s
	}
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = dY + -1
	eW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eX
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if dZ != 6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = p
	eY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e1
	d0 = 0
	f = Fn727(m, b+32, b+16, d0)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d1+f)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = p
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e2
	b2 = b + 472
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	cS = aA + -1
	if 3 < uint64(cS) {
		goto i
	}
	switch base.I32_wrap_i64(cS) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	cT = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(cT) {
		goto Y
	}
	cU = cT
Z:
	aB = cU
t:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(d3+f)+16)) = aB
	if f == d2 {
		goto j
	}
	d4 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[38]))
	if b3 == d4 {
		goto j
	}
	b4 = int32(uint32(f) >> 4)
	if uint32(f) < uint32(b3) {
		goto aa
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[40]))
	b5 = int32(uint32(f) >> 5)
	b6 = d5 + b5&134217472 + b5&224
	e4 = *(*int64)(unsafe.Add(a, uint32(b6)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b6)+16))
	if e4&(int64(1)<<(uint(base.I64_extend_i32_u(b4))%64))&(e5^-1) == 0 {
		goto ab
	}
aa:
	d6 = *(*int32)(unsafe.Add(a, _consts[39]))
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(f)>>9)))) = uint8(d7)
ab:
	d8 = *(*int32)(unsafe.Add(a, _consts[22]))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+b4))))
	switch d9 + -246 {
	case 0, 2:
		goto j
	default:
	}
	Fn1783(m, f, 248)
	a = m.M
j:
	Fn1741(m, f)
	a = m.M
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(b2))) = cV
	goto c
b:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	J = base.I32_wrap_i64(cs)
	if J != 7 {
		goto ac
	}
	aQ = 31320
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	aR = Z + aQ
	if Z < 4 {
		aa = 374761393
		ab = aQ
		goto ad
	}
	aS = 374761393
	K = 31324
ae:
	dc = *(*int32)(unsafe.Add(a, uint32(d+K)))
	aT = base.I32_rotl(dc*-1028477379+aS, int32(17)) * 668265263
	aU = K + 4
	if aU <= aR {
		aS = aT
		K = aU
		goto ae
	}
	aa = aT
	ab = K
ad:
	if ab == aR {
		ac = aa
		goto af
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d+ab)+4))
	aV = -1
	ac = base.I32_rotl(dd&int32(int64(aV<<(uint(Z<<3)%32))^int64(aV))*-1028477379+aa, int32(17)) * 668265263
af:
	aW = (int32(uint32(ac)>>15) ^ ac) * -2048144777
	aX = (int32(uint32(aW)>>13) ^ aW) * -1028477379
	s = int32(uint32(aX)>>16) ^ aX
	fk = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = g
	k = cs
	aF = fk
ag:
	if k&255 != 7 {
		l = c
		D = k
		goto d
	}
	L = base.I32_trunc_sat_f64_u(aF)
	if L == 0 {
		e = c
		goto a
	}
	t = d + L
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	switch aY {
	case 0:
		goto ah
	case 1:
		e = c
		goto a
	default:
	}
	bi = *(*int32)(unsafe.Add(a, _consts[82]))
	bj = aY * 24
	bk = bi + bj
	bl = d + bk
	S = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+6)))
	if 11 < uint32(S) {
		goto ai
	}
	if S == 0 {
		e = c
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	am = d + du + 8
	an = 0
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if dv == s {
		goto ak
	}
	bm = an + 1
	if S != bm {
		am = am + 12
		an = bm
		goto aj
	}
	e = c
a:
	bu = d + L
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+5)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if bv != L {
		c = e
		k = cD
		aF = base.F64_convert_i32_s(bv)
		goto ag
	}
	l = e
	D = cD
d:
	if base.I32_wrap_i64(D) == 7 {
		as = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = l
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eF
	bw = b + 552
	T = b + 240
	dz = m.G0
	n = dz - 32
	m.G0 = n
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	fm = *(*float64)(unsafe.Add(a, uint32(b+256)))
	h = base.I32_trunc_sat_f64_u(fm)
	y = bx + h
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	if dA != 0 {
		goto v
	}
	by = y + 8
	F = *(*float64)(unsafe.Add(a, uint32(T)))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(T)+8))
	cF = cE + -1
	if 3 < uint64(cF) {
		goto k
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto al
	}
	cG = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(cG) {
		goto am
	}
	cH = cG
an:
	ay = cH
w:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(by))) = cI
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = cI
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+32)) = uint8(dB)
	*(*int64)(unsafe.Add(a, uint32(y))) = ay
	if h == 0 {
		goto e
	}
	dC = 0
	bA = *(*int32)(unsafe.Add(a, _consts[38]))
	if bA == dC {
		goto e
	}
	bB = int32(uint32(h) >> 4)
	if uint32(h) < uint32(bA) {
		goto ao
	}
	dD = *(*int32)(unsafe.Add(a, _consts[40]))
	bC = int32(uint32(h) >> 5)
	bD = dD + bC&134217472 + bC&224
	eH = *(*int64)(unsafe.Add(a, uint32(bD)))
	eI = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(bB))%64))&(eI^-1) == 0 {
		goto ap
	}
ao:
	dE = *(*int32)(unsafe.Add(a, _consts[39]))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(h)>>9)))) = uint8(dF)
ap:
	dG = *(*int32)(unsafe.Add(a, _consts[22]))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dG+bB))))
	if bE == 32 {
		goto e
	}
	if bE == 246 {
		goto e
	}
	Fn1783(m, h, 32)
	a = m.M
e:
	if bz == 0 {
		goto v
	}
	aq = bz
aq:
	bF = bx + aq
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = 0
	eJ = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(n))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eK
	Fn944(m, n+16, aq, n)
	a = m.M
	if bG != 0 {
		aq = bG
		goto aq
	}
v:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(bw))) = cJ
	m.G0 = n + 32
	goto c
o:
	if aP == 0 {
		goto b
	}
	goto r
L:
	aD = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c4))
	goto M
N:
	aE = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c3))
	goto O
P:
	cm = 1
	goto Q
q:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	da = *(*int32)(unsafe.Add(a, uint32(c9+aO)))
	aP = base.B2i32(da == c8)
	goto o
p:
	if aL != 1 {
		goto b
	}
	if aK&-129 != 67 {
		goto b
	}
	if base.F64_ne(aE, float64(0)) != 0 {
		goto b
	}
	aN = base.I32_trunc_sat_f64_u(aD)
	if aN == 0 {
		goto r
	}
	aO = aN
	goto q
R:
	cn = 1
	goto S
u:
	dP = 0
	bT = *(*int32)(unsafe.Add(a, _consts[27]))
	bU = bT + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = bU
	dQ = *(*int32)(unsafe.Add(a, _consts[28]))
	if bT < dQ {
		bY = bU
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = as
	dR = 0
	bV = *(*int32)(unsafe.Add(a, _consts[27]))
	at = *(*int32)(unsafe.Add(a, _consts[28]))
	if bV <= at {
		bW = at
		goto ar
	}
	au = at
as:
	if au != 0 {
		goto at
	}
	A = 8
au:
	if A < bV {
		au = A
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = A
	bW = A
ar:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[29]))
	bX = Fn386(m, dT, bW*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = bX
	if bX != 0 {
		goto av
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if J&-129 == 67 {
		goto y
	}
	if J < 6 {
		goto y
	}
	fn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = 0
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fn) == bH) == bH {
		as = g
		goto u
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eO
	bI = b + 536
	U = b + 384
	dH = m.G0
	o = dH - 32
	m.G0 = o
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	fo = *(*float64)(unsafe.Add(a, uint32(b+400)))
	i = base.I32_trunc_sat_f64_u(fo)
	z = bJ + i
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	if dI != 0 {
		goto z
	}
	bK = z + 8
	G = *(*float64)(unsafe.Add(a, uint32(U)))
	bL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(U)+8))
	cL = cK + -1
	if 3 < uint64(cL) {
		goto l
	}
	switch base.I32_wrap_i64(cL) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aw
	}
	cM = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(cM) {
		goto ax
	}
	cN = cM
ay:
	az = cN
A:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(bK))) = cO
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = cO
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+32)) = uint8(dJ)
	*(*int64)(unsafe.Add(a, uint32(z))) = az
	if i == 0 {
		goto f
	}
	dK = 0
	bM = *(*int32)(unsafe.Add(a, _consts[38]))
	if bM == dK {
		goto f
	}
	bN = int32(uint32(i) >> 4)
	if uint32(i) < uint32(bM) {
		goto az
	}
	dL = *(*int32)(unsafe.Add(a, _consts[40]))
	bO = int32(uint32(i) >> 5)
	bP = dL + bO&134217472 + bO&224
	eQ = *(*int64)(unsafe.Add(a, uint32(bP)))
	eR = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if eQ&(int64(1)<<(uint(base.I64_extend_i32_u(bN))%64))&(eR^-1) == 0 {
		goto aA
	}
az:
	dM = *(*int32)(unsafe.Add(a, _consts[39]))
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(dM+int32(uint32(i)>>9)))) = uint8(dN)
aA:
	dO = *(*int32)(unsafe.Add(a, _consts[22]))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(dO+bN))))
	if bQ == 32 {
		goto f
	}
	if bQ == 246 {
		goto f
	}
	Fn1783(m, i, 32)
	a = m.M
f:
	if bL == 0 {
		goto z
	}
	ar = bL
aB:
	bR = bJ + ar
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	*(*int32)(unsafe.Add(a, uint32(bR)+24)) = 0
	eS = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(o))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eT
	Fn944(m, o+16, ar, o)
	a = m.M
	if bS != 0 {
		ar = bS
		goto aB
	}
z:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(bI))) = cP
	m.G0 = o + 32
	goto c
B:
	if bt != 0 {
		l = ap
		D = k
		goto d
	}
	e = ap
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	if base.F64_lt(r, float64(0)) != 0 {
		goto aC
	}
	bs = 2147483647
aD:
	if base.F64_ne(r, r) != 0 {
		goto aE
	}
	ao = bs
aF:
	bt = ao
	ap = ao
	goto B
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = aF
	N = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aZ&8 != 0 {
		goto aG
	}
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	a0 = de * 20
	if a0 < 1 {
		e = c
		goto a
	}
	u = N
aH:
	ad = d + u
	df = *(*int32)(unsafe.Add(a, uint32(ad)))
	if df != s {
		goto aI
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a1 == 31320 {
		x = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cu
	cv = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	ex = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ct
	dg = Fn1850(m, b+320, b+304)
	a = m.M
	if dg != 0 {
		x = u
		goto g
	}
aI:
	a2 = u + 20
	if a2 < a0+N {
		u = a2
		goto aH
	}
	e = c
	goto a
g:
	if x == 0 {
		e = c
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	r = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-dt), float64(20)), float64(1))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto C
	}
	bt = base.I32_trunc_sat_f64_s(r)
	ap = c
	goto B
aG:
	if aZ&32 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	ey = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ez
	a3 = b + 696
	dh = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	fl = *(*float64)(unsafe.Add(a, uint32(b+368)))
	O = a4 + base.I32_trunc_sat_f64_u(fl)
	di = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ae = a4 + di
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+19)))
	P = af & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	a6 = int32(1) << (uint(af) % 32)
	if a6 < 16 {
		Q = dh
		goto D
	}
	if 15 < uint32(P) {
		goto aK
	}
	E = base.F64_convert_i32_u(int32(5) << (uint(P) % 32))
aL:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto E
	}
	Q = base.I32_trunc_sat_f64_s(E)
D:
	ag = int32(int64(ae) + int64(int32(20)<<(uint(af)%32)))
	if Q == 0 {
		goto aM
	}
	base.MemoryFill(m, ag, int32(0), Q)
aM:
	if a5 < 1 {
		goto aN
	}
	R = 0
aO:
	dk = *(*int32)(unsafe.Add(a, uint32(ae+R*20)))
	a7 = dk
aP:
	v = a7 & int32(int64(int32(2)<<(uint(P)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto aQ
	}
	a8 = 2
	a9 = ag + int32(uint32(v)>>(uint(a8)%32))*20 + v<<(uint(a8)%32)&12
	dl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dl != 0 {
		goto F
	}
	ba = R + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	ah = ba
aR:
	if ah != a5 {
		R = ah
		goto aO
	}
aN:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = cw
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = cw
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	do = dn & 223
	*(*uint8)(unsafe.Add(a, uint32(O)+4)) = uint8(do)
aJ:
	bd = d + N
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(ai)%32)))
	bf = s
aS:
	w = bf & int32(int64(int32(2)<<(uint(ai)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ai)%32) < 32769 {
		goto aT
	}
	bg = 2
	dp = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(w)>>(uint(bg)%32))*20+w<<(uint(bg)%32)&12)))
	aj = dp
aU:
	if aj == 0 {
		e = c
		goto a
	}
	ak = N + -20 + aj*20
	al = d + ak
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if dr != s {
		goto aV
	}
	bh = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bh == 31320 {
		x = ak
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(al)+18)))
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
	cz = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cz
	eA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cx
	ds = Fn1850(m, b+352, b+336)
	a = m.M
	if ds != 0 {
		x = ak
		goto g
	}
aV:
	bf = w + 1
	goto aS
E:
	dj = Fn1747(m, E)
	a = m.M
	Q = dj
	goto D
aK:
	E = base.F64_convert_i32_s(int32(10) << (uint(P) % 32))
	goto aL
aW:
	bc = R + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	ah = bc
	goto aR
F:
	a7 = v + 1
	goto aP
aQ:
	bb = ag + v>>3*20 + v<<1&14
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if dm == 0 {
		goto aW
	}
	goto F
aT:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(be+w>>3*20+w<<1&14))))
	aj = dq
	goto aU
G:
	dx = *(*int32)(unsafe.Add(a, uint32(d+bp+bj)+8))
	bq = d + dx + bo*12
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == 31320 {
		l = c
		D = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bq+5))))
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cB
	cC = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = base.F64_convert_i32_s(br)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	eB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	dy = Fn1850(m, b+288, b+272)
	a = m.M
	if dy == 0 {
		e = c
		goto a
	}
	l = c
	D = k
	goto d
ak:
	bo = an + 1
	bp = bi
	goto G
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	bn = Fn942(m, bk, S, s)
	a = m.M
	if bn == 0 {
		e = c
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, _consts[82]))
	bo = bn
	bp = dw
	goto G
aC:
	bs = -2147483648
	goto aD
aE:
	ao = 0
	goto aF
k:
	ay = cE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto w
al:
	if base.F64_ge(F, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto k
	}
aX:
	eG = Fn1859(m, F)
	a = m.M
	ay = eG
	goto w
am:
	cH = 9221120237041090560
	goto an
l:
	az = cK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto A
aw:
	if base.F64_ge(G, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto l
	}
aY:
	eP = Fn1859(m, G)
	a = m.M
	az = eP
	goto A
ax:
	cN = 9221120237041090560
	goto ay
x:
	dV = *(*int32)(unsafe.Add(a, _consts[29]))
	bZ = dV + bY*164 + -164
	b0 = b + 452
	if b0 == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	p = as
	b1 = 0
	goto n
av:
	dU = *(*int32)(unsafe.Add(a, _consts[27]))
	bY = dU
	goto x
at:
	A = au << 1
	goto au
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = p
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fd
	b7 = b + 456
	V = b + 48
	ec = m.G0
	q = ec - 32
	m.G0 = q
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	fp = *(*float64)(unsafe.Add(a, uint32(b+64)))
	j = base.I32_trunc_sat_f64_u(fp)
	B = b8 + j
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	if ed != 0 {
		goto H
	}
	b9 = B + 8
	I = *(*float64)(unsafe.Add(a, uint32(V)))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(V)+8))
	cX = cW + -1
	if 3 < uint64(cX) {
		goto m
	}
	switch base.I32_wrap_i64(cX) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a0
	}
	cY = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(cY) {
		goto a1
	}
	cZ = cY
a2:
	aC = cZ
I:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b9))) = c0
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = c0
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+32)) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(B))) = aC
	if j == 0 {
		goto h
	}
	ef = 0
	cb = *(*int32)(unsafe.Add(a, _consts[38]))
	if cb == ef {
		goto h
	}
	cc = int32(uint32(j) >> 4)
	if uint32(j) < uint32(cb) {
		goto a3
	}
	eg = *(*int32)(unsafe.Add(a, _consts[40]))
	cd = int32(uint32(j) >> 5)
	ce = eg + cd&134217472 + cd&224
	ff = *(*int64)(unsafe.Add(a, uint32(ce)))
	fg = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	if ff&(int64(1)<<(uint(base.I64_extend_i32_u(cc))%64))&(fg^-1) == 0 {
		goto a4
	}
a3:
	eh = *(*int32)(unsafe.Add(a, _consts[39]))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(j)>>9)))) = uint8(ei)
a4:
	ej = *(*int32)(unsafe.Add(a, _consts[22]))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ej+cc))))
	if cf == 32 {
		goto h
	}
	if cf == 246 {
		goto h
	}
	Fn1783(m, j, 32)
	a = m.M
h:
	if ca == 0 {
		goto H
	}
	av = ca
a5:
	cg = b8 + av
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+24))
	*(*int32)(unsafe.Add(a, uint32(cg)+24)) = 0
	fh = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fi
	Fn944(m, q+16, av, q)
	a = m.M
	if ch != 0 {
		av = ch
		goto a5
	}
H:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = c1
	*(*int64)(unsafe.Add(a, uint32(b7))) = c1
	m.G0 = q + 32
	goto c
V:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = eb + -1
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = p
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e7
	e8 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e8
	e9 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e9
	Fn881(m, b+488, b+128, b+112)
	a = m.M
	goto c
i:
	aB = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto t
X:
	if base.F64_ge(H, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto i
	}
a6:
	e3 = Fn1859(m, H)
	a = m.M
	aB = e3
	goto t
Y:
	cU = 9221120237041090560
	goto Z
m:
	aC = cW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto I
a0:
	if base.F64_ge(I, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto m
	}
a7:
	fe = Fn1859(m, I)
	a = m.M
	aC = fe
	goto I
a1:
	cZ = 9221120237041090560
	goto a2
T:
	ci = int32(fj)
	m.G0 = b
	cj = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = b + 452
	cl = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if cl == 0 {
		goto J
	}
	if ck == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(aw)))
	if el == ck {
		goto a8
	}
	ax = 0
a9:
	if ax != 0 {
		em = *(*int32)(unsafe.Add(a, uint32(b)+812))
		aH = ax
		g = em
		aI = cj
		goto K
	}
	Fn22(m, aw, cj)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	ax = cl
	goto a9
}
func Fn549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b9, b, j, N, ca, ax, cb, ay, az, aA, aB, O, k, cc, cd, ce int32
	var l, d, aC, f, aD, cf, n, aE, cg, o, aF, ch, p, aG, ci, q int32
	var aH, cj, r, aI, ck, s, aJ, cl, P, cm, cn, t, co, aK, aL, aM int32
	var Q, u, cp, cq, cr, v, e, aN, g, aO, cs, w, aP, ct, x, aQ int32
	var cu, y, aR, cv, z, aS, cw, A, aT, cx, B, aU, cy, R, cz, cA int32
	var aV, aW, aX, aY, S, C, cB, cC, cD, i, c, cE, T, cF, cG, cH int32
	var D, U, cI, aZ, a0, cJ, V, cK, cL, cM, E, W, cN, a1, a2, cO int32
	var X, cP, cQ, cR, F, Y, cS, a3, a4, cT, Z, cU, cV, cW, G, aa int32
	var cX, a5, a6, cY, ab, cZ, c0, c1, H, ac, c2, a7, a8, c3, ad, c4 int32
	var c5, c6, I, ae, c7, a9, ba, c8, af, c9, da, db, J, ag, dc, bb int32
	var bc, dd, de, df, dg, K, ah, dh, bd, be, h int32
	var di, dj, bf, bg, bh, bi, ai, bj, bk, bl, bm, aj, bn, bo, bp, bq float64
	var ak, br, bs, bt, bu, al, bv, bw, bx, by, am, bz, bA, bB, bC, an float64
	var bD, bE, bF, bG, ao, bH, bI, bJ, bK, ap float64
	var dk, dl, bL, bM, dm, dn, bN, do, dp, aq, bO, bP, dq, dr, bQ, ds int64
	var dt, ar, bR, bS, du, dv, bT, dw, dx, as, bU, bV, dy, dz, bW, dA int64
	var dB, at, bX, bY, dC, dD, bZ, dE, dF, au, b0, b1, dG, dH, b2, dI int64
	var dJ, av, b3, b4, dK, dL, b5, dM, dN, aw, b6, b7, dO, dP, b8, L int64
	var dQ int64
	b9 = m.G0
	b = b9 - 672
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	di = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(di)
	if base.B2i32(j == 7)&base.B2i32(N == 0) != 0 {
		goto c
	}
	if j == 9 {
		goto A
	}
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = ca
B:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	aX = 195
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[19]))))
	S = aW * 12
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	if uint32(cB) <= uint32(C) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20]))) = C + aY
	cC = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(C)>>4)))) = uint8(aX)
	i = C
D:
	c = aV + i
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = 4675850218489511936
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dm
	Fn832(m, b+640, b+368, b+352)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(bN+-1) {
		goto E
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto s
	}
d:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	bP = 4675852417512767488
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn832(m, b+608, b+320, b+304)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(bQ+-1) {
		goto F
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto t
	}
e:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	bS = 4675854616536023040
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bS
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	Fn832(m, b+576, b+272, b+256)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(bT+-1) {
		goto G
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto u
	}
f:
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bU
	bV = 4675856815559278592
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bV
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	Fn832(m, b+544, b+224, b+208)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(bW+-1) {
		goto H
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto v
	}
g:
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	bY = 4675859014582534144
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	Fn832(m, b+512, b+176, b+160)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(bZ+-1) {
		goto I
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto w
	}
h:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b0
	b1 = 4675861213605789696
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b0
	Fn832(m, b+480, b+128, b+112)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(b2+-1) {
		goto J
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+480))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto x
	}
i:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	b4 = 4675863412629045248
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	Fn832(m, b+448, b+80, b+64)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(b5+-1) {
		goto K
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto y
	}
j:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b6
	b7 = 4675865611652300800
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b7
	dO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	Fn832(m, b+416, b+32, b+16)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(b8+-1) {
		goto L
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+416))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto z
	}
	h = i
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	m.G0 = b + 672
	return
c:
	Fn1758(m, 42, 40816)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dl
	Fn993(m, b+656, b+384)
	a = m.M
	dj = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ax = base.I32_trunc_sat_f64_u(dj)
	if ax != 0 {
		goto M
	}
	cb = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	aA = 195
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[19]))))
	O = az * 12
	k = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	if uint32(cc) <= uint32(k) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20]))) = k + aB
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(k)>>4)))) = uint8(aA)
	l = k
O:
	d = ay + l
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	f = int32(*(*uint16)(unsafe.Add(a, uint32(ay+N)+4)))
	if f&64 == aC {
		n = cb
		goto P
	}
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	cf = 100
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(cf)
	n = aD
P:
	if f&1 != 0 {
		goto Q
	}
	o = n
R:
	if f&2 != 0 {
		goto S
	}
	p = o
T:
	if f&4 != 0 {
		goto U
	}
	q = p
V:
	if f&8 != 0 {
		goto W
	}
	r = q
X:
	if f&16 != 0 {
		goto Y
	}
	s = r
Z:
	if f&128 != 0 {
		goto aa
	}
	P = s
ab:
	if f&32 == 0 {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	cm = 121
	*(*uint8)(unsafe.Add(a, uint32(d+P)+4)) = uint8(cm)
	h = l
	goto b
M:
	cn = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(t+ax))))
	if co != 0 {
		aV = t
		goto B
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	aL = 195
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[19]))))
	Q = aK * 12
	u = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	if uint32(cp) <= uint32(u) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20]))) = u + aM
	cq = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(u)>>4)))) = uint8(aL)
	v = u
ad:
	e = t + v
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	g = int32(*(*uint16)(unsafe.Add(a, uint32(t+N)+4)))
	if g&64 == aN {
		w = cn
		goto ae
	}
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	cs = 100
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cs)
	w = aO
ae:
	if g&1 != 0 {
		goto af
	}
	x = w
ag:
	if g&2 != 0 {
		goto ah
	}
	y = x
ai:
	if g&4 != 0 {
		goto aj
	}
	z = y
ak:
	if g&8 != 0 {
		goto al
	}
	A = z
am:
	if g&16 != 0 {
		goto an
	}
	B = A
ao:
	if g&128 != 0 {
		goto ap
	}
	R = B
aq:
	if g&32 == 0 {
		h = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
	cz = 121
	*(*uint8)(unsafe.Add(a, uint32(e+R)+4)) = uint8(cz)
	h = v
	goto b
N:
	ce = Fn1760(m, aB, aA)
	a = m.M
	l = ce
	goto O
Q:
	aE = n + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	cg = 103
	*(*uint8)(unsafe.Add(a, uint32(d+n)+4)) = uint8(cg)
	o = aE
	goto R
S:
	aF = o + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	ch = 105
	*(*uint8)(unsafe.Add(a, uint32(d+o)+4)) = uint8(ch)
	p = aF
	goto T
U:
	aG = p + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	ci = 109
	*(*uint8)(unsafe.Add(a, uint32(d+p)+4)) = uint8(ci)
	q = aG
	goto V
W:
	aH = q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	cj = 115
	*(*uint8)(unsafe.Add(a, uint32(d+q)+4)) = uint8(cj)
	r = aH
	goto X
Y:
	aI = r + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	ck = 117
	*(*uint8)(unsafe.Add(a, uint32(d+r)+4)) = uint8(ck)
	s = aI
	goto Z
aa:
	aJ = s + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	cl = 118
	*(*uint8)(unsafe.Add(a, uint32(d+s)+4)) = uint8(cl)
	P = aJ
	goto ab
ac:
	cr = Fn1760(m, aM, aL)
	a = m.M
	v = cr
	goto ad
af:
	aP = w + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	ct = 103
	*(*uint8)(unsafe.Add(a, uint32(e+w)+4)) = uint8(ct)
	x = aP
	goto ag
ah:
	aQ = x + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	cu = 105
	*(*uint8)(unsafe.Add(a, uint32(e+x)+4)) = uint8(cu)
	y = aQ
	goto ai
aj:
	aR = y + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	cv = 109
	*(*uint8)(unsafe.Add(a, uint32(e+y)+4)) = uint8(cv)
	z = aR
	goto ak
al:
	aS = z + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	cw = 115
	*(*uint8)(unsafe.Add(a, uint32(e+z)+4)) = uint8(cw)
	A = aS
	goto am
an:
	aT = A + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	cx = 117
	*(*uint8)(unsafe.Add(a, uint32(e+A)+4)) = uint8(cx)
	B = aT
	goto ao
ap:
	aU = B + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	cy = 118
	*(*uint8)(unsafe.Add(a, uint32(e+B)+4)) = uint8(cy)
	R = aU
	goto aq
a:
	return
C:
	cD = Fn1760(m, aY, aX)
	a = m.M
	i = cD
	goto D
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = 100
	*(*uint8)(unsafe.Add(a, uint32(c+U)+4)) = uint8(cI)
	aZ = -1
	if aZ < U {
		goto ar
	}
	a0 = aZ
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
	goto d
E:
	if bN == 0 {
		goto d
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dp
	T = b + 336
	aq = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if aq != 1 {
		goto at
	}
	bh = *(*float64)(unsafe.Add(a, uint32(T)))
	bi = float64(0)
	D = base.F64_gt(bh, bi) | base.F64_lt(bh, bi)
k:
	if D == 0 {
		goto d
	}
	goto s
at:
	ai = *(*float64)(unsafe.Add(a, uint32(T)))
	if aq&-129 == 67 {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[1]))
		cH = *(*int32)(unsafe.Add(a, uint32(cG+base.I32_trunc_sat_f64_u(ai))))
		D = base.B2i32(cH != cF)
		goto k
	}
	if aq == 4 {
		D = base.F64_ne(ai, float64(0))
		goto k
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	goto k
ar:
	a0 = U
	goto as
t:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = 103
	*(*uint8)(unsafe.Add(a, uint32(c+W)+4)) = uint8(cN)
	a1 = -1
	if a1 < W {
		goto au
	}
	a2 = a1
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	goto e
F:
	if bQ == 0 {
		goto e
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dt
	V = b + 288
	ar = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if ar != 1 {
		goto aw
	}
	bl = *(*float64)(unsafe.Add(a, uint32(V)))
	bm = float64(0)
	E = base.F64_gt(bl, bm) | base.F64_lt(bl, bm)
l:
	if E == 0 {
		goto e
	}
	goto t
aw:
	aj = *(*float64)(unsafe.Add(a, uint32(V)))
	if ar&-129 == 67 {
		cK = 0
		cL = *(*int32)(unsafe.Add(a, _consts[1]))
		cM = *(*int32)(unsafe.Add(a, uint32(cL+base.I32_trunc_sat_f64_u(aj))))
		E = base.B2i32(cM != cK)
		goto l
	}
	if ar == 4 {
		E = base.F64_ne(aj, float64(0))
		goto l
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto l
au:
	a2 = W
	goto av
u:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = 105
	*(*uint8)(unsafe.Add(a, uint32(c+Y)+4)) = uint8(cS)
	a3 = -1
	if a3 < Y {
		goto ax
	}
	a4 = a3
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
	goto f
G:
	if bT == 0 {
		goto f
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	X = b + 240
	as = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if as != 1 {
		goto az
	}
	bp = *(*float64)(unsafe.Add(a, uint32(X)))
	bq = float64(0)
	F = base.F64_gt(bp, bq) | base.F64_lt(bp, bq)
m:
	if F == 0 {
		goto f
	}
	goto u
az:
	ak = *(*float64)(unsafe.Add(a, uint32(X)))
	if as&-129 == 67 {
		cP = 0
		cQ = *(*int32)(unsafe.Add(a, _consts[1]))
		cR = *(*int32)(unsafe.Add(a, uint32(cQ+base.I32_trunc_sat_f64_u(ak))))
		F = base.B2i32(cR != cP)
		goto m
	}
	if as == 4 {
		F = base.F64_ne(ak, float64(0))
		goto m
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto m
ax:
	a4 = Y
	goto ay
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = 109
	*(*uint8)(unsafe.Add(a, uint32(c+aa)+4)) = uint8(cX)
	a5 = -1
	if a5 < aa {
		goto aA
	}
	a6 = a5
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
	goto g
H:
	if bW == 0 {
		goto g
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	Z = b + 192
	at = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if at != 1 {
		goto aC
	}
	bt = *(*float64)(unsafe.Add(a, uint32(Z)))
	bu = float64(0)
	G = base.F64_gt(bt, bu) | base.F64_lt(bt, bu)
n:
	if G == 0 {
		goto g
	}
	goto v
aC:
	al = *(*float64)(unsafe.Add(a, uint32(Z)))
	if at&-129 == 67 {
		cU = 0
		cV = *(*int32)(unsafe.Add(a, _consts[1]))
		cW = *(*int32)(unsafe.Add(a, uint32(cV+base.I32_trunc_sat_f64_u(al))))
		G = base.B2i32(cW != cU)
		goto n
	}
	if at == 4 {
		G = base.F64_ne(al, float64(0))
		goto n
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(al) != 0)
	goto n
aA:
	a6 = aa
	goto aB
w:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = 115
	*(*uint8)(unsafe.Add(a, uint32(c+ac)+4)) = uint8(c2)
	a7 = -1
	if a7 < ac {
		goto aD
	}
	a8 = a7
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
	goto h
I:
	if bZ == 0 {
		goto h
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	ab = b + 144
	au = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if au != 1 {
		goto aF
	}
	bx = *(*float64)(unsafe.Add(a, uint32(ab)))
	by = float64(0)
	H = base.F64_gt(bx, by) | base.F64_lt(bx, by)
o:
	if H == 0 {
		goto h
	}
	goto w
aF:
	am = *(*float64)(unsafe.Add(a, uint32(ab)))
	if au&-129 == 67 {
		cZ = 0
		c0 = *(*int32)(unsafe.Add(a, _consts[1]))
		c1 = *(*int32)(unsafe.Add(a, uint32(c0+base.I32_trunc_sat_f64_u(am))))
		H = base.B2i32(c1 != cZ)
		goto o
	}
	if au == 4 {
		H = base.F64_ne(am, float64(0))
		goto o
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(am) != 0)
	goto o
aD:
	a8 = ac
	goto aE
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = 117
	*(*uint8)(unsafe.Add(a, uint32(c+ae)+4)) = uint8(c7)
	a9 = -1
	if a9 < ae {
		goto aG
	}
	ba = a9
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
	goto i
J:
	if b2 == 0 {
		goto i
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	ad = b + 96
	av = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if av != 1 {
		goto aI
	}
	bB = *(*float64)(unsafe.Add(a, uint32(ad)))
	bC = float64(0)
	I = base.F64_gt(bB, bC) | base.F64_lt(bB, bC)
p:
	if I == 0 {
		goto i
	}
	goto x
aI:
	an = *(*float64)(unsafe.Add(a, uint32(ad)))
	if av&-129 == 67 {
		c4 = 0
		c5 = *(*int32)(unsafe.Add(a, _consts[1]))
		c6 = *(*int32)(unsafe.Add(a, uint32(c5+base.I32_trunc_sat_f64_u(an))))
		I = base.B2i32(c6 != c4)
		goto p
	}
	if av == 4 {
		I = base.F64_ne(an, float64(0))
		goto p
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(an) != 0)
	goto p
aG:
	ba = ae
	goto aH
y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = 118
	*(*uint8)(unsafe.Add(a, uint32(c+ag)+4)) = uint8(dc)
	bb = -1
	if bb < ag {
		goto aJ
	}
	bc = bb
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
	goto j
K:
	if b5 == 0 {
		goto j
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	af = b + 48
	aw = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if aw != 1 {
		goto aL
	}
	bF = *(*float64)(unsafe.Add(a, uint32(af)))
	bG = float64(0)
	J = base.F64_gt(bF, bG) | base.F64_lt(bF, bG)
q:
	if J == 0 {
		goto j
	}
	goto y
aL:
	ao = *(*float64)(unsafe.Add(a, uint32(af)))
	if aw&-129 == 67 {
		c9 = 0
		da = *(*int32)(unsafe.Add(a, _consts[1]))
		db = *(*int32)(unsafe.Add(a, uint32(da+base.I32_trunc_sat_f64_u(ao))))
		J = base.B2i32(db != c9)
		goto q
	}
	if aw == 4 {
		J = base.F64_ne(ao, float64(0))
		goto q
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0)
	goto q
aJ:
	bc = ag
	goto aK
z:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = 121
	*(*uint8)(unsafe.Add(a, uint32(c+ah)+4)) = uint8(dh)
	bd = -1
	if bd < ah {
		goto aM
	}
	be = bd
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	h = i
	goto b
L:
	if b8 == 0 {
		h = i
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	if L != 1 {
		goto aO
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)))
	bK = float64(0)
	K = base.F64_gt(bJ, bK) | base.F64_lt(bJ, bK)
r:
	if K == 0 {
		h = i
		goto b
	}
	goto z
aO:
	ap = *(*float64)(unsafe.Add(a, uint32(b)))
	if L&-129 == 67 {
		de = 0
		df = *(*int32)(unsafe.Add(a, _consts[1]))
		dg = *(*int32)(unsafe.Add(a, uint32(df+base.I32_trunc_sat_f64_u(ap))))
		K = base.B2i32(dg != de)
		goto r
	}
	if L == 4 {
		K = base.F64_ne(ap, float64(0))
		goto r
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0)
	goto r
aM:
	be = ah
	goto aN
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, W, F, f, aW, aX, aY, aZ, a0, X, a1, a2, a3, Y, Z, a4 int64
	var a5, aa, a6, a7, ab, ac, a8, a9, u, ba, ad, bb, i, ae, bc, bd int64
	var be, af, bf, bg, bh, ag, bi, bj, bk, ah, bl, bm, bn, bo, ai, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, G, by, bz, bA, H, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, aj, bN, bO, bP, ak, bQ, bR int64
	var bS, al, am, an, bT, bU, bV, bW, bX, bY, bZ, ao, b0, b1, I, ap int64
	var b2, b3, b4, b5 int64
	var b6, b, b7, J, b8, aq, b9, ca, cb, ar, as, cc, at, v, cd, w int32
	var x, au, p, av, aw, q, K, ce, L, N, cf, ax, ay, cg, ch, ci int32
	var cj, y, O, ck, az, l, g, cl, cm, cn, aA, n, co, cp, cq, aB int32
	var cr, cs, ct, cu, P, cv, cw, cx, z, aC, A, cy, aD, Q, cz, cA int32
	var cB, cC, cD, R, cE, cF, cG, B, cH int32
	var cI, aE, C, cJ, D, h, aF, cK, o, S, aG, aH, E, aI, aJ, e float64
	var T, cL, aK, j, d, cM, aL, aM, aN, aO, U, r, aP, aQ, s, k float64
	var cN, aR, aS, aT, aU, V, t, aV float64
	c = 0
	b6 = m.G0
	b = b6 - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b7 != 0 {
		goto w
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l3))) = W
w:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto m
	}
	if F != 7 {
		goto x
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cI) == 0 {
		goto m
	}
x:
	J = base.I32_wrap_i64(F)
	if uint32(J+-1) < 2 {
		goto n
	}
	if J == 195 {
		goto n
	}
	if J != 67 {
		goto y
	}
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	Fn896(m, b+816, b+592, b+576, b+560)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
z:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a0
	X = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = X
	aE = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aq = base.I32_wrap_i64(X)
	if aq != 72 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+base.I32_trunc_sat_f64_u(aE))))
	e = base.F64_convert_i32_u(ca)
b:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ci != 6 {
		goto B
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	Fn513(m, b+848, b+480, b+464)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+848))
	u = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if base.I32_wrap_i64(u) != 72 {
		goto f
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	if ba != 72 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	O = base.I32_trunc_sat_f64_u(T)
	ck = *(*int32)(unsafe.Add(a, uint32(y+O)+12))
	if ck != 0 {
		goto f
	}
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(O)
	cL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	az = base.I32_trunc_sat_f64_u(cL)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(az)
	if base.F64_gt(e, float64(0)) == 0 {
		goto C
	}
	l = y + az
	aK = float64(0)
	g = 0
	j = aK
	d = aK
D:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(cl) <= uint32(g) {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(cm) <= uint32(g) {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int64)(unsafe.Add(a, uint32(y+cn+g<<3)))
	if bb == 0 {
		goto g
	}
	if -1 < g {
		n = g
		goto E
	}
	if base.F64_gt(j, float64(0)) != 0 {
		goto F
	}
	aA = 0
G:
	n = aA
E:
	if 2147483646 < uint32(n) {
		goto o
	}
	if base.F64_ne(j, base.F64_convert_i32_u(n)) != 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(co) <= uint32(n) {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(cp) <= uint32(n) {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(y+cq+n<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
i:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bm
I:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
J:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = j
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ai
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	bw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	Fn1696(m, b+848, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	by = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = by
	if 1 < uint64(G+-1) {
		goto K
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto p
	}
	r = d
c:
	aD = g + 1
	if aD < g {
		goto L
	}
	Q = aD
M:
	aP = base.F64_convert_i32_s(Q)
	if base.F64_gt(e, aP) != 0 {
		g = Q
		j = aP
		d = r
		goto D
	}
C:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
N:
	m.G0 = b + 864
	return
f:
	if base.F64_gt(e, float64(0)) == 0 {
		goto O
	}
	aQ = float64(0)
	s = aQ
	k = aQ
P:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = s
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aj
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	Fn791(m, b+848, b+448, b+432)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_eq(cN, float64(0)) != 0 {
		t = k
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = s
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ak
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	Fn792(m, b+848, b+416, b+400)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = s
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	Fn1696(m, b+720, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(ao+-1) {
		goto Q
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto q
	}
	t = k
d:
	aV = base.F64_add(s, float64(1))
	if base.F64_lt(aV, e) != 0 {
		s = aV
		k = t
		goto P
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l0))) = T
	goto N
m:
	Fn1758(m, 42, 5200)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aZ
	goto z
a:
	return
A:
	if 11 < uint32(aq+-80) {
		goto R
	}
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(cb+base.I32_trunc_sat_f64_u(aE))))
	if ar != -1 {
		ay = ar
		goto S
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	as = b + 496
	C = float64(0)
	cc = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*float64)(unsafe.Add(a, uint32(as)))
	v = at + base.I32_trunc_sat_f64_u(cJ)
	cd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(at+(cd-w)+-4)))
	if x < cc {
		h = C
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < au {
		N = au
		goto r
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(as)+8))
	p = base.I32_wrap_i64(a3)
	if 83 <= p {
		goto T
	}
	q = 1
j:
	K = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < K {
		goto U
	}
	if x < w {
		h = C
		goto e
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(q)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto s
	}
	L = base.I32_trunc_sat_f64_s(D)
V:
	if L < 0 {
		h = C
		goto e
	}
	N = L
r:
	h = base.F64_convert_i32_u(N)
e:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto t
	}
	ax = base.I32_trunc_sat_f64_s(h)
W:
	ay = ax
S:
	e = base.F64_convert_i32_s(ay)
	goto b
R:
	Y = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	Fn789(m, b+848, b+544, b+528)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aF
	if base.I32_wrap_i64(aa) == 1 {
		o = aF
		goto X
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	Fn477(m, b+848, b+512)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+848))
	o = cK
X:
	S = float64(0)
	if base.F64_gt(o, S)|base.F64_lt(o, S) != 1 {
		e = S
		goto b
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		E = o
		goto Y
	}
	aG = float64(0)
	aH = base.F64_trunc(o)
	if base.F64_eq(aH, aG) != 0 {
		e = aG
		goto b
	}
	E = aH
Y:
	aI = float64(0)
	if base.F64_le(E, aI) != 0 {
		e = aI
		goto b
	}
	aJ = float64(9.007199254740991e+15)
	if base.F64_gt(E, aJ) != 0 {
		e = aJ
		goto b
	}
	e = E
	goto b
T:
	if !(85 <= uint32(p)) {
		q = 2
		goto j
	}
	if !(87 <= uint32(p)) {
		q = 4
		goto j
	}
	if p == 90 {
		goto Z
	}
	av = 8
aa:
	if p == 89 {
		goto ab
	}
	aw = av
ac:
	q = aw
	goto j
Z:
	av = 4
	goto aa
ab:
	aw = 2
	goto ac
s:
	ce = Fn1747(m, D)
	a = m.M
	L = ce
	goto V
U:
	if K*q+w <= x {
		N = K
		goto r
	}
	h = C
	goto e
t:
	cf = Fn1747(m, h)
	a = m.M
	ax = cf
	goto W
B:
	Fn1758(m, 42, 5904)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	goto i
g:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = j
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	Fn791(m, b+848, b+208, b+192)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_eq(cM, float64(0)) != 0 {
		r = d
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	Fn789(m, b+752, b+176, b+160)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto J
F:
	aA = -1
	goto G
o:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = j
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	Fn789(m, b+736, b+240, b+224)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto I
H:
	if i&4398046511104 != 0 {
		aB = b + 848
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
p:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	A = base.I32_trunc_sat_f64_u(d)
ad:
	if 2147483646 < uint32(A) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto v
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	Fn1834(m, O, A, b)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bE
ae:
	r = base.F64_add(d, float64(1))
	goto c
K:
	if G == 0 {
		r = d
		goto c
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	P = b + 64
	H = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if H != 1 {
		goto af
	}
	aN = *(*float64)(unsafe.Add(a, uint32(P)))
	aO = float64(0)
	z = base.F64_gt(aN, aO) | base.F64_lt(aN, aO)
k:
	if z == 0 {
		r = d
		goto c
	}
	goto p
af:
	U = *(*float64)(unsafe.Add(a, uint32(P)))
	if H&-129 == 67 {
		cv = 0
		cw = *(*int32)(unsafe.Add(a, _consts[1]))
		cx = *(*int32)(unsafe.Add(a, uint32(cw+base.I32_trunc_sat_f64_u(U))))
		z = base.B2i32(cx != cv)
		goto k
	}
	if H == 4 {
		z = base.F64_ne(U, float64(0))
		goto k
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(U) != 0)
	goto k
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ag
	}
	aC = 0
ah:
	A = aC
	goto ad
ag:
	aC = -1
	goto ah
v:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	Fn794(m, b+704, b+48, b+32, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto ae
L:
	Q = 2147483647
	goto M
q:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = k
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b5
	Fn793(m, b+848, b+288, b+272, b+256)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	t = base.F64_add(k, float64(1))
	goto d
Q:
	if ao == 0 {
		t = k
		goto d
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	R = b + 304
	I = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if I != 1 {
		goto ai
	}
	aT = *(*float64)(unsafe.Add(a, uint32(R)))
	aU = float64(0)
	B = base.F64_gt(aT, aU) | base.F64_lt(aT, aU)
l:
	if B == 0 {
		t = k
		goto d
	}
	goto q
ai:
	V = *(*float64)(unsafe.Add(a, uint32(R)))
	if I&-129 == 67 {
		cE = 0
		cF = *(*int32)(unsafe.Add(a, _consts[1]))
		cG = *(*int32)(unsafe.Add(a, uint32(cF+base.I32_trunc_sat_f64_u(V))))
		B = base.B2i32(cG != cE)
		goto l
	}
	if I == 4 {
		B = base.F64_ne(V, float64(0))
		goto l
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto l
}
func Fn658(m *base.Module) int32 {
	b := m.M
	var ai, a, h, aj, i, j, k, f, d, ak, al, am, c, g, l, n int32
	var o, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, p int32
	var q, r, s, t, u, e, aD, v, w, x, y, aE, aF, z, A, B int64
	var C, aG, aH, D, E, F, G, aI, aJ, H, I, J, K, aK, aL, L int64
	var N, O, P, aM, aN, Q, R, S, T, aO, aP, U, V, W, X, aQ int64
	var aR, Y, Z, aa, ab, aS, aT, ac, ad, aU, aV, aW, aX, ae, af, aY int64
	var aZ, a0, a1, ag, ah, a2, a3, a4, a5 int64
	_ = ay
	ai = m.G0
	a = ai - 992
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[91]))
	if h != 0 {
		p = h
		goto b
	}
	aj = *(*int32)(unsafe.Add(b, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[19]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[20])))
	ak = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[21])))
	if uint32(ak) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[20]))) = d + k
	al = *(*int32)(unsafe.Add(b, _consts[22]))
	*(*uint8)(unsafe.Add(b, uint32(al+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = aj + c
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 281474978283520
	l = c + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(b, _consts[91])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(c)
	q = 4676232848535977984
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = q
	r = 4678203173372952576
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = u
	aD = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	Fn649(m, a+912, a+576, a+560, a+544, a+528, 3)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = 4675509369884901376
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = w
	x = 4678200974349697024
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	aE = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aF
	Fn646(m, a+912, a+512, a+496, a+480, 10)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = A
	B = 4678199874838069248
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = C
	aG = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aH
	Fn646(m, a+912, a+464, a+448, a+432, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = E
	F = 4678202073861324800
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = G
	aI = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aJ
	Fn646(m, a+912, a+416, a+400, a+384, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = 4676233948047605760
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = I
	J = 4678197675814813696
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = K
	aK = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aL
	Fn646(m, a+912, a+368, a+352, a+336, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = 4676236147070861312
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = N
	O = 4678196576303185920
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = P
	aM = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aN
	Fn646(m, a+912, a+320, a+304, a+288, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = 4676165778326683648
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = R
	S = 4678198775326441472
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = T
	aO = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aP
	Fn646(m, a+912, a+272, a+256, a+240, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	U = 4676174574419705856
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = V
	W = 4678205372396208128
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = X
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	Fn646(m, a+912, a+224, a+208, a+192, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Y = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Z
	aa = 4678204272884580352
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ab
	aS = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aT
	Fn646(m, a+912, a+176, a+160, a+144, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ac = 4678195476791558144
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	aU = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aV
	aW = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aW
	aX = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aX
	Fn646(m, a+912, a+128, a+112, a+96, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = 4625196817309499392
	ax = *(*int32)(unsafe.Add(b, _consts[95]))
	if ax != 0 {
		goto g
	}
	ay = Fn657(m)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ae
	af = 4678102018303197184
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = af
	aY = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ae
	Fn646(m, a+912, a+80, a+64, a+48, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ag = 4674633059117563904
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ah
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a3
	a4 = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a4
	a5 = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a5
	Fn646(m, a+912, a+32, a+16, a, 2)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, _consts[91]))
	p = aC
b:
	m.G0 = a + 992
	return p
c:
	am = Fn1760(m, k, j)
	b = m.M
	c = am
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bW, b, bX, bY, x, P, au, i, y, Q, av, aw, ax, ay, n, R int32
	var az, S, aA, aB, aC, aD, z, T, o, aE, aF, aG, U, V, aH, aI int32
	var aJ, aK, aL, W, aM, A, aN, bZ, aO, X, B, b0, aP, Y, aQ, aR int32
	var p, aS, aT, g, d, c, e, C, b1, Z, q, aU, aV, aW, aX, D int32
	var aY, b2, b3, aZ, a0, r, aa, b4, a1, b5, a2, a3, b6, a4, E, b7 int32
	var ab, ac, F, a5, a6, b8, G, ad, H, b9, a7, s, a8, a9, ca, ba int32
	var bb, cb, bc, ae, cc, cd, bd, af, be, bf, t, bg, ce, cf, ag, ah int32
	var ai, cg, bh, ch, j, ci, bi, cj, ck, cl, I, aj, cm, cn, bj, bk int32
	var bl, bm, bn, J, co, ak, al, cp, bo, bp, cq, K, bq, cr, br, bs int32
	var cs, bt, bu, am, bv, ct, an, cu, cv, cw, L, cx, cy, cz, cA, cB int32
	var cC, cD, N, u, bw, cE, cF, cG, cH, cI, bx, cJ, cK, cL, cM, cN int32
	var v, k, by, bz, cO, bA, bB, bC, cP, bD, bE, cQ, bF, bG, cR, cS int32
	var cT, bH, cU, cV, ao, cW, cX, cY, ap, cZ, c0, bI, c1, c2, c3, c4 int32
	var c5 int32
	var c6, c7, c8, c9, h, bJ, bK, da, db, dc, dd, bL, bM, de, df, bN int64
	var dg, dh, di, bO, dj, dk, bP, dl, dm, aq, dn, do, dp, dq, dr, ds int64
	var dt, du, ar, dv, dw, bQ int64
	var f, as, dx, w, l, bR, bS, bT, bU, at, dy, O, bV float64
	_ = cK
	bW = m.G0
	b = bW - 272
	m.G0 = b
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto u
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	Fn797(m, b+256, b+208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c9
u:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(h)
	if x == 5 {
		g = 0
		goto i
	}
	P = base.I32_trunc_sat_f64_u(f)
	au = 2147483647
	if uint32(P) < uint32(au) {
		goto v
	}
	i = au
w:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(y+P)))
	if x != 67 {
		goto x
	}
	av = 1
	aw = Q << (uint(av) % 32)
	if av <= aw {
		goto y
	}
	p = 374761393
f:
	aS = (int32(uint32(p)>>15) ^ p) * -2048144777
	aT = (int32(uint32(aS)>>13) ^ aS) * -1028477379
	g = int32(uint32(aT)>>16) ^ aT
i:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(as)
	if d == 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + d
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if C != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = b1 * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = Z + q
	if x != 5 {
		goto A
	}
	if Z < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(f)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto B
	}
	aX = aW
C:
	D = q
D:
	aY = c + D
	b2 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if b2 != aX {
		goto E
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if b3&255 == 5 {
		j = D
		goto d
	}
E:
	aZ = D + 20
	if aZ < aU {
		D = aZ
		goto D
	}
a:
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	bv = base.I32_wrap_i64(bO)
	if bv == 7 {
		goto j
	}
	if bv != 33 {
		goto F
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	Fn501(m, b+256, b+64)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(bP+-1) {
		goto G
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+256))
	bS = float64(0)
	O = base.F64_convert_i32_u(base.F64_gt(bR, bS) | base.F64_lt(bR, bS) ^ 1)
g:
	if base.F64_ne(O, float64(0)) != 0 {
		goto H
	}
I:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = Fn502(m, b+16, b, g, 10)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	v = cB
	k = cC
k:
	by = v + d
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if cO != 0 {
		goto J
	}
	bA = v + bz + k*20
	*(*uint8)(unsafe.Add(a, uint32(bA)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(bA)+8)) = bV
K:
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cP = 0
	bD = *(*int32)(unsafe.Add(a, _consts[38]))
	if bD == cP {
		goto b
	}
	bE = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bD) {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[40]))
	bF = int32(uint32(d) >> 5)
	bG = cQ + bF&134217472 + bF&224
	dv = *(*int64)(unsafe.Add(a, uint32(bG)))
	dw = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	if dv&(int64(1)<<(uint(base.I64_extend_i32_u(bE))%64))&(dw^-1) == 0 {
		goto M
	}
L:
	cR = *(*int32)(unsafe.Add(a, _consts[39]))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(d)>>9)))) = uint8(cS)
M:
	cT = *(*int32)(unsafe.Add(a, _consts[22]))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(cT+bE))))
	if bH == 7 {
		goto b
	}
	if bH == 246 {
		goto b
	}
	cU = 7
	cV = *(*int32)(unsafe.Add(a, _consts[98]))
	ao = int32(uint32(d) >> 13)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+ao))))
	switch cW + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
b:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	m.G0 = b + 272
	return
c:
	return
v:
	i = P
	goto w
x:
	W = Q + i
	if Q < 4 {
		X = 374761393
		B = i
		goto P
	}
	aM = 374761393
	A = i
Q:
	aN = A + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	aO = base.I32_rotl(bZ*-1028477379+aM, int32(17)) * 668265263
	if A+8 <= W {
		aM = aO
		A = aN
		goto Q
	}
	X = aO
	B = aN
P:
	if W == B {
		Y = X
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	aP = -1
	Y = base.I32_rotl(b0&int32(int64(aP<<(uint((W-B)<<3)%32))^int64(aP))*-1028477379+X, int32(17)) * 668265263
R:
	aQ = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	aR = (int32(uint32(aQ)>>13) ^ aQ) * -1028477379
	g = int32(uint32(aR)>>16) ^ aR
	goto i
y:
	ax = aw + i
	ay = 0
	n = i + 2
	R = ay
	az = ay
	S = 374761393
S:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(y+n+2))))
	aB = int32(int64(aA&255<<(uint(R)%32)) | int64(az))
	aC = R + 8
	if aC != 32 {
		z = aC
		T = aB
		o = S
		goto T
	}
	aD = 0
	z = aD
	T = aD
	o = base.I32_rotl(aB*-1028477379+S, int32(17)) * 668265263
T:
	aE = int32(uint32(aA) >> 8)
	if aE == 0 {
		U = z
		V = T
		goto U
	}
	aF = int32(int64(aE<<(uint(z)%32)) | int64(T))
	aG = z + 8
	if aG == 32 {
		goto V
	}
	U = aG
	V = aF
U:
	if ax <= n {
		goto W
	}
	aJ = U
	aK = V
	aL = o
X:
	n = n + 2
	R = aJ
	az = aK
	S = aL
	goto S
W:
	if U == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(V*-1028477379+o, int32(17)) * 668265263
	goto f
V:
	aH = base.I32_rotl(aF*-1028477379+o, int32(17)) * 668265263
	aI = 0
	if n < ax {
		aJ = aI
		aK = aI
		aL = aH
		goto X
	}
	p = aH
	goto f
l:
	Fn1758(m, 42, 7616)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1758(m, 42, 7560)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = N + -1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bw != 0 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20+16))))
	if cF&2 != 0 {
		goto m
	}
	goto l
Z:
	N = aj + 1
	goto e
n:
	if am != 0 {
		N = am
		goto e
	}
	goto a
o:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aa
	}
	bt = 2147483647
ab:
	if base.F64_ne(l, l) != 0 {
		goto ac
	}
	bu = bt
ad:
	am = bu
	goto n
z:
	if x != 5 {
		goto ae
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bi == 0 {
		goto a
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[82]))
	cl = *(*int32)(unsafe.Add(a, uint32(c+ck+C*24)+8))
	I = cl + c + 17
	aj = cj
af:
	cm = *(*int32)(unsafe.Add(a, uint32(I+-5)))
	if cm != base.I32_trunc_sat_f64_u(f) {
		goto ag
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cn&255 == 5 {
		goto Z
	}
ag:
	bj = aj + 1
	if bi != bj {
		I = I + 12
		aj = bj
		goto af
	}
	goto a
d:
	if j == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-ci), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto o
	}
	am = base.I32_trunc_sat_f64_s(l)
	goto n
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&8 != 0 {
		goto ah
	}
	if Z < 1 {
		goto a
	}
	r = q
ai:
	aa = c + r
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b4 != g {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if a1 == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto d
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(aa+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	da = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
	b5 = Fn1850(m, b+112, b+96)
	a = m.M
	if b5 != 0 {
		j = r
		goto d
	}
aj:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto ai
	}
	goto a
B:
	aX = aV
	goto C
ah:
	if a0&32 == 0 {
		goto ak
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	a3 = b + 256
	b6 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = *(*float64)(unsafe.Add(a, uint32(b+160)))
	E = a4 + base.I32_trunc_sat_f64_u(dx)
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ab = a4 + b7
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+19)))
	F = ac & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = int32(1) << (uint(ac) % 32)
	if a6 < 16 {
		G = b6
		goto p
	}
	if 15 < uint32(F) {
		goto al
	}
	w = base.F64_convert_i32_u(int32(5) << (uint(F) % 32))
am:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	G = base.I32_trunc_sat_f64_s(w)
p:
	ad = int32(int64(ab) + int64(int32(20)<<(uint(ac)%32)))
	if G == 0 {
		goto an
	}
	base.MemoryFill(m, ad, int32(0), G)
an:
	if a5 < 1 {
		goto ao
	}
	H = 0
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab+H*20)))
	a7 = b9
aq:
	s = a7 & int32(int64(int32(2)<<(uint(F)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ar
	}
	a8 = 2
	a9 = ad + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ca != 0 {
		goto r
	}
	ba = H + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	ae = ba
as:
	if ae != a5 {
		H = ae
		goto ap
	}
ao:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = bL
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = bL
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	cd = cc & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(cd)
ak:
	bd = c + q
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(af)%32)))
	bf = g
at:
	t = bf & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if int32(1)<<(uint(af)%32) < 32769 {
		goto au
	}
	bg = 2
	ce = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ag = ce
av:
	if ag == 0 {
		goto a
	}
	ah = q + -20 + ag*20
	ai = c + ah
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cg != g {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bh == base.I32_trunc_sat_f64_u(f) {
		j = ah
		goto d
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	de = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = df
	ch = Fn1850(m, b+144, b+128)
	a = m.M
	if ch != 0 {
		j = ah
		goto d
	}
aw:
	bf = t + 1
	goto at
q:
	b8 = Fn1747(m, w)
	a = m.M
	G = b8
	goto p
al:
	w = base.F64_convert_i32_s(int32(10) << (uint(F) % 32))
	goto am
ax:
	bc = H + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	ae = bc
	goto as
r:
	a7 = s + 1
	goto aq
ar:
	bb = ad + s>>3*20 + s<<1&14
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if cb == 0 {
		goto ax
	}
	goto r
au:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ag = cf
	goto av
ae:
	if C == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[82]))
	bl = C * 24
	bm = bk + bl
	bn = c + bm
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(J) {
		goto ay
	}
	if J == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ak = c + co + 8
	al = 0
az:
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cp == g {
		goto aA
	}
	bo = al + 1
	if J != bo {
		ak = ak + 12
		al = bo
		goto az
	}
	goto a
s:
	cr = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cr + K*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(f) {
		N = K
		goto e
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	dg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	cs = Fn1850(m, b+192, b+176)
	a = m.M
	if cs == 0 {
		goto a
	}
	N = K
	goto e
aA:
	K = al + 1
	bq = bk
	goto s
ay:
	bp = Fn942(m, bm, J, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[82]))
	K = bp
	bq = cq
	goto s
aa:
	bt = -2147483648
	goto ab
ac:
	bu = 0
	goto ad
j:
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+base.I32_trunc_sat_f64_u(dy))+4)))
	O = base.F64_convert_i32_u(cA & 1)
	goto g
F:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do
	Fn797(m, b+240, b+32)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cy != 7 {
		goto I
	}
	goto j
G:
	if base.B2i32(bP == 0) != 0 {
		O = base.F64_convert_i32_u(int32(1))
		goto g
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	an = b + 48
	aq = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aq != 1 {
		goto aB
	}
	bT = *(*float64)(unsafe.Add(a, uint32(an)))
	bU = float64(0)
	L = base.F64_gt(bT, bU) | base.F64_lt(bT, bU)
h:
	O = base.F64_convert_i32_u(base.B2i32(L == 0))
	goto g
aB:
	at = *(*float64)(unsafe.Add(a, uint32(an)))
	if aq&-129 == 67 {
		cu = 0
		cv = *(*int32)(unsafe.Add(a, _consts[1]))
		cw = *(*int32)(unsafe.Add(a, uint32(cv+base.I32_trunc_sat_f64_u(at))))
		L = base.B2i32(cw != cu)
		goto h
	}
	if aq == 4 {
		L = base.F64_ne(at, float64(0))
		goto h
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto h
m:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cJ&16 == 0 {
		goto aC
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = cL + 1
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = 10
	*(*uint8)(unsafe.Add(a, uint32(c+cM+u*20)+16)) = uint8(cN)
	v = c
	k = u
	goto k
Y:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[82]))
	cI = *(*int32)(unsafe.Add(a, uint32(c+cH+bw*24)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+cI+u*12+16))))
	if bx&2 == cG {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = as
	if bx == 10 {
		v = c
		k = u
		goto k
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	Fn503(m, b+256, b+80)
	a = m.M
	goto m
J:
	bB = v + bz
	bC = k << 3
	*(*float64)(unsafe.Add(a, uint32(bB+bC+k&-8+8))) = bV
	*(*uint8)(unsafe.Add(a, uint32(bB+k+bC&-64))) = uint8(ar)
	goto K
t:
	c3 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(d)>>4)))) = uint8(cU)
	goto b
O:
	if d&8191 != 0 {
		goto b
	}
	goto t
N:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[99]))
	ap = cY + ao*12
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if cZ&8 == cX {
		bI = ao
		goto aD
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bI = c0
aD:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	c2 = base.I32_rem_u_s(d-bI<<13, c1)
	if c2 == 0 {
		goto t
	}
	goto b
	goto b
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bW, b, bX, bY, x, P, au, i, y, Q, av, aw, ax, ay, n, R int32
	var az, S, aA, aB, aC, aD, z, T, o, aE, aF, aG, U, V, aH, aI int32
	var aJ, aK, aL, W, aM, A, aN, bZ, aO, X, B, b0, aP, Y, aQ, aR int32
	var p, aS, aT, g, d, c, e, C, b1, Z, q, aU, aV, aW, aX, D int32
	var aY, b2, b3, aZ, a0, r, aa, b4, a1, b5, a2, a3, b6, a4, E, b7 int32
	var ab, ac, F, a5, a6, b8, G, ad, H, b9, a7, s, a8, a9, ca, ba int32
	var bb, cb, bc, ae, cc, cd, bd, af, be, bf, t, bg, ce, cf, ag, ah int32
	var ai, cg, bh, ch, j, ci, bi, cj, ck, cl, I, aj, cm, cn, bj, bk int32
	var bl, bm, bn, J, co, ak, al, cp, bo, bp, cq, K, bq, cr, br, bs int32
	var cs, bt, bu, am, bv, ct, an, cu, cv, cw, L, cx, cy, cz, cA, cB int32
	var cC, cD, N, u, bw, cE, cF, cG, cH, cI, bx, cJ, cK, cL, cM, cN int32
	var v, k, by, bz, cO, bA, bB, bC, cP, bD, bE, cQ, bF, bG, cR, cS int32
	var cT, bH, cU, cV, ao, cW, cX, cY, ap, cZ, c0, bI, c1, c2, c3, c4 int32
	var c5 int32
	var c6, c7, c8, c9, h, bJ, bK, da, db, dc, dd, bL, bM, de, df, bN int64
	var dg, dh, di, bO, dj, dk, bP, dl, dm, aq, dn, do, dp, dq, dr, ds int64
	var dt, du, ar, dv, dw, bQ int64
	var f, as, dx, w, l, bR, bS, bT, bU, at, dy, O, bV float64
	_ = cK
	bW = m.G0
	b = bW - 272
	m.G0 = b
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto u
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	Fn797(m, b+256, b+208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c9
u:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(h)
	if x == 5 {
		g = 0
		goto i
	}
	P = base.I32_trunc_sat_f64_u(f)
	au = 2147483647
	if uint32(P) < uint32(au) {
		goto v
	}
	i = au
w:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(y+P)))
	if x != 67 {
		goto x
	}
	av = 1
	aw = Q << (uint(av) % 32)
	if av <= aw {
		goto y
	}
	p = 374761393
f:
	aS = (int32(uint32(p)>>15) ^ p) * -2048144777
	aT = (int32(uint32(aS)>>13) ^ aS) * -1028477379
	g = int32(uint32(aT)>>16) ^ aT
i:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(as)
	if d == 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + d
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if C != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = b1 * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = Z + q
	if x != 5 {
		goto A
	}
	if Z < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(f)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto B
	}
	aX = aW
C:
	D = q
D:
	aY = c + D
	b2 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if b2 != aX {
		goto E
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if b3&255 == 5 {
		j = D
		goto d
	}
E:
	aZ = D + 20
	if aZ < aU {
		D = aZ
		goto D
	}
a:
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	bv = base.I32_wrap_i64(bO)
	if bv == 7 {
		goto j
	}
	if bv != 33 {
		goto F
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	Fn501(m, b+256, b+64)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(bP+-1) {
		goto G
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+256))
	bS = float64(0)
	O = base.F64_convert_i32_u(base.F64_gt(bR, bS) | base.F64_lt(bR, bS) ^ 1)
g:
	if base.F64_ne(O, float64(0)) != 0 {
		goto H
	}
I:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = Fn502(m, b+16, b, g, 14)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	v = cB
	k = cC
k:
	by = v + d
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if cO != 0 {
		goto J
	}
	bA = v + bz + k*20
	*(*uint8)(unsafe.Add(a, uint32(bA)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(bA)+8)) = bV
K:
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cP = 0
	bD = *(*int32)(unsafe.Add(a, _consts[38]))
	if bD == cP {
		goto b
	}
	bE = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bD) {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[40]))
	bF = int32(uint32(d) >> 5)
	bG = cQ + bF&134217472 + bF&224
	dv = *(*int64)(unsafe.Add(a, uint32(bG)))
	dw = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	if dv&(int64(1)<<(uint(base.I64_extend_i32_u(bE))%64))&(dw^-1) == 0 {
		goto M
	}
L:
	cR = *(*int32)(unsafe.Add(a, _consts[39]))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(d)>>9)))) = uint8(cS)
M:
	cT = *(*int32)(unsafe.Add(a, _consts[22]))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(cT+bE))))
	if bH == 7 {
		goto b
	}
	if bH == 246 {
		goto b
	}
	cU = 7
	cV = *(*int32)(unsafe.Add(a, _consts[98]))
	ao = int32(uint32(d) >> 13)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+ao))))
	switch cW + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
b:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	m.G0 = b + 272
	return
c:
	return
v:
	i = P
	goto w
x:
	W = Q + i
	if Q < 4 {
		X = 374761393
		B = i
		goto P
	}
	aM = 374761393
	A = i
Q:
	aN = A + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	aO = base.I32_rotl(bZ*-1028477379+aM, int32(17)) * 668265263
	if A+8 <= W {
		aM = aO
		A = aN
		goto Q
	}
	X = aO
	B = aN
P:
	if W == B {
		Y = X
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	aP = -1
	Y = base.I32_rotl(b0&int32(int64(aP<<(uint((W-B)<<3)%32))^int64(aP))*-1028477379+X, int32(17)) * 668265263
R:
	aQ = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	aR = (int32(uint32(aQ)>>13) ^ aQ) * -1028477379
	g = int32(uint32(aR)>>16) ^ aR
	goto i
y:
	ax = aw + i
	ay = 0
	n = i + 2
	R = ay
	az = ay
	S = 374761393
S:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(y+n+2))))
	aB = int32(int64(aA&255<<(uint(R)%32)) | int64(az))
	aC = R + 8
	if aC != 32 {
		z = aC
		T = aB
		o = S
		goto T
	}
	aD = 0
	z = aD
	T = aD
	o = base.I32_rotl(aB*-1028477379+S, int32(17)) * 668265263
T:
	aE = int32(uint32(aA) >> 8)
	if aE == 0 {
		U = z
		V = T
		goto U
	}
	aF = int32(int64(aE<<(uint(z)%32)) | int64(T))
	aG = z + 8
	if aG == 32 {
		goto V
	}
	U = aG
	V = aF
U:
	if ax <= n {
		goto W
	}
	aJ = U
	aK = V
	aL = o
X:
	n = n + 2
	R = aJ
	az = aK
	S = aL
	goto S
W:
	if U == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(V*-1028477379+o, int32(17)) * 668265263
	goto f
V:
	aH = base.I32_rotl(aF*-1028477379+o, int32(17)) * 668265263
	aI = 0
	if n < ax {
		aJ = aI
		aK = aI
		aL = aH
		goto X
	}
	p = aH
	goto f
l:
	Fn1758(m, 42, 39240)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1758(m, 42, 39184)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = N + -1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bw != 0 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20+16))))
	if cF&2 != 0 {
		goto m
	}
	goto l
Z:
	N = aj + 1
	goto e
n:
	if am != 0 {
		N = am
		goto e
	}
	goto a
o:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aa
	}
	bt = 2147483647
ab:
	if base.F64_ne(l, l) != 0 {
		goto ac
	}
	bu = bt
ad:
	am = bu
	goto n
z:
	if x != 5 {
		goto ae
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bi == 0 {
		goto a
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[82]))
	cl = *(*int32)(unsafe.Add(a, uint32(c+ck+C*24)+8))
	I = cl + c + 17
	aj = cj
af:
	cm = *(*int32)(unsafe.Add(a, uint32(I+-5)))
	if cm != base.I32_trunc_sat_f64_u(f) {
		goto ag
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cn&255 == 5 {
		goto Z
	}
ag:
	bj = aj + 1
	if bi != bj {
		I = I + 12
		aj = bj
		goto af
	}
	goto a
d:
	if j == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-ci), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto o
	}
	am = base.I32_trunc_sat_f64_s(l)
	goto n
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&8 != 0 {
		goto ah
	}
	if Z < 1 {
		goto a
	}
	r = q
ai:
	aa = c + r
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b4 != g {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if a1 == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto d
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(aa+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	da = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
	b5 = Fn1850(m, b+112, b+96)
	a = m.M
	if b5 != 0 {
		j = r
		goto d
	}
aj:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto ai
	}
	goto a
B:
	aX = aV
	goto C
ah:
	if a0&32 == 0 {
		goto ak
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	a3 = b + 256
	b6 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = *(*float64)(unsafe.Add(a, uint32(b+160)))
	E = a4 + base.I32_trunc_sat_f64_u(dx)
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ab = a4 + b7
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+19)))
	F = ac & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = int32(1) << (uint(ac) % 32)
	if a6 < 16 {
		G = b6
		goto p
	}
	if 15 < uint32(F) {
		goto al
	}
	w = base.F64_convert_i32_u(int32(5) << (uint(F) % 32))
am:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	G = base.I32_trunc_sat_f64_s(w)
p:
	ad = int32(int64(ab) + int64(int32(20)<<(uint(ac)%32)))
	if G == 0 {
		goto an
	}
	base.MemoryFill(m, ad, int32(0), G)
an:
	if a5 < 1 {
		goto ao
	}
	H = 0
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab+H*20)))
	a7 = b9
aq:
	s = a7 & int32(int64(int32(2)<<(uint(F)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ar
	}
	a8 = 2
	a9 = ad + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ca != 0 {
		goto r
	}
	ba = H + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	ae = ba
as:
	if ae != a5 {
		H = ae
		goto ap
	}
ao:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = bL
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = bL
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	cd = cc & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(cd)
ak:
	bd = c + q
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(af)%32)))
	bf = g
at:
	t = bf & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if int32(1)<<(uint(af)%32) < 32769 {
		goto au
	}
	bg = 2
	ce = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ag = ce
av:
	if ag == 0 {
		goto a
	}
	ah = q + -20 + ag*20
	ai = c + ah
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cg != g {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bh == base.I32_trunc_sat_f64_u(f) {
		j = ah
		goto d
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	de = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = df
	ch = Fn1850(m, b+144, b+128)
	a = m.M
	if ch != 0 {
		j = ah
		goto d
	}
aw:
	bf = t + 1
	goto at
q:
	b8 = Fn1747(m, w)
	a = m.M
	G = b8
	goto p
al:
	w = base.F64_convert_i32_s(int32(10) << (uint(F) % 32))
	goto am
ax:
	bc = H + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	ae = bc
	goto as
r:
	a7 = s + 1
	goto aq
ar:
	bb = ad + s>>3*20 + s<<1&14
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if cb == 0 {
		goto ax
	}
	goto r
au:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ag = cf
	goto av
ae:
	if C == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[82]))
	bl = C * 24
	bm = bk + bl
	bn = c + bm
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(J) {
		goto ay
	}
	if J == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ak = c + co + 8
	al = 0
az:
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cp == g {
		goto aA
	}
	bo = al + 1
	if J != bo {
		ak = ak + 12
		al = bo
		goto az
	}
	goto a
s:
	cr = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cr + K*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(f) {
		N = K
		goto e
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	dg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	cs = Fn1850(m, b+192, b+176)
	a = m.M
	if cs == 0 {
		goto a
	}
	N = K
	goto e
aA:
	K = al + 1
	bq = bk
	goto s
ay:
	bp = Fn942(m, bm, J, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[82]))
	K = bp
	bq = cq
	goto s
aa:
	bt = -2147483648
	goto ab
ac:
	bu = 0
	goto ad
j:
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+base.I32_trunc_sat_f64_u(dy))+4)))
	O = base.F64_convert_i32_u(cA & 1)
	goto g
F:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do
	Fn797(m, b+240, b+32)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cy != 7 {
		goto I
	}
	goto j
G:
	if base.B2i32(bP == 0) != 0 {
		O = base.F64_convert_i32_u(int32(1))
		goto g
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	an = b + 48
	aq = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aq != 1 {
		goto aB
	}
	bT = *(*float64)(unsafe.Add(a, uint32(an)))
	bU = float64(0)
	L = base.F64_gt(bT, bU) | base.F64_lt(bT, bU)
h:
	O = base.F64_convert_i32_u(base.B2i32(L == 0))
	goto g
aB:
	at = *(*float64)(unsafe.Add(a, uint32(an)))
	if aq&-129 == 67 {
		cu = 0
		cv = *(*int32)(unsafe.Add(a, _consts[1]))
		cw = *(*int32)(unsafe.Add(a, uint32(cv+base.I32_trunc_sat_f64_u(at))))
		L = base.B2i32(cw != cu)
		goto h
	}
	if aq == 4 {
		L = base.F64_ne(at, float64(0))
		goto h
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto h
m:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cJ&16 == 0 {
		goto aC
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = cL + 1
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cM+u*20)+16)) = uint8(cN)
	v = c
	k = u
	goto k
Y:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[82]))
	cI = *(*int32)(unsafe.Add(a, uint32(c+cH+bw*24)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+cI+u*12+16))))
	if bx&2 == cG {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = as
	if bx == 14 {
		v = c
		k = u
		goto k
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	Fn503(m, b+256, b+80)
	a = m.M
	goto m
J:
	bB = v + bz
	bC = k << 3
	*(*float64)(unsafe.Add(a, uint32(bB+bC+k&-8+8))) = bV
	*(*uint8)(unsafe.Add(a, uint32(bB+k+bC&-64))) = uint8(ar)
	goto K
t:
	c3 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(d)>>4)))) = uint8(cU)
	goto b
O:
	if d&8191 != 0 {
		goto b
	}
	goto t
N:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[99]))
	ap = cY + ao*12
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if cZ&8 == cX {
		bI = ao
		goto aD
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bI = c0
aD:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	c2 = base.I32_rem_u_s(d-bI<<13, c1)
	if c2 == 0 {
		goto t
	}
	goto b
	goto b
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, bo, b, F, ar, c, v, as, L, at, N, O, au, bp, av, aw int32
	var X, P, bq, br, bs, bt, h, ax, ay, Q, az, bu, G, aA, w, bv int32
	var bw, bx, aB, by, aC, Y, bz, i, aD, j, aE, e, bA, bB, aF, bC int32
	var bD, H, bE, bF, bG, aG, bH, aH, k, bI, bJ, aI, aJ, Z, d, x int32
	var bK, bL, bM, aK, bN, bO, bP, aL, aM, bQ, R, bR, aN, aa, aO, aP int32
	var aQ, bS, aR, I, bT, bU, bV, aS, bW, bX, bY, aT, bZ, b0, aU, b1 int32
	var S, b2, aV, ab, aW, aX, aY, b3, aZ, b4, a0, a1, ac int32
	var T, a2, ad, l, a3, b5, b6, b7, b8, n, b9, ae, o, a4, ca, cb int64
	var cc, cd, p, ce, cf, cg, y, a5, ch, ci, cj, af, q, ck, f, r int64
	var a6, z, a7, cl, a8, ag, s, cm, A, t, a9, cn, co, cp, ba, cq int64
	var cr, cs, ct, bb, cu, cv, U, cw, J, cx, bc, bd, be, cy, cz, bf int64
	var cA, cB, cC, bg int64
	var cD, cE, V, ah, cF, B, bh, ai, aj, cG, C, ak, cH, D, bi, bj float64
	var u, al, cI, g, bk, am, an, ao, cJ, E, bl, cK, W, bm, ap, aq float64
	var bn float64
	_, _, _, _ = bQ, bR, b1, b2
	K = 0
	T = 0
	bo = m.G0
	b = bo - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	cD = *(*float64)(unsafe.Add(a, _consts[100]))
	F = base.I32_trunc_sat_f64_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(F)
	cE = *(*float64)(unsafe.Add(a, _consts[101]))
	ar = base.I32_trunc_sat_f64_u(cE)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ar)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	v = c + ar
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if K < as {
		goto C
	}
	L = K
D:
	at = 4
	if at < L {
		goto E
	}
	N = at
F:
	if 16777217 <= L {
		goto G
	}
	O = N << 3
	au = O + 16
	if uint32(au) < 8193 {
		goto H
	}
	bp = Fn1760(m, au, 72)
	a = m.M
	h = bp
m:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = ay + h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	az = h + 16
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	if O == ax {
		goto I
	}
	base.MemoryFill(m, ay+az, int32(0), O)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(h)
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if bu == 0 {
		goto J
	}
	G = K
	V = float64(0)
K:
	if -1 < G {
		w = G
		goto L
	}
	if base.F64_gt(V, float64(0)) != 0 {
		goto M
	}
	aA = 0
N:
	w = aA
L:
	if 2147483646 < uint32(w) {
		goto n
	}
	if base.F64_ne(V, base.F64_convert_i32_u(w)) != 0 {
		goto n
	}
	ah = float64(0)
	ad = 0
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bv) <= uint32(w) {
		B = ah
		n = ad
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bw) <= uint32(w) {
		B = ah
		n = ad
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bx+w<<3)))
	if l == 0 {
		B = ah
		n = ad
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto O
	}
	B = base.F64_reinterpret_i64(l)
	n = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	Fn1842(m, b+528, h, b+288)
	a = m.M
	aC = G + 1
	if aC < G {
		goto P
	}
	Y = aC
Q:
	bh = base.F64_convert_i32_s(Y)
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(bh, base.F64_convert_i32_u(bz)) != 0 {
		G = Y
		V = bh
		goto K
	}
J:
	i = c + F
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD == 0 {
		goto o
	}
	j = c + h
	aE = aD
	ai = float64(0)
	e = 0
R:
	if e == 2147483647 {
		goto p
	}
	if base.F64_ne(ai, base.F64_convert_i32_u(e)) != 0 {
		goto p
	}
	aj = float64(0)
	ae = 0
	if uint32(aE) <= uint32(e) {
		C = aj
		p = ae
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bA) <= uint32(e) {
		C = aj
		p = ae
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bB+e<<3)))
	if o == 0 {
		C = aj
		p = ae
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto S
	}
	C = base.F64_reinterpret_i64(o)
	p = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ce = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	bD = Fn1850(m, b+240, b+224)
	a = m.M
	if bD == 0 {
		goto a
	}
	H = e + 2
	if H == 2147483647 {
		goto T
	}
	ak = float64(0)
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bE) <= uint32(H) {
		D = ak
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bF) <= uint32(H) {
		D = ak
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+bG+H<<3)))
	if y == 0 {
		D = ak
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto U
	}
	D = base.F64_reinterpret_i64(y)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	aH = base.I32_trunc_sat_f64_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aH)
	k = c + aH
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = base.F64_convert_i32_u(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = base.F64_convert_i32_u(bJ)
	if base.F64_lt(bi, bj) != 0 {
		goto V
	}
	u = bj
W:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Z = base.I32_trunc_sat_f64_s(u)
X:
	if Z < 2 {
		goto b
	}
	d = 0
	x = c
Y:
	al = float64(0)
	af = 0
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bK) <= uint32(d) {
		g = al
		f = af
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bL) <= uint32(d) {
		g = al
		f = af
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = *(*int64)(unsafe.Add(a, uint32(x+bM)))
	if q == 0 {
		g = al
		f = af
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto Z
	}
	g = base.F64_reinterpret_i64(q)
	f = 1
g:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bN) <= uint32(d) {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bO) <= uint32(d) {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int64)(unsafe.Add(a, uint32(x+bP)))
	if r == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(r) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	cl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	bk = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aM = Fn1863(m, b+176, b+160)
	a = m.M
	if aM != 2 {
		aR = aM
		goto r
	}
	bQ = base.B2i32(base.I32_wrap_i64(z) == 2)
	if base.I32_wrap_i64(z) == 2 {
		goto ab
	}
	am = bk
ac:
	R = base.I32_wrap_i64(f)
	bR = base.B2i32(R == 2)
	if R == 2 {
		goto ad
	}
	an = g
ae:
	if base.I32_wrap_i64(z) == 2 {
		goto af
	}
	a8 = z
ag:
	aN = base.I32_wrap_i64(a8)
	if R == 2 {
		goto ah
	}
	aa = R
ai:
	if aa&-129 != 67 {
		goto s
	}
	if aN != 1 {
		goto s
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto b
	}
	aO = base.I32_trunc_sat_f64_u(an)
	if aO != 0 {
		aQ = aO
		goto t
	}
u:
	I = d + 1
	if d == 2147483646 {
		goto aj
	}
	ao = float64(0)
	ag = 0
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bT) <= uint32(I) {
		E = ao
		A = ag
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bU) <= uint32(I) {
		E = ao
		A = ag
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int64)(unsafe.Add(a, uint32(x+bV+8)))
	if s == 0 {
		E = ao
		A = ag
		goto h
	}
	if 18444492273895866367 < uint64(s) {
		goto ak
	}
	E = base.F64_reinterpret_i64(s)
	A = 1
h:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bW) <= uint32(I) {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bX) <= uint32(I) {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int64)(unsafe.Add(a, uint32(x+bY+8)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
l:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cv
	W = E
	U = A
am:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	cw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	cx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	bm = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aU = Fn1863(m, b+80, b+64)
	a = m.M
	if aU != 2 {
		aZ = aU
		goto v
	}
	b1 = base.B2i32(base.I32_wrap_i64(J) == 2)
	if base.I32_wrap_i64(J) == 2 {
		goto an
	}
	ap = bm
ao:
	S = base.I32_wrap_i64(U)
	b2 = base.B2i32(S == 2)
	if S == 2 {
		goto ap
	}
	aq = W
aq:
	if base.I32_wrap_i64(J) == 2 {
		goto ar
	}
	bc = J
as:
	aV = base.I32_wrap_i64(bc)
	if S == 2 {
		goto at
	}
	ab = S
au:
	if ab&-129 != 67 {
		goto w
	}
	if aV != 1 {
		goto w
	}
	if base.F64_ne(ap, float64(0)) != 0 {
		goto a
	}
	aW = base.I32_trunc_sat_f64_u(aq)
	if aW != 0 {
		aY = aW
		goto x
	}
y:
	if d+3 < Z {
		d = d + 2
		x = x + 16
		goto Y
	}
b:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	be = 4673784236140920832
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn749(m, b, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	L = as
	goto D
E:
	N = L
	goto F
G:
	Fn1827(m, base.I64_extend_i32_u(N))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+23)>>3))+uint32(_consts[102]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[19]))))
	X = av * 12
	P = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20])))
	bq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21])))
	if !(uint32(bq) <= uint32(P)) {
		*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20]))) = P + aw
		br = *(*int32)(unsafe.Add(a, _consts[22]))
		bs = 72
		*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(P)>>4)))) = uint8(bs)
		h = P
		goto m
	}
	bt = Fn1760(m, aw, 72)
	a = m.M
	h = bt
	goto m
M:
	aA = -1
	goto N
z:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+528))
	B = cF
	n = b8
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = V
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	Fn789(m, b+528, b+320, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto z
O:
	if l&4398046511104 != 0 {
		aB = b + 528
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto z
	}
	B = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	n = int64(uint64(l)>>43) & 255
	goto d
c:
	return
P:
	Y = 2147483647
	goto Q
o:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	ac = b + 528
	Fn1842(m, ac, F, b+32)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(l2)
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	cA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	Fn1842(m, ac, F, b+16)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	Fn1842(m, ac, F, b)
	a = m.M
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	m.G0 = b + 544
	return
A:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	C = cG
	p = cd
	goto e
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ai
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	ca = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	Fn789(m, b+528, b+272, b+256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	goto A
S:
	if o&4398046511104 != 0 {
		aF = b + 528
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto A
	}
	C = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	p = int64(uint64(o)>>43) & 255
	goto e
a:
	a0 = e + 3
	bn = base.F64_convert_i32_u(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(bn, base.F64_convert_i32_u(a1)) != 0 {
		aE = a1
		ai = bn
		e = a0
		goto R
	}
	goto o
B:
	cH = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = cH
	goto f
T:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(H)
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	ch = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	cj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	Fn789(m, b+528, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	goto B
U:
	if y&4398046511104 != 0 {
		aG = b + 528
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto B
	}
	D = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto f
q:
	if base.F64_lt(u, float64(0)) != 0 {
		goto av
	}
	aI = 2147483647
aw:
	if base.F64_ne(u, u) != 0 {
		goto ax
	}
	aJ = aI
ay:
	Z = aJ
	goto X
V:
	u = bi
	goto W
av:
	aI = -2147483648
	goto aw
ax:
	aJ = 0
	goto ay
Z:
	if q&4398046511104 != 0 {
		aK = b + 528
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		ck = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cI = *(*float64)(unsafe.Add(a, uint32(b)+528))
		g = cI
		f = ck
		goto g
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	f = int64(uint64(q)>>43) & 255
	goto g
i:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	goto j
aa:
	if r&4398046511104 != 0 {
		aL = b + 528
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
r:
	if aR == 0 {
		goto b
	}
	goto u
ab:
	am = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bk))
	goto ac
ad:
	an = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g))
	goto ae
af:
	a8 = 1
	goto ag
t:
	bS = *(*int32)(unsafe.Add(a, uint32(c+aQ)))
	aR = base.B2i32(bS == 0)
	goto r
s:
	if aa != 1 {
		goto b
	}
	if aN&-129 != 67 {
		goto b
	}
	if base.F64_ne(an, float64(0)) != 0 {
		goto b
	}
	aP = base.I32_trunc_sat_f64_u(am)
	if aP == 0 {
		goto u
	}
	aQ = aP
	goto t
ah:
	aa = 1
	goto ai
k:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	goto l
aj:
	bl = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bl
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	cn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	cp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	Fn789(m, b+528, b+144, b+128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bl
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn789(m, b+432, b+112, b+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	W = cK
	U = ct
	goto am
ak:
	if s&4398046511104 != 0 {
		aS = b + 528
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		cm = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
		E = cJ
		A = cm
		goto h
	}
	E = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	A = int64(uint64(s)>>43) & 255
	goto h
al:
	if t&4398046511104 != 0 {
		aT = b + 528
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
v:
	if aZ == 0 {
		goto a
	}
	goto y
an:
	ap = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bm))
	goto ao
ap:
	aq = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	goto aq
ar:
	bc = 1
	goto as
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+aY)))
	aZ = base.B2i32(b3 == 0)
	goto v
w:
	if ab != 1 {
		goto a
	}
	if aV&-129 != 67 {
		goto a
	}
	if base.F64_ne(aq, float64(0)) != 0 {
		goto a
	}
	aX = base.I32_trunc_sat_f64_u(ap)
	if aX == 0 {
		goto y
	}
	aY = aX
	goto x
at:
	ab = 1
	goto au
}
func Fn772(m *base.Module) int32 {
	a := m.M
	var fy, fz, b, aC, fA, fB, bx, fC, fD, fE, by, fF, c, j, fG, bz int32
	var g, bA, fH, fI, H, bB, fJ, I, fK, fL, bC, bD, aD, bE, bF, bG int32
	var aE, aF, bH, fM, fN, fO, fP, fQ, bI, bJ, J, fR, fS, bK, bL, fT int32
	var bM, fU, fV, bN, h, n, fW, o, e, p, fX, bO, K, aG, aH, bP int32
	var fY, fZ, aI, aJ, L, N, f0, f1, bQ, bR, f2, bS, bT, bU, bV, f3 int32
	var bW, bX, q, f4, f5, aK, f6, f7, f8, O, P, f9, bY, bZ, b0, b1 int32
	var ga, gb, aL, gc, b2, b3, gd, ge, gf, b4, b5, b6, gg, b7, b8, gh int32
	var aM, r, b9, gi, ca, gj, gk, aN, gl, Q, gm, gn, aO, R, aP, gp int32
	var gq, aQ, cb, k, gr, aR, gs, gt, gu, S, T, gv, cc, cd, ce, cf int32
	var gw, gx, aS, gy, cg, ch, gz, gA, gB, ci, cj, ck, gC, cl, cm, v int32
	var gD, aT, gE, gF, gG, U, V, gH, cn, co, cp, cq, gI, gJ, aU, gK int32
	var cr, cs, gL, gM, gN, ct, cu, cv, gO, cw, cx, gP, gQ, gR, aV, aW int32
	var gS, cy, aX, gT, gU, cz, w, gV, aY, gW, gX, gY, W, X, gZ, cA int32
	var cB, cC, cD, g0, g1, aZ, g2, cE, cF, g3, g4, g5, cG, cH, cI, g6 int32
	var cJ, cK, g7, cL, x, y, g8, a0, g9, ha, hb, Y, Z, hc, cM, cN int32
	var cO, cP, hd, he, a1, hf, cQ, cR, hg, hh, hi, cS, cT, cU, hj, cV int32
	var cW, z, hk, a2, hl, hm, hn, aa, ab, ho, cX, cY, cZ, c0, hp, hq int32
	var a3, hr, c1, c2, hs, ht, hu, c3, c4, c5, hv, c6, c7, A, hw, a4 int32
	var hx, hy, hz, ac, ad, hA, c8, c9, da, db, hB, hC, a5, hD, dc, dd int32
	var hE, hF, hG, de, df, dg, hH, dh, di, B, hI, a6, hJ, hK, hL, ae int32
	var af, hM, dj, dk, dl, dm, hN, hO, a7, hP, dn, do, hQ, hR, hS, dp int32
	var dq, dr, hT, ds, dt, C, hU, a8, hV, hW, hX, ag, ah, hY, du, dv int32
	var dw, dx, hZ, h0, a9, h1, dy, dz, h2, h3, h4, dA, dB, dC, h5, dD int32
	var dE, s, h6, ba, h7, h8, h9, ai, aj, ia, dF, dG, dH, dI, ib, ic int32
	var bb, id, dJ, dK, ie, ig, ih, dL, dM, dN, ii, dO, dP, D, ij, bc int32
	var ik, il, im, ak, al, in, dQ, dR, dS, dT, io, ip, bd, iq, dU, dV int32
	var ir, is, it, dW, dX, dY, iu, dZ, d0, t, iv, be, iw, ix, iy, am int32
	var an, iz, d1, d2, d3, d4, iA, iB, bf, iC, d5, d6, iD, iE, iF, d7 int32
	var d8, d9, iG, ea, eb, E, iH, bg, iI, iJ, iK, ao, ap, iL, ec, ed int32
	var ee, ef, iM, iN, bh, iO, eg, eh, iP, iQ, iR, ei, ej, ek, iS, el int32
	var em, iT, iU, iV, iW, iX, iY, iZ, i0, en, bi, i1, i2, F, i3, bj int32
	var i4, i5, i6, aq, ar, i7, eo, ep, eq, er, i8, i9, bk, ja, es, et int32
	var jb, jc, jd, eu, ev, ew, je, ex, ey, jf, jg, G, jh, bl, ji, jj int32
	var jk, as, at, jl, ez, eA, eB, eC, jm, jn, bm, jo, eD, eE, jp, jq int32
	var jr, eF, eG, eH, js, eI, eJ, eK, eL, eM, jt, u, ju, eN, jv, jw int32
	var jx, jy, jz, jA, l, jB, jC, bn, jD, jE, jF, jG, jH, jI, bo, i int32
	var jJ, jK, jL, jM, bp, jN, jO, jP, au, av, jQ, eO, eP, eQ, eR, jR int32
	var jS, bq, jT, eS, eT, jU, jV, jW, eU, eV, eW, jX, eX, eY, jY, jZ int32
	var j0, j1, j2, j3, j4, br, aw, bs, j5, j6, bt, ax, ay, j7, j8, bu int32
	var eZ, f, j9, bv, ka, kb, kc, az, aA, kd, e0, e1, e2, e3, ke, kf int32
	var bw, kg, e4, e5, kh, ki, kj, e6, e7, e8, kk, e9, fa, d int32
	var fb, fc, fd, fe, ff, fg, fh, kl, km, fi, kn, ko, fj, kp, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, aB, kz, kA, kB, kC, kD, kE float64
	var kF, kG, fw, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT float64
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 float64
	var la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp float64
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF float64
	var lG, lH, fx, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU float64
	var lV, lW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fy, fB, fE, fG, fR, fS, fW, fX, f4, f8, gh, gi, gl, gu, gG, gP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, gY, g7, hb, hn, hz, hL, hX, h9, im, iy, iK, iV, iY, i1, i6
	_, _, _, _, _, _, _, _, _, _ = jf, jk, ju, jv, jy, jD, jG, jJ, jP, kc
	fy = 0
	fb = 0
	fz = m.G0
	b = fz - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fb
	aC = *(*int32)(unsafe.Add(a, _consts[103]))
	fA = *(*int32)(unsafe.Add(a, _consts[104]))
	if fA <= aC {
		goto I
	}
	kq = *(*float64)(unsafe.Add(a, _consts[105]))
	if base.F64_eq(kq, float64(0)) != 0 {
		goto J
	}
	fB = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	kr = *(*float64)(unsafe.Add(a, _consts[106]))
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(kr)+aC<<1)+4)))
	c = fC
	j = bx
K:
	fG = 0
	bz = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 1
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	bA = Fn951(m, c)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto b
	}
	if bA < 0 {
		goto L
	}
	fe = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fe
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fe
	fI = 0
	H = Fn754(m, g, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[107]))
	if bB&2 == fI {
		I = H
		goto h
	}
	if H < 1 {
		I = H
		goto h
	}
	fJ = Fn753(m, g, H, base.B2i32(bB&144 == 0))
	a = m.M
	I = fJ
h:
	kt = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(kt, float64(0)) != 0 {
		goto M
	}
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = I
	aF = fK
N:
	if aE != 1 {
		goto e
	}
	kv = *(*float64)(unsafe.Add(a, _consts[111]))
	bH = aF + base.I32_trunc_sat_f64_u(kv) + g<<3
	fM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if fM != 0 {
		goto e
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if fN < 1114111 {
		goto e
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = g
	fP = Fn859(m, 3, fO)
	a = m.M
	J = fP
O:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fh
	fR = 0
	kl = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kl
	fS = 8
	km = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fg
	kx = *(*float64)(unsafe.Add(a, _consts[109]))
	fi = int64(*(*uint32)(unsafe.Add(a, _consts[108])))
	bK = Fn1863(m, b+16, b)
	a = m.M
	if bK != 2 {
		bM = bK
		goto P
	}
	if fi == 2 {
		goto i
	}
	if fi&4294967167 != 67 {
		goto i
	}
	bL = base.I32_trunc_sat_f64_u(kx)
	if bL == 0 {
		d = J
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j+bL)))
	bM = base.B2i32(fT == 0)
P:
	if bM != 0 {
		d = J
		goto a
	}
i:
	fU = Fn870(m, J)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
	d = fU
a:
	m.G0 = b + 368
	return d
J:
	fE = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	ks = *(*float64)(unsafe.Add(a, _consts[106]))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(ks)+aC)+4)))
	c = fF
	j = by
	goto K
I:
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fc
	fd = 4665509311630278656
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fc
	Fn749(m, b, b+176)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
L:
	bN = 1
	h = int32(uint32(bz)>>7) & bN
	n = int32(uint32(bz)>>4) & bN
	if 8 < uint32(c+-49) {
		goto Q
	}
	fW = 0
	ky = *(*float64)(unsafe.Add(a, _consts[106]))
	o = j + base.I32_trunc_sat_f64_u(ky)
	aB = *(*float64)(unsafe.Add(a, _consts[105]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	p = *(*int32)(unsafe.Add(a, _consts[104]))
	fX = base.B2i32(p <= e)
	if p <= e {
		N = -1
		goto j
	}
	bO = o + 4
	K = 0
	aG = e
	aH = e << 1
	bP = -1
R:
	if base.F64_eq(aB, float64(0)) != 0 {
		goto S
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(bO+aH))))
	aI = fY
T:
	if uint32(aI+-58) < 4294967286 {
		N = bP
		goto j
	}
	aJ = aG + 1
	*(*int32)(unsafe.Add(a, _consts[103])) = aJ
	if K < 214748364 {
		goto U
	}
	L = K
V:
	if p != aJ {
		K = L
		aG = aJ
		aH = aH + 2
		bP = L
		goto R
	}
	N = L
j:
	f0 = *(*int32)(unsafe.Add(a, _consts[112]))
	if f0 < N {
		goto W
	}
	f1 = 0
	bQ = Fn859(m, 5, f1)
	a = m.M
	kz = *(*float64)(unsafe.Add(a, _consts[113]))
	bR = j + bQ*24 + base.I32_trunc_sat_f64_u(kz)
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = N
	f2 = *(*int32)(unsafe.Add(a, _consts[107]))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = int32(uint32(f2)>>(uint(bS)%32)) & bS
	d = bQ
	goto a
M:
	fL = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = Fn754(m, g, I)
	a = m.M
	aD = Fn756(m, g, bD, 1114111)
	a = m.M
	bE = aD << 3
	if bE == fL {
		goto X
	}
	ku = *(*float64)(unsafe.Add(a, _consts[111]))
	bF = bC + base.I32_trunc_sat_f64_u(ku)
	bG = 3
	base.MemoryCopy(m, bF+g<<(uint(bG)%32), bF+(bD+g)<<(uint(bG)%32), bE)
X:
	*(*int32)(unsafe.Add(a, _consts[110])) = aD + g
	aE = aD
	aF = bC
	goto N
e:
	fQ = 0
	bI = Fn859(m, 2, fQ)
	a = m.M
	kw = *(*float64)(unsafe.Add(a, _consts[113]))
	bJ = aF + bI*24 + base.I32_trunc_sat_f64_u(kw)
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = g
	J = bI
	goto O
c:
	j9 = m.G0
	bv = j9 - 16
	m.G0 = bv
	ka = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if ka&2 != 0 {
		goto Y
	}
	kb = *(*int32)(unsafe.Add(a, _consts[1]))
	e8 = kb
Z:
	kk = 0
	e9 = Fn859(m, 1, kk)
	a = m.M
	lW = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(e8+e9*24+base.I32_trunc_sat_f64_u(lW))+4)) = f
	fa = e9
aa:
	m.G0 = bv + 16
	d = fa
	goto a
k:
	if uint32(br+-56) < 4294967288 {
		f = bT
		goto c
	}
	aw = e + 1
	*(*int32)(unsafe.Add(a, _consts[103])) = aw
	bs = br + -48
	if p <= aw {
		f = bs
		goto c
	}
	if base.F64_ne(aB, float64(0)) != 0 {
		goto ab
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aw)+4)))
	bt = j5
ac:
	if uint32(bt+-56) < 4294967288 {
		f = bs
		goto c
	}
	ax = e + 2
	*(*int32)(unsafe.Add(a, _consts[103])) = ax
	ay = bt + bs<<3 + -48
	if p <= ax {
		f = ay
		goto c
	}
	if base.F64_ne(aB, float64(0)) != 0 {
		goto ad
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ax)+4)))
	bu = j7
ae:
	if uint32(bu+-56) < 4294967288 {
		f = ay
		goto c
	}
	eZ = bu + ay<<3 + -48
	if 255 < uint32(eZ) {
		f = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = e + 3
	f = eZ
	goto c
af:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	br = j4
	goto k
ag:
	fu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fu
	fv = 4673738056652554240
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fu
	Fn749(m, b, b+64)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	fs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = 4673727061536276480
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fs
	Fn749(m, b, b+112)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fq
	fr = 4673716066419998720
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	Fn749(m, b, b+96)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fo
	fp = 4673705071303720960
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fo
	Fn749(m, b, b+80)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fm
	fn = 4673628105489776640
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fm
	Fn749(m, b, b+128)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fk
	fl = 4673617110373498880
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fk
	Fn749(m, b, b+48)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if c == 107 {
		goto am
	}
	if c != 48 {
		goto an
	}
	gh = 0
	aM = *(*int32)(unsafe.Add(a, _consts[103]))
	r = aM + 1
	*(*int32)(unsafe.Add(a, _consts[103])) = r
	b9 = *(*int32)(unsafe.Add(a, _consts[104]))
	if b9 <= r {
		goto f
	}
	gi = 0
	kE = *(*float64)(unsafe.Add(a, _consts[106]))
	ca = j + base.I32_trunc_sat_f64_u(kE)
	kF = *(*float64)(unsafe.Add(a, _consts[105]))
	if base.F64_eq(kF, float64(0)) != 0 {
		goto ao
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(ca+r<<1)+4)))
	aN = gj
ap:
	if 9 < uint32(aN+-48) {
		goto f
	}
	if n|h != 0 {
		goto ak
	}
	if 55 < uint32(aN) {
		goto f
	}
	gl = 0
	kG = *(*float64)(unsafe.Add(a, _consts[106]))
	Q = j + base.I32_trunc_sat_f64_u(kG)
	fw = *(*float64)(unsafe.Add(a, _consts[105]))
	if base.F64_eq(fw, float64(0)) != 0 {
		goto aq
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(Q+r<<1)+4)))
	aO = gm
ar:
	if uint32(aO+-56) < 4294967288 {
		k = 0
		goto g
	}
	R = aM + 2
	*(*int32)(unsafe.Add(a, _consts[103])) = R
	aP = aO + -48
	if b9 <= R {
		k = aP
		goto g
	}
	if base.F64_ne(fw, float64(0)) != 0 {
		goto as
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R)+4)))
	aQ = gp
at:
	if uint32(aQ+-56) < 4294967288 {
		k = aP
		goto g
	}
	cb = 3
	*(*int32)(unsafe.Add(a, _consts[103])) = aM + cb
	k = aQ + aP<<(uint(cb)%32) + -48
g:
	gr = m.G0
	aR = gr - 16
	m.G0 = aR
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if gs&2 != 0 {
		goto au
	}
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = gt
av:
	gC = 0
	cl = Fn859(m, 1, gC)
	a = m.M
	kK = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(ck+cl*24+base.I32_trunc_sat_f64_u(kK))+4)) = k
	cm = cl
aw:
	m.G0 = aR + 16
	d = cm
	goto a
S:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bO+aG))))
	aI = fZ
	goto T
U:
	L = K*10 + aI + -48
	goto V
W:
	if n|h != 0 {
		goto al
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = e
	if p <= e {
		f = bT
		goto c
	}
	if base.F64_eq(aB, float64(0)) != 0 {
		goto ax
	}
	bU = o + e<<1
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+4)))
	if 56 <= uint32(bV) {
		q = bV
		goto l
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+4)))
	br = f3
	goto k
l:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = e + 1
	f5 = m.G0
	aK = f5 - 16
	m.G0 = aK
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if f6&2 != 0 {
		goto ay
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = f7
az:
	gg = 0
	b7 = Fn859(m, 1, gg)
	a = m.M
	kD = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b6+b7*24+base.I32_trunc_sat_f64_u(kD))+4)) = q
	b8 = b7
aA:
	m.G0 = aK + 16
	d = b8
	goto a
ax:
	bW = o + e
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	if uint32(bX) < 56 {
		goto af
	}
	q = bX
	goto l
ay:
	f8 = 0
	O = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, aK, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	f9 = *(*int32)(unsafe.Add(a, _consts[110]))
	kA = *(*float64)(unsafe.Add(a, _consts[111]))
	bY = f9<<3 + base.I32_trunc_sat_f64_u(kA)
	bZ = 2147483647
	if uint32(bY) < uint32(bZ) {
		goto aB
	}
	b0 = bZ
aC:
	b1 = P + b0
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b1))) = q
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[110]))
	aL = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = gb + aL
	gc = *(*int32)(unsafe.Add(a, _consts[107]))
	b2 = Fn753(m, O, aL, base.B2i32(gc&144 == ga))
	a = m.M
	if aL < b2 {
		goto m
	}
	kB = *(*float64)(unsafe.Add(a, _consts[111]))
	b3 = P + base.I32_trunc_sat_f64_u(kB) + O<<3
	gd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gd != q {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if ge == q {
		goto aD
	}
m:
	gf = 0
	b4 = Fn859(m, 2, gf)
	a = m.M
	kC = *(*float64)(unsafe.Add(a, _consts[113]))
	b5 = P + b4*24 + base.I32_trunc_sat_f64_u(kC)
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = O
	b8 = b4
	goto aA
aB:
	b0 = bY
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[110])) = O
	b6 = P
	goto az
an:
	g7 = 0
	cL = *(*int32)(unsafe.Add(a, _consts[103]))
	x = cL + 1
	*(*int32)(unsafe.Add(a, _consts[103])) = x
	switch c + -99 {
	case 0:
		goto aE
	default:
	case 3:
		goto aF
	case 11:
		goto aG
	case 15:
		goto aH
	case 17:
		goto aI
	case 18:
		goto aJ
	case 19:
		goto aK
	case 21:
		goto aL
	}
	if n|h == 0 {
		u = cL
		goto aM
	}
	if h != 0 {
		goto aN
	}
	fx = base.F64_convert_i32_u(h)
aO:
	eM = b + 352
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(eM))) = base.F64_convert_i32_u((base.B2i32(uint32(c+-123) < 3) | (base.B2i32(c == 93) | (base.B2i32(c == 91) | (base.B2i32(c&-2 == 40) | (base.B2i32(c == 63) | (base.B2i32(c == 43) | (base.B2i32(c&-5 == 42) | (base.B2i32(c == 36) | base.B2i32(c&-3 == 92))))))))) & 1)
	if c == 47 {
		goto n
	}
	lI = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_ne(lI, float64(0)) != 0 {
		goto n
	}
	if base.F64_eq(fx, float64(0)) != 0 {
		goto ag
	}
n:
	jt = *(*int32)(unsafe.Add(a, _consts[103]))
	u = jt + -1
aM:
	ju = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = u
	eN = *(*int32)(unsafe.Add(a, _consts[104]))
	if eN <= u {
		l = -1
		goto o
	}
	lJ = *(*float64)(unsafe.Add(a, _consts[105]))
	if base.F64_eq(lJ, float64(0)) != 0 {
		goto aP
	}
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[1]))
	lK = *(*float64)(unsafe.Add(a, _consts[106]))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(jw+base.I32_trunc_sat_f64_u(lK)+u<<1)+4)))
	l = jx
o:
	*(*int32)(unsafe.Add(a, _consts[114])) = 1
	if l&-1024 != 55296 {
		i = l
		goto d
	}
	jB = 0
	jC = *(*int32)(unsafe.Add(a, _consts[107]))
	if jC&144 == jB {
		i = l
		goto d
	}
	bn = u + 1
	if eN <= bn {
		i = l
		goto d
	}
	lM = *(*float64)(unsafe.Add(a, _consts[105]))
	if base.F64_eq(lM, float64(0)) != 0 {
		goto aQ
	}
	jD = 0
	jE = *(*int32)(unsafe.Add(a, _consts[1]))
	lN = *(*float64)(unsafe.Add(a, _consts[106]))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(jE+base.I32_trunc_sat_f64_u(lN)+bn<<1)+4)))
	bo = jF
aR:
	if bo&64512 != 56320 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 2
	i = l<<10 + bo + -56613888
d:
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[114]))
	jL = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = jK + jL
	jM = m.G0
	bp = jM - 16
	m.G0 = bp
	jN = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if jN&2 != 0 {
		goto aS
	}
	jO = *(*int32)(unsafe.Add(a, _consts[1]))
	eW = jO
aT:
	jX = 0
	eX = Fn859(m, 1, jX)
	a = m.M
	lS = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(eW+eX*24+base.I32_trunc_sat_f64_u(lS))+4)) = i
	eY = eX
aU:
	m.G0 = bp + 16
	d = eY
	goto a
am:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = gQ + 1
	kP = *(*float64)(unsafe.Add(a, _consts[115]))
	if base.F64_ne(kP, float64(0)) != 0 {
		goto p
	}
	if n != 0 {
		goto p
	}
	if h == 0 {
		goto aV
	}
p:
	Fn773(m, b+320)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto b
	}
	aV = 1
	aW = Fn859(m, 5, aV)
	a = m.M
	gS = 0
	kQ = *(*float64)(unsafe.Add(a, _consts[113]))
	cy = j + aW*24 + base.I32_trunc_sat_f64_u(kQ)
	kR = *(*float64)(unsafe.Add(a, _consts[116]))
	aX = base.I32_trunc_sat_f64_u(kR)
	gT = *(*int32)(unsafe.Add(a, uint32(j+aX)))
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = gT
	gU = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = int32(uint32(gU)>>(uint(aV)%32)) & aV
	kn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ko
	cz = b + 352
	Fn1842(m, cz, aX, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(aW)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	kp = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kp
	Fn1842(m, cz, aX, b+144)
	a = m.M
	d = aW
	goto a
f:
	v = 0
	gD = m.G0
	aT = gD - 16
	m.G0 = aT
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if gE&2 != 0 {
		goto aW
	}
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = gF
aX:
	gO = 0
	cw = Fn859(m, 1, gO)
	a = m.M
	kO = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(cv+cw*24+base.I32_trunc_sat_f64_u(kO))+4)) = v
	cx = cw
aY:
	m.G0 = aT + 16
	d = cx
	goto a
ao:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ca+r)+4)))
	aN = gk
	goto ap
aq:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(Q+r)+4)))
	aO = gn
	goto ar
as:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(Q+R<<1)+4)))
	aQ = gq
	goto at
au:
	gu = 0
	S = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, aR, 1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*int32)(unsafe.Add(a, _consts[110]))
	kH = *(*float64)(unsafe.Add(a, _consts[111]))
	cc = gv<<3 + base.I32_trunc_sat_f64_u(kH)
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto aZ
	}
	ce = cd
a0:
	cf = T + ce
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(cf))) = k
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[110]))
	aS = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = gx + aS
	gy = *(*int32)(unsafe.Add(a, _consts[107]))
	cg = Fn753(m, S, aS, base.B2i32(gy&144 == gw))
	a = m.M
	if aS < cg {
		goto q
	}
	kI = *(*float64)(unsafe.Add(a, _consts[111]))
	ch = T + base.I32_trunc_sat_f64_u(kI) + S<<3
	gz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if gz != k {
		goto q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if gA == k {
		goto a1
	}
q:
	gB = 0
	ci = Fn859(m, 2, gB)
	a = m.M
	kJ = *(*float64)(unsafe.Add(a, _consts[113]))
	cj = T + ci*24 + base.I32_trunc_sat_f64_u(kJ)
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = S
	cm = ci
	goto aw
aZ:
	ce = cc
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[110])) = S
	ck = T
	goto av
aW:
	gG = 0
	U = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, aT, 1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	gH = *(*int32)(unsafe.Add(a, _consts[110]))
	kL = *(*float64)(unsafe.Add(a, _consts[111]))
	cn = gH<<3 + base.I32_trunc_sat_f64_u(kL)
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto a2
	}
	cp = co
a3:
	cq = V + cp
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cq))) = v
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[110]))
	aU = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = gJ + aU
	gK = *(*int32)(unsafe.Add(a, _consts[107]))
	cr = Fn753(m, U, aU, base.B2i32(gK&144 == gI))
	a = m.M
	if aU < cr {
		goto r
	}
	kM = *(*float64)(unsafe.Add(a, _consts[111]))
	cs = V + base.I32_trunc_sat_f64_u(kM) + U<<3
	gL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if gL != v {
		goto r
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if gM == v {
		goto a4
	}
r:
	gN = 0
	ct = Fn859(m, 2, gN)
	a = m.M
	kN = *(*float64)(unsafe.Add(a, _consts[113]))
	cu = V + ct*24 + base.I32_trunc_sat_f64_u(kN)
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = U
	cx = ct
	goto aY
a2:
	cp = cn
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[110])) = U
	cv = V
	goto aX
aV:
	w = 107
	gV = m.G0
	aY = gV - 16
	m.G0 = aY
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if gW&2 != 0 {
		goto a5
	}
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	cI = gX
a6:
	g6 = 0
	cJ = Fn859(m, 1, g6)
	a = m.M
	kV = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(cI+cJ*24+base.I32_trunc_sat_f64_u(kV))+4)) = w
	cK = cJ
a7:
	m.G0 = aY + 16
	d = cK
	goto a
a5:
	gY = 0
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, aY, 1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	gZ = *(*int32)(unsafe.Add(a, _consts[110]))
	kS = *(*float64)(unsafe.Add(a, _consts[111]))
	cA = gZ<<3 + base.I32_trunc_sat_f64_u(kS)
	cB = 2147483647
	if uint32(cA) < uint32(cB) {
		goto a8
	}
	cC = cB
a9:
	cD = X + cC
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(cD))) = w
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[110]))
	aZ = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = g1 + aZ
	g2 = *(*int32)(unsafe.Add(a, _consts[107]))
	cE = Fn753(m, W, aZ, base.B2i32(g2&144 == g0))
	a = m.M
	if aZ < cE {
		goto s
	}
	kT = *(*float64)(unsafe.Add(a, _consts[111]))
	cF = X + base.I32_trunc_sat_f64_u(kT) + W<<3
	g3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if g3 != w {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if g4 == w {
		goto ba
	}
s:
	g5 = 0
	cG = Fn859(m, 2, g5)
	a = m.M
	kU = *(*float64)(unsafe.Add(a, _consts[113]))
	cH = X + cG*24 + base.I32_trunc_sat_f64_u(kU)
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = W
	cK = cG
	goto a7
a8:
	cC = cA
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[110])) = W
	cI = X
	goto a6
aE:
	iT = *(*int32)(unsafe.Add(a, _consts[104]))
	if iT <= x {
		goto t
	}
	iU = *(*int32)(unsafe.Add(a, _consts[104]))
	if iU <= x {
		en = -1
		goto u
	}
	lw = *(*float64)(unsafe.Add(a, _consts[105]))
	if base.F64_eq(lw, float64(0)) != 0 {
		goto bb
	}
	iV = 0
	iW = *(*int32)(unsafe.Add(a, _consts[1]))
	lx = *(*float64)(unsafe.Add(a, _consts[106]))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(iW+base.I32_trunc_sat_f64_u(lx)+x<<1)+4)))
	bi = iX
bc:
	if uint32(bi&-33+-91) < 4294967270 {
		goto t
	}
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = i2 + 1
	F = bi & 31
	i3 = m.G0
	bj = i3 - 16
	m.G0 = bj
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if i4&2 != 0 {
		goto bd
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ew = i5
be:
	je = 0
	ex = Fn859(m, 1, je)
	a = m.M
	lC = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(ew+ex*24+base.I32_trunc_sat_f64_u(lC))+4)) = F
	ey = ex
bf:
	m.G0 = bj + 16
	d = ey
	goto a
aJ:
	t = Fn1063(m, 117)
	a = m.M
	if t < 0 {
		goto bg
	}
	iv = m.G0
	be = iv - 16
	m.G0 = be
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if iw&2 != 0 {
		goto bh
	}
	ix = *(*int32)(unsafe.Add(a, _consts[1]))
	d9 = ix
bi:
	iG = 0
	ea = Fn859(m, 1, iG)
	a = m.M
	lr = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(d9+ea*24+base.I32_trunc_sat_f64_u(lr))+4)) = t
	eb = ea
bj:
	m.G0 = be + 16
	d = eb
	goto a
aL:
	s = Fn1063(m, 120)
	a = m.M
	if s < 0 {
		goto bk
	}
	h6 = m.G0
	ba = h6 - 16
	m.G0 = ba
	h7 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if h7&2 != 0 {
		goto bl
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = h8
bm:
	ii = 0
	dO = Fn859(m, 1, ii)
	a = m.M
	lj = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(dN+dO*24+base.I32_trunc_sat_f64_u(lj))+4)) = s
	dP = dO
bn:
	m.G0 = ba + 16
	d = dP
	goto a
aF:
	C = 12
	hU = m.G0
	a8 = hU - 16
	m.G0 = a8
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if hV&2 != 0 {
		goto bo
	}
	hW = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = hW
bp:
	h5 = 0
	dD = Fn859(m, 1, h5)
	a = m.M
	lf = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(dC+dD*24+base.I32_trunc_sat_f64_u(lf))+4)) = C
	dE = dD
bq:
	m.G0 = a8 + 16
	d = dE
	goto a
aK:
	B = 11
	hI = m.G0
	a6 = hI - 16
	m.G0 = a6
	hJ = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if hJ&2 != 0 {
		goto br
	}
	hK = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = hK
bs:
	hT = 0
	ds = Fn859(m, 1, hT)
	a = m.M
	lb = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(dr+ds*24+base.I32_trunc_sat_f64_u(lb))+4)) = B
	dt = ds
bt:
	m.G0 = a6 + 16
	d = dt
	goto a
aI:
	A = 9
	hw = m.G0
	a4 = hw - 16
	m.G0 = a4
	hx = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if hx&2 != 0 {
		goto bu
	}
	hy = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = hy
bv:
	hH = 0
	dh = Fn859(m, 1, hH)
	a = m.M
	k7 = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(dg+dh*24+base.I32_trunc_sat_f64_u(k7))+4)) = A
	di = dh
bw:
	m.G0 = a4 + 16
	d = di
	goto a
aH:
	z = 13
	hk = m.G0
	a2 = hk - 16
	m.G0 = a2
	hl = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if hl&2 != 0 {
		goto bx
	}
	hm = *(*int32)(unsafe.Add(a, _consts[1]))
	c5 = hm
by:
	hv = 0
	c6 = Fn859(m, 1, hv)
	a = m.M
	k3 = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(c5+c6*24+base.I32_trunc_sat_f64_u(k3))+4)) = z
	c7 = c6
bz:
	m.G0 = a2 + 16
	d = c7
	goto a
aG:
	y = 10
	g8 = m.G0
	a0 = g8 - 16
	m.G0 = a0
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if g9&2 != 0 {
		goto bA
	}
	ha = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = ha
bB:
	hj = 0
	cV = Fn859(m, 1, hj)
	a = m.M
	kZ = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(cU+cV*24+base.I32_trunc_sat_f64_u(kZ))+4)) = y
	cW = cV
bC:
	m.G0 = a0 + 16
	d = cW
	goto a
bA:
	hb = 0
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, a0, 1)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	hc = *(*int32)(unsafe.Add(a, _consts[110]))
	kW = *(*float64)(unsafe.Add(a, _consts[111]))
	cM = hc<<3 + base.I32_trunc_sat_f64_u(kW)
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto bD
	}
	cO = cN
bE:
	cP = Z + cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(cP))) = y
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[110]))
	a1 = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = he + a1
	hf = *(*int32)(unsafe.Add(a, _consts[107]))
	cQ = Fn753(m, Y, a1, base.B2i32(hf&144 == hd))
	a = m.M
	if a1 < cQ {
		goto v
	}
	kX = *(*float64)(unsafe.Add(a, _consts[111]))
	cR = Z + base.I32_trunc_sat_f64_u(kX) + Y<<3
	hg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if hg != y {
		goto v
	}
	hh = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if hh == y {
		goto bF
	}
v:
	hi = 0
	cS = Fn859(m, 2, hi)
	a = m.M
	kY = *(*float64)(unsafe.Add(a, _consts[113]))
	cT = Z + cS*24 + base.I32_trunc_sat_f64_u(kY)
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = Y
	cW = cS
	goto bC
bD:
	cO = cM
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[110])) = Y
	cU = Z
	goto bB
bx:
	hn = 0
	aa = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, a2, 1)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ho = *(*int32)(unsafe.Add(a, _consts[110]))
	k0 = *(*float64)(unsafe.Add(a, _consts[111]))
	cX = ho<<3 + base.I32_trunc_sat_f64_u(k0)
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto bG
	}
	cZ = cY
bH:
	c0 = ab + cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c0))) = z
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[110]))
	a3 = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = hq + a3
	hr = *(*int32)(unsafe.Add(a, _consts[107]))
	c1 = Fn753(m, aa, a3, base.B2i32(hr&144 == hp))
	a = m.M
	if a3 < c1 {
		goto w
	}
	k1 = *(*float64)(unsafe.Add(a, _consts[111]))
	c2 = ab + base.I32_trunc_sat_f64_u(k1) + aa<<3
	hs = *(*int32)(unsafe.Add(a, uint32(c2)))
	if hs != z {
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if ht == z {
		goto bI
	}
w:
	hu = 0
	c3 = Fn859(m, 2, hu)
	a = m.M
	k2 = *(*float64)(unsafe.Add(a, _consts[113]))
	c4 = ab + c3*24 + base.I32_trunc_sat_f64_u(k2)
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = aa
	c7 = c3
	goto bz
bG:
	cZ = cX
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[110])) = aa
	c5 = ab
	goto by
bu:
	hz = 0
	ac = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, a4, 1)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	hA = *(*int32)(unsafe.Add(a, _consts[110]))
	k4 = *(*float64)(unsafe.Add(a, _consts[111]))
	c8 = hA<<3 + base.I32_trunc_sat_f64_u(k4)
	c9 = 2147483647
	if uint32(c8) < uint32(c9) {
		goto bJ
	}
	da = c9
bK:
	db = ad + da
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(db))) = A
	hB = 0
	hC = *(*int32)(unsafe.Add(a, _consts[110]))
	a5 = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = hC + a5
	hD = *(*int32)(unsafe.Add(a, _consts[107]))
	dc = Fn753(m, ac, a5, base.B2i32(hD&144 == hB))
	a = m.M
	if a5 < dc {
		goto x
	}
	k5 = *(*float64)(unsafe.Add(a, _consts[111]))
	dd = ad + base.I32_trunc_sat_f64_u(k5) + ac<<3
	hE = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hE != A {
		goto x
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if hF == A {
		goto bL
	}
x:
	hG = 0
	de = Fn859(m, 2, hG)
	a = m.M
	k6 = *(*float64)(unsafe.Add(a, _consts[113]))
	df = ad + de*24 + base.I32_trunc_sat_f64_u(k6)
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = ac
	di = de
	goto bw
bJ:
	da = c8
	goto bK
bL:
	*(*int32)(unsafe.Add(a, _consts[110])) = ac
	dg = ad
	goto bv
br:
	hL = 0
	ae = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, a6, 1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	hM = *(*int32)(unsafe.Add(a, _consts[110]))
	k8 = *(*float64)(unsafe.Add(a, _consts[111]))
	dj = hM<<3 + base.I32_trunc_sat_f64_u(k8)
	dk = 2147483647
	if uint32(dj) < uint32(dk) {
		goto bM
	}
	dl = dk
bN:
	dm = af + dl
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(dm))) = B
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[110]))
	a7 = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = hO + a7
	hP = *(*int32)(unsafe.Add(a, _consts[107]))
	dn = Fn753(m, ae, a7, base.B2i32(hP&144 == hN))
	a = m.M
	if a7 < dn {
		goto y
	}
	k9 = *(*float64)(unsafe.Add(a, _consts[111]))
	do = af + base.I32_trunc_sat_f64_u(k9) + ae<<3
	hQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if hQ != B {
		goto y
	}
	hR = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if hR == B {
		goto bO
	}
y:
	hS = 0
	dp = Fn859(m, 2, hS)
	a = m.M
	la = *(*float64)(unsafe.Add(a, _consts[113]))
	dq = af + dp*24 + base.I32_trunc_sat_f64_u(la)
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = ae
	dt = dp
	goto bt
bM:
	dl = dj
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[110])) = ae
	dr = af
	goto bs
bo:
	hX = 0
	ag = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, a8, 1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	hY = *(*int32)(unsafe.Add(a, _consts[110]))
	lc = *(*float64)(unsafe.Add(a, _consts[111]))
	du = hY<<3 + base.I32_trunc_sat_f64_u(lc)
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto bP
	}
	dw = dv
bQ:
	dx = ah + dw
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(dx))) = C
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[110]))
	a9 = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = h0 + a9
	h1 = *(*int32)(unsafe.Add(a, _consts[107]))
	dy = Fn753(m, ag, a9, base.B2i32(h1&144 == hZ))
	a = m.M
	if a9 < dy {
		goto z
	}
	ld = *(*float64)(unsafe.Add(a, _consts[111]))
	dz = ah + base.I32_trunc_sat_f64_u(ld) + ag<<3
	h2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if h2 != C {
		goto z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if h3 == C {
		goto bR
	}
z:
	h4 = 0
	dA = Fn859(m, 2, h4)
	a = m.M
	le = *(*float64)(unsafe.Add(a, _consts[113]))
	dB = ah + dA*24 + base.I32_trunc_sat_f64_u(le)
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = ag
	dE = dA
	goto bq
bP:
	dw = du
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[110])) = ag
	dC = ah
	goto bp
bk:
	if n|h != 0 {
		goto aj
	}
	D = 120
	ij = m.G0
	bc = ij - 16
	m.G0 = bc
	ik = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if ik&2 != 0 {
		goto bS
	}
	il = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = il
bT:
	iu = 0
	dZ = Fn859(m, 1, iu)
	a = m.M
	ln = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(dY+dZ*24+base.I32_trunc_sat_f64_u(ln))+4)) = D
	d0 = dZ
bU:
	m.G0 = bc + 16
	d = d0
	goto a
bl:
	h9 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, ba, 1)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ia = *(*int32)(unsafe.Add(a, _consts[110]))
	lg = *(*float64)(unsafe.Add(a, _consts[111]))
	dF = ia<<3 + base.I32_trunc_sat_f64_u(lg)
	dG = 2147483647
	if uint32(dF) < uint32(dG) {
		goto bV
	}
	dH = dG
bW:
	dI = aj + dH
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(dI))) = s
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[110]))
	bb = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = ic + bb
	id = *(*int32)(unsafe.Add(a, _consts[107]))
	dJ = Fn753(m, ai, bb, base.B2i32(id&144 == ib))
	a = m.M
	if bb < dJ {
		goto A
	}
	lh = *(*float64)(unsafe.Add(a, _consts[111]))
	dK = aj + base.I32_trunc_sat_f64_u(lh) + ai<<3
	ie = *(*int32)(unsafe.Add(a, uint32(dK)))
	if ie != s {
		goto A
	}
	ig = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if ig == s {
		goto bX
	}
A:
	ih = 0
	dL = Fn859(m, 2, ih)
	a = m.M
	li = *(*float64)(unsafe.Add(a, _consts[113]))
	dM = aj + dL*24 + base.I32_trunc_sat_f64_u(li)
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = ai
	dP = dL
	goto bn
bV:
	dH = dF
	goto bW
bX:
	*(*int32)(unsafe.Add(a, _consts[110])) = ai
	dN = aj
	goto bm
bS:
	im = 0
	ak = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, bc, 1)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	in = *(*int32)(unsafe.Add(a, _consts[110]))
	lk = *(*float64)(unsafe.Add(a, _consts[111]))
	dQ = in<<3 + base.I32_trunc_sat_f64_u(lk)
	dR = 2147483647
	if uint32(dQ) < uint32(dR) {
		goto bY
	}
	dS = dR
bZ:
	dT = al + dS
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(dT))) = D
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[110]))
	bd = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = ip + bd
	iq = *(*int32)(unsafe.Add(a, _consts[107]))
	dU = Fn753(m, ak, bd, base.B2i32(iq&144 == io))
	a = m.M
	if bd < dU {
		goto B
	}
	ll = *(*float64)(unsafe.Add(a, _consts[111]))
	dV = al + base.I32_trunc_sat_f64_u(ll) + ak<<3
	ir = *(*int32)(unsafe.Add(a, uint32(dV)))
	if ir != D {
		goto B
	}
	is = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if is == D {
		goto b0
	}
B:
	it = 0
	dW = Fn859(m, 2, it)
	a = m.M
	lm = *(*float64)(unsafe.Add(a, _consts[113]))
	dX = al + dW*24 + base.I32_trunc_sat_f64_u(lm)
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = ak
	d0 = dW
	goto bU
bY:
	dS = dQ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, _consts[110])) = ak
	dY = al
	goto bT
bg:
	if n|h != 0 {
		goto ai
	}
	E = 117
	iH = m.G0
	bg = iH - 16
	m.G0 = bg
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if iI&2 != 0 {
		goto b1
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ek = iJ
b2:
	iS = 0
	el = Fn859(m, 1, iS)
	a = m.M
	lv = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(ek+el*24+base.I32_trunc_sat_f64_u(lv))+4)) = E
	em = el
b3:
	m.G0 = bg + 16
	d = em
	goto a
bh:
	iy = 0
	am = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, be, 1)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	iz = *(*int32)(unsafe.Add(a, _consts[110]))
	lo = *(*float64)(unsafe.Add(a, _consts[111]))
	d1 = iz<<3 + base.I32_trunc_sat_f64_u(lo)
	d2 = 2147483647
	if uint32(d1) < uint32(d2) {
		goto b4
	}
	d3 = d2
b5:
	d4 = an + d3
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d4))) = t
	iA = 0
	iB = *(*int32)(unsafe.Add(a, _consts[110]))
	bf = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = iB + bf
	iC = *(*int32)(unsafe.Add(a, _consts[107]))
	d5 = Fn753(m, am, bf, base.B2i32(iC&144 == iA))
	a = m.M
	if bf < d5 {
		goto C
	}
	lp = *(*float64)(unsafe.Add(a, _consts[111]))
	d6 = an + base.I32_trunc_sat_f64_u(lp) + am<<3
	iD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if iD != t {
		goto C
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if iE == t {
		goto b6
	}
C:
	iF = 0
	d7 = Fn859(m, 2, iF)
	a = m.M
	lq = *(*float64)(unsafe.Add(a, _consts[113]))
	d8 = an + d7*24 + base.I32_trunc_sat_f64_u(lq)
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = am
	eb = d7
	goto bj
b4:
	d3 = d1
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[110])) = am
	d9 = an
	goto bi
b1:
	iK = 0
	ao = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, bg, 1)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	iL = *(*int32)(unsafe.Add(a, _consts[110]))
	ls = *(*float64)(unsafe.Add(a, _consts[111]))
	ec = iL<<3 + base.I32_trunc_sat_f64_u(ls)
	ed = 2147483647
	if uint32(ec) < uint32(ed) {
		goto b7
	}
	ee = ed
b8:
	ef = ap + ee
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ef))) = E
	iM = 0
	iN = *(*int32)(unsafe.Add(a, _consts[110]))
	bh = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = iN + bh
	iO = *(*int32)(unsafe.Add(a, _consts[107]))
	eg = Fn753(m, ao, bh, base.B2i32(iO&144 == iM))
	a = m.M
	if bh < eg {
		goto D
	}
	lt = *(*float64)(unsafe.Add(a, _consts[111]))
	eh = ap + base.I32_trunc_sat_f64_u(lt) + ao<<3
	iP = *(*int32)(unsafe.Add(a, uint32(eh)))
	if iP != E {
		goto D
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if iQ == E {
		goto b9
	}
D:
	iR = 0
	ei = Fn859(m, 2, iR)
	a = m.M
	lu = *(*float64)(unsafe.Add(a, _consts[113]))
	ej = ap + ei*24 + base.I32_trunc_sat_f64_u(lu)
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ao
	em = ei
	goto b3
b7:
	ee = ec
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[110])) = ao
	ek = ap
	goto b2
t:
	if n|h != 0 {
		goto ah
	}
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = jg + -1
	G = 92
	jh = m.G0
	bl = jh - 16
	m.G0 = bl
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if ji&2 != 0 {
		goto ca
	}
	jj = *(*int32)(unsafe.Add(a, _consts[1]))
	eH = jj
cb:
	js = 0
	eI = Fn859(m, 1, js)
	a = m.M
	lG = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(eH+eI*24+base.I32_trunc_sat_f64_u(lG))+4)) = G
	eJ = eI
cc:
	m.G0 = bl + 16
	d = eJ
	goto a
u:
	bi = en
	goto bc
bb:
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ly = *(*float64)(unsafe.Add(a, _consts[106]))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+base.I32_trunc_sat_f64_u(ly)+x)+4)))
	en = i0
	goto u
bd:
	i6 = 0
	aq = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, bj, 1)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	i7 = *(*int32)(unsafe.Add(a, _consts[110]))
	lz = *(*float64)(unsafe.Add(a, _consts[111]))
	eo = i7<<3 + base.I32_trunc_sat_f64_u(lz)
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto cd
	}
	eq = ep
ce:
	er = ar + eq
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(er))) = F
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[110]))
	bk = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = i9 + bk
	ja = *(*int32)(unsafe.Add(a, _consts[107]))
	es = Fn753(m, aq, bk, base.B2i32(ja&144 == i8))
	a = m.M
	if bk < es {
		goto E
	}
	lA = *(*float64)(unsafe.Add(a, _consts[111]))
	et = ar + base.I32_trunc_sat_f64_u(lA) + aq<<3
	jb = *(*int32)(unsafe.Add(a, uint32(et)))
	if jb != F {
		goto E
	}
	jc = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if jc == F {
		goto cf
	}
E:
	jd = 0
	eu = Fn859(m, 2, jd)
	a = m.M
	lB = *(*float64)(unsafe.Add(a, _consts[113]))
	ev = ar + eu*24 + base.I32_trunc_sat_f64_u(lB)
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = aq
	ey = eu
	goto bf
cd:
	eq = eo
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[110])) = aq
	ew = ar
	goto be
ca:
	jk = 0
	as = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, bl, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	jl = *(*int32)(unsafe.Add(a, _consts[110]))
	lD = *(*float64)(unsafe.Add(a, _consts[111]))
	ez = jl<<3 + base.I32_trunc_sat_f64_u(lD)
	eA = 2147483647
	if uint32(ez) < uint32(eA) {
		goto cg
	}
	eB = eA
ch:
	eC = at + eB
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(eC))) = G
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[110]))
	bm = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = jn + bm
	jo = *(*int32)(unsafe.Add(a, _consts[107]))
	eD = Fn753(m, as, bm, base.B2i32(jo&144 == jm))
	a = m.M
	if bm < eD {
		goto F
	}
	lE = *(*float64)(unsafe.Add(a, _consts[111]))
	eE = at + base.I32_trunc_sat_f64_u(lE) + as<<3
	jp = *(*int32)(unsafe.Add(a, uint32(eE)))
	if jp != G {
		goto F
	}
	jq = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if jq == G {
		goto ci
	}
F:
	jr = 0
	eF = Fn859(m, 2, jr)
	a = m.M
	lF = *(*float64)(unsafe.Add(a, _consts[113]))
	eG = at + eF*24 + base.I32_trunc_sat_f64_u(lF)
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = as
	eJ = eF
	goto cc
cg:
	eB = ez
	goto ch
ci:
	*(*int32)(unsafe.Add(a, _consts[110])) = as
	eH = at
	goto cb
aN:
	eK = b + 352
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = 2
	eL = 3
	*(*float64)(unsafe.Add(a, uint32(eK))) = base.F64_convert_i32_u((base.B2i32(c == 126) | (base.B2i32(c == 96) | (base.B2i32(c == 94) | (base.B2i32(uint32(c+-58) < 7) | (base.B2i32(c == 46) | (base.B2i32(uint32(c+-36) < uint32(eL)) | base.B2i32(uint32(c+-42) < uint32(eL)) | base.B2i32(c&-3 == 33))))))) & 1)
	lH = *(*float64)(unsafe.Add(a, uint32(b)+352))
	fx = lH
	goto aO
aP:
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[1]))
	lL = *(*float64)(unsafe.Add(a, _consts[106]))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+base.I32_trunc_sat_f64_u(lL)+u)+4)))
	l = jA
	goto o
aQ:
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[1]))
	lO = *(*float64)(unsafe.Add(a, _consts[106]))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH+base.I32_trunc_sat_f64_u(lO)+bn)+4)))
	bo = jI
	goto aR
aS:
	jP = 0
	au = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, bp, 1)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	jQ = *(*int32)(unsafe.Add(a, _consts[110]))
	lP = *(*float64)(unsafe.Add(a, _consts[111]))
	eO = jQ<<3 + base.I32_trunc_sat_f64_u(lP)
	eP = 2147483647
	if uint32(eO) < uint32(eP) {
		goto cj
	}
	eQ = eP
ck:
	eR = av + eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(eR))) = i
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[110]))
	bq = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = jS + bq
	jT = *(*int32)(unsafe.Add(a, _consts[107]))
	eS = Fn753(m, au, bq, base.B2i32(jT&144 == jR))
	a = m.M
	if bq < eS {
		goto G
	}
	lQ = *(*float64)(unsafe.Add(a, _consts[111]))
	eT = av + base.I32_trunc_sat_f64_u(lQ) + au<<3
	jU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if jU != i {
		goto G
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if jV == i {
		goto cl
	}
G:
	jW = 0
	eU = Fn859(m, 2, jW)
	a = m.M
	lR = *(*float64)(unsafe.Add(a, _consts[113]))
	eV = av + eU*24 + base.I32_trunc_sat_f64_u(lR)
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = au
	eY = eU
	goto aU
cj:
	eQ = eO
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[110])) = au
	eW = av
	goto aT
ab:
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(o+aw<<1)+4)))
	bt = j6
	goto ac
ad:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(o+ax<<1)+4)))
	bu = j8
	goto ae
Y:
	kc = 0
	az = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, bv, 1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	kd = *(*int32)(unsafe.Add(a, _consts[110]))
	lT = *(*float64)(unsafe.Add(a, _consts[111]))
	e0 = kd<<3 + base.I32_trunc_sat_f64_u(lT)
	e1 = 2147483647
	if uint32(e0) < uint32(e1) {
		goto cm
	}
	e2 = e1
cn:
	e3 = aA + e2
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e3))) = f
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[110]))
	bw = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = kf + bw
	kg = *(*int32)(unsafe.Add(a, _consts[107]))
	e4 = Fn753(m, az, bw, base.B2i32(kg&144 == ke))
	a = m.M
	if bw < e4 {
		goto H
	}
	lU = *(*float64)(unsafe.Add(a, _consts[111]))
	e5 = aA + base.I32_trunc_sat_f64_u(lU) + az<<3
	kh = *(*int32)(unsafe.Add(a, uint32(e5)))
	if kh != f {
		goto H
	}
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if ki == f {
		goto co
	}
H:
	kj = 0
	e6 = Fn859(m, 2, kj)
	a = m.M
	lV = *(*float64)(unsafe.Add(a, _consts[113]))
	e7 = aA + e6*24 + base.I32_trunc_sat_f64_u(lV)
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = az
	fa = e6
	goto aa
cm:
	e2 = e0
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[110])) = az
	e8 = aA
	goto Z
}
func Fn866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, bj, b, ae, R, af, ag, S, A, bk, bl, bm, bn, n, bo, ah int32
	var B, ai, c, g, v, w, aj, d, ak, al, o, bp, bq, br, am, bs int32
	var an, C, bt, bu, ao, p, bv, bw, bx, ap, by, aq, ar, as, at, e int32
	var bz, x, au, q, bA, bB, bC, av, bD, aw, ax, bE, ay, az, T, bF int32
	var aA, aB, U, D, bG, bH, bI, bJ, y, bK, aC, E, aD, z, aE, r int32
	var bL, bM, bN, aF, bO, aG, F, bP, aH, s, bQ, bR, bS, aI, bT, aJ int32
	var aK, bU, aL, aM, bV, G, bW, V, bX, bY, bZ, H, I, b0, aN, aO int32
	var aP, aQ, b1, b2, W, b3, aR, aS, b4, b5, b6, aT, aU, aV, b7, aW int32
	var J, aX, aY, K, b8, b9, X, ca, L, N, cb, cc, O, cd, ce, aZ int32
	var Y, a0, Z, a1, P, cf, cg int32
	var t, h, a2, ch, ci, cj, a3, ck, cl, i, a4, cm, cn, co, cp, cq int64
	var a5, cr, cs, j, a6, ct, cu, cv, cw, cx, a7, cy, cz, a8, cA, cB int64
	var cC, a9, ba, cD, k, bb, cE, cF, cG, cH, cI, bc, cJ, cK, l, bd int64
	var cL, cM, cN, cO, cP, be, cQ, cR, bf, cS, cT, cU, bg, cV, cW, bh int64
	var cX int64
	var cY, f, aa, cZ, u, ab, Q, c0, bi, ac, c1, c2, c3, c4, c5, c6 float64
	var c7, c8, c9 float64
	_, _ = bu, bZ
	ad = 0
	t = 0
	bj = m.G0
	b = bj - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	ae = 8
	R = Fn859(m, ae, ad)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[19]))))
	S = af * 12
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	if uint32(bk) <= uint32(A) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20]))) = A + ag
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	bm = 72
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(A)>>4)))) = uint8(bm)
	n = A
y:
	bo = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ah + n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ae
	ai = n + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	base.MemoryFill(m, ah+ai, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(n)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = c + base.I32_trunc_sat_f64_u(cY)
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v < 1 {
		goto n
	}
	w = c + n
	f = base.F64_convert_i32_s(l1)
	aj = 0
	d = aj
	ak = aj
o:
	aa = base.F64_convert_i32_s(d)
	if -1 < d {
		o = d
		goto z
	}
	if base.F64_gt(aa, float64(0)) != 0 {
		goto A
	}
	al = 0
B:
	o = al
z:
	if 2147483646 < uint32(o) {
		goto p
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(o)) != 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bp) <= uint32(o) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bq) <= uint32(o) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+br+o<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
d:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
D:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	an = base.I32_trunc_sat_f64_u(cZ)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(an)
	C = c + an
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_eq(base.F64_convert_i32_u(bt), f) != 0 {
		goto E
	}
	bu = base.B2i32(-1 < l1)
	if -1 < l1 {
		p = l1
		goto F
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto G
	}
	ao = 0
H:
	p = ao
F:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bv) <= uint32(p) {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bw) <= uint32(p) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bx+p<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
f:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
J:
	u = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_s(u)
K:
	ab = base.F64_convert_i32_s(e)
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if bz == 0 {
		goto L
	}
	Q = float64(0)
	x = 0
M:
	if -1 < x {
		q = x
		goto N
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto O
	}
	au = 0
P:
	q = au
N:
	if 2147483646 < uint32(q) {
		goto s
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(q)) != 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bA) <= uint32(q) {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bB) <= uint32(q) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+bC+q<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
h:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
R:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ab
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	cA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	cC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aw = Fn1863(m, b+160, b+144)
	a = m.M
	if aw != 2 {
		ay = aw
		goto S
	}
	if a9 == 2 {
		goto i
	}
	if a9&4294967167 != 67 {
		goto i
	}
	if e != 0 {
		goto i
	}
	ax = base.I32_trunc_sat_f64_u(c0)
	if ax == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+ax)))
	ay = base.B2i32(bE == 0)
S:
	if ay != 0 {
		goto t
	}
i:
	az = x + 1
	if az < x {
		goto T
	}
	T = az
U:
	bi = base.F64_convert_i32_s(T)
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(bi, base.F64_convert_i32_u(bF)) != 0 {
		Q = bi
		x = T
		goto M
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ab
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	cD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	Fn1842(m, b+432, n, b+128)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[19]))))
	U = aA * 12
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	bG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	if uint32(bG) <= uint32(D) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20]))) = D + aB
	bH = *(*int32)(unsafe.Add(a, _consts[22]))
	bI = 72
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(D)>>4)))) = uint8(bI)
	y = D
W:
	bK = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aC + y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aD = y + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, aC+aD, int32(0), int32(32))
	if v <= d {
		goto X
	}
	z = d
Y:
	ac = base.F64_convert_i32_s(z)
	if -1 < z {
		r = z
		goto Z
	}
	if base.F64_gt(ac, float64(0)) != 0 {
		goto aa
	}
	aE = 0
ab:
	r = aE
Z:
	if 2147483646 < uint32(r) {
		goto u
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(r)) != 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bL) <= uint32(r) {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bM) <= uint32(r) {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bN+r<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
k:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aG = base.I32_trunc_sat_f64_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aG)
	F = c + aG
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.F64_gt(base.F64_convert_i32_u(bP), f) == 0 {
		goto b
	}
	if -1 < l1 {
		s = l1
		goto ae
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto af
	}
	aH = 0
ag:
	s = aH
ae:
	if 2147483646 < uint32(s) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bQ) <= uint32(s) {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bR) <= uint32(s) {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bS+s<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ab
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	cS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	cU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aJ = Fn1863(m, b+48, b+32)
	a = m.M
	if aJ != 2 {
		aL = aJ
		goto aj
	}
	if bg == 2 {
		goto b
	}
	if bg&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	aK = base.I32_trunc_sat_f64_u(c2)
	if aK == 0 {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+aK)))
	aL = base.B2i32(bU == 0)
aj:
	if aL == 0 {
		goto b
	}
ak:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	Fn1842(m, b+432, y, b+16)
	a = m.M
b:
	aM = z + 1
	if v != aM {
		z = aM
		goto Y
	}
X:
	bV = 0
	G = Fn859(m, 9, bV)
	a = m.M
	bW = m.G0
	V = bW - 16
	m.G0 = V
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if bX&2 != 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = bY
am:
	b7 = 0
	aW = Fn859(m, 1, b7)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(aV+aW*24+base.I32_trunc_sat_f64_u(c6))+4)) = e
	J = aW
an:
	m.G0 = V + 16
	aX = c + G*24
	c7 = *(*float64)(unsafe.Add(a, _consts[113]))
	aY = base.I32_trunc_sat_f64_u(c7)
	K = aX + aY
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if b8 != -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
ap:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	cX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	X = Fn866(m, b, l1+1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, _consts[113]))
	L = base.I32_trunc_sat_f64_u(c8)
	N = aX + L
	cb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cb != -1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = X
ar:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = X
	O = c + R*24 + L
	cd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cd != -1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = G
at:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = G
t:
	aZ = d + 1
	if aZ < d {
		goto au
	}
	Y = aZ
av:
	if Y < v {
		d = Y
		goto o
	}
	if ak&1 == 0 {
		goto n
	}
aw:
	a0 = 0
	Z = Fn859(m, a0, a0)
	a = m.M
	c9 = *(*float64)(unsafe.Add(a, _consts[113]))
	a1 = base.I32_trunc_sat_f64_u(c9)
	P = c + R*24 + a1
	cf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cf != -1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Z
ay:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = Z
n:
	m.G0 = b + 448
	return R
x:
	bn = Fn1760(m, ag, 72)
	a = m.M
	n = bn
	goto y
A:
	al = -1
	goto B
c:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	goto d
p:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aa
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn789(m, b+368, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
C:
	if h&4398046511104 != 0 {
		am = b + 432
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
a:
	return 0
e:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	goto f
E:
	aq = 1
	ar = d + aq
	if ar < v {
		d = ar
		ak = aq
		goto o
	}
	goto aw
G:
	ao = -1
	goto H
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	cm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	co = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	Fn789(m, b+432, b+224, b+208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	goto J
I:
	if i&4398046511104 != 0 {
		ap = b + 432
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
r:
	if base.F64_lt(u, float64(0)) != 0 {
		goto az
	}
	as = 2147483647
aA:
	if base.F64_ne(u, u) != 0 {
		goto aB
	}
	at = as
aC:
	e = at
	goto K
az:
	as = -2147483648
	goto aA
aB:
	at = 0
	goto aC
O:
	au = -1
	goto P
g:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	goto h
s:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Q
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	ct = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	cv = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	Fn789(m, b+432, b+192, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	goto R
Q:
	if j&4398046511104 != 0 {
		av = b + 432
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
T:
	T = 2147483647
	goto U
V:
	bJ = Fn1760(m, aB, 72)
	a = m.M
	y = bJ
	goto W
aa:
	aE = -1
	goto ab
j:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	goto k
u:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	cE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	Fn789(m, b+432, b+112, b+96)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	goto ad
ac:
	if k&4398046511104 != 0 {
		aF = b + 432
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
af:
	aH = -1
	goto ag
l:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	goto m
v:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	cL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	cN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	Fn789(m, b+432, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	goto ai
ah:
	if l&4398046511104 != 0 {
		aI = b + 432
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
al:
	bZ = 0
	H = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn861(m, V, 1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, _consts[110]))
	c3 = *(*float64)(unsafe.Add(a, _consts[111]))
	aN = b0<<3 + base.I32_trunc_sat_f64_u(c3)
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto aD
	}
	aP = aO
aE:
	aQ = I + aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[110]))
	W = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = b2 + W
	b3 = *(*int32)(unsafe.Add(a, _consts[107]))
	aR = Fn753(m, H, W, base.B2i32(b3&144 == b1))
	a = m.M
	if W < aR {
		goto w
	}
	c4 = *(*float64)(unsafe.Add(a, _consts[111]))
	aS = I + base.I32_trunc_sat_f64_u(c4) + H<<3
	b4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b4 != e {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b5 == e {
		goto aF
	}
w:
	b6 = 0
	aT = Fn859(m, 2, b6)
	a = m.M
	c5 = *(*float64)(unsafe.Add(a, _consts[113]))
	aU = I + aT*24 + base.I32_trunc_sat_f64_u(c5)
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = H
	J = aT
	goto an
aD:
	aP = aN
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[110])) = H
	aV = I
	goto am
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(c+b9*24+aY)+16)) = J
	goto ap
aq:
	cc = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cc*24+L)+16)) = X
	goto ar
as:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ce*24+L)+16)) = G
	goto at
au:
	Y = 2147483647
	goto av
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cg*24+a1)+16)) = Z
	goto ay
}
func Fn882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, I, J, K, L, v, n, aC, aD, aE, w, e, x, y, aF int32
	var N, O, aG, aH, z, aI, P, Q, aJ, A, aK, R, S, aL, B, aM int32
	var T, U, aN, C, aO, V, W, aP, D, aQ, X, Y, aR, E, aS, Z int32
	var aa, aT, F, aU, ab, ac int32
	var k, aV, ad, l, ae, aW, aX, o, af, aY, aZ, a0, p, ag, a1, a2 int64
	var a3, q, ah, a4, a5, a6, ai, r, a7, a8, a9, aj, s, ba, bb, bc int64
	var ak, t, bd, be, bf, al, u, bg, bh, bi int64
	var j, h, am, an, ao, ap, G, g, aq, bj, ar, as, at, au, av, f float64
	var c, d, i, aw, ax, ay, az, H, aA float64
	_, _, _, _, _, _, _, _ = aG, aH, aJ, aL, aN, aP, aR, aT
	aB = m.G0
	b = aB - 592
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	am = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(am, j) == 0 {
		goto f
	}
	g = base.F64_add(h, float64(-1))
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	K = 195
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[19]))))
	v = J * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	if uint32(aC) <= uint32(n) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))) = n + L
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(n)>>4)))) = uint8(K)
	w = n
h:
	e = I + w
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 195
	aq = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aq
	if base.F64_lt(g, float64(0)) != 0 {
		goto i
	}
	if base.F64_ge(g, float64(10000)) == 0 {
		goto j
	}
i:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	bj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	x = I + base.I32_trunc_sat_f64_u(bj)
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = g
	if base.F64_gt(g, float64(0)) != 0 {
		goto k
	}
	ar = float64(45)
l:
	aF = base.I32_trunc_sat_f64_s(ar)
	*(*uint8)(unsafe.Add(a, uint32(x+y)+4)) = uint8(aF)
	N = -1
	if N < y {
		goto m
	}
	O = N
n:
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_abs(g)
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	ae = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aG = Fn612(m, b+320, b+304, b+288)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = 45
	*(*uint8)(unsafe.Add(a, uint32(e+z)+4)) = uint8(aI)
	P = -1
	if P < z {
		goto p
	}
	Q = P
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
	as = float64(0)
	at = float64(1)
	au = float64(400)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, au)), au)), as) != 0 {
		f = at
		goto d
	}
	av = float64(100)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, av)), av)), float64(0)) != 0 {
		goto r
	}
	if base.F64_eq(base.F64_add(g, base.F64_mul(base.F64_floor(base.F64_mul(g, float64(0.25))), float64(-4))), float64(0)) != 0 {
		f = at
		goto d
	}
r:
	f = float64(0)
d:
	c = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(g, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(g, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(g, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(g, float64(-1901)), float64(100))))))
	if base.F64_lt(c, float64(31)) != 0 {
		d = as
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(59))) == 0 {
		goto s
	}
	d = float64(1)
a:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(d, float64(1))
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	ag = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	aJ = Fn612(m, b+272, b+256, b+240)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = 45
	*(*uint8)(unsafe.Add(a, uint32(e+A)+4)) = uint8(aK)
	R = -1
	if R < A {
		goto t
	}
	S = R
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	if base.F64_ne(d, float64(0)) != 0 {
		goto v
	}
	i = base.F64_add(c, float64(1))
b:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = i
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	ah = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	aL = Fn612(m, b+224, b+208, b+192)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = 84
	*(*uint8)(unsafe.Add(a, uint32(e+B)+4)) = uint8(aM)
	T = -1
	if T < B {
		goto w
	}
	U = T
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	aw = base.F64_floor(base.F64_div(j, float64(3.6e+06)))
	ax = float64(24)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_sub(aw, base.F64_mul(base.F64_floor(base.F64_div(aw, ax)), ax))
	ai = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aN = Fn612(m, b+176, b+160, b+144)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = 58
	*(*uint8)(unsafe.Add(a, uint32(e+C)+4)) = uint8(aO)
	V = -1
	if V < C {
		goto y
	}
	W = V
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	ay = base.F64_floor(base.F64_div(j, float64(60000)))
	az = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_sub(ay, base.F64_mul(base.F64_floor(base.F64_div(ay, az)), az))
	aj = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	aP = Fn612(m, b+128, b+112, b+96)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = 58
	*(*uint8)(unsafe.Add(a, uint32(e+D)+4)) = uint8(aQ)
	X = -1
	if X < D {
		goto A
	}
	Y = X
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
	H = base.F64_floor(base.F64_div(j, float64(1000)))
	aA = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_sub(H, base.F64_mul(base.F64_floor(base.F64_div(H, aA)), aA))
	ak = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	aR = Fn612(m, b+80, b+64, b+48)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = 46
	*(*uint8)(unsafe.Add(a, uint32(e+E)+4)) = uint8(aS)
	Z = -1
	if Z < E {
		goto C
	}
	aa = Z
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_sub(j, base.F64_mul(H, float64(1000)))
	al = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	bg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	aT = Fn612(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = aq
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = 90
	*(*uint8)(unsafe.Add(a, uint32(e+F)+4)) = uint8(aU)
	ab = -1
	if ab < F {
		goto E
	}
	ac = ab
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
	m.G0 = b + 592
	return
f:
	an = float64(366)
	ao = float64(400)
	if base.F64_eq(base.F64_sub(h, base.F64_mul(base.F64_floor(base.F64_div(h, ao)), ao)), float64(0)) != 0 {
		G = an
		goto e
	}
	ap = float64(100)
	if base.F64_eq(base.F64_sub(h, base.F64_mul(base.F64_floor(base.F64_div(h, ap)), ap)), float64(0)) != 0 {
		goto G
	}
	if base.F64_eq(base.F64_add(h, base.F64_mul(base.F64_floor(base.F64_mul(h, float64(0.25))), float64(-4))), float64(0)) != 0 {
		G = an
		goto e
	}
G:
	G = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(G, float64(8.64e+07)), am), j) == 0 {
		g = h
		goto c
	}
	g = base.F64_add(h, float64(1))
	goto c
g:
	aE = Fn1760(m, L, K)
	a = m.M
	w = aE
	goto h
j:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = g
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	af = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	aH = Fn612(m, b+368, b+352, b+336)
	a = m.M
	goto o
k:
	ar = float64(43)
	goto l
m:
	O = y
	goto n
p:
	Q = z
	goto q
s:
	if base.F64_lt(c, base.F64_add(f, float64(90))) != 0 {
		d = float64(2)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(120))) != 0 {
		d = float64(3)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(151))) != 0 {
		d = float64(4)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(181))) != 0 {
		d = float64(5)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(212))) != 0 {
		d = float64(6)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(243))) != 0 {
		d = float64(7)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(273))) != 0 {
		d = float64(8)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(304))) != 0 {
		d = float64(9)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(334))) != 0 {
		d = float64(10)
		goto a
	}
	d = float64(11)
	goto a
t:
	S = A
	goto u
v:
	if base.F64_ne(d, float64(1)) == 0 {
		i = base.F64_add(c, float64(-30))
		goto b
	}
	if base.F64_ne(d, float64(2)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-58)), f)
		goto b
	}
	if base.F64_ne(d, float64(3)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-89)), f)
		goto b
	}
	if base.F64_ne(d, float64(4)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-119)), f)
		goto b
	}
	if base.F64_ne(d, float64(5)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-150)), f)
		goto b
	}
	if base.F64_ne(d, float64(6)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-180)), f)
		goto b
	}
	if base.F64_ne(d, float64(7)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-211)), f)
		goto b
	}
	if base.F64_ne(d, float64(8)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-242)), f)
		goto b
	}
	if base.F64_ne(d, float64(9)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-272)), f)
		goto b
	}
	if base.F64_ne(d, float64(10)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-303)), f)
		goto b
	}
	i = base.F64_sub(base.F64_add(c, float64(-333)), f)
	goto b
w:
	U = B
	goto x
y:
	W = C
	goto z
A:
	Y = D
	goto B
C:
	aa = E
	goto D
E:
	ac = F
	goto F
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, u, o, S, T, U, h, V, W, X, Y, v, w int32
	var Z, aa, p, ab, ac, ad, i, ae, af, ag, ah, x, y, ai, aj, ak int32
	var al, am, an, z, A, ao, ap, aq, j, ar, as, at, k, au, av, aw int32
	var l, ax, ay, az, B, aA, aB, aC, aD, C, D, aE, aF, aG, aH, n int32
	var aI, aJ, aK, aL int32
	var c, aM, aN, E, aO, aP, q, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, d, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, bb, r int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, e, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, f, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var g, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr int64
	var G, H, I, J, s, cs, K, L, N, O, t, ct, cu, cv, cw float64
	_, _, _, _ = as, av, ay, aJ
	P = m.G0
	b = P - 3024
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+944)) < 131073 {
		goto g
	}
	Fn390(m, b+944)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch u + -11 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if u == 72 {
		goto n
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	Fn1867(m, b+896, b+144, 103656, 1288056)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if al == 6 {
		goto o
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	Fn1165(m, b+864, b+128, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
p:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
b:
	m.G0 = b + 3024
	return
a:
	return
h:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto b
c:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	Fn962(m, b+928, b+192, b+176, b+160)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto h
i:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	goto b
d:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	Fn911(m, b+928, b+432, b+416, b+400)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
n:
	az = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(cv))+12))
	if aA == az {
		goto q
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bN
	Fn1867(m, b+912, b+832, 103656, 1286400)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if aC == 6 {
		goto r
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bV
	Fn1165(m, b+864, b+816, b+800, b+784, b+768)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b3
s:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto b
t:
	aw = m.G0
	l = aw - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(l))) = 33561770
	ax = *(*int32)(unsafe.Add(a, _consts[120]))
	ay = Fn1732(m, ax, 33561788, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	at = m.G0
	k = at - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561770
	au = *(*int32)(unsafe.Add(a, _consts[120]))
	av = Fn1732(m, au, 33561788, k)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aq = m.G0
	j = aq - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561770
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	as = Fn1732(m, ar, 33561788, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	Fn993(m, b+848, b+624)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(F+-1) {
		goto w
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+848))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto k
	}
	goto d
l:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	Fn993(m, b+880, b+384)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(E+-1) {
		goto x
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+880))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto c
	}
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	Fn1867(m, b+912, b+352, 103656, 1286256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if W == 6 {
		goto z
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	Fn1165(m, b+864, b+336, b+320, b+304, b+288)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
A:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	goto h
x:
	if E == 0 {
		goto c
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	o = b + 368
	q = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if q != 1 {
		goto B
	}
	I = *(*float64)(unsafe.Add(a, uint32(o)))
	J = float64(0)
	h = base.F64_gt(I, J) | base.F64_lt(I, J)
e:
	if h == 0 {
		goto c
	}
	goto y
B:
	s = *(*float64)(unsafe.Add(a, uint32(o)))
	if q&-129 == 67 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[1]))
		U = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(s))))
		h = base.B2i32(U != S)
		goto e
	}
	if q == 4 {
		h = base.F64_ne(s, float64(0))
		goto e
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto e
z:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+912))
	v = base.I32_trunc_sat_f64_u(cs)
	w = *(*int32)(unsafe.Add(a, uint32(Y+v)))
	if 1274 <= uint32(w) {
		goto v
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[121])))
	m.T0[Z].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(v)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto A
k:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	Fn1867(m, b+912, b+592, 103656, 1286328)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if af == 6 {
		goto C
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	Fn1165(m, b+864, b+576, b+560, b+544, b+528)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
D:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bt
	goto i
w:
	if F == 0 {
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bb
	p = b + 608
	r = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if r != 1 {
		goto E
	}
	N = *(*float64)(unsafe.Add(a, uint32(p)))
	O = float64(0)
	i = base.F64_gt(N, O) | base.F64_lt(N, O)
f:
	if i == 0 {
		goto d
	}
	goto k
E:
	t = *(*float64)(unsafe.Add(a, uint32(p)))
	if r&-129 == 67 {
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[1]))
		ad = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(t))))
		i = base.B2i32(ad != ab)
		goto f
	}
	if r == 4 {
		i = base.F64_ne(t, float64(0))
		goto f
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto f
C:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+912))
	x = base.I32_trunc_sat_f64_u(ct)
	y = *(*int32)(unsafe.Add(a, uint32(ah+x)))
	if 1274 <= uint32(y) {
		goto u
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[121])))
	m.T0[ai].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(x)|8589934592, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto D
o:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+896))
	z = base.I32_trunc_sat_f64_u(cu)
	A = *(*int32)(unsafe.Add(a, uint32(an+z)))
	if 1274 <= uint32(A) {
		goto t
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	ao = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[121])))
	m.T0[ao].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(z)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
F:
	aH = m.G0
	n = aH - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561770
	aI = *(*int32)(unsafe.Add(a, _consts[120]))
	aJ = Fn1732(m, aI, 33561788, n)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b9
	Fn583(m, b+928, b+672, b+656, b+640)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto s
r:
	cw = *(*float64)(unsafe.Add(a, uint32(b)+912))
	C = base.I32_trunc_sat_f64_u(cw)
	D = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if 1274 <= uint32(D) {
		goto F
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = g
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	aE = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[121])))
	m.T0[aE].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(C)|8589934592, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
