package p44

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p43"
	"unsafe"
)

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
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bq-(b+1632)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	Fn1427(m, b+1632)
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
	t = *(*int32)(unsafe.Add(a, _consts[9]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bN-(b+3696)) < 131073 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	Fn1427(m, b+3696)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
k:
	if uint64(dk) < 3 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	dl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dm
	bP = Fn3680(m, b+760)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+104))
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dn
	*(*float64)(unsafe.Add(a, uint32(l6))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	do = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dp
	Fn3806(m, b+1616, b+744, 85088, 1453976)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	Fn3694(m, 42, 85048)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s
	cG = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c2
	Fn3806(m, b+1424, b+856, 200304, 1453760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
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
	Fn3633(m, b+1408, b+840, b+824, b+808, b+792, b+776)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = bF + -1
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = y
	E = b + 1608
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	cF = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a1
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cV
	Fn3806(m, b+1584, b+1016, 200304, 1453688)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = y
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cX
	Fn1896(m, b+1440, b+1000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = y
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cZ
	bu = Fn3786(m, b+984, 26696, 8)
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
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = ar + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = as
	bw = *(*int32)(unsafe.Add(a, _consts[11]))
	if ar < bw {
		aw = as
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = y
	bx = 0
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	S = *(*int32)(unsafe.Add(a, _consts[11]))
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
	*(*int32)(unsafe.Add(a, _consts[11])) = I
	au = I
K:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	av = Fn1423(m, bz, au*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = av
	if av != 0 {
		goto O
	}
	Fn2089(m)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = y
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cU
	bs = Fn3680(m, b+1032)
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
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bH = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = -1
	*(*int32)(unsafe.Add(a, _consts[10])) = bH + aA
	da = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = da
	db = *(*int64)(unsafe.Add(a, _consts[14]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	de = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = de
	df = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = df
	Fn3806(m, b+1568, b+952, 84560, 1453832)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a4
	Fn3806(m, b+1536, b+936, 84576, 1453904)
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
	a8 = 4684361812878032896
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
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
	Fn2469(m, b+1376, b+920, b+904, b+888, b+872)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dd
	bI = Fn3680(m, b+968)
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
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = F
	ah = base.I64_extend_i32_u(V) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ah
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	cN = *(*float64)(unsafe.Add(a, uint32(l4)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn1511(m, b+1280, 2)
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
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if aD != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	ce = Fn3774(m, 200576)
	a = m.M
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	Fn2020(m, b+1248, b+408, 1077920, b+392)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	Fn3694(m, 42, 85048)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	Fn3694(m, 42, 85048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dt
	Fn1559(m, b+1600, b+696, 85088, b+680, 1454048, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto p
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dx
	Fn1559(m, b+1360, b+728, 200328, b+712, 1454120, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dB
	bY = Fn3680(m, b+664)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.I64_extend_i32_u(W) & 255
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dD
	b0 = Fn3680(m, b+648)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dF
	b1 = Fn3680(m, b+632)
	a = m.M
	X = base.B2i32(b1 == 0)
	goto t
s:
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	dJ = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dJ
	dK = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dK
	Fn3806(m, b+1552, b+600, 84560, 1454192)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	Fn3806(m, b+1504, b+584, 84576, 1454264)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dL
	cM = *(*float64)(unsafe.Add(a, uint32(c)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cM
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[24]))
	aB = Fn3674(m, b6, 6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = aB + b8
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aC))) = b7 + 233
	bb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bb
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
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
	Fn36(m, b+1456, b+568, l1, b+552, b+536, b+520)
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
	be = 4686124055139450880
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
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
	Fn2469(m, b+1296, b+488, b+472, b+456, b+440)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dI
	b2 = Fn3680(m, b+616)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dQ
	ca = Fn3680(m, b+504)
	a = m.M
	if ca != 0 {
		goto u
	}
	goto g
W:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(aD)
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	d7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ea
	Fn1559(m, b+1232, b+376, 147024, b+360, 1454336, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	eg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eh
	Fn1896(m, b+1216, b+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	aF = Fn3786(m, b+328, 26696, 8)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	Fn3694(m, 42, 85048)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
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
	bl = 4686132576354566144
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	bm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bm
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn615(m, b+1088, l1, b+136, b+120, b+104)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	ek = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	el = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = el
	Fn3806(m, b+1200, b+312, 84560, 1454408)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	Fn3806(m, b+1184, b+296, 84576, 1454480)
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
	bj = 4685924768656916480
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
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
	Fn2469(m, b+1168, b+280, b+264, b+248, b+232)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	es = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ev
	Fn1559(m, b+1136, b+216, 95360, b+200, 1454552, 1)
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
		cS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		cx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		cy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		cz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		cA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		cB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		cC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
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
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dc-(b+2400)) < 131073 {
		goto b
	}
	Fn1427(m, b+2400)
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
	af = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[26]))))
	H = af * de
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	if uint32(df) <= uint32(t) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27]))) = t + ag
	dg = *(*int32)(unsafe.Add(a, _consts[29]))
	dh = 37
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(t)>>4)))) = uint8(dh)
	f = t
H:
	dj = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(dj+f))) = l1
	u = f + 32
	ah = 0
I:
	ai = 0
	dk = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = dk + u
	*(*uint8)(unsafe.Add(a, uint32(aj+-16))) = uint8(ai)
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(aj+-24))) = bw
	dl = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = dl + u
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(ak+-8))) = bw
	al = ah + 2
	if 6 != al {
		u = u + 32
		ah = al
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2095(m, b+2384, b+1712, b+1696, b+1680)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	d = f + c
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ip
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bA)
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto J
	}
	Fn3723(m, f)
	a = m.M
J:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	am = c + do
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bB
	cH = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cH
	if bB != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	dp = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cH))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(dp)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bC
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
	Fn2095(m, b+2288, b+1584, b+1568, b+1552)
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
	Fn3723(m, f)
	a = m.M
P:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = c + dE
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bI
	cM = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cM
	if bI != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	dF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cM))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(dF)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bJ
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
	Fn2095(m, b+2272, b+1456, b+1440, b+1424)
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
	Fn3723(m, f)
	a = m.M
V:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = c + dU
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bP
	cR = *(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cR
	if bP != 72 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	dV = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cR))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(dV)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bQ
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
	Fn2095(m, b+2256, b+1328, b+1312, b+1296)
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
	Fn3723(m, f)
	a = m.M
ab:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = c + ea
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bW
	cW = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cW
	if bW != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	eb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cW))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(eb)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bX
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
	Fn2095(m, b+2240, b+1200, b+1184, b+1168)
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
	Fn3723(m, f)
	a = m.M
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = c + eq
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b3
	c1 = *(*float64)(unsafe.Add(a, uint32(a8)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = c1
	if b3 != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	er = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c1))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(er)
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b4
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
	Fn2095(m, b+2224, b+1072, b+1056, b+1040)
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
	Fn3723(m, f)
	a = m.M
an:
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = c + eG
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ca
	c6 = *(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = c6
	if ca != 72 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	eH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c6))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(eH)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cb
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
	Fn2205(m, b+1904, b+944)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cd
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
	Fn2205(m, b+1872, b+784)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ch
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
	Fn2205(m, b+1840, b+624)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cm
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
	Fn2205(m, b+1808, b+464)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cr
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
	Fn2205(m, b+1776, b+304)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cw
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
	Fn2205(m, b+1744, b+144)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cB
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
	di = Fn3696(m, ag, 37)
	a = m.M
	f = di
	goto H
K:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fJ
	Fn2465(m, b+2352, b+1664)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto L
A:
	Fn3694(m, 42, 87936)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3694(m, 42, 87936)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn3694(m, 42, 87936)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn3694(m, 42, 87936)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3694(m, 42, 87936)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn3694(m, 42, 87936)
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
	cL = *(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = cL
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[30]))))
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
	du = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = Fn3674(m, dt, 6)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = aq + dv
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ar))) = du + 1156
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
	Fn2491(m, b+4448, b+1616, b+1600)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[26]))))
	J = at * 12
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	dx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	if uint32(dx) <= uint32(v) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27]))) = v + au
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
	dz = 72
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(v)>>4)))) = uint8(dz)
	n = v
aD:
	dB = 0
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	w = av + n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	aw = n + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, av+aw, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+n))) = 0
	ax = c + as
	*(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[31]))) = base.F64_convert_i32_u(n)
	dC = 72
	*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[30]))) = uint8(dC)
	Fn3723(m, as)
	a = m.M
	goto d
M:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fO
	ao = Fn3800(m, b+1648, b+1632)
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
	dA = Fn3696(m, au, 72)
	a = m.M
	n = dA
	goto aD
Q:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fT
	Fn2465(m, b+4448, b+1536)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fV
	goto R
e:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = c + dI
	cQ = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = cQ
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[34]))))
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
	dK = *(*int32)(unsafe.Add(a, _consts[24]))
	aC = Fn3674(m, dJ, 6)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = aC + dL
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1157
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
	Fn2491(m, b+4448, b+1488, b+1472)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[26]))))
	L = aF * 12
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	if uint32(dN) <= uint32(x) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27]))) = x + aG
	dO = *(*int32)(unsafe.Add(a, _consts[29]))
	dP = 72
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(x)>>4)))) = uint8(dP)
	o = x
aI:
	dR = 0
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	y = aH + o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	aI = o + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, aH+aI, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+o))) = 0
	aJ = c + aE
	*(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35]))) = base.F64_convert_i32_u(o)
	dS = 72
	*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[34]))) = uint8(dS)
	Fn3723(m, aE)
	a = m.M
	goto f
S:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f0
	aA = Fn3800(m, b+1520, b+1504)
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
	dQ = Fn3696(m, aG, 72)
	a = m.M
	o = dQ
	goto aI
W:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f5
	Fn2465(m, b+4448, b+1408)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f7
	goto X
g:
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = c + dY
	cV = *(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = cV
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[36]))))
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
	d0 = *(*int32)(unsafe.Add(a, _consts[24]))
	aO = Fn3674(m, dZ, 6)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = aO + d1
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aP))) = d0 + 1158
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
	Fn2491(m, b+4448, b+1360, b+1344)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[26]))))
	O = aR * 12
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27])))
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	if uint32(d3) <= uint32(z) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27]))) = z + aS
	d4 = *(*int32)(unsafe.Add(a, _consts[29]))
	d5 = 72
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(z)>>4)))) = uint8(d5)
	p = z
aN:
	d7 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	A = aT + p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	aU = p + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	base.MemoryFill(m, aT+aU, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+p))) = 0
	aV = c + aQ
	*(*float64)(unsafe.Add(a, uint32(aV)+uint32(_consts[37]))) = base.F64_convert_i32_u(p)
	d8 = 72
	*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[36]))) = uint8(d8)
	Fn3723(m, aQ)
	a = m.M
	goto h
Y:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gc
	aM = Fn3800(m, b+1392, b+1376)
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
	d6 = Fn3696(m, aS, 72)
	a = m.M
	p = d6
	goto aN
ac:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gh
	Fn2465(m, b+4448, b+1280)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gj
	goto ad
i:
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = c + ee
	c0 = *(*float64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = c0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[38]))))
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
	eg = *(*int32)(unsafe.Add(a, _consts[24]))
	a0 = Fn3674(m, ef, 6)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, _consts[9]))
	a1 = a0 + eh
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(a1))) = eg + 1159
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
	Fn2491(m, b+4448, b+1232, b+1216)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[26]))))
	Q = a3 * 12
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	ej = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	if uint32(ej) <= uint32(B) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27]))) = B + a4
	ek = *(*int32)(unsafe.Add(a, _consts[29]))
	el = 72
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(B)>>4)))) = uint8(el)
	q = B
aS:
	en = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	C = a5 + q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	a6 = q + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, a5+a6, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+q))) = 0
	a7 = c + a2
	*(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[39]))) = base.F64_convert_i32_u(q)
	eo = 72
	*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[38]))) = uint8(eo)
	Fn3723(m, a2)
	a = m.M
	goto j
ae:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gp
	aY = Fn3800(m, b+1264, b+1248)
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
	em = Fn3696(m, a4, 72)
	a = m.M
	q = em
	goto aS
ai:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gu
	Fn2465(m, b+4448, b+1152)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gw
	goto aj
k:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = c + eu
	c5 = *(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = c5
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[40]))))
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
	ew = *(*int32)(unsafe.Add(a, _consts[24]))
	bc = Fn3674(m, ev, 6)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = bc + ex
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bd))) = ew + 1160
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
	Fn2491(m, b+4448, b+1104, b+1088)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[26]))))
	S = bf * 12
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	if uint32(ez) <= uint32(D) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))) = D + bg
	eA = *(*int32)(unsafe.Add(a, _consts[29]))
	eB = 72
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(D)>>4)))) = uint8(eB)
	r = D
aX:
	eD = 0
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	E = bh + r
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	bi = r + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, bh+bi, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+r))) = 0
	bj = c + be
	*(*float64)(unsafe.Add(a, uint32(bj)+uint32(_consts[41]))) = base.F64_convert_i32_u(r)
	eE = 72
	*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[40]))) = uint8(eE)
	Fn3723(m, be)
	a = m.M
	goto l
ak:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gB
	ba = Fn3800(m, b+1136, b+1120)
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
	eC = Fn3696(m, bg, 72)
	a = m.M
	r = eC
	goto aX
ao:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gG
	Fn2465(m, b+4448, b+1024)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gI
	goto ap
m:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = c + eK
	da = *(*float64)(unsafe.Add(a, uint32(bn)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = da
	T = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[42]))))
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
	eM = *(*int32)(unsafe.Add(a, _consts[24]))
	bo = Fn3674(m, eL, 6)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, _consts[9]))
	bp = bo + eN
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bp))) = eM + 1161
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
	Fn2491(m, b+4448, b+976, b+960)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[26]))))
	U = br * 12
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	if uint32(eP) <= uint32(F) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))) = F + bs
	eQ = *(*int32)(unsafe.Add(a, _consts[29]))
	eR = 72
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(F)>>4)))) = uint8(eR)
	s = F
a2:
	eT = 0
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bt + s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eT
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	bu = s + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, bt+bu, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+s))) = 0
	bv = c + bq
	*(*float64)(unsafe.Add(a, uint32(bv)+uint32(_consts[43]))) = base.F64_convert_i32_u(s)
	eU = 72
	*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[42]))) = uint8(eU)
	Fn3723(m, bq)
	a = m.M
	goto n
aq:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gN
	bm = Fn3800(m, b+1008, b+992)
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
	eS = Fn3696(m, bs, 72)
	a = m.M
	s = eS
	goto a2
o:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gZ
	Fn487(m, b+2208, b+896)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g0
	g1 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g1
	Fn3806(m, b+4448, b+880, 84560, 1155608)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = iC
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ce
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g2
	Fn3806(m, b+4448, b+864, 84576, 1155680)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = W
	cf = 4684126242511781888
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
	Fn2469(m, b+4448, b+848, b+832, b+816, b+800)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto p
at:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gX
	eW = Fn3800(m, b+928, b+912)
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
	Fn487(m, b+2208, b+736)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hg
	hh = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hh
	Fn3806(m, b+2368, b+720, 84560, 1155752)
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
	Fn3806(m, b+2336, b+704, 84576, 1155824)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ck
	cl = 4684136962750152704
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
	Fn2469(m, b+4448, b+688, b+672, b+656, b+640)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto r
au:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hd
	e3 = Fn3800(m, b+768, b+752)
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
	Fn487(m, b+2208, b+576)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hx
	hy = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hy
	Fn3806(m, b+4448, b+560, 84560, 1155896)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Fn3806(m, b+4448, b+544, 84576, 1155968)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = co
	cp = 4684153730302476288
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
	Fn2469(m, b+4448, b+528, b+512, b+496, b+480)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto t
av:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hu
	fa = Fn3800(m, b+608, b+592)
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
	Fn487(m, b+2208, b+416)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hM
	hN = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hN
	Fn3806(m, b+4448, b+400, 84560, 1156040)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	Fn3806(m, b+4448, b+384, 85584, 1156112)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ct
	cu = 4684163625907126272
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
	Fn2469(m, b+4448, b+368, b+352, b+336, b+320)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto v
aw:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hJ
	fh = Fn3800(m, b+448, b+432)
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
	Fn487(m, b+2208, b+256)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h1
	h2 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h2
	Fn3806(m, b+4448, b+240, 84560, 1156184)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	Fn3806(m, b+4448, b+224, 85584, 1156256)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cy
	cz = 4684183417116426240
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
	Fn2469(m, b+4448, b+208, b+192, b+176, b+160)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto x
ax:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hY
	fo = Fn3800(m, b+288, b+272)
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
	Fn487(m, b+2208, b+96)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ih
	ii = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ii
	Fn3806(m, b+4448, b+80, 84560, 1156328)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn3806(m, b+4448, b+64, 85584, 1156400)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cD
	cE = 4684209805395492864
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
	Fn2469(m, b+4448, b+48, b+32, b+16, b)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto z
ay:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = id
	fv = Fn3800(m, b+128, b+112)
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
func Fn924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	b0 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(b0-(a+2480)) < 131073 {
		goto g
	}
	Fn1427(m, a+2480)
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
	Fn3806(m, a+2464, a+1888, 162200, 1508840)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dl
	Fn3806(m, a+2448, a+1872, 171160, 1508912)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[9]))
	d = o + l1
	bA = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = bA
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[46]))))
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
	Fn1523(m, a+2192, a+1856)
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
	Fn1523(m, a+2176, a+1840)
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
	aj = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[47]))))
	gQ = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gQ
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aj
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dt
	Fn2481(m, a+2416, a+1824, a+1808)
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
	Fn1512(m, a+2192, a+1744, a+1728, a+1712)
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
	ar = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[47]))))
	gS = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[48])))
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
	Fn2484(m, a+2192, a+1696, a+1680, a+1664)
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
	Fn3806(m, a+2384, a+1648, 155976, 1508984)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	as = 4686448136191737856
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
	Fn2464(m, a+2352, a+1632, a+1616, a+1600)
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
	Fn3806(m, a+2400, a+1344, 149408, 1509344)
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
	Fn3806(m, a+2192, a+1328, 157944, 1509416)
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
	a0 = 4685113878831431680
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
	Fn2464(m, a+2304, a+1312, a+1296, a+1280)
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
	Fn2481(m, a+2192, a+1264, a+1248)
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
	a2 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[49]))))
	gY = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[50])))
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
	Fn2484(m, a+2192, a+1184, a+1168, a+1152)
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
	Fn2484(m, a+2192, a+1136, a+1120, a+1104)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ff
	Fn3806(m, a+2192, a+1088, 89080, 1509488)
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
	Fn1559(m, a+2192, a+1056, 89080, a+1040, 1509560, 1)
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
	a5 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a5
	g0 = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = g0
	if a5 != 6 {
		goto Q
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ft
	Fn1927(m, a+2000, a+960)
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
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	ab = 72
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(aa<<1)+uint32(_consts[26]))))
	v = aa * 12
	s = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[27])))
	cT = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[28])))
	if uint32(cT) <= uint32(s) {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[27]))) = s + ac
	cU = *(*int32)(unsafe.Add(b, _consts[29]))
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
	Fn1776(m, a+2192, a+864, a+848, a+832)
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
	Fn3806(m, a+2192, a+816, 135304, 1509704)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = D
	bh = 4685000079377956864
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
	Fn2469(m, a+2192, a+800, a+784, a+768, a+752)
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
	Fn3806(m, a+2192, a+736, 135304, 1509776)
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
	Fn2469(m, a+2192, a+720, a+704, a+688, a+672)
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
	Fn3806(m, a+2192, a+528, 96928, 1510064)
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
	Fn3806(m, a+2192, a+512, 148928, 1510136)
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
	Fn3806(m, a+2192, a+496, 162664, 1510208)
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
	Fn3806(m, a+2240, a+480, 150808, 1510280)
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
	Fn2469(m, a+2192, a+464, a+448, a+432, a+416)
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
	Fn3806(m, a+2192, a+400, 162200, 1510352)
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
	bx = 4685121025657012224
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bw
	Fn1777(m, a+2224, a+384, a+368, 775144822)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = bU
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[46]))))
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
	Fn1523(m, a+2176, a+352)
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
	Fn1523(m, a+1904, a+336)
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
	Fn1559(m, a+2192, a+320, 171160, a+304, 1510424, 1)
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
	Fn3694(m, 42, 85048)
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
	al = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[49]))))
	gR = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = al
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = al
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dy
	Fn2481(m, a+2368, a+1776, a+1760)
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
	b7 = Fn3680(m, a+1792)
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
	Fn2465(m, a+2192, a+1584)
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
	Fn2157(m, a+2288, a+192, e)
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
	Fn3806(m, a+2192, a+176, 156192, 1509056)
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
	cq = Fn3786(m, a+160, 162112, 4)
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
	Fn3806(m, a+2272, a+144, 157944, 1509128)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aG = 4681645744279519232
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
	Fn2464(m, a+2080, a+128, a+112, a+96)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ef
	ct = Fn3786(m, a+80, 209832, 7)
	b = m.M
	if ct != 0 {
		goto as
	}
ar:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eh
	Fn3806(m, a+2192, a+64, 171096, 1509200)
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
	Fn3806(m, a+2192, a+48, 99472, 1509272)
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
	Fn2484(m, a+2192, a+32, a+16, a)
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
	cg = Fn3800(m, a+1568, a+1552)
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
	Fn1679(m, a+2192, a+256, a+240)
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
	Fn2471(m, a+2336, a+224, a+208)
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
	Fn2471(m, a+2192, a+288, a+272)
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
	Fn1927(m, a+2048, a+1520)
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
	aW = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[49]))))
	gX = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[50])))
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
	Fn2127(m, a+2192, a+1392, a+1376, a+1360)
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
	cx = Fn3680(m, a+1536)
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
	Fn1777(m, a+2192, a+1488, a+1472, 1512546099)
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
	aV = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[49]))))
	gW = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[50])))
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
	Fn2469(m, a+2192, a+1456, a+1440, a+1424, a+1408)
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
	cy = Fn3680(m, a+1504)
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
	cG = Fn3680(m, a+1232)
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
		cH = Fn3787(m, a+1216, a+1200)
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
	Fn1514(m, a+2192, a+1072)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto O
P:
	Fn3694(m, 42, 85048)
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
	Fn3806(m, a+2192, a+1024, 86128, 1695032)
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
	Fn2464(m, a+2192, a+1008, a+992, a+976)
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
	Fn3806(m, a+2256, a+928, 86128, 1509632)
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
	Fn2464(m, a+2192, a+912, a+896, a+880)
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
	cN = Fn3680(m, a+944)
	b = m.M
	if cN == 0 {
		goto p
	}
	goto o
S:
	cV = Fn3696(m, ac, ab)
	b = m.M
	t = cV
	goto T
q:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f5
	Fn3806(m, a+2192, a+640, 149176, 1509848)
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
	Fn3806(m, a+2192, a+624, 162664, 1509920)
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
	Fn3806(m, a+2192, a+608, 161648, 1509992)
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
	Fn2469(m, a+2192, a+592, a+576, a+560, a+544)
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
	c1 = Fn3680(m, a+656)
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
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	cp = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cp-(a+2000)) < 131073 {
		goto k
	}
	Fn1427(m, a+2000)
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
	Fn3806(m, a+1968, a+1488, 146088, 1520648)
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
	ad = *(*int32)(unsafe.Add(b, _consts[9]))
	A = w
n:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dX
	Fn3806(m, a+4064, a+1440, 159640, 1520792)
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
	Fn3806(m, a+4064, a+1424, 146088, 1520864)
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
	Fn3806(m, a+4064, a+1408, 159656, 1520936)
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
	Fn3806(m, a+4064, a+1344, 5336, 1522016)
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
	Fn3694(m, 42, 85048)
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
	Fn1559(m, a+1952, a+1472, 5712, a+1456, 1520720, 1)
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
	Fn1559(m, a+4064, a+16, 5712, a, 1523240, 1)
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
	Fn3806(m, a+4064, a+880, 86328, 1522088)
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
	Fn3806(m, a+4064, a+864, 5712, 1522160)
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
	bj = 4684332675819896832
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bj
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bk
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bk
	Fn1777(m, a+4064, a+768, a+752, -1595575382)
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
	Fn1523(m, a+4048, a+736)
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
	Fn1523(m, a+1744, a+720)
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
	Fn1559(m, a+4064, a+704, 148216, a+688, 1522232, 1)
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
	Fn3806(m, a+4064, a+672, 147936, 1522304)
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
	Fn1102(m, a+4064, a+560, a+544, a+528)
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
	Fn2465(m, a+4064, a+1392)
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
	Fn3806(m, a+1888, a+1328, 85088, 1521008)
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
	Fn2157(m, a+1856, a+1216, f)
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
	a6 = 4684332675819896832
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a5
	Fn1777(m, a+1840, a+1168, a+1152, -1595575382)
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
	Fn1523(m, a+4048, a+1136)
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
	Fn1523(m, a+1744, a+1120)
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
	Fn1559(m, a+4064, a+1104, 148216, a+1088, 1521080, 1)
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
	Fn3806(m, a+4064, a+1072, 147936, 1521152)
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
	Fn3806(m, a+4064, a+960, 5712, 1521944)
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
	Fn1102(m, a+4064, a+944, a+928, a+912)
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
	cz = Fn3800(m, a+1376, a+1360)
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
	Fn1679(m, a+4064, a+1280, a+1264)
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
	Fn2471(m, a+4064, a+1248, a+1232)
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
	Fn2471(m, a+4064, a+1312, a+1296)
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
	cJ = Fn3787(m, a+1200, a+1184)
	b = m.M
	if cJ == 0 {
		goto c
	}
	goto u
az:
	Fn3694(m, 42, 85048)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn3694(m, 42, 85048)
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
	bb = 4684332675819896832
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ba
	Fn1777(m, a+1824, a+1056, a+1040, -1595575382)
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
	Fn1523(m, a+4048, a+1024)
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
	Fn1523(m, a+1744, a+1008)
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
	Fn1559(m, a+4064, a+992, 148216, a+976, 1521224, 1)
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
	cX = Fn3680(m, a+896)
	b = m.M
	if cX != 0 {
		goto b
	}
	goto f
aS:
	Fn3694(m, 42, 85048)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn3694(m, 42, 85048)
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
	Fn3806(m, a+4064, a+512, 86328, 1522448)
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
	Fn3806(m, a+4064, a+496, 149152, 1522520)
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
	Fn3806(m, a+4064, a+480, 149152, 1522592)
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
	Fn3806(m, a+4064, a+464, 155488, 1522664)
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
	bx = 4684332675819896832
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = by
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = by
	Fn1777(m, a+4064, a+448, a+432, -1595575382)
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
	Fn1523(m, a+4048, a+416)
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
	Fn1523(m, a+1744, a+400)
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
	Fn1559(m, a+4064, a+384, 148216, a+368, 1522736, 1)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ge
	Fn3806(m, a+1872, a+352, 147936, 1522808)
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
	bC = 4684332675819896832
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bD
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bD
	Fn1777(m, a+4064, a+336, a+320, -1595575382)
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
	Fn1523(m, a+4048, a+304)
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
	Fn1523(m, a+1744, a+288)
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
	Fn1559(m, a+4064, a+272, 148216, a+256, 1522880, 1)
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
	Fn3806(m, a+4064, a+240, 5712, 1522952)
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
	Fn1102(m, a+4064, a+224, a+208, a+192)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gA
	Fn3806(m, a+4064, a+176, 146088, 1523024)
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
	Fn3806(m, a+1808, a+160, 149136, 1523096)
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
	Fn3694(m, 42, 85048)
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
	bh = 4686467102767316992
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
	Fn1509(m, a+1696, a+848, a+832, a+816, a+800)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fo
	Fn3692(m, a+784)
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
	bp = 4684332675819896832
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bq
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bq
	Fn1777(m, a+4064, a+656, a+640, -1595575382)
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
	Fn1523(m, a+4048, a+624)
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
	Fn1523(m, a+1744, a+608)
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
	Fn1559(m, a+4064, a+592, 148216, a+576, 1522376, 1)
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
	Fn3806(m, a+4064, a+144, 146088, 1523168)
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
	Fn3694(m, 42, 85048)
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
	Fn3694(m, 42, 85048)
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
	Fn3806(m, a+4064, a+80, 5712, 1523384)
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
	Fn1559(m, a+4064, a+64, 5712, a+48, 1523456, 1)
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
	Fn3806(m, a+4064, a+96, 149136, 1523312)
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
	Fn3806(m, a+4064, a+32, 5712, 1523528)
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
	dF = Fn3787(m, a+128, a+112)
	b = m.M
	if dF == 0 {
		goto e
	}
	goto w
x:
	goto bL
bM:
	Fn3694(m, 42, 85048)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+2176)) < 131073 {
		goto d
	}
	Fn1427(m, b+2176)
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
	Fn3806(m, b+2160, b+1792, 147936, 1220696)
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
	Fn1559(m, b+4256, b+1264, 150192, b+1248, 1222136, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dL
	Fn3806(m, b+2112, b+1232, 86568, 1222208)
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
	Fn1559(m, b+4256, b+1216, 86568, b+1200, 1222280, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+2080, b+1184, 48512, b+1168, 1222352, 1)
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
	Fn1559(m, b+4256, b+1152, 148856, b+1136, 1222424, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+2048, b+1120, 148912, b+1104, 1222496, 1)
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
	Fn1559(m, b+4256, b+1088, 159568, b+1072, 1222568, 1)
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
	Fn1559(m, b+4256, b+1056, 159592, b+1040, 1222640, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1996(m, b+4256, b+1008)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1523(m, b+4256, b+992)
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
	Fn1559(m, b+4256, b+976, 48512, b+960, 1222784, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eu
	Fn3806(m, b+4256, b+944, 148232, 1222856)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+2128, b+928, 148232, b+912, 1222928, 1)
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
	Fn3806(m, b+4256, b+896, 148216, 1223000)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+880, 148216, b+864, 1223072, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eQ
	Fn3806(m, b+4256, b+848, 146088, 1223144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+832, 146088, b+816, 1223216, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e2
	Fn3806(m, b+4256, b+800, 159616, 1223288)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+784, 159616, b+768, 1223360, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fe
	Fn3806(m, b+4256, b+752, 149152, 1223432)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+736, 149152, b+720, 1223504, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fq
	Fn3806(m, b+4256, b+704, 147224, 1223576)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+688, 147224, b+672, 1223648, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fA
	Fn3806(m, b+4256, b+656, 159640, 1223720)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+560, 159640, b+544, 1224008, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f2
	Fn3806(m, b+4256, b+528, 149136, 1224080)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+512, 149136, b+496, 1224152, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ge
	Fn3806(m, b+4256, b+480, 46744, 1224224)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+464, 46744, b+448, 1224296, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gr
	Fn3806(m, b+4256, b+432, 88000, 1224368)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+416, 88000, b+400, 1224440, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gD
	Fn3806(m, b+4256, b+384, 149120, 1224512)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+368, 149120, b+352, 1224584, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gP
	Fn3806(m, b+4256, b+336, 159736, 1224656)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+320, 159736, b+304, 1224728, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g1
	Fn3806(m, b+4256, b+288, 159760, 1224800)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+272, 159760, b+256, 1224872, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hd
	Fn3806(m, b+4256, b+240, 88368, 1224944)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+224, 88368, b+208, 1225016, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hp
	Fn3806(m, b+4256, b+192, 159784, 1225088)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn1559(m, b+4256, b+176, 159784, b+160, 1225160, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hz
	Fn3806(m, b+4256, b+144, 86328, 1225232)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = k
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn3806(m, b+4256, b+96, 86568, 1225304)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = l
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hH
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = X
	bQ = *(*int32)(unsafe.Add(a, _consts[9]))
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
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = n
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hK
	Fn2464(m, b+4256, b+80, b+64, b+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if bS != 0 {
		goto L
	}
	hY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if base.I32_trunc_sat_f64_u(hY) == 0 {
		o = l
		q = aa
		goto f
	}
L:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hM
	Fn3806(m, b+4240, b+32, 91560, 1361024)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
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
	Fn1559(m, b+4256, b+16, 86568, b, 1225376, 1)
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
	Fn3694(m, 42, 85048)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn3694(m, 42, 85048)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn3694(m, 42, 85048)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3694(m, 42, 85048)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn3694(m, 42, 85048)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3694(m, 42, 85048)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn3694(m, 42, 85048)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn3694(m, 42, 85048)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3694(m, 42, 85048)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3694(m, 42, 85048)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn3694(m, 42, 85048)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn3694(m, 42, 85048)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn3694(m, 42, 85048)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 85048)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn3694(m, 42, 85048)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3694(m, 42, 85048)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3694(m, 42, 85048)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3694(m, 42, 85048)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3694(m, 42, 85048)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3694(m, 42, 85048)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn3694(m, 42, 85048)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn3694(m, 42, 85048)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn3694(m, 42, 85048)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn3694(m, 42, 85048)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn3694(m, 42, 85048)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn3694(m, 42, 85048)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn3694(m, 42, 85048)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn3694(m, 42, 85048)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn3694(m, 42, 85048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+2144, b+1776, 86328, 1220768)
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
	Fn3806(m, b+2096, b+1760, 87736, 1220840)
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
	Fn3806(m, b+2064, b+1744, 123240, 1220912)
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
	Fn1151(m, l0, l1, b+1728, b+1712, b+1696, b+1680)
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
	Fn3806(m, b+2032, b+1664, 157384, 1220984)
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
	Fn1559(m, b+4256, b+1648, 157384, b+1632, 1221056, 1)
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
	Fn3806(m, b+2016, b+1616, 86568, 1221128)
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
	Fn1559(m, b+4256, b+1600, 86568, b+1584, 1221200, 1)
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
	Fn3806(m, b+2000, b+1568, 147208, 1221272)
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
	Fn1559(m, b+4256, b+1552, 147208, b+1536, 1221344, 1)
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
	Fn3806(m, b+1984, b+1520, 145496, 1221416)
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
	Fn1559(m, b+4256, b+1504, 145496, b+1488, 1221488, 1)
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
	Fn3806(m, b+1968, b+1472, 88432, 1221560)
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
	Fn1559(m, b+4256, b+1456, 88432, b+1440, 1221632, 1)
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
	Fn3806(m, b+1952, b+1424, 88496, 1221704)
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
	Fn1559(m, b+4256, b+1408, 88496, b+1392, 1221776, 1)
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
	Fn3806(m, b+1936, b+1376, 159544, 1221848)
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
	Fn1559(m, b+4256, b+1360, 159544, b+1344, 1221920, 1)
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
	Fn1559(m, b+4256, b+1328, 147936, b+1312, 1221992, 1)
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
	Fn1559(m, b+1920, b+1296, 147936, b+1280, 1222064, 1)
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
	Fn3806(m, b+4256, b+1024, 48512, 1222712)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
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
	Fn3806(m, b+4256, b+640, 148216, 1223792)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = O
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fG
	Fn3806(m, b+4256, b+624, 159656, 1223864)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Q
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fI
	Fn3806(m, b+4256, b+608, 159672, 1223936)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = S
	u = 3
	Fn1511(m, b+4256, u)
	a = m.M
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fK
	v = *(*int32)(unsafe.Add(a, _consts[9]))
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	if w != 0 {
		goto aa
	}
	bk = Fn3774(m, 159696)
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
	Fn2020(m, b+4256, b+592, 1068272, b+576)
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
	bO = Fn3804(m, b+128, b+112)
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
func Fn1486(m *base.Module) {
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
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH<<1)+uint32(_consts[26]))))
	ar = eH * 12
	Z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	jp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[28])))
	if uint32(jp) <= uint32(Z) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27]))) = Z + eI
	jq = *(*int32)(unsafe.Add(a, _consts[29]))
	jr = 37
	*(*uint8)(unsafe.Add(a, uint32(jq+int32(uint32(Z)>>4)))) = uint8(jr)
	aa = Z
ac:
	jt = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(jt+aa))) = 0
	eJ = 0
	ju = *(*int32)(unsafe.Add(a, _consts[9]))
	eK = ju + aa + eJ
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(eK)+16)) = uint8(eJ)
	jv = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(jv+aa)+4)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	eL = 72
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(eM<<1)+uint32(_consts[26]))))
	as = eM * 12
	ab = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[27])))
	jw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[28])))
	if uint32(jw) <= uint32(ab) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[27]))) = ab + eN
	jx = *(*int32)(unsafe.Add(a, _consts[29]))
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
	jC = *(*int32)(unsafe.Add(a, _consts[9]))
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
	jF = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1479(m, b+2784, b+1872)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[62])) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[63])) = gL
	eY = 72
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ<<1)+uint32(_consts[26]))))
	av = eZ * 12
	ad = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[27])))
	jH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[28])))
	if uint32(jH) <= uint32(ad) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[27]))) = ad + e0
	jI = *(*int32)(unsafe.Add(a, _consts[29]))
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
	jN = *(*int32)(unsafe.Add(a, _consts[9]))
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
	jQ = *(*int32)(unsafe.Add(a, _consts[9]))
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
	jT = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1479(m, b+2784, b+1808)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[65])) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[66])) = gO
	fg = 72
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(fh<<1)+uint32(_consts[26]))))
	az = fh * 12
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[27])))
	jV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[28])))
	if uint32(jV) <= uint32(af) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[27]))) = af + fi
	jW = *(*int32)(unsafe.Add(a, _consts[29]))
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
	j1 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	j4 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	j7 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ka = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1479(m, b+2784, b+1728)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[67])) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[68])) = gR
	fD = 72
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE<<1)+uint32(_consts[26]))))
	aE = fE * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[27])))
	kc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[28])))
	if uint32(kc) <= uint32(ah) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[27]))) = ah + fF
	kd = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ki = *(*int32)(unsafe.Add(a, _consts[9]))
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
	kl = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ko = *(*int32)(unsafe.Add(a, _consts[9]))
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
	kr = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ku = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1479(m, b+2784, b+1632)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[70])) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[71])) = gU
	f5 = 72
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[26]))))
	aK = f6 * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	kw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[28])))
	if uint32(kw) <= uint32(aj) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27]))) = aj + f7
	kx = *(*int32)(unsafe.Add(a, _consts[29]))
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
	kC = *(*int32)(unsafe.Add(a, _consts[9]))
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
	kF = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1479(m, b+2784, b+1584)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = 8
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[72])) = gW
	kI = 0
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[73])) = gX
	c3 = 4680421987837804544
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c3
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c4
	gY = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gY
	gZ = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gZ
	Fn1777(m, b+2912, b+1568, b+1552, 795997144)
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
	Fn1777(m, b+2896, b+1536, b+1520, 132808088)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g2
	g3 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g5
	Fn2481(m, b+2880, b+1504, b+1488)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = Fn1830(m)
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
	g8 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g8
	g9 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ha
	Fn1428(m, b+2784, b+1472, b+1456, b+1440)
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
	hb = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hb
	hc = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hc
	Fn1777(m, b+2784, b+1424, b+1408, -1309052332)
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
	Fn1777(m, b+2784, b+1392, b+1376, 132808088)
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
	Fn1777(m, b+2784, b+1360, b+1344, 1183039982)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dj
	hd = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hd
	he = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = di
	Fn2481(m, b+2784, b+1328, b+1312)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = 8
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[80])) = hf
	kU = 0
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[81])) = hg
	dk = 4680423087349432320
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dk
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dl
	hh = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hh
	hi = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hi
	Fn1777(m, b+2784, b+1296, b+1280, -1309052332)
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
	Fn1777(m, b+2784, b+1264, b+1248, 132808088)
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
	Fn1777(m, b+2784, b+1232, b+1216, -475492168)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dv
	hj = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hj
	hk = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = du
	Fn2481(m, b+2784, b+1200, b+1184)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[82])) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[83])) = hm
	kZ = 2
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(gi<<1)+uint32(_consts[26]))))
	aN = gi * 12
	al = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[27])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[28])))
	if uint32(k0) <= uint32(al) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[27]))) = al + gj
	k1 = *(*int32)(unsafe.Add(a, _consts[29]))
	k2 = 72
	*(*uint8)(unsafe.Add(a, uint32(k1+int32(uint32(al)>>4)))) = uint8(k2)
	D = al
bG:
	gk = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	hn = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hn
	ho = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ho
	Fn1777(m, b+2784, b+1168, b+1152, -1309052332)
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
	Fn1777(m, b+2784, b+1136, b+1120, 132808088)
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
	Fn1777(m, b+2784, b+1104, b+1088, 1183039982)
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
	Fn3771(m, D, k8, b+1072)
	a = m.M
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dI
	dJ = 4680423087349432320
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dI
	hp = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hp
	hq = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hq
	Fn1777(m, b+2864, b+1056, b+1040, -1309052332)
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
	Fn1777(m, b+2848, b+1024, b+1008, 132808088)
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
	Fn1777(m, b+2832, b+992, b+976, -475492168)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hw
	Fn3771(m, D, 1, b+960)
	a = m.M
	lc = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = base.F64_convert_i32_u(D)
	ld = 8
	dO = 72
	*(*int64)(unsafe.Add(a, _consts[85])) = dO
	*(*int64)(unsafe.Add(a, _consts[86])) = dO
	hx = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, _consts[87])) = hx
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
	Fn1801(m, b+2784, b+944, b+928)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, _consts[88])) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, _consts[89])) = hz
	lf = Fn1826(m)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(lf)
	lh = *(*int32)(unsafe.Add(a, _consts[90]))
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
	hC = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hC
	hD = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hD
	Fn1780(m, b+2784, b+912, b+896, b+880, 588181694)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hF
	lj = *(*int32)(unsafe.Add(a, _consts[92]))
	if lj != 0 {
		gz = float64(73712)
		goto bI
	}
	lk = Fn1819(m)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	gz = base.F64_convert_i32_u(lk)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gz
	lm = *(*int32)(unsafe.Add(a, _consts[90]))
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
	hI = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hI
	hJ = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hJ
	Fn1780(m, b+2784, b+864, b+848, b+832, 561236152)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hL
	lo = *(*int32)(unsafe.Add(a, _consts[93]))
	if lo != 0 {
		gA = float64(73720)
		goto bK
	}
	lp = Fn1810(m)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	gA = base.F64_convert_i32_u(lp)
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gA
	lr = *(*int32)(unsafe.Add(a, _consts[90]))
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
	hO = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hO
	hP = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hP
	Fn1780(m, b+2784, b+816, b+800, b+784, 1324961726)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hR
	lt = *(*int32)(unsafe.Add(a, _consts[94]))
	if lt != 0 {
		gB = float64(73688)
		goto bM
	}
	lu = Fn1808(m)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	gB = base.F64_convert_i32_u(lu)
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = gB
	lw = *(*int32)(unsafe.Add(a, _consts[90]))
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
	hU = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hU
	hV = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hV
	Fn1780(m, b+2784, b+768, b+752, b+736, -1711475521)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hX
	hY = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hY
	hZ = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hZ
	Fn2041(m, b+2784, b+720)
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
	gl = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2157(m, b+2784, b+208, z)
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
	*(*int64)(unsafe.Add(a, _consts[95])) = d3
	lF = 8
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, _consts[96])) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d3
	h6 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h6
	h7 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h7
	Fn1927(m, b+2128, b+192)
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
	d6 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d7
	d8 = 4680458271721521152
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d8
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d6
	Fn1777(m, b+2784, b+160, b+144, 1389047385)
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
	ie = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ie
	ig = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	Fn2464(m, b+2784, b+128, b+112, b+96)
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
	it = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = it
	iu = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iu
	Fn1539(m, b+2096, b+32)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iy
	Fn1538(m, b+2784, b+16, b)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
bX:
	z = z + 1
	goto bO
ab:
	js = Fn3696(m, eI, 37)
	a = m.M
	aa = js
	goto ac
ad:
	jy = Fn3696(m, eN, eL)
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
	eP = Fn3674(m, jz, 4)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, _consts[9]))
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
	eU = Fn3674(m, jD, 4)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, _consts[9]))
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
	jJ = Fn3696(m, e0, eY)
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
	e2 = Fn3674(m, jK, 4)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, _consts[9]))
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
	e7 = Fn3674(m, jO, 4)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, _consts[9]))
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
	fc = Fn3674(m, jR, 4)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, _consts[9]))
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
	jX = Fn3696(m, fi, fg)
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
	fk = Fn3674(m, jY, 4)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, _consts[9]))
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
	fp = Fn3674(m, j2, 4)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	fu = Fn3674(m, j5, 4)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	fz = Fn3674(m, j8, 4)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ke = Fn3696(m, fF, fD)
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
	fH = Fn3674(m, kf, 4)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, _consts[9]))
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
	fM = Fn3674(m, kj, 4)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, _consts[9]))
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
	fR = Fn3674(m, km, 4)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, _consts[9]))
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
	fW = Fn3674(m, kp, 4)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, _consts[9]))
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
	f1 = Fn3674(m, ks, 4)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ky = Fn3696(m, f7, f5)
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
	f9 = Fn3674(m, kz, 4)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ge = Fn3674(m, kD, 4)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, _consts[9]))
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
	k3 = Fn3696(m, gj, 72)
	a = m.M
	D = k3
	goto bG
c0:
	Fn3694(m, 42, 81080)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Fn3694(m, 42, 81080)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn3694(m, 42, 81080)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn3694(m, 42, 81080)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	Fn3694(m, 42, 81080)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	Fn3694(m, 42, 81080)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn3694(m, 42, 81080)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn3694(m, 42, 81080)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn3694(m, 42, 81080)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn3694(m, 42, 81080)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn3694(m, 42, 81080)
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
	iz = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iz
	lS = 8
	iA = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iA
	iB = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iB
	iC = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iC
	Fn1771(m, b+2784, b+704, b+688)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, _consts[90]))
	if lU == 0 {
		goto c6
	}
	ed = 4680294994244796416
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ef
	eg = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eg
	Fn1780(m, b+2784, b+672, b+656, b+640, -199021106)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iE
	lW = *(*int32)(unsafe.Add(a, _consts[90]))
	if lW == 0 {
		goto c5
	}
	eh = 4680413741500596224
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eh
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ek
	Fn1780(m, b+2784, b+624, b+608, b+592, -1368812677)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	gm = 0
	iF = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iF
	iG = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iG
	ap = *(*int32)(unsafe.Add(a, _consts[97]))
	gn = Fn3674(m, gm, 6)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1780(m, b+2784, b+576, b+560, b+544, 492411378)
	a = m.M
	l0 = m.ExcPending
	if l0 != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iM
	l1 = *(*int32)(unsafe.Add(a, _consts[93]))
	if l1 != 0 {
		gG = float64(73720)
		goto c7
	}
	l2 = Fn1810(m)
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
	gr = Fn3674(m, gq, 6)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1780(m, b+2784, b+528, b+512, b+496, -723495549)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	gt = 0
	iQ = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iR
	gu = Fn3674(m, gt, 6)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1780(m, b+2784, b+480, b+464, b+448, 280507039)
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
	iY = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iY
	ma = 8
	iZ = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iZ
	es = 4680464319035473920
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = es
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = et
	i0 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i0
	i1 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i1
	Fn1777(m, b+2784, b+432, b+416, 1079421440)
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
	Fn1780(m, b+2784, b+400, b+384, b+368, 156637649)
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
	ja = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jb
	gx = Fn3674(m, gw, 6)
	a = m.M
	me = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1780(m, b+2784, b+352, b+336, b+320, 2022770350)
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
	ji = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ji
	jj = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jj
	Fn1777(m, b+2784, b+304, b+288, 740530769)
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
	mk = *(*int32)(unsafe.Add(a, _consts[90]))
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
	jm = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jm
	jn = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jn
	Fn1780(m, b+2784, b+256, b+240, b+224, 1387444787)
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
		Fn3675(m, e, x)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto b
bU:
	lK = 0
	ij = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	lL = 8
	ik = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ik
	il = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = il
	im = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	Fn1999(m, b+2784, b+80, b+64)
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
	lH = Fn3680(m, E)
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
	lO = Fn3680(m, F)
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
	mj = Fn3680(m, G)
	a = m.M
	aS = mj
	goto aa
}
func Fn1496(m *base.Module) {
	a := m.M
	var f, g, b, h, c, d, e, i, j, k, l int32
	_, _ = f, i
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.Host.Unwind(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	if h != 0 {
		goto b
	}
	c = -4194304
c:
	d = c + b
	*(*int32)(unsafe.Add(a, _consts[99])) = d
	e = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = d
	i = Fn3640(m, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn1596(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = l
	m.G0 = b + 16
	return
b:
	c = -16777216
	goto c
a:
	return
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1770(m, b+1104, b+48, b+32, b+16, b)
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
	Fn3694(m, 42, 4264)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn3694(m, 42, 4424)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn3694(m, 42, 4384)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn3694(m, 42, 4344)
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
	c = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1769(m, b+1088, b+512)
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
	Fn1770(m, b+1104, b+480, b+464, b+448, b+432)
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
	Fn1767(m, b+1104, b+768)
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
	Fn3694(m, 42, 64592)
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
	Fn1764(m, l0, b+752, b+736, b+720)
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
	hI = *(*int32)(unsafe.Add(a, _consts[101]))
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
	cJ = *(*int32)(unsafe.Add(a, _consts[102]))
	if cJ == hM {
		goto h
	}
	cK = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cJ) {
		goto aF
	}
	hN = *(*int32)(unsafe.Add(a, _consts[103]))
	cL = int32(uint32(f) >> 5)
	cM = hN + cL&134217472 + cL&224
	e3 = *(*int64)(unsafe.Add(a, uint32(cM)))
	e4 = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if e3&(int64(1)<<(uint(base.I64_extend_i32_u(cK))%64))&(e4^-1) == 0 {
		goto aG
	}
aF:
	hO = *(*int32)(unsafe.Add(a, _consts[104]))
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(f)>>9)))) = uint8(hP)
aG:
	hQ = *(*int32)(unsafe.Add(a, _consts[29]))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+cK))))
	if cN == 7 {
		goto h
	}
	if cN == 246 {
		goto h
	}
	hR = 7
	hS = *(*int32)(unsafe.Add(a, _consts[105]))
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
	hz = *(*int32)(unsafe.Add(a, _consts[101]))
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
	hn = Fn3787(m, b+912, b+896)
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
	hw = Fn3787(m, b+944, b+928)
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
	cs = *(*int32)(unsafe.Add(a, _consts[101]))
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
	hH = Fn3787(m, b+976, b+960)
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
	cx = Fn2050(m, cu, aa, l4)
	a = m.M
	if cx == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, _consts[101]))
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
	h0 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(f)>>4)))) = uint8(hR)
	goto h
aI:
	if f&8191 != 0 {
		goto h
	}
	goto E
aH:
	hU = 0
	hV = *(*int32)(unsafe.Add(a, _consts[106]))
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
	h2 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	h4 = Fn3787(m, b+880, b+864)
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
	cT = *(*int32)(unsafe.Add(a, _consts[9]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+f)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fu
	aY = Fn1676(m, b+848)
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
	Fn1679(m, b+992, b+832, b+816)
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
	h9 = Fn3787(m, b+800, b+784)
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
	eD = *(*int32)(unsafe.Add(a, _consts[102]))
	if eD == jI {
		goto g
	}
	eE = int32(uint32(j) >> 4)
	if uint32(j) < uint32(eD) {
		goto bp
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[103]))
	eF = int32(uint32(j) >> 5)
	eG = jJ + eF&134217472 + eF&224
	hf = *(*int64)(unsafe.Add(a, uint32(eG)))
	hg = *(*int64)(unsafe.Add(a, uint32(eG)+16))
	if hf&(int64(1)<<(uint(base.I64_extend_i32_u(eE))%64))&(hg^-1) == 0 {
		goto bq
	}
bp:
	jK = *(*int32)(unsafe.Add(a, _consts[104]))
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(jK+int32(uint32(j)>>9)))) = uint8(jL)
bq:
	jM = *(*int32)(unsafe.Add(a, _consts[29]))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(jM+eE))))
	if eH == 7 {
		goto g
	}
	if eH == 246 {
		goto g
	}
	jN = 7
	jO = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Fn1817(m, b+1104, b+128)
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
	jF = Fn1532(m, b+80, b+64, l4, 14)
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
	Fn2464(m, b+1104, b+288, b+272, b+256)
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
	jw = *(*int32)(unsafe.Add(a, _consts[101]))
	ep = jw
	P = bs + -1
	goto I
bD:
	Fn3694(m, 42, 4264)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn3694(m, 42, 4344)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn3694(m, 42, 4312)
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
	jp = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn2464(m, b+1104, b+592, b+576, b+560)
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
	iy = *(*int32)(unsafe.Add(a, _consts[101]))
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
	ij = Fn3787(m, b+624, b+608)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	iv = Fn3787(m, b+656, b+640)
	a = m.M
	if iv != 0 {
		s = a7
		goto l
	}
b9:
	dh = I + 1
	goto b6
M:
	im = Fn3683(m, R)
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
	dm = *(*int32)(unsafe.Add(a, _consts[101]))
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
	iG = Fn3787(m, b+704, b+688)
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
	dr = Fn2050(m, do, aj, l4)
	a = m.M
	if dr == 0 {
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn1769(m, b+1088, b+544)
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
	Fn1767(m, b+1104, b+496)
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
	Fn1880(m, b+1104, n)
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
	Fn1767(m, b+1104, b+528)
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
	Fn1769(m, b+1088, b+240)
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
	Fn1770(m, b+1104, b+208, b+192, b+176, b+160)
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
	Fn1767(m, b+1008, b+416)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[101]))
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
	iW = Fn3787(m, b+320, b+304)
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
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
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
	i8 = Fn3787(m, b+352, b+336)
	a = m.M
	if i8 != 0 {
		v = bm
		goto n
	}
cM:
	dW = N + 1
	goto cJ
X:
	iZ = Fn3683(m, S)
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
	d2 = *(*int32)(unsafe.Add(a, _consts[101]))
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
	ji = Fn3787(m, b+400, b+384)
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
	d7 = Fn2050(m, d4, as, l4)
	a = m.M
	if d7 == 0 {
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn1767(m, b+1104, b+224)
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
	Fn1767(m, b+1104, b+144)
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
	Fn1767(m, b+1088, b+96)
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
	jB = Fn3680(m, b+112)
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
	jW = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(j)>>4)))) = uint8(jN)
	goto g
bs:
	if j&8191 != 0 {
		goto g
	}
	goto aa
br:
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[106]))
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
func Fn1826(m *base.Module) int32 {
	b := m.M
	var cx, a, g, cy, h, i, j, e, d, cz, cA, cB, c, f, k, l int32
	var n, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, o int32
	var p, q, r, s, t, do, u, v, w, x, dp, dq, y, z, A, B int64
	var dr, ds, C, D, E, F, dt, du, G, H, I, J, dv, dw, K, L int64
	var N, O, dx, dy, P, Q, R, S, dz, dA, T, U, V, W, dB, dC int64
	var X, Y, Z, aa, dD, dE, ab, ac, ad, ae, dF, dG, af, ag, ah, ai int64
	var dH, dI, aj, ak, al, am, dJ, dK, an, ao, ap, aq, dL, dM, ar, as int64
	var at, au, dN, dO, av, aw, ax, ay, dP, dQ, az, aA, aB, aC, dR, dS int64
	var aD, aE, aF, aG, dT, dU, aH, aI, aJ, aK, dV, dW, aL, aM, aN, aO int64
	var dX, dY, aP, aQ, aR, aS, dZ, d0, aT, aU, aV, aW, d1, d2, aX, aY int64
	var aZ, a0, d3, d4, a1, a2, a3, a4, d5, d6, a5, a6, a7, a8, d7, d8 int64
	var a9, ba, bb, bc, d9, ea, bd, be, bf, bg, eb, ec, bh, bi, bj, bk int64
	var ed, ee, bl, bm, bn, bo, ef, eg, bp, bq, br, bs, eh, ei, bt, bu int64
	var bv, bw, ej, ek, bx, by, bz, bA, el, em, bB, bC, bD, bE, en, eo int64
	var bF, bG, bH, bI, ep, eq, bJ, bK, bL, bM, er, es, bN, bO, bP, bQ int64
	var et, eu, bR, bS, bT, bU, ev, ew, bV, bW, bX, bY, ex, ey, bZ, b0 int64
	var b1, b2, ez, eA, b3, b4, b5, b6, eB, eC, b7, b8, b9, ca, eD, eE int64
	var cb, cc, cd, ce, eF, eG, cf, cg, ch, ci, eH, eI, cj, ck, cl, cm int64
	var eJ, eK, cn, co, cp, cq, eL, eM, cr, cs, ct, cu, eN, eO, cv, cw int64
	var eP, eQ, eR, eS int64
	cx = m.G0
	a = cx - 3696
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[107]))
	if g != 0 {
		o = g
		goto b
	}
	cy = *(*int32)(unsafe.Add(b, _consts[9]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[108])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[26]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[27])))
	cz = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[28])))
	if uint32(cz) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[27]))) = d + j
	cA = *(*int32)(unsafe.Add(b, _consts[29]))
	*(*uint8)(unsafe.Add(b, uint32(cA+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = cy + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474979856384
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	cC = 0
	*(*int32)(unsafe.Add(b, _consts[107])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(c)
	p = 4676514323512688640
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = p
	q = 4613303445314885481
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = s
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = t
	do = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = q
	Fn1811(m, a+3632, a+2192, a+2176, a+2160, cC)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	u = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = v
	w = 4612367379483415830
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = x
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dq
	Fn1811(m, a+3632, a+2144, a+2128, a+2112, 0)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	y = 4676516522535944192
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = z
	A = 4604418534313441775
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = A
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = B
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ds
	Fn1811(m, a+3632, a+2096, a+2080, a+2064, 0)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	C = 4676517622047571968
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = D
	E = 4601495173785380110
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = E
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = F
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = du
	Fn1811(m, a+3632, a+2048, a+2032, a+2016, 0)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	G = 4676519821070827520
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = H
	I = 4609176140021203710
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = I
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = J
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dw
	Fn1811(m, a+3632, a+2000, a+1984, a+1968, 0)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	K = 4676522020094083072
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = L
	N = 4614256656552045848
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = O
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dy
	Fn1811(m, a+3632, a+1952, a+1936, a+1920, 0)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	P = 4676523119605710848
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = Q
	R = 4604544271217802189
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = R
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = S
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dA
	Fn1811(m, a+3632, a+1904, a+1888, a+1872, 0)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	T = 4676525318628966400
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = U
	V = 4609047870845172685
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = W
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dC
	Fn1811(m, a+3632, a+1856, a+1840, a+1824, 0)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	X = 4676527517652221952
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = Y
	Z = 4679876630070427648
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aa
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dE
	Fn1811(m, a+3632, a+1808, a+1792, a+1776, 10)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ab = 4676528617163849728
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ac
	ad = 4679882127628566528
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ae
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dG
	Fn1811(m, a+3632, a+1760, a+1744, a+1728, 10)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	af = 4676529716675477504
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ag
	ah = 4679880478361124864
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ai
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dI
	Fn1811(m, a+3632, a+1712, a+1696, a+1680, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aj = 4676530816187105280
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ak
	al = 4679881028116938752
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = am
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dK
	Fn1811(m, a+3632, a+1664, a+1648, a+1632, 10)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	an = 4676533015210360832
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ao
	ap = 4679877179826241536
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aq
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dM
	Fn1811(m, a+3632, a+1616, a+1600, a+1584, 10)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ar = 4676535214233616384
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = as
	at = 4679881577872752640
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dO
	Fn1811(m, a+3632, a+1568, a+1552, a+1536, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	av = 4676537413256871936
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aw
	ax = 4679887075430891520
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ay
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dQ
	Fn1811(m, a+3632, a+1520, a+1504, a+1488, 10)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	az = 4676538512768499712
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aA
	aB = 4679873881291358208
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aC
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dS
	Fn1811(m, a+3632, a+1472, a+1456, a+1440, 10)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aD = 4676539612280127488
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aE
	aF = 4679885975919263744
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aG
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dU
	Fn1811(m, a+3632, a+1424, a+1408, a+1392, 10)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = 4676540711791755264
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aI
	aJ = 4679875530558799872
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aK
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dW
	Fn1811(m, a+3632, a+1376, a+1360, a+1344, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aL = 4676541811303383040
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aM
	aN = 4679888174942519296
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aO
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dY
	Fn1811(m, a+3632, a+1328, a+1312, a+1296, 10)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aP = 4676542910815010816
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aQ
	aR = 4679886525675077632
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aR
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aS
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d0
	Fn1811(m, a+3632, a+1280, a+1264, a+1248, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aT = 4676544010326638592
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aU
	aV = 4679876080314613760
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aW
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d2
	Fn1811(m, a+3632, a+1232, a+1216, a+1200, 10)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aX = 4676545109838266368
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aY
	aZ = 4679888724698333184
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a0
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d4
	Fn1811(m, a+3632, a+1184, a+1168, a+1152, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a1 = 4676546209349894144
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = a2
	a3 = 4679871682268102656
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = a4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d6
	Fn1811(m, a+3632, a+1136, a+1120, a+1104, 10)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a5 = 4676548408373149696
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a6
	a7 = 4679870582756474880
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a8
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = d8
	Fn1811(m, a+3632, a+1088, a+1072, a+1056, 10)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a9 = 4676550607396405248
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ba
	bb = 4679873331535544320
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bb
	bc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bc
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ea
	Fn1811(m, a+3632, a+1040, a+1024, a+1008, 10)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bd = 4676552806419660800
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = be
	bf = 4679871132512288768
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bg
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ec
	Fn1811(m, a+3632, a+992, a+976, a+960, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bh = 4676553905931288576
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bi
	bj = 4679870033000660992
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bk
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ee
	Fn1811(m, a+3632, a+944, a+928, a+912, 10)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = 4676555005442916352
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bm
	bn = 4679872232023916544
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bn
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bo
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eg
	Fn1811(m, a+3632, a+896, a+880, a+864, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bp = 4676556104954544128
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bq
	br = 4679872781779730432
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = br
	bs = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bs
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ei
	Fn1811(m, a+3632, a+848, a+832, a+816, 10)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bt = 4676558303977799680
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bu
	bv = 4679883776896008192
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bv
	bw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bw
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ek
	Fn1811(m, a+3632, a+800, a+784, a+768, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bx = 4676559403489427456
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = by
	bz = 4679869483244847104
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bz
	bA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bA
	el = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = em
	Fn1811(m, a+3632, a+752, a+736, a+720, 10)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bB = 4676560503001055232
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bB
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bC
	bD = 4679878279337869312
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bD
	bE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bE
	en = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eo
	Fn1811(m, a+3632, a+704, a+688, a+672, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bF = 4676562702024310784
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bG
	bH = 4679874431047172096
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bH
	bI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bI
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eq
	Fn1811(m, a+3632, a+656, a+640, a+624, 10)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bJ = 4676563801535938560
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bK
	bL = 4679884876407635968
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bL
	bM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bM
	er = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = es
	Fn1811(m, a+3632, a+608, a+592, a+576, 10)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bN = 4676566000559194112
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bN
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bO
	bP = 4679889274454147072
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bP
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bQ
	et = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eu
	Fn1811(m, a+3632, a+560, a+544, a+528, 10)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bR = 4676568199582449664
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bR
	bS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bS
	bT = 4679885426163449856
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bT
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bU
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ew
	Fn1811(m, a+3632, a+512, a+496, a+480, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bV = 4676569299094077440
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bV
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bW
	bX = 4679874980802985984
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bX
	bY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bY
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ey
	Fn1811(m, a+3632, a+464, a+448, a+432, 10)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bZ = 4676571498117332992
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = b0
	b1 = 4679878829093683200
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = b1
	b2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b2
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eA
	Fn1811(m, a+3632, a+416, a+400, a+384, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b3 = 4676573697140588544
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = b4
	b5 = 4679877729582055424
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = b5
	b6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b6
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eC
	Fn1811(m, a+3632, a+368, a+352, a+336, 10)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	b7 = 4676575896163844096
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b8
	b9 = 4679879928605310976
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = b9
	ca = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ca
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eE
	Fn1811(m, a+3632, a+320, a+304, a+288, 10)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	cb = 4676576995675471872
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cb
	cc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cc
	cd = 4679884326651822080
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = cd
	ce = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ce
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eG
	Fn1811(m, a+3632, a+272, a+256, a+240, 10)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	cf = 4676579194698727424
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cf
	cg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cg
	ch = 4679879378849497088
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ch
	ci = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ci
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eI
	Fn1811(m, a+3632, a+224, a+208, a+192, 10)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	cj = 4676589090303377408
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ck
	cl = 4679887625186705408
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cl
	cm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cm
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eK
	Fn1811(m, a+3632, a+176, a+160, a+144, 10)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cn = 4676591289326632960
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cn
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = co
	cp = 4679882677384380416
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cp
	cq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cq
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eM
	Fn1811(m, a+3632, a+128, a+112, a+96, 10)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cr = 4676592388838260736
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cr
	cs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cs
	ct = 4679883227140194304
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ct
	cu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cu
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eO
	Fn1811(m, a+3632, a+80, a+64, a+48, 10)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cv = 4676593488349888512
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cv
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cw
	*(*int64)(unsafe.Add(b, uint32(a))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cw
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eQ
	eR = *(*int64)(unsafe.Add(b, _consts[109]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eR
	eS = *(*int64)(unsafe.Add(b, _consts[110]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eS
	Fn1811(m, a+3632, a+32, a+16, a, 2)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(b, _consts[107]))
	o = dn
b:
	m.G0 = a + 3696
	return o
c:
	cB = Fn3696(m, j, i)
	b = m.M
	c = cB
	goto d
e:
	n = k
	goto f
a:
	return 0
}
