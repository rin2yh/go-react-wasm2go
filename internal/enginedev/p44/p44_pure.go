package p44

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p43"
	"unsafe"
)

func Fn44(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a4, b, a5, a6, a7, c, t, a8, u, f, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, K, bq, L, br, bs int32
	var v, k, bt, bu, bv, bw, N, bx, O, P, Q, by, R, S, T, bz int32
	var bA, bB, U, V, W, bC, X, Y, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var Z, bL, aa, ab, ac, bM, ad, ae, bN, af, ag, bO, bP, ah, bQ, bR int32
	var ai, A, bS, aj, g, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, ak, cb, h, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy int32
	var d, al, am, cz, cA, an, cB, cC, ao, ap, aq, cD, cE, cF, cG, cH int64
	var ar, cI, cJ, as, cK, cL, cM, cN, cO, cP, at, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, au, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var av, da, aw, db, dc, dd, de, ax, ay, df, dg, dh, di, az, aA, dj int64
	var dk, dl, dm, dn, do, aB, aC, dp, dq, dr, ds, dt, w, du, dv, dw int64
	var dx, B, aD, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, aE int64
	var x, q, dO, dP, r, C, aF, l, aG, D, aH, dQ, i, aI, E, aJ float64
	var dR, n, aK, F, aL, o, aM, G, aN, dS, e, aO, p, aP, H, aQ float64
	var dT, j, aR, I, aS, dU, aT, aU, aV, y, aW, aX, s, aY, dV, aZ float64
	var a0, z, a1, J, a2, dW, dX, a3, dY float64
	_, _ = bt, bu
	a4 = m.G0
	b = a4 - 2928
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(a5-(b+848)) < 131073 {
		goto h
	}
	Fn1437(m, b+848)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	c = a7 + l1
	x = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = -4615739258092021350
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	al = base.I64_extend_i32_u(u)
	if al&127 != 67 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(q)
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a9 != f {
		goto o
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = ba
o:
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	if bb != f {
		goto p
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = bc
p:
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	if bd != f {
		goto q
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = be
q:
	bf = *(*int32)(unsafe.Add(a, _consts[11]))
	if bf != f {
		goto r
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bg
r:
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	if bh != f {
		goto s
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = bi
s:
	bj = *(*int32)(unsafe.Add(a, _consts[15]))
	if bj != f {
		goto t
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = bk
t:
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	if bl != f {
		goto u
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = bm
u:
	bn = *(*int32)(unsafe.Add(a, _consts[19]))
	if bn != f {
		goto i
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = bo
i:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = int64(-9223372036854775807 - 1)
	dO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	am = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = am
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	bq = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(bq)
	Fn3743(m, l1)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	br = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(br)
	dP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = am
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cA
	Fn3826(m, b+832, b+592, 86328, 1317032)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+832))
	an = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if an != 1 {
		goto v
	}
	if base.F64_eq(r, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(r, float64(11)) != 0 {
		goto b
	}
	if base.F64_eq(r, float64(15)) != 0 {
		goto b
	}
	if base.F64_eq(r, float64(22)) != 0 {
		goto j
	}
k:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c7
	Fn1062(m, b+2912, l1, b+576)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	e = base.F64_convert_i32_u(l1)
e:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c9
	Fn3826(m, b+2912, b+304, 122232, 1320848)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	da = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = da
	aw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	aO = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = base.I64_extend_i32_u(Z) & 255
	if av == 1 {
		aa = b + 832
		goto w
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	Fn1533(m, b+2912, b+288)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aa = b + 2912
w:
	p = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
y:
	if Z&255 == 1 {
		j = aO
		goto z
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	Fn1533(m, b+2896, b+272)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	j = dT
z:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
B:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	af = 1
	dU = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	ag = base.B2i32(bN != af) | base.F64_ne(dU, base.F64_convert_i32_s(ae&ac))
	aT = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aT
	if ag != af {
		y = aT
		goto C
	}
	aU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = aU
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ay
	if ax != ay {
		goto D
	}
	ah = base.F64_ge(aU, float64(0))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	aV = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aV
	y = aV
C:
	aW = float64(0)
	if base.F64_gt(y, aW)|base.F64_lt(y, aW) != 1 {
		s = y
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	aX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = aX
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aA
	if az != aA {
		goto G
	}
	ai = base.F64_ge(aX, float64(0))
H:
	s = base.F64_convert_i32_u(ai)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = s
	aY = float64(0)
	if base.F64_gt(s, aY)|base.F64_lt(s, aY) != 1 {
		J = s
		goto I
	}
	dV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dV
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(A) & 255
	if 1 < uint32((A+-1)&255) {
		goto J
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		goto f
	}
l:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dt
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = a1
	if 1 < uint64(w+-1) {
		goto K
	}
	J = a1
I:
	a2 = float64(0)
	if base.F64_gt(J, a2)|base.F64_lt(J, a2) == 1 {
		goto m
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(t) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	if t&255 != 1 {
		goto L
	}
	if base.F64_ge(x, float64(0)) == 0 {
		goto c
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(ct)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = x
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = al & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	if u&255 != 1 {
		goto M
	}
	if base.F64_ge(q, float64(0)) == 0 {
		goto d
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(cw)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = q
d:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = dP
	if uint32(L&255) < 3 {
		goto N
	}
	Fn3743(m, l1)
	a = m.M
N:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = dO
	if uint32(K&255) < 3 {
		goto O
	}
	Fn3743(m, l1)
	a = m.M
O:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	m.G0 = b + 2928
	return
a:
	return
P:
	Fn3714(m, 42, 85048)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cY
	Fn3826(m, b+800, b+384, 5712, 1317104)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dS
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	Fn38(m, b+2912, l1, b+368, b+352, b+336)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c5
	Fn1062(m, b+2912, l1, b+320)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	e = base.F64_convert_i32_u(l1)
	goto e
j:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cC
	Fn3826(m, b+816, b+560, 146200, 1320632)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	Fn3826(m, b+2912, b+544, 147240, 1320704)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cD
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	aF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aF
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(N) & 255
	if aq == 1 {
		O = b + 816
		goto Q
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cF
	Fn1533(m, b+2912, b+528)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	O = b + 2912
Q:
	l = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
S:
	if N&255 == 1 {
		i = aF
		goto T
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	Fn1533(m, b+2896, b+512)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	i = dQ
T:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
V:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	T = S & Q
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(T)
	if T == 0 {
		e = C
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if bz == 0 {
		goto P
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	cI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cJ
	as = 4684299140715249664
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	Fn1787(m, b+736, b+496, b+480, 1683317157)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cK
	dR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dR
	cL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if cL == 1 {
		U = b + 736
		goto W
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cN
	Fn1533(m, b+2896, b+464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	U = b + 2896
W:
	n = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
Y:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cP
	Fn1533(m, b+608, b+448)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(W & (Y ^ -1))
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	cS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	Fn1569(m, b+2912, b+432, 147240, b+416, 1320776, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cU
	Fn1062(m, b+2912, l1, b+400)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	e = C
	goto e
v:
	v = base.I32_trunc_sat_f64_u(r)
	k = base.I32_wrap_i64(an)
	bt = base.B2i32(k != 1)
	if k != 1 {
		goto ab
	}
	if v == 0 {
		goto b
	}
ab:
	if k != 1 {
		goto ac
	}
	if v == 11 {
		goto b
	}
ac:
	bu = base.B2i32(k != 1)
	if k != 1 {
		goto ad
	}
	if v == 15 {
		goto b
	}
ad:
	if k != 1 {
		goto k
	}
	if v != 22 {
		goto k
	}
	goto j
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		P = 0
		goto ae
	}
	aG = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aG)), l)
	if base.F64_lt(D, float64(0)) != 0 {
		goto af
	}
	aH = D
ag:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
ae:
	Q = P
	goto S
af:
	aH = base.F64_add(D, aG)
	goto ag
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		R = 0
		goto ah
	}
	aI = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aI)), i)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ai
	}
	aJ = E
aj:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
ah:
	S = R
	goto V
ai:
	aJ = base.F64_add(E, aI)
	goto aj
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		V = 0
		goto ak
	}
	aK = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aK)), n)
	if base.F64_lt(F, float64(0)) != 0 {
		goto al
	}
	aL = F
am:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
ak:
	W = V
	goto Y
al:
	aL = base.F64_add(F, aK)
	goto am
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		X = 0
		goto an
	}
	aM = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aM)), o)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ao
	}
	aN = G
ap:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
an:
	Y = X
	goto aa
ao:
	aN = base.F64_add(G, aM)
	goto ap
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ab = 0
		goto aq
	}
	aP = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aP)), p)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ar
	}
	aQ = H
as:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
aq:
	ac = ab
	goto y
ar:
	aQ = base.F64_add(H, aP)
	goto as
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ad = 0
		goto at
	}
	aR = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aR)), j)
	if base.F64_lt(I, float64(0)) != 0 {
		goto au
	}
	aS = I
av:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aS))
at:
	ae = ad
	goto B
au:
	aS = base.F64_add(I, aR)
	goto av
D:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	bO = Fn3820(m, b+256, b+240)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ah = base.B2i32(bO < 1)
	goto E
G:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	bQ = Fn3820(m, b+224, b+208)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ai = base.B2i32(bQ < 1)
	goto H
m:
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dw
	dW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = dW
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dx
	dX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dX
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	if B&127 != 67 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(a3)
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	if cc != h {
		goto aw
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = cd
aw:
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	if ce != h {
		goto ax
	}
	cf = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = cf
ax:
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	if cg != h {
		goto ay
	}
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ch
ay:
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	if ci != h {
		goto az
	}
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cj
az:
	ck = *(*int32)(unsafe.Add(a, _consts[13]))
	if ck != h {
		goto aA
	}
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = cl
aA:
	cm = *(*int32)(unsafe.Add(a, _consts[15]))
	if cm != h {
		goto aB
	}
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cn
aB:
	co = *(*int32)(unsafe.Add(a, _consts[17]))
	if co != h {
		goto aC
	}
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cp
aC:
	cq = *(*int32)(unsafe.Add(a, _consts[19]))
	if cq != h {
		goto n
	}
	cr = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = cr
n:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aD
	dY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = dY
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	dF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	Fn362(m, b+2912, l1, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto g
K:
	if w == 0 {
		goto g
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dv
	cb = Fn3700(m, b+144)
	a = m.M
	if cb == 0 {
		goto g
	}
	goto m
f:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	aB = base.I64_extend_i32_u(aj)
	aC = aB & 255
	z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if aB&127 != 67 {
		goto aD
	}
	g = base.I32_trunc_sat_f64_u(z)
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	if bT != g {
		goto aE
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = bU
aE:
	bV = *(*int32)(unsafe.Add(a, _consts[7]))
	if bV != g {
		goto aF
	}
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = bW
aF:
	bX = *(*int32)(unsafe.Add(a, _consts[9]))
	if bX != g {
		goto aG
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = bY
aG:
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if bZ != g {
		goto aH
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = b0
aH:
	b1 = *(*int32)(unsafe.Add(a, _consts[13]))
	if b1 != g {
		goto aI
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = b2
aI:
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b3 != g {
		goto aJ
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = b4
aJ:
	b5 = *(*int32)(unsafe.Add(a, _consts[17]))
	if b5 != g {
		goto aK
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = b6
aK:
	b7 = *(*int32)(unsafe.Add(a, _consts[19]))
	if b7 != g {
		goto aL
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = b8
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = z
aM:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ds
	b9 = Fn3820(m, b+176, b+160)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ak = base.B2i32(b9 == -1)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ak)
	goto l
J:
	if A&255 == 0 {
		goto f
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = do
	bS = Fn3700(m, b+192)
	a = m.M
	if bS != 0 {
		goto l
	}
	goto f
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = z
	if aj&255 != 1 {
		goto aM
	}
	ak = base.F64_gt(z, float64(0.05))
	goto aN
L:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dJ
	cu = Fn3820(m, b+48, b+32)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if 0 < cu {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = x
	if uint32(t&255) < 3 {
		goto c
	}
	Fn3743(m, l1)
	a = m.M
	goto c
M:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dN
	cx = Fn3820(m, b+16, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if 0 < cx {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = q
	if uint32(u&255) < 3 {
		goto d
	}
	Fn3743(m, l1)
	a = m.M
	goto d
}
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, bp, b, an, ao, D, B, L, N, O, P, Q, ap, bq, br, t int32
	var n, R, u, v, z, bs, E, bt, H, aq, bu, bv, ar, as, bw, bx int32
	var at, S, T, I, au, by, bz, av, bA, aw, bB, ax, ay, o, q, r int32
	var s, l, w, x, az, bC, bD, bE, bF, bG, bH, aA, U, bI, bJ, bK int32
	var bL, bM, g, h, i, j, c, f, d, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, V, bY, bZ, b0, W, b1, X, b2, b3, b4, b5, b6 int32
	var b7, aB, b8, aC, b9, ca, cb, cc, J, cd, aD, ce, cf, cg, ch, ci int32
	var cj, aE, Y, aF, ck, cl, cm, cn, co, cp, cq, cr, aG, cs, ct, cu int32
	var cv, aH, aI, Z, aJ, aK, cw, aa, cx, cy, cz, cA, cB, cC, cD, cE int32
	var ab, y, ac, aL, cF, aM, ad, p, cG, cH, cI, aN, aO, e, cJ, cK float64
	var F, aP, cL, K, aQ, aR, ae, aS, aT, aU, cM, aV, aW, cN, cO, cP float64
	var cQ, aX, aY, aZ, cR, a0, cS float64
	var k, cT, cU, a1, cV, cW, cX, cY, cZ, c0, c1, c2, af, ag, a2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, a3, a4, a5, a6 int64
	var a7, a8, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, ah, dA, dB, G, dC, dD, dE, dF, ai, dG int64
	var dH, dI, dJ, dK, a9, ba, dL, bb, C, dM, dN, dO, bc, dP, dQ, bd int64
	var be, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, bf, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bg, ef, bh, eg, eh, ei int64
	var ej, ek, el, aj, ak, al, am, bi, bj, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bk, bl, bm, bn, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, bo int64
	_, _, _, _, _, _ = bv, bx, by, bE, bG, bP
	A = 0
	bp = m.G0
	b = bp - 5824
	m.G0 = b
	an = 33030144
	ao = -1
	D = A
	B = A
	L = A
	N = A
	O = A
	P = A
	Q = A
	ab = float64(0)
	ap = A
A:
	if ao == 1 {
		o = D
		q = B
		r = L
		s = N
		l = O
		w = P
		x = Q
		p = ab
		az = ap
		goto h
	}
	if uint32(an) <= uint32(b+1632) {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(bq-(b+1632)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ab
	Fn1437(m, b+1632)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	n = t + l1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+992)))
	ac = *(*float64)(unsafe.Add(a, uint32(n)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = base.I64_extend_i32_u(R) & 255
	u = n + 992
	v = n + 984
	z = b + 1624
	if 1 < uint32((R+-1)&255) {
		goto B
	}
	aL = float64(0)
	if base.F64_gt(ac, aL)|base.F64_lt(ac, aL) == 1 {
		goto j
	}
	g = D
	h = B
	i = u
	j = v
	c = n
	f = t
	d = z
	e = y
b:
	dk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if uint32(an) <= uint32(b+3696) {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(bN-(b+3696)) < 131073 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	Fn1437(m, b+3696)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
k:
	if uint64(dk) < 3 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dm
	bP = Fn3700(m, b+760)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+104))
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dn
	*(*float64)(unsafe.Add(a, uint32(l6))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	do = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dp
	Fn3826(m, b+1616, b+744, 85088, 1448504)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR != 7 {
		goto l
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(cK) != 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bS != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	Fn3714(m, 42, 85048)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	m.G0 = b + 5824
	return
m:
	goto E
a:
	cv = int32(m.ExcTag)
	eS = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cv == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
h:
	if az != 0 {
		goto H
	}
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int64)(unsafe.Add(a, uint32(o))) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	cG = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = p
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c2
	Fn3826(m, b+1424, b+856, 199304, 1448288)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = p
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+976)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a2
	cH = *(*float64)(unsafe.Add(a, uint32(l)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a2
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c9
	Fn3653(m, b+1408, b+840, b+824, b+808, b+792, b+776)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = bF + -1
	g = o
	h = q
	i = r
	j = s
	c = l
	f = w
	d = x
	e = p
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	E = b + 1608
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	cF = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a1
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cV
	Fn3826(m, b+1584, b+1016, 199304, 1448216)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	H = b + 1592
	aq = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if aq != 33 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cX
	Fn1906(m, b+1440, b+1000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cZ
	bu = Fn3806(m, b+984, 26696, 8)
	a = m.M
	ad = base.F64_convert_i32_s(bu)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = ad
	if base.F64_eq(ad, float64(0)) != 0 {
		g = E
		h = H
		i = u
		j = v
		c = n
		f = t
		d = z
		e = y
		goto b
	}
	bv = 0
	ar = *(*int32)(unsafe.Add(a, _consts[40]))
	as = ar + 1
	*(*int32)(unsafe.Add(a, _consts[40])) = as
	bw = *(*int32)(unsafe.Add(a, _consts[41]))
	if ar < bw {
		aw = as
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	bx = 0
	at = *(*int32)(unsafe.Add(a, _consts[40]))
	S = *(*int32)(unsafe.Add(a, _consts[41]))
	if at <= S {
		au = S
		goto K
	}
	T = S
L:
	if T != 0 {
		goto M
	}
	I = 8
N:
	if I < at {
		T = I
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = I
	au = I
K:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[42]))
	av = Fn1433(m, bz, au*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[42])) = av
	if av != 0 {
		goto O
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if R&255 == 0 {
		g = D
		h = B
		i = u
		j = v
		c = n
		f = t
		d = z
		e = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cU
	bs = Fn3700(m, b+1032)
	a = m.M
	if bs == 0 {
		g = D
		h = B
		i = u
		j = v
		c = n
		f = t
		d = z
		e = y
		goto b
	}
	goto j
I:
	if aq == 6 {
		goto P
	}
	aM = float64(0)
Q:
	ad = aM
	goto J
P:
	aM = float64(1)
	goto Q
n:
	bB = *(*int32)(unsafe.Add(a, _consts[42]))
	ax = bB + aw*164 + -164
	ay = b + 1052
	if ay == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	o = E
	q = H
	r = u
	s = v
	l = n
	w = t
	x = z
	p = y
	az = 0
	goto h
O:
	bA = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = bA
	goto n
M:
	I = T << 1
	goto N
R:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[40]))
	aA = -1
	*(*int32)(unsafe.Add(a, _consts[40])) = bH + aA
	da = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = da
	db = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = db
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1040)))
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(U) & 255
	cI = *(*float64)(unsafe.Add(a, uint32(l)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cI
	if 1 < uint32((U+aA)&255) {
		goto S
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		g = o
		h = q
		i = r
		j = s
		c = l
		f = w
		d = x
		e = p
		goto b
	}
o:
	*(*int64)(unsafe.Add(a, uint32(q))) = 37
	*(*int64)(unsafe.Add(a, uint32(l)+1032)) = 4607182418800017408
	bJ = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+1040)) = uint8(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = p
	de = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = de
	df = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = df
	Fn3826(m, b+1568, b+952, 84560, 1448360)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a4
	Fn3826(m, b+1536, b+936, 84576, 1448432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a7
	a8 = 4684327178261757952
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a7
	di = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dj
	Fn2479(m, b+1376, b+920, b+904, b+888, b+872)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = o
	h = q
	i = r
	j = s
	c = l
	f = w
	d = x
	e = p
	goto b
S:
	if U&255 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = p
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dd
	bI = Fn3700(m, b+968)
	a = m.M
	if bI != 0 {
		g = o
		h = q
		i = r
		j = s
		c = l
		f = w
		d = x
		e = p
		goto b
	}
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+960)))
	F = *(*float64)(unsafe.Add(a, uint32(c)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = F
	ah = base.I64_extend_i32_u(V) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ah
	if 1 < uint32((V+-1)&255) {
		goto T
	}
	aP = float64(0)
	if base.F64_gt(F, aP)|base.F64_lt(F, aP) == 1 {
		goto q
	}
	K = F
	G = ah
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = G
	if 1 < uint64(G+-1) {
		goto U
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto r
	}
e:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ai
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dG
	if 1 < uint64(ai+-1) {
		goto V
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dY
	Fn293(m, l5, l1, b+424)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	cN = *(*float64)(unsafe.Add(a, uint32(l4)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn1521(m, b+1280, 2)
	a = m.M
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d3
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	J = f + base.I32_trunc_sat_f64_u(cO)
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(d1)
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = cN
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(cd)
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	if aD != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	ce = Fn3794(m, 199576)
	a = m.M
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	Fn2030(m, b+1248, b+408, 1076768, b+392)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
X:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if cg != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	Fn3714(m, 42, 85048)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto c
l:
	bV = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bV != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	Fn3714(m, 42, 85048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dt
	Fn1569(m, b+1600, b+696, 85088, b+680, 1448576, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto p
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dx
	Fn1569(m, b+1360, b+728, 199328, b+712, 1448648, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dz
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = e
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+928)))
	cL = *(*float64)(unsafe.Add(a, uint32(c)+920))
	K = base.F64_convert_i32_u(base.B2i32(bZ != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cL) != 0))
	G = 2
	goto d
T:
	if V&255 == 0 {
		K = F
		G = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dB
	bY = Fn3700(m, b+664)
	a = m.M
	if bY == 0 {
		K = F
		G = ah
		goto d
	}
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.I64_extend_i32_u(W) & 255
	if 1 < uint32((W+-1)&255) {
		goto aa
	}
	aS = float64(0)
	X = base.F64_gt(ae, aS) | base.F64_lt(ae, aS) ^ 1
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(X)
	goto e
U:
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dD
	b0 = Fn3700(m, b+648)
	a = m.M
	if b0 == 0 {
		goto e
	}
	goto r
aa:
	if W&255 == 0 {
		X = 1
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dF
	b1 = Fn3700(m, b+632)
	a = m.M
	X = base.B2i32(b1 == 0)
	goto t
s:
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dJ = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dJ
	dK = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dK
	Fn3826(m, b+1552, b+600, 84560, 1448720)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	Fn3826(m, b+1504, b+584, 84576, 1448792)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dL
	cM = *(*float64)(unsafe.Add(a, uint32(c)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cM
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[54]))
	aB = Fn3694(m, b6, 6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = aB + b8
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aC))) = b7 + 211
	bb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bb
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(aB)
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bb
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	Fn66(m, b+1456, b+568, l1, b+552, b+536, b+520)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bc+-1) {
		goto ab
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		goto g
	}
u:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bd
	be = 4686089695401082880
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bd
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dW
	Fn2479(m, b+1296, b+488, b+472, b+456, b+440)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto f
V:
	if ai == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dI
	b2 = Fn3700(m, b+616)
	a = m.M
	if b2 == 0 {
		goto f
	}
	goto s
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4681024520209825792
	goto u
ab:
	if bc == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dQ
	ca = Fn3700(m, b+504)
	a = m.M
	if ca != 0 {
		goto u
	}
	goto g
W:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(aD)
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	d7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ea
	Fn1569(m, b+1232, b+376, 146016, b+360, 1448864, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ec
	cj = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cj != 0 {
		goto v
	}
	cP = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(cP) != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 0
ac:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = bg
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l7))) = ef
	bh = bg & 4294967295
	if bh == 7 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 4607182418800017408
ae:
	Y = base.I32_wrap_i64(bh)
	if Y != 33 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	eg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eh
	Fn1906(m, b+1216, b+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	aF = Fn3806(m, b+328, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	if aF != 0 {
		goto ag
	}
	aY = float64(1)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aY
	if aF == 0 {
		goto w
	}
x:
	cn = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cn != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	Fn3714(m, 42, 85048)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto c
v:
	ed = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ee
	goto ac
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eD
	Fn294(m, l4, l1, b+184, b+168, b+152)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cr == 7 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 4607182418800017408
ak:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bk
	bl = 4686098216616198144
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	bm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bm
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn597(m, b+1088, l1, b+136, b+120, b+104)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eL
	Fn300(m, b+1072, l1, b+88, b+72, b+56)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eR
	Fn295(m, b+1056, l1, b+40, b+24, b+8)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto m
ad:
	cQ = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	aE = base.I32_trunc_sat_f64_u(cQ)
	if aE != 0 {
		goto al
	}
	aX = float64(0)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = aX
	if aE == 0 {
		goto y
	}
	goto ae
al:
	aX = float64(1)
	goto am
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	ek = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	el = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = el
	Fn3826(m, b+1200, b+312, 84560, 1448936)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	Fn3826(m, b+1184, b+296, 84576, 1449008)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = al
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bi
	bj = 4685890408918548480
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	em = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	en = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	eo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ep
	Fn2479(m, b+1168, b+280, b+264, b+248, b+232)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = er
	goto x
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	if Y != 6 {
		goto an
	}
	aZ = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aZ
	if Y == 6 {
		goto x
	}
	goto w
ag:
	aY = float64(0)
	goto ah
an:
	aZ = float64(1)
	goto ao
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	es = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ev
	Fn1569(m, b+1136, b+216, 99264, b+200, 1449080, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ex
	goto y
aj:
	cR = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	aG = base.I32_trunc_sat_f64_u(cR)
	if aG != 0 {
		goto ap
	}
	a0 = float64(0)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = a0
	if aG == 0 {
		goto m
	}
	goto ak
ap:
	a0 = float64(1)
	goto aq
F:
	aH = int32(eS)
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = b + 1052
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aK == 0 {
		goto z
	}
	if aJ == 0 {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cw == aJ {
		goto ar
	}
	aa = 0
as:
	if aa != 0 {
		cS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		cx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		cy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		cz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		cA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		cB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		cC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		ao = aa
		D = cC
		B = cD
		L = cB
		N = cA
		O = cz
		P = cy
		Q = cx
		ab = cS
		ap = aI
		goto A
	}
	Fn21(m, Z, aI)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aa = aK
	goto as
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var db, b, dc, dd, de, af, ag, H, t, df, dg, dh, di, f, dj, u int32
	var ah, ai, dk, aj, dl, ak, al, dm, dn, c, d, do, am, dp, dq, an int32
	var ao, dr, ds, ap, I, dt, du, aq, dv, ar, dw, as, at, au, J, v int32
	var dx, dy, dz, dA, n, dB, av, w, aw, ax, dC, dD, dE, ay, dF, dG int32
	var az, aA, dH, dI, aB, K, dJ, dK, aC, dL, aD, dM, aE, aF, aG, L int32
	var x, dN, dO, dP, dQ, o, dR, aH, y, aI, aJ, dS, dT, dU, aK, dV int32
	var dW, aL, aM, dX, dY, aN, N, dZ, d0, aO, d1, aP, d2, aQ, aR, aS int32
	var O, z, d3, d4, d5, d6, p, d7, aT, A, aU, aV, d8, d9, ea, aW int32
	var eb, ec, aX, aY, ed, ee, aZ, P, ef, eg, a0, eh, a1, ei, a2, a3 int32
	var a4, Q, B, ej, ek, el, em, q, en, a5, C, a6, a7, eo, ep, eq int32
	var a8, er, es, a9, ba, et, eu, bb, R, ev, ew, bc, ex, bd, ey, be int32
	var bf, bg, S, D, ez, eA, eB, eC, r, eD, bh, E, bi, bj, eE, eF int32
	var eG, bk, eH, eI, bl, bm, eJ, eK, bn, T, eL, eM, bo, eN, bp, eO int32
	var bq, br, bs, U, F, eP, eQ, eR, eS, s, eT, bt, G, bu, bv, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int32
	var fH int32
	var e, bw, bx, g, by, bz, bA, bB, fI, fJ, bC, fK, fL, fM, fN, fO int64
	var bD, fP, fQ, fR, bE, h, bF, bG, bH, bI, fS, fT, fU, fV, bJ, fW int64
	var fX, fY, fZ, f0, bK, f1, f2, f3, bL, i, bM, bN, bO, bP, f4, f5 int64
	var f6, f7, bQ, f8, f9, ga, gb, gc, bR, gd, ge, gf, bS, j, bT, bU int64
	var bV, bW, gg, gh, gi, gj, bX, gk, gl, gm, gn, gp, bY, gq, gr, gs int64
	var bZ, k, b0, b1, b2, b3, gt, gu, gv, gw, b4, gx, gy, gz, gA, gB int64
	var b5, gC, gD, gE, b6, l, b7, b8, b9, ca, gF, gG, gH, gI, cb, gJ int64
	var gK, gL, gM, gN, cc, gO, gP, gQ, gR, gS, cd, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, ce, g2, V, W, cf, cg, g3, g4, g5, g6, g7, g8 int64
	var ch, g9, ha, hb, hc, hd, he, hf, hg, hh, ci, cj, ck, cl, hi, hj int64
	var hk, hl, hm, hn, ho, hp, cm, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var X, Y, cn, co, cp, cq, hz, hA, hB, hC, hD, hE, cr, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, Z, aa, cs, ct, cu, cv, hO, hP, hQ, hR int64
	var hS, hT, cw, hU, hV, hW, hX, hY, hZ, h0, h1, h2, ab, ac, cx, cy int64
	var cz, cA, h3, h4, h5, h6, h7, h8, cB, h9, ia, ib, ic, id, ie, ig int64
	var ih, ii, ad, ae, cC, cD, cE, cF, ij, ik, il, im, in, io, cG int64
	var ip, cH, iq, cI, cJ, cK, cL, ir, cM, is, cN, cO, cP, cQ, it, cR float64
	var iu, cS, cT, cU, cV, iv, cW, iw, cX, cY, cZ, c0, ix, c1, iy, c2 float64
	var c3, c4, c5, iz, c6, iA, c7, c8, c9, da, iB, iC, iD, iE, iF, iG float64
	var iH float64
	db = m.G0
	b = db - 4464
	m.G0 = b
	if 33030144 <= uint32(b+2400) {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(dc-(b+2400)) < 131073 {
		goto b
	}
	Fn1437(m, b+2400)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e
	de = 12
	af = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[56]))))
	H = af * de
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	if uint32(df) <= uint32(t) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57]))) = t + ag
	dg = *(*int32)(unsafe.Add(a, _consts[59]))
	dh = 37
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(t)>>4)))) = uint8(dh)
	f = t
H:
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dj+f))) = l1
	u = f + 32
	ah = 0
I:
	ai = 0
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = dk + u
	*(*uint8)(unsafe.Add(a, uint32(aj+-16))) = uint8(ai)
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(aj+-24))) = bw
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = dl + u
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(ak+-8))) = bw
	al = ah + 2
	if 6 != al {
		u = u + 32
		ah = al
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dm+f)+4)) = 6
	bx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bx
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g
	by = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g
	bz = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g
	Fn2105(m, b+2384, b+1712, b+1696, b+1680)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + c
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ip
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bA)
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto J
	}
	Fn3743(m, f)
	a = m.M
J:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	am = c + do
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bB
	cH = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cH
	if bB != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	dp = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cH))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(dp)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bC
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if fK != bC {
		goto M
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	cI = float64(0)
	an = base.F64_gt(iq, cI)
	if an != 0 {
		goto N
	}
	cJ = cI
O:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cJ
	if an != 0 {
		goto c
	}
d:
	bE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bE
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	bG = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = h
	Fn2105(m, b+2288, b+1584, b+1568, b+1552)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ir
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(bH)
	if uint32(base.I32_wrap_i64(bH)) < 3 {
		goto P
	}
	Fn3743(m, f)
	a = m.M
P:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = c + dE
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bI
	cM = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cM
	if bI != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	dF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cM))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(dF)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bJ
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if fW != bJ {
		goto S
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	cN = float64(0)
	az = base.F64_gt(is, cN)
	if az != 0 {
		goto T
	}
	cO = cN
U:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cO
	if az != 0 {
		goto e
	}
f:
	bL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bL
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = i
	bM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i
	bN = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = i
	Fn2105(m, b+2272, b+1456, b+1440, b+1424)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	it = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = it
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(bO)
	if uint32(base.I32_wrap_i64(bO)) < 3 {
		goto V
	}
	Fn3743(m, f)
	a = m.M
V:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = c + dU
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bP
	cR = *(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cR
	if bP != 72 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	dV = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cR))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(dV)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bQ
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if f8 != bQ {
		goto Y
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	cS = float64(0)
	aL = base.F64_gt(iu, cS)
	if aL != 0 {
		goto Z
	}
	cT = cS
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cT
	if aL != 0 {
		goto g
	}
h:
	bS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bS
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = j
	bT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j
	bU = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j
	Fn2105(m, b+2256, b+1328, b+1312, b+1296)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = iv
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(bV)
	if uint32(base.I32_wrap_i64(bV)) < 3 {
		goto ab
	}
	Fn3743(m, f)
	a = m.M
ab:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = c + ea
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bW
	cW = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cW
	if bW != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	eb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cW))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(eb)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bX
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if gk != bX {
		goto ae
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	cX = float64(0)
	aX = base.F64_gt(iw, cX)
	if aX != 0 {
		goto af
	}
	cY = cX
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cY
	if aX != 0 {
		goto i
	}
j:
	bZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bZ
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = k
	b0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = k
	b1 = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k
	Fn2105(m, b+2240, b+1200, b+1184, b+1168)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ix
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(b2)
	if uint32(base.I32_wrap_i64(b2)) < 3 {
		goto ah
	}
	Fn3743(m, f)
	a = m.M
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = c + eq
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b3
	c1 = *(*float64)(unsafe.Add(a, uint32(a8)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = c1
	if b3 != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	er = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c1))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(er)
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = b4
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if gx != b4 {
		goto ak
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	c2 = float64(0)
	a9 = base.F64_gt(iy, c2)
	if a9 != 0 {
		goto al
	}
	c3 = c2
am:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = c3
	if a9 != 0 {
		goto k
	}
l:
	b6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b6
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = l
	b7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = l
	b8 = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	Fn2105(m, b+2224, b+1072, b+1056, b+1040)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = iz
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(b9)
	if uint32(base.I32_wrap_i64(b9)) < 3 {
		goto an
	}
	Fn3743(m, f)
	a = m.M
an:
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = c + eG
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[72]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ca
	c6 = *(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = c6
	if ca != 72 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	eH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c6))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(eH)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cb
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if gJ != cb {
		goto aq
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	c7 = float64(0)
	bl = base.F64_gt(iA, c7)
	if bl != 0 {
		goto ar
	}
	c8 = c7
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = c8
	if bl != 0 {
		goto m
	}
n:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gS
	Fn2215(m, b+1904, b+944)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cd
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if gT != cd {
		goto at
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.F64_gt(iB, float64(0)) != 0 {
		goto o
	}
p:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g8
	Fn2215(m, b+1872, b+784)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ch
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if g9 != ch {
		goto au
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(iD, float64(0)) != 0 {
		goto q
	}
r:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hp
	Fn2215(m, b+1840, b+624)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cm
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if hq != cm {
		goto av
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_gt(iE, float64(0)) != 0 {
		goto s
	}
t:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hE
	Fn2215(m, b+1808, b+464)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cr
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if hF != cr {
		goto aw
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.F64_gt(iF, float64(0)) != 0 {
		goto u
	}
v:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hT
	Fn2215(m, b+1776, b+304)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cw
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if hU != cw {
		goto ax
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_gt(iG, float64(0)) != 0 {
		goto w
	}
x:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h8
	Fn2215(m, b+1744, b+144)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cB
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if h9 != cB {
		goto ay
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_gt(iH, float64(0)) != 0 {
		goto y
	}
z:
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fB == 0 {
		goto az
	}
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = io
aA:
	m.G0 = b + 4464
	return
a:
	return
G:
	di = Fn3716(m, ag, 37)
	a = m.M
	f = di
	goto H
K:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fJ
	Fn2475(m, b+2352, b+1664)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto L
A:
	Fn3714(m, 42, 87936)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3714(m, 42, 87936)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn3714(m, 42, 87936)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn3714(m, 42, 87936)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3714(m, 42, 87936)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn3714(m, 42, 87936)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = c + ds
	cL = *(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = cL
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(I)
	if I == 0 {
		goto F
	}
	if I != 7 {
		goto aB
	}
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto F
	}
aB:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[54]))
	aq = Fn3694(m, dt, 6)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = aq + dv
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ar))) = du + 1134
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(aq)
	bD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bD
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fR
	Fn2501(m, b+4448, b+1616, b+1600)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[56]))))
	J = at * 12
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57])))
	dx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	if uint32(dx) <= uint32(v) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57]))) = v + au
	dy = *(*int32)(unsafe.Add(a, _consts[59]))
	dz = 72
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(v)>>4)))) = uint8(dz)
	n = v
aD:
	dB = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	w = av + n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	aw = n + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, av+aw, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+n))) = 0
	ax = c + as
	*(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[61]))) = base.F64_convert_i32_u(n)
	dC = 72
	*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[60]))) = uint8(dC)
	Fn3743(m, as)
	a = m.M
	goto d
M:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fO
	ao = Fn3820(m, b+1648, b+1632)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	if ao == -1 {
		goto aE
	}
	cK = float64(0)
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cK
	if ao != -1 {
		goto d
	}
	goto c
N:
	cJ = float64(1)
	goto O
aE:
	cK = float64(1)
	goto aF
aC:
	dA = Fn3716(m, au, 72)
	a = m.M
	n = dA
	goto aD
Q:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fT
	Fn2475(m, b+4448, b+1536)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fV
	goto R
e:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = c + dI
	cQ = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = cQ
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(K)
	if K == 0 {
		goto E
	}
	if K != 7 {
		goto aG
	}
	if base.I32_trunc_sat_f64_u(cQ) == 0 {
		goto E
	}
aG:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[54]))
	aC = Fn3694(m, dJ, 6)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = aC + dL
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1135
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(aC)
	bK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bK
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f3
	Fn2501(m, b+4448, b+1488, b+1472)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[56]))))
	L = aF * 12
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	if uint32(dN) <= uint32(x) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57]))) = x + aG
	dO = *(*int32)(unsafe.Add(a, _consts[59]))
	dP = 72
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(x)>>4)))) = uint8(dP)
	o = x
aI:
	dR = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aH + o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	aI = o + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, aH+aI, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+o))) = 0
	aJ = c + aE
	*(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[65]))) = base.F64_convert_i32_u(o)
	dS = 72
	*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[64]))) = uint8(dS)
	Fn3743(m, aE)
	a = m.M
	goto f
S:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f0
	aA = Fn3820(m, b+1520, b+1504)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	if aA == -1 {
		goto aJ
	}
	cP = float64(0)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cP
	if aA != -1 {
		goto f
	}
	goto e
T:
	cO = float64(1)
	goto U
aJ:
	cP = float64(1)
	goto aK
aH:
	dQ = Fn3716(m, aG, 72)
	a = m.M
	o = dQ
	goto aI
W:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f5
	Fn2475(m, b+4448, b+1408)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f7
	goto X
g:
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = c + dY
	cV = *(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = cV
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(N)
	if N == 0 {
		goto D
	}
	if N != 7 {
		goto aL
	}
	if base.I32_trunc_sat_f64_u(cV) == 0 {
		goto D
	}
aL:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[54]))
	aO = Fn3694(m, dZ, 6)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = aO + d1
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aP))) = d0 + 1136
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(aO)
	bR = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bR
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gf
	Fn2501(m, b+4448, b+1360, b+1344)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[56]))))
	O = aR * 12
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	if uint32(d3) <= uint32(z) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57]))) = z + aS
	d4 = *(*int32)(unsafe.Add(a, _consts[59]))
	d5 = 72
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(z)>>4)))) = uint8(d5)
	p = z
aN:
	d7 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aT + p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	aU = p + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	base.MemoryFill(m, aT+aU, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+p))) = 0
	aV = c + aQ
	*(*float64)(unsafe.Add(a, uint32(aV)+uint32(_consts[67]))) = base.F64_convert_i32_u(p)
	d8 = 72
	*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[66]))) = uint8(d8)
	Fn3743(m, aQ)
	a = m.M
	goto h
Y:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gc
	aM = Fn3820(m, b+1392, b+1376)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	if aM == -1 {
		goto aO
	}
	cU = float64(0)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cU
	if aM != -1 {
		goto h
	}
	goto g
Z:
	cT = float64(1)
	goto aa
aO:
	cU = float64(1)
	goto aP
aM:
	d6 = Fn3716(m, aS, 72)
	a = m.M
	p = d6
	goto aN
ac:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gh
	Fn2475(m, b+4448, b+1280)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gj
	goto ad
i:
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = c + ee
	c0 = *(*float64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = c0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(P)
	if P == 0 {
		goto C
	}
	if P != 7 {
		goto aQ
	}
	if base.I32_trunc_sat_f64_u(c0) == 0 {
		goto C
	}
aQ:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[54]))
	a0 = Fn3694(m, ef, 6)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = a0 + eh
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(a1))) = eg + 1137
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(a0)
	bY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bY
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gs
	Fn2501(m, b+4448, b+1232, b+1216)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[56]))))
	Q = a3 * 12
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	ej = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	if uint32(ej) <= uint32(B) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57]))) = B + a4
	ek = *(*int32)(unsafe.Add(a, _consts[59]))
	el = 72
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(B)>>4)))) = uint8(el)
	q = B
aS:
	en = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = a5 + q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	a6 = q + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, a5+a6, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+q))) = 0
	a7 = c + a2
	*(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[69]))) = base.F64_convert_i32_u(q)
	eo = 72
	*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[68]))) = uint8(eo)
	Fn3743(m, a2)
	a = m.M
	goto j
ae:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gp
	aY = Fn3820(m, b+1264, b+1248)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	if aY == -1 {
		goto aT
	}
	cZ = float64(0)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cZ
	if aY != -1 {
		goto j
	}
	goto i
af:
	cY = float64(1)
	goto ag
aT:
	cZ = float64(1)
	goto aU
aR:
	em = Fn3716(m, a4, 72)
	a = m.M
	q = em
	goto aS
ai:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gu
	Fn2475(m, b+4448, b+1152)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gw
	goto aj
k:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = c + eu
	c5 = *(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = c5
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(R)
	if R == 0 {
		goto B
	}
	if R != 7 {
		goto aV
	}
	if base.I32_trunc_sat_f64_u(c5) == 0 {
		goto B
	}
aV:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[54]))
	bc = Fn3694(m, ev, 6)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = bc + ex
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bd))) = ew + 1138
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(bc)
	b5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b5
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gE
	Fn2501(m, b+4448, b+1104, b+1088)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[56]))))
	S = bf * 12
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[57])))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[58])))
	if uint32(ez) <= uint32(D) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[57]))) = D + bg
	eA = *(*int32)(unsafe.Add(a, _consts[59]))
	eB = 72
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(D)>>4)))) = uint8(eB)
	r = D
aX:
	eD = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bh + r
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	bi = r + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, bh+bi, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+r))) = 0
	bj = c + be
	*(*float64)(unsafe.Add(a, uint32(bj)+uint32(_consts[71]))) = base.F64_convert_i32_u(r)
	eE = 72
	*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[70]))) = uint8(eE)
	Fn3743(m, be)
	a = m.M
	goto l
ak:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gB
	ba = Fn3820(m, b+1136, b+1120)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	if ba == -1 {
		goto aY
	}
	c4 = float64(0)
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = c4
	if ba != -1 {
		goto l
	}
	goto k
al:
	c3 = float64(1)
	goto am
aY:
	c4 = float64(1)
	goto aZ
aW:
	eC = Fn3716(m, bg, 72)
	a = m.M
	r = eC
	goto aX
ao:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gG
	Fn2475(m, b+4448, b+1024)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gI
	goto ap
m:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = c + eK
	da = *(*float64)(unsafe.Add(a, uint32(bn)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = da
	T = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[72]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(T)
	if T == 0 {
		goto A
	}
	if T != 7 {
		goto a0
	}
	if base.I32_trunc_sat_f64_u(da) == 0 {
		goto A
	}
a0:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[54]))
	bo = Fn3694(m, eL, 6)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = bo + eN
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bp))) = eM + 1139
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(bo)
	cc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cc
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gQ
	Fn2501(m, b+4448, b+976, b+960)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[56]))))
	U = br * 12
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57])))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	if uint32(eP) <= uint32(F) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57]))) = F + bs
	eQ = *(*int32)(unsafe.Add(a, _consts[59]))
	eR = 72
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(F)>>4)))) = uint8(eR)
	s = F
a2:
	eT = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bt + s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eT
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	bu = s + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, bt+bu, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+s))) = 0
	bv = c + bq
	*(*float64)(unsafe.Add(a, uint32(bv)+uint32(_consts[73]))) = base.F64_convert_i32_u(s)
	eU = 72
	*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[72]))) = uint8(eU)
	Fn3743(m, bq)
	a = m.M
	goto n
aq:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gN
	bm = Fn3820(m, b+1008, b+992)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	if bm == -1 {
		goto a3
	}
	c9 = float64(0)
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = c9
	if bm != -1 {
		goto n
	}
	goto m
ar:
	c8 = float64(1)
	goto as
a3:
	c9 = float64(1)
	goto a4
a1:
	eS = Fn3716(m, bs, 72)
	a = m.M
	s = eS
	goto a2
o:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gZ
	Fn466(m, b+2208, b+896)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g0
	g1 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g1
	Fn3826(m, b+4448, b+880, 84560, 1150136)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = iC
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ce
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g2
	Fn3826(m, b+4448, b+864, 84576, 1150208)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = W
	cf = 4684091607895506944
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = V
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g6
	Fn2479(m, b+4448, b+848, b+832, b+816, b+800)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto p
at:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gX
	eW = Fn3820(m, b+928, b+912)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW != -1 {
		goto p
	}
	goto o
q:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hf
	Fn466(m, b+2208, b+736)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hg
	hh = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hh
	Fn3826(m, b+2368, b+720, 84560, 1150280)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ci
	Fn3826(m, b+2336, b+704, 84576, 1150352)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ck
	cl = 4684102328133877760
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ck
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hn
	Fn2479(m, b+4448, b+688, b+672, b+656, b+640)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto r
au:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hd
	e3 = Fn3820(m, b+768, b+752)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 != -1 {
		goto r
	}
	goto q
s:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hw
	Fn466(m, b+2208, b+576)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hx
	hy = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hy
	Fn3826(m, b+4448, b+560, 84560, 1150424)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Fn3826(m, b+4448, b+544, 84576, 1150496)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = co
	cp = 4684119095686201344
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hC
	Fn2479(m, b+4448, b+528, b+512, b+496, b+480)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto t
av:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hu
	fa = Fn3820(m, b+608, b+592)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa != -1 {
		goto t
	}
	goto s
u:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hL
	Fn466(m, b+2208, b+416)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hM
	hN = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hN
	Fn3826(m, b+4448, b+400, 84560, 1150568)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	Fn3826(m, b+4448, b+384, 85584, 1150640)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ct
	cu = 4684128991290851328
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cs
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hR
	Fn2479(m, b+4448, b+368, b+352, b+336, b+320)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto v
aw:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hJ
	fh = Fn3820(m, b+448, b+432)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh != -1 {
		goto v
	}
	goto u
w:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h0
	Fn466(m, b+2208, b+256)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h1
	h2 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h2
	Fn3826(m, b+4448, b+240, 84560, 1150712)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	Fn3826(m, b+4448, b+224, 85584, 1150784)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cy
	cz = 4684148782500151296
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cz
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h6
	Fn2479(m, b+4448, b+208, b+192, b+176, b+160)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto x
ax:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hY
	fo = Fn3820(m, b+288, b+272)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo != -1 {
		goto x
	}
	goto w
y:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ig
	Fn466(m, b+2208, b+96)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ih
	ii = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ii
	Fn3826(m, b+4448, b+80, 84560, 1150856)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn3826(m, b+4448, b+64, 85584, 1150928)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cD
	cE = 4684175170779217920
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = im
	Fn2479(m, b+4448, b+48, b+32, b+16, b)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto z
ay:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = id
	fv = Fn3820(m, b+128, b+112)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != -1 {
		goto z
	}
	goto y
az:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	goto aA
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, au, av, aw, ax, ay, w, x, y, o, p, k, c int32
	var z, az, aA, aB, aC, aD, aE, A, f, aF, aG, aH, B, aI, aJ, q int32
	var aK, aL, aM, C, aN, D, E, F, aO, G, H, aP, aQ, aR, aS, aT int32
	var I, aU, aV, aW, J, aX, aY, aZ, a0, a1, a2, a3 int32
	var e, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var K, bj, bk, L, N, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, g, bx, by, bz, bA, bB, O, r, bC, P, bD, bE, Q, l, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, R, S, bQ, bR, bS, bT int64
	var T, U, bU, bV, bW, bX, V, bY, bZ, b0, b1, W, X, Y, Z, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aa, cg, ch int64
	var ci, cj, ck, cl, cm, ab int64
	var i, ac, s, ad, cn, ae, d, af, co, cp, t, n, ag, j, ah, u float64
	var ai, cq, h, aj, v, ak, cr, al, am, an, ao, cs, ap, ct, aq, cu float64
	var cv, cw float64
	ar = m.G0
	b = ar - 2800
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(as-(b+720)) < 131073 {
		goto h
	}
	Fn1437(m, b+720)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	Fn3826(m, b+688, b+544, 147904, 1317176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av != 9 {
		goto p
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	Fn2006(m, b+2784, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bb
q:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bg == 1 {
		w = b + 688
		goto r
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	Fn1533(m, b+2784, b+496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = b + 2784
r:
	i = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
t:
	if y&16 == 0 {
		goto u
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+704))
	o = base.I32_trunc_sat_f64_u(cn)
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+712)))
	if K != 7 {
		goto v
	}
	if o == 0 {
		goto e
	}
v:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	k = p + o
	c = p + l1
	ae = base.F64_convert_i32_u(l1)
	z = base.I32_wrap_i64(K)
	d = float64(0)
i:
	if z == 72 {
		goto w
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	Fn2475(m, b+2784, b+480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = af
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = N
	if L != N {
		goto x
	}
	if base.F64_lt(d, af) != 0 {
		goto j
	}
e:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	Fn1060(m, b+2784, b+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
u:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	Fn3826(m, b+2784, b+32, 145080, 1320488)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cf
y:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aa
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cg
	if base.I32_wrap_i64(aa) != 7 {
		goto z
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		goto A
	}
z:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	Fn44(m, b+2784, l1, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	Fn3826(m, b+2784, b, 148128, 1320560)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		cl = *(*int64)(unsafe.Add(a, uint32(b)+2792))
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = cl
		cm = *(*int64)(unsafe.Add(a, uint32(b)+2784))
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = cm
		goto y
	}
a:
	return
p:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	Fn3826(m, b+2784, b+528, 48512, 1317248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bf
	goto q
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		x = 0
		goto B
	}
	ac = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ac)), i)
	if base.F64_lt(s, float64(0)) != 0 {
		goto C
	}
	ad = s
D:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
B:
	y = x
	goto t
C:
	ad = base.F64_add(s, ac)
	goto D
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(aK)
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ae
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = t
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto E
	}
	Fn3743(m, l1)
	a = m.M
E:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	Fn45(m, b+2784, l1, b+320, b+304)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn3826(m, b+656, b+288, 122232, 1320056)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = base.I64_extend_i32_u(C) & 255
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if bL == 1 {
		D = b + 656
		goto F
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	Fn1533(m, b+2784, b+272)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	D = b + 2784
F:
	j = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
H:
	if C&255 == 1 {
		h = ag
		goto I
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	Fn1533(m, b+2768, b+256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	h = cq
I:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
K:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if aP != 1 {
		goto L
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_eq(cr, base.F64_convert_i32_s(H&F)) != 0 {
		goto b
	}
L:
	al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = al
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = S
	if R != S {
		goto M
	}
	if base.F64_ge(al, float64(0)) != 0 {
		goto l
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = base.I64_extend_i32_u(q) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 0
	J = q & 255
	if J != 1 {
		goto N
	}
	if base.F64_ge(n, float64(0)) == 0 {
		goto c
	}
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = n
	d = base.F64_add(d, float64(1))
	goto i
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	if base.I32_wrap_i64(r) != 0 {
		Q = r
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(o)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	Fn2167(m, b+640, b+336, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	Q = bE
O:
	cp = *(*float64)(unsafe.Add(a, uint32(b)+640))
	l = Q
	t = cp
	goto k
f:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = O
	goto d
g:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	co = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	l = bB
	t = co
	goto k
w:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(d, base.F64_convert_i32_u(aE)) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(d)
P:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aF) <= uint32(f) {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aG) <= uint32(f) {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(p+aH+f<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = g
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = d
	if z&-129 != 67 {
		goto R
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn1689(m, b+2784, b+400, b+384)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto g
x:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bo
	aA = Fn3820(m, b+464, b+448)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != -1 {
		goto e
	}
	goto j
R:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	Fn2481(m, b+2784, b+432, b+416)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
m:
	if base.F64_gt(d, float64(0)) != 0 {
		goto S
	}
	A = 0
T:
	f = A
	goto P
S:
	A = -1
	goto T
n:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	Fn2481(m, b+2784, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
Q:
	if g&4398046511104 != 0 {
		B = b + 2784
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		E = 0
		goto U
	}
	ah = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ah)), j)
	if base.F64_lt(u, float64(0)) != 0 {
		goto V
	}
	ai = u
W:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
U:
	F = E
	goto H
V:
	ai = base.F64_add(u, ah)
	goto W
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		G = 0
		goto X
	}
	aj = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aj)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto Y
	}
	ak = v
Z:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
X:
	H = G
	goto K
Y:
	ak = base.F64_add(v, aj)
	goto Z
l:
	am = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = am
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = U
	if T != U {
		goto aa
	}
	if base.F64_ge(am, float64(0)) != 0 {
		goto o
	}
	goto b
M:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bT
	aQ = Fn3820(m, b+240, b+224)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if 0 < aQ {
		goto b
	}
	goto l
o:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = an
	ao = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ao
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(I) & 255
	if V == 1 {
		ap = an
		goto ab
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bZ
	Fn1533(m, b+2784, b+176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	ap = cs
ab:
	if I&255 == 1 {
		aq = ao
		goto ac
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	Fn1533(m, b+2768, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	aq = ct
ac:
	if base.F64_gt(base.F64_sub(ap, aq), float64(0.05)) == 0 {
		goto b
	}
	cu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cu
	cv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ae
	W = 4684794195825655808
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	Fn1045(m, b+2784, l1, b+144, b+128, b+112, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
aa:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bX
	aS = Fn3820(m, b+208, b+192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if 0 < aS {
		goto b
	}
	goto o
c:
	d = base.F64_add(d, float64(1))
	goto i
N:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	aY = Fn3820(m, b+80, b+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if 0 < aY {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = n
	if uint32(J) < 3 {
		goto c
	}
	Fn3743(m, l1)
	a = m.M
	goto c
A:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2800
	return
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var co, a, cp, cq, cr, ac, cs, ad, ct, cu, cv, ae, u, v, cw, cx int32
	var cy, cz, cA, cB, af, f, cC, cD, cE, ag, cF, cG, cH, cI, ah, ai int32
	var cJ, cK, cL, cM, aj, ak, al, cN, cO, am, an, ao, cP, cQ, ap, cR int32
	var cS, aq, ar, as, cT, at, au, av, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, aw, ax, ay, c8, c9, az, aA, aB, da, db int32
	var aC, dc, dd, aD, aE, aF, de, aG, aH, aI, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, aJ, aK, aL, do, dp, aM, aN, aO, dq, dr, ds, dt, du int32
	var aP, aQ, aR, dv, aS, aT, aU, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var aV, z, aW, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var c, dP, dQ, dR, aX, w, dS, dT, dU, dV, A, dW, dX, B, aY, dY int64
	var dZ, aZ, a0, d0, d1, d2, d3, a1, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, C, g, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, a2, D, ey, a3, ez, eA, a4, x int64
	var eB, eC, eD, eE, a5, eF, eG, a6, eH, eI, eJ, E, eK, eL, a7, eM int64
	var eN, eO, eP, eQ, eR, eS, F, a8, a9, ba, eT, eU, bb, eV, eW, eX int64
	var eY, eZ, bc, e0, e1, e2, e3, e4, e5, e6, bd, be, e7, e8, e9, fa int64
	var fb, G, fc, fd, fe, ff, fg, fh, fi, fj, bf, fk, fl, fm, H, bg int64
	var d, bh, bi, fn, fo, bj, bk, fp, fq, bl, fr, fs, ft, I, fu, fv int64
	var bm, fw, fx, fy, fz, fA, fB, fC, J, bn, bo, bp, bq, fD, fE, br int64
	var fF, fG, fH, fI, fJ, bs, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, bt, fX, fY, fZ, bu, f0, f1, f2, bv, bw, bx, by, f3 int64
	var f4, bz, f5, f6, f7, K, f8, f9, bA, ga, gb, gc, gd, ge, bB, gf int64
	var bC, bD, gg, gh, bE, gi, gj, gk, gl, gm, bF, gn, gp, gq, gr, gs int64
	var gt, gu, bG, bH, gv, gw, gx, gy, gz, gA, L, bI, gB, gC, gD, gE int64
	var bJ, bK, gF, gG, bL, gH, bM, bN, gI, bO, gJ, gK, gL, gM, gN, gO int64
	var N, bP, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, bQ, O, bR int64
	var bS, bT, hc, hd, he, e, hf, hg, P, hh, hi, y, h, bU, Q, bV float64
	var i, bW, R, bX, hj, bY, j, bZ, S, b0, k, b1, T, b2, b3, b4 float64
	var hk, hl, l, b5, U, b6, n, b7, V, b8, hm, b9, o, ca, W, cb float64
	var p, cc, X, cd, hn, ho, hp, q, ce, Y, cf, r, cg, Z, ch, hq float64
	var s, ci, aa, cj, t, ck, ab, cl, hr, hs, ht, cm, hu, cn, hv, hw float64
	_, _, _, _ = cw, cN, c8, do
	co = m.G0
	a = co - 4080
	m.G0 = a
	if 33030144 <= uint32(a+2000) {
		goto k
	}
	cp = *(*int32)(unsafe.Add(b, _consts[25]))
	if uint32(cp-(a+2000)) < 131073 {
		goto k
	}
	Fn1437(m, a+2000)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	dP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dQ
	Fn3826(m, a+1968, a+1488, 145080, 1521872)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dR
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aX
	bS = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	w = aX & 4294967295
	if w != 7 {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 2
	ac = base.I32_trunc_sat_f64_u(bS)
	if ac != 0 {
		goto z
	}
	bT = float64(0)
A:
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = bT
	if ac != 0 {
		goto l
	}
B:
	if w != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto m
	}
C:
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	A = w
n:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dX
	Fn3826(m, a+4064, a+1440, 158640, 1522016)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = B
	aY = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aY
	if base.I32_wrap_i64(B) != 7 {
		goto D
	}
	hc = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	if base.I32_trunc_sat_f64_u(hc) == 0 {
		goto E
	}
D:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dZ
	Fn3826(m, a+4064, a+1424, 145080, 1522088)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = d1
	Fn3826(m, a+4064, a+1408, 158656, 1522160)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = d3
F:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a1
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = d4
	if base.I32_wrap_i64(a1) != 7 {
		goto G
	}
	hd = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	if base.I32_trunc_sat_f64_u(hd) == 0 {
		goto b
	}
G:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = d8
	he = *(*float64)(unsafe.Add(b, uint32(l3)))
	ae = base.I32_trunc_sat_f64_u(he)
	u = ad + ae
	e = float64(0)
H:
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = e
	v = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	cw = base.B2i32(v != 72)
	if v != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	cx = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(cx)
J:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if ed != 1 {
		goto o
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if ee != 1 {
		goto o
	}
	hf = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	hg = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	if base.F64_lt(hf, hg) != 0 {
		goto p
	}
K:
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ff
	Fn3826(m, a+4064, a+1344, 5336, 1523240)
	b = m.M
	c0 = m.ExcPending
	if c0 == 0 {
		fg = *(*int64)(unsafe.Add(b, uint32(a)+4072))
		*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fg
		fh = *(*int64)(unsafe.Add(b, uint32(a)+4064))
		*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fh
		goto F
	}
a:
	return
L:
	Fn3714(m, 42, 85048)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dV
	Fn1569(m, a+1952, a+1472, 5712, a+1456, 1521944, 1)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto B
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 4607182418800017408
	if w == 0 {
		goto L
	}
	goto l
z:
	bT = float64(1)
	goto A
m:
	bR = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(b, uint32(l0))) = bR
	m.G0 = a + 4080
	return
b:
	dE = *(*int32)(unsafe.Add(b, uint32(a)+1928))
	switch dE {
	case 0:
		goto M
	default:
	case 7:
		goto N
	}
O:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a))) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g8
	Fn1569(m, a+4064, a+16, 5712, a, 1524464, 1)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ha
g:
	hb = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = hb
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bQ
	O = bQ & 4294967295
	if O != 7 {
		A = O
		goto n
	}
	hw = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	if base.I32_trunc_sat_f64_u(hw) != 0 {
		A = O
		goto n
	}
	goto m
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = 0
	goto b
E:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fj
	Fn3826(m, a+4064, a+880, 86328, 1523312)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bf
	fk = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fk
	if bf != 1 {
		goto q
	}
	hk = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.F64_ne(hk, float64(18)) != 0 {
		goto q
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fm
	Fn3826(m, a+4064, a+864, 5712, 1523384)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = H
	bg = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bg
	switch base.I32_wrap_i64(H) {
	case 0:
		goto P
	default:
	case 7:
		goto Q
	}
R:
	bj = 4684298041203621888
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bj
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bk
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bk
	Fn1787(m, a+4064, a+768, a+752, -1595575382)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bl
	fr = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fr
	if bl == 1 {
		aw = a + 1824
		goto S
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ft
	Fn1533(m, a+4048, a+736)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aw = a + 4048
S:
	l = *(*float64)(unsafe.Add(b, uint32(aw)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
U:
	I = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	c8 = base.B2i32(I == 1)
	if I == 1 {
		az = l4
		goto V
	}
	fu = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fv
	Fn1533(m, a+1744, a+720)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	az = a + 1744
V:
	n = *(*float64)(unsafe.Add(b, uint32(az)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
X:
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_s(aB | ay)
	bm = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bm
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bm
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fy
	Fn1569(m, a+4064, a+704, 147208, a+688, 1523456, 1)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fC
	Fn3826(m, a+4064, a+672, 146928, 1523528)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = J
	bn = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bn
	bo = J & 4294967295
	if bo != 7 {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 2
	hm = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	aC = base.I32_trunc_sat_f64_u(hm)
	if aC != 0 {
		goto Z
	}
	b9 = float64(0)
aa:
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = b9
	if aC != 0 {
		goto r
	}
ab:
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fU
	Fn1145(m, a+4064, a+560, a+544, a+528)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto f
I:
	d9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ea
	Fn2475(m, a+4064, a+1392)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ec
	goto J
p:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ek
	Fn3826(m, a+1888, a+1328, 85088, 1522232)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = e
	C = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	P = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	if v != 72 {
		goto ac
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto s
	}
	f = base.I32_trunc_sat_f64_u(e)
ad:
	if 2147483646 < uint32(f) {
		goto t
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(cC) <= uint32(f) {
		goto h
	}
	cD = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(cD) <= uint32(f) {
		goto h
	}
	cE = *(*int32)(unsafe.Add(b, uint32(u)+4))
	g = *(*int64)(unsafe.Add(b, uint32(ad+cE+f<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto ae
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = g
i:
	D = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = D
	ey = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ey
	if base.I32_wrap_i64(D) != 0 {
		a4 = D
		goto af
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(ae)
	a3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = a3
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ez
	Fn2167(m, a+1856, a+1216, f)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	a4 = eA
af:
	hi = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	x = a4
	y = hi
ag:
	*(*float64)(unsafe.Add(b, uint32(a)+4048)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = C
	if C != 1 {
		goto ah
	}
	if x != 1 {
		goto c
	}
	if base.F64_ne(P, y) != 0 {
		goto c
	}
u:
	cK = *(*int32)(unsafe.Add(b, uint32(a)+1944))
	if cK == 0 {
		goto ai
	}
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = a5
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eG
	a6 = 4684298041203621888
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a5
	Fn1787(m, a+1840, a+1168, a+1152, -1595575382)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if eH == 1 {
		aj = a + 1840
		goto aj
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eJ
	Fn1533(m, a+4048, a+1136)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aj = a + 4048
aj:
	h = *(*float64)(unsafe.Add(b, uint32(aj)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
al:
	E = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	cN = base.B2i32(E == 1)
	if E == 1 {
		am = l4
		goto am
	}
	eK = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eL
	Fn1533(m, a+1744, a+1120)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	am = a + 1744
am:
	i = *(*float64)(unsafe.Add(b, uint32(am)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ao:
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_s(ao | al)
	a7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = a7
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = a7
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eO
	Fn1569(m, a+4064, a+1104, 147208, a+1088, 1522304, 1)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eS
	Fn3826(m, a+4064, a+1072, 146928, 1522376)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = F
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a8
	a9 = F & 4294967295
	if a9 != 7 {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = 2
	hj = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	ap = base.I32_trunc_sat_f64_u(hj)
	if ap != 0 {
		goto aq
	}
	bY = float64(0)
ar:
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = bY
	if ap != 0 {
		goto v
	}
as:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e6
	Fn3826(m, a+4064, a+960, 5712, 1523168)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bd
	e7 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fa
	Fn1145(m, a+4064, a+944, a+928, a+912)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fb
	G = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = G
	if 1 < uint64(G+-1) {
		goto at
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(l5)))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto f
	}
	goto b
o:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ei
	cz = Fn3820(m, a+1376, a+1360)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != -1 {
		goto K
	}
	goto p
h:
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = a2
	goto i
j:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	hh = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	x = ex
	y = hh
	goto ag
ac:
	if v&-129 != 67 {
		goto au
	}
	ep = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = es
	Fn1689(m, a+4064, a+1280, a+1264)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto j
s:
	if base.F64_gt(e, float64(0)) != 0 {
		goto av
	}
	af = 0
aw:
	f = af
	goto ad
av:
	af = -1
	goto aw
t:
	el = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = el
	em = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eo
	Fn2481(m, a+4064, a+1248, a+1232)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto j
ae:
	if g&4398046511104 != 0 {
		ag = a + 4064
		*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
au:
	et = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ew
	Fn2481(m, a+4064, a+1312, a+1296)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto j
c:
	e = base.F64_add(e, float64(1))
	goto H
ah:
	ah = base.I32_wrap_i64(x)
	ai = base.I32_wrap_i64(C)
	if ai&-129 != 67 {
		goto ax
	}
	if ah&-129 == 67 {
		goto ay
	}
ax:
	if ai != ah {
		goto c
	}
	if base.I32_trunc_sat_f64_u(P) == base.I32_trunc_sat_f64_u(y) {
		goto u
	}
	goto c
ay:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eE
	cJ = Fn3807(m, a+1200, a+1184)
	b = m.M
	if cJ == 0 {
		goto c
	}
	goto u
az:
	Fn3714(m, 42, 85048)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn3714(m, 42, 85048)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ak = 0
		goto aA
	}
	bU = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bU)), h)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aB
	}
	bV = Q
aC:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bV))
aA:
	al = ak
	goto al
aB:
	bV = base.F64_add(Q, bU)
	goto aC
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		an = 0
		goto aD
	}
	bW = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bW)), i)
	if base.F64_lt(R, float64(0)) != 0 {
		goto aE
	}
	bX = R
aF:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bX))
aD:
	ao = an
	goto ao
aE:
	bX = base.F64_add(R, bW)
	goto aF
v:
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ba
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eU
	bb = 4684298041203621888
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ba
	Fn1787(m, a+1824, a+1056, a+1040, -1595575382)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if eV == 1 {
		aq = a + 1824
		goto aG
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eX
	Fn1533(m, a+4048, a+1024)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aq = a + 4048
aG:
	j = *(*float64)(unsafe.Add(b, uint32(aq)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aI:
	if E == 1 {
		at = l4
		goto aJ
	}
	eY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = eZ
	Fn1533(m, a+1744, a+1008)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	at = a + 1744
aJ:
	k = *(*float64)(unsafe.Add(b, uint32(at)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aL:
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_s(av | as)
	bc = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bc
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bc
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e2
	Fn1569(m, a+4064, a+992, 147208, a+976, 1522448, 1)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = e4
	goto as
ap:
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = 4607182418800017408
	if a9 == 0 {
		goto az
	}
	goto v
aq:
	bY = float64(1)
	goto ar
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ar = 0
		goto aM
	}
	bZ = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bZ)), j)
	if base.F64_lt(S, float64(0)) != 0 {
		goto aN
	}
	b0 = S
aO:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b0))
aM:
	as = ar
	goto aI
aN:
	b0 = base.F64_add(S, bZ)
	goto aO
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		au = 0
		goto aP
	}
	b1 = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), b1)), k)
	if base.F64_lt(T, float64(0)) != 0 {
		goto aQ
	}
	b2 = T
aR:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
aP:
	av = au
	goto aL
aQ:
	b2 = base.F64_add(T, b1)
	goto aR
at:
	if G == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fd
	cX = Fn3700(m, a+896)
	b = m.M
	if cX != 0 {
		goto b
	}
	goto f
aS:
	Fn3714(m, 42, 85048)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn3714(m, 42, 85048)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fV = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fW
	Fn3826(m, a+4064, a+512, 86328, 1523672)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bt
	fX = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fX
	if bt != 1 {
		goto d
	}
	hn = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	if base.F64_ne(hn, float64(13)) != 0 {
		goto d
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fZ
	Fn3826(m, a+4064, a+496, 148144, 1523744)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bu
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = f0
	if base.I32_wrap_i64(bu) != 7 {
		goto aU
	}
	ho = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	if base.I32_trunc_sat_f64_u(ho) == 0 {
		goto d
	}
aU:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f2
	Fn3826(m, a+4064, a+480, 148144, 1523816)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bv
	Fn3826(m, a+4064, a+464, 154488, 1523888)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(b, uint32(a)+4072))
	if dl != 7 {
		goto d
	}
	hp = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	if base.I32_trunc_sat_f64_u(hp) != 0 {
		goto d
	}
	if A == 0 {
		goto aS
	}
	bx = 4684298041203621888
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = by
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = by
	Fn1787(m, a+4064, a+448, a+432, -1595575382)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bz
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = f5
	if bz == 1 {
		aJ = a + 1824
		goto aV
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = f7
	Fn1533(m, a+4048, a+416)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aJ = a + 4048
aV:
	q = *(*float64)(unsafe.Add(b, uint32(aJ)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aX:
	K = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	do = base.B2i32(K == 1)
	if K == 1 {
		aM = l4
		goto aY
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f9
	Fn1533(m, a+1744, a+400)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aM = a + 1744
aY:
	r = *(*float64)(unsafe.Add(b, uint32(aM)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a0:
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_s(aO | aL)
	bA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bA
	ga = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bA
	gc = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gc
	Fn1569(m, a+4064, a+384, 147208, a+368, 1523960, 1)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ge
	Fn3826(m, a+1872, a+352, 146928, 1524032)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bB
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gf
	switch base.I32_wrap_i64(bB) {
	case 0:
		goto a1
	default:
	case 7:
		goto a2
	}
a3:
	bC = 4684298041203621888
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bD
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bD
	Fn1787(m, a+4064, a+336, a+320, -1595575382)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bE
	gi = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gi
	if bE == 1 {
		aP = a + 1824
		goto a4
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gk
	Fn1533(m, a+4048, a+304)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aP = a + 4048
a4:
	s = *(*float64)(unsafe.Add(b, uint32(aP)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto a5
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
a6:
	if K == 1 {
		aS = l4
		goto a7
	}
	gl = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gm
	Fn1533(m, a+1744, a+288)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aS = a + 1744
a7:
	t = *(*float64)(unsafe.Add(b, uint32(aS)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
a9:
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_s(aU | aR)
	bF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bF
	gn = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bF
	gq = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gq
	Fn1569(m, a+4064, a+272, 147208, a+256, 1524104, 1)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gs
ba:
	gt = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gu
	Fn3826(m, a+4064, a+240, 5712, 1524176)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bG
	gv = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gy
	Fn1145(m, a+4064, a+224, a+208, a+192)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gA
	Fn3826(m, a+4064, a+176, 145080, 1524248)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = L
	bI = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bI
	if base.I32_wrap_i64(L) != 7 {
		goto bb
	}
	hr = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.I32_trunc_sat_f64_u(hr) == 0 {
		goto bc
	}
bb:
	gB = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gC
	Fn3826(m, a+1808, a+160, 148128, 1524320)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gE
bd:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bJ
	goto b
P:
	Fn3714(m, 42, 85048)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	hl = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.I32_trunc_sat_f64_u(hl) != 0 {
		goto R
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = d
	bh = 4686470401302200320
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d
	Fn1519(m, a+1696, a+848, a+832, a+816, a+800)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fo
	Fn3712(m, a+784)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ax = 0
		goto be
	}
	b5 = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), b5)), l)
	if base.F64_lt(U, float64(0)) != 0 {
		goto bf
	}
	b6 = U
bg:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b6))
be:
	ay = ax
	goto U
bf:
	b6 = base.F64_add(U, b5)
	goto bg
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aA = 0
		goto bh
	}
	b7 = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), b7)), n)
	if base.F64_lt(V, float64(0)) != 0 {
		goto bi
	}
	b8 = V
bj:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b8))
bh:
	aB = aA
	goto X
bi:
	b8 = base.F64_add(V, b7)
	goto bj
r:
	bp = 4684298041203621888
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bq
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bq
	Fn1787(m, a+4064, a+656, a+640, -1595575382)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = br
	fF = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fF
	if br == 1 {
		aD = a + 1824
		goto bk
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fH
	Fn1533(m, a+4048, a+624)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aD = a + 4048
bk:
	o = *(*float64)(unsafe.Add(b, uint32(aD)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto bl
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
bm:
	if I == 1 {
		aG = l4
		goto bn
	}
	fI = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fJ
	Fn1533(m, a+1744, a+608)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aG = a + 1744
bn:
	p = *(*float64)(unsafe.Add(b, uint32(aG)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto bo
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bp:
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_s(aI | aF)
	bs = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bs
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fL
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bs
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fM
	Fn1569(m, a+4064, a+592, 147208, a+576, 1523600, 1)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fO
	goto ab
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 4607182418800017408
	if bo == 0 {
		goto aT
	}
	goto r
Z:
	b9 = float64(1)
	goto aa
bl:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aE = 0
		goto bq
	}
	ca = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), ca)), o)
	if base.F64_lt(W, float64(0)) != 0 {
		goto br
	}
	cb = W
bs:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
bq:
	aF = aE
	goto bm
br:
	cb = base.F64_add(W, ca)
	goto bs
bo:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aH = 0
		goto bt
	}
	cc = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cc)), p)
	if base.F64_lt(X, float64(0)) != 0 {
		goto bu
	}
	cd = X
bv:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
bt:
	aI = aH
	goto bp
bu:
	cd = base.F64_add(X, cc)
	goto bv
d:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gG
	Fn3826(m, a+4064, a+144, 145080, 1524392)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hs = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = hs
	bL = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bL
	gH = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = gH
	goto b
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aK = 0
		goto bw
	}
	ce = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ce)), q)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto bx
	}
	cf = Y
by:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
bw:
	aL = aK
	goto aX
bx:
	cf = base.F64_add(Y, ce)
	goto by
aZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aN = 0
		goto bz
	}
	cg = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cg)), r)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto bA
	}
	ch = Z
bB:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
bz:
	aO = aN
	goto a0
bA:
	ch = base.F64_add(Z, cg)
	goto bB
a2:
	hq = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.I32_trunc_sat_f64_u(hq) == 0 {
		goto ba
	}
	goto a3
a1:
	Fn3714(m, 42, 85048)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aQ = 0
		goto bC
	}
	ci = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), ci)), s)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto bD
	}
	cj = aa
bE:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
bC:
	aR = aQ
	goto a6
bD:
	cj = base.F64_add(aa, ci)
	goto bE
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aT = 0
		goto bF
	}
	ck = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), ck)), t)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bG
	}
	cl = ab
bH:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
bF:
	aU = aT
	goto a9
bG:
	cl = base.F64_add(ab, ck)
	goto bH
bc:
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = 0
	goto bd
M:
	Fn3714(m, 42, 85048)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ht = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.I32_trunc_sat_f64_u(ht) != 0 {
		goto O
	}
	cm = *(*float64)(unsafe.Add(b, uint32(l2)))
	bM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aV = base.I32_wrap_i64(bM)
	z = a + 1984
bI:
	bN = *(*int64)(unsafe.Add(b, uint32(z)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bN
	gI = *(*int64)(unsafe.Add(b, uint32(z)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gI
	if base.I32_wrap_i64(bN) != 7 {
		goto bJ
	}
	hu = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.I32_trunc_sat_f64_u(hu) == 0 {
		goto g
	}
bJ:
	cn = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if bO != 1 {
		goto bK
	}
	if bM != 1 {
		goto e
	}
	if base.F64_ne(cn, cm) != 0 {
		goto e
	}
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = 0
	goto g
bL:
	gT = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gU
	Fn3826(m, a+4064, a+80, 5712, 1524608)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = gW
	dJ = *(*int32)(unsafe.Add(b, uint32(a)+1976))
	if dJ == 0 {
		goto bM
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g0
	Fn1569(m, a+4064, a+64, 5712, a+48, 1524680, 1)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = g4
	goto g
e:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gO
	Fn3826(m, a+4064, a+96, 148128, 1524536)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = N
	bP = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bP
	if base.I32_wrap_i64(N) != 7 {
		goto x
	}
	hv = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	if base.I32_trunc_sat_f64_u(hv) != 0 {
		goto x
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gQ
	Fn3826(m, a+4064, a+32, 5712, 1524752)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gS
	z = a + 1968
	goto bI
bK:
	aW = base.I32_wrap_i64(bO)
	if aW&-129 != 67 {
		goto bN
	}
	if aV&-129 == 67 {
		goto bO
	}
bN:
	if aW != aV {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cn) == base.I32_trunc_sat_f64_u(cm) {
		goto w
	}
	goto e
bO:
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gM
	dF = Fn3807(m, a+128, a+112)
	b = m.M
	if dF == 0 {
		goto e
	}
	goto w
x:
	goto bL
bM:
	Fn3714(m, 42, 85048)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var bZ, a, b0, b1, b2, b3, o, d, P, b4, Q, R, S, b5, T, U int32
	var b6, b7, b8, b9, ca, cb, cc, V, p, q, cd, ce, cf, cg, ch, W int32
	var e, ci, cj, ck, X, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, Y, Z, cH, r, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aa, ab, ac, v, s, cT int32
	var cU, cV, t, w, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var u, c8, c9, da, db, dc, ad, dd, ae, af, ag, de, ah, ai, df, dg int32
	var dh int32
	var c, di, dj, dk, dl, dm, dn, do, dp, dq, aj, dr, ds, dt, ak, du int64
	var dv, al, dw, dx, dy, am, an, k, ao, ap, aq, ar, dz, dA, dB, dC int64
	var dD, dE, dF, as, at, au, av, dG, dH, aw, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, f, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, ax, ay, d8, az, d9, ea, eb, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, ec, ed, ee, ef, eg, eh, aK, aL, aM, aN int64
	var ei, ej, ek, el, em, en, eo, ep, x, eq, er, es, et, eu, aO, ev int64
	var ew, aP, aQ, aR, aS, aT, aU, aV, ex, ey, ez, eA, eB, eC, eD, aW int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, aX, aY, y, z, aZ, a0, eN int64
	var eO, eP, eQ, eR, eS, A, eT, eU, eV, eW, eX, B, eY, a1, eZ, e0 int64
	var e1, e2, a2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var a3, fg, fh, fi, fj, fk, fl, a4, fm, fn, fo, fp, fq, fr, a5, fs int64
	var ft, a6, fu, fv, a7, a8, a9, ba, fw, fx, fy, fz, fA, fB, bb, bc int64
	var bd, fC, fD, fE, fF, fG, fH, fI, be, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, bf, bg, C, D, bh, bi, fU, fV, fW, fX, bj, bk int64
	var E, F, bl, bm, fY, fZ, f0, f1, bn, f2, f3, f4, f5, G, H, bo int64
	var bp, f6, f7, bq, br, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, bs int64
	var gi, gj, gk, gl, gm, I, J, bt, bu, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, bv, gC, bw, gD, gE, bx, gF, gG, gH int64
	var gI, gJ, by, gK, gL, gM, gN, gO, bz int64
	var bA, l, bB, K, bC, gP, g, bD, L, bE, h, gQ, bF, bG, gR, gS float64
	var gT, i, gU, gV, bH, bI, bJ, bK, bL, gW, gX, bM, bN, bO, bP, gY float64
	var gZ, g0, bQ, bR, g1, bS, bT, g2, bU, n, bV, N, bW, g3, j, bX float64
	var O, bY float64
	_ = cd
	bZ = m.G0
	a = bZ - 4528
	m.G0 = a
	if 33030144 <= uint32(a+2480) {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(b, _consts[25]))
	if uint32(b0-(a+2480)) < 131073 {
		goto g
	}
	Fn1437(m, a+2480)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	di = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dj
	Fn3826(m, a+2464, a+1888, 161200, 1510064)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dl
	Fn3826(m, a+2448, a+1872, 170160, 1510136)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	d = o + l1
	bA = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = bA
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = base.I64_extend_i32_u(P) & 255
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	if dm == 1 {
		Q = a + 2448
		goto x
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = do
	Fn1533(m, a+2192, a+1856)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Q = a + 2192
x:
	l = *(*float64)(unsafe.Add(b, uint32(Q)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
z:
	if P&255 == 1 {
		g = bA
		goto A
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dq
	Fn1533(m, a+2176, a+1840)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	gP = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	g = gP
A:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
C:
	if U&S != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = h
	aj = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[79]))))
	gQ = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gQ
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aj
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dt
	Fn2491(m, a+2416, a+1824, a+1808)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if 1 < uint64(ak+-1) {
		goto E
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto h
	}
i:
	am = 4679804062302994432
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = an
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = k
	ao = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = k
	Fn1522(m, a+2192, a+1744, a+1728, a+1712)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = h
	ar = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[79]))))
	gS = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ar
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ap
	Fn2494(m, a+2192, a+1696, a+1680, a+1664)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dF
	Fn3826(m, a+2384, a+1648, 154976, 1510208)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	as = 4686451434726621184
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = av
	dG = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	dH = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dG
	Fn2474(m, a+2352, a+1632, a+1616, a+1600)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 0
	gT = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	V = base.I32_trunc_sat_f64_u(gT)
	p = o + V
	q = *(*int32)(unsafe.Add(b, uint32(a)+2360))
	cd = base.B2i32(q != 72)
	i = float64(0)
F:
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aw
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aw
	if q != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 1
	ce = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(ce)
H:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if dN != 1 {
		goto I
	}
	gU = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.F64_lt(i, gU) != 0 {
		goto j
	}
J:
	x = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = x
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eq
	if 1 < uint64(x+-1) {
		goto K
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto k
	}
b:
	eL = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eM
	Fn3826(m, a+2400, a+1344, 148400, 1510568)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aX
	Fn3826(m, a+2192, a+1328, 156944, 1510640)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = z
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aZ
	a0 = 4685079519093063680
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = y
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eO
	Fn2474(m, a+2304, a+1312, a+1296, a+1280)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eS
	Fn2491(m, a+2192, a+1264, a+1248)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = A
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eT
	if 1 < uint64(A+-1) {
		goto L
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto c
	}
l:
	B = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = B
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = eY
	bO = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	bP = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if B != 1 {
		goto M
	}
	r = base.B2i32(a1 == 1) & base.F64_eq(bO, bP)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_s(r)
	if r == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = h
	a2 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[81]))))
	gY = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = a2
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = e7
	Fn2494(m, a+2192, a+1184, a+1168, a+1152)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
n:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fd
	Fn2494(m, a+2192, a+1136, a+1120, a+1104)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ff
	Fn3826(m, a+2192, a+1088, 89080, 1510712)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a3
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fg
	if base.I32_wrap_i64(a3) != 1 {
		goto N
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fi
O:
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 1
	gZ = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_add(gZ, float64(1))
	fl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fl
	a4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a4
	if base.I32_wrap_i64(a4) == 0 {
		goto P
	}
	fm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fp
	Fn1569(m, a+2192, a+1056, 89080, a+1040, 1510784, 1)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = h
	a5 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[83]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a5
	g0 = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = g0
	if a5 != 6 {
		goto Q
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ft
	Fn1937(m, a+2000, a+960)
	b = m.M
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if 1 < uint64(a6+-1) {
		goto R
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto o
	}
p:
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[85])))
	ab = 72
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(aa<<1)+uint32(_consts[56]))))
	v = aa * 12
	s = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[57])))
	cT = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[58])))
	if uint32(cT) <= uint32(s) {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[57]))) = s + ac
	cU = *(*int32)(unsafe.Add(b, _consts[59]))
	*(*uint8)(unsafe.Add(b, uint32(cU+int32(uint32(s)>>4)))) = uint8(ab)
	t = s
T:
	w = o + t
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = t + 16
	*(*int32)(unsafe.Add(b, uint32(w))) = 0
	be = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = be
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(t)
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	fM = *(*int64)(unsafe.Add(b, uint32(l3)))
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fL
	Fn1786(m, a+2192, a+864, a+848, a+832)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fP
U:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fR
V:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fT
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bg
	Fn3826(m, a+2192, a+816, 134296, 1510928)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = D
	bh = 4684965719639588864
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = C
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fX
	Fn2479(m, a+2192, a+800, a+784, a+768, a+752)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bk
	Fn3826(m, a+2192, a+736, 134296, 1511000)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = F
	bl = 4680548431674998784
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = E
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f1
	Fn2479(m, a+2192, a+720, a+704, a+688, a+672)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if 1 < uint64(bn+-1) {
		goto W
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto q
	}
r:
	gg = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gh
	Fn3826(m, a+2192, a+528, 94944, 1511288)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bs
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gi
	if bs != 1 {
		u = l4
		goto s
	}
	g2 = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.F64_ne(g2, float64(9)) != 0 {
		u = l4
		goto s
	}
	gj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gk
	Fn3826(m, a+2192, a+512, 147920, 1511360)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = gm
	u = a + 2288
s:
	I = *(*int64)(unsafe.Add(b, uint32(u)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = I
	J = *(*int64)(unsafe.Add(b, uint32(u)))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = I
	Fn3826(m, a+2192, a+496, 161664, 1511432)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bt
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gp
	Fn3826(m, a+2240, a+480, 149808, 1511504)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gx
	Fn2479(m, a+2192, a+464, a+448, a+432, a+416)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gz
X:
	gA = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gB
	Fn3826(m, a+2192, a+400, 161200, 1511576)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bv
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gC
	if base.I32_wrap_i64(bv) == 0 {
		goto Y
	}
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bw
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gE
	bx = 4685086665918644224
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bw
	Fn1787(m, a+2224, a+384, a+368, 775144822)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = bU
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = base.I64_extend_i32_u(ad) & 255
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if gF == 1 {
		ae = a + 2224
		goto Z
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gH
	Fn1533(m, a+2176, a+352)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ae = a + 2176
Z:
	n = *(*float64)(unsafe.Add(b, uint32(ae)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
ab:
	if ad&255 == 1 {
		j = bU
		goto ac
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gJ
	Fn1533(m, a+1904, a+336)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	g3 = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	j = g3
ac:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ae:
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_s(ai | ag)
	by = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = by
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = by
	gM = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gM
	Fn1569(m, a+2192, a+320, 170160, a+304, 1511648, 1)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
D:
	dg = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dg == 0 {
		goto af
	}
	gN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gO
ag:
	m.G0 = a + 4528
	return
a:
	return
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		R = 0
		goto ah
	}
	bB = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bB)), l)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ai
	}
	bC = K
aj:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bC))
ah:
	S = R
	goto z
ai:
	bC = base.F64_add(K, bB)
	goto aj
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		T = 0
		goto ak
	}
	bD = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bD)), g)
	if base.F64_lt(L, float64(0)) != 0 {
		goto al
	}
	bE = L
am:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bE))
ak:
	U = T
	goto C
al:
	bE = base.F64_add(L, bD)
	goto am
Y:
	Fn3714(m, 42, 85048)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = h
	al = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[81]))))
	gR = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = al
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = al
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dy
	Fn2491(m, a+2368, a+1776, a+1760)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
E:
	if ak == 0 {
		goto i
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dv
	b7 = Fn3700(m, a+1792)
	b = m.M
	if b7 == 0 {
		goto i
	}
	goto h
G:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dK
	Fn2475(m, a+2192, a+1584)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dM
	goto H
j:
	if q != 72 {
		goto an
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto t
	}
	e = base.I32_trunc_sat_f64_u(i)
ao:
	if 2147483646 < uint32(e) {
		goto u
	}
	if base.F64_ne(i, base.F64_convert_i32_u(e)) != 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(ci) <= uint32(e) {
		goto d
	}
	cj = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(cj) <= uint32(e) {
		goto d
	}
	ck = *(*int32)(unsafe.Add(b, uint32(p)+4))
	f = *(*int64)(unsafe.Add(b, uint32(o+ck+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = f
e:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ay
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = d8
	if base.I32_wrap_i64(ay) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(V)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = az
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d9
	Fn2167(m, a+2288, a+192, e)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
aq:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = eb
f:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aA
	Fn3826(m, a+2192, a+176, 155192, 1510280)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aC
	cq = Fn3806(m, a+160, 161112, 4)
	b = m.M
	if cq != 0 {
		goto ar
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aE
	Fn3826(m, a+2272, a+144, 156944, 1510352)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aG = 4681509404837675008
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aI
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ed
	Fn2474(m, a+2080, a+128, a+112, a+96)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ef
	ct = Fn3806(m, a+80, 209928, 7)
	b = m.M
	if ct != 0 {
		goto as
	}
ar:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eh
	Fn3826(m, a+2192, a+64, 170096, 1510424)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aK
	Fn3826(m, a+2192, a+48, 97488, 1510496)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aN
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aM
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a))) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = el
	Fn2494(m, a+2192, a+32, a+16, a)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = en
as:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ep
	gV = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	bH = base.F64_add(gV, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = bH
	i = bH
	goto F
I:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dR
	cg = Fn3820(m, a+1568, a+1552)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != -1 {
		goto J
	}
	goto j
d:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ax
	goto e
an:
	if q&-129 != 67 {
		goto at
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dZ
	Fn1689(m, a+2192, a+256, a+240)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d1
	goto f
t:
	if base.F64_gt(i, float64(0)) != 0 {
		goto au
	}
	W = 0
av:
	e = W
	goto ao
au:
	W = -1
	goto av
u:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dV
	Fn2481(m, a+2336, a+224, a+208)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto f
ap:
	if f&4398046511104 != 0 {
		X = a + 2192
		*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
at:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d5
	Fn2481(m, a+2192, a+288, a+272)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d7
	goto f
k:
	et = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eu
	Fn1937(m, a+2048, a+1520)
	b = m.M
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(aO+-1) {
		goto aw
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = h
	aW = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[81]))))
	gX = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aW
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aW
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = eI
	Fn2137(m, a+2192, a+1392, a+1376, a+1360)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eK
	goto b
K:
	if x == 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = es
	cx = Fn3700(m, a+1536)
	b = m.M
	if cx == 0 {
		goto b
	}
	goto k
v:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aQ
	aR = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aS
	Fn1787(m, a+2192, a+1488, a+1472, 1512546099)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = h
	aV = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[81]))))
	gW = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aT
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aV
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eB
	Fn2479(m, a+2192, a+1456, a+1440, a+1424, a+1408)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eD
	goto b
aw:
	if aO == 0 {
		goto w
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ew
	cy = Fn3700(m, a+1504)
	b = m.M
	if cy == 0 {
		goto w
	}
	goto v
c:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eX
	goto l
L:
	if A == 0 {
		goto c
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eV
	cG = Fn3700(m, a+1232)
	b = m.M
	if cG != 0 {
		goto l
	}
	goto c
M:
	Y = base.I32_wrap_i64(a1)
	Z = base.I32_wrap_i64(B)
	if Z&-129 != 67 {
		goto ax
	}
	if Y&-129 == 67 {
		eZ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
		*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eZ
		e0 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
		*(*int64)(unsafe.Add(b, uint32(a)+1216)) = e0
		e1 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
		*(*int64)(unsafe.Add(b, uint32(a)+1200)) = e1
		e2 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
		*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e2
		cH = Fn3807(m, a+1216, a+1200)
		b = m.M
		r = cH
		goto m
	}
ax:
	if Z != Y {
		*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 2
		*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 0
		goto n
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(bO) == base.I32_trunc_sat_f64_u(bP))
	goto m
N:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fk
	Fn1524(m, a+2192, a+1072)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto O
P:
	Fn3714(m, 42, 85048)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bb
	Fn3826(m, a+2192, a+1024, 86128, 1696328)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	g1 = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = g1
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bd
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fG
	Fn2474(m, a+2192, a+1008, a+992, a+976)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fI
	goto V
o:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a7
	Fn3826(m, a+2256, a+928, 86128, 1510856)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a9
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fz
	Fn2474(m, a+2192, a+912, a+896, a+880)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fB
	goto U
R:
	if a6 == 0 {
		goto p
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fv
	cN = Fn3700(m, a+944)
	b = m.M
	if cN == 0 {
		goto p
	}
	goto o
S:
	cV = Fn3716(m, ac, ab)
	b = m.M
	t = cV
	goto T
q:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f5
	Fn3826(m, a+2192, a+640, 148168, 1511072)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = G
	Fn3826(m, a+2192, a+624, 161664, 1511144)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bo
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f7
	Fn3826(m, a+2192, a+608, 160648, 1511216)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = br
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = br
	Fn2479(m, a+2192, a+592, a+576, a+560, a+544)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gf
	goto X
W:
	if bn == 0 {
		goto r
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f3
	c1 = Fn3700(m, a+656)
	b = m.M
	if c1 == 0 {
		goto r
	}
	goto q
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		af = 0
		goto ay
	}
	bV = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bV)), n)
	if base.F64_lt(N, float64(0)) != 0 {
		goto az
	}
	bW = N
aA:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
ay:
	ag = af
	goto ab
az:
	bW = base.F64_add(N, bV)
	goto aA
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ah = 0
		goto aB
	}
	bX = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bX)), j)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aC
	}
	bY = O
aD:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bY))
aB:
	ai = ah
	goto ae
aC:
	bY = base.F64_add(O, bX)
	goto aD
af:
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bz
	*(*int64)(unsafe.Add(b, uint32(l0))) = bz
	goto ag
}
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, r int32
	var s, t, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, u, v, d, w, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, h, f, bN, bO, bP int32
	var bQ, x, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co int32
	var c, cp, cq, y, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, z, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, A, B int64
	var dS, dT, C, D, dU, dV, dW, dX, E, F, dY, dZ, G, d0, H, I int64
	var d1, d2, J, K, d3, d4, d5, d6, d7, L, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, fy, fz, fA, j, N, fB, fC, fD, fE, O, P, fF, fG, Q int64
	var R, fH, fI, S, T, fJ, fK, fL, fM, fN, U, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, hz, k, hA, V, hB, hC, W, hD, hE int64
	var hF, hG, l, hH, X, n, i, hI, hJ, hK, hL, hM, hN, o, hO, hP int64
	var hQ, hR int64
	var hS, e, Y, p, Z, hT, hU, hV, hW, hX, g, aa, ab, hY, hZ, q float64
	_ = bN
	ac = m.G0
	b = ac - 4272
	m.G0 = b
	if 33030144 <= uint32(b+2176) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(ad-(b+2176)) < 131073 {
		goto d
	}
	Fn1437(m, b+2176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cq
	Fn3826(m, b+2160, b+1792, 146928, 1215224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	switch base.I32_wrap_i64(y) {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
i:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dF
	Fn1569(m, b+4256, b+1264, 149184, b+1248, 1216664, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dL
	Fn3826(m, b+2112, b+1232, 86568, 1216736)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if aL == 0 {
		goto j
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dP
	Fn1569(m, b+4256, b+1216, 86568, b+1200, 1216808, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dR
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = B
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dT
	Fn1569(m, b+2080, b+1184, 48512, b+1168, 1216880, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = D
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dV
	Fn1569(m, b+4256, b+1152, 147848, b+1136, 1216952, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dX
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = E
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = F
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dZ
	Fn1569(m, b+2048, b+1120, 147904, b+1104, 1217024, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = G
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d0
	if base.I32_wrap_i64(G) == 0 {
		goto k
	}
	H = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = I
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	Fn1569(m, b+4256, b+1088, 158568, b+1072, 1217096, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if aR == 0 {
		goto l
	}
	J = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = K
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	Fn1569(m, b+4256, b+1056, 158592, b+1040, 1217168, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d6
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	L = d7
m:
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d9
	if base.I32_wrap_i64(L) != 9 {
		goto n
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eb
	Fn2006(m, b+4256, b+1008)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ed
o:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if ei == 1 {
		r = b + 2144
		goto p
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ek
	Fn1533(m, b+4256, b+992)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	r = b + 4256
p:
	e = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(t & 1206910976)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if aW == 0 {
		goto s
	}
	el = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eo
	Fn1569(m, b+4256, b+976, 48512, b+960, 1217312, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eu
	Fn3826(m, b+4256, b+944, 147224, 1217384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ew
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if aZ == 0 {
		goto t
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eA
	Fn1569(m, b+2128, b+928, 147224, b+912, 1217456, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eE
	Fn3826(m, b+4256, b+896, 147208, 1217528)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eG
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if a2 == 0 {
		goto u
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eK
	Fn1569(m, b+4256, b+880, 147208, b+864, 1217600, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eQ
	Fn3826(m, b+4256, b+848, 145080, 1217672)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eS
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if a5 == 0 {
		goto v
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eW
	Fn1569(m, b+4256, b+832, 145080, b+816, 1217744, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e2
	Fn3826(m, b+4256, b+800, 158616, 1217816)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e4
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if a8 == 0 {
		goto w
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e8
	Fn1569(m, b+4256, b+784, 158616, b+768, 1217888, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fe
	Fn3826(m, b+4256, b+752, 148144, 1217960)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fg
	bb = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bb == 0 {
		goto x
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fk
	Fn1569(m, b+4256, b+736, 148144, b+720, 1218032, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fq
	Fn3826(m, b+4256, b+704, 146216, 1218104)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fs
	be = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if be == 0 {
		goto y
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fw
	Fn1569(m, b+4256, b+688, 146216, b+672, 1218176, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fA
	Fn3826(m, b+4256, b+656, 158640, 1218248)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = N
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l3))) = N
	fB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fC
	if base.I32_wrap_i64(j) != 7 {
		goto e
	}
	hT = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(hT) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
z:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bm == 0 {
		goto A
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fW
	Fn1569(m, b+4256, b+560, 158640, b+544, 1218536, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f2
	Fn3826(m, b+4256, b+528, 148128, 1218608)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f4
	bp = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bp == 0 {
		goto B
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f8
	Fn1569(m, b+4256, b+512, 148128, b+496, 1218680, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ge
	Fn3826(m, b+4256, b+480, 46744, 1218752)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gg
	bs = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bs == 0 {
		goto C
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gk
	Fn1569(m, b+4256, b+464, 46744, b+448, 1218824, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gr
	Fn3826(m, b+4256, b+432, 88000, 1218896)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gt
	bv = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bv == 0 {
		goto D
	}
	gu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gx
	Fn1569(m, b+4256, b+416, 88000, b+400, 1218968, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gD
	Fn3826(m, b+4256, b+384, 148112, 1219040)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gF
	by = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if by == 0 {
		goto E
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gJ
	Fn1569(m, b+4256, b+368, 148112, b+352, 1219112, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gP
	Fn3826(m, b+4256, b+336, 158736, 1219184)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gR
	bB = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bB == 0 {
		goto F
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gV
	Fn1569(m, b+4256, b+320, 158736, b+304, 1219256, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g1
	Fn3826(m, b+4256, b+288, 158760, 1219328)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g3
	bE = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bE == 0 {
		goto G
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g7
	Fn1569(m, b+4256, b+272, 158760, b+256, 1219400, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hd
	Fn3826(m, b+4256, b+240, 88368, 1219472)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hf
	bH = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bH == 0 {
		goto H
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hj
	Fn1569(m, b+4256, b+224, 88368, b+208, 1219544, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hp
	Fn3826(m, b+4256, b+192, 158784, 1219616)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hr
	bK = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if bK == 0 {
		goto I
	}
	hs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hv
	Fn1569(m, b+4256, b+176, 158784, b+160, 1219688, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hz
	Fn3826(m, b+4256, b+144, 86328, 1219760)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = k
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hA
	g = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if k != 1 {
		goto J
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(15)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(14)) != 0 {
		goto b
	}
	if base.F64_ne(g, float64(1)) != 0 {
		goto c
	}
b:
	hD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hG
	Fn3826(m, b+4256, b+96, 86568, 1219832)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = l
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hH
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = X
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	x = bQ + l1
	ab = *(*float64)(unsafe.Add(a, uint32(x)+120))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(x)+128)))
	if n != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		o = l
		q = aa
		goto f
	}
K:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hK
	Fn2474(m, b+4256, b+80, b+64, b+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if bS != 0 {
		goto L
	}
	hY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if base.I32_trunc_sat_f64_u(hY) == 0 {
		o = l
		q = aa
		goto f
	}
L:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hM
	Fn3826(m, b+4240, b+32, 91560, 1355552)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	o = hN
	q = hZ
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = q
	bU = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if bU == 0 {
		goto M
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hR
	Fn1569(m, b+4256, b+16, 86568, b, 1219904, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
N:
	m.G0 = b + 4272
	return
a:
	return
M:
	Fn3714(m, 42, 85048)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn3714(m, 42, 85048)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn3714(m, 42, 85048)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3714(m, 42, 85048)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn3714(m, 42, 85048)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3714(m, 42, 85048)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn3714(m, 42, 85048)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn3714(m, 42, 85048)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3714(m, 42, 85048)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3714(m, 42, 85048)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn3714(m, 42, 85048)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn3714(m, 42, 85048)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn3714(m, 42, 85048)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3714(m, 42, 85048)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn3714(m, 42, 85048)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3714(m, 42, 85048)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3714(m, 42, 85048)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3714(m, 42, 85048)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3714(m, 42, 85048)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3714(m, 42, 85048)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn3714(m, 42, 85048)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn3714(m, 42, 85048)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn3714(m, 42, 85048)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn3714(m, 42, 85048)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn3714(m, 42, 85048)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn3714(m, 42, 85048)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn3714(m, 42, 85048)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn3714(m, 42, 85048)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn3714(m, 42, 85048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3714(m, 42, 85048)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hS = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(hS) != 0 {
		goto i
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ct
	Fn3826(m, b+2144, b+1776, 86328, 1215296)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cz
	Fn3826(m, b+2096, b+1760, 87736, 1215368)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cD
	Fn3826(m, b+2064, b+1744, 122232, 1215440)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cG
	Fn1295(m, l0, l1, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cP
	Fn3826(m, b+2032, b+1664, 156384, 1215512)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if al == 0 {
		goto W
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cT
	Fn1569(m, b+4256, b+1648, 156384, b+1632, 1215584, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cV
	Fn3826(m, b+2016, b+1616, 86568, 1215656)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto V
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cZ
	Fn1569(m, b+4256, b+1600, 86568, b+1584, 1215728, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c1
	Fn3826(m, b+2000, b+1568, 146200, 1215800)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto U
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c5
	Fn1569(m, b+4256, b+1552, 146200, b+1536, 1215872, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c7
	Fn3826(m, b+1984, b+1520, 144488, 1215944)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto T
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = db
	Fn1569(m, b+4256, b+1504, 144488, b+1488, 1216016, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dd
	Fn3826(m, b+1968, b+1472, 88432, 1216088)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto S
	}
	de = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dh
	Fn1569(m, b+4256, b+1456, 88432, b+1440, 1216160, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dj
	Fn3826(m, b+1952, b+1424, 88496, 1216232)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto R
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dn
	Fn1569(m, b+4256, b+1408, 88496, b+1392, 1216304, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dp
	Fn3826(m, b+1936, b+1376, 158544, 1216376)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto Q
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dt
	Fn1569(m, b+4256, b+1360, 158544, b+1344, 1216448, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == 0 {
		goto P
	}
	du = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dx
	Fn1569(m, b+4256, b+1328, 146928, b+1312, 1216520, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if z == 0 {
		goto O
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dB
	Fn1569(m, b+1920, b+1296, 146928, b+1280, 1216592, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = z
	goto m
n:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ef
	Fn3826(m, b+4256, b+1024, 48512, 1217240)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eh
	goto o
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		s = 0
		goto X
	}
	Y = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), Y)), e)
	if base.F64_lt(p, float64(0)) != 0 {
		goto Y
	}
	Z = p
Z:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
X:
	t = s
	goto r
Y:
	Z = base.F64_add(p, Y)
	goto Z
e:
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fE
	Fn3826(m, b+4256, b+640, 147208, 1218320)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = O
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fG
	Fn3826(m, b+4256, b+624, 158656, 1218392)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Q
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fI
	Fn3826(m, b+4256, b+608, 158672, 1218464)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = S
	u = 3
	Fn1521(m, b+4256, u)
	a = m.M
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fK
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	hU = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	d = v + base.I32_trunc_sat_f64_u(hU)
	hV = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = hV
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(fL)
	hW = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = hW
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(fM)
	hX = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = hX
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(fN)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	if w != 0 {
		goto aa
	}
	bk = Fn3794(m, 158696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(bk)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fQ
	Fn2030(m, b+4256, b+592, 1067120, b+576)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
ab:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fS
	goto z
aa:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto ab
c:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = V
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hC
	W = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	bO = Fn3824(m, b+128, b+112)
	a = m.M
	if bO == 0 {
		goto N
	}
	goto b
J:
	h = base.I32_trunc_sat_f64_u(g)
	f = base.I32_wrap_i64(k)
	if f != 1 {
		goto ac
	}
	if h == 0 {
		goto b
	}
ac:
	bN = base.B2i32(f != 1)
	if f != 1 {
		goto ad
	}
	if h == 15 {
		goto b
	}
ad:
	if f != 1 {
		goto ae
	}
	if h == 14 {
		goto b
	}
ae:
	if f != 1 {
		goto c
	}
	if h == 1 {
		goto b
	}
	goto c
	goto c
}
func Fn1496(m *base.Module) {
	a := m.M
	var c, aT, aU, aV, aW, aX, aY, aZ, H, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, I, a8, a9, gJ, gK, gL, ba, bb, bc, bd, be, bf, bg, bh, J int64
	var bi, bj, bk, bl, bm, bn, bo, bp, K, bq, br, bs, bt, bu, bv, bw int64
	var bx, L, by, bz, gM, gN, gO, bA, bB, bC, bD, bE, bF, bG, N, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, O, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var P, bX, bY, bZ, b0, b1, b2, b3, b4, Q, b5, b6, gP, gQ, gR, b7 int64
	var b8, b9, ca, cb, cc, cd, R, ce, cf, cg, ch, ci, cj, ck, cl, S int64
	var cm, cn, co, cp, cq, cr, cs, ct, T, cu, cv, cw, cx, cy, cz, cA int64
	var cB, U, cC, cD, cE, cF, cG, cH, cI, cJ, V, cK, cL, gS, gT, gU int64
	var cM, cN, cO, cP, cQ, cR, cS, W, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var X, c1, c2, gV, gW, gX, c3, c4, gY, gZ, c5, c6, g0, g1, g2, g3 int64
	var g4, g5, c7, g6, g7, g8, g9, ha, c8, c9, hb, hc, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, hd, he, hf, hg, dk, dl, hh, hi, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, hj, hk, hl, hm, dw, dx, hn, ho int64
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, hp, hq, dK, dL int64
	var hr, hs, dM, dN, ht, hu, hv, hw, dO, hx, dP, Y, dQ, hy, hz, dR int64
	var dS, hA, hB, hC, hD, hE, hF, dT, dU, hG, hH, hI, hJ, hK, hL, dV int64
	var dW, hM, hN, hO, hP, hQ, hR, dX, dY, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, dZ, x, d0, d1, h2, d2, h3, h4, h5, d3, d4, h6, h7 int64
	var h8, h9, d5, ia, ib, d6, d7, d8, d9, ea, eb, ic, id, ie, ig, ih int64
	var ii, ij, ik, il, im, in, io, ip, iq, ec, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, iA, iB, iC, ed, ee, ef, eg, iD, iE, eh, ei, ej, ek int64
	var iF, iG, el, em, iH, iI, iJ, iK, iL, iM, en, eo, ep, iN, iO, iP int64
	var iQ, iR, eq, er, iS, iT, iU, iV, iW, iX, iY, iZ, es, et, i0, i1 int64
	var i2, i3, eu, ev, i4, i5, i6, i7, i8, i9, ja, jb, ew, ex, jc, jd int64
	var je, jf, jg, jh, ey, ez, ji, jj, eA, eB, eC, jk, jl, eD, eE, eF int64
	var eG, jm, jn int64
	var jo, b, eH, eI, ar, Z, jp, jq, jr, js, aa, jt, eJ, ju, eK, jv int32
	var A, eL, eM, eN, as, ab, jw, jx, jy, B, ac, eO, jz, eP, jA, at int32
	var eQ, eR, jB, jC, eS, eT, jD, eU, jE, au, eV, eW, jF, eX, jG, eY int32
	var eZ, e0, av, ad, jH, jI, jJ, y, ae, e1, jK, e2, jL, aw, e3, e4 int32
	var jM, jN, e5, e6, jO, e7, jP, ax, e8, e9, jQ, fa, fb, jR, fc, jS int32
	var ay, fd, fe, jT, ff, jU, fg, fh, fi, az, af, jV, jW, jX, w, ag int32
	var fj, jY, fk, jZ, aA, fl, fm, j0, j1, fn, fo, j2, fp, j3, aB, fq int32
	var fr, j4, fs, ft, j5, fu, j6, aC, fv, fw, j7, fx, fy, j8, fz, j9 int32
	var aD, fA, fB, ka, fC, kb, fD, fE, fF, aE, ah, kc, kd, ke, d, ai int32
	var fG, kf, fH, kg, aF, fI, fJ, kh, ki, fK, fL, kj, fM, kk, aG, fN int32
	var fO, kl, fP, fQ, km, fR, kn, aH, fS, fT, ko, fU, fV, kp, fW, kq int32
	var aI, fX, fY, kr, fZ, f0, ks, f1, kt, aJ, f2, f3, ku, f4, kv, f5 int32
	var f6, f7, aK, aj, kw, kx, ky, C, ak, f8, kz, f9, kA, aL, ga, gb int32
	var kB, kC, gc, gd, kD, ge, kE, aM, gf, gg, kF, gh, kG, kH, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var gi, gj, aN, al, k0, k1, k2, k3, D, gk, k4, am, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo int32
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, aO, z, lz, e, gl, aP int32
	var lA, lB, lC, lD, lE, lF, an, lG, E, lH, aQ, lI, lJ, lK, lL, lM int32
	var ao, lN, F, lO, aR, lP, lQ, lR, lS, lT, lU, lV, lW, lX, gm, ap int32
	var gn, lY, gp, lZ, l0, l1, l2, l3, gq, gr, l4, gs, l5, gt, gu, l6 int32
	var gv, l7, l8, l9, ma, mb, mc, md, gw, gx, me, gy, mf, mg, mh, aq int32
	var mi, G, mj, aS, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int32
	var mw int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v float64
	var gz, gA, gB, mx, gC, gD, gE, gF, gG, gH, gI float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = kH, kI, kT, kU, lc, ld, lE, lF, lK, lL, lR, lS, l9, ma
	c = 0
	jo = m.G0
	b = jo - 2928
	m.G0 = b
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
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH<<1)+uint32(_consts[56]))))
	ar = eH * 12
	Z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57])))
	jp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	if uint32(jp) <= uint32(Z) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57]))) = Z + eI
	jq = *(*int32)(unsafe.Add(a, _consts[59]))
	jr = 37
	*(*uint8)(unsafe.Add(a, uint32(jq+int32(uint32(Z)>>4)))) = uint8(jr)
	aa = Z
ac:
	jt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jt+aa))) = 0
	eJ = 0
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = ju + aa + eJ
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(eK)+16)) = uint8(eJ)
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jv+aa)+4)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	eL = 72
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(eM<<1)+uint32(_consts[56]))))
	as = eM * 12
	ab = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[57])))
	jw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	if uint32(jw) <= uint32(ab) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[57]))) = ab + eN
	jx = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(jx+int32(uint32(ab)>>4)))) = uint8(eL)
	B = ab
ae:
	ac = A + B
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	aT = 4680387902977343488
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aT
	eO = b + 1904
	f = *(*float64)(unsafe.Add(a, uint32(eO)))
	aV = *(*int64)(unsafe.Add(a, uint32(eO)+8))
	aW = aV + -1
	if 3 < uint64(aW) {
		goto c
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto af
	}
	aX = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aX) {
		goto ag
	}
	aY = aX
ah:
	H = aY
s:
	jB = 0
	jC = *(*int32)(unsafe.Add(a, _consts[0]))
	eS = jC + B
	*(*int32)(unsafe.Add(a, uint32(eS))) = 1
	if H == 0 {
		goto ai
	}
	a0 = H
aj:
	*(*int64)(unsafe.Add(a, uint32(eS+jB)+16)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a1
	a2 = 4680392850779668480
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a1
	eT = b + 1888
	g = *(*float64)(unsafe.Add(a, uint32(eT)))
	a3 = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto d
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ak
	}
	a5 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a5) {
		goto al
	}
	a6 = a5
am:
	I = a6
t:
	jF = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = jF + B
	*(*int32)(unsafe.Add(a, uint32(eX))) = 2
	if I == 0 {
		goto an
	}
	a8 = I
ao:
	*(*int64)(unsafe.Add(a, uint32(eX+8)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(B)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a9
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gJ
	Fn1489(m, b+2784, b+1872)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[94])) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[95])) = gL
	eY = 72
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ<<1)+uint32(_consts[56]))))
	av = eZ * 12
	ad = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57])))
	jH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[58])))
	if uint32(jH) <= uint32(ad) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57]))) = ad + e0
	jI = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(jI+int32(uint32(ad)>>4)))) = uint8(eY)
	y = ad
aq:
	ae = A + y
	ba = 3
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	bb = 4680387902977343488
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bb
	e1 = b + 1856
	h = *(*float64)(unsafe.Add(a, uint32(e1)))
	bd = *(*int64)(unsafe.Add(a, uint32(e1)+8))
	be = bd + -1
	if uint64(ba) < uint64(be) {
		goto e
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ar
	}
	bf = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bf) {
		goto as
	}
	bg = bf
at:
	J = bg
u:
	jM = 0
	jN = *(*int32)(unsafe.Add(a, _consts[0]))
	e5 = jN + y
	*(*int32)(unsafe.Add(a, uint32(e5))) = 1
	if J == 0 {
		goto au
	}
	bi = J
av:
	*(*int64)(unsafe.Add(a, uint32(e5+jM)+16)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bj
	bk = 4680395599558737920
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bj
	e6 = b + 1840
	i = *(*float64)(unsafe.Add(a, uint32(e6)))
	bl = *(*int64)(unsafe.Add(a, uint32(e6)+8))
	bm = bl + -1
	if 3 < uint64(bm) {
		goto f
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aw
	}
	bn = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bn) {
		goto ax
	}
	bo = bn
ay:
	K = bo
v:
	jQ = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = jQ + y
	*(*int32)(unsafe.Add(a, uint32(fa))) = 2
	if K == 0 {
		goto az
	}
	bq = K
aA:
	*(*int64)(unsafe.Add(a, uint32(fa+8)+16)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = br
	bs = 4680396149314551808
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = br
	fb = b + 1824
	j = *(*float64)(unsafe.Add(a, uint32(fb)))
	bt = *(*int64)(unsafe.Add(a, uint32(fb)+8))
	bu = bt + -1
	if 3 < uint64(bu) {
		goto g
	}
	switch base.I32_wrap_i64(bu) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aB
	}
	bv = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bv) {
		goto aC
	}
	bw = bv
aD:
	L = bw
w:
	jT = *(*int32)(unsafe.Add(a, _consts[0]))
	ff = jT + y
	*(*int32)(unsafe.Add(a, uint32(ff))) = 3
	if L == 0 {
		goto aE
	}
	by = L
aF:
	*(*int64)(unsafe.Add(a, uint32(ff+16)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(ae))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(y)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bz
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gM
	Fn1489(m, b+2784, b+1808)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[97])) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[98])) = gO
	fg = 72
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(fh<<1)+uint32(_consts[56]))))
	az = fh * 12
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	jV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58])))
	if uint32(jV) <= uint32(af) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57]))) = af + fi
	jW = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(af)>>4)))) = uint8(fg)
	w = af
aH:
	ag = A + w
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	bA = 4680387902977343488
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bA
	fj = b + 1792
	k = *(*float64)(unsafe.Add(a, uint32(fj)))
	bC = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	bD = bC + -1
	if 3 < uint64(bD) {
		goto h
	}
	switch base.I32_wrap_i64(bD) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aI
	}
	bE = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bE) {
		goto aJ
	}
	bF = bE
aK:
	N = bF
x:
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[0]))
	fn = j1 + w
	*(*int32)(unsafe.Add(a, uint32(fn))) = 1
	if N == 0 {
		goto aL
	}
	bH = N
aM:
	*(*int64)(unsafe.Add(a, uint32(fn+j0)+16)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bI
	bJ = 4680395599558737920
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bI
	fo = b + 1776
	l = *(*float64)(unsafe.Add(a, uint32(fo)))
	bK = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	bL = bK + -1
	if 3 < uint64(bL) {
		goto i
	}
	switch base.I32_wrap_i64(bL) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aN
	}
	bM = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bM) {
		goto aO
	}
	bN = bM
aP:
	O = bN
y:
	j4 = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = j4 + w
	*(*int32)(unsafe.Add(a, uint32(fs))) = 2
	if O == 0 {
		goto aQ
	}
	bP = O
aR:
	*(*int64)(unsafe.Add(a, uint32(fs+8)+16)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bQ
	bR = 4680409893209899008
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bQ
	ft = b + 1760
	n = *(*float64)(unsafe.Add(a, uint32(ft)))
	bS = *(*int64)(unsafe.Add(a, uint32(ft)+8))
	bT = bS + -1
	if 3 < uint64(bT) {
		goto j
	}
	switch base.I32_wrap_i64(bT) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aS
	}
	bU = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bU) {
		goto aT
	}
	bV = bU
aU:
	P = bV
z:
	j7 = *(*int32)(unsafe.Add(a, _consts[0]))
	fx = j7 + w
	*(*int32)(unsafe.Add(a, uint32(fx))) = 3
	if P == 0 {
		goto aV
	}
	bX = P
aW:
	*(*int64)(unsafe.Add(a, uint32(fx+16)+16)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bY
	bZ = 4680410442965712896
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bY
	fy = b + 1744
	o = *(*float64)(unsafe.Add(a, uint32(fy)))
	b0 = *(*int64)(unsafe.Add(a, uint32(fy)+8))
	b1 = b0 + -1
	if 3 < uint64(b1) {
		goto k
	}
	switch base.I32_wrap_i64(b1) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aX
	}
	b2 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(b2) {
		goto aY
	}
	b3 = b2
aZ:
	Q = b3
A:
	ka = *(*int32)(unsafe.Add(a, _consts[0]))
	fC = ka + w
	*(*int32)(unsafe.Add(a, uint32(fC))) = 4
	if Q == 0 {
		goto a0
	}
	b5 = Q
a1:
	*(*int64)(unsafe.Add(a, uint32(fC+24)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(ag))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(w)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b6
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gP
	Fn1489(m, b+2784, b+1728)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[99])) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[100])) = gR
	fD = 72
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE<<1)+uint32(_consts[56]))))
	aE = fE * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[57])))
	kc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[58])))
	if uint32(kc) <= uint32(ah) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[57]))) = ah + fF
	kd = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(kd+int32(uint32(ah)>>4)))) = uint8(fD)
	d = ah
a3:
	ai = A + d
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	b7 = 4680413191744782336
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b7
	fG = b + 1712
	p = *(*float64)(unsafe.Add(a, uint32(fG)))
	b9 = *(*int64)(unsafe.Add(a, uint32(fG)+8))
	ca = b9 + -1
	if 3 < uint64(ca) {
		goto l
	}
	switch base.I32_wrap_i64(ca) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a4
	}
	cb = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cb) {
		goto a5
	}
	cc = cb
a6:
	R = cc
B:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	fK = ki + d
	*(*int32)(unsafe.Add(a, uint32(fK))) = 1
	if R == 0 {
		goto a7
	}
	ce = R
a8:
	*(*int64)(unsafe.Add(a, uint32(fK+kh)+16)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cf
	cg = 4680413741500596224
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cf
	fL = b + 1696
	q = *(*float64)(unsafe.Add(a, uint32(fL)))
	ch = *(*int64)(unsafe.Add(a, uint32(fL)+8))
	ci = ch + -1
	if 3 < uint64(ci) {
		goto m
	}
	switch base.I32_wrap_i64(ci) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a9
	}
	cj = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cj) {
		goto ba
	}
	ck = cj
bb:
	S = ck
C:
	kl = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = kl + d
	*(*int32)(unsafe.Add(a, uint32(fP))) = 2
	if S == 0 {
		goto bc
	}
	cm = S
bd:
	*(*int64)(unsafe.Add(a, uint32(fP+8)+16)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cn
	co = 4680414291256410112
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cn
	fQ = b + 1680
	r = *(*float64)(unsafe.Add(a, uint32(fQ)))
	cp = *(*int64)(unsafe.Add(a, uint32(fQ)+8))
	cq = cp + -1
	if 3 < uint64(cq) {
		goto n
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto be
	}
	cr = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cr) {
		goto bf
	}
	cs = cr
bg:
	T = cs
D:
	ko = *(*int32)(unsafe.Add(a, _consts[0]))
	fU = ko + d
	*(*int32)(unsafe.Add(a, uint32(fU))) = 3
	if T == 0 {
		goto bh
	}
	cu = T
bi:
	*(*int64)(unsafe.Add(a, uint32(fU+16)+16)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cv
	cw = 4680414841012224000
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cv
	fV = b + 1664
	s = *(*float64)(unsafe.Add(a, uint32(fV)))
	cx = *(*int64)(unsafe.Add(a, uint32(fV)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto o
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bj
	}
	cz = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(cz) {
		goto bk
	}
	cA = cz
bl:
	U = cA
E:
	kr = *(*int32)(unsafe.Add(a, _consts[0]))
	fZ = kr + d
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 4
	if U == 0 {
		goto bm
	}
	cC = U
bn:
	*(*int64)(unsafe.Add(a, uint32(fZ+24)+16)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cD
	cE = 4680415390768037888
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cD
	f0 = b + 1648
	t = *(*float64)(unsafe.Add(a, uint32(f0)))
	cF = *(*int64)(unsafe.Add(a, uint32(f0)+8))
	cG = cF + -1
	if 3 < uint64(cG) {
		goto p
	}
	switch base.I32_wrap_i64(cG) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bo
	}
	cH = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cH) {
		goto bp
	}
	cI = cH
bq:
	V = cI
F:
	ku = *(*int32)(unsafe.Add(a, _consts[0]))
	f4 = ku + d
	*(*int32)(unsafe.Add(a, uint32(f4))) = 5
	if V == 0 {
		goto br
	}
	cK = V
bs:
	*(*int64)(unsafe.Add(a, uint32(f4+32)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(ai))) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(d)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cL
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gS
	Fn1489(m, b+2784, b+1632)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[102])) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[103])) = gU
	f5 = 72
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[56]))))
	aK = f6 * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[57])))
	kw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[58])))
	if uint32(kw) <= uint32(aj) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[57]))) = aj + f7
	kx = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(kx+int32(uint32(aj)>>4)))) = uint8(f5)
	C = aj
bu:
	ak = A + C
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	cM = 4680387902977343488
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cM
	f8 = b + 1616
	u = *(*float64)(unsafe.Add(a, uint32(f8)))
	cO = *(*int64)(unsafe.Add(a, uint32(f8)+8))
	cP = cO + -1
	if 3 < uint64(cP) {
		goto q
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bv
	}
	cQ = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(cQ) {
		goto bw
	}
	cR = cQ
bx:
	W = cR
G:
	kB = 0
	kC = *(*int32)(unsafe.Add(a, _consts[0]))
	gc = kC + C
	*(*int32)(unsafe.Add(a, uint32(gc))) = 1
	if W == 0 {
		goto by
	}
	cT = W
bz:
	*(*int64)(unsafe.Add(a, uint32(gc+kB)+16)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cU
	cV = 4680418689302921216
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cU
	gd = b + 1600
	v = *(*float64)(unsafe.Add(a, uint32(gd)))
	cW = *(*int64)(unsafe.Add(a, uint32(gd)+8))
	cX = cW + -1
	if 3 < uint64(cX) {
		goto r
	}
	switch base.I32_wrap_i64(cX) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bA
	}
	cY = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cY) {
		goto bB
	}
	cZ = cY
bC:
	X = cZ
H:
	kF = *(*int32)(unsafe.Add(a, _consts[0]))
	gh = kF + C
	*(*int32)(unsafe.Add(a, uint32(gh))) = 2
	if X == 0 {
		goto bD
	}
	c1 = X
bE:
	*(*int64)(unsafe.Add(a, uint32(gh+8)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(C)
	c2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c2
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gV
	Fn1489(m, b+2784, b+1584)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = 8
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[104])) = gW
	kI = 0
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[105])) = gX
	c3 = 4680421987837804544
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c3
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c4
	gY = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gY
	gZ = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gZ
	Fn1787(m, b+2912, b+1568, b+1552, 795997144)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c5
	c6 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c5
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g1
	Fn1787(m, b+2896, b+1536, b+1520, 132808088)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g2
	g3 = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g5
	Fn2491(m, b+2880, b+1504, b+1488)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = Fn1840(m)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(kM)
	c7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c7
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = g7
	g8 = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g8
	g9 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ha
	Fn1438(m, b+2784, b+1472, b+1456, b+1440)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	c8 = 4680423087349432320
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c8
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c9
	hb = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hb
	hc = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hc
	Fn1787(m, b+2784, b+1424, b+1408, -1309052332)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = db
	dc = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = da
	Fn1787(m, b+2784, b+1392, b+1376, 132808088)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = df
	dg = 4680424186861060096
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dg
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = de
	Fn1787(m, b+2784, b+1360, b+1344, 1183039982)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dj
	hd = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hd
	he = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = di
	Fn2491(m, b+2784, b+1328, b+1312)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = 8
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[112])) = hf
	kU = 0
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[113])) = hg
	dk = 4680423087349432320
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dk
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dl
	hh = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hh
	hi = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hi
	Fn1787(m, b+2784, b+1296, b+1280, -1309052332)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dn
	do = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	Fn1787(m, b+2784, b+1264, b+1248, 132808088)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dr
	ds = 4680425836128501760
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ds
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dq
	Fn1787(m, b+2784, b+1232, b+1216, -475492168)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dv
	hj = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hj
	hk = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = du
	Fn2491(m, b+2784, b+1200, b+1184)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[114])) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[115])) = hm
	kZ = 2
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(gi<<1)+uint32(_consts[56]))))
	aN = gi * 12
	al = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[57])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[58])))
	if uint32(k0) <= uint32(al) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[57]))) = al + gj
	k1 = *(*int32)(unsafe.Add(a, _consts[59]))
	k2 = 72
	*(*uint8)(unsafe.Add(a, uint32(k1+int32(uint32(al)>>4)))) = uint8(k2)
	D = al
bG:
	gk = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[0]))
	am = k4 + D
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = gk
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = kZ
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = gk
	dw = 4680423087349432320
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dx
	hn = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hn
	ho = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ho
	Fn1787(m, b+2784, b+1168, b+1152, -1309052332)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dz
	dA = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dA
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dy
	Fn1787(m, b+2784, b+1136, b+1120, 132808088)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dD
	dE = 4680424186861060096
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dE
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dC
	Fn1787(m, b+2784, b+1104, b+1088, 1183039982)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dG
	k8 = 0
	Fn3791(m, D, k8, b+1072)
	a = m.M
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dI
	dJ = 4680423087349432320
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dI
	hp = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hp
	hq = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hq
	Fn1787(m, b+2864, b+1056, b+1040, -1309052332)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dK
	dL = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dK
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hs
	Fn1787(m, b+2848, b+1024, b+1008, 132808088)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dM
	dN = 4680425836128501760
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dM
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hu
	Fn1787(m, b+2832, b+992, b+976, -475492168)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hw
	Fn3791(m, D, 1, b+960)
	a = m.M
	lc = 0
	*(*float64)(unsafe.Add(a, _consts[116])) = base.F64_convert_i32_u(D)
	ld = 8
	dO = 72
	*(*int64)(unsafe.Add(a, _consts[117])) = dO
	*(*int64)(unsafe.Add(a, _consts[118])) = dO
	hx = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, _consts[119])) = hx
	dP = 4680427485395943424
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dP
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Y
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	Fn1811(m, b+2784, b+944, b+928)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[120])) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[121])) = hz
	lf = Fn1836(m)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(lf)
	lh = *(*int32)(unsafe.Add(a, _consts[122]))
	if lh == 0 {
		goto bH
	}
	dR = 4680454423430823936
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dR
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dS
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hB
	hC = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hC
	hD = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hD
	Fn1790(m, b+2784, b+912, b+896, b+880, 588181694)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hF
	lj = *(*int32)(unsafe.Add(a, _consts[124]))
	if lj != 0 {
		gz = float64(73712)
		goto bI
	}
	lk = Fn1829(m)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	gz = base.F64_convert_i32_u(lk)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gz
	lm = *(*int32)(unsafe.Add(a, _consts[122]))
	if lm == 0 {
		goto bJ
	}
	dT = 4680454973186637824
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dT
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dU
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hH
	hI = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hI
	hJ = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hJ
	Fn1790(m, b+2784, b+864, b+848, b+832, 561236152)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hL
	lo = *(*int32)(unsafe.Add(a, _consts[125]))
	if lo != 0 {
		gA = float64(73720)
		goto bK
	}
	lp = Fn1820(m)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	gA = base.F64_convert_i32_u(lp)
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gA
	lr = *(*int32)(unsafe.Add(a, _consts[122]))
	if lr == 0 {
		goto bL
	}
	dV = 4680455522942451712
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dV
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dW
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hN
	hO = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hO
	hP = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hP
	Fn1790(m, b+2784, b+816, b+800, b+784, 1324961726)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hR
	lt = *(*int32)(unsafe.Add(a, _consts[126]))
	if lt != 0 {
		gB = float64(73688)
		goto bM
	}
	lu = Fn1818(m)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	gB = base.F64_convert_i32_u(lu)
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gB
	lw = *(*int32)(unsafe.Add(a, _consts[122]))
	if lw == 0 {
		goto bN
	}
	dX = 4680456622454079488
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dX
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dY
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hT
	hU = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hU
	hV = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hV
	Fn1790(m, b+2784, b+768, b+752, b+736, -1711475521)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hX
	hY = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hY
	hZ = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hZ
	Fn2051(m, b+2784, b+720)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = h1
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aO = base.I32_trunc_sat_f64_u(mx)
	z = 0
bO:
	lz = *(*int32)(unsafe.Add(a, uint32(A+aO)))
	if lz <= z {
		goto bP
	}
	e = b + 2784
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = gl + aO
	lA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(lA) <= uint32(z) {
		goto bQ
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(z) < uint32(lB) {
		goto bR
	}
bQ:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(e))) = dZ
b:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h2
	if base.I32_wrap_i64(d1) != 0 {
		goto bS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aO)
	d2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h3
	Fn2167(m, b+2784, b+208, z)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h5
bS:
	lE = 0
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, _consts[127])) = d3
	lF = 8
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, _consts[128])) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d3
	h6 = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h6
	h7 = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h7
	Fn1937(m, b+2128, b+192)
	a = m.M
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h9
	an = b + 176
	lG = m.G0
	E = lG - 16
	m.G0 = E
	d5 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if 1 < uint64(d5+-1) {
		goto bT
	}
	gC = *(*float64)(unsafe.Add(a, uint32(an)))
	gD = float64(0)
	aQ = base.F64_gt(gC, gD) | base.F64_lt(gC, gD)
I:
	m.G0 = E + 16
	if aQ == 0 {
		goto bU
	}
	d6 = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d7
	d8 = 4680458271721521152
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d8
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d6
	Fn1787(m, b+2784, b+160, b+144, 1389047385)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ea
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = id
	ie = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ie
	ig = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	Fn2474(m, b+2784, b+128, b+112, b+96)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ii
bV:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iq
	ao = b + 48
	lN = m.G0
	F = lN - 16
	m.G0 = F
	ec = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if 1 < uint64(ec+-1) {
		goto bW
	}
	gE = *(*float64)(unsafe.Add(a, uint32(ao)))
	gF = float64(0)
	aR = base.F64_gt(gE, gF) | base.F64_lt(gE, gF)
J:
	m.G0 = F + 16
	if aR != 0 {
		goto bX
	}
	it = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = it
	iu = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iu
	Fn1549(m, b+2096, b+32)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iy
	Fn1548(m, b+2784, b+16, b)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
bX:
	z = z + 1
	goto bO
ab:
	js = Fn3716(m, eI, 37)
	a = m.M
	aa = js
	goto ac
ad:
	jy = Fn3716(m, eN, eL)
	a = m.M
	B = jy
	goto ae
c:
	H = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
af:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bY
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
bY:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	eR = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bZ:
	H = base.I64_extend_i32_u(eR) | -2212217395085312
	goto s
ag:
	aY = 9221120237041090560
	goto ah
K:
	jz = 0
	eP = Fn3694(m, jz, 4)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	at = eP + jA
	aZ = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(at))) = base.F64_lt(f, float64(0))
	if uint64(aZ) < 4294967296 {
		goto b0
	}
	eQ = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = eQ
	eR = eP
	goto bZ
b0:
	eQ = 1
	goto b1
ai:
	a0 = -2243003720663040
	goto aj
d:
	I = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
ak:
	if base.F64_ge(g, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
b2:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	eW = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
b3:
	I = base.I64_extend_i32_u(eW) | -2212217395085312
	goto t
al:
	a6 = 9221120237041090560
	goto am
L:
	jD = 0
	eU = Fn3694(m, jD, 4)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, _consts[0]))
	au = eU + jE
	a7 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(g, float64(0))
	if uint64(a7) < 4294967296 {
		goto b4
	}
	eV = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eV
	eW = eU
	goto b3
b4:
	eV = 1
	goto b5
an:
	a8 = -2243003720663040
	goto ao
a:
	return
ap:
	jJ = Fn3716(m, e0, eY)
	a = m.M
	y = jJ
	goto aq
e:
	J = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
ar:
	if base.F64_ge(h, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
b6:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	e4 = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
b7:
	J = base.I64_extend_i32_u(e4) | -2212217395085312
	goto u
as:
	bg = 9221120237041090560
	goto at
M:
	jK = 0
	e2 = Fn3694(m, jK, 4)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = e2 + jL
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(h, float64(0))
	if uint64(bh) < 4294967296 {
		goto b8
	}
	e3 = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = e3
	e4 = e2
	goto b7
b8:
	e3 = 1
	goto b9
au:
	bi = -2243003720663040
	goto av
f:
	K = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
aw:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
ca:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	e9 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
cb:
	K = base.I64_extend_i32_u(e9) | -2212217395085312
	goto v
ax:
	bo = 9221120237041090560
	goto ay
N:
	jO = 0
	e7 = Fn3694(m, jO, 4)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = e7 + jP
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(i, float64(0))
	if uint64(bp) < 4294967296 {
		goto cc
	}
	e8 = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = e8
	e9 = e7
	goto cb
cc:
	e8 = 1
	goto cd
az:
	bq = -2243003720663040
	goto aA
g:
	L = bt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
aB:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
ce:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	fe = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
cf:
	L = base.I64_extend_i32_u(fe) | -2212217395085312
	goto w
aC:
	bw = 9221120237041090560
	goto aD
O:
	jR = 0
	fc = Fn3694(m, jR, 4)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = fc + jS
	bx = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(j, float64(0))
	if uint64(bx) < 4294967296 {
		goto cg
	}
	fd = 2
ch:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fd
	fe = fc
	goto cf
cg:
	fd = 1
	goto ch
aE:
	by = -2243003720663040
	goto aF
aG:
	jX = Fn3716(m, fi, fg)
	a = m.M
	w = jX
	goto aH
h:
	N = bC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto x
aI:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto h
	}
ci:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	fm = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
cj:
	N = base.I64_extend_i32_u(fm) | -2212217395085312
	goto x
aJ:
	bF = 9221120237041090560
	goto aK
P:
	jY = 0
	fk = Fn3694(m, jY, 4)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = fk + jZ
	bG = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(k, float64(0))
	if uint64(bG) < 4294967296 {
		goto ck
	}
	fl = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fl
	fm = fk
	goto cj
ck:
	fl = 1
	goto cl
aL:
	bH = -2243003720663040
	goto aM
i:
	O = bK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto y
aN:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto i
	}
cm:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	fr = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cn:
	O = base.I64_extend_i32_u(fr) | -2212217395085312
	goto y
aO:
	bN = 9221120237041090560
	goto aP
Q:
	j2 = 0
	fp = Fn3694(m, j2, 4)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = fp + j3
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(l, float64(0))
	if uint64(bO) < 4294967296 {
		goto co
	}
	fq = 2
cp:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = fq
	fr = fp
	goto cn
co:
	fq = 1
	goto cp
aQ:
	bP = -2243003720663040
	goto aR
j:
	P = bS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto z
aS:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cq
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
cq:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	fw = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cr:
	P = base.I64_extend_i32_u(fw) | -2212217395085312
	goto z
aT:
	bV = 9221120237041090560
	goto aU
R:
	j5 = 0
	fu = Fn3694(m, j5, 4)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = fu + j6
	bW = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(n, float64(0))
	if uint64(bW) < 4294967296 {
		goto cs
	}
	fv = 2
ct:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fv
	fw = fu
	goto cr
cs:
	fv = 1
	goto ct
aV:
	bX = -2243003720663040
	goto aW
k:
	Q = b0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto A
aX:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cu
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto k
	}
cu:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	fB = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cv:
	Q = base.I64_extend_i32_u(fB) | -2212217395085312
	goto A
aY:
	b3 = 9221120237041090560
	goto aZ
S:
	j8 = 0
	fz = Fn3694(m, j8, 4)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = fz + j9
	b4 = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(o, float64(0))
	if uint64(b4) < 4294967296 {
		goto cw
	}
	fA = 2
cx:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = fA
	fB = fz
	goto cv
cw:
	fA = 1
	goto cx
a0:
	b5 = -2243003720663040
	goto a1
a2:
	ke = Fn3716(m, fF, fD)
	a = m.M
	d = ke
	goto a3
l:
	R = b9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto B
a4:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cy
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto l
	}
cy:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	fJ = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cz:
	R = base.I64_extend_i32_u(fJ) | -2212217395085312
	goto B
a5:
	cc = 9221120237041090560
	goto a6
T:
	kf = 0
	fH = Fn3694(m, kf, 4)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = fH + kg
	cd = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(p, float64(0))
	if uint64(cd) < 4294967296 {
		goto cA
	}
	fI = 2
cB:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = fI
	fJ = fH
	goto cz
cA:
	fI = 1
	goto cB
a7:
	ce = -2243003720663040
	goto a8
m:
	S = ch<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto C
a9:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cC
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto m
	}
cC:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	fO = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cD:
	S = base.I64_extend_i32_u(fO) | -2212217395085312
	goto C
ba:
	ck = 9221120237041090560
	goto bb
U:
	kj = 0
	fM = Fn3694(m, kj, 4)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = fM + kk
	cl = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(q, float64(0))
	if uint64(cl) < 4294967296 {
		goto cE
	}
	fN = 2
cF:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = fN
	fO = fM
	goto cD
cE:
	fN = 1
	goto cF
bc:
	cm = -2243003720663040
	goto bd
n:
	T = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto D
be:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cG
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto n
	}
cG:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	fT = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cH:
	T = base.I64_extend_i32_u(fT) | -2212217395085312
	goto D
bf:
	cs = 9221120237041090560
	goto bg
V:
	km = 0
	fR = Fn3694(m, km, 4)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = fR + kn
	ct = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(r, float64(0))
	if uint64(ct) < 4294967296 {
		goto cI
	}
	fS = 2
cJ:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fS
	fT = fR
	goto cH
cI:
	fS = 1
	goto cJ
bh:
	cu = -2243003720663040
	goto bi
o:
	U = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto E
bj:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cK
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto o
	}
cK:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	fY = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cL:
	U = base.I64_extend_i32_u(fY) | -2212217395085312
	goto E
bk:
	cA = 9221120237041090560
	goto bl
W:
	kp = 0
	fW = Fn3694(m, kp, 4)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = fW + kq
	cB = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(s, float64(0))
	if uint64(cB) < 4294967296 {
		goto cM
	}
	fX = 2
cN:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fX
	fY = fW
	goto cL
cM:
	fX = 1
	goto cN
bm:
	cC = -2243003720663040
	goto bn
p:
	V = cF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto F
bo:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cO
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto p
	}
cO:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	f3 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cP:
	V = base.I64_extend_i32_u(f3) | -2212217395085312
	goto F
bp:
	cI = 9221120237041090560
	goto bq
X:
	ks = 0
	f1 = Fn3694(m, ks, 4)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = f1 + kt
	cJ = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(t, float64(0))
	if uint64(cJ) < 4294967296 {
		goto cQ
	}
	f2 = 2
cR:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = f2
	f3 = f1
	goto cP
cQ:
	f2 = 1
	goto cR
br:
	cK = -2243003720663040
	goto bs
bt:
	ky = Fn3716(m, f7, f5)
	a = m.M
	C = ky
	goto bu
q:
	W = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto G
bv:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cS
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto q
	}
cS:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	gb = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cT:
	W = base.I64_extend_i32_u(gb) | -2212217395085312
	goto G
bw:
	cR = 9221120237041090560
	goto bx
Y:
	kz = 0
	f9 = Fn3694(m, kz, 4)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = f9 + kA
	cS = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(u, float64(0))
	if uint64(cS) < 4294967296 {
		goto cU
	}
	ga = 2
cV:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ga
	gb = f9
	goto cT
cU:
	ga = 1
	goto cV
by:
	cT = -2243003720663040
	goto bz
r:
	X = cW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto H
bA:
	if base.F64_ge(v, float64(0)) == 0 {
		goto cW
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto r
	}
cW:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	gg = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
cX:
	X = base.I64_extend_i32_u(gg) | -2212217395085312
	goto H
bB:
	cZ = 9221120237041090560
	goto bC
Z:
	kD = 0
	ge = Fn3694(m, kD, 4)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ge + kE
	c0 = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(v, float64(0))
	if uint64(c0) < 4294967296 {
		goto cY
	}
	gf = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = gf
	gg = ge
	goto cX
cY:
	gf = 1
	goto cZ
bD:
	c1 = -2243003720663040
	goto bE
bF:
	k3 = Fn3716(m, gj, 72)
	a = m.M
	D = k3
	goto bG
c0:
	Fn3714(m, 42, 81080)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Fn3714(m, 42, 81080)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn3714(m, 42, 81080)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn3714(m, 42, 81080)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	Fn3714(m, 42, 81080)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	Fn3714(m, 42, 81080)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn3714(m, 42, 81080)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn3714(m, 42, 81080)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn3714(m, 42, 81080)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn3714(m, 42, 81080)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn3714(m, 42, 81080)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	lR = 0
	iz = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iz
	lS = 8
	iA = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iA
	iB = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iB
	iC = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iC
	Fn1781(m, b+2784, b+704, b+688)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, _consts[122]))
	if lU == 0 {
		goto c6
	}
	ed = 4680294994244796416
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ef
	eg = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eg
	Fn1790(m, b+2784, b+672, b+656, b+640, -199021106)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iE
	lW = *(*int32)(unsafe.Add(a, _consts[122]))
	if lW == 0 {
		goto c5
	}
	eh = 4680413741500596224
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eh
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ek
	Fn1790(m, b+2784, b+624, b+608, b+592, -1368812677)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	gm = 0
	iF = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iF
	iG = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iG
	ap = *(*int32)(unsafe.Add(a, _consts[129]))
	gn = Fn3694(m, gm, 6)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = gn + lY
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = gm
	*(*int32)(unsafe.Add(a, uint32(gp))) = ap + 60
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(gn)
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if lZ == 0 {
		goto c4
	}
	el = 4680458821477335040
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = el
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = em
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = em
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iK
	Fn1790(m, b+2784, b+576, b+560, b+544, 492411378)
	a = m.M
	l0 = m.ExcPending
	if l0 != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iM
	l1 = *(*int32)(unsafe.Add(a, _consts[125]))
	if l1 != 0 {
		gG = float64(73720)
		goto c7
	}
	l2 = Fn1820(m)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	gG = base.F64_convert_i32_u(l2)
c7:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gG
	gq = 0
	gr = Fn3694(m, gq, 6)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, _consts[0]))
	gs = gr + l4
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(gs))) = ap + 61
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(gr)
	en = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = en
	eo = 4680460470744776704
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eo
	ep = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = en
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iP
	Fn1790(m, b+2784, b+528, b+512, b+496, -723495549)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	gt = 0
	iQ = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iR
	gu = Fn3694(m, gt, 6)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, _consts[0]))
	gv = gu + l6
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(gv))) = ap + 62
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(gu)
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if l7 == 0 {
		goto c3
	}
	eq = 4680462120012218368
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eq
	er = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = er
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = er
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iV
	Fn1790(m, b+2784, b+480, b+464, b+448, 280507039)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iX
	l9 = 0
	iY = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iY
	ma = 8
	iZ = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iZ
	es = 4680464319035473920
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = es
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = et
	i0 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i0
	i1 = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i1
	Fn1787(m, b+2784, b+432, b+416, 1079421440)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = i3
	mc = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if mc == 0 {
		goto c2
	}
	eu = 4680463219523846144
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eu
	ev = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ev
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ev
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i7
	Fn1790(m, b+2784, b+400, b+384, b+368, 156637649)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = i9
	gw = 0
	ja = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jb
	gx = Fn3694(m, gw, 6)
	a = m.M
	me = *(*int32)(unsafe.Add(a, _consts[0]))
	gy = gx + me
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(gy))) = ap + 63
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(gx)
	mf = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if mf == 0 {
		goto c1
	}
	ew = 4680464868791287808
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ew
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ex
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ex
	je = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jf
	Fn1790(m, b+2784, b+352, b+336, b+320, 2022770350)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jh
	ey = 4680465968302915584
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ey
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ez
	ji = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ji
	jj = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jj
	Fn1787(m, b+2784, b+304, b+288, 740530769)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eA
	aq = b + 272
	mi = m.G0
	G = mi - 16
	m.G0 = G
	eC = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if 1 < uint64(eC+-1) {
		goto c8
	}
	gH = *(*float64)(unsafe.Add(a, uint32(aq)))
	gI = float64(0)
	aS = base.F64_gt(gH, gI) | base.F64_lt(gH, gI)
aa:
	m.G0 = G + 16
	if aS == 0 {
		goto c9
	}
	mk = *(*int32)(unsafe.Add(a, _consts[122]))
	if mk == 0 {
		goto c0
	}
	eD = 4680467067814543360
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eD
	eE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eE
	eF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eF
	eG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eG
	jm = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jm
	jn = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jn
	Fn1790(m, b+2784, b+256, b+240, b+224, 1387444787)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
c9:
	m.G0 = b + 2928
	return
bR:
	lC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	x = *(*int64)(unsafe.Add(a, uint32(gl+lC+z<<3)))
	if x == 0 {
		d0 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = d0
		*(*int64)(unsafe.Add(a, uint32(e))) = d0
		goto b
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = x
		goto b
	}
	if x&4398046511104 != 0 {
		Fn3695(m, e, x)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto b
bU:
	lK = 0
	ij = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	lL = 8
	ik = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ik
	il = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = il
	im = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	Fn2009(m, b+2784, b+80, b+64)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = io
	goto bV
bT:
	if base.B2i32(d5 == 0) != 0 {
		aQ = 0
		goto I
	}
	ia = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ib
	lH = Fn3700(m, E)
	a = m.M
	aQ = lH
	goto I
bW:
	if base.B2i32(ec == 0) != 0 {
		aR = 0
		goto J
	}
	ir = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(F))) = is
	lO = Fn3700(m, F)
	a = m.M
	aR = lO
	goto J
c8:
	if base.B2i32(eC == 0) != 0 {
		aS = 0
		goto aa
	}
	jk = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(G))) = jl
	mj = Fn3700(m, G)
	a = m.M
	aS = mj
	goto aa
}
func Fn1506(m *base.Module) {
	a := m.M
	var f, g, b, h, c, d, e, i, j, k, l int32
	_, _ = f, i
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.Host.Unwind(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
	if h != 0 {
		goto b
	}
	c = -4194304
c:
	d = c + b
	*(*int32)(unsafe.Add(a, _consts[131])) = d
	e = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = d
	i = Fn3660(m, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn1606(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = l
	m.G0 = b + 16
	return
b:
	c = -16777216
	goto c
a:
	return
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, k, bw, eT, eU, bx, eV, eW, by, eX, eY, eZ, e0, e1, e2, ay int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, bz, bA, fk, fl, fm, fn, bB, fo, fp, fq, fr, fs, ft, az, fu int64
	var bC, fv, fw, bD, bE, bF, fx, fy, bG, fz, fA, aA, fB, fC, fD, bH int64
	var e, bI, fE, fF, fG, fH, bJ, bK, fI, fJ, bL, fK, fL, bM, fM, fN int64
	var fO, fP, fQ, bN, fR, fS, fT, bO, fU, fV, fW, fX, fY, fZ, f0, aB int64
	var f1, f2, z, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, bP, bQ, bR, bS, gh, gi, gj, gk, bT, bU, gl, gm, bV, gn, gp int64
	var bW, gq, gr, gs, gt, gu, bX, gv, gw, aC, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, aD, gJ, aE, gK, gL, bY, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, bZ, gV, gW, gX, gY, gZ, g0, g1, g2, b0, g3 int64
	var g4, b1, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, aF, hf, hg, hh int64
	var hi int64
	var hj, b, f, n, d, i, U, aG, aH, p, b2, b3, b4, b5, V, b6 int32
	var hk, hl, b7, b8, A, aI, hm, b9, hn, ca, aJ, aK, W, cb, cc, cd int32
	var X, aL, Y, ho, ce, B, cf, cg, hp, ch, ci, hq, cj, aM, hr, hs int32
	var ck, aN, cl, cm, C, cn, ht, hu, aO, aP, aQ, hv, co, hw, q, hx int32
	var cp, cq, hy, hz, hA, Z, aR, hB, hC, cr, cs, ct, cu, cv, aa, hD int32
	var aS, aT, hE, cw, cx, hF, ab, cy, hG, cz, cA, hH, cB, aU, D, hI int32
	var cC, aV, cD, hJ, cE, E, hK, cF, hL, cG, cH, cI, hM, cJ, cK, hN int32
	var cL, cM, hO, hP, hQ, cN, hR, hS, aW, hT, hU, hV, aX, hW, hX, cO int32
	var hY, hZ, h0, h1, h2, cP, h3, h4, h5, cQ, cR, cS, h6, cT, cU, aY int32
	var h7, h8, h9, ia, ib, ic, id, cV, c, r, ac, ie, aZ, F, cW, cX int32
	var cY, cZ, ad, c0, ig, ih, c1, c2, G, a0, ii, c3, ij, c4, c5, ik int32
	var c6, ae, il, a1, a2, af, c7, c8, im, ag, a3, ah, in, c9, H, da int32
	var db, io, dc, dd, ip, de, a4, iq, ir, df, a5, dg, dh, I, di, is int32
	var it, a6, a7, a8, iu, dj, iv, s, iw, dk, ix, iy, iz, ai, a9, iA int32
	var iB, dl, dm, dn, do, dp, aj, iC, ba, bb, iD, dq, dr, iE, ak, ds int32
	var iF, dt, du, iG, dv, dw, bc, dx, iH, iI, iJ, dy, iK, dz, iL, iM int32
	var iN, dA, iO, iP, dB, iQ, iR, t, dC, dD, bd, u, al, iS, be, J int32
	var dE, am, dF, iT, iU, dG, dH, K, bf, iV, dI, iW, dJ, dK, iX, dL int32
	var an, iY, bg, bh, ao, dM, dN, iZ, ap, bi, aq, i0, dO, L, dP, dQ int32
	var i1, dR, dS, i2, dT, bj, i3, i4, dU, bk, dV, dW, N, dX, i5, i6 int32
	var bl, bm, bn, i7, dY, i8, v, i9, dZ, ja, d0, jb, ar, bo, jc, jd int32
	var d1, d2, d3, d4, d5, as, je, bp, bq, jf, d6, d7, jg, d8, at, jh int32
	var d9, ea, ji, eb, ec, br, ed, jj, jk, jl, ee, jm, ef, jn, jo, eg int32
	var eh, au, jp, ei, av, ej, ek, jq, el, O, em, jr, en, eo, js, jt int32
	var ju, jv, bs, jw, ep, P, eq, aw, er, es, jx, et, eu, jy, ev, ew int32
	var jz, ex, jA, jB, jC, jD, jE, jF, jG, Q, j, ey, ez, jH, eA, eB int32
	var eC, jI, eD, eE, jJ, eF, eG, jK, jL, jM, eH, jN, jO, bt, jP, jQ int32
	var jR, bu, jS, jT, eI, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, l, o, w, j2, eJ, j3, g, eK, j4, eL, h, j5, R, x, j6 float64
	var j7, j8, eM, eN, j9, eO, bv, ka, S, y, kb, eP, kc, kd, eQ, eR float64
	var ke, ax, kf, eS float64
	T = 0
	hj = m.G0
	b = hj - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = T
	j1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(j1)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 7 {
		goto d
	}
	if f == 0 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = d + f
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if U != 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = aG * 20
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = aH + p
	if base.I32_wrap_i64(k) != 5 {
		goto ac
	}
	if aH < 1 {
		goto i
	}
	b3 = base.I32_trunc_sat_f64_u(l)
	b4 = 2147483647
	if uint32(b3) < uint32(b4) {
		goto ad
	}
	b5 = b4
ae:
	V = p
af:
	b6 = d + V
	hk = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if hk != b5 {
		goto ag
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	if hl&255 == 5 {
		q = V
		goto k
	}
ag:
	b7 = V + 20
	if b7 < b2 {
		V = b7
		goto af
	}
d:
	if n != 33 {
		goto ah
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	Fn1780(m, b+1104, b+48, b+32, b+16, b)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_eq(j3, float64(0)) != 0 {
		goto ai
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
f:
	m.G0 = b + 1120
	return
q:
	Fn3714(m, 42, 4264)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn3714(m, 42, 4424)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn3714(m, 42, 4384)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn3714(m, 42, 4344)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cV = base.I32_trunc_sat_f64_u(eL)
	if cV == 0 {
		goto am
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = c + cV
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if ac != 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eL
	ie = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = ie * 20
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cW = aZ + F
	if base.I32_wrap_i64(e) != 5 {
		goto ao
	}
	if aZ < 1 {
		goto c
	}
	cX = base.I32_trunc_sat_f64_u(h)
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto ap
	}
	cZ = cY
aq:
	ad = F
ar:
	c0 = c + ad
	ig = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	if ig != cZ {
		goto as
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c0+18))))
	if ih&255 == 5 {
		s = ad
		goto l
	}
as:
	c1 = ad + 20
	if c1 < cW {
		ad = c1
		goto ar
	}
c:
	if n != 7 {
		goto at
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bM
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fM
	dx = base.I32_wrap_i64(bM)
	if dx == 7 {
		goto u
	}
	if dx != 33 {
		goto au
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fO
	Fn1779(m, b+1088, b+512)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
v:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fT
av:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = z
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f3
	if z == 0 {
		goto j
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if z != 7 {
		goto aw
	}
	if base.I32_trunc_sat_f64_u(eN) == 0 {
		goto j
	}
aw:
	dB = base.I32_wrap_i64(z)
	if dB == 7 {
		bP = z
		eO = eN
		goto w
	}
	if dB != 33 {
		goto ax
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gb
	Fn1780(m, b+1104, b+480, b+464, b+448, b+432)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gd
	goto f
x:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fA
	Fn1777(m, b+1104, b+768)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fB
	if base.I32_wrap_i64(aA) == 7 {
		bH = aA
		goto t
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto f
y:
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(j4) != 0 {
		goto q
	}
	goto x
o:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bG
	goto y
ai:
	Fn3714(m, 42, 64592)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if base.I32_wrap_i64(bB) == 7 {
		bH = bB
		goto t
	}
	if 11 < uint32(n+-80) {
		goto ay
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ft
	Fn1774(m, l0, b+752, b+736, b+720)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto f
m:
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e2
	hI = *(*int32)(unsafe.Add(a, _consts[133]))
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cC = d + base.I32_trunc_sat_f64_u(j2)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+6)))
	if aV != 0 {
		goto az
	}
	cD = cC + 12
aA:
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if aV != 0 {
		goto aB
	}
	cE = 20
aC:
	E = D + -1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(d+hJ+cE*E+16))))
	if hK&9 != 8 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if hL != 0 {
		goto aD
	}
	cG = d + cF + E*20
	*(*uint8)(unsafe.Add(a, uint32(cG)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(cG)+8)) = eJ
aE:
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto h
	}
	hM = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[134]))
	if cJ == hM {
		goto h
	}
	cK = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cJ) {
		goto aF
	}
	hN = *(*int32)(unsafe.Add(a, _consts[135]))
	cL = int32(uint32(f) >> 5)
	cM = hN + cL&134217472 + cL&224
	e3 = *(*int64)(unsafe.Add(a, uint32(cM)))
	e4 = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if e3&(int64(1)<<(uint(base.I64_extend_i32_u(cK))%64))&(e4^-1) == 0 {
		goto aG
	}
aF:
	hO = *(*int32)(unsafe.Add(a, _consts[136]))
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(f)>>9)))) = uint8(hP)
aG:
	hQ = *(*int32)(unsafe.Add(a, _consts[59]))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+cK))))
	if cN == 7 {
		goto h
	}
	if cN == 246 {
		goto h
	}
	hR = 7
	hS = *(*int32)(unsafe.Add(a, _consts[137]))
	aW = int32(uint32(f) >> 13)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS+aW))))
	switch hT + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
h:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e6
	goto f
i:
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e0
	goto e
z:
	if base.F64_lt(w, float64(0)) != 0 {
		goto aJ
	}
	cB = 2147483647
aK:
	if base.F64_ne(w, w) != 0 {
		goto aL
	}
	aU = cB
aM:
	if aU != 0 {
		D = aU
		goto m
	}
	goto d
ab:
	if base.I32_wrap_i64(k) != 5 {
		goto aN
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cq == 0 {
		goto i
	}
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[133]))
	hA = *(*int32)(unsafe.Add(a, uint32(d+hz+U*24)+8))
	Z = hA + d + 17
	aR = hy
aO:
	hB = *(*int32)(unsafe.Add(a, uint32(Z+-5)))
	if hB != base.I32_trunc_sat_f64_u(l) {
		goto aP
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hC&255 == 5 {
		goto aQ
	}
aP:
	cr = aR + 1
	if cq != cr {
		Z = Z + 12
		aR = cr
		goto aO
	}
	goto d
k:
	if q == 0 {
		goto d
	}
	hx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = base.F64_add(base.F64_div(base.F64_convert_i32_s(q-hx), float64(20)), float64(1))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cp = base.I32_trunc_sat_f64_s(w)
	if cp != 0 {
		D = cp
		goto m
	}
	goto d
ac:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b8&8 != 0 {
		goto aR
	}
	if aH < 1 {
		goto i
	}
	A = p
aS:
	aI = d + A
	hm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if hm != l4 {
		goto aT
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if b9 == base.I32_trunc_sat_f64_u(l) {
		q = A
		goto k
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(aI+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(b9)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bw
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eU
	hn = Fn3807(m, b+912, b+896)
	a = m.M
	if hn != 0 {
		q = A
		goto k
	}
aT:
	ca = A + 20
	if ca < b2 {
		A = ca
		goto aS
	}
	goto d
ad:
	b5 = b3
	goto ae
aR:
	if b8&32 == 0 {
		goto aU
	}
	aJ = d + p
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+19)))
	W = aK & 31
	cb = int32(1) << (uint(aK) % 32)
	if cb < 16 {
		X = 0
		goto A
	}
	if 15 < uint32(W) {
		goto aV
	}
	o = base.F64_convert_i32_u(int32(5) << (uint(W) % 32))
aW:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto B
	}
	X = base.I32_trunc_sat_f64_s(o)
A:
	aL = int32(int64(aJ) + int64(int32(20)<<(uint(aK)%32)))
	if X == 0 {
		goto aX
	}
	base.MemoryFill(m, aL, int32(0), X)
aX:
	if aG < 1 {
		goto aY
	}
	Y = 0
aZ:
	ho = *(*int32)(unsafe.Add(a, uint32(aJ+Y*20)))
	ce = ho
a0:
	B = ce & int32(int64(int32(2)<<(uint(W)%32))+int64(int32(-1)))
	if cb < 32769 {
		goto a1
	}
	cf = 2
	cg = aL + int32(uint32(B)>>(uint(cf)%32))*20 + B<<(uint(cf)%32)&12
	hp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hp != 0 {
		goto C
	}
	ch = Y + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	aM = ch
a2:
	if aM != aG {
		Y = aM
		goto aZ
	}
aY:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	hs = hr & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(hs)
aU:
	ck = d + p
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+19)))
	cl = int32(int64(ck) + int64(int32(20)<<(uint(aN)%32)))
	cm = l4
a3:
	C = cm & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aN)%32) < 32769 {
		goto a4
	}
	cn = 2
	ht = *(*int32)(unsafe.Add(a, uint32(cl+int32(uint32(C)>>(uint(cn)%32))*20+C<<(uint(cn)%32)&12)))
	aO = ht
a5:
	if aO == 0 {
		goto d
	}
	aP = p + -20 + aO*20
	aQ = d + aP
	hv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hv != l4 {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if co == base.I32_trunc_sat_f64_u(l) {
		q = aP
		goto k
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(co)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eW
	hw = Fn3807(m, b+944, b+928)
	a = m.M
	if hw != 0 {
		q = aP
		goto k
	}
a6:
	cm = C + 1
	goto a3
B:
	if base.F64_lt(o, float64(0)) != 0 {
		goto a7
	}
	cc = 2147483647
a8:
	if base.F64_ne(o, o) != 0 {
		goto a9
	}
	cd = cc
ba:
	X = cd
	goto A
aV:
	o = base.F64_convert_i32_s(int32(10) << (uint(W) % 32))
	goto aW
a7:
	cc = -2147483648
	goto a8
a9:
	cd = 0
	goto ba
bb:
	cj = Y + 1
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(cj)
	aM = cj
	goto a2
C:
	ce = B + 1
	goto a0
a1:
	ci = aL + B>>3*20 + B<<1&14
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if hq == 0 {
		goto bb
	}
	goto C
a4:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(cl+C>>3*20+C<<1&14))))
	aO = hu
	goto a5
aQ:
	D = aR + 1
	goto m
aN:
	if U == 1 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, _consts[133]))
	ct = U * 24
	cu = cs + ct
	cv = d + cu
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(cv)+6)))
	if 11 < uint32(aa) {
		goto bc
	}
	if aa == 0 {
		goto i
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	aS = d + hD + 8
	aT = 0
bd:
	hE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if hE == l4 {
		goto be
	}
	cw = aT + 1
	if aa != cw {
		aS = aS + 12
		aT = cw
		goto bd
	}
	goto d
D:
	hG = *(*int32)(unsafe.Add(a, uint32(d+cy+ct)+8))
	cz = d + hG + ab*12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == base.I32_trunc_sat_f64_u(l) {
		D = ab
		goto m
	}
	by = int64(*(*uint8)(unsafe.Add(a, uint32(cz+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = by
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eY
	hH = Fn3807(m, b+976, b+960)
	a = m.M
	if hH != 0 {
		D = ab
		goto m
	}
	goto d
be:
	ab = aT + 1
	cy = cs
	goto D
bc:
	cx = Fn2060(m, cu, aa, l4)
	a = m.M
	if cx == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, _consts[133]))
	ab = cx
	cy = hF
	goto D
aJ:
	cB = -2147483648
	goto aK
aL:
	aU = 0
	goto aM
az:
	cD = d + hI + aV*24 + 8
	goto aA
aB:
	cE = 12
	goto aC
aD:
	cH = d + cF
	cI = E << 3
	*(*float64)(unsafe.Add(a, uint32(cH+cI+E&-8+8))) = eJ
	*(*uint8)(unsafe.Add(a, uint32(cH+E+cI&-64))) = uint8(ay)
	goto aE
E:
	h0 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(f)>>4)))) = uint8(hR)
	goto h
aI:
	if f&8191 != 0 {
		goto h
	}
	goto E
aH:
	hU = 0
	hV = *(*int32)(unsafe.Add(a, _consts[138]))
	aX = hV + aW*12
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	if hW&8 == hU {
		cO = aW
		goto bf
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	cO = hX
bf:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	hZ = base.I32_rem_u_s(f-cO<<13, hY)
	if hZ == 0 {
		goto E
	}
	goto h
ah:
	fh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fi
	if n != 9 {
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = h2 + f
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+20)))
	if h3 != 0 {
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fj&4294967167 != 67 {
		goto e
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bz
	bA = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bA
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	h4 = Fn3807(m, b+880, b+864)
	a = m.M
	if h4 == 0 {
		goto e
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h5 != 1 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(g, base.F64_trunc(g)) != 0 {
		goto e
	}
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(g, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto bg
	}
	if base.F64_lt(base.F64_div(float64(1), g), float64(0)) != 0 {
		goto e
	}
bg:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto F
	}
	cS = base.I32_trunc_sat_f64_s(g)
bh:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = cS
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	goto f
a:
	return
F:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bi
	}
	cQ = 2147483647
bj:
	if base.F64_ne(g, g) != 0 {
		goto bk
	}
	cR = cQ
bl:
	cS = cR
	goto bh
bi:
	cQ = -2147483648
	goto bj
bk:
	cR = 0
	goto bl
ay:
	if n != 36 {
		goto x
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+f)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fu
	aY = Fn1686(m, b+848)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if aY == -1 {
		goto bm
	}
	if !(aY < cU) {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(aY)
	bE = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fy
	Fn1689(m, b+992, b+832, b+816)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if ib != 0 {
		goto q
	}
	goto y
bm:
	if base.I32_wrap_i64(az) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eK
	h8 = *(*int32)(unsafe.Add(a, uint32(cT+base.I32_trunc_sat_f64_u(eK))))
	if h8 != 6 {
		goto o
	}
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bC
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fw
	bD = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	h9 = Fn3807(m, b+800, b+784)
	a = m.M
	if h9 == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(cU)
	goto q
G:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = he
	kf = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	j = base.I32_trunc_sat_f64_u(kf)
	ey = c + j
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(l3)))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ey)+6)))
	if jH != 0 {
		goto bn
	}
	eA = c + ez + Q*20
	*(*uint8)(unsafe.Add(a, uint32(eA)+17)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(eA)+8)) = eS
bo:
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto g
	}
	if j == 0 {
		goto g
	}
	jI = 0
	eD = *(*int32)(unsafe.Add(a, _consts[134]))
	if eD == jI {
		goto g
	}
	eE = int32(uint32(j) >> 4)
	if uint32(j) < uint32(eD) {
		goto bp
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[135]))
	eF = int32(uint32(j) >> 5)
	eG = jJ + eF&134217472 + eF&224
	hf = *(*int64)(unsafe.Add(a, uint32(eG)))
	hg = *(*int64)(unsafe.Add(a, uint32(eG)+16))
	if hf&(int64(1)<<(uint(base.I64_extend_i32_u(eE))%64))&(hg^-1) == 0 {
		goto bq
	}
bp:
	jK = *(*int32)(unsafe.Add(a, _consts[136]))
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(jK+int32(uint32(j)>>9)))) = uint8(jL)
bq:
	jM = *(*int32)(unsafe.Add(a, _consts[59]))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(jM+eE))))
	if eH == 7 {
		goto g
	}
	if eH == 246 {
		goto g
	}
	jN = 7
	jO = *(*int32)(unsafe.Add(a, _consts[137]))
	bt = int32(uint32(j) >> 13)
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+bt))))
	switch jP + -1 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
g:
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hi
	goto f
j:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g2
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b0
	ex = base.I32_wrap_i64(b0)
	if ex == 7 {
		goto H
	}
	if ex != 33 {
		goto bt
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g4
	Fn1827(m, b+1104, b+128)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(b1+-1) {
		goto bu
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	eR = float64(0)
	ax = base.F64_convert_i32_u(base.F64_gt(eQ, eR) | base.F64_lt(eQ, eR) ^ 1)
r:
	if base.F64_ne(ax, float64(0)) != 0 {
		goto aj
	}
bv:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	jF = Fn1542(m, b+80, b+64, l4, 14)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	Q = jF
	goto G
I:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gU
	kd = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	eq = c + base.I32_trunc_sat_f64_u(kd)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(eq)+6)))
	er = eq + 12
	if aw != 0 {
		goto bw
	}
	es = er
bx:
	jx = *(*int32)(unsafe.Add(a, uint32(es)))
	if aw != 0 {
		goto by
	}
	et = 20
bz:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c+jx+et*P+16))))
	if eu&1 == 0 {
		goto bA
	}
	jy = *(*int32)(unsafe.Add(a, uint32(er)))
	if aw != 0 {
		goto bB
	}
	ev = P*20 + 8
bC:
	ew = *(*int32)(unsafe.Add(a, uint32(c+ev+jy)+4))
	if ew == 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ew)
	bZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gZ
	Fn2474(m, b+1104, b+288, b+272, b+256)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g1
	goto f
s:
	jw = *(*int32)(unsafe.Add(a, _consts[133]))
	ep = jw
	P = bs + -1
	goto I
bD:
	Fn3714(m, 42, 4264)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn3714(m, 42, 4344)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn3714(m, 42, 4312)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gL
	jp = *(*int32)(unsafe.Add(a, _consts[133]))
	kc = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ei = c + base.I32_trunc_sat_f64_u(kc)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+6)))
	ej = ei + 12
	if av != 0 {
		goto bF
	}
	ek = ej
bG:
	jq = *(*int32)(unsafe.Add(a, uint32(ek)))
	if av != 0 {
		goto bH
	}
	el = 20
bI:
	O = au + -1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c+jq+el*O+16))))
	if em&1 == 0 {
		goto bJ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ej)))
	if av != 0 {
		goto bK
	}
	en = O*20 + 8
bL:
	eo = *(*int32)(unsafe.Add(a, uint32(c+en+jr)+4))
	if eo == 0 {
		goto bE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(eo)
	bY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gQ
	Fn2474(m, b+1104, b+592, b+576, b+560)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	goto f
bM:
	au = a9 + 1
	goto p
J:
	if bc != 0 {
		au = bc
		goto p
	}
	goto c
K:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bN
	}
	dv = 2147483647
bO:
	if base.F64_ne(x, x) != 0 {
		goto bP
	}
	dw = dv
bQ:
	bc = dw
	goto J
an:
	if base.I32_wrap_i64(e) != 5 {
		goto bR
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if dk == 0 {
		goto c
	}
	ix = 0
	iy = *(*int32)(unsafe.Add(a, _consts[133]))
	iz = *(*int32)(unsafe.Add(a, uint32(c+iy+ac*24)+8))
	ai = iz + c + 17
	a9 = ix
bS:
	iA = *(*int32)(unsafe.Add(a, uint32(ai+-5)))
	if iA != base.I32_trunc_sat_f64_u(h) {
		goto bT
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if iB&255 == 5 {
		goto bM
	}
bT:
	dl = a9 + 1
	if dk != dl {
		ai = ai + 12
		a9 = dl
		goto bS
	}
	goto c
l:
	if s == 0 {
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-iw), float64(20)), float64(1))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto K
	}
	bc = base.I32_trunc_sat_f64_s(x)
	goto J
ao:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c2&8 != 0 {
		goto bU
	}
	if aZ < 1 {
		goto c
	}
	G = F
bV:
	a0 = c + G
	ii = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ii != l4 {
		goto bW
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if c3 == base.I32_trunc_sat_f64_u(h) {
		s = G
		goto l
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(a0+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(c3)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bI
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fF
	ij = Fn3807(m, b+624, b+608)
	a = m.M
	if ij != 0 {
		s = G
		goto l
	}
bW:
	c4 = G + 20
	if c4 < cW {
		G = c4
		goto bV
	}
	goto c
ap:
	cZ = cX
	goto aq
bU:
	if c2&32 == 0 {
		goto bX
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fH
	c5 = b + 1104
	ik = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	j5 = *(*float64)(unsafe.Add(a, uint32(b+672)))
	ae = c6 + base.I32_trunc_sat_f64_u(j5)
	il = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	a1 = c6 + il
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+19)))
	af = a2 & 31
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c8 = int32(1) << (uint(a2) % 32)
	if c8 < 16 {
		ag = ik
		goto L
	}
	if 15 < uint32(af) {
		goto bY
	}
	R = base.F64_convert_i32_u(int32(5) << (uint(af) % 32))
bZ:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto M
	}
	ag = base.I32_trunc_sat_f64_s(R)
L:
	a3 = int32(int64(a1) + int64(int32(20)<<(uint(a2)%32)))
	if ag == 0 {
		goto b0
	}
	base.MemoryFill(m, a3, int32(0), ag)
b0:
	if c7 < 1 {
		goto b1
	}
	ah = 0
b2:
	in = *(*int32)(unsafe.Add(a, uint32(a1+ah*20)))
	c9 = in
b3:
	H = c9 & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if c8 < 32769 {
		goto b4
	}
	da = 2
	db = a3 + int32(uint32(H)>>(uint(da)%32))*20 + H<<(uint(da)%32)&12
	io = *(*int32)(unsafe.Add(a, uint32(db)))
	if io != 0 {
		goto N
	}
	dc = ah + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	a4 = dc
b5:
	if a4 != c7 {
		ah = a4
		goto b2
	}
b1:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(c5))) = bJ
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = bJ
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	ir = iq & 223
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(ir)
bX:
	df = c + F
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(df)+19)))
	dg = int32(int64(df) + int64(int32(20)<<(uint(a5)%32)))
	dh = l4
b6:
	I = dh & int32(int64(int32(2)<<(uint(a5)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a5)%32) < 32769 {
		goto b7
	}
	di = 2
	is = *(*int32)(unsafe.Add(a, uint32(dg+int32(uint32(I)>>(uint(di)%32))*20+I<<(uint(di)%32)&12)))
	a6 = is
b8:
	if a6 == 0 {
		goto c
	}
	a7 = F + -20 + a6*20
	a8 = c + a7
	iu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if iu != l4 {
		goto b9
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if dj == base.I32_trunc_sat_f64_u(h) {
		s = a7
		goto l
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dj)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bK
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fJ
	iv = Fn3807(m, b+656, b+640)
	a = m.M
	if iv != 0 {
		s = a7
		goto l
	}
b9:
	dh = I + 1
	goto b6
M:
	im = Fn3703(m, R)
	a = m.M
	ag = im
	goto L
bY:
	R = base.F64_convert_i32_s(int32(10) << (uint(af) % 32))
	goto bZ
ca:
	de = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(dd))) = uint16(de)
	a4 = de
	goto b5
N:
	c9 = H + 1
	goto b3
b4:
	dd = a3 + H>>3*20 + H<<1&14
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	if ip == 0 {
		goto ca
	}
	goto N
b7:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(dg+I>>3*20+I<<1&14))))
	a6 = it
	goto b8
bR:
	if ac == 1 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, _consts[133]))
	dn = ac * 24
	do = dm + dn
	dp = c + do
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(dp)+6)))
	if 11 < uint32(aj) {
		goto cb
	}
	if aj == 0 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	ba = c + iC + 8
	bb = 0
cc:
	iD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if iD == l4 {
		goto cd
	}
	dq = bb + 1
	if aj != dq {
		ba = ba + 12
		bb = dq
		goto cc
	}
	goto c
O:
	iF = *(*int32)(unsafe.Add(a, uint32(c+ds+dn)+8))
	dt = c + iF + ak*12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du == base.I32_trunc_sat_f64_u(h) {
		au = ak
		goto p
	}
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(dt+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(du)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bL
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fL
	iG = Fn3807(m, b+704, b+688)
	a = m.M
	if iG == 0 {
		goto c
	}
	au = ak
	goto p
cd:
	ak = bb + 1
	ds = dm
	goto O
cb:
	dr = Fn2060(m, do, aj, l4)
	a = m.M
	if dr == 0 {
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, _consts[133]))
	ak = dr
	ds = iE
	goto O
bN:
	dv = -2147483648
	goto bO
bP:
	dw = 0
	goto bQ
at:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bO
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fU
	dz = base.I32_wrap_i64(bO)
	if dz == 7 {
		goto P
	}
	if dz != 33 {
		goto ce
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fW
	Fn1779(m, b+1088, b+544)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aB = fX
	eM = j7
cf:
	if base.I32_wrap_i64(aB) == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eM
cg:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f2
	goto av
u:
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dy = c + base.I32_trunc_sat_f64_u(j6)
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(dy)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fR
	iK = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(iK)
	goto v
au:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fQ
	Fn1777(m, b+1104, b+496)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if iJ == 7 {
		goto u
	}
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bN
	goto v
Q:
	Fn1890(m, b+1104, n)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto cg
P:
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dA = c + base.I32_trunc_sat_f64_u(j8)
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(dA)+5)))
	iO = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	aB = f0
	eM = base.F64_convert_i32_s(iO)
	goto cf
ce:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fZ
	Fn1777(m, b+1104, b+528)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if iN != 7 {
		goto Q
	}
	goto P
w:
	t = base.I32_trunc_sat_f64_u(h)
	dC = 2147483647
	if uint32(t) < uint32(dC) {
		goto ch
	}
	dD = dC
ci:
	bQ = e & 4294967295
	bR = bP
	bv = eO
cj:
	bd = base.I32_trunc_sat_f64_u(bv)
	if bd == 0 {
		goto b
	}
	u = c + bd
	al = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if al != 0 {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bv
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	be = iS * 20
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dE = be + J
	if bQ != 5 {
		goto cl
	}
	if be < 1 {
		goto b
	}
	am = J
cm:
	dF = c + am
	iT = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	if iT != dD {
		goto cn
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dF+18))))
	if iU&255 == 5 {
		v = am
		goto n
	}
cn:
	dG = am + 20
	if dG < dE {
		am = dG
		goto cm
	}
b:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bW
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gq
	ed = base.I32_wrap_i64(bW)
	if ed == 7 {
		goto R
	}
	if ed != 33 {
		goto co
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gs
	Fn1779(m, b+1088, b+240)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
S:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gw
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	ef = base.I32_wrap_i64(aC)
	if ef == 7 {
		aE = aC
		goto T
	}
	if ef != 33 {
		goto cp
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	Fn1780(m, b+1104, b+208, b+192, b+176, b+160)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gG
	goto f
ax:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gf
	Fn1777(m, b+1008, b+416)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bP = gg
	eO = j9
	goto w
ch:
	dD = t
	goto ci
U:
	if br != 0 {
		bs = br
		goto s
	}
	goto b
V:
	if base.F64_lt(y, float64(0)) != 0 {
		goto cq
	}
	eb = 2147483647
cr:
	if base.F64_ne(y, y) != 0 {
		goto cs
	}
	ec = eb
ct:
	br = ec
	goto U
ck:
	if bQ != 5 {
		goto cu
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if dZ == 0 {
		goto b
	}
	ja = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[133]))
	jb = *(*int32)(unsafe.Add(a, uint32(c+d0+al*24)+8))
	ar = c + 17 + jb
	bo = ja
cv:
	jc = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if jc != t {
		goto cw
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if jd&255 == 5 {
		ep = d0
		P = bo
		goto I
	}
cw:
	d1 = bo + 1
	if dZ != d1 {
		ar = ar + 12
		bo = d1
		goto cv
	}
	goto b
n:
	if v == 0 {
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(v-i9), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto V
	}
	br = base.I32_trunc_sat_f64_s(y)
	goto U
cl:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dH&8 != 0 {
		goto cx
	}
	if be < 1 {
		goto b
	}
	K = J
cy:
	bf = c + K
	iV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if iV != l4 {
		goto cz
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if dI == t {
		v = K
		goto n
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(bf+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dI)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gi
	iW = Fn3807(m, b+320, b+304)
	a = m.M
	if iW != 0 {
		v = K
		goto n
	}
cz:
	dJ = K + 20
	if dJ < dE {
		K = dJ
		goto cy
	}
	goto b
cx:
	if dH&32 == 0 {
		goto cA
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gk
	dK = b + 1104
	iX = 0
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	ka = *(*float64)(unsafe.Add(a, uint32(b+368)))
	an = dL + base.I32_trunc_sat_f64_u(ka)
	iY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bg = dL + iY
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+19)))
	ao = bh & 31
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	dN = int32(1) << (uint(bh) % 32)
	if dN < 16 {
		ap = iX
		goto W
	}
	if 15 < uint32(ao) {
		goto cB
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
cC:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto X
	}
	ap = base.I32_trunc_sat_f64_s(S)
W:
	bi = int32(int64(bg) + int64(int32(20)<<(uint(bh)%32)))
	if ap == 0 {
		goto cD
	}
	base.MemoryFill(m, bi, int32(0), ap)
cD:
	if dM < 1 {
		goto cE
	}
	aq = 0
cF:
	i0 = *(*int32)(unsafe.Add(a, uint32(bg+aq*20)))
	dO = i0
cG:
	L = dO & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if dN < 32769 {
		goto cH
	}
	dP = 2
	dQ = bi + int32(uint32(L)>>(uint(dP)%32))*20 + L<<(uint(dP)%32)&12
	i1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if i1 != 0 {
		goto Y
	}
	dR = aq + 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	bj = dR
cI:
	if bj != dM {
		aq = bj
		goto cF
	}
cE:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(dK))) = bT
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = bT
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	i4 = i3 & 223
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(i4)
cA:
	dU = c + J
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+19)))
	dV = int32(int64(dU) + int64(int32(20)<<(uint(bk)%32)))
	dW = l4
cJ:
	N = dW & int32(int64(int32(2)<<(uint(bk)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bk)%32) < 32769 {
		goto cK
	}
	dX = 2
	i5 = *(*int32)(unsafe.Add(a, uint32(dV+int32(uint32(N)>>(uint(dX)%32))*20+N<<(uint(dX)%32)&12)))
	bl = i5
cL:
	if bl == 0 {
		goto b
	}
	bm = J + -20 + bl*20
	bn = c + bm
	i7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if i7 != l4 {
		goto cM
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if dY == t {
		v = bm
		goto n
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dY)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gm
	i8 = Fn3807(m, b+352, b+336)
	a = m.M
	if i8 != 0 {
		v = bm
		goto n
	}
cM:
	dW = N + 1
	goto cJ
X:
	iZ = Fn3703(m, S)
	a = m.M
	ap = iZ
	goto W
cB:
	S = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto cC
cN:
	dT = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(dS))) = uint16(dT)
	bj = dT
	goto cI
Y:
	dO = L + 1
	goto cG
cH:
	dS = bi + L>>3*20 + L<<1&14
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if i2 == 0 {
		goto cN
	}
	goto Y
cK:
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(dV+N>>3*20+N<<1&14))))
	bl = i6
	goto cL
cu:
	if al == 1 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[133]))
	d3 = al * 24
	d4 = d2 + d3
	d5 = c + d4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+6)))
	if 11 < uint32(as) {
		goto cO
	}
	if as == 0 {
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	bp = c + je + 8
	bq = 0
cP:
	jf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if jf == l4 {
		goto cQ
	}
	d6 = bq + 1
	if as != d6 {
		bp = bp + 12
		bq = d6
		goto cP
	}
	goto b
Z:
	jh = *(*int32)(unsafe.Add(a, uint32(c+d8+d3)+8))
	d9 = c + jh + at*12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea == t {
		bs = at
		goto s
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(d9+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(ea)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bV
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gp
	ji = Fn3807(m, b+400, b+384)
	a = m.M
	if ji == 0 {
		goto b
	}
	bs = at
	goto s
cQ:
	d8 = d2
	at = bq + 1
	goto Z
cO:
	d7 = Fn2060(m, d4, as, l4)
	a = m.M
	if d7 == 0 {
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, _consts[133]))
	d8 = jg
	at = d7
	goto Z
cq:
	eb = -2147483648
	goto cr
cs:
	ec = 0
	goto ct
R:
	kb = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ee = c + base.I32_trunc_sat_f64_u(kb)
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(ee)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gv
	jm = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(jm)
	goto S
co:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gu
	Fn1777(m, b+1104, b+224)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if jl == 7 {
		goto R
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bX
	goto S
T:
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	eg = base.I32_trunc_sat_f64_u(eP)
	if eg == bd {
		goto j
	}
	eh = 0
	if base.B2i32(aE == 7)&base.B2i32(eg == eh) == eh {
		bR = aE
		bv = eP
		goto cj
	}
	goto j
cp:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gI
	Fn1777(m, b+1104, b+144)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aD
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gJ
	if aD == 0 {
		goto j
	}
	aE = aD
	goto T
bJ:
	if em&8 == 0 {
		goto bD
	}
	Q = O
	goto G
bF:
	ek = c + jp + av*24 + 8
	goto bG
bH:
	el = 12
	goto bI
bK:
	en = O<<3 + O&-8 + 8
	goto bL
bA:
	if eu&8 == 0 {
		goto ak
	}
	goto j
bw:
	es = c + ep + aw*24 + 8
	goto bx
by:
	et = 12
	goto bz
bB:
	ev = P<<3 + P&-8 + 8
	goto bC
H:
	ke = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ke))+4)))
	ax = base.F64_convert_i32_u(jE & 1)
	goto r
bt:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g8
	Fn1777(m, b+1088, b+96)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if jD != 7 {
		goto bv
	}
	goto H
bu:
	if base.B2i32(b1 == 0) != 0 {
		ax = base.F64_convert_i32_u(int32(1))
		goto r
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g6
	jB = Fn3700(m, b+112)
	a = m.M
	ax = base.F64_convert_i32_u(base.B2i32(jB == 0))
	goto r
bn:
	eB = c + ez
	eC = Q << 3
	*(*float64)(unsafe.Add(a, uint32(eB+eC+Q&-8+8))) = eS
	*(*uint8)(unsafe.Add(a, uint32(eB+Q+eC&-64))) = uint8(aF)
	goto bo
aa:
	jW = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(j)>>4)))) = uint8(jN)
	goto g
bs:
	if j&8191 != 0 {
		goto g
	}
	goto aa
br:
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[138]))
	bu = jR + bt*12
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+2)))
	if jS&8 == jQ {
		eI = bt
		goto cR
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	eI = jT
cR:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	jV = base.I32_rem_u_s(j-eI<<13, jU)
	if jV == 0 {
		goto aa
	}
	goto g
	goto g
}
