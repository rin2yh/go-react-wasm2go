package p46

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p45"
	"unsafe"
)

func Fn257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, bk, b, ac, ad, g, d, h, n, x, ae, bl, bm, bn, bo, bp int32
	var l, af, bq, br, bs, y, bt, bu, bv, ag, ah, bw, bx, ai, D, E int32
	var w, aj, by, bz, ak, bA, al, bB, am, an, f, c, ao, bC, bD, ap int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, aq, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, ar, F, j, as, G, bX, z, at, bY, bZ, H, b0 int32
	var b1, I, k, au, J, b2, b3, b4, b5, b6, b7, b8, b9, ca, av, cb int32
	var cc, cd, ce, cf, cg, aw, K, L, ax, ch, o, p, ci, cj, ay, az int32
	var N, aA, aB, ck, O, cl, cm, cn, co, cp, cq int32
	var q, t, e, cr, aC, aD, cs, ct, aE, cu, cv, u, aF, P, aG, Q float64
	var aH, R, aI, S, aJ, aK, cw, r, aL, T, aM, cx, U, aN, cy, aO float64
	var aP, cz, aQ, aR, cA, aS, aT, cB, aU, A, aV, v, aW, V, aX, cC float64
	var i, W, cD, cE, aY, aZ, cF, cG, cH, cI, a0, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, a1, cS, cT, cU, cV, cW, cX, cY, cZ, c0, B, c1 int64
	var c2, c3, c4, c5, c6, X, c7, c8, Y, c9, da, db, dc, dd, de, df int64
	var dg, dh, C, di, dj, dk, dl, dm, dn, Z, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, a2, dB, dC, dD, dE, dF, dG, dH, dI int64
	var a3, dJ, dK, a4, a5, a6, dL, dM, dN, a7, dO, dP, dQ, aa, dR, dS int64
	var dT, a8, dU, dV, dW, ab, dX, dY, dZ, a9, d0, d1, d2, ba, d3, d4 int64
	var bb, d5, d6, d7, bc, bd, d8, d9, ea, eb, be, bf, ec, ed, bg, bh int64
	var ee, ef, eg, eh, ei, bi, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var bj int64
	_, _, _, _, _, _ = bv, bx, by, bI, bK, bR
	s = 0
	bk = m.G0
	b = bk - 5648
	m.G0 = b
	ac = 33030144
	ad = -1
	g = s
	d = s
	h = s
	n = s
	q = float64(0)
	x = s
	ae = s
w:
	if ad == 1 {
		f = n
		e = q
		c = x
		ao = ae
		goto j
	}
	if uint32(ac) <= uint32(b+1472) {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bl-(b+1472)) < 131073 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	Fn1438(m, b+1472)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
k:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i
	if uint32(ac) <= uint32(b+3520) {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+3520)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	Fn1438(m, b+3520)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
l:
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	l = bp + l1
	af = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+3840)) = uint8(af)
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l)+3832)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	Fn3745(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l)+3824)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(l)+3816)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	Fn3745(m, l1)
	a = m.M
	bq = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+3856)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(l)+3848)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cE
	Fn679(m, b+1232, l1, b+888)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = t
	bs = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = uint8(bs)
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[9]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	y = b + 1464
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	Fn3745(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = t
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[10]))) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cG
	Fn3828(m, b+1456, b+872, 5712, 1520216)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 0
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = ag + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ah
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cI
	bw = *(*int32)(unsafe.Add(a, _consts[13]))
	if ag < bw {
		al = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	bx = 0
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	if ai <= D {
		aj = D
		goto x
	}
	E = D
y:
	if E != 0 {
		goto z
	}
	w = 8
A:
	if w < ai {
		E = w
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = w
	aj = w
x:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[14]))
	ak = Fn1434(m, bz, aj*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = ak
	if ak != 0 {
		goto B
	}
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 5648
	return
C:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto e
o:
	goto C
a:
	cj = int32(m.ExcTag)
	es = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cj == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return
j:
	if ao != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a0
	cr = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cr
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cJ
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a0
	Fn1399(m, b+1216, l1, b+728, b+712, b+696, b+680, b+664)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(a1+-1) {
		goto G
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto p
	}
q:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = bS + -1
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT != 9 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dp
	Fn2007(m, b+1136, b+504)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dr
I:
	dw = *(*int64)(unsafe.Add(a, uint32(f)))
	if dw != 1 {
		goto J
	}
	ar = b + 1456
K:
	u = *(*float64)(unsafe.Add(a, uint32(ar)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	j = h
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
M:
	if as&32768 == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto O
	}
	aH = float64(0)
	if base.F64_gt(Q, aH)|base.F64_lt(Q, aH) != 1 {
		goto f
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	o = g
	p = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	Fn260(m, b+928, l1, b+40, b+24)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto o
m:
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	am = bB + al*164 + -164
	an = b + 908
	if an == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	f = y
	e = t
	c = l
	ao = 0
	goto j
B:
	bA = *(*int32)(unsafe.Add(a, _consts[12]))
	al = bA
	goto m
z:
	w = E << 1
	goto A
P:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = bL + -1
	c7 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c7
	c8 = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c8
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1448)))
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = e
	if Y != 7 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto R
	}
Q:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = aE
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	Fn3745(m, l1)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = da
	Fn3714(m, b+856)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto n
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(ap)
	cs = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = cs
	if uint32(ap) < 3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	Fn3745(m, l1)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cU
	ct = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = ct
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cW
	Fn3828(m, b+1360, b+632, 91560, 1530080)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c0
	Fn235(m, b+1344, l1, b+616, b+600)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c3
	Fn2480(m, b+1184, b+584, b+568, b+552, b+536)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(bH)
	X = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	Fn3745(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = bJ + -1
	goto e
G:
	if a1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cT
	bD = Fn3702(m, b+648)
	a = m.M
	if bD == 0 {
		goto q
	}
	goto p
R:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(aq)
	cu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = cu
	if uint32(aq) < 3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	Fn3745(m, l1)
	a = m.M
U:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	db = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = db
	cv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cv
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dd
	Fn3828(m, b+1392, b+840, 91560, 1530152)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dh
	Fn235(m, b+1376, l1, b+824, b+808)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	di = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = C
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dk
	Fn2480(m, b+1152, b+792, b+776, b+760, b+744)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = Z
	bQ = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	Fn3745(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dt
	Fn3828(m, b+1120, b+520, 48512, 1530224)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dv
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dy
	Fn1534(m, b+1104, b+488)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ar = b + 1104
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		F = 0
		goto V
	}
	aF = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), aF)), u)
	if base.F64_lt(P, float64(0)) != 0 {
		goto W
	}
	aG = P
X:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
V:
	j = F
	as = F
	goto M
W:
	aG = base.F64_add(P, aF)
	goto X
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.I64_extend_i32_u(H) & 255
	if 1 < uint32((H+-1)&255) {
		goto Y
	}
	aJ = float64(0)
	if base.F64_gt(S, aJ)|base.F64_lt(S, aJ) != 1 {
		goto g
	}
	J = g
r:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	o = J
	p = d
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	Fn259(m, b+912, l1, b+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto o
f:
	R = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = R
	aI = *(*float64)(unsafe.Add(a, uint32(l5)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if a2 != 1 {
		goto Z
	}
	if z != 1 {
		goto c
	}
	if base.F64_ne(aI, R) != 0 {
		goto c
	}
	goto d
O:
	if G&255 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dA
	bX = Fn3702(m, b+472)
	a = m.M
	if bX != 0 {
		goto d
	}
	goto f
Z:
	at = base.I32_wrap_i64(a2)
	if at&-129 != 67 {
		goto aa
	}
	if z&127 == 67 {
		goto ab
	}
aa:
	if at != z {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aI) == base.I32_trunc_sat_f64_u(R) {
		goto d
	}
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dE
	bY = Fn3809(m, b+456, b+440)
	a = m.M
	if bY == 0 {
		goto c
	}
	goto d
ac:
	a4 = 2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a4
	a5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l2))) = a5
	b2 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a6
	cx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cx
	dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	b3 = Fn3826(m, b+392, b+376)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a4
	U = base.F64_convert_i32_s(b3)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = U
	aN = float64(0)
	if base.F64_gt(U, aN)|base.F64_lt(U, aN) != 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a7
	cy = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cy
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	b4 = Fn3826(m, b+360, b+344)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_s(b4)
ad:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aa
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dR
	if 1 < uint64(aa+-1) {
		goto ae
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto h
	}
s:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ab
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dX
	if 1 < uint64(ab+-1) {
		goto af
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) != 1 {
		goto i
	}
t:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(ba+-1) {
		goto ag
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto u
	}
	o = k
	p = d
	goto b
g:
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a3
	aK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aK
	if a3 == 1 {
		r = aK
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dK
	Fn1534(m, b+1088, b+408)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	r = cw
ah:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	k = g
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aj:
	if au&536870912 == 0 {
		goto ac
	}
	J = k
	goto r
Y:
	if H&255 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dI
	b0 = Fn3702(m, b+424)
	a = m.M
	if b0 != 0 {
		J = g
		goto r
	}
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		I = 0
		goto ak
	}
	aL = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), aL)), r)
	if base.F64_lt(T, float64(0)) != 0 {
		goto al
	}
	aM = T
am:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
ak:
	k = I
	au = I
	goto aj
al:
	aM = base.F64_add(T, aL)
	goto am
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a8
	cz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cz
	dU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	b6 = Fn3826(m, b+312, b+296)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_s(b6)
	goto s
ae:
	if aa == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dT
	b5 = Fn3702(m, b+328)
	a = m.M
	if b5 != 0 {
		goto s
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a9
	cA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cA
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	b8 = Fn3826(m, b+264, b+248)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_s(b8)
	goto t
af:
	if ab == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dZ
	b7 = Fn3702(m, b+280)
	a = m.M
	if b7 != 0 {
		goto t
	}
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bb
	cB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d5
	Fn3828(m, b+1296, b+216, 91560, 1530296)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l5))) = d7
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d9
	av = Fn3826(m, b+200, b+184)
	a = m.M
	if av == 0 {
		goto an
	}
	if av != 0 {
		goto ao
	}
	aU = float64(1)
ap:
	A = aU
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = A
	aV = float64(0)
	if base.F64_gt(A, aV)|base.F64_lt(A, aV) != 1 {
		o = k
		p = d
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cd != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	Fn3716(m, 42, 85048)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto n
ag:
	if ba == 0 {
		o = k
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d4
	b9 = Fn3702(m, b+232)
	a = m.M
	if b9 == 0 {
		o = k
		p = d
		goto b
	}
	goto u
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eb
	Fn3828(m, b+1280, b+168, 86328, 1530368)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = be
	bf = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ed
	cc = Fn3826(m, b+152, b+136)
	a = m.M
	A = base.F64_convert_i32_s(cc)
	goto aq
ao:
	aU = float64(0)
	goto ap
ar:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bg
	bh = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn1788(m, b+1248, b+120, b+104, -1554927784)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if eg != 1 {
		goto as
	}
	aw = b + 1248
at:
	v = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	L = d
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
av:
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_s(ax | 16384)
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	Fn1570(m, b+1264, b+72, 48512, b+56, 1530440, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = en
	o = k
	p = L
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ei
	Fn1534(m, b+944, b+88)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aw = b + 944
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		K = 0
		goto aw
	}
	aW = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), aW)), v)
	if base.F64_lt(V, float64(0)) != 0 {
		goto ax
	}
	aX = V
ay:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
aw:
	L = K
	ax = K
	goto av
ax:
	aX = base.F64_add(V, aW)
	goto ay
D:
	ay = int32(es)
	m.G0 = b
	az = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	N = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = b + 908
	aB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aB == 0 {
		goto v
	}
	if aA == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if ck == aA {
		goto az
	}
	O = 0
aA:
	if O != 0 {
		cl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		cC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		cm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		cn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		co = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		cp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		ad = O
		g = co
		d = cp
		h = cn
		n = cm
		q = cC
		x = cl
		ae = az
		goto w
	}
	Fn21(m, N, az)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	O = aB
	goto aA
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var da, b, db, dc, dd, de, df, dg, dh, di, aB, aC, aD, dj, aE, aF int32
	var aG, dk, aH, aI, aJ, dl, dm, dn, aK, aL, aM, do, aN, aO, dp, dq int32
	var aP, aQ, aR, dr, e, aS, aT, ds, dt, F, du, X, dv, aU, aV, aW int32
	var aX, dw, aY, dx, dy, aZ, dz, dA, f, dB, G, dC, Y, dD, dE, dF int32
	var a0, dG, dH, dI, dJ, dK, dL, dM, c, H, a1, dN, I, dO, a2, a3 int32
	var dP, a4, a5, a6, dQ, J, C, dR, a7, K, L, a8, dS, dT, a9, ba int32
	var dU, dV, bb, dW, bc, dX, dY, dZ, bd, d0, be, bf, d1, bg, bh, d2 int32
	var d3, d4, bi, bj, d5, bk, bl, bm, d6, d7, d8, bn, bo, d9, bp, bq int32
	var br, ea, N, O, eb, Z, ec, ed, ee int32
	var d, ef, eg, bs, eh, ei, ej, ek, bt, bu, el, em, en, eo, ep, eq int64
	var er, es, et, eu, h, ev, ew, bv, ex, ey, ez, bw, bx, eA, eB, by int64
	var eC, eD, eE, eF, eG, bz, eH, eI, eJ, eK, eL, bA, bB, eM, eN, eO int64
	var eP, bC, P, bD, eQ, bE, bF, Q, bG, bH, eR, bI, eS, eT, bJ, bK int64
	var eU, eV, eW, eX, aa, eY, eZ, e0, bL, bM, R, e1, e2, e3, bN, bO int64
	var S, bP, bQ, e4, e5, e6, bR, D, e7, e8, bS, e9, p, fa, fb, fc int64
	var fd, ab, ac, bT, bU, bV, fe, ff, fg, bW, fh, fi, fj, fk, bX, fl int64
	var fm, fn, fo, ad, fp, fq, fr, bY, fs, ft, fu, fv, bZ, fw, fx, fy int64
	var fz, b0, fA, fB, b1, T, b2, fC, fD, fE, fF, fG, fH, b3, b4, fI int64
	var fJ, fK, fL, b5, b6, fM, fN, fO, fP, b7, b8, fQ, fR, fS, fT, b9 int64
	var fU, fV, fW, fX, ca, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, cb int64
	var cc, q, cd, ae, ce, r, cf, af, cg, s, ch, ag, ci, t, cj, ah float64
	var ck, u, cl, ai, cm, v, cn, aj, co, w, cp, cq, cr, cs, ga, ak float64
	var gb, gc, ct, x, cu, al, cv, cw, cx, cy, cz, E, gd, am, ge, gf float64
	var cA, y, cB, gg, gh, U, cC, cD, gi, an, g, cE, cF, gj, i, cG float64
	var ao, cH, z, cI, ap, cJ, gk, cK, cL, aq, V, gl, W, ar, cM, gm float64
	var j, cN, as, cO, gn, gp, cP, gq, gr, cQ, cR, cS, cT, cU, gs, k float64
	var cV, at, cW, gt, l, cX, au, cY, gu, cZ, gv, n, c0, av, c1, A float64
	var c2, aw, c3, c4, c5, gw, o, c6, ax, c7, B, c8, ay, c9, az, aA float64
	da = m.G0
	b = da - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(db-(b+1536)) < 131073 {
		goto j
	}
	Fn1438(m, b+1536)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
j:
	d = 0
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
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eg
	Fn3828(m, b+3600, b+1088, 203336, 1525760)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bs
	cc = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = cc
	if base.I32_wrap_i64(bs) != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(cc) == 0 {
		goto w
	}
v:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ek
	Fn2509(m, b+3600, b+1072, b+1056)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
w:
	df = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if df == 0 {
		goto x
	}
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bt
	bu = 4684301339738505216
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bu
	el = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bt
	Fn1788(m, b+1504, b+1040, b+1024, 1918158314)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eo
	Fn3828(m, b+1488, b+1008, 147280, 1697552)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if ep == 1 {
		aB = b + 1504
		goto y
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = er
	Fn1534(m, b+3584, b+992)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aB = b + 3584
y:
	q = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
A:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if es == 1 {
		aE = b + 1488
		goto B
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eu
	Fn1534(m, b+1296, b+976)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aE = b + 1296
B:
	r = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
D:
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if h == 1 {
		aH = l6
		goto E
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ew
	Fn1534(m, b+1280, b+960)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	aH = b + 1280
E:
	s = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
G:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_s(aJ&aG | aD)
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bv
	Fn1570(m, b+3600, b+944, 147304, b+928, 1525832, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bw = 4684301889494319104
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bx
	eA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bx
	Fn1788(m, b+3600, b+912, b+896, 602325391)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = by
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eC
	if by == 1 {
		aK = b + 1504
		goto H
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eE
	Fn1534(m, b+3584, b+880)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aK = b + 3584
H:
	t = *(*float64)(unsafe.Add(a, uint32(aK)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
J:
	eF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eG
	Fn1534(m, b+1296, b+864)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
L:
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_s(aM & (aO ^ -1))
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bz
	Fn1570(m, b+3600, b+848, 147320, b+832, 1525904, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if h == 1 {
		aP = l6
		goto M
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eL
	Fn1534(m, b+3600, b+816)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aP = b + 3600
M:
	v = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
O:
	if aR&127 == 0 {
		goto P
	}
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	dr = *(*int32)(unsafe.Add(a, _consts[7]))
	e = dr + l1
	cp = *(*float64)(unsafe.Add(a, uint32(e)+3960))
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3968)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = cp
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bB
	if bA != bB {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	cq = float64(0)
	aS = base.F64_lt(cp, cq)
	if aS != 0 {
		goto R
	}
	cr = cq
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cr
	if aS != 0 {
		goto k
	}
c:
	Fn311(m, b+3600, l1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	D = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = y
	if 1 < uint64(D+-1) {
		goto T
	}
	cB = float64(0)
	if base.F64_gt(y, cB)|base.F64_lt(y, cB) == 1 {
		goto l
	}
	p = D
	U = y
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = p
	if 1 < uint64(p+-1) {
		goto U
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto m
	}
h:
	dM = *(*int32)(unsafe.Add(a, _consts[7]))
	c = dM + l1
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = base.I64_extend_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = an
	g = base.F64_convert_i32_u(l1)
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if H != 1 {
		goto V
	}
	I = base.B2i32(bW == 1) & base.F64_eq(an, cE)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_s(I)
	if I == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = g
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bX
	cF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cF
	if bX == 1 {
		i = cF
		goto W
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fm
	Fn1534(m, b+3600, b+384)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	i = gj
W:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
Y:
	if h == 1 {
		a4 = l6
		goto Z
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fo
	Fn1534(m, b+3584, b+368)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a4 = b + 3584
Z:
	z = *(*float64)(unsafe.Add(a, uint32(a4)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	gk = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(base.B2i32(h == 1) & base.F64_eq(gk, base.F64_convert_i32_s(a6&a3)))
o:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ad
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fp
	if 1 < uint64(ad+-1) {
		goto ac
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto p
	}
d:
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f7
	Fn302(m, b+3600, l1, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ee == 0 {
		goto ad
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
ae:
	m.G0 = b + 3616
	return
a:
	return
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	az = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	aA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = base.I64_extend_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = base.I64_extend_i32_u(N) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = az
	if O != 1 {
		goto af
	}
	Z = base.B2i32(N&255 != 1) | base.F64_ne(aA, az)
q:
	if Z != 0 {
		goto d
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = uint8(ec)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = 0
	goto d
b:
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ca
	c5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = c5
	if ca == 1 {
		o = c5
		goto ag
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fZ
	Fn1534(m, b+3600, b+64)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gw = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	o = gw
ag:
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
ai:
	if h == 1 {
		bp = l6
		goto aj
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f1
	Fn1534(m, b+3584, b+48)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bp = b + 3584
aj:
	B = *(*float64)(unsafe.Add(a, uint32(bp)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
al:
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = uint8(ea)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = base.F64_convert_i32_s(br | bo)
	goto i
x:
	Fn3716(m, 42, 85048)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aC = 0
		goto am
	}
	cd = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cd)), q)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto an
	}
	ce = ae
ao:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
am:
	aD = aC
	goto A
an:
	ce = base.F64_add(ae, cd)
	goto ao
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aF = 0
		goto ap
	}
	cf = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cf)), r)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aq
	}
	cg = af
ar:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
ap:
	aG = aF
	goto D
aq:
	cg = base.F64_add(af, cf)
	goto ar
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aI = 0
		goto as
	}
	ch = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), ch)), s)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto at
	}
	ci = ag
au:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
as:
	aJ = aI
	goto G
at:
	ci = base.F64_add(ag, ch)
	goto au
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aL = 0
		goto av
	}
	cj = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cj)), t)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto aw
	}
	ck = ah
ax:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ck))
av:
	aM = aL
	goto J
aw:
	ck = base.F64_add(ah, cj)
	goto ax
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aN = 0
		goto ay
	}
	cl = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cl)), u)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto az
	}
	cm = ai
aA:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cm))
ay:
	aO = aN
	goto L
az:
	cm = base.F64_add(ai, cl)
	goto aA
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aQ = 0
		goto aB
	}
	cn = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cn)), v)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto aC
	}
	co = aj
aD:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
aB:
	aR = aQ
	goto O
aC:
	co = base.F64_add(aj, cn)
	goto aD
P:
	if h == 1 {
		aU = l6
		goto aE
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eT
	Fn1534(m, b+3600, b+688)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aU = b + 3600
aE:
	x = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	aX = aW & 4194048
	if aX != 0 {
		goto aH
	}
	cw = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cw
	if aX == 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = dw + l1
	cx = *(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[55])))
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = cx
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bK
	if bJ != bK {
		goto aK
	}
	aZ = base.F64_lt(cx, float64(0))
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(aZ)
aJ:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aa
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eY
	if 1 < uint64(aa+-1) {
		goto aM
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto r
	}
	goto c
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = w
	bC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bC
	ga = *(*float64)(unsafe.Add(a, uint32(e)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = w
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = P
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bD
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eQ
	Fn2486(m, b+1424, b+768, b+752)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(e)+3960)) = ak
	F = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(e)+3968)) = uint8(F)
	if 2 < uint32(F) {
		goto aN
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = ak
aO:
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4016)))
	gb = *(*float64)(unsafe.Add(a, uint32(e)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = gb
	bF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = w
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Q
	bG = 4684674074180321280
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bE
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eR
	Fn2475(m, b+1360, b+736, b+720, b+704)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(e)+3992)) = gc
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*uint8)(unsafe.Add(a, uint32(e)+4000)) = uint8(bI)
	if uint32(base.I32_wrap_i64(bI)) < 3 {
		goto aP
	}
	Fn3745(m, l1)
	a = m.M
aP:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = uint8(X)
	ct = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = w
	if uint32(X) < 3 {
		goto aQ
	}
	Fn3745(m, l1)
	a = m.M
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = base.I64_extend_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ct
	goto c
Q:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eP
	aT = Fn3822(m, b+800, b+784)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	if aT == 1 {
		goto aR
	}
	cs = float64(0)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cs
	if aT != 1 {
		goto c
	}
	goto k
R:
	cr = float64(1)
	goto S
aR:
	cs = float64(1)
	goto aS
aN:
	Fn3745(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = ak
	Fn3745(m, l1)
	a = m.M
	goto aO
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		aV = 0
		goto aT
	}
	cu = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cu)), x)
	if base.F64_lt(al, float64(0)) != 0 {
		goto aU
	}
	cv = al
aV:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
aT:
	aW = aV
	goto aG
aU:
	cv = base.F64_add(al, cu)
	goto aV
aH:
	cw = float64(1)
	goto aI
aK:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eX
	dx = Fn3822(m, b+672, b+656)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aZ = base.B2i32(dx == 1)
	goto aL
r:
	E = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = E
	bL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bL
	dA = *(*int32)(unsafe.Add(a, _consts[7]))
	f = dA + l1
	gd = *(*float64)(unsafe.Add(a, uint32(f)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = E
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bM
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e1
	Fn2486(m, b+3600, b+624, b+608)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e3
	am = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))) = am
	G = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = uint8(G)
	if 2 < uint32(G) {
		goto aW
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))) = am
aX:
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+4016)))
	ge = *(*float64)(unsafe.Add(a, uint32(f)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = ge
	bO = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bN
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = S
	bP = 4684674074180321280
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bQ
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e4
	Fn2475(m, b+3600, b+592, b+576, b+560)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e6
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))) = gf
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = uint8(bR)
	if uint32(base.I32_wrap_i64(bR)) < 3 {
		goto aY
	}
	Fn3745(m, l1)
	a = m.M
aY:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = uint8(Y)
	cA = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = E
	if uint32(Y) < 3 {
		goto aZ
	}
	Fn3745(m, l1)
	a = m.M
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = base.I64_extend_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cA
	goto c
aM:
	if aa == 0 {
		goto c
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e0
	dz = Fn3702(m, b+640)
	a = m.M
	if dz == 0 {
		goto c
	}
	goto r
aW:
	Fn3745(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))) = am
	Fn3745(m, l1)
	a = m.M
	goto aX
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(l1)
	dF = *(*int32)(unsafe.Add(a, _consts[7]))
	a0 = dF + l1
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+912)))
	gg = *(*float64)(unsafe.Add(a, uint32(a0)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e9
	Fn3828(m, b+1472, b+528, 85768, 1525976)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	p = 2
	U = base.F64_convert_i32_u(base.B2i32(dH == 7) & base.B2i32(base.I32_trunc_sat_f64_u(gh) == 0))
	goto g
T:
	if D == 0 {
		p = 0
		U = y
		goto g
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e8
	dE = Fn3702(m, b+544)
	a = m.M
	if dE == 0 {
		p = D
		U = y
		goto g
	}
	goto l
m:
	fc = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fc
	fd = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fd
	Fn3828(m, b+3600, b+496, 84560, 1526048)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	Fn3828(m, b+3600, b+480, 84576, 1526120)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gi
	bT = 4686472325447548928
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bV
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fg
	Fn2475(m, b+3600, b+464, b+448, b+432)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto h
U:
	if p == 0 {
		goto h
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fb
	dI = Fn3702(m, b+512)
	a = m.M
	if dI == 0 {
		goto h
	}
	goto m
V:
	a1 = base.I32_wrap_i64(bW)
	if H&127 != 67 {
		goto a0
	}
	if a1&-129 == 67 {
		fh = *(*int64)(unsafe.Add(a, uint32(b)+3608))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = fh
		fi = *(*int64)(unsafe.Add(a, uint32(b)+3600))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = fj
		fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = fk
		dN = Fn3809(m, b+416, b+400)
		a = m.M
		I = dN
		goto n
	}
a0:
	if H != a1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
		goto o
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(an) == base.I32_trunc_sat_f64_u(cE))
	goto n
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		a2 = 0
		goto a1
	}
	cG = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cG)), i)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto a2
	}
	cH = ao
a3:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
a1:
	a3 = a2
	goto Y
a2:
	cH = base.F64_add(ao, cG)
	goto a3
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		a5 = 0
		goto a4
	}
	cI = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), cI)), z)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto a5
	}
	cJ = ap
a6:
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cJ))
a4:
	a6 = a5
	goto ab
a5:
	cJ = base.F64_add(ap, cI)
	goto a6
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	aq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	bY = base.I64_extend_i32_u(C)
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = base.I64_extend_i32_u(J) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = aq
	if C != 1 {
		goto a7
	}
	if J&255 != 1 {
		goto e
	}
	if base.F64_ne(V, aq) != 0 {
		goto e
	}
f:
	b5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = g
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b6
	cT = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cT
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	cU = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = base.I64_extend_i32_u(bd) & 255
	if b6 == 1 {
		k = cT
		goto a8
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fN
	Fn1534(m, b+3600, b+160)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	k = gs
a8:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ba:
	if bd&255 == 1 {
		l = cU
		goto bb
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fP
	Fn1534(m, b+3584, b+144)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	l = gt
bb:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
bd:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	if d2 != 1 {
		goto s
	}
	gu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if base.F64_ne(gu, base.F64_convert_i32_s(bh&bf)) != 0 {
		goto s
	}
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b7
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b8
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fQ
	Fn226(m, b+3600, l1, b+128, b+112)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fT
	goto i
ac:
	if ad == 0 {
		goto d
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fr
	dQ = Fn3702(m, b+352)
	a = m.M
	if dQ == 0 {
		goto d
	}
	goto p
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = g
	ar = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = base.I64_extend_i32_u(L) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = ar
	if K&255 != 1 {
		goto be
	}
	if L&255 != 1 {
		goto b
	}
	if base.F64_ne(W, ar) != 0 {
		goto b
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = g
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b0
	cM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cM
	if b0 == 1 {
		j = cM
		goto bf
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fB
	Fn1534(m, b+3600, b+272)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	j = gm
bf:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bh:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	if dU != 1 {
		goto b
	}
	gn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if base.F64_ne(gn, base.F64_convert_i32_u(ba&62914560)) != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = g
	b1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b1
	gp = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = g
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = T
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fC
	Fn2486(m, b+1376, b+256, b+240)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	cP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = base.I64_extend_i32_u(bb) & 255
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if fD == 1 {
		bc = b + 1376
		goto bi
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fF
	Fn1534(m, b+1296, b+224)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bc = b + 1296
bi:
	gq = *(*float64)(unsafe.Add(a, uint32(bc)))
	if bb&255 == 1 {
		cQ = cP
		goto bj
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fH
	Fn1534(m, b+1280, b+208)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	cQ = gr
bj:
	cR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	cS = base.F64_sub(gq, cQ)
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = cR
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b4
	if b3 != b4 {
		goto bk
	}
	if base.F64_lt(cS, cR) == 0 {
		goto b
	}
	goto f
e:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	gl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	bZ = base.I64_extend_i32_u(a7) & 255
	K = a7
	W = gl
	goto t
a7:
	if C&127 != 67 {
		goto bl
	}
	if J&127 == 67 {
		goto bm
	}
bl:
	if C != J&255 {
		bZ = bY
		K = C
		W = V
		goto t
	}
	if base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(aq) {
		goto e
	}
	goto f
bm:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fv
	dR = Fn3809(m, b+336, b+320)
	a = m.M
	if dR != 0 {
		goto f
	}
	goto e
be:
	if K&127 != 67 {
		goto bn
	}
	if L&127 == 67 {
		goto bo
	}
bn:
	a8 = 255
	if K&a8 != L&a8 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(ar) {
		goto u
	}
	goto b
bo:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fz
	dS = Fn3809(m, b+304, b+288)
	a = m.M
	if dS == 0 {
		goto b
	}
	goto u
bg:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		a9 = 0
		goto bp
	}
	cN = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cN)), j)
	if base.F64_lt(as, float64(0)) != 0 {
		goto bq
	}
	cO = as
br:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
bp:
	ba = a9
	goto bh
bq:
	cO = base.F64_add(as, cN)
	goto br
bk:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fL
	dY = Fn3822(m, b+192, b+176)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != -1 {
		goto b
	}
	goto f
a9:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		be = 0
		goto bs
	}
	cV = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cV)), k)
	if base.F64_lt(at, float64(0)) != 0 {
		goto bt
	}
	cW = at
bu:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cW))
bs:
	bf = be
	goto ba
bt:
	cW = base.F64_add(at, cV)
	goto bu
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bg = 0
		goto bv
	}
	cX = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cX)), l)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bw
	}
	cY = au
bx:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cY))
bv:
	bh = bg
	goto bd
bw:
	cY = base.F64_add(au, cX)
	goto bx
s:
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b9
	cZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = cZ
	if b9 == 1 {
		n = cZ
		goto by
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fV
	Fn1534(m, b+3600, b+96)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	n = gv
by:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bA:
	if h == 1 {
		bk = l6
		goto bB
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fX
	Fn1534(m, b+3584, b+80)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bk = b + 3584
bB:
	A = *(*float64)(unsafe.Add(a, uint32(bk)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bC
	}
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
bD:
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = uint8(d6)
	c4 = base.F64_convert_i32_s(bm | bj)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = c4
	goto i
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bi = 0
		goto bE
	}
	c0 = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), c0)), n)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bF
	}
	c1 = av
bG:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
bE:
	bj = bi
	goto bA
bF:
	c1 = base.F64_add(av, c0)
	goto bG
bC:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		bl = 0
		goto bH
	}
	c2 = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), c2)), A)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto bI
	}
	c3 = aw
bJ:
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
bH:
	bm = bl
	goto bD
bI:
	c3 = base.F64_add(aw, c2)
	goto bJ
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bn = 0
		goto bK
	}
	c6 = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), c6)), o)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bL
	}
	c7 = ax
bM:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
bK:
	bo = bn
	goto ai
bL:
	c7 = base.F64_add(ax, c6)
	goto bM
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bq = 0
		goto bN
	}
	c8 = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), c8)), B)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto bO
	}
	c9 = ay
bP:
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
bN:
	br = bq
	goto al
bO:
	c9 = base.F64_add(ay, c8)
	goto bP
af:
	if O&127 != 67 {
		goto bQ
	}
	if N&127 == 67 {
		f2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = f2
		f3 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f3
		f4 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f4
		f5 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f5
		eb = Fn3809(m, b+32, b+16)
		a = m.M
		Z = base.B2i32(eb == 0)
		goto q
	}
bQ:
	if O != N&255 {
		goto d
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(aA) != base.I32_trunc_sat_f64_u(az))
	goto q
ad:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto ae
}
func Fn948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aL, a, aM, aN, aO, aP, aQ, aR, I, aS, aT, aU, aV, J, K, aW int32
	var aX, aY, aZ, a0, a1, L, N, O, r, e, a2, a3, a4, a5, D, P int32
	var h, Q, E, a6, a7, a8, R, a9, ba, bb, bc, bd, be, S, i, T int32
	var F, bf, bg, bh, U, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var V, s, bt, bu, bv, t, bw, W, u, bx, by, bz, bA, X, v, bB int32
	var bC, bD, w, bE, Y, x, bF, bG, bH, bI, bJ, bK, bL, bM, bN, Z int32
	var y, bO, bP, bQ, z, bR, aa, A, bS, bT, bU int32
	var c, j, bV, bW, bX, ab, ac, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, G, cc, ad, cd, ce, cf, cg, ae, af, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, ag, cq, cr, ah, cs, ct, cu, cv, cw int64
	var B, ai, aj, cx, cy, ak, cz, cA, cB, k, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, al, am, an, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var ao, ap, aq, cV, cW, cX, cY, cZ, ar, as, c0, at, c1, c2, c3, c4 int64
	var c5, l, c6, c7, c8, c9, da, db, au, av, dc, aw, dd, de, df, dg int64
	var dh, di, dj, dk, dl, ax, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, ay, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, az int64
	var aA, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, aB, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, aC, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy int64
	var gz, aD, gA, aE, aF, aG, gB, n, aH, H, aI, aJ, gC, gD, aK, d float64
	var gE, C, g, gF, f, gG, gH, gI, gJ, gK, o, gL, gM, p, gN, gO float64
	var gP, gQ, gR, q, gS float64
	aL = m.G0
	a = aL - 3936
	m.G0 = a
	if 33030144 <= uint32(a+1856) {
		goto n
	}
	aM = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aM-(a+1856)) < 131073 {
		goto n
	}
	Fn1438(m, a+1856)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	j = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if j != 72 {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	aO = 0
	aP = *(*int32)(unsafe.Add(b, _consts[7]))
	gz = *(*float64)(unsafe.Add(b, uint32(l2)))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP+base.I32_trunc_sat_f64_u(gz))))
	aD = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = aD
	I = aO
	aE = aD
O:
	if I != 0 {
		goto o
	}
	if base.F64_ne(aE, float64(0)) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
P:
	m.G0 = a + 3936
	return
a:
	return
N:
	bV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bW
	Fn2476(m, a+1840, a+1584)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	gA = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	I = base.B2i32(bX != 1)
	aE = gA
	goto O
o:
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ab
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ac
	bY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ab
	Fn2482(m, a+1824, a+1568, a+1552)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if j != 72 {
		goto Q
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = b1
	Fn1936(m, a+3920, a+1488)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = b3
R:
	G = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = G
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cc
	aF = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	if G != 1 {
		goto S
	}
	if ad != 1 {
		goto c
	}
	if base.F64_eq(aF, aG) != 0 {
		goto b
	}
c:
	ae = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ae
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = af
	ch = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ae
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ck
	Fn2477(m, a+3920, a+1440, a+1424, a+1408)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = 0
	if j != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	aY = *(*int32)(unsafe.Add(b, _consts[7]))
	gB = *(*float64)(unsafe.Add(b, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(b, uint32(aY+base.I32_trunc_sat_f64_u(gB))))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(aZ)
U:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = cp
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ag
	if ag == 1 {
		L = a + 1776
		goto V
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cr
	Fn1534(m, a+3920, a+1376)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	L = a + 3920
V:
	n = *(*float64)(unsafe.Add(b, uint32(L)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
X:
	aJ = base.F64_convert_i32_u(int32(uint32(O) >> 1))
	r = *(*int32)(unsafe.Add(b, _consts[7]))
	e = base.I32_wrap_i64(j)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = aJ
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ah
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if cs != ah {
		goto Y
	}
	gC = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_lt(gC, aJ) == 0 {
		goto b
	}
Z:
	B = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if B != 1 {
		goto aa
	}
	gD = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_add(gD, float64(1))
	D = a + 1840
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	aK = *(*float64)(unsafe.Add(b, uint32(D)))
	d = base.F64_add(base.F64_add(aK, aK), float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = d
	if e != 72 {
		goto ab
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto q
	}
	h = base.I32_trunc_sat_f64_u(d)
ac:
	if 2147483646 < uint32(h) {
		goto r
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto r
	}
	gE = *(*float64)(unsafe.Add(b, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(gE)
	E = r + Q
	a6 = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(a6) <= uint32(h) {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(a7) <= uint32(h) {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(E)+4))
	k = *(*int64)(unsafe.Add(b, uint32(r+a8+h<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = k
f:
	as = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = as
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c0
	if base.I32_wrap_i64(as) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(Q)
	at = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = at
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c1
	Fn2168(m, a+1728, a+1120, h)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
ae:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c3
af:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 1
	g = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = g
	if base.F64_gt(g, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto s
	}
	i = base.I32_trunc_sat_f64_u(g)
ag:
	if 2147483646 < uint32(i) {
		goto t
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto t
	}
	gF = *(*float64)(unsafe.Add(b, uint32(l2)))
	T = base.I32_trunc_sat_f64_u(gF)
	F = r + T
	bf = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(bf) <= uint32(i) {
		goto g
	}
	bg = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(bg) <= uint32(i) {
		goto g
	}
	bh = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = *(*int64)(unsafe.Add(b, uint32(r+bh+i<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = l
h:
	av = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = av
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dc
	if base.I32_wrap_i64(av) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(T)
	aw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aw
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dd
	Fn2168(m, a+3920, a+1072, i)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = df
ai:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dh
	f = g
i:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dl
	Fn951(m, a+3920, a+1056, a+1040)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = 0
	ax = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ax
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	if dm != ax {
		goto aj
	}
	gG = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	if base.F64_lt(gG, float64(0)) != 0 {
		goto u
	}
ak:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if fn != 1 {
		goto v
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if fo != 1 {
		goto v
	}
	gO = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	gP = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.F64_lt(gO, gP) == 0 {
		goto b
	}
al:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fw
	Fn951(m, a+3920, a+960, a+944)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = 0
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = aC
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	if fx != aC {
		goto am
	}
	gQ = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	if base.F64_lt(gQ, float64(0)) == 0 {
		goto b
	}
an:
	if base.I32_wrap_i64(B) != 1 {
		goto ao
	}
	if e == 72 {
		goto ap
	}
	if e != 0 {
		goto aq
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = b5
	Fn3828(m, a+1744, a+1536, 229272, 1671992)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = b9
	Fn2486(m, a+3920, a+1520, a+1504)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cb
	goto R
b:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gy
	goto P
S:
	J = base.I32_wrap_i64(ad)
	K = base.I32_wrap_i64(G)
	if K&-129 != 67 {
		goto ar
	}
	if J&-129 == 67 {
		goto as
	}
ar:
	if K != J {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(aG) {
		goto c
	}
	goto b
as:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cg
	aW = Fn3809(m, a+1472, a+1456)
	b = m.M
	if aW != 0 {
		goto b
	}
	goto c
T:
	cl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cm
	Fn2476(m, a+3920, a+1392)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = co
	goto U
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		N = 0
		goto at
	}
	aH = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aH)), n)
	if base.F64_lt(H, float64(0)) != 0 {
		goto au
	}
	aI = H
av:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
at:
	O = N
	goto X
au:
	aI = base.F64_add(H, aH)
	goto av
aw:
	Fn3716(m, 42, 85048)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cw
	a2 = Fn3822(m, a+1360, a+1344)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != -1 {
		goto b
	}
	goto Z
aa:
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ai
	aj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aj
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aj
	Fn1985(m, a+3920, a+1328, a+1312)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ak
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cz
	if ak == 1 {
		D = a + 1840
		goto p
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cB
	Fn1534(m, a+3920, a+1296)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	D = a + 3920
	goto p
e:
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = ar
	goto f
ab:
	C = base.F64_add(d, float64(1))
	if e&-129 == 67 {
		goto ax
	}
	cI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cL
	Fn2482(m, a+3920, a+1280, a+1264)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = am
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = C
	an = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = al
	cM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = an
	Fn2482(m, a+3920, a+1248, a+1232)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cQ
	f = C
	goto i
q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ay
	}
	P = 0
az:
	h = P
	goto ac
ay:
	P = -1
	goto az
r:
	cC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cF
	Fn2482(m, a+3920, a+1152, a+1136)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cH
	goto af
ad:
	if k&4398046511104 != 0 {
		R = a + 3920
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
ax:
	cR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cU
	Fn1690(m, a+3920, a+1216, a+1200)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = C
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ao
	cV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aq
	Fn1690(m, a+3920, a+1184, a+1168)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cZ
	f = C
	goto i
s:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aA
	}
	S = 0
aB:
	i = S
	goto ag
aA:
	S = -1
	goto aB
g:
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = au
	goto h
t:
	c6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c9
	Fn2482(m, a+3920, a+1104, a+1088)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = db
	f = g
	goto i
ah:
	if l&4398046511104 != 0 {
		U = a + 3920
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
u:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if dr != 1 {
		goto w
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if ds != 1 {
		goto w
	}
	gH = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	gI = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.F64_lt(gH, gI) != 0 {
		goto x
	}
j:
	if base.I32_wrap_i64(B) != 1 {
		goto aC
	}
	if e == 72 {
		goto aD
	}
	if e != 0 {
		goto aE
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dq
	bl = Fn3822(m, a+1024, a+1008)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 1 {
		goto ak
	}
	goto u
x:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dA
	Fn951(m, a+3920, a+592, a+576)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = 0
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ay
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	if dB != ay {
		goto aF
	}
	gJ = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	if base.F64_lt(gJ, float64(0)) == 0 {
		goto j
	}
aG:
	if base.I32_wrap_i64(B) != 1 {
		goto aH
	}
	if e == 72 {
		goto aI
	}
	if e != 0 {
		goto aJ
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dw
	bn = Fn3822(m, a+624, a+608)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != -1 {
		goto j
	}
	goto x
aF:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dF
	bq = Fn3822(m, a+560, a+544)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 1 {
		goto j
	}
	goto aG
aK:
	Fn3716(m, 42, 85048)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d8 = *(*int64)(unsafe.Add(b, uint32(t)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(t)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = d9
	if e == 72 {
		goto aL
	}
	if e != 0 {
		goto aM
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if j == 0 {
		goto aK
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d5
	Fn1775(m, a+3920, a+256, a+240, a+224)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d7
	t = a + 1696
	goto k
aJ:
	dS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dX
	Fn1775(m, a+3920, a+144, a+128, a+112)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dZ
	t = a + 1728
	goto k
aI:
	gK = *(*float64)(unsafe.Add(b, uint32(l2)))
	o = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto y
	}
	s = base.I32_trunc_sat_f64_u(o)
aN:
	if 2147483646 < uint32(s) {
		goto z
	}
	if base.F64_ne(o, base.F64_convert_i32_u(s)) != 0 {
		goto z
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dH
	Fn3793(m, base.I32_trunc_sat_f64_u(gK), s, a+160)
	b = m.M
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dJ
aO:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dR
	t = a + 1728
	goto k
y:
	if base.F64_gt(o, float64(0)) != 0 {
		goto aP
	}
	V = 0
aQ:
	s = V
	goto aN
aP:
	V = -1
	goto aQ
z:
	dK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dP
	Fn1775(m, a+1696, a+208, a+192, a+176)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto aO
A:
	az = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = az
	goto d
aM:
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = et
	Fn1775(m, a+3920, a+32, a+16, a)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ev
	goto A
aL:
	gL = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto B
	}
	u = base.I32_trunc_sat_f64_u(f)
aR:
	if 2147483646 < uint32(u) {
		goto C
	}
	if base.F64_ne(f, base.F64_convert_i32_u(u)) != 0 {
		goto C
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eb
	Fn3793(m, base.I32_trunc_sat_f64_u(gL), u, a+48)
	b = m.M
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ed
aS:
	em = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = en
	goto A
B:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aT
	}
	W = 0
aU:
	u = W
	goto aR
aT:
	W = -1
	goto aU
C:
	ee = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ej
	Fn1775(m, a+3920, a+96, a+80, a+64)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = el
	goto aS
aV:
	Fn3716(m, 42, 85048)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e0 = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = d
	if e == 72 {
		goto aW
	}
	if e != 0 {
		goto aX
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if j == 0 {
		goto aV
	}
	eS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eX
	Fn1775(m, a+3920, a+528, a+512, a+496)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eZ
	w = a + 1696
	goto l
aE:
	eK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eP
	Fn1775(m, a+3920, a+416, a+400, a+384)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eR
	w = a + 1728
	goto l
aD:
	gM = *(*float64)(unsafe.Add(b, uint32(l2)))
	p = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto D
	}
	v = base.I32_trunc_sat_f64_u(p)
aY:
	if 2147483646 < uint32(v) {
		goto E
	}
	if base.F64_ne(p, base.F64_convert_i32_u(v)) != 0 {
		goto E
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ex
	Fn3793(m, base.I32_trunc_sat_f64_u(gM), v, a+432)
	b = m.M
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ez
aZ:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eJ
	w = a + 1728
	goto l
D:
	if base.F64_gt(p, float64(0)) != 0 {
		goto a0
	}
	X = 0
a1:
	v = X
	goto aY
a0:
	X = -1
	goto a1
E:
	eA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eF
	Fn1775(m, a+3920, a+480, a+464, a+448)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eH
	goto aZ
F:
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = d
	aB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aB
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fm
	goto d
aX:
	fe = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fj
	Fn1775(m, a+3920, a+304, a+288, a+272)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fl
	goto F
aW:
	gN = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto G
	}
	x = base.I32_trunc_sat_f64_u(d)
a2:
	if 2147483646 < uint32(x) {
		goto H
	}
	if base.F64_ne(d, base.F64_convert_i32_u(x)) != 0 {
		goto H
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e3
	Fn3793(m, base.I32_trunc_sat_f64_u(gN), x, a+320)
	b = m.M
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = e5
a3:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fd
	goto F
G:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a4
	}
	Y = 0
a5:
	x = Y
	goto a2
a4:
	Y = -1
	goto a5
H:
	e6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fb
	Fn1775(m, a+1680, a+368, a+352, a+336)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto a3
v:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fs
	bI = Fn3822(m, a+992, a+976)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != -1 {
		goto b
	}
	goto al
am:
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fB
	bL = Fn3822(m, a+928, a+912)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 1 {
		goto b
	}
	goto an
m:
	f6 = *(*int64)(unsafe.Add(b, uint32(z)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(z)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = f7
	if e == 72 {
		goto a6
	}
	if e != 0 {
		goto a7
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if j == 0 {
		goto aw
	}
	fY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = f3
	Fn1775(m, a+3920, a+896, a+880, a+864)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = f5
	z = a + 1680
	goto m
aq:
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fV
	Fn1775(m, a+3920, a+784, a+768, a+752)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fX
	z = a + 1744
	goto m
ap:
	gR = *(*float64)(unsafe.Add(b, uint32(l2)))
	q = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto I
	}
	y = base.I32_trunc_sat_f64_u(q)
a8:
	if 2147483646 < uint32(y) {
		goto J
	}
	if base.F64_ne(q, base.F64_convert_i32_u(y)) != 0 {
		goto J
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fD
	Fn3793(m, base.I32_trunc_sat_f64_u(gR), y, a+800)
	b = m.M
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fF
a9:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fP
	z = a + 1744
	goto m
I:
	if base.F64_gt(q, float64(0)) != 0 {
		goto ba
	}
	Z = 0
bb:
	y = Z
	goto a8
ba:
	Z = -1
	goto bb
J:
	fG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fL
	Fn1775(m, a+3920, a+848, a+832, a+816)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fN
	goto a9
K:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gw
	goto d
a7:
	gm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gs
	Fn1775(m, a+3920, a+672, a+656, a+640)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gu
	goto K
a6:
	gS = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto L
	}
	A = base.I32_trunc_sat_f64_u(f)
bc:
	if 2147483646 < uint32(A) {
		goto M
	}
	if base.F64_ne(f, base.F64_convert_i32_u(A)) != 0 {
		goto M
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f9
	Fn3793(m, base.I32_trunc_sat_f64_u(gS), A, a+688)
	b = m.M
	ga = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gb
bd:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gl
	goto K
L:
	if base.F64_gt(f, float64(0)) != 0 {
		goto be
	}
	aa = 0
bf:
	A = aa
	goto bc
be:
	aa = -1
	goto bf
M:
	gc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gh
	Fn1775(m, a+3920, a+736, a+720, a+704)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gj
	goto bd
}
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bS, b, bT, bU, e, c, A, aj, bV, N, bW, bX, ak, f, al, O int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, B, b6, am, C, b7, b8, b9, P int32
	var ca, cb, an, g, ao, Q, cc, cd, ce, cf, cg, ch, ci, cj, D, ck int32
	var ap, E, cl, cm, cn, co, cp, F, aq, cq, R, cr, cs, ar, h, as int32
	var S, ct, cu, cv, cw, cx, cy, cz, cA, G, cB, at, H, cC, cD, cE int32
	var T, cF, cG, au, i, av, U, cH, cI, cJ, cK, cL, cM, cN, cO, I int32
	var cP, aw, J, cQ, cR, cS, V, cT, cU, ax, j, ay, W, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, K, c3, az, L, c4, c5, c6, c7, c8, c9 int32
	var d, aA, da, db, dc, dd, aB, de, df, dg, dh, k, di, X, aC, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, Y, aD, aE int64
	var aF, aG, aH, dx, dy, dz, dA, aI, aJ, dB, dC, dD, dE, aK, aL, dF int64
	var dG, dH, dI, aM, dJ, dK, dL, dM, l, dN, Z, aN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aa, aO, aP, aQ, aR, aS int64
	var d2, d3, d4, d5, aT, aU, d6, d7, d8, d9, aV, aW, ea, eb, ec, ed int64
	var aX, ee, ef, eg, eh, aY, ei, ej, ek, el, n, em, ab, aZ, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, ac, a0, a1, a2 int64
	var a3, a4, eB, eC, eD, eE, a5, a6, eF, eG, eH, eI, a7, a8, eJ, eK int64
	var eL, eM, a9, eN, eO, eP, eQ, o, eR, ad, ba, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, ae, bb, bc, bd, be, bf, e6 int64
	var e7, e8, e9, bg, bh, fa, fb, fc, fd, bi, bj, fe, ff, fg, fh, bk int64
	var fi, fj, fk, fl, p, fm, af, bl, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, ag, bm, bn, bo, fB, fC, fD, fE, bp, bq int64
	var br, bs, fF, fG, fH, fI, bt, bu, fJ, fK, fL, fM, bv int64
	var ah, bw, bx, fN, fO, q, fP, by, fQ, bz, bA, v, bB, fR, fS, r float64
	var fT, bC, fU, bD, bE, w, ai, bF, bG, fV, fW, s, fX, bH, fY, bI float64
	var bJ, x, bK, fZ, f0, t, f1, bL, f2, bM, bN, y, bO, f3, f4, u float64
	var f5, bP, f6, bQ, bR, z float64
	bS = m.G0
	b = bS - 4176
	m.G0 = b
	if 33030144 <= uint32(b+2112) {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bT-(b+2112)) < 131073 {
		goto r
	}
	Fn1438(m, b+2112)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	c = e + l1
d:
	ah = *(*float64)(unsafe.Add(a, uint32(c)+3496))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3504)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ah
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA != 1 {
		goto X
	}
	if A != 1 {
		goto b
	}
	if base.F64_ne(bw, ah) != 0 {
		goto b
	}
s:
	bx = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = bx
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = base.I64_extend_i32_u(N) & 255
	fN = *(*float64)(unsafe.Add(a, uint32(c)+3448))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = fN
	if aB != 1 {
		goto Y
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = df
Z:
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3456)) = uint8(bX)
	q = base.F64_add(fO, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+3448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = q
	if N&255 != 72 {
		goto aa
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto t
	}
	f = base.I32_trunc_sat_f64_u(q)
ab:
	if 2147483646 < uint32(f) {
		goto u
	}
	if base.F64_ne(q, base.F64_convert_i32_u(f)) != 0 {
		goto u
	}
	al = base.I32_trunc_sat_f64_u(bx)
	O = e + al
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bY) <= uint32(f) {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(bZ) <= uint32(f) {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+b0+f<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3504)) = uint8(b1)
	*(*int64)(unsafe.Add(a, uint32(c)+3496)) = k
v:
	bA = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = bA
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aD
	v = *(*float64)(unsafe.Add(a, uint32(c)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = v
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(B)
	if aD != 1 {
		goto ad
	}
	if B == 72 {
		goto ae
	}
	if B != 0 {
		goto af
	}
	Fn3716(m, 42, 85048)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+3576))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3584)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ai
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX != 1 {
		goto ag
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(bF, ai) != 0 {
		goto c
	}
w:
	bG = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = bG
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = base.I64_extend_i32_u(R) & 255
	fV = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = fV
	if aY != 1 {
		goto ah
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ej
ai:
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(cs)
	s = base.F64_add(fW, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = s
	if R&255 != 72 {
		goto aj
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(s)
ak:
	if 2147483646 < uint32(h) {
		goto y
	}
	if base.F64_ne(s, base.F64_convert_i32_u(h)) != 0 {
		goto y
	}
	as = base.I32_trunc_sat_f64_u(bG)
	S = e + as
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(ct) <= uint32(h) {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cu) <= uint32(h) {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+cv+h<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto al
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3584)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(c)+3576)) = n
z:
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = bJ
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a0
	x = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = x
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(G)
	if a0 != 1 {
		goto am
	}
	if G == 72 {
		goto an
	}
	if G != 0 {
		goto ao
	}
	Fn3716(m, 42, 85048)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn3716(m, 42, 85048)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn3716(m, 42, 85048)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aj = base.I32_wrap_i64(aA)
	if aj&-129 != 67 {
		goto ar
	}
	if A&127 == 67 {
		goto as
	}
ar:
	if aj != A {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bw) == base.I32_trunc_sat_f64_u(ah) {
		goto s
	}
	goto b
as:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dd
	bV = Fn3809(m, b+1488, b+1472)
	a = m.M
	if bV == 0 {
		goto b
	}
	goto s
Y:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dh
	Fn1525(m, b+1904, b+1456)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto Z
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+3504)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+3496)) = bz
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto v
	}
	Fn3745(m, l1)
	a = m.M
	goto v
g:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bz = fQ
	Y = dw
	goto A
aa:
	if N&127 != 67 {
		goto at
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dr
	Fn1690(m, b+4160, b+1408, b+1392)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto g
t:
	if base.F64_gt(q, float64(0)) != 0 {
		goto au
	}
	ak = 0
av:
	f = ak
	goto ab
au:
	ak = -1
	goto av
u:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dn
	Fn2482(m, b+4160, b+1376, b+1360)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(al)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aC
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dj
	Fn2168(m, b+4160, b+1344, f)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto g
ac:
	if k&4398046511104 == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	di = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	by = fP
	X = di
ax:
	if base.I32_wrap_i64(X) != 0 {
		bz = by
		Y = X
		goto A
	}
	goto e
aw:
	by = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	X = int64(uint64(k)>>43) & 255
	goto ax
at:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dv
	Fn2482(m, b+4160, b+1440, b+1424)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto g
h:
	bB = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bB
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = base.I64_extend_i32_u(P) & 255
	fR = *(*float64)(unsafe.Add(a, uint32(c)+3448))
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = fR
	if aM != 1 {
		goto ay
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dK
az:
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3456)) = uint8(cb)
	r = base.F64_add(fS, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+3448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = r
	if P&255 != 72 {
		goto aA
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto B
	}
	g = base.I32_trunc_sat_f64_u(r)
aB:
	if 2147483646 < uint32(g) {
		goto C
	}
	if base.F64_ne(r, base.F64_convert_i32_u(g)) != 0 {
		goto C
	}
	ao = base.I32_trunc_sat_f64_u(bB)
	Q = e + ao
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cc) <= uint32(g) {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cd) <= uint32(g) {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+ce+g<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto aC
	}
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3488)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(c)+3480)) = l
D:
	bE = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bE
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aO
	w = *(*float64)(unsafe.Add(a, uint32(c)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = w
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(D)
	if aO != 1 {
		goto aD
	}
	if D == 72 {
		goto aE
	}
	if D != 0 {
		goto aF
	}
	Fn3716(m, 42, 85048)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if B == 0 {
		goto aq
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aK
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aL
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aL
	Fn1775(m, b+4160, b+1328, b+1312, b+1296)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto h
af:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aI
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aJ
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aJ
	Fn1775(m, b+4160, b+1216, b+1200, b+1184)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto h
ae:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto E
	}
	C = base.I32_trunc_sat_f64_u(v)
aG:
	if 2147483646 < uint32(C) {
		goto F
	}
	if base.F64_ne(v, base.F64_convert_i32_u(C)) != 0 {
		goto F
	}
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aE
	Fn3793(m, base.I32_trunc_sat_f64_u(bA), C, b+1232)
	a = m.M
	goto h
E:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aH
	}
	am = 0
aI:
	C = am
	goto aG
aH:
	am = -1
	goto aI
F:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aG
	aH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aH
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aH
	Fn1775(m, b+4160, b+1280, b+1264, b+1248)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto h
ay:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dM
	Fn1525(m, b+1904, b+1168)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto az
G:
	*(*uint8)(unsafe.Add(a, uint32(c)+3488)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+3480)) = bD
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto D
	}
	Fn3745(m, l1)
	a = m.M
	goto D
j:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	fU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bD = fU
	aa = d1
	goto G
aA:
	if P&127 != 67 {
		goto aJ
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dW
	Fn1690(m, b+4160, b+1120, b+1104)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto j
B:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aK
	}
	an = 0
aL:
	g = an
	goto aB
aK:
	an = -1
	goto aL
C:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dS
	Fn2482(m, b+4160, b+1088, b+1072)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto j
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ao)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dO
	Fn2168(m, b+4160, b+1056, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto j
aC:
	if l&4398046511104 == 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	fT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bC = fT
	Z = dN
aN:
	if base.I32_wrap_i64(Z) != 0 {
		bD = bC
		aa = Z
		goto G
	}
	goto i
aM:
	bC = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	Z = int64(uint64(l)>>43) & 255
	goto aN
aJ:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d0
	Fn2482(m, b+4160, b+1152, b+1136)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto j
aD:
	if D == 0 {
		goto ap
	}
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aV
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aW
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aW
	Fn1775(m, b+4160, b+1040, b+1024, b+1008)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto d
aF:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aT
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aU
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	Fn1775(m, b+4160, b+928, b+912, b+896)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto d
aE:
	if base.F64_gt(w, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto H
	}
	E = base.I32_trunc_sat_f64_u(w)
aO:
	if 2147483646 < uint32(E) {
		goto I
	}
	if base.F64_ne(w, base.F64_convert_i32_u(E)) != 0 {
		goto I
	}
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aP
	Fn3793(m, base.I32_trunc_sat_f64_u(bE), E, b+944)
	a = m.M
	goto d
H:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aP
	}
	ap = 0
aQ:
	E = ap
	goto aO
aP:
	ap = -1
	goto aQ
I:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aR
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aS
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aS
	Fn1775(m, b+4160, b+992, b+976, b+960)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
c:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	m.G0 = b + 4176
	return
aR:
	Fn3716(m, 42, 85048)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn3716(m, 42, 85048)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn3716(m, 42, 85048)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aq = base.I32_wrap_i64(aX)
	if aq&-129 != 67 {
		goto aU
	}
	if F&127 == 67 {
		goto aV
	}
aU:
	if aq != F {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bF) == base.I32_trunc_sat_f64_u(ai) {
		goto w
	}
	goto c
aV:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eh
	cq = Fn3809(m, b+880, b+864)
	a = m.M
	if cq == 0 {
		goto c
	}
	goto w
ah:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = el
	Fn1525(m, b+1904, b+848)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ai
J:
	*(*uint8)(unsafe.Add(a, uint32(c)+3584)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+3576)) = bI
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto z
	}
	Fn3745(m, l1)
	a = m.M
	goto z
k:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	fY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bI = fY
	ac = eA
	goto J
aj:
	if R&127 != 67 {
		goto aW
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ev
	Fn1690(m, b+4160, b+800, b+784)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto k
x:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aX
	}
	ar = 0
aY:
	h = ar
	goto ak
aX:
	ar = -1
	goto aY
y:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = er
	Fn2482(m, b+4160, b+768, b+752)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto k
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(as)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aZ
	en = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = en
	Fn2168(m, b+4160, b+736, h)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto k
al:
	if n&4398046511104 == 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	em = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	fX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bH = fX
	ab = em
a0:
	if base.I32_wrap_i64(ab) != 0 {
		bI = bH
		ac = ab
		goto J
	}
	goto f
aZ:
	bH = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	ab = int64(uint64(n)>>43) & 255
	goto a0
aW:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ez
	Fn2482(m, b+4160, b+832, b+816)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto k
l:
	bK = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bK
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = base.I64_extend_i32_u(T) & 255
	fZ = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = fZ
	if a9 != 1 {
		goto a1
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eO
a2:
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(cG)
	t = base.F64_add(f0, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = t
	if T&255 != 72 {
		goto a3
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto K
	}
	i = base.I32_trunc_sat_f64_u(t)
a4:
	if 2147483646 < uint32(i) {
		goto L
	}
	if base.F64_ne(t, base.F64_convert_i32_u(i)) != 0 {
		goto L
	}
	av = base.I32_trunc_sat_f64_u(bK)
	U = e + av
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(cH) <= uint32(i) {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cI) <= uint32(i) {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+cJ+i<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto a5
	}
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3568)) = uint8(cK)
	*(*int64)(unsafe.Add(a, uint32(c)+3560)) = o
M:
	bN = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bN
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bb
	y = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = y
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(I)
	if bb != 1 {
		goto a6
	}
	if I == 72 {
		goto a7
	}
	if I != 0 {
		goto a8
	}
	Fn3716(m, 42, 85048)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if G == 0 {
		goto aT
	}
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a7
	a8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a8
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	Fn1775(m, b+4160, b+720, b+704, b+688)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto l
ao:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = a5
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a6
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	Fn1775(m, b+4160, b+608, b+592, b+576)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto l
an:
	if base.F64_gt(x, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto N
	}
	H = base.I32_trunc_sat_f64_u(x)
a9:
	if 2147483646 < uint32(H) {
		goto O
	}
	if base.F64_ne(x, base.F64_convert_i32_u(H)) != 0 {
		goto O
	}
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	Fn3793(m, base.I32_trunc_sat_f64_u(bJ), H, b+624)
	a = m.M
	goto l
N:
	if base.F64_gt(x, float64(0)) != 0 {
		goto ba
	}
	at = 0
bb:
	H = at
	goto a9
ba:
	at = -1
	goto bb
O:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a3
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a4
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a4
	Fn1775(m, b+4160, b+672, b+656, b+640)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto l
a1:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eQ
	Fn1525(m, b+1904, b+560)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto a2
P:
	*(*uint8)(unsafe.Add(a, uint32(c)+3568)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+3560)) = bM
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto M
	}
	Fn3745(m, l1)
	a = m.M
	goto M
n:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bM = f2
	ae = e5
	goto P
a3:
	if T&127 != 67 {
		goto bc
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e0
	Fn1690(m, b+4160, b+512, b+496)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto n
K:
	if base.F64_gt(t, float64(0)) != 0 {
		goto bd
	}
	au = 0
be:
	i = au
	goto a4
bd:
	au = -1
	goto be
L:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eW
	Fn2482(m, b+4160, b+480, b+464)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto n
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(av)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eS
	Fn2168(m, b+4160, b+448, i)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto n
a5:
	if o&4398046511104 == 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bL = f1
	ad = eR
bg:
	if base.I32_wrap_i64(ad) != 0 {
		bM = bL
		ae = ad
		goto P
	}
	goto m
bf:
	bL = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ad = int64(uint64(o)>>43) & 255
	goto bg
bc:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e4
	Fn2482(m, b+4160, b+544, b+528)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto n
o:
	bO = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bO
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(V) & 255
	f3 = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f3
	if bk != 1 {
		goto bh
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fj
bi:
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(cU)
	u = base.F64_add(f4, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = u
	if V&255 != 72 {
		goto bj
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	j = base.I32_trunc_sat_f64_u(u)
bk:
	if 2147483646 < uint32(j) {
		goto R
	}
	if base.F64_ne(u, base.F64_convert_i32_u(j)) != 0 {
		goto R
	}
	ay = base.I32_trunc_sat_f64_u(bO)
	W = e + ay
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(cV) <= uint32(j) {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(cW) <= uint32(j) {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+cX+j<<3)))
	if p == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(p) {
		goto bl
	}
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3552)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(c)+3544)) = p
S:
	bR = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bR
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bm
	z = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = z
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = base.I64_extend_i32_u(K)
	if bm != 1 {
		goto bm
	}
	if K == 72 {
		goto bn
	}
	if K != 0 {
		goto bo
	}
	Fn3716(m, 42, 85048)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	if I == 0 {
		goto aS
	}
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bi
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bj
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	Fn1775(m, b+4160, b+432, b+416, b+400)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto o
a8:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bg
	bh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bh
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	Fn1775(m, b+4160, b+320, b+304, b+288)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto o
a7:
	if base.F64_gt(y, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto T
	}
	J = base.I32_trunc_sat_f64_u(y)
bp:
	if 2147483646 < uint32(J) {
		goto U
	}
	if base.F64_ne(y, base.F64_convert_i32_u(J)) != 0 {
		goto U
	}
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bc
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn3793(m, base.I32_trunc_sat_f64_u(bN), J, b+336)
	a = m.M
	goto o
T:
	if base.F64_gt(y, float64(0)) != 0 {
		goto bq
	}
	aw = 0
br:
	J = aw
	goto bp
bq:
	aw = -1
	goto br
U:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = be
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bf
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	Fn1775(m, b+4160, b+384, b+368, b+352)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto o
bh:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fl
	Fn1525(m, b+1904, b+272)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto bi
V:
	*(*uint8)(unsafe.Add(a, uint32(c)+3552)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+3544)) = bQ
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto S
	}
	Fn3745(m, l1)
	a = m.M
	goto S
q:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bQ = f6
	ag = fA
	goto V
bj:
	if V&127 != 67 {
		goto bs
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fv
	Fn1690(m, b+4160, b+224, b+208)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto q
Q:
	if base.F64_gt(u, float64(0)) != 0 {
		goto bt
	}
	ax = 0
bu:
	j = ax
	goto bk
bt:
	ax = -1
	goto bu
R:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fr
	Fn2482(m, b+4160, b+192, b+176)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto q
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(ay)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fn
	Fn2168(m, b+4160, b+160, j)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto q
bl:
	if p&4398046511104 == 0 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	bP = f5
	af = fm
bw:
	if base.I32_wrap_i64(af) != 0 {
		bQ = bP
		ag = af
		goto V
	}
	goto p
bv:
	bP = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	af = int64(uint64(p)>>43) & 255
	goto bw
bs:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	Fn2482(m, b+4160, b+256, b+240)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto q
bm:
	if K == 0 {
		goto aR
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bt
	bu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bu
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn1775(m, b+4160, b+144, b+128, b+112)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
bo:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = br
	bs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bs
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fI
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn1775(m, b+4160, b+32, b+16, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
bn:
	if base.F64_gt(z, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto W
	}
	L = base.I32_trunc_sat_f64_u(z)
bx:
	if 2147483646 < uint32(L) {
		goto by
	}
	if base.F64_eq(z, base.F64_convert_i32_u(L)) != 0 {
		goto bz
	}
by:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bn
	bo = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bo
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	Fn1775(m, b+4160, b+96, b+80, b+64)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
W:
	if base.F64_gt(z, float64(0)) != 0 {
		goto bA
	}
	az = 0
bB:
	L = az
	goto bx
bA:
	az = -1
	goto bB
bz:
	bp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	Fn3793(m, base.I32_trunc_sat_f64_u(bR), L, b+48)
	a = m.M
	goto b
}
func Fn1389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bm, b, bn, bo, j, V, W, bp, bq, br, bs, X, Y, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, Z, bC, bD, o, p, q, bE, bF, bG, bH int32
	var e, d, r, aa, k, ab, bI, ac, s, ad, l, ae, bJ, af, ag, ah int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ai, bU, t, aj, bV, u int32
	var v, w, ak, al, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, am, ce, an, ao, cf, x, y, z, cg, ch int32
	var ci, ap, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aq, ct, ar, as int32
	var cu, A, B, C, cv, at, au, cw, cx, cy, cz, cA, cB, cC, av, cD int32
	var cE, D, E, F, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, G, H int32
	var I, cP, cQ, cR, cS, cT, aw, ax, cU, cV, J, K, L, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, ay, c7, az, aA, c8, N, O, P int32
	var c9 int32
	var c, aB, aC, da, db, aD, aE, dc, dd, de, df, aF, aG, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, aH, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, Q, dX, dY, dZ, d0, d1, aI int64
	var aJ, d2, d3, d4, d5, aK, aL, d6, d7, d8, d9, ea, eb, ec, aM, ed int64
	var ee, ef, eg, g, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, aN, aO, n, ez, eA, eB, aP, eC, eD, eE int64
	var eF, aQ, eG, eH, eI, eJ, eK, eL, aR, aS, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, aT, fe, ff, fg, aU, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, aV, fr, fs, ft, fu, fv, fw, fx, fy, fz, aW int64
	var fA, fB, fC, fD, h, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, aX, aY, aZ, fY, fZ, f0, f1 int64
	var f2, f3, f4, i, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, a0, a1, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, a2, a3, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, a4, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, a5, ht int64
	var hu, hv, a6, hw, hx, hy, hz, hA, hB, hC, hD int64
	var a7, a8, a9, hE, hF, ba, hG, bb, R, f, bc, S, T, bd, be, hH float64
	var hI, hJ, hK, bf, bg, bh, bi, hL, hM, hN, bj, bk, hO, hP, hQ, hR float64
	var bl, U, hS, hT, hU, hV, hW, hX float64
	bm = m.G0
	b = bm - 4592
	m.G0 = b
	if 33030144 <= uint32(b+2528) {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+2528)) < 131073 {
		goto l
	}
	Fn1438(m, b+2528)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aC = aB & 4294967295
	j = base.I32_wrap_i64(aB)
	V = j & -129
	if V != 67 {
		goto w
	}
	da = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = db
	W = 0
	bp = Fn3808(m, b+1952, W, W)
	a = m.M
	if bp != 0 {
		goto c
	}
	a7 = base.F64_convert_i32_u(l2)
	if (base.I32_wrap_i64(aC)|128)&255 == 195 {
		a8 = a7
		goto m
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aD
	aE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aE
	dc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	Fn1776(m, b+2512, b+288, b+272)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a9 = a7
x:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	Fn1721(m, b+2496, b+256, b+240)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	Fn3828(m, b+2480, b+224, 122232, 1380680)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = X + base.I32_trunc_sat_f64_u(a9)
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dp
	Fn1381(m, l6, bt, b+208, b+192, b+176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bv == 0 {
		goto y
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dt
	Fn1570(m, b+2464, b+160, 5712, b+144, 1380752, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dx
	Fn1570(m, b+2448, b+128, 144488, b+112, 1380824, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	Fn3828(m, b+2416, b+96, 88496, 1380896)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+2440))
	if bz == 0 {
		goto z
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	Fn1570(m, b+2400, b+80, 88496, b+64, 1380968, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = X + bB
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[85]))))
	hE = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aH
	dG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	Fn1570(m, b+4576, b+48, 88368, b+32, 1381040, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD == 0 {
		goto A
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dM
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto n
	}
	if p&2147483519 == 67 {
		goto n
	}
	hF = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hF) != 0) != 0 {
		q = o
		goto B
	}
n:
	q = b
B:
	dN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dO
b:
	m.G0 = b + 4592
	return
a:
	return
C:
	Fn3716(m, 42, 85048)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if base.F64_eq(ba, float64(0)) != 0 {
		goto d
	}
	if aC != 7 {
		goto D
	}
	hG = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(hG) == 0 {
		goto d
	}
D:
	dV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dW
	Fn3828(m, b+2512, b+1936, 86176, 1381112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	d = e + l2
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Q
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dX
	aa = e + r
	R = *(*float64)(unsafe.Add(a, uint32(aa)+1672))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = R
	f = base.F64_convert_i32_u(l2)
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if Q != 1 {
		goto E
	}
	if k != 1 {
		goto e
	}
	if base.F64_eq(bc, R) != 0 {
		goto f
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	s = ac
	S = base.F64_convert_i32_u(ac)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = S
	aI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aI
	ad = e + s
	T = *(*float64)(unsafe.Add(a, uint32(ad)+376))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = T
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if aJ != 1 {
		goto G
	}
	if l != 1 {
		goto g
	}
	if base.F64_eq(bd, T) != 0 {
		goto h
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = af
	be = base.F64_convert_i32_u(af)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = be
	aK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aK
	ah = e + ag
	hH = *(*float64)(unsafe.Add(a, uint32(ah)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hH
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aL
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aL
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d8
	bK = Fn3826(m, b+1472, b+1456)
	a = m.M
	if bK == 0 {
		goto I
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ea
	Fn3828(m, b+2480, b+1440, 88368, 1381688)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ec
	Fn1383(m, b+4576, bM, b+1424)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	hI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	ed = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	Fn1266(m, b+4576, bO, b+1408)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eg
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[88]))
	bS = Fn3696(m, bQ, 6)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = bS + bT
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 531
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eo
	Fn1389(m, b+4576, b+1392, l2, b+1376, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eq
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(t)
	aj = e + t
	*(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[86]))) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[85]))) = uint8(aM)
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto J
	}
	Fn3745(m, t)
	a = m.M
J:
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bV == 0 {
		goto K
	}
	er = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eu
	u = b + 1296
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto p
	}
	if v&2147483519 == 67 {
		goto p
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hJ) != 0) != 0 {
		w = u
		goto L
	}
p:
	w = b + 1280
L:
	ev = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	goto b
M:
	dR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dS
	Fn1907(m, b+2240, b+1984)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dU
	bG = Fn3808(m, b+1968, 26712, 6)
	a = m.M
	ba = base.F64_convert_i32_s(bG)
	goto o
z:
	Fn3716(m, 42, 85048)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn3716(m, 42, 85048)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = base.F64_convert_i32_u(base.B2i32(2 < uint32(j&-5)) & base.B2i32(V != 67))
	goto o
N:
	if j == 33 {
		goto M
	}
	goto c
m:
	de = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = df
	a9 = a8
	goto x
w:
	switch j + -1 {
	case 0, 3:
	case 1, 2:
		goto c
	default:
		goto N
	}
	a8 = base.F64_convert_i32_u(l2)
	goto m
A:
	dP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dQ
	goto b
f:
	g7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ha
	Fn3828(m, b+2464, b+1888, 122232, 1381184)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	hb = *(*int64)(unsafe.Add(a, uint32(l6)))
	hc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hb
	he = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hg
	Fn1262(m, b+4576, cY, b+1872, b+1856, b+1840)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = hh
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a4
	hi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hk
	Fn1384(m, b+4576, b+1824, b+1808)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if c1 == 0 {
		goto C
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ho
	Fn1570(m, b+2448, b+1792, 5712, b+1776, 1381256, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	hp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hq
	Fn3828(m, b+2416, b+1760, 88368, 1381328)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hs
	Fn1383(m, l5, c4, b+1744)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = f
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = e + c6
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[85]))))
	hV = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a5
	ht = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	hu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a5
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ht
	Fn1570(m, b+2352, b+1728, 88368, b+1712, 1381400, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = e + az
	hW = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[86]))) = hW
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[85]))) = uint8(a6)
	if uint32(base.I32_wrap_i64(a6)) < 3 {
		goto O
	}
	Fn3745(m, az)
	a = m.M
O:
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c8 == 0 {
		goto P
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hz
	N = b + 1696
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O < 6 {
		goto q
	}
	if O&2147483519 == 67 {
		goto q
	}
	hX = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hX) != 0) != 0 {
		P = N
		goto Q
	}
q:
	P = b + 1680
Q:
	hA = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hB
	goto b
h:
	gG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gJ
	Fn3828(m, b+2464, b+1632, 122232, 1381472)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	gK = *(*int64)(unsafe.Add(a, uint32(l6)))
	gL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gK
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gP
	Fn1301(m, b+4576, cQ, b+1616, b+1600, b+1584)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = gR
	cS = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if cS == 0 {
		goto R
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gV
	Fn1570(m, b+2448, b+1568, 5712, b+1552, 1381544, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a2
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(aw)
	ax = e + aw
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[85]))))
	hT = *(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a3
	gW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	gX = *(*int64)(unsafe.Add(a, uint32(l6)))
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gW
	Fn1570(m, b+2384, b+1536, 88368, b+1520, 1381616, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cV == 0 {
		goto S
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g2
	J = b + 1504
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto r
	}
	if K&2147483519 == 67 {
		goto r
	}
	hU = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hU) != 0) != 0 {
		L = J
		goto T
	}
r:
	L = b + 1488
T:
	g3 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g4
	goto b
d:
	if j != 33 {
		goto U
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gr
	Fn1907(m, b+2016, b+416)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gt
	cH = Fn3808(m, b+400, 26696, 8)
	a = m.M
	U = base.F64_convert_i32_s(cH)
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = U
	if base.F64_eq(U, float64(0)) != 0 {
		goto W
	}
	cI = *(*int32)(unsafe.Add(a, _consts[7]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+l2)))
	gu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gx
	Fn825(m, b+4576, cJ, b+384, b+368)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
W:
	if j != 5 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(l2)
	cL = *(*int32)(unsafe.Add(a, _consts[7]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+l2)))
	gy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gB
	Fn826(m, b+4576, cM, b+352, b+336)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
X:
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cO == 0 {
		goto Y
	}
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gD
	G = b + 320
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H < 6 {
		goto s
	}
	if H&2147483519 == 67 {
		goto s
	}
	hS = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hS) != 0) != 0 {
		I = G
		goto Z
	}
s:
	I = b + 304
Z:
	gE = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gF
	goto b
E:
	ab = base.I32_wrap_i64(Q)
	if ab&-129 != 67 {
		goto aa
	}
	if k&127 == 67 {
		goto ab
	}
aa:
	if ab != k {
		s = r
		S = bb
		goto F
	}
	if base.I32_trunc_sat_f64_u(bc) != base.I32_trunc_sat_f64_u(R) {
		goto e
	}
	goto f
ab:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d1
	bI = Fn3809(m, b+1920, b+1904)
	a = m.M
	if bI != 0 {
		goto f
	}
	goto e
G:
	ae = base.I32_wrap_i64(aJ)
	if ae&-129 != 67 {
		goto ac
	}
	if l&127 == 67 {
		goto ad
	}
ac:
	if ae != l {
		ag = s
		be = S
		goto H
	}
	if base.I32_trunc_sat_f64_u(bd) != base.I32_trunc_sat_f64_u(T) {
		goto g
	}
	goto h
ad:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d5
	bJ = Fn3809(m, b+1664, b+1648)
	a = m.M
	if bJ != 0 {
		goto h
	}
	goto g
I:
	aN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aN
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ak)
	al = e + ak
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	hK = *(*float64)(unsafe.Add(a, uint32(al)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = hK
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eB
	Fn2475(m, b+2176, b+1264, b+1248, b+1232)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(aP+-1) {
		goto ae
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	eI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eL
	Fn3828(m, b+2432, b+1168, 122232, 1381760)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aR
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aS
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	eM = *(*int64)(unsafe.Add(a, uint32(l6)))
	eN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eM
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	eR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eQ
	Fn1380(m, b+4576, b2, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = eT
	b4 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if b4 == 0 {
		goto af
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eX
	Fn1570(m, b+2416, b+1088, 5712, b+1072, 1381832, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e1
	Fn1570(m, b+2400, b+1056, 144488, b+1040, 1381904, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e5
	Fn3828(m, b+2368, b+1024, 88496, 1381976)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	if b8 == 0 {
		goto ag
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e9
	Fn1570(m, b+2352, b+1008, 88496, b+992, 1382048, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fb
	Fn3828(m, b+2320, b+976, 88368, 1382120)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fd
	Fn1383(m, l5, cb, b+960)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	am = e + cd
	hL = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = hL
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aT
	fe = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aT
	Fn1570(m, b+4576, b+944, 88368, b+928, 1382192, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = e + an
	hM = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[86]))) = hM
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[85]))) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < 3 {
		goto ah
	}
	Fn3745(m, an)
	a = m.M
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf == 0 {
		goto ai
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fk
	x = b + 912
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto t
	}
	if y&2147483519 == 67 {
		goto t
	}
	hN = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hN) != 0) != 0 {
		z = x
		goto aj
	}
t:
	z = b + 896
aj:
	fl = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto b
K:
	ex = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ey
	goto b
k:
	fp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fq
	Fn3828(m, b+4576, b+880, 47120, 1382264)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aV
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fr
	ap = base.I32_wrap_i64(aV)
	if ap != 33 {
		goto ak
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ft
	Fn1907(m, b+2112, b+864)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fv
	cj = Fn3808(m, b+848, 26696, 8)
	a = m.M
	bk = base.F64_convert_i32_s(cj)
al:
	if base.F64_eq(bk, float64(0)) != 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = f
	fw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fx
	Fn3828(m, b+2464, b+592, 88368, 1382336)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fz
	Fn1383(m, b+4576, cl, b+576)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	fC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fD
	Fn1052(m, b+2416, cn, b+560)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[88]))
	cr = Fn3696(m, cp, 6)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = cr + cs
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aq))) = cq + 531
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fL
	Fn1389(m, b+4576, b+544, l2, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = e + ar
	*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[85]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[86]))) = hO
	if uint32(base.I32_wrap_i64(aW)) < 3 {
		goto an
	}
	Fn3745(m, ar)
	a = m.M
an:
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu == 0 {
		goto ao
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fR
	A = b + 448
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto u
	}
	if B&2147483519 == 67 {
		goto u
	}
	hP = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hP) != 0) != 0 {
		C = A
		goto ap
	}
u:
	C = b + 432
ap:
	fS = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fT
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	eE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eF
	Fn378(m, b+2144, bY, b+1200)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(aQ+-1) {
		goto aq
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto j
	}
	goto k
ae:
	if aP == 0 {
		goto i
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eD
	bX = Fn3702(m, b+1216)
	a = m.M
	if bX != 0 {
		goto j
	}
	goto i
aq:
	if aQ == 0 {
		goto k
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eH
	b0 = Fn3702(m, b+1184)
	a = m.M
	if b0 == 0 {
		goto k
	}
	goto j
ag:
	Fn3716(m, 42, 85048)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn3716(m, 42, 85048)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto b
ak:
	if ap == 6 {
		goto ar
	}
	bj = float64(0)
as:
	bk = bj
	goto al
ar:
	bj = float64(1)
	goto as
am:
	fW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fX
	Fn3828(m, b+4576, b+832, 86176, 1382408)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aY
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	au = e + at
	hQ = *(*float64)(unsafe.Add(a, uint32(au)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = hQ
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(au)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aZ
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fY
	cw = Fn3826(m, b+816, b+800)
	a = m.M
	if cw == 0 {
		goto at
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = f
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f4
	Fn1382(m, b+2432, cx, b+784, b+768)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[88]))
	cB = Fn3696(m, cz, 6)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, _consts[7]))
	av = cB + cC
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(av))) = cA + 531
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f7
	gb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gc
	Fn1389(m, b+2416, b+752, l2, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cE == 0 {
		goto au
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gg
	D = b + 656
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto v
	}
	if E&2147483519 == 67 {
		goto v
	}
	hR = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hR) != 0) != 0 {
		F = D
		goto av
	}
v:
	F = b + 640
av:
	gh = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gi
	goto b
ao:
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fV
	goto b
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	gl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gp
	Fn824(m, b+4576, cF, b+624, b+608)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto d
au:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gk
	goto b
U:
	if j == 6 {
		goto aw
	}
	bl = float64(0)
ax:
	U = bl
	goto V
aw:
	bl = float64(1)
	goto ax
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
R:
	Fn3716(m, 42, 85048)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	g5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g6
	goto b
P:
	hC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hD
	goto b
}
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var br, b, bs, bt, f, ad, ae, bu, bv, bw, g, c, r, af, n, ag int32
	var bx, ah, s, ai, o, aj, by, bz, ak, al, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, am, bK, t, an, bL, u, v, w, ao, ap, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, aq, ar, bX, x, y, z, bY int32
	var as, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, at, b9, au, av, ca int32
	var A, B, C, cb, aw, ax, cc, cd, ce, cf, cg, ch, ci, ay, cj, ck int32
	var D, E, F, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, G, H, I int32
	var cv, cw, cx, J, cy, cz, cA, cB, K, L, N, cC, cD, cE, O, cF int32
	var cG, cH, cI, cJ, cK, az, aA, cL, P, Q, R, cM, cN, cO, cP, cQ int32
	var cR, S, T, U int32
	var d, aB, cS, cT, cU, cV, cW, cX, cY, cZ, aC, V, c0, c1, c2, c3 int64
	var c4, aD, aE, c5, c6, c7, c8, aF, c9, da, db, dc, dd, de, df, aG int64
	var dg, dh, di, dj, h, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, aH, dy, dz, dA, dB, dC, dD, dE, dF, aI, aJ, p, dG int64
	var dH, dI, aK, dJ, dK, dL, dM, aL, dN, dO, dP, dQ, dR, dS, aM, dT int64
	var dU, dV, dW, dX, dY, aN, aO, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, aP, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, aQ, ej, ek, el int64
	var em, en, eo, ep, eq, er, aR, es, et, eu, ev, i, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, aS, aT, aU, aV, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, j, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, fC, aW, aX, fD, fE, fF, fG, fH, fI, aY, aZ int64
	var fJ, fK, fL, fM, a0, a1, fN, fO, W, fP, fQ, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int64
	var a2, a3, gc, gd, X, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, gu, gv, a4, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, gG, gH, k, gI, gJ, q, gK, gL, gM, a5, a6, gN, gO, gP, gQ int64
	var a7, a8, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, g7, g8 int64
	var a9, g9, e, ba, Y, bb, bc, Z, bd, ha, hb, hc, hd, be, bf, bg float64
	var bh, bi, bj, he, hf, bk, aa, hg, hh, hi, hj, bl, ab, hk, bm, bn float64
	var hl, hm, bo, bp, hn, ho, l, bq, ac, hp, hq float64
	br = m.G0
	b = br - 4464
	m.G0 = b
	if 33030144 <= uint32(b+2400) {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bs-(b+2400)) < 131073 {
		goto q
	}
	Fn1438(m, b+2400)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	aB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	f = base.I32_wrap_i64(aB)
	ad = f & -129
	if ad != 67 {
		goto E
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cT
	ae = 0
	bu = Fn3808(m, b+1888, ae, ae)
	a = m.M
	if bu != 0 {
		goto c
	}
F:
	gE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gH
	Fn2492(m, b+4448, b+192, b+176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	if 1 < uint64(k+-1) {
		goto G
	}
	bq = float64(0)
	if base.F64_gt(l, bq)|base.F64_lt(l, bq) != 1 {
		goto d
	}
	q = k
	ac = l
r:
	*(*float64)(unsafe.Add(a, uint32(l5))) = ac
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = q
	gK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gM
	if uint32(f) < 6 {
		goto e
	}
	hp = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hp) == 0) != 0 {
		goto e
	}
	if f|128 == 195 {
		goto e
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a5
	a6 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = a6
	gN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	Fn1776(m, b+2352, b+144, b+128)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
H:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a7
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gS
	Fn1721(m, b+2336, b+112, b+96)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g0
	Fn1387(m, b+2320, l2, b+80, b+64, b+48, b+32)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cR == 0 {
		goto I
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g4
	S = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T < 6 {
		goto s
	}
	if T&2147483519 == 67 {
		goto s
	}
	hq = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.B2i32(T != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hq) != 0) != 0 {
		U = S
		goto J
	}
s:
	U = b
J:
	g5 = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g6
b:
	m.G0 = b + 4464
	return
a:
	return
t:
	if base.F64_eq(a9, float64(0)) != 0 {
		goto f
	}
	if aB&4294967295 != 7 {
		goto K
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(g9) == 0 {
		goto f
	}
K:
	cY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cZ
	Fn3828(m, b+2384, b+1872, 86176, 1382840)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	c = g + l2
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = ba
	aC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aC
	V = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = V
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c0
	af = g + r
	Y = *(*float64)(unsafe.Add(a, uint32(af)+1672))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Y
	bb = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if V != 1 {
		goto L
	}
	if n != 1 {
		goto g
	}
	if base.F64_eq(bb, Y) != 0 {
		goto h
	}
g:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	s = ah
	bc = base.F64_convert_i32_u(ah)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = bc
	aD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aD
	ai = g + s
	Z = *(*float64)(unsafe.Add(a, uint32(ai)+376))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if aE != 1 {
		goto N
	}
	if o != 1 {
		goto i
	}
	if base.F64_eq(bd, Z) != 0 {
		goto j
	}
i:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = bz
O:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	al = g + ak
	ha = *(*float64)(unsafe.Add(a, uint32(al)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = ha
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(al)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aF
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aF
	db = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = db
	bA = Fn3826(m, b+1376, b+1360)
	a = m.M
	if bA == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e
	dc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dd
	Fn3828(m, b+2352, b+1344, 88368, 1383272)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	de = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = df
	Fn1383(m, b+4448, bC, b+1328)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e
	hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dh
	Fn1266(m, b+4448, bE, b+1312)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = dj
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[88]))
	bI = Fn3696(m, bG, 6)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, _consts[7]))
	am = bI + bJ
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(am))) = bH + 533
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dv
	Fn1391(m, b+4448, b+1296, l2, b+1280, b+1264, b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = dx
	aH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aH
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(t)
	an = g + t
	*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[85]))) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(an)+uint32(_consts[86]))) = hb
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto Q
	}
	Fn3745(m, t)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL == 0 {
		goto R
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dB
	u = b + 1168
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto u
	}
	if v&2147483519 == 67 {
		goto u
	}
	hc = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hc) != 0) != 0 {
		w = u
		goto S
	}
u:
	w = b + 1152
S:
	dC = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
	goto b
T:
	cU = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cV
	Fn1907(m, b+2192, b+1920)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cX
	bv = Fn3808(m, b+1904, 26712, 6)
	a = m.M
	a9 = base.F64_convert_i32_s(bv)
	goto t
c:
	a9 = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(ad != 67))
	goto t
E:
	switch f + -1 {
	case 0, 3:
		goto F
	case 1, 2:
		goto c
	default:
	}
	if f == 33 {
		goto T
	}
	goto c
h:
	f8 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f9
	Fn3828(m, b+2368, b+1824, 87736, 1382912)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if cD != 7 {
		goto U
	}
	hm = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(hm) == 0 {
		O = l7
		goto V
	}
U:
	ga = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gb
	Fn3828(m, b+2336, b+1808, 87736, 1382984)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	O = b + 2336
V:
	a2 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a3
	gc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a2
	Fn2492(m, b+4448, b+1792, b+1776)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = X
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ge
	if 1 < uint64(X+-1) {
		goto W
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto k
	}
v:
	gh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gi
	Fn3828(m, b+2288, b+1744, 88368, 1383056)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gk
	Fn1383(m, l5, cI, b+1728)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(l6)))
	gm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gl
	gq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gt
	Fn1268(m, b+4448, l2, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = gv
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = g + az
	hn = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[86]))) = hn
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[85]))) = uint8(a4)
	if uint32(base.I32_wrap_i64(a4)) < 3 {
		goto X
	}
	Fn3745(m, az)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL == 0 {
		goto Y
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gz
	P = b + 1648
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q < 6 {
		goto w
	}
	if Q&2147483519 == 67 {
		goto w
	}
	ho = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.B2i32(Q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ho) != 0) != 0 {
		R = P
		goto Z
	}
w:
	R = b + 1632
Z:
	gA = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gB
	goto b
j:
	fH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fI
	Fn3828(m, b+2368, b+1584, 87736, 1383128)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aY
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aY
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fK
	cw = Fn3826(m, b+1568, b+1552)
	a = m.M
	if cw != 0 {
		J = l7
		goto aa
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fM
	Fn3828(m, b+2336, b+1536, 87736, 1383200)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	J = b + 2336
aa:
	a0 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a1
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a0
	Fn2492(m, b+4448, b+1520, b+1504)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = W
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fP
	if 1 < uint64(W+-1) {
		goto ab
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto l
	}
x:
	fS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fZ
	Fn790(m, b+2320, l2, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cB == 0 {
		goto ac
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f3
	K = b + 1408
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L < 6 {
		goto y
	}
	if L&2147483519 == 67 {
		goto y
	}
	hl = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hl) != 0) != 0 {
		N = K
		goto ad
	}
y:
	N = b + 1392
ad:
	f4 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f5
	goto b
f:
	if f != 33 {
		goto ae
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fs
	Fn1907(m, b+1952, b+320)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fu
	cn = Fn3808(m, b+304, 26696, 8)
	a = m.M
	ab = base.F64_convert_i32_s(cn)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ab
	if base.F64_eq(ab, float64(0)) != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(l2)
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	cp = *(*int32)(unsafe.Add(a, uint32(co+l2)))
	fv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fy
	Fn825(m, b+4448, cp, b+288, b+272)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
ag:
	if f != 5 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(l2)
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+l2)))
	fz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fC
	Fn826(m, b+4448, cs, b+256, b+240)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
ah:
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu == 0 {
		goto ai
	}
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aW
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fE
	G = b + 224
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H < 6 {
		goto z
	}
	if H&2147483519 == 67 {
		goto z
	}
	hk = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hk) != 0) != 0 {
		I = G
		goto aj
	}
z:
	I = b + 208
aj:
	fF = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	goto b
L:
	ag = base.I32_wrap_i64(V)
	if ag&-129 != 67 {
		goto ak
	}
	if n&127 == 67 {
		goto al
	}
ak:
	if ag != n {
		s = r
		bc = ba
		goto M
	}
	if base.I32_trunc_sat_f64_u(bb) != base.I32_trunc_sat_f64_u(Y) {
		goto g
	}
	goto h
al:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c4
	bx = Fn3809(m, b+1856, b+1840)
	a = m.M
	if bx != 0 {
		goto h
	}
	goto g
N:
	aj = base.I32_wrap_i64(aE)
	if aj&-129 != 67 {
		goto am
	}
	if o&127 == 67 {
		goto an
	}
am:
	if aj != o {
		ak = s
		goto O
	}
	if base.I32_trunc_sat_f64_u(bd) != base.I32_trunc_sat_f64_u(Z) {
		goto i
	}
	goto j
an:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c8
	by = Fn3809(m, b+1616, b+1600)
	a = m.M
	if by != 0 {
		goto j
	}
	goto i
P:
	aI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aI
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(ao)
	ap = g + ao
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	hd = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = hd
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dI
	Fn2475(m, b+2112, b+1136, b+1120, b+1104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(aK+-1) {
		goto ao
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		goto m
	}
n:
	dP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dS
	Fn2492(m, b+2336, b+1040, b+1024)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(aM+-1) {
		goto ap
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto o
	}
A:
	dV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dW
	Fn3828(m, b+2288, b+992, 88368, 1383344)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dY
	Fn1383(m, l5, bU, b+976)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aN
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aO
	dZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	d0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dZ
	d3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aN
	Fn1388(m, b+4448, l2, b+960, b+944, b+928, b+912, b+896)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = d8
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = g + aq
	he = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(ar)+uint32(_consts[86]))) = he
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[85]))) = uint8(aP)
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto aq
	}
	Fn3745(m, aq)
	a = m.M
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX == 0 {
		goto ar
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ec
	x = b + 880
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto B
	}
	if y&2147483519 == 67 {
		goto B
	}
	hf = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hf) != 0) != 0 {
		z = x
		goto as
	}
B:
	z = b + 864
as:
	ed = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ee
	goto b
R:
	dE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	goto b
p:
	eh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ei
	Fn3828(m, b+4448, b+848, 47120, 1383416)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aQ
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ej
	as = base.I32_wrap_i64(aQ)
	if as != 33 {
		goto at
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = el
	Fn1907(m, b+2048, b+832)
	a = m.M
	em = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = en
	bZ = Fn3808(m, b+816, 26696, 8)
	a = m.M
	aa = base.F64_convert_i32_s(bZ)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aa
	if base.F64_eq(aa, float64(0)) != 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	eo = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ep
	Fn3828(m, b+2336, b+528, 88368, 1383488)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = er
	Fn1383(m, b+4448, b1, b+512)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	es = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = et
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ev
	Fn1052(m, b+2240, b3, b+496)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[88]))
	b7 = Fn3696(m, b5, 6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	at = b7 + b8
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(at))) = b6 + 533
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eH
	Fn1391(m, b+4448, b+480, l2, b+464, b+448, b+432, b+416, b+400, b+384, b+368)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eJ
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = g + au
	*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[85]))) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(av)+uint32(_consts[86]))) = hg
	if uint32(base.I32_wrap_i64(aR)) < 3 {
		goto aw
	}
	Fn3745(m, au)
	a = m.M
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ca == 0 {
		goto ax
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eN
	A = b + 352
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto C
	}
	if B&2147483519 == 67 {
		goto C
	}
	hh = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hh) != 0) != 0 {
		C = A
		goto ay
	}
C:
	C = b + 336
ay:
	eO = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eP
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = e
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dM
	Fn378(m, b+2080, bO, b+1072)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(aL+-1) {
		goto az
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto n
	}
	goto p
ao:
	if aK == 0 {
		goto m
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dK
	bN = Fn3702(m, b+1088)
	a = m.M
	if bN != 0 {
		goto n
	}
	goto m
az:
	if aL == 0 {
		goto p
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dO
	bQ = Fn3702(m, b+1056)
	a = m.M
	if bQ == 0 {
		goto p
	}
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	goto A
ap:
	if aM == 0 {
		goto o
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dU
	bS = Fn3702(m, b+1008)
	a = m.M
	if bS != 0 {
		goto A
	}
	goto o
ar:
	ef = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
	goto b
at:
	if as == 6 {
		goto aA
	}
	bk = float64(0)
aB:
	aa = bk
	goto au
aA:
	bk = float64(1)
	goto aB
av:
	eS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eT
	Fn3828(m, b+4448, b+800, 86176, 1383560)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aw)
	aU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aU
	ax = g + aw
	hi = *(*float64)(unsafe.Add(a, uint32(ax)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = hi
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aV
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eU
	cc = Fn3826(m, b+784, b+768)
	a = m.M
	if cc == 0 {
		goto aC
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eY
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e2
	Fn1382(m, b+2272, cd, b+752, b+736)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[88]))
	ch = Fn3696(m, cf, 6)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = ch + ci
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 533
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fe
	Fn1391(m, b+2240, b+720, l2, b+704, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck == 0 {
		goto aD
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fi
	D = b + 592
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto D
	}
	if E&2147483519 == 67 {
		goto D
	}
	hj = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hj) != 0) != 0 {
		F = D
		goto aE
	}
D:
	F = b + 576
aE:
	fj = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fk
	goto b
ax:
	eQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR
	goto b
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	fn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fq
	Fn824(m, b+4448, cl, b+560, b+544)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto f
aD:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto b
ae:
	if f == 6 {
		goto aF
	}
	bl = float64(0)
aG:
	ab = bl
	goto af
aF:
	bl = float64(1)
	goto aG
ai:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	goto x
ab:
	if W == 0 {
		goto l
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fR
	cz = Fn3702(m, b+1488)
	a = m.M
	if cz != 0 {
		goto x
	}
	goto l
ac:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f7
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	goto v
W:
	if X == 0 {
		goto k
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gg
	cG = Fn3702(m, b+1760)
	a = m.M
	if cG != 0 {
		goto v
	}
	goto k
Y:
	gC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gD
	goto b
d:
	q = 7
	ac = float64(0)
	goto r
G:
	if k == 0 {
		goto d
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gJ
	cN = Fn3702(m, b+160)
	a = m.M
	if cN != 0 {
		q = k
		ac = l
		goto r
	}
	goto d
e:
	gP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gQ
	goto H
I:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	goto b
}
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gk, b, gl, ch, gm, o, g, gn, gp, ci, al, a6, cj, w, am, a7 int32
	var ck, cl, cm, cn, a8, co, a9, J, cp, cq, cr, cs, an, ba, K, ct int32
	var cu, cv, bb, bc, cw, cx, cy, cz, cA, gq, gr, gs, gt, cB, ao, gu int32
	var ap, aq, cC, cD, cE, L, bd, cF, cG, be, bf, cH, cI, cJ, cK, cL int32
	var bg, gv, ar, gw, gx, gy, gz, c, as, bh, cM, x, bi, cN, cO, cP int32
	var cQ, bj, cR, bk, N, cS, cT, cU, cV, at, bl, O, cW, cX, cY, bm int32
	var bn, cZ, c0, c1, c2, c3, gA, gB, gC, gD, gE, gF, au, bo, c4, y int32
	var av, bp, c5, c6, c7, c8, bq, c9, br, P, da, db, dc, dd, aw, bs int32
	var Q, de, df, dg, bt, bu, dh, di, dj, dk, dl, bv, ax, dm, dn, gG int32
	var do, ay, bw, gH, dp, bx, dq, dr, R, ds, dt, p, du, h, z, az int32
	var gI, by, S, dv, dw, dx, dy, aA, dz, gJ, gK, dA, dB, T, bz, gL int32
	var dC, gM, dD, dE, gN, dF, aB, gO, bA, bB, aC, dG, dH, gP, aD, bC int32
	var aE, gQ, dI, U, dJ, dK, gR, dL, dM, gS, dN, bD, gT, gU, dO, bE int32
	var dP, dQ, V, dR, gV, gW, bF, bG, bH, gX, dS, gY, A, gZ, dT, g0 int32
	var g1, aF, dU, g2, g3, dV, dW, dX, dY, dZ, aG, g4, bI, bJ, g5, d0 int32
	var d1, g6, d2, d3, g7, d4, d5, g8, d6, d7, d8, bK, aH, d9, ea, g9 int32
	var eb, aI, bL, ha, ec, bM, ed, ee, W, ef, eg, q, eh, B, aJ, hb int32
	var bN, X, ei, ej, ek, el, aK, em, hc, hd, en, eo, Y, bO, he, ep int32
	var hf, eq, er, hg, es, aL, hh, bP, bQ, aM, et, eu, hi, aN, bR, aO int32
	var hj, ev, Z, ew, ex, hk, ey, ez, hl, eA, bS, hm, hn, eB, bT, eC int32
	var eD, aa, eE, ho, hp, bU, bV, bW, hq, eF, hr, C, hs, eG, ht, hu int32
	var aP, eH, hv, hw, eI, eJ, eK, eL, eM, aQ, hx, bX, bY, hy, eN, eO int32
	var hz, eP, eQ, hA, eR, eS, hB, eT, eU, d, bZ, hC, hD, hE, b0, aR int32
	var eV, eW, hF, eX, aS, b1, hG, eY, b2, eZ, e0, ab, e1, e2, r, i int32
	var D, aT, hH, b3, ac, e3, e4, e5, e6, aU, e7, hI, hJ, e8, e9, ad int32
	var b4, hK, fa, hL, fb, fc, hM, fd, aV, hN, b5, b6, aW, fe, ff, hO int32
	var aX, b7, aY, hP, fg, ae, fh, fi, hQ, fj, fk, hR, fl, b8, hS, hT int32
	var fm, b9, fn, fo, af, fp, hU, hV, ca, cb, cc, hW, fq, hX, E, hY int32
	var fr, fs, ft, hZ, h0, aZ, fu, h1, h2, fv, fw, fx, fy, fz, fA, a0 int32
	var h3, cd, ce, h4, fB, fC, h5, fD, fE, h6, fF, fG, h7, f int32
	var a1, h8, a2, fH, fI, h9, fJ, fK, k, a3, ia, s, fL, a4, F, j float64
	var fM, fN, l, fO, fP, ib, fQ, n, ic, ag, G, fR, id, ah, H, fS float64
	var fT, fU, ie, ai, I, fV, e float64
	var aj, fW, fX, ig, ih, ak, ii, ij, ik, il, im, in, a5, io, ip, iq int64
	var ir, t, is, it, iu, cf, iv, iw, cg, ix, fY, iy, iz, iA, iB, fZ int64
	var u, f0, iC, iD, f1, f2, f3, f4, iE, iF, f5, f6, iG, iH, iI, iJ int64
	var f7, v, f8, iK, iL, iM, iN, f9, ga, iO, iP, gb, iQ, iR, gc, iS int64
	var iT, iU, iV, gd, ge, iW, iX, gf, iY, iZ, i0, gg, i1, i2, i3, i4 int64
	var gh, gi, i5, i6, gj, i7, i8 int64
	gk = m.G0
	b = gk - 704
	m.G0 = b
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aj) != 7 {
		a2 = a1
		ak = aj
		goto u
	}
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		a2 = a1
		ak = aj
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	fW = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fX
	ig = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ig
	Fn1776(m, b+656, b+592, b+576)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto e
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+664))
	a2 = h8
	ak = ih
u:
	ch = base.I32_wrap_i64(ak)
	if ch != 5 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a2
v:
	im = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = in
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 0 {
		goto w
	}
	fH = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(fH)
	if a5 != 7 {
		goto T
	}
	if o == 0 {
		goto w
	}
T:
	g = base.I32_wrap_i64(a5)
	if g == 7 {
		goto U
	}
	if g != 33 {
		goto V
	}
	io = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ir
	Fn1575(m, b+624, b+432, b+416)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto e
	}
	fI = float64(1)
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(h9) != 0 {
		goto W
	}
	fJ = float64(0)
X:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if gp != 0 {
		goto Y
	}
	fK = fJ
Z:
	e = fK
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 704
	return
e:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a2
	if ch&-129 == 67 {
		ii = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = ij
		goto v
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = il
	Fn1517(m, b+672, b+560)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto e
	}
	goto v
p:
	if o == 0 {
		f = ci
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	D = i + o
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if aT != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fH
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	b3 = hH * 20
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e3 = b3 + ac
	if al != 5 {
		goto ab
	}
	if b3 < 1 {
		goto k
	}
	e4 = base.I32_trunc_sat_f64_u(k)
	e5 = 2147483647
	if uint32(e4) < uint32(e5) {
		goto ac
	}
	e6 = e5
ad:
	aU = ac
ae:
	e7 = i + aU
	hI = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	if hI != e6 {
		goto af
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e7+18))))
	if hJ&255 == 5 {
		E = aU
		goto g
	}
af:
	e8 = aU + 20
	if e8 < e3 {
		aU = e8
		goto ae
	}
k:
	f = 0
d:
	if f != 0 {
		goto ag
	}
	fV = float64(0)
ah:
	e = fV
	goto c
l:
	e1 = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	e2 = (int32(uint32(e1)>>13) ^ e1) * -1028477379
	r = int32(uint32(e2)>>16) ^ e2
	goto p
ai:
	b0 = a7 + w
	if a7 < 4 {
		aS = w
		b1 = 374761393
		goto aj
	}
	aR = w
	eV = 374761393
ak:
	eW = aR + 4
	hF = *(*int32)(unsafe.Add(a, uint32(am+4+aR)))
	eX = base.I32_rotl(hF*-1028477379+eV, int32(17)) * 668265263
	if aR+8 <= b0 {
		aR = eW
		eV = eX
		goto ak
	}
	aS = eW
	b1 = eX
aj:
	if b0 == aS {
		b2 = b1
		goto al
	}
	hG = *(*int32)(unsafe.Add(a, uint32(am+aS)+4))
	eY = -1
	b2 = base.I32_rotl(hG&int32(int64(eY<<(uint((b0-aS)<<3)%32))^int64(eY))*-1028477379+b1, int32(17)) * 668265263
al:
	eZ = (int32(uint32(b2)>>15) ^ b2) * -2048144777
	e0 = (int32(uint32(eZ)>>13) ^ eZ) * -1028477379
	r = int32(uint32(e0)>>16) ^ e0
	goto p
V:
	if 11 < uint32(g+-80) {
		goto am
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if is&4294967167 != 67 {
		goto f
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iu
	Fn2003(m, b+688, b+144)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(cf) != 1 {
		goto f
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	if cf == 1 {
		s = a3
		goto an
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = iw
	Fn1534(m, b+688, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto e
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+688))
	s = ia
an:
	fL = float64(0)
	if base.F64_gt(s, fL) == 0 {
		goto x
	}
	if base.F64_le(s, float64(2.147483647e+09)) == 0 {
		goto x
	}
	if base.F64_eq(s, base.F64_trunc(s)) != 0 {
		goto ao
	}
x:
	if base.F64_ne(base.F64_sub(s, base.F64_trunc(s)), float64(0)) != 0 {
		e = fL
		goto c
	}
ao:
	a4 = float64(0)
	gt = 0
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = cB + o
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(cB+(gu-ap)+-4)))
	if aq < gt {
		j = a4
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if -1 < cC {
		bf = cC
		goto y
	}
	if 83 <= uint32(g) {
		goto ap
	}
	L = 1
q:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if -1 < bd {
		goto aq
	}
	if aq < ap {
		j = a4
		goto m
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aq-ap), base.F64_convert_i32_u(L)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto z
	}
	be = base.I32_trunc_sat_f64_s(F)
ar:
	if be < 0 {
		j = a4
		goto m
	}
	bf = be
y:
	j = base.F64_convert_i32_u(bf)
m:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cJ = base.I32_trunc_sat_f64_s(j)
as:
	e = base.F64_convert_i32_u(base.F64_ge(a3, float64(0)) & base.F64_lt(a3, base.F64_convert_i32_s(cJ)))
	goto c
w:
	Fn3716(m, 42, 3064)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ci = 0
	k = *(*float64)(unsafe.Add(a, uint32(b)+640))
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	al = base.I32_wrap_i64(t)
	if al == 5 {
		r = ci
		goto p
	}
	a6 = base.I32_trunc_sat_f64_u(k)
	cj = 2147483647
	if uint32(a6) < uint32(cj) {
		goto at
	}
	w = cj
au:
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	a7 = *(*int32)(unsafe.Add(a, uint32(am+a6)))
	if al != 67 {
		goto ai
	}
	ck = 1
	cl = a7 << (uint(ck) % 32)
	if ck <= cl {
		goto av
	}
	ab = 374761393
	goto l
W:
	fJ = fI
	goto X
Y:
	fK = fI
	goto Z
at:
	w = a6
	goto au
av:
	cm = cl + w
	cn = 0
	a8 = cn
	co = cn
	a9 = 374761393
	J = w + 2
aw:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(am+J+2))))
	cq = int32(int64(cp&255<<(uint(a8)%32)) | int64(co))
	cr = a8 + 8
	if cr != 32 {
		an = cr
		ba = cq
		K = a9
		goto ax
	}
	cs = 0
	an = cs
	ba = cs
	K = base.I32_rotl(cq*-1028477379+a9, int32(17)) * 668265263
ax:
	ct = int32(uint32(cp) >> 8)
	if ct == 0 {
		bb = an
		bc = ba
		goto ay
	}
	cu = int32(int64(ct<<(uint(an)%32)) | int64(ba))
	cv = an + 8
	if cv == 32 {
		goto az
	}
	bb = cv
	bc = cu
ay:
	if cm <= J {
		goto aA
	}
	cy = bb
	cz = bc
	cA = K
aB:
	a8 = cy
	co = cz
	a9 = cA
	J = J + 2
	goto aw
aA:
	if bb == 0 {
		ab = K
		goto l
	}
	ab = base.I32_rotl(bc*-1028477379+K, int32(17)) * 668265263
	goto l
az:
	cw = base.I32_rotl(cu*-1028477379+K, int32(17)) * 668265263
	cx = 0
	if J < cm {
		cy = cx
		cz = cx
		cA = cw
		goto aB
	}
	ab = cw
	goto l
a:
	fT = float64(0)
	bZ = d + o
	hC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(hC) <= uint32(ar) {
		e = fT
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if uint32(hD) <= uint32(ar) {
		e = fT
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i0 = *(*int64)(unsafe.Add(a, uint32(d+hE+ar<<3)))
	if i0 != 0 {
		goto aC
	}
	fU = float64(0)
aD:
	e = fU
	goto c
h:
	e = float64(1)
	goto c
r:
	eh = base.I32_trunc_sat_f64_u(fN)
	if eh == 0 {
		d = c
		goto a
	}
	B = c + eh
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if aJ != 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fN
	hb = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = hb * 20
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = bN + X
	if as != 5 {
		goto aF
	}
	if bN < 1 {
		d = c
		goto a
	}
	ej = base.I32_trunc_sat_f64_u(l)
	ek = 2147483647
	if uint32(ej) < uint32(ek) {
		goto aG
	}
	el = ek
aH:
	aK = X
aI:
	em = c + aK
	hc = *(*int32)(unsafe.Add(a, uint32(em+4)))
	if hc != el {
		goto aJ
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(em+18))))
	if hd&255 == 5 {
		C = aK
		goto i
	}
aJ:
	en = aK + 20
	if ei <= en {
		d = c
		goto a
	}
	aK = en
	goto aI
n:
	ef = (int32(uint32(W)>>15) ^ W) * -2048144777
	eg = (int32(uint32(ef)>>13) ^ ef) * -1028477379
	q = int32(uint32(eg)>>16) ^ eg
	goto r
aK:
	bK = bi + x
	if bi < 4 {
		aI = x
		bL = 374761393
		goto aL
	}
	aH = x
	d9 = 374761393
aM:
	ea = aH + 4
	g9 = *(*int32)(unsafe.Add(a, uint32(c+4+aH)))
	eb = base.I32_rotl(g9*-1028477379+d9, int32(17)) * 668265263
	if aH+8 <= bK {
		aH = ea
		d9 = eb
		goto aM
	}
	aI = ea
	bL = eb
aL:
	if bK == aI {
		bM = bL
		goto aN
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+aI)+4))
	ec = -1
	bM = base.I32_rotl(ha&int32(int64(ec<<(uint((bK-aI)<<3)%32))^int64(ec))*-1028477379+bL, int32(17)) * 668265263
aN:
	ed = (int32(uint32(bM)>>15) ^ bM) * -2048144777
	ee = (int32(uint32(ed)>>13) ^ ed) * -1028477379
	q = int32(uint32(ee)>>16) ^ ee
	goto r
f:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iJ
	Fn1778(m, b+688, b+128)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto e
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(f7) != 7 {
		goto b
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	n = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	au = base.I32_wrap_i64(v)
	if au == 5 {
		p = 0
		goto B
	}
	bo = base.I32_trunc_sat_f64_u(n)
	c4 = 2147483647
	if uint32(bo) < uint32(c4) {
		goto aO
	}
	y = c4
aP:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	bp = *(*int32)(unsafe.Add(a, uint32(av+bo)))
	if au != 67 {
		goto aQ
	}
	c5 = 1
	c6 = bp << (uint(c5) % 32)
	if c5 <= c6 {
		goto aR
	}
	R = 374761393
s:
	ds = (int32(uint32(R)>>15) ^ R) * -2048144777
	dt = (int32(uint32(ds)>>13) ^ ds) * -1028477379
	p = int32(uint32(dt)>>16) ^ dt
B:
	du = base.I32_trunc_sat_f64_u(fQ)
	if du == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	z = h + du
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if az != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fQ
	gI = *(*int32)(unsafe.Add(a, uint32(z)))
	by = gI * 20
	S = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dv = by + S
	if au != 5 {
		goto aT
	}
	if by < 1 {
		goto b
	}
	dw = base.I32_trunc_sat_f64_u(n)
	dx = 2147483647
	if uint32(dw) < uint32(dx) {
		goto aU
	}
	dy = dx
aV:
	aA = S
aW:
	dz = h + aA
	gJ = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if gJ != dy {
		goto aX
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dz+18))))
	if gK&255 == 5 {
		A = aA
		goto j
	}
aX:
	dA = aA + 20
	if dA < dv {
		aA = dA
		goto aW
	}
b:
	e = float64(0)
	goto c
am:
	switch g + -67 {
	case 0:
		goto C
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto aY
	default:
	}
	if g == 36 {
		goto C
	}
	if g != 195 {
		goto f
	}
C:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+640))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 0
	cK = *(*int32)(unsafe.Add(a, _consts[7]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+o)))
	ix = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	bg = Fn1687(m, b+400)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto e
	}
	if bg == -1 {
		goto aZ
	}
	if bg < cL {
		goto a0
	}
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fY
o:
	fP = float64(1)
	gE = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if gE != 0 {
		e = fP
		goto c
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(ib) != 0 {
		e = fP
		goto c
	}
	goto f
ap:
	if !(85 <= uint32(g)) {
		L = 2
		goto q
	}
	if !(87 <= uint32(g)) {
		L = 4
		goto q
	}
	if g == 90 {
		goto a1
	}
	cD = 8
a2:
	if g == 89 {
		goto a3
	}
	cE = cD
a4:
	L = cE
	goto q
a1:
	cD = 4
	goto a2
a3:
	cE = 2
	goto a4
z:
	if base.F64_lt(F, float64(0)) != 0 {
		goto a5
	}
	cF = 2147483647
a6:
	if base.F64_ne(F, F) != 0 {
		goto a7
	}
	cG = cF
a8:
	be = cG
	goto ar
aq:
	if bd*L+ap <= aq {
		bf = bd
		goto y
	}
	j = a4
	goto m
a5:
	cF = -2147483648
	goto a6
a7:
	cG = 0
	goto a8
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto a9
	}
	cH = 2147483647
ba:
	if base.F64_ne(j, j) != 0 {
		goto bb
	}
	cI = cH
bc:
	cJ = cI
	goto as
a9:
	cH = -2147483648
	goto ba
bb:
	cI = 0
	goto bc
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(o)
	fO = base.F64_convert_i32_s(bg)
	if g != 195 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f3
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f4
	iE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f4
	iF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	Fn1690(m, b+608, b+352, b+336)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto e
	}
	goto o
aZ:
	if base.I32_wrap_i64(cg) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = fM
	gA = *(*int32)(unsafe.Add(a, uint32(cK+base.I32_trunc_sat_f64_u(fM))))
	if gA != 6 {
		goto t
	}
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f0
	iC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iD
	f1 = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f0
	gB = Fn3809(m, b+320, b+304)
	a = m.M
	if gB == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cL)
	goto o
aY:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iz
	ar = Fn1687(m, b+288)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto e
	}
	if ar == -1 {
		goto f
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iB
	Fn1778(m, b+688, b+272)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto e
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(fZ) != 7 {
		gy = *(*int32)(unsafe.Add(a, _consts[7]))
		d = gy
		goto a
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+688))
	gz = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	as = base.I32_wrap_i64(u)
	if as == 5 {
		q = gz
		goto r
	}
	bh = base.I32_trunc_sat_f64_u(l)
	cM = 2147483647
	if uint32(bh) < uint32(cM) {
		goto be
	}
	x = cM
bf:
	bi = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if as != 67 {
		goto aK
	}
	cN = 1
	cO = bi << (uint(cN) % 32)
	if cN <= cO {
		goto bg
	}
	W = 374761393
	goto n
be:
	x = bh
	goto bf
bg:
	cP = cO + x
	cQ = 0
	bj = cQ
	cR = cQ
	bk = 374761393
	N = x + 2
bh:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+N+2))))
	cT = int32(int64(cS&255<<(uint(bj)%32)) | int64(cR))
	cU = bj + 8
	if cU != 32 {
		at = cU
		bl = cT
		O = bk
		goto bi
	}
	cV = 0
	at = cV
	bl = cV
	O = base.I32_rotl(cT*-1028477379+bk, int32(17)) * 668265263
bi:
	cW = int32(uint32(cS) >> 8)
	if cW == 0 {
		bm = at
		bn = bl
		goto bj
	}
	cX = int32(int64(cW<<(uint(at)%32)) | int64(bl))
	cY = at + 8
	if cY == 32 {
		goto bk
	}
	bm = cY
	bn = cX
bj:
	if cP <= N {
		goto bl
	}
	c1 = bm
	c2 = bn
	c3 = O
bm:
	bj = c1
	cR = c2
	bk = c3
	N = N + 2
	goto bh
bl:
	if bm == 0 {
		W = O
		goto n
	}
	W = base.I32_rotl(bn*-1028477379+O, int32(17)) * 668265263
	goto n
bk:
	cZ = base.I32_rotl(cX*-1028477379+O, int32(17)) * 668265263
	c0 = 0
	if N < cP {
		c1 = c0
		c2 = c0
		c3 = cZ
		goto bm
	}
	W = cZ
	goto n
t:
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f2
	goto o
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f5 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f5
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f6
	iG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f6
	iH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iH
	Fn1690(m, b+608, b+384, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto e
	}
	goto o
aO:
	y = bo
	goto aP
aQ:
	bv = bp + y
	if bp < 4 {
		ay = y
		bw = 374761393
		goto bn
	}
	ax = y
	dm = 374761393
bo:
	dn = ax + 4
	gG = *(*int32)(unsafe.Add(a, uint32(av+4+ax)))
	do = base.I32_rotl(gG*-1028477379+dm, int32(17)) * 668265263
	if ax+8 <= bv {
		ax = dn
		dm = do
		goto bo
	}
	ay = dn
	bw = do
bn:
	if bv == ay {
		bx = bw
		goto bp
	}
	gH = *(*int32)(unsafe.Add(a, uint32(av+ay)+4))
	dp = -1
	bx = base.I32_rotl(gH&int32(int64(dp<<(uint((bv-ay)<<3)%32))^int64(dp))*-1028477379+bw, int32(17)) * 668265263
bp:
	dq = (int32(uint32(bx)>>15) ^ bx) * -2048144777
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477379
	p = int32(uint32(dr)>>16) ^ dr
	goto B
aR:
	c7 = c6 + y
	c8 = 0
	bq = c8
	c9 = c8
	br = 374761393
	P = y + 2
bq:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(av+P+2))))
	db = int32(int64(da&255<<(uint(bq)%32)) | int64(c9))
	dc = bq + 8
	if dc != 32 {
		aw = dc
		bs = db
		Q = br
		goto br
	}
	dd = 0
	aw = dd
	bs = dd
	Q = base.I32_rotl(db*-1028477379+br, int32(17)) * 668265263
br:
	de = int32(uint32(da) >> 8)
	if de == 0 {
		bt = aw
		bu = bs
		goto bs
	}
	df = int32(int64(de<<(uint(aw)%32)) | int64(bs))
	dg = aw + 8
	if dg == 32 {
		goto bt
	}
	bt = dg
	bu = df
bs:
	if c7 <= P {
		goto bu
	}
	dj = bt
	dk = bu
	dl = Q
bv:
	bq = dj
	c9 = dk
	br = dl
	P = P + 2
	goto bq
bu:
	if bt == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bu*-1028477379+Q, int32(17)) * 668265263
	goto s
bt:
	dh = base.I32_rotl(df*-1028477379+Q, int32(17)) * 668265263
	di = 0
	if P < c7 {
		dj = di
		dk = di
		dl = dh
		goto bv
	}
	R = dh
	goto s
D:
	if d8 != 0 {
		goto h
	}
	goto b
E:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bw
	}
	d6 = 2147483647
bx:
	if base.F64_ne(G, G) != 0 {
		goto by
	}
	d7 = d6
bz:
	d8 = d7
	goto D
aS:
	if au != 5 {
		goto bA
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if dT == 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[91]))
	g1 = *(*int32)(unsafe.Add(a, uint32(h+g0+az*24)+8))
	aF = g1 + h + 17
	dU = dT
bB:
	g2 = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	if g2 != base.I32_trunc_sat_f64_u(n) {
		goto bC
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if g3&255 == 5 {
		goto h
	}
bC:
	dV = dU + -1
	if dV == 0 {
		goto b
	}
	aF = aF + 12
	dU = dV
	goto bB
j:
	if A == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-gZ), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto E
	}
	d8 = base.I32_trunc_sat_f64_s(G)
	goto D
aT:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dB&8 != 0 {
		goto bD
	}
	if by < 1 {
		goto b
	}
	T = S
bE:
	bz = h + T
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gL != p {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if dC == base.I32_trunc_sat_f64_u(n) {
		A = T
		goto j
	}
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(bz+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dC)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f8
	iK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iL
	gM = Fn3809(m, b+32, b+16)
	a = m.M
	if gM != 0 {
		A = T
		goto j
	}
bF:
	dD = T + 20
	if dD < dv {
		T = dD
		goto bE
	}
	goto b
aU:
	dy = dw
	goto aV
bD:
	if dB&32 == 0 {
		goto bG
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iN
	dE = b + 688
	gN = 0
	dF = *(*int32)(unsafe.Add(a, _consts[7]))
	ic = *(*float64)(unsafe.Add(a, uint32(b+80)))
	aB = dF + base.I32_trunc_sat_f64_u(ic)
	gO = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bA = dF + gO
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+19)))
	aC = bB & 31
	dG = *(*int32)(unsafe.Add(a, uint32(aB)))
	dH = int32(1) << (uint(bB) % 32)
	if dH < 16 {
		aD = gN
		goto F
	}
	if 15 < uint32(aC) {
		goto bH
	}
	ag = base.F64_convert_i32_u(int32(5) << (uint(aC) % 32))
bI:
	if base.F64_gt(ag, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ag, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aD = base.I32_trunc_sat_f64_s(ag)
F:
	bC = int32(int64(bA) + int64(int32(20)<<(uint(bB)%32)))
	if aD == 0 {
		goto bJ
	}
	base.MemoryFill(m, bC, int32(0), aD)
bJ:
	if dG < 1 {
		goto bK
	}
	aE = 0
bL:
	gQ = *(*int32)(unsafe.Add(a, uint32(bA+aE*20)))
	dI = gQ
bM:
	U = dI & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if dH < 32769 {
		goto bN
	}
	dJ = 2
	dK = bC + int32(uint32(U)>>(uint(dJ)%32))*20 + U<<(uint(dJ)%32)&12
	gR = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gR != 0 {
		goto H
	}
	dL = aE + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bD = dL
bO:
	if bD != dG {
		aE = bD
		goto bL
	}
bK:
	f9 = 0
	*(*int64)(unsafe.Add(a, uint32(dE))) = f9
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = f9
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	gU = gT & 223
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(gU)
bG:
	dO = h + S
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+19)))
	dP = int32(int64(dO) + int64(int32(20)<<(uint(bE)%32)))
	dQ = p
bP:
	V = dQ & int32(int64(int32(2)<<(uint(bE)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bE)%32) < 32769 {
		goto bQ
	}
	dR = 2
	gV = *(*int32)(unsafe.Add(a, uint32(dP+int32(uint32(V)>>(uint(dR)%32))*20+V<<(uint(dR)%32)&12)))
	bF = gV
bR:
	if bF == 0 {
		goto b
	}
	bG = S + -20 + bF*20
	bH = h + bG
	gX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gX != p {
		goto bS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dS == base.I32_trunc_sat_f64_u(n) {
		A = bG
		goto j
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dS)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ga
	iO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iP
	gY = Fn3809(m, b+64, b+48)
	a = m.M
	if gY != 0 {
		A = bG
		goto j
	}
bS:
	dQ = V + 1
	goto bP
G:
	gP = Fn3705(m, ag)
	a = m.M
	aD = gP
	goto F
bH:
	ag = base.F64_convert_i32_s(int32(10) << (uint(aC) % 32))
	goto bI
bT:
	dN = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(dN)
	bD = dN
	goto bO
H:
	dI = U + 1
	goto bM
bN:
	dM = bC + U>>3*20 + U<<1&14
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if gS == 0 {
		goto bT
	}
	goto H
bQ:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(dP+V>>3*20+V<<1&14))))
	bF = gW
	goto bR
bA:
	if az == 1 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, _consts[91]))
	dX = az * 24
	dY = dW + dX
	dZ = h + dY
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if 11 < uint32(aG) {
		goto bU
	}
	if aG == 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	bI = h + g4 + 8
	bJ = 0
bV:
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if g5 == p {
		goto bW
	}
	d0 = bJ + 1
	if aG != d0 {
		bI = bI + 12
		bJ = d0
		goto bV
	}
	goto b
I:
	fR = float64(1)
	g7 = *(*int32)(unsafe.Add(a, uint32(h+d3+dX)+8))
	d4 = h + g7 + d2*12
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 == base.I32_trunc_sat_f64_u(n) {
		e = fR
		goto c
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(d4+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(d5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gb
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	g8 = Fn3809(m, b+112, b+96)
	a = m.M
	if g8 == 0 {
		goto b
	}
	e = fR
	goto c
bW:
	d2 = bJ + 1
	d3 = dW
	goto I
bU:
	d1 = Fn2061(m, dY, aG, p)
	a = m.M
	if d1 == 0 {
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[91]))
	d2 = d1
	d3 = g6
	goto I
bw:
	d6 = -2147483648
	goto bx
by:
	d7 = 0
	goto bz
J:
	if base.F64_lt(H, float64(0)) != 0 {
		goto bX
	}
	eT = 2147483647
bY:
	if base.F64_ne(H, H) != 0 {
		goto bZ
	}
	eU = eT
b0:
	if eU == 0 {
		d = c
		goto a
	}
	goto h
aE:
	if as != 5 {
		goto b1
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eG == 0 {
		d = c
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, _consts[91]))
	hu = *(*int32)(unsafe.Add(a, uint32(c+ht+aJ*24)+8))
	aP = hu + c + 17
	eH = eG
b2:
	hv = *(*int32)(unsafe.Add(a, uint32(aP+-5)))
	if hv != base.I32_trunc_sat_f64_u(l) {
		goto b3
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if hw&255 == 5 {
		goto h
	}
b3:
	eI = eH + -1
	if eI == 0 {
		d = c
		goto a
	}
	aP = aP + 12
	eH = eI
	goto b2
i:
	if C == 0 {
		d = c
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(C-hs), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto J
	}
	if base.I32_trunc_sat_f64_s(H) == 0 {
		d = c
		goto a
	}
	goto h
aF:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if eo&8 != 0 {
		goto b4
	}
	if bN < 1 {
		d = c
		goto a
	}
	Y = X
b5:
	bO = c + Y
	he = *(*int32)(unsafe.Add(a, uint32(bO)))
	if he != q {
		goto b6
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if ep == base.I32_trunc_sat_f64_u(l) {
		C = Y
		goto i
	}
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(bO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ep)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gc
	iS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iT
	hf = Fn3809(m, b+176, b+160)
	a = m.M
	if hf != 0 {
		C = Y
		goto i
	}
b6:
	eq = Y + 20
	if ei <= eq {
		d = c
		goto a
	}
	Y = eq
	goto b5
aG:
	el = ej
	goto aH
b4:
	if eo&32 == 0 {
		goto b7
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iV
	er = b + 688
	hg = 0
	es = *(*int32)(unsafe.Add(a, _consts[7]))
	id = *(*float64)(unsafe.Add(a, uint32(b+224)))
	aL = es + base.I32_trunc_sat_f64_u(id)
	hh = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bP = es + hh
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+19)))
	aM = bQ & 31
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	eu = int32(1) << (uint(bQ) % 32)
	if eu < 16 {
		aN = hg
		goto K
	}
	if 15 < uint32(aM) {
		goto b8
	}
	ah = base.F64_convert_i32_u(int32(5) << (uint(aM) % 32))
b9:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aN = base.I32_trunc_sat_f64_s(ah)
K:
	bR = int32(int64(bP) + int64(int32(20)<<(uint(bQ)%32)))
	if aN == 0 {
		goto ca
	}
	base.MemoryFill(m, bR, int32(0), aN)
ca:
	if et < 1 {
		goto cb
	}
	aO = 0
cc:
	hj = *(*int32)(unsafe.Add(a, uint32(bP+aO*20)))
	ev = hj
cd:
	Z = ev & int32(int64(int32(2)<<(uint(aM)%32))+int64(int32(-1)))
	if eu < 32769 {
		goto ce
	}
	ew = 2
	ex = bR + int32(uint32(Z)>>(uint(ew)%32))*20 + Z<<(uint(ew)%32)&12
	hk = *(*int32)(unsafe.Add(a, uint32(ex)))
	if hk != 0 {
		goto M
	}
	ey = aO + 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	bS = ey
cf:
	if bS != et {
		aO = bS
		goto cc
	}
cb:
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(er))) = gd
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = gd
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	hn = hm & 223
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(hn)
b7:
	eB = c + X
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+19)))
	eC = int32(int64(eB) + int64(int32(20)<<(uint(bT)%32)))
	eD = q
cg:
	aa = eD & int32(int64(int32(2)<<(uint(bT)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bT)%32) < 32769 {
		goto ch
	}
	eE = 2
	ho = *(*int32)(unsafe.Add(a, uint32(eC+int32(uint32(aa)>>(uint(eE)%32))*20+aa<<(uint(eE)%32)&12)))
	bU = ho
ci:
	if bU == 0 {
		d = c
		goto a
	}
	bV = X + -20 + bU*20
	bW = c + bV
	hq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hq != q {
		goto cj
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if eF == base.I32_trunc_sat_f64_u(l) {
		C = bV
		goto i
	}
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eF)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ge
	iW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iX
	hr = Fn3809(m, b+208, b+192)
	a = m.M
	if hr != 0 {
		C = bV
		goto i
	}
cj:
	eD = aa + 1
	goto cg
L:
	hi = Fn3705(m, ah)
	a = m.M
	aN = hi
	goto K
b8:
	ah = base.F64_convert_i32_s(int32(10) << (uint(aM) % 32))
	goto b9
ck:
	eA = aO + 1
	*(*uint16)(unsafe.Add(a, uint32(ez))) = uint16(eA)
	bS = eA
	goto cf
M:
	ev = Z + 1
	goto cd
ce:
	ez = bR + Z>>3*20 + Z<<1&14
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if hl == 0 {
		goto ck
	}
	goto M
ch:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(eC+aa>>3*20+aa<<1&14))))
	bU = hp
	goto ci
b1:
	if aJ == 1 {
		d = c
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[91]))
	eK = aJ * 24
	eL = eJ + eK
	eM = c + eL
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+6)))
	if 11 < uint32(aQ) {
		goto cl
	}
	if aQ == 0 {
		d = c
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	bX = c + hx + 8
	bY = 0
cm:
	hy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hy == q {
		goto cn
	}
	eN = bY + 1
	if aQ == eN {
		d = c
		goto a
	}
	bX = bX + 12
	bY = eN
	goto cm
N:
	fS = float64(1)
	hA = *(*int32)(unsafe.Add(a, uint32(c+eQ+eK)+8))
	eR = c + hA + eP*12
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS == base.I32_trunc_sat_f64_u(l) {
		e = fS
		goto c
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(eR+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eS)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gf
	iY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iZ
	hB = Fn3809(m, b+256, b+240)
	a = m.M
	if hB == 0 {
		d = c
		goto a
	}
	e = fS
	goto c
cn:
	eP = bY + 1
	eQ = eJ
	goto N
cl:
	eO = Fn2061(m, eL, aQ, q)
	a = m.M
	if eO == 0 {
		d = c
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, _consts[91]))
	eP = eO
	eQ = hz
	goto N
bX:
	eT = -2147483648
	goto bY
bZ:
	eU = 0
	goto b0
aC:
	fU = float64(1)
	goto aD
aa:
	if al != 5 {
		goto co
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if ft != 0 {
		goto cp
	}
	f = 0
	goto d
g:
	if E != 0 {
		goto cq
	}
	f = 0
	goto d
ab:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if e9&8 != 0 {
		goto cr
	}
	if b3 < 1 {
		goto k
	}
	ad = ac
cs:
	b4 = i + ad
	hK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hK != r {
		goto ct
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if fa == base.I32_trunc_sat_f64_u(k) {
		E = ad
		goto g
	}
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(b4+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gg
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i2
	hL = Fn3809(m, b+464, b+448)
	a = m.M
	if hL != 0 {
		E = ad
		goto g
	}
ct:
	fb = ad + 20
	if fb < e3 {
		ad = fb
		goto cs
	}
	goto k
ac:
	e6 = e4
	goto ad
cr:
	if e9&32 == 0 {
		goto cu
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i4
	fc = b + 688
	hM = 0
	fd = *(*int32)(unsafe.Add(a, _consts[7]))
	ie = *(*float64)(unsafe.Add(a, uint32(b+512)))
	aV = fd + base.I32_trunc_sat_f64_u(ie)
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b5 = fd + hN
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+19)))
	aW = b6 & 31
	fe = *(*int32)(unsafe.Add(a, uint32(aV)))
	ff = int32(1) << (uint(b6) % 32)
	if ff < 16 {
		aX = hM
		goto O
	}
	if 15 < uint32(aW) {
		goto cv
	}
	ai = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
cw:
	if base.F64_gt(ai, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ai, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aX = base.I32_trunc_sat_f64_s(ai)
O:
	b7 = int32(int64(b5) + int64(int32(20)<<(uint(b6)%32)))
	if aX == 0 {
		goto cx
	}
	base.MemoryFill(m, b7, int32(0), aX)
cx:
	if fe < 1 {
		goto cy
	}
	aY = 0
cz:
	hP = *(*int32)(unsafe.Add(a, uint32(b5+aY*20)))
	fg = hP
cA:
	ae = fg & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if ff < 32769 {
		goto cB
	}
	fh = 2
	fi = b7 + int32(uint32(ae)>>(uint(fh)%32))*20 + ae<<(uint(fh)%32)&12
	hQ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if hQ != 0 {
		goto Q
	}
	fj = aY + 1
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	b8 = fj
cC:
	if b8 != fe {
		aY = b8
		goto cz
	}
cy:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(fc))) = gh
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = gh
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	hT = hS & 223
	*(*uint8)(unsafe.Add(a, uint32(aV)+4)) = uint8(hT)
cu:
	fm = i + ac
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+19)))
	fn = int32(int64(fm) + int64(int32(20)<<(uint(b9)%32)))
	fo = r
cD:
	af = fo & int32(int64(int32(2)<<(uint(b9)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b9)%32) < 32769 {
		goto cE
	}
	fp = 2
	hU = *(*int32)(unsafe.Add(a, uint32(fn+int32(uint32(af)>>(uint(fp)%32))*20+af<<(uint(fp)%32)&12)))
	ca = hU
cF:
	if ca == 0 {
		goto k
	}
	cb = ac + -20 + ca*20
	cc = i + cb
	hW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hW != r {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if fq == base.I32_trunc_sat_f64_u(k) {
		E = cb
		goto g
	}
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fq)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gi
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i6
	hX = Fn3809(m, b+496, b+480)
	a = m.M
	if hX != 0 {
		E = cb
		goto g
	}
cG:
	fo = af + 1
	goto cD
P:
	hO = Fn3705(m, ai)
	a = m.M
	aX = hO
	goto O
cv:
	ai = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto cw
cH:
	fl = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(fl)
	b8 = fl
	goto cC
Q:
	fg = ae + 1
	goto cA
cB:
	fk = b7 + ae>>3*20 + ae<<1&14
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if hR == 0 {
		goto cH
	}
	goto Q
cE:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(fn+af>>3*20+af<<1&14))))
	ca = hV
	goto cF
cq:
	hY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(E-hY), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto cI
	}
	if base.F64_lt(I, float64(2.147483648e+09)) != 0 {
		f = base.I32_trunc_sat_f64_s(I)
		goto d
	}
cI:
	if base.F64_lt(I, float64(0)) != 0 {
		goto cJ
	}
	fr = 2147483647
cK:
	if base.F64_ne(I, I) != 0 {
		goto cL
	}
	fs = fr
cM:
	f = fs
	goto d
cJ:
	fr = -2147483648
	goto cK
cL:
	fs = 0
	goto cM
co:
	if aT != 1 {
		goto cN
	}
	f = 0
	goto d
cp:
	hZ = *(*int32)(unsafe.Add(a, _consts[91]))
	h0 = *(*int32)(unsafe.Add(a, uint32(i+hZ+aT*24)+8))
	aZ = h0 + i + 17
	fu = ft
cO:
	h1 = *(*int32)(unsafe.Add(a, uint32(aZ+-5)))
	if h1 != base.I32_trunc_sat_f64_u(k) {
		goto cP
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if h2&255 == 5 {
		goto cQ
	}
cP:
	fv = fu + -1
	if fv != 0 {
		aZ = aZ + 12
		fu = fv
		goto cO
	}
	f = 0
	goto d
cQ:
	f = 1
	goto d
cN:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[91]))
	fy = aT * 24
	fz = fx + fy
	fA = i + fz
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(fA)+6)))
	if 11 < uint32(a0) {
		goto cR
	}
	if a0 == 0 {
		f = fw
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	cd = i + h3 + 8
	ce = 0
cS:
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if h4 == r {
		goto cT
	}
	fB = ce + 1
	if a0 != fB {
		cd = cd + 12
		ce = fB
		goto cS
	}
	f = 0
	goto d
R:
	h6 = *(*int32)(unsafe.Add(a, uint32(i+fE+fy)+8))
	fF = i + h6 + fD*12
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != base.I32_trunc_sat_f64_u(k) {
		goto cU
	}
	f = 1
	goto d
cT:
	fD = ce + 1
	fE = fx
	goto R
cR:
	fC = Fn2061(m, fz, a0, r)
	a = m.M
	if fC == 0 {
		f = fw
		goto d
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[91]))
	fD = fC
	fE = h5
	goto R
cU:
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(fF+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fG)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gj
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i8
	h7 = Fn3809(m, b+544, b+528)
	a = m.M
	f = base.B2i32(h7 != 0)
	goto d
ag:
	fV = float64(1)
	goto ah
}
func Fn1803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, a1, cm, cn, gj, gk, gl, E, gm, gn, gp, gq, gr, gs, ah, gt int64
	var gu, gv, gw, co, cp, gx, gy, gz, cq, gA, cr, gB, gC, cs, gD, gE int64
	var gF, gG, gH, o, gI, gJ, gK, gL, ct, p, cu, gM, gN, gO, gP, cv int64
	var cw, gQ, gR, cx, gS, gT, gU, cy, gV, gW, gX, gY, cz, cA, gZ, g0 int64
	var cB, g1, g2, a2, g3, cC, cD, cE, g4, g5, cF, cG, g6, g7, cH, g8 int64
	var g9, cI, cJ, cK, ha, hb, cL, a3, hc, hd, cM, q, cN, he, hf, hg int64
	var hh, cO, cP, hi, hj, cQ, hk, hl int64
	var hm, b, hn, cR, ho, u, j, hp, hq, cS, hr, hs, ht, ai, a4, cT int32
	var v, aj, a5, cU, cV, cW, cX, a6, cY, F, a7, cZ, c0, c1, c2, ak int32
	var a8, G, c3, c4, c5, a9, ba, c6, c7, c8, c9, da, hu, al, hv, hw int32
	var hx, hy, c, am, bb, db, w, bc, dc, dd, de, df, bd, dg, H, be int32
	var dh, di, dj, dk, an, bf, I, dl, dm, dn, bg, bh, do, dp, dq, dr int32
	var ds, bi, ao, dt, du, hz, dv, ap, bj, hA, dw, bk, dx, dy, J, dz int32
	var dA, r, dB, k, aq, hB, bl, K, dC, dD, dE, dF, ar, dG, hC, hD int32
	var dH, dI, L, bm, hE, dJ, hF, dK, dL, hG, dM, as, hH, bn, bo, at int32
	var dN, dO, hI, au, bp, av, hJ, dP, N, dQ, dR, hK, dS, dT, hL, dU int32
	var bq, hM, hN, dV, br, dW, dX, O, dY, hO, hP, bs, bt, bu, hQ, dZ int32
	var hR, x, hS, d0, d1, bv, d2, hT, hU, hV, aw, bw, hW, hX, d3, d4 int32
	var d5, d6, d7, ax, hY, bx, by, hZ, d8, d9, h0, ay, ea, h1, eb, ec int32
	var h2, P, h3, bz, ed, h4, ee, h5, d, bA, h6, h7, h8, bB, az, ef int32
	var eg, h9, eh, aA, bC, ia, ei, bD, ej, ek, Q, el, em, s, e, l int32
	var aB, ib, bE, R, en, eo, ep, eq, aC, er, ic, id, es, et, S, bF int32
	var ie, eu, ig, ev, ew, ih, ex, aD, ii, bG, bH, aE, ey, ez, ij, aF int32
	var bI, aG, ik, eA, T, eB, eC, il, eD, eE, im, eF, bJ, in, io, eG int32
	var bK, eH, eI, U, eJ, ip, iq, bL, bM, bN, ir, eK, is, y, it, eL int32
	var iu, iv, iw, aH, bO, ix, iy, eM, eN, eO, eP, eQ, aI, iz, bP, bQ int32
	var iA, eR, eS, iB, aJ, eT, iC, eU, eV, iD, eW, eX, bR, aK, iE, bS int32
	var eY, iF, eZ, iG, bT, e0, bU, iH, iI, iJ, iK, iL, iM, e1, e2, iN int32
	var aL, iO, aM, bV, e3, z, aN, bW, e4, e5, e6, e7, bX, e8, V, bY int32
	var e9, fa, fb, fc, aO, bZ, W, fd, fe, ff, b0, b1, fg, fh, fi, fj int32
	var fk, b2, aP, fl, fm, iP, fn, aQ, b3, iQ, fo, b4, fp, fq, X, fr int32
	var fs, t, ft, f, n, aR, iR, b5, Y, fu, fv, fw, fx, aS, fy, iS int32
	var iT, fz, fA, Z, b6, iU, fB, iV, fC, fD, iW, fE, aT, iX, b7, b8 int32
	var aU, fF, fG, iY, aV, b9, aW, iZ, fH, aa, fI, fJ, i0, fK, fL, i1 int32
	var fM, ca, i2, i3, fN, cb, fO, fP, ab, fQ, i4, i5, cc, cd, ce, i6 int32
	var fR, i7, A, i8, fS, fT, i9, ja, jb, aX, cf, jc, jd, fU, fV, fW int32
	var fX, fY, aY, je, cg, ch, jf, fZ, f0, jg, aZ, f1, jh, f2, f3, ji int32
	var f4, ci, ac, jj, cj, f5, jk, f6, jl int32
	var ck, jm, a0, f7, jn, f8, jo, f9, g, ga, h, jp, ad, B, gb, gc float64
	var cl, jq, ae, C, gd, ge, jr, gf, gg, gh, gi, i, js, af, D float64
	ag = 0
	hm = m.G0
	b = hm - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a1) != 7 {
		a0 = ck
		E = a1
		goto u
	}
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		a0 = ck
		E = a1
		goto u
	}
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	Fn1776(m, b+784, b+672, b+656)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto d
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+784))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	a0 = jm
	E = gl
u:
	cR = base.I32_wrap_i64(E)
	if cR != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a0
v:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gs
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto w
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(f7)
	if ah != 7 {
		goto S
	}
	if u == 0 {
		goto w
	}
S:
	j = base.I32_wrap_i64(ah)
	if j != 33 {
		goto T
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gw
	Fn1575(m, b+736, b+48, b+32)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if hq != 0 {
		goto x
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	cS = base.I32_trunc_sat_f64_u(jn)
	if cS != 0 {
		goto x
	}
	if cS != 0 {
		goto U
	}
	f8 = float64(0)
V:
	f9 = f8
	cq = 2
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*float64)(unsafe.Add(a, uint32(l0))) = f9
e:
	m.G0 = b + 816
	return
d:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a0
	if cR&-129 == 67 {
		gm = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = gn
		goto v
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gq
	Fn1517(m, b+784, b+640)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto d
	}
	goto v
f:
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hd
	Fn1778(m, b+800, b+208)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(cM) != 7 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aM = base.I32_wrap_i64(q)
	if aM == 5 {
		t = 0
		goto y
	}
	bV = base.I32_trunc_sat_f64_u(i)
	e3 = 2147483647
	if uint32(bV) < uint32(e3) {
		goto X
	}
	z = e3
Y:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	bW = *(*int32)(unsafe.Add(a, uint32(aN+bV)))
	if aM != 67 {
		goto Z
	}
	e4 = 1
	e5 = bW << (uint(e4) % 32)
	if e4 <= e5 {
		goto aa
	}
	X = 374761393
o:
	fr = (int32(uint32(X)>>15) ^ X) * -2048144777
	fs = (int32(uint32(fr)>>13) ^ fr) * -1028477379
	t = int32(uint32(fs)>>16) ^ fs
y:
	ft = base.I32_trunc_sat_f64_u(gi)
	if ft == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	n = f + ft
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if aR != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = gi
	iR = *(*int32)(unsafe.Add(a, uint32(n)))
	b5 = iR * 20
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fu = b5 + Y
	if aM != 5 {
		goto ac
	}
	if b5 < 1 {
		goto a
	}
	fv = base.I32_trunc_sat_f64_u(i)
	fw = 2147483647
	if uint32(fv) < uint32(fw) {
		goto ad
	}
	fx = fw
ae:
	aS = Y
af:
	fy = f + aS
	iS = *(*int32)(unsafe.Add(a, uint32(fy+4)))
	if iS != fx {
		goto ag
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(fy+18))))
	if iT&255 == 5 {
		A = aS
		goto g
	}
ag:
	fz = aS + 20
	if fz < fu {
		aS = fz
		goto af
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
p:
	gd = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	e0 = *(*int32)(unsafe.Add(a, uint32(bT+u)))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	bU = Fn1687(m, b+624)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto d
	}
	if bU == -1 {
		goto ah
	}
	if bU < e0 {
		goto ai
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
l:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if iM != 0 {
		goto aj
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(jr) == 0 {
		goto f
	}
aj:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	ha = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hb
	cL = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cK
	gf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	e1 = Fn3823(m, b+512, b+496)
	a = m.M
	if e1 != 2 {
		aL = e1
		goto q
	}
	e2 = 0
	if base.B2i32(a3 != 2)&base.B2i32(a3 != 1) != 0 {
		aL = e2
		goto q
	}
	if a3 == 2 {
		goto ak
	}
	gg = gf
al:
	if base.F64_ne(gg, float64(0)) != 0 {
		aL = e2
		goto q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bT)+352))
	aL = base.B2i32(iN == 0)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if aL != 0 {
		goto am
	}
	gh = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(l0))) = gh
	goto e
r:
	if u == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	l = e + u
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if aB != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f7
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = ib * 20
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	en = bE + R
	if ai != 5 {
		goto ap
	}
	if bE < 1 {
		goto c
	}
	eo = base.I32_trunc_sat_f64_u(g)
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto aq
	}
	eq = ep
ar:
	aC = R
as:
	er = e + aC
	ic = *(*int32)(unsafe.Add(a, uint32(er+4)))
	if ic != eq {
		goto at
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(er+18))))
	if id&255 == 5 {
		y = aC
		goto h
	}
at:
	es = aC + 20
	if es < en {
		aC = es
		goto as
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
m:
	el = (int32(uint32(Q)>>15) ^ Q) * -2048144777
	em = (int32(uint32(el)>>13) ^ el) * -1028477379
	s = int32(uint32(em)>>16) ^ em
	goto r
au:
	bB = a5 + v
	if a5 < 4 {
		aA = v
		bC = 374761393
		goto av
	}
	az = v
	ef = 374761393
aw:
	eg = az + 4
	h9 = *(*int32)(unsafe.Add(a, uint32(aj+4+az)))
	eh = base.I32_rotl(h9*-1028477379+ef, int32(17)) * 668265263
	if az+8 <= bB {
		az = eg
		ef = eh
		goto aw
	}
	aA = eg
	bC = eh
av:
	if bB == aA {
		bD = bC
		goto ax
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aj+aA)+4))
	ei = -1
	bD = base.I32_rotl(ia&int32(int64(ei<<(uint((bB-aA)<<3)%32))^int64(ei))*-1028477379+bC, int32(17)) * 668265263
ax:
	ej = (int32(uint32(bD)>>15) ^ bD) * -2048144777
	ek = (int32(uint32(ej)>>13) ^ ej) * -1028477379
	s = int32(uint32(ek)>>16) ^ ek
	goto r
ay:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gJ
	al = Fn1687(m, b+480)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto d
	}
	if al == -1 {
		goto f
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gL
	Fn1778(m, b+800, b+464)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(ct) == 7 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, _consts[7]))
	d = hx
b:
	gb = float64(0)
	bA = d + u
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(h6) <= uint32(al) {
		cl = gb
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(h7) <= uint32(al) {
		cl = gb
		goto z
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gU = *(*int64)(unsafe.Add(a, uint32(d+h8+al<<3)))
	if gU != 0 {
		goto aA
	}
	gc = float64(0)
aB:
	cl = gc
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cl
	goto e
aC:
	if j == 195 {
		goto p
	}
	goto f
w:
	Fn3716(m, 42, 55488)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if 11 < uint32(j+-80) {
		goto aD
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if gA&4294967167 == 67 {
		goto aE
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cr
aF:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	gD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gD
	if base.I32_wrap_i64(cs) != 1 {
		goto f
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	Fn1703(m, l0, b+80, b+64)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto d
	}
	goto e
x:
	co = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	gx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn1788(m, b+800, b+16, b, -2091850227)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto d
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	jo = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f9 = jo
	cq = gz
	goto W
U:
	f8 = float64(1)
	goto V
aD:
	if 66 < j {
		goto aG
	}
	if j == 7 {
		goto aH
	}
	if j != 36 {
		goto f
	}
	goto p
aE:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gC
	Fn2003(m, b+800, b+224)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto d
	}
	goto aF
aH:
	g = *(*float64)(unsafe.Add(a, uint32(b)+752))
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ai = base.I32_wrap_i64(o)
	if ai == 5 {
		s = 0
		goto r
	}
	a4 = base.I32_trunc_sat_f64_u(g)
	cT = 2147483647
	if uint32(a4) < uint32(cT) {
		goto aI
	}
	v = cT
aJ:
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+a4)))
	if ai != 67 {
		goto au
	}
	cU = 1
	cV = a5 << (uint(cU) % 32)
	if cU <= cV {
		goto aK
	}
	Q = 374761393
	goto m
aG:
	switch j + -67 {
	case 0:
		goto p
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto ay
	default:
		goto aC
	}
aI:
	v = a4
	goto aJ
aK:
	cW = cV + v
	cX = 0
	a6 = cX
	cY = cX
	F = v + 2
	a7 = 374761393
aL:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj+F+2))))
	c0 = int32(int64(cZ&255<<(uint(a6)%32)) | int64(cY))
	c1 = a6 + 8
	if c1 != 32 {
		ak = c1
		a8 = c0
		G = a7
		goto aM
	}
	c2 = 0
	ak = c2
	a8 = c2
	G = base.I32_rotl(c0*-1028477379+a7, int32(17)) * 668265263
aM:
	c3 = int32(uint32(cZ) >> 8)
	if c3 == 0 {
		a9 = ak
		ba = a8
		goto aN
	}
	c4 = int32(int64(c3<<(uint(ak)%32)) | int64(a8))
	c5 = ak + 8
	if c5 == 32 {
		goto aO
	}
	a9 = c5
	ba = c4
aN:
	if cW <= F {
		goto aP
	}
	c8 = a9
	c9 = ba
	da = G
aQ:
	a6 = c8
	cY = c9
	F = F + 2
	a7 = da
	goto aL
aP:
	if a9 == 0 {
		Q = G
		goto m
	}
	Q = base.I32_rotl(ba*-1028477379+G, int32(17)) * 668265263
	goto m
aO:
	c6 = base.I32_rotl(c4*-1028477379+G, int32(17)) * 668265263
	c7 = 0
	if F < cW {
		c8 = c7
		c9 = c7
		da = c6
		goto aQ
	}
	Q = c6
	goto m
az:
	ga = *(*float64)(unsafe.Add(a, uint32(b)+800))
	hy = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	am = base.I32_wrap_i64(p)
	if am == 5 {
		r = hy
		goto A
	}
	bb = base.I32_trunc_sat_f64_u(h)
	db = 2147483647
	if uint32(bb) < uint32(db) {
		goto aR
	}
	w = db
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	if am != 67 {
		goto aT
	}
	dc = 1
	dd = bc << (uint(dc) % 32)
	if dc <= dd {
		goto aU
	}
	J = 374761393
s:
	dz = (int32(uint32(J)>>15) ^ J) * -2048144777
	dA = (int32(uint32(dz)>>13) ^ dz) * -1028477379
	r = int32(uint32(dA)>>16) ^ dA
A:
	dB = base.I32_trunc_sat_f64_u(ga)
	if dB == 0 {
		d = c
		goto b
	}
	k = c + dB
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if aq != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ga
	hB = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = hB * 20
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dC = bl + K
	if am != 5 {
		goto aW
	}
	if bl < 1 {
		d = c
		goto b
	}
	dD = base.I32_trunc_sat_f64_u(h)
	dE = 2147483647
	if uint32(dD) < uint32(dE) {
		goto aX
	}
	dF = dE
aY:
	ar = K
aZ:
	dG = c + ar
	hC = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	if hC != dF {
		goto a0
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dG+18))))
	if hD&255 == 5 {
		x = ar
		goto i
	}
a0:
	dH = ar + 20
	if dC <= dH {
		d = c
		goto b
	}
	ar = dH
	goto aZ
aR:
	w = bb
	goto aS
aT:
	bi = bc + w
	if bc < 4 {
		ap = w
		bj = 374761393
		goto a1
	}
	ao = w
	dt = 374761393
a2:
	du = ao + 4
	hz = *(*int32)(unsafe.Add(a, uint32(c+4+ao)))
	dv = base.I32_rotl(hz*-1028477379+dt, int32(17)) * 668265263
	if ao+8 <= bi {
		ao = du
		dt = dv
		goto a2
	}
	ap = du
	bj = dv
a1:
	if bi == ap {
		bk = bj
		goto a3
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c+ap)+4))
	dw = -1
	bk = base.I32_rotl(hA&int32(int64(dw<<(uint((bi-ap)<<3)%32))^int64(dw))*-1028477379+bj, int32(17)) * 668265263
a3:
	dx = (int32(uint32(bk)>>15) ^ bk) * -2048144777
	dy = (int32(uint32(dx)>>13) ^ dx) * -1028477379
	r = int32(uint32(dy)>>16) ^ dy
	goto A
aU:
	de = dd + w
	df = 0
	bd = df
	dg = df
	H = w + 2
	be = 374761393
a4:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+H+2))))
	di = int32(int64(dh&255<<(uint(bd)%32)) | int64(dg))
	dj = bd + 8
	if dj != 32 {
		an = dj
		bf = di
		I = be
		goto a5
	}
	dk = 0
	an = dk
	bf = dk
	I = base.I32_rotl(di*-1028477379+be, int32(17)) * 668265263
a5:
	dl = int32(uint32(dh) >> 8)
	if dl == 0 {
		bg = an
		bh = bf
		goto a6
	}
	dm = int32(int64(dl<<(uint(an)%32)) | int64(bf))
	dn = an + 8
	if dn == 32 {
		goto a7
	}
	bg = dn
	bh = dm
a6:
	if de <= H {
		goto a8
	}
	dq = bg
	dr = bh
	ds = I
a9:
	bd = dq
	dg = dr
	H = H + 2
	be = ds
	goto a4
a8:
	if bg == 0 {
		J = I
		goto s
	}
	J = base.I32_rotl(bh*-1028477379+I, int32(17)) * 668265263
	goto s
a7:
	do = base.I32_rotl(dm*-1028477379+I, int32(17)) * 668265263
	dp = 0
	if H < de {
		dq = dp
		dr = dp
		ds = do
		goto a9
	}
	J = do
	goto s
j:
	h3 = *(*int32)(unsafe.Add(a, _consts[91]))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if bz != 0 {
		goto ba
	}
	ed = k + 12
bb:
	h4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bz != 0 {
		goto bc
	}
	ee = 20
bd:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h4+(P+-1)*ee+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(h5)>>2) & 1)
	goto e
aV:
	if am != 5 {
		goto be
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if d2 == 0 {
		d = c
		goto b
	}
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[91]))
	hV = *(*int32)(unsafe.Add(a, uint32(c+hU+aq*24)+8))
	aw = hV + c + 17
	bw = hT
bf:
	hW = *(*int32)(unsafe.Add(a, uint32(aw+-5)))
	if hW != base.I32_trunc_sat_f64_u(h) {
		goto bg
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if hX&255 == 5 {
		goto bh
	}
bg:
	d3 = bw + 1
	if d2 == d3 {
		d = c
		goto b
	}
	aw = aw + 12
	bw = d3
	goto bf
i:
	if x == 0 {
		d = c
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-hS), float64(20)), float64(1))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto B
	}
	d0 = base.I32_trunc_sat_f64_s(B)
	if d0 == 0 {
		d = c
		goto b
	}
	P = d0
	goto j
aW:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if dI&8 != 0 {
		goto bi
	}
	if bl < 1 {
		d = c
		goto b
	}
	L = K
bj:
	bm = c + L
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if hE != r {
		goto bk
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if dJ == base.I32_trunc_sat_f64_u(h) {
		x = L
		goto i
	}
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dJ)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	gM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gN
	hF = Fn3809(m, b+368, b+352)
	a = m.M
	if hF != 0 {
		x = L
		goto i
	}
bk:
	dK = L + 20
	if dC <= dK {
		d = c
		goto b
	}
	L = dK
	goto bj
aX:
	dF = dD
	goto aY
bi:
	if dI&32 == 0 {
		goto bl
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gP
	dL = b + 800
	hG = 0
	dM = *(*int32)(unsafe.Add(a, _consts[7]))
	jp = *(*float64)(unsafe.Add(a, uint32(b+416)))
	as = dM + base.I32_trunc_sat_f64_u(jp)
	hH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bn = dM + hH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	at = bo & 31
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	dO = int32(1) << (uint(bo) % 32)
	if dO < 16 {
		au = hG
		goto C
	}
	if 15 < uint32(at) {
		goto bm
	}
	ad = base.F64_convert_i32_u(int32(5) << (uint(at) % 32))
bn:
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto D
	}
	au = base.I32_trunc_sat_f64_s(ad)
C:
	bp = int32(int64(bn) + int64(int32(20)<<(uint(bo)%32)))
	if au == 0 {
		goto bo
	}
	base.MemoryFill(m, bp, int32(0), au)
bo:
	if dN < 1 {
		goto bp
	}
	av = 0
bq:
	hJ = *(*int32)(unsafe.Add(a, uint32(bn+av*20)))
	dP = hJ
br:
	N = dP & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if dO < 32769 {
		goto bs
	}
	dQ = 2
	dR = bp + int32(uint32(N)>>(uint(dQ)%32))*20 + N<<(uint(dQ)%32)&12
	hK = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hK != 0 {
		goto E
	}
	dS = av + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	bq = dS
bt:
	if bq != dN {
		av = bq
		goto bq
	}
bp:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(dL))) = cv
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = cv
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	hN = hM & 223
	*(*uint8)(unsafe.Add(a, uint32(as)+4)) = uint8(hN)
bl:
	dV = c + K
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+19)))
	dW = int32(int64(dV) + int64(int32(20)<<(uint(br)%32)))
	dX = r
bu:
	O = dX & int32(int64(int32(2)<<(uint(br)%32))+int64(int32(-1)))
	if int32(1)<<(uint(br)%32) < 32769 {
		goto bv
	}
	dY = 2
	hO = *(*int32)(unsafe.Add(a, uint32(dW+int32(uint32(O)>>(uint(dY)%32))*20+O<<(uint(dY)%32)&12)))
	bs = hO
bw:
	if bs == 0 {
		d = c
		goto b
	}
	bt = K + -20 + bs*20
	bu = c + bt
	hQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if hQ != r {
		goto bx
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if dZ == base.I32_trunc_sat_f64_u(h) {
		x = bt
		goto i
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dZ)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	hR = Fn3809(m, b+400, b+384)
	a = m.M
	if hR != 0 {
		x = bt
		goto i
	}
bx:
	dX = O + 1
	goto bu
D:
	hI = Fn3705(m, ad)
	a = m.M
	au = hI
	goto C
bm:
	ad = base.F64_convert_i32_s(int32(10) << (uint(at) % 32))
	goto bn
by:
	dU = av + 1
	*(*uint16)(unsafe.Add(a, uint32(dT))) = uint16(dU)
	bq = dU
	goto bt
E:
	dP = N + 1
	goto br
bs:
	dT = bp + N>>3*20 + N<<1&14
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if hL == 0 {
		goto by
	}
	goto E
bv:
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(dW+O>>3*20+O<<1&14))))
	bs = hP
	goto bw
B:
	if base.F64_lt(B, float64(0)) != 0 {
		goto bz
	}
	d1 = 2147483647
bA:
	if base.F64_ne(B, B) != 0 {
		goto bB
	}
	bv = d1
bC:
	if bv == 0 {
		d = c
		goto b
	}
	P = bv
	goto j
bz:
	d1 = -2147483648
	goto bA
bB:
	bv = 0
	goto bC
bh:
	P = bw + 1
	goto j
be:
	if aq == 1 {
		d = c
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[91]))
	d5 = aq * 24
	d6 = d4 + d5
	d7 = c + d6
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d7)+6)))
	if 11 < uint32(ax) {
		goto bD
	}
	if ax == 0 {
		d = c
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	bx = c + hY + 8
	by = 0
bE:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if hZ == r {
		goto bF
	}
	d8 = by + 1
	if ax == d8 {
		d = c
		goto b
	}
	bx = bx + 12
	by = d8
	goto bE
F:
	h1 = *(*int32)(unsafe.Add(a, uint32(c+ea+d5)+8))
	eb = c + h1 + ay*12
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if ec == base.I32_trunc_sat_f64_u(h) {
		P = ay
		goto j
	}
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(eb+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(ec)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	gS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gT
	h2 = Fn3809(m, b+448, b+432)
	a = m.M
	if h2 == 0 {
		d = c
		goto b
	}
	P = ay
	goto j
bF:
	ay = by + 1
	ea = d4
	goto F
bD:
	d9 = Fn2061(m, d6, ax, r)
	a = m.M
	if d9 == 0 {
		d = c
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[91]))
	ay = d9
	ea = h0
	goto F
ba:
	ed = c + h3 + bz*24 + 8
	goto bb
bc:
	ee = 12
	goto bd
aA:
	gc = float64(1)
	goto aB
n:
	iE = *(*int32)(unsafe.Add(a, _consts[91]))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if bS != 0 {
		goto bG
	}
	eY = l + 12
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if bS != 0 {
		goto bI
	}
	eZ = 20
bJ:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e+iF+(aK+-1)*eZ+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(iG)>>2) & 1)
	goto e
bK:
	aK = bO + 1
	goto n
G:
	if bR != 0 {
		aK = bR
		goto n
	}
	goto c
H:
	if base.F64_lt(C, float64(0)) != 0 {
		goto bL
	}
	eW = 2147483647
bM:
	if base.F64_ne(C, C) != 0 {
		goto bN
	}
	eX = eW
bO:
	bR = eX
	goto G
ao:
	if ai != 5 {
		goto bP
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if eL == 0 {
		goto c
	}
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[91]))
	iw = *(*int32)(unsafe.Add(a, uint32(e+iv+aB*24)+8))
	aH = iw + e + 17
	bO = iu
bQ:
	ix = *(*int32)(unsafe.Add(a, uint32(aH+-5)))
	if ix != base.I32_trunc_sat_f64_u(g) {
		goto bR
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if iy&255 == 5 {
		goto bK
	}
bR:
	eM = bO + 1
	if eL != eM {
		aH = aH + 12
		bO = eM
		goto bQ
	}
	goto c
h:
	if y == 0 {
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-it), float64(20)), float64(1))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bR = base.I32_trunc_sat_f64_s(C)
	goto G
ap:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if et&8 != 0 {
		goto bS
	}
	if bE < 1 {
		goto c
	}
	S = R
bT:
	bF = e + S
	ie = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ie != s {
		goto bU
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if eu == base.I32_trunc_sat_f64_u(g) {
		y = S
		goto h
	}
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eu)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	gV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gW
	ig = Fn3809(m, b+256, b+240)
	a = m.M
	if ig != 0 {
		y = S
		goto h
	}
bU:
	ev = S + 20
	if ev < en {
		S = ev
		goto bT
	}
	goto c
aq:
	eq = eo
	goto ar
bS:
	if et&32 == 0 {
		goto bV
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gY
	ew = b + 800
	ih = 0
	ex = *(*int32)(unsafe.Add(a, _consts[7]))
	jq = *(*float64)(unsafe.Add(a, uint32(b+304)))
	aD = ex + base.I32_trunc_sat_f64_u(jq)
	ii = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bG = ex + ii
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aE = bH & 31
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	ez = int32(1) << (uint(bH) % 32)
	if ez < 16 {
		aF = ih
		goto I
	}
	if 15 < uint32(aE) {
		goto bW
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(aE) % 32))
bX:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aF = base.I32_trunc_sat_f64_s(ae)
I:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aF == 0 {
		goto bY
	}
	base.MemoryFill(m, bI, int32(0), aF)
bY:
	if ey < 1 {
		goto bZ
	}
	aG = 0
b0:
	ik = *(*int32)(unsafe.Add(a, uint32(bG+aG*20)))
	eA = ik
b1:
	T = eA & int32(int64(int32(2)<<(uint(aE)%32))+int64(int32(-1)))
	if ez < 32769 {
		goto b2
	}
	eB = 2
	eC = bI + int32(uint32(T)>>(uint(eB)%32))*20 + T<<(uint(eB)%32)&12
	il = *(*int32)(unsafe.Add(a, uint32(eC)))
	if il != 0 {
		goto K
	}
	eD = aG + 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	bJ = eD
b3:
	if bJ != ey {
		aG = bJ
		goto b0
	}
bZ:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(ew))) = cz
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = cz
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	io = in & 223
	*(*uint8)(unsafe.Add(a, uint32(aD)+4)) = uint8(io)
bV:
	eG = e + R
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+19)))
	eH = int32(int64(eG) + int64(int32(20)<<(uint(bK)%32)))
	eI = s
b4:
	U = eI & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto b5
	}
	eJ = 2
	ip = *(*int32)(unsafe.Add(a, uint32(eH+int32(uint32(U)>>(uint(eJ)%32))*20+U<<(uint(eJ)%32)&12)))
	bL = ip
b6:
	if bL == 0 {
		goto c
	}
	bM = R + -20 + bL*20
	bN = e + bM
	ir = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ir != s {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if eK == base.I32_trunc_sat_f64_u(g) {
		y = bM
		goto h
	}
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eK)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g0
	is = Fn3809(m, b+288, b+272)
	a = m.M
	if is != 0 {
		y = bM
		goto h
	}
b7:
	eI = U + 1
	goto b4
J:
	ij = Fn3705(m, ae)
	a = m.M
	aF = ij
	goto I
bW:
	ae = base.F64_convert_i32_s(int32(10) << (uint(aE) % 32))
	goto bX
b8:
	eF = aG + 1
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(eF)
	bJ = eF
	goto b3
K:
	eA = T + 1
	goto b1
b2:
	eE = bI + T>>3*20 + T<<1&14
	im = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	if im == 0 {
		goto b8
	}
	goto K
b5:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(eH+U>>3*20+U<<1&14))))
	bL = iq
	goto b6
bP:
	if aB == 1 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, _consts[91]))
	eO = aB * 24
	eP = eN + eO
	eQ = e + eP
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(eQ)+6)))
	if 11 < uint32(aI) {
		goto b9
	}
	if aI == 0 {
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	bP = e + iz + 8
	bQ = 0
ca:
	iA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if iA == s {
		goto cb
	}
	eR = bQ + 1
	if aI != eR {
		bP = bP + 12
		bQ = eR
		goto ca
	}
	goto c
L:
	iC = *(*int32)(unsafe.Add(a, uint32(e+eT+eO)+8))
	eU = e + iC + aJ*12
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV == base.I32_trunc_sat_f64_u(g) {
		aK = aJ
		goto n
	}
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(eU+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eV)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g2
	iD = Fn3809(m, b+336, b+320)
	a = m.M
	if iD == 0 {
		goto c
	}
	aK = aJ
	goto n
cb:
	aJ = bQ + 1
	eT = eN
	goto L
b9:
	eS = Fn2061(m, eP, aI, s)
	a = m.M
	if eS == 0 {
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, _consts[91]))
	aJ = eS
	eT = iB
	goto L
bL:
	eW = -2147483648
	goto bM
bN:
	eX = 0
	goto bO
bG:
	eY = e + iE + bS*24 + 8
	goto bH
bI:
	eZ = 12
	goto bJ
ah:
	if base.I32_wrap_i64(a2) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = gd
	iK = *(*int32)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(gd))))
	if iK != 6 {
		goto t
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cH
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g9
	cI = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cH
	iL = Fn3809(m, b+544, b+528)
	a = m.M
	if iL == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(e0)
	goto l
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(u)
	ge = base.F64_convert_i32_s(bU)
	if j != 195 {
		goto cc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ge
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cE
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g5
	Fn1690(m, b+688, b+576, b+560)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto d
	}
	goto l
cc:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ge
	cF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g7
	Fn1690(m, b+688, b+608, b+592)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto d
	}
	goto l
t:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cJ
	goto l
ak:
	gg = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto al
am:
	gh = float64(0)
	goto an
k:
	jj = *(*int32)(unsafe.Add(a, _consts[91]))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if cj != 0 {
		goto cd
	}
	f5 = n + 12
ce:
	jk = *(*int32)(unsafe.Add(a, uint32(f5)))
	if cj != 0 {
		goto cf
	}
	f6 = 20
cg:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(f+jk+(ac+-1)*f6+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(jl)>>2) & 1)
	goto e
X:
	z = bV
	goto Y
Z:
	b2 = bW + z
	if bW < 4 {
		aQ = z
		b3 = 374761393
		goto ch
	}
	aP = z
	fl = 374761393
ci:
	fm = aP + 4
	iP = *(*int32)(unsafe.Add(a, uint32(aN+4+aP)))
	fn = base.I32_rotl(iP*-1028477379+fl, int32(17)) * 668265263
	if aP+8 <= b2 {
		aP = fm
		fl = fn
		goto ci
	}
	aQ = fm
	b3 = fn
ch:
	if b2 == aQ {
		b4 = b3
		goto cj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aN+aQ)+4))
	fo = -1
	b4 = base.I32_rotl(iQ&int32(int64(fo<<(uint((b2-aQ)<<3)%32))^int64(fo))*-1028477379+b3, int32(17)) * 668265263
cj:
	fp = (int32(uint32(b4)>>15) ^ b4) * -2048144777
	fq = (int32(uint32(fp)>>13) ^ fp) * -1028477379
	t = int32(uint32(fq)>>16) ^ fq
	goto y
aa:
	e6 = e5 + z
	e7 = 0
	bX = e7
	e8 = e7
	V = z + 2
	bY = 374761393
ck:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aN+V+2))))
	fa = int32(int64(e9&255<<(uint(bX)%32)) | int64(e8))
	fb = bX + 8
	if fb != 32 {
		aO = fb
		bZ = fa
		W = bY
		goto cl
	}
	fc = 0
	aO = fc
	bZ = fc
	W = base.I32_rotl(fa*-1028477379+bY, int32(17)) * 668265263
cl:
	fd = int32(uint32(e9) >> 8)
	if fd == 0 {
		b0 = aO
		b1 = bZ
		goto cm
	}
	fe = int32(int64(fd<<(uint(aO)%32)) | int64(bZ))
	ff = aO + 8
	if ff == 32 {
		goto cn
	}
	b0 = ff
	b1 = fe
cm:
	if e6 <= V {
		goto co
	}
	fi = b0
	fj = b1
	fk = W
cp:
	bX = fi
	e8 = fj
	V = V + 2
	bY = fk
	goto ck
co:
	if b0 == 0 {
		X = W
		goto o
	}
	X = base.I32_rotl(b1*-1028477379+W, int32(17)) * 668265263
	goto o
cn:
	fg = base.I32_rotl(fe*-1028477379+W, int32(17)) * 668265263
	fh = 0
	if V < e6 {
		fi = fh
		fj = fh
		fk = fg
		goto cp
	}
	X = fg
	goto o
M:
	if base.F64_lt(D, float64(0)) != 0 {
		goto cq
	}
	f4 = 2147483647
cr:
	if base.F64_ne(D, D) != 0 {
		goto cs
	}
	ci = f4
ct:
	if ci != 0 {
		ac = ci
		goto k
	}
	goto a
ab:
	if aM != 5 {
		goto cu
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if fT == 0 {
		goto a
	}
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[91]))
	jb = *(*int32)(unsafe.Add(a, uint32(f+ja+aR*24)+8))
	aX = jb + f + 17
	cf = i9
cv:
	jc = *(*int32)(unsafe.Add(a, uint32(aX+-5)))
	if jc != base.I32_trunc_sat_f64_u(i) {
		goto cw
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if jd&255 == 5 {
		goto cx
	}
cw:
	fU = cf + 1
	if fT != fU {
		aX = aX + 12
		cf = fU
		goto cv
	}
	goto a
g:
	if A == 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-i8), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto M
	}
	fS = base.I32_trunc_sat_f64_s(D)
	if fS != 0 {
		ac = fS
		goto k
	}
	goto a
ac:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if fA&8 != 0 {
		goto cy
	}
	if b5 < 1 {
		goto a
	}
	Z = Y
cz:
	b6 = f + Z
	iU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iU != t {
		goto cA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if fB == base.I32_trunc_sat_f64_u(i) {
		A = Z
		goto g
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fB)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	he = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hf
	iV = Fn3809(m, b+112, b+96)
	a = m.M
	if iV != 0 {
		A = Z
		goto g
	}
cA:
	fC = Z + 20
	if fC < fu {
		Z = fC
		goto cz
	}
	goto a
ad:
	fx = fv
	goto ae
cy:
	if fA&32 == 0 {
		goto cB
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	fD = b + 800
	iW = 0
	fE = *(*int32)(unsafe.Add(a, _consts[7]))
	js = *(*float64)(unsafe.Add(a, uint32(b+160)))
	aT = fE + base.I32_trunc_sat_f64_u(js)
	iX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	b7 = fE + iX
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+19)))
	aU = b8 & 31
	fF = *(*int32)(unsafe.Add(a, uint32(aT)))
	fG = int32(1) << (uint(b8) % 32)
	if fG < 16 {
		aV = iW
		goto N
	}
	if 15 < uint32(aU) {
		goto cC
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aU) % 32))
cD:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto O
	}
	aV = base.I32_trunc_sat_f64_s(af)
N:
	b9 = int32(int64(b7) + int64(int32(20)<<(uint(b8)%32)))
	if aV == 0 {
		goto cE
	}
	base.MemoryFill(m, b9, int32(0), aV)
cE:
	if fF < 1 {
		goto cF
	}
	aW = 0
cG:
	iZ = *(*int32)(unsafe.Add(a, uint32(b7+aW*20)))
	fH = iZ
cH:
	aa = fH & int32(int64(int32(2)<<(uint(aU)%32))+int64(int32(-1)))
	if fG < 32769 {
		goto cI
	}
	fI = 2
	fJ = b9 + int32(uint32(aa)>>(uint(fI)%32))*20 + aa<<(uint(fI)%32)&12
	i0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if i0 != 0 {
		goto P
	}
	fK = aW + 1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	ca = fK
cJ:
	if ca != fF {
		aW = ca
		goto cG
	}
cF:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(fD))) = cO
	*(*int64)(unsafe.Add(a, uint32(fD)+8)) = cO
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	i3 = i2 & 223
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(i3)
cB:
	fN = f + Y
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+19)))
	fO = int32(int64(fN) + int64(int32(20)<<(uint(cb)%32)))
	fP = t
cK:
	ab = fP & int32(int64(int32(2)<<(uint(cb)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cb)%32) < 32769 {
		goto cL
	}
	fQ = 2
	i4 = *(*int32)(unsafe.Add(a, uint32(fO+int32(uint32(ab)>>(uint(fQ)%32))*20+ab<<(uint(fQ)%32)&12)))
	cc = i4
cM:
	if cc == 0 {
		goto a
	}
	cd = Y + -20 + cc*20
	ce = f + cd
	i6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if i6 != t {
		goto cN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if fR == base.I32_trunc_sat_f64_u(i) {
		A = cd
		goto g
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fR)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	hi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	i7 = Fn3809(m, b+144, b+128)
	a = m.M
	if i7 != 0 {
		A = cd
		goto g
	}
cN:
	fP = ab + 1
	goto cK
O:
	iY = Fn3705(m, af)
	a = m.M
	aV = iY
	goto N
cC:
	af = base.F64_convert_i32_s(int32(10) << (uint(aU) % 32))
	goto cD
cO:
	fM = aW + 1
	*(*uint16)(unsafe.Add(a, uint32(fL))) = uint16(fM)
	ca = fM
	goto cJ
P:
	fH = aa + 1
	goto cH
cI:
	fL = b9 + aa>>3*20 + aa<<1&14
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	if i1 == 0 {
		goto cO
	}
	goto P
cL:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(fO+ab>>3*20+ab<<1&14))))
	cc = i5
	goto cM
cx:
	ac = cf + 1
	goto k
cu:
	if aR == 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[91]))
	fW = aR * 24
	fX = fV + fW
	fY = f + fX
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(fY)+6)))
	if 11 < uint32(aY) {
		goto cP
	}
	if aY == 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	cg = f + je + 8
	ch = 0
cQ:
	jf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if jf == t {
		goto cR
	}
	fZ = ch + 1
	if aY != fZ {
		cg = cg + 12
		ch = fZ
		goto cQ
	}
	goto a
Q:
	jh = *(*int32)(unsafe.Add(a, uint32(f+f1+fW)+8))
	f2 = f + jh + aZ*12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 == base.I32_trunc_sat_f64_u(i) {
		ac = aZ
		goto k
	}
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(f2+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(f3)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cQ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hl
	ji = Fn3809(m, b+192, b+176)
	a = m.M
	if ji != 0 {
		ac = aZ
		goto k
	}
	goto a
cR:
	aZ = ch + 1
	f1 = fV
	goto Q
cP:
	f0 = Fn2061(m, fX, aY, t)
	a = m.M
	if f0 == 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, _consts[91]))
	aZ = f0
	f1 = jg
	goto Q
cq:
	f4 = -2147483648
	goto cr
cs:
	ci = 0
	goto ct
cd:
	f5 = f + jj + cj*24 + 8
	goto ce
cf:
	f6 = 12
	goto cg
}
func Fn2346(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aE, a, aF, aG, aH, aI, aJ, aK, aL, i, j, aM, aN, aO, aP, aQ int32
	var y, f, z, k, aR, aS, aT, A, aU, aV, aW, aX, B, C, l, aY int32
	var aZ, a0, D, a1, a2, a3, a4, a5, a6, n, a7, a8, a9, ba, bb, bc int32
	var o, bd, be, bf, bg, p, bh, bi, q, bj, bk, bl, bm, bn, bo, bp int32
	var bq, r, br, bs, bt, e, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ int32
	var c, bK, bL, bM, bN, bO, bP, E, bQ, bR, bS, bT, bU, F, bV, bW int64
	var bX, bY, bZ, g, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, G, H, cg, I, ch, ci, cj, h, J, K, ck, cl int64
	var cm, cn, L, N, co, cp, cq, cr, O, P, cs, Q, ct, cu, cv, R int64
	var S, cw, cx, cy, cz, T, cA, U, V, cB, cC, cD, cE, cF, cG, W int64
	var X, cH, cI, s, cJ, Y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, Z, aa, cY, cZ, ab, c0, ac, ad, c1, c2, c3, c4 int64
	var c5, c6, ae, af, c7, c8, t, c9, ag, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, ah, do, ai, aj, dp, dq, dr, ds, dt int64
	var du, ak, al, dv, dw, am, dx, an, ao, dy, dz, dA, dB, dC, dD, ap int64
	var dE, dF, aq, dG, dH, dI, dJ, ar, dK, dL, dM, dN, dO, u, as, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, at, dY, dZ, v, d0, d1, d2, d3 int64
	var au, d4, av, aw, d5, d6, d7, d8, d9, ea, ax, ay, eb, ec, w, ed int64
	var az, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, aA int64
	var es, d, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG float64
	var eH, eI, eJ, aB, x, aC, eK, eL, eM, aD float64
	_ = aM
	aE = m.G0
	a = aE - 3616
	m.G0 = a
	if 33030144 <= uint32(a+1552) {
		goto r
	}
	aF = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aF-(a+1552)) < 131073 {
		goto r
	}
	Fn1438(m, a+1552)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	bK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bL
	Fn2255(m, a+3600, a+1088)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bN
	Fn2296(m, a+1536, a+1072)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bP
	Fn3828(m, a+3600, a+1056, 371520, 1708568)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = es
	E = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = E
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bQ
	Fn2256(m, a+1504, a+1040)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bS
	Fn2337(m, a+3600, a+1024)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	j = *(*int32)(unsafe.Add(b, uint32(a)+1512))
	aM = base.B2i32(j != 72)
	d = float64(0)
b:
	if j != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	et = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	aN = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(et))))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(aN)
D:
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = d
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = F
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if bV != F {
		goto E
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	if base.F64_lt(d, eu) != 0 {
		goto s
	}
F:
	dY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dZ
	Fn3828(m, a+3600, a+960, 371528, 1709792)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	v = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = x
	if 1 < uint64(v+-1) {
		goto G
	}
	aC = float64(0)
	if base.F64_gt(x, aC)|base.F64_lt(x, aC) == 1 {
		goto t
	}
c:
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if aA&-129 != 67 {
		goto u
	}
	e = base.I32_trunc_sat_f64_u(aD)
	bu = *(*int32)(unsafe.Add(b, _consts[92]))
	if bu != e {
		goto H
	}
	bv = 0
	*(*int32)(unsafe.Add(b, _consts[93])) = bv
H:
	bw = *(*int32)(unsafe.Add(b, _consts[94]))
	if bw != e {
		goto I
	}
	bx = 0
	*(*int32)(unsafe.Add(b, _consts[95])) = bx
I:
	by = *(*int32)(unsafe.Add(b, _consts[96]))
	if by != e {
		goto J
	}
	bz = 0
	*(*int32)(unsafe.Add(b, _consts[97])) = bz
J:
	bA = *(*int32)(unsafe.Add(b, _consts[98]))
	if bA != e {
		goto K
	}
	bB = 0
	*(*int32)(unsafe.Add(b, _consts[99])) = bB
K:
	bC = *(*int32)(unsafe.Add(b, _consts[100]))
	if bC != e {
		goto L
	}
	bD = 0
	*(*int32)(unsafe.Add(b, _consts[101])) = bD
L:
	bE = *(*int32)(unsafe.Add(b, _consts[102]))
	if bE != e {
		goto M
	}
	bF = 0
	*(*int32)(unsafe.Add(b, _consts[103])) = bF
M:
	bG = *(*int32)(unsafe.Add(b, _consts[104]))
	if bG != e {
		goto N
	}
	bH = 0
	*(*int32)(unsafe.Add(b, _consts[105])) = bH
N:
	bI = *(*int32)(unsafe.Add(b, _consts[106]))
	if bI != e {
		goto u
	}
	bJ = 0
	*(*int32)(unsafe.Add(b, _consts[107])) = bJ
u:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aA
	*(*float64)(unsafe.Add(b, uint32(l0))) = aD
	m.G0 = a + 3616
	return
a:
	return
C:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bU
	Fn2476(m, a+1488, a+1008)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto D
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	if j != 72 {
		goto O
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	f = base.I32_trunc_sat_f64_u(d)
P:
	if 2147483646 < uint32(f) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto w
	}
	ev = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	z = base.I32_trunc_sat_f64_u(ev)
	k = i + z
	aR = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(aR) <= uint32(f) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(aS) <= uint32(f) {
		goto d
	}
	aT = *(*int32)(unsafe.Add(b, uint32(k)+4))
	g = *(*int64)(unsafe.Add(b, uint32(i+aT+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = g
e:
	H = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = H
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cg
	if base.I32_wrap_i64(H) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(z)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = I
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ch
	Fn2168(m, a+1424, a+688, f)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
R:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cj
f:
	B = *(*int32)(unsafe.Add(b, uint32(a)+1448))
	if B != 72 {
		goto S
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	C = base.I32_trunc_sat_f64_u(ew)
	l = i + C
	aY = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(aY) < 2 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(aZ) <= 1 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	h = *(*int64)(unsafe.Add(b, uint32(i+a0)+8))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = h
h:
	P = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = P
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cs
	if base.I32_wrap_i64(P) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(C)
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Q
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ct
	Fn2168(m, a+1408, a+608, 1)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
U:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cv
x:
	R = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = R
	Fn3828(m, a+1456, a+592, 371296, 1708712)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cx
	a5 = Fn3808(m, a+576, 371288, 1)
	b = m.M
	if a5 == 0 {
		goto V
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cz
	Fn2257(m, a+3600, a+560)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = T
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cA
	n = base.I32_wrap_i64(T)
	if n < 6 {
		goto i
	}
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ex) == 0) != 0 {
		goto i
	}
	if n|128 == 195 {
		goto i
	}
	U = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = V
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = V
	Fn1776(m, a+3600, a+544, a+528)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cE
W:
	W = 4690120642467463168
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = X
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cI
	Fn1721(m, a+3600, a+512, a+496)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = s
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cJ
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if Y&4294967167 != 67 {
		goto X
	}
	if s&4294967167 != 67 {
		goto j
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cN
	Fn3802(m, a+1392, a+448, a+432)
	b = m.M
y:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cV
	d = base.F64_add(d, float64(1))
	goto b
E:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bZ
	aP = Fn3822(m, a+992, a+976)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != -1 {
		goto F
	}
	goto s
d:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = G
	goto e
O:
	if j&-129 != 67 {
		goto Y
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = b7
	Fn1690(m, a+3600, a+752, a+736)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b9
	goto f
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Z
	}
	y = 0
aa:
	f = y
	goto P
Z:
	y = -1
	goto aa
w:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = b3
	Fn2482(m, a+1440, a+720, a+704)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
Q:
	if g&4398046511104 != 0 {
		A = a + 3600
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
Y:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cd
	Fn2482(m, a+3600, a+784, a+768)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cf
	goto f
g:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = O
	goto h
S:
	if B&-129 != 67 {
		goto ab
	}
	J = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = K
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = K
	Fn1690(m, a+3600, a+640, a+624)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cn
	goto x
T:
	if h&4398046511104 != 0 {
		D = a + 3600
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
ab:
	L = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = L
	N = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = N
	co = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = N
	Fn2482(m, a+3600, a+672, a+656)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cr
	goto x
V:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cX
	Fn3828(m, a+3600, a+416, 371296, 1709144)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Z
	bb = Fn3808(m, a+400, 371400, 1)
	b = m.M
	if bb == 0 {
		goto ac
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cZ
	Fn2258(m, a+3600, a+384)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ab
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c0
	o = base.I32_wrap_i64(ab)
	if o < 6 {
		goto k
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eA) == 0) != 0 {
		goto k
	}
	if o|128 == 195 {
		goto k
	}
	ac = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ad
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ad
	Fn1776(m, a+3600, a+368, a+352)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c4
ad:
	ae = 4690120642467463168
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = af
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c8
	Fn1721(m, a+3600, a+336, a+320)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c9
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if ag&4294967167 != 67 {
		goto ae
	}
	if t&4294967167 != 67 {
		goto l
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dd
	Fn3802(m, a+1376, a+272, a+256)
	b = m.M
z:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dl
	d = base.F64_add(d, float64(1))
	goto b
i:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cG
	goto W
j:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cR
	Fn1604(m, a+3600, a+480, a+464)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cT
	goto y
X:
	if Y != 1 {
		goto j
	}
	if s != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 1
	ey = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	ez = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_add(ey, ez)
	goto y
ac:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dn
	Fn3828(m, a+3600, a+240, 371296, 1709648)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ah
	do = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = do
	p = base.I32_wrap_i64(ah)
	if p < 6 {
		goto m
	}
	eD = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eD) == 0) != 0 {
		goto m
	}
	if p|128 == 195 {
		goto m
	}
	ai = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aj
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aj
	Fn1776(m, a+3600, a+224, a+208)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ds
af:
	ak = 4690120642467463168
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = al
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dw
	Fn1721(m, a+3600, a+192, a+176)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = am
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dx
	q = base.I32_wrap_i64(am)
	if q < 6 {
		goto n
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eE) == 0) != 0 {
		goto n
	}
	if q|128 == 195 {
		goto n
	}
	an = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ao
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ao
	Fn1776(m, a+3600, a+160, a+144)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dB
ag:
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ap
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dF
	aq = 4690120642467463168
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ap
	Fn1721(m, a+1360, a+128, a+112)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dH
	Fn3828(m, a+1344, a+96, 3152, 1709720)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if dI != 1 {
		goto A
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if dJ != 1 {
		goto A
	}
	ar = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ar
	eF = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_add(eF, eG)
	u = ar
ah:
	as = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if as&4294967167 != 67 {
		goto ai
	}
	if u&4294967167 != 67 {
		goto o
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a))) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dS
	Fn3802(m, a+3600, a+16, a)
	b = m.M
aj:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	at = dX
	aB = eJ
ak:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = aB
	d = base.F64_add(d, float64(1))
	goto b
k:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c6
	goto ad
l:
	de = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dh
	Fn1604(m, a+3600, a+304, a+288)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dj
	goto z
ae:
	if ag != 1 {
		goto l
	}
	if t != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	eB = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	eC = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_add(eB, eC)
	goto z
m:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = du
	goto af
n:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dD
	goto ag
A:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dN
	Fn1985(m, a+1328, a+80, a+64)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	u = dO
	goto ah
o:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dW
	Fn1604(m, a+3600, a+48, a+32)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto aj
ai:
	if as != 1 {
		goto o
	}
	if u != 1 {
		goto o
	}
	eH = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	eI = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	at = 1
	aB = base.F64_add(eH, eI)
	goto ak
t:
	d2 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = d3
	Fn3828(m, a+3600, a+928, 371528, 1709864)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = au
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = d4
	r = base.I32_wrap_i64(au)
	if r < 6 {
		goto p
	}
	eK = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eK) == 0) != 0 {
		goto p
	}
	if r|128 == 195 {
		goto p
	}
	av = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aw
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aw
	Fn1776(m, a+3600, a+912, a+896)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = d8
al:
	ax = 4690129301121531904
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ay
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ec
	Fn1721(m, a+3600, a+880, a+864)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = w
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ed
	az = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if az&4294967167 != 67 {
		goto am
	}
	if w&4294967167 != 67 {
		goto q
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eh
	Fn3802(m, a+3600, a+816, a+800)
	b = m.M
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ej
B:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = er
	goto c
G:
	if v == 0 {
		goto c
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d1
	bp = Fn3702(m, a+944)
	b = m.M
	if bp == 0 {
		goto c
	}
	goto t
p:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ea
	goto al
q:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = en
	Fn1604(m, a+3600, a+848, a+832)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ep
	goto B
am:
	if az != 1 {
		goto q
	}
	if w != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	eL = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_add(eL, eM)
	goto B
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g int32
	d = l0
	b = d & 255
	e = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == e {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != f {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 1
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		return b
	}
a:
	g = Fn3686(m, l1, b)
	a = m.M
	return g
}
