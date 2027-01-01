package p63

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p62"
	"math"
	"unsafe"
)

func Fn48(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aZ, b, a0, a1, a2, c, N, O, z, l, a3, a4, a5, a6, g, a7 int32
	var n, P, Q, a8, R, a9, S, T, ba, d, U, o, bb, p, A, bc int32
	var V, W, X, bd, be, Y, Z, bf, aa, ab, bg, bh, bi, ac, bj, ad int32
	var bk, ae, bl, j, bm, B, af, bn, C, bo, bp, bq, br, ag, q, bs int32
	var r, D, bt, ah, ai, aj, bu, bv, ak, k, bw, s, E, bx, al, am int32
	var an, ao, by, ap, t, bz, u, F, bA, aq, ar, as, bB, bC, at, v int32
	var bD, w, G, bE, au, av, aw, bF, H, ax, bG, bH, bI, bJ, ay, bK int32
	var az, bL, bM, bN int32
	var x, aA, aB, bO, bP, bQ, bR, aC, bS, h, bT, bU, aD, e, aE, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, aF, b6, b7, b8, b9, ca int64
	var cb, cc, cd, aG, ce, aH, aI, cf, cg, ch, ci, cj, ck, cl, cm, aJ int64
	var cn, aK, aL, i, aM, I, aN, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, aO, aP, cy, cz, cA, cB, cC, cD, cE, cF, cG, y, cH, cI, aQ int64
	var f, aR, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aS int64
	var cW, cX, cY, J, aT, aU, K, aV, aW, L, aX, cZ, c0, c1, c2, aY float64
	var c3, c4, c5, c6, c7, c8 float64
	aZ = m.G0
	b = aZ - 5008
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(a0-(b+736)) < 131073 {
		goto c
	}
	Fn1437(m, b+736)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x
	a2 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[2]))))
	z = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(a3) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = l + O
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = 37
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(l)>>4)))) = uint8(a5)
	g = l
s:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a7+g))) = l1
	n = g + 32
	P = 0
t:
	Q = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	R = a8 + n
	*(*uint8)(unsafe.Add(a, uint32(R+-16))) = uint8(Q)
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(R+-24))) = aA
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = a9 + n
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(S+-8))) = aA
	T = P + 2
	if 2 != T {
		n = n + 32
		P = T
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ba+g)+4)) = 2
	d = c + g
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(U)
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aB
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	cW = *(*float64)(unsafe.Add(a, uint32(l3)))
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bO == 7 {
		goto u
	}
	o = 0
v:
	if o == 0 {
		p = a2
		goto w
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bb
w:
	if p == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(A)>>16) != p {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + bc
	W = A & 65535
	X = W << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bP
	cX = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cX
x:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bS
	cY = *(*float64)(unsafe.Add(a, uint32(b)+720))
	be = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = Fn3694(m, be, 6)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Z + bf
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aa))) = Y + 1330
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(Z)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = h
	if 33030144 <= uint32(b+2960) {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bg-(b+2960)) < 131073 {
		goto e
	}
	Fn1437(m, b+2960)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
e:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bU
	Fn3826(m, b+2944, b+592, 145080, 1301984)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ac = Y + 198
	bj = 0
	ad = Fn3694(m, bj, 6)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = ad + bk
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(ad)
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aD
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e
	aE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b5
	Fn508(m, b+2864, b+576, ab, b+560, b+544, b+528, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = J
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aF = base.I64_extend_i32_u(j) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	if 1 < uint32((j+-1)&255) {
		goto y
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = J
	if uint32((j+-1)&255) < 2 {
		L = J
		goto h
	}
	if j&255 == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	bo = Fn3700(m, b+400)
	a = m.M
	if bo != 0 {
		goto i
	}
b:
	ag = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cj == 7 {
		goto z
	}
	q = ag
A:
	if q == 0 {
		r = ag
		goto B
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bs
B:
	if r == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[9])))
	if int32(uint32(D)>>16) != r {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ah = c + bt
	ai = D & 65535
	aj = ai << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ck
	c1 = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = c1
C:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	if base.I32_wrap_i64(aJ) != 7 {
		goto k
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(c2) != 0 {
		goto k
	}
	aK = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
	aL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	aY = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Fn2105(m, b+704, b+288, b+272, b+256)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if base.I32_wrap_i64(I) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = aY
	ak = 0
	if I == 7 {
		goto E
	}
	k = ak
F:
	if k == 0 {
		s = ak
		goto G
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	s = bw
G:
	if s == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[10])))
	if int32(uint32(E)>>16) != s {
		goto l
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	bx = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	al = c + bx
	am = E & 65535
	an = 3
	ao = am << (uint(an) % 32)
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(al+ao+E&65528)+8)) = c3
	*(*uint8)(unsafe.Add(a, uint32(al+am+ao&524224))) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < uint32(an) {
		goto m
	}
	Fn3743(m, k)
	a = m.M
m:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ct
k:
	ap = 0
	c4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cu == 7 {
		goto H
	}
	t = ap
I:
	if t == 0 {
		u = ap
		goto J
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bz
J:
	if u == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[11])))
	if int32(uint32(F)>>16) != u {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aq = c + bA
	ar = F & 65535
	as = ar << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cv
	c5 = *(*float64)(unsafe.Add(a, uint32(aq+as+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = c5
K:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cz
	Fn2502(m, b+2960, b+192, b+176)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	at = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cA == 7 {
		goto L
	}
	v = at
M:
	if v == 0 {
		w = at
		goto N
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bD
N:
	if w == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[12])))
	if int32(uint32(G)>>16) != w {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	au = c + bE
	av = G & 65535
	aw = av << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cB
	c7 = *(*float64)(unsafe.Add(a, uint32(au+aw+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = c7
O:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cF
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = c + H
	c8 = *(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c8
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = y
	if 33030144 <= uint32(b+2960) {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bG-(b+2960)) < 131073 {
		goto p
	}
	Fn1437(m, b+2960)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
p:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	Fn3826(m, b+2944, b+144, 145080, 1301984)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 0
	ay = Fn3694(m, bJ, 6)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	az = ay + bK
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(az))) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(ay)
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aQ
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = f
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	Fn508(m, b+2864, b+128, H, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bM == 0 {
		goto P
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cV
Q:
	m.G0 = b + 5008
	return
a:
	return
r:
	a6 = Fn3716(m, O, 37)
	a = m.M
	g = a6
	goto s
u:
	o = base.I32_trunc_sat_f64_u(cW)
	goto v
d:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	Fn1564(m, b+2960, b+608, 171672, 1428992)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto x
i:
	cc = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	Fn3826(m, b+2960, b+384, 84560, 1429136)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cZ
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	ce = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	Fn3826(m, b+688, b+368, 84576, 1429208)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	aI = 4685979469360398336
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	cf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	Fn2474(m, b+2960, b+352, b+336, b+320)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
h:
	aX = float64(0)
	if base.F64_gt(L, aX)|base.F64_lt(L, aX) != 1 {
		goto b
	}
	goto i
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	K = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = base.I64_extend_i32_u(B) & 255
	af = 1
	if uint32(af) < uint32((B+-1)&255) {
		goto R
	}
	aV = float64(0)
	C = base.F64_gt(K, aV) | base.F64_lt(K, aV) ^ 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	aW = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aW
	L = aW
	goto h
y:
	if j&255 == 0 {
		goto g
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	bm = Fn3700(m, b+432)
	a = m.M
	if bm == 0 {
		goto g
	}
	goto f
R:
	if B&255 == 0 {
		C = af
		goto q
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	bn = Fn3700(m, b+416)
	a = m.M
	C = base.B2i32(bn == 0)
	goto q
z:
	q = base.I32_trunc_sat_f64_u(c0)
	goto A
j:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cm
	Fn1564(m, b+2960, b+304, 148328, 1429280)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto C
D:
	Fn3714(m, 42, 85048)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	k = base.I32_trunc_sat_f64_u(aY)
	goto F
l:
	co = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cr
	Fn1569(m, b+2960, b+240, 148328, b+224, 1429352, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto m
H:
	t = base.I32_trunc_sat_f64_u(c4)
	goto I
n:
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	Fn1564(m, b+2960, b+208, 148328, 1429424)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto K
L:
	v = base.I32_trunc_sat_f64_u(c6)
	goto M
o:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	Fn1564(m, b+2960, b+160, 171672, 1429496)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto O
P:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto Q
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, p, d, u, v, h, i, w, aB, B, C, S, T int32
	var g, aC, aD, aE, aF, aG, aH, U, n, V, D, aI, aJ, aK, W, aL int32
	var aM, aN, aO, e, aP, aQ, E, aR, aS, x, aT, aU, aV, aW, X, aX int32
	var aY, aZ, a0, y, F, a1, a2, a3, G, a4, a5, a6, a7, z, H, a8 int32
	var a9, ba, bb, I, bc, J, j, k int32
	var q, l, bd, be, Y, Z, bf, bg, bh, bi, aa, ab, bj, bk, bl, bm int64
	var o, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ac, K int64
	var bA, ad, bB, bC, ae, L, bD, bE, bF, bG, af, A, bH, bI, bJ, ag int64
	var bK, bL, r, bM, bN, bO, bP, ah, ai, bQ, bR, N, aj, bS, ak, al int64
	var bT, bU, bV, am, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, an, b6 int64
	var ao, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, s int64
	var f, c, co, ap, aq, ar, cp, cq, cr, O, P, cs, as, at, ct, Q float64
	var cu, au, av, aw, cv, R, cw, ax, cx, t float64
	_, _, _, _ = aB, aP, a2, a9
	ay = m.G0
	b = ay - 2848
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(az-(b+768)) < 131073 {
		goto m
	}
	Fn1437(m, b+768)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
m:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	d = p + l1
	u = d + 2880
	v = d + 2872
	h = d + 2848
	i = d + 2840
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = base.B2i32(w != 72)
	B = d + 2816
	C = d + 2808
	S = B
	T = C
	f = float64(0)
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	l = base.I64_extend_i32_u(g) & 255
	c = *(*float64)(unsafe.Add(a, uint32(T)))
	if w != 72 {
		goto x
	}
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(co))))
	aq = base.F64_convert_i32_u(aC)
y:
	if base.F64_lt(f, aq) != 0 {
		goto n
	}
	s = l
	t = c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2848
	return
b:
	return
z:
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2864)))
	cx = *(*float64)(unsafe.Add(a, uint32(d)+2856))
	s = cn
	t = cx
	goto d
n:
	ar = *(*float64)(unsafe.Add(a, uint32(d)+2824))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2832)))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ar
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ab
	if aa != ab {
		goto A
	}
	if base.F64_lt(f, ar) != 0 {
		goto o
	}
	s = l
	t = c
	goto d
B:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	aE = Fn3820(m, b+560, b+544)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != -1 {
		s = l
		t = c
		goto d
	}
	goto n
x:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	Fn2475(m, b+2832, b+576)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ap
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Z
	if Y != Z {
		goto B
	}
	aq = ap
	goto y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	if w != 72 {
		goto C
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	n = base.I32_trunc_sat_f64_u(f)
D:
	if 2147483646 < uint32(n) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		goto q
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = base.I32_trunc_sat_f64_u(cp)
	D = p + V
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aI) <= uint32(n) {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(aJ) <= uint32(n) {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = *(*int64)(unsafe.Add(a, uint32(p+aK+n<<3)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = o
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	if base.I32_wrap_i64(K) != 0 {
		ae = K
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(V)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	Fn2167(m, b+720, b+400, n)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ae = bC
F:
	cr = *(*float64)(unsafe.Add(a, uint32(b)+720))
	L = ae
	O = cr
G:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	e = base.I32_wrap_i64(L)
	aP = base.B2i32(e != 33)
	if e != 33 {
		goto H
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	Fn1906(m, b+688, b+384)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	aQ = Fn3806(m, b+368, 26712, 6)
	a = m.M
	P = base.F64_convert_i32_s(aQ)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = P
	if base.F64_eq(P, float64(0)) != 0 {
		goto r
	}
	E = base.I32_trunc_sat_f64_u(O)
	if e != 7 {
		goto J
	}
	if E == 0 {
		goto r
	}
J:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cs
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	Fn2474(m, b+672, b+352, b+336, b+320)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ag+-1) {
		goto K
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+672))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto s
	}
a:
	goto z
A:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	aG = Fn3820(m, b+528, b+512)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != -1 {
		s = l
		t = c
		goto d
	}
	goto o
e:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ac
	goto f
g:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	L = bz
	O = cq
	goto G
C:
	if w&-129 != 67 {
		goto L
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	Fn1689(m, b+2832, b+464, b+448)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto g
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto M
	}
	U = 0
N:
	n = U
	goto D
M:
	U = -1
	goto N
q:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	Fn2481(m, b+2832, b+432, b+416)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto g
E:
	if o&4398046511104 != 0 {
		W = b + 2832
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
L:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	Fn2481(m, b+2832, b+496, b+480)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto g
H:
	P = base.F64_convert_i32_u(base.B2i32(2 < uint32(e&-5)) & base.B2i32(e&-129 != 67))
	goto I
c:
	S = j
	T = k
	f = base.F64_add(f, float64(1))
	goto w
h:
	if e == 4 {
		goto a
	}
	if J != 0 {
		goto a
	}
	j = u
	k = v
	goto c
i:
	ax = *(*float64)(unsafe.Add(a, uint32(v)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ax
	if g&127 != 67 {
		goto t
	}
	if I&127 != 67 {
		goto t
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	bc = Fn3807(m, b+16, b)
	a = m.M
	J = base.B2i32(bc == 0)
	goto h
O:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	bb = Fn3807(m, b+160, b+144)
	a = m.M
	if bb != 0 {
		j = h
		k = i
		goto c
	}
	goto a
r:
	if e != 33 {
		goto P
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	Fn1906(m, b+592, b+128)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	a4 = Fn3806(m, b+112, 26696, 8)
	a = m.M
	aw = base.F64_convert_i32_s(a4)
Q:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto a
	}
	if e&-129 != 67 {
		goto j
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	Fn2475(m, b+2832, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 4632233691727265792
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ao
	if an != ao {
		goto R
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(cv, float64(50)) == 0 {
		goto j
	}
	goto a
s:
	if e != 72 {
		goto S
	}
	x = p + E
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if aT != 2 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if aU == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aV == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	r = *(*int64)(unsafe.Add(a, uint32(p+aW)))
	if r == 0 {
		goto k
	}
	if uint64(r) <= 18444492273895866367 {
		goto a
	}
	if r&4398046511104 == 0 {
		goto T
	}
	X = b + 2832
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2840)))
	N = bM
U:
	if base.I32_wrap_i64(N) != 0 {
		am = N
		goto V
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(E)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	Fn2167(m, b+2832, b+208, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
u:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	am = bV
V:
	if am&4294967167 != 67 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(C)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(y) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = Q
	F = g & 255
	if F != 1 {
		goto W
	}
	if y&255 != 1 {
		goto X
	}
	if base.F64_eq(c, Q) != 0 {
		j = h
		k = i
		goto c
	}
X:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a1 != 1 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_eq(c, cu) != 0 {
		j = h
		k = i
		goto c
	}
	goto a
K:
	if ag == 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	aS = Fn3700(m, b+304)
	a = m.M
	if aS == 0 {
		goto a
	}
	goto s
Y:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn2481(m, b+2832, b+272, b+256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto u
T:
	N = int64(uint64(r)>>43) & 255
	goto U
S:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	Fn2475(m, b+2832, b+288)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if bP != 1 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_ne(ct, float64(2)) != 0 {
		goto a
	}
	if e&-129 != 67 {
		goto Y
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn1689(m, b+2832, b+240, b+224)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto u
W:
	a2 = base.B2i32(g&127 != 67)
	if g&127 != 67 {
		goto Z
	}
	if y&127 == 67 {
		goto aa
	}
Z:
	if F != y&255 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(Q) {
		j = h
		k = i
		goto c
	}
v:
	au = *(*float64)(unsafe.Add(a, uint32(i)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = au
	if g&127 != 67 {
		goto ab
	}
	if G&127 == 67 {
		goto O
	}
ab:
	if F != G {
		goto a
	}
	if base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(au) {
		j = h
		k = i
		goto c
	}
	goto a
aa:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	a3 = Fn3807(m, b+192, b+176)
	a = m.M
	if a3 != 0 {
		j = h
		k = i
		goto c
	}
	goto v
P:
	if e == 6 {
		goto ac
	}
	av = float64(0)
ad:
	aw = av
	goto Q
ac:
	av = float64(1)
	goto ad
j:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	R = *(*float64)(unsafe.Add(a, uint32(C)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(z) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = R
	H = g & 255
	if H != 1 {
		goto ae
	}
	if z&255 != 1 {
		goto af
	}
	if base.F64_eq(c, R) != 0 {
		goto l
	}
af:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cw = *(*float64)(unsafe.Add(a, uint32(v)))
	J = base.B2i32(a8 != 1) | base.F64_ne(c, cw)
	goto h
R:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	a6 = Fn3820(m, b+80, b+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == -1 {
		goto a
	}
	goto j
l:
	if e == 4 {
		goto a
	}
	j = u
	k = v
	goto c
ae:
	a9 = base.B2i32(g&127 != 67)
	if g&127 != 67 {
		goto ag
	}
	if z&127 == 67 {
		goto ah
	}
ag:
	if H != z&255 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(R) {
		goto l
	}
	goto i
ah:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	ba = Fn3807(m, b+48, b+32)
	a = m.M
	if ba == 0 {
		goto i
	}
	goto l
t:
	if H != I {
		goto a
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(c) != base.I32_trunc_sat_f64_u(ax))
	goto h
}
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var an, b, ao, ap, aq, ar, B, C, D, as, at, f, au, q, E, av int32
	var r, aw, ax, ay, az, aA, aB, F, G, H, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, I, J, K, aL, aM, aN, L, N, O, P, aO, aP, aQ int32
	var c, aR, aS, aT, aU, aV, aW, aX, Q, aY, aZ, a0, a1, a2, a3, t int64
	var a4, a5, a6, a7, o, a8, a9, h, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, d, R, bq, br, bs, bt, bu, bv int64
	var bw, S, s, bx, by, bz, bA, bB, bC, bD, bE, bF, T, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, U, e, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, g, V, W, X, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, Y, ch, ci, Z int64
	var j, aa, u, ab, ac, v, w, x, p, ad, i, cj, k, ae, y, af float64
	var ag, ck, cl, cm, ah, l, ai, z, aj, cn, n, ak, A, al, co, am float64
	an = m.G0
	b = an - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ao-(b+1024)) < 131073 {
		goto f
	}
	Fn1437(m, b+1024)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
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
	aR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aS
	Fn3826(m, b+1008, b+720, 147848, 1316384)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if aT == 1 {
		B = b + 1008
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	Fn1533(m, b+3088, b+704)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = b + 3088
l:
	j = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
n:
	if D&134225920 == 0 {
		goto g
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	Fn3826(m, b+3088, b+688, 145080, 1316456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = Q
	*(*float64)(unsafe.Add(a, uint32(l6))) = ac
	if base.I32_wrap_i64(Q) != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto g
	}
o:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	f = at + l2
	v = base.F64_convert_i32_u(l2)
h:
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	Fn3826(m, b+3088, b+672, 86568, 1316528)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	x = *(*float64)(unsafe.Add(a, uint32(f)+296))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+304)))
	t = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = x
	if t != 1 {
		goto p
	}
	r = base.B2i32(q == 1) & base.F64_eq(w, x)
c:
	p = *(*float64)(unsafe.Add(a, uint32(l7)))
	o = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = p
	if 1 < uint64(o+-1) {
		goto q
	}
	ad = float64(0)
	if base.F64_gt(p, ad)|base.F64_lt(p, ad) != 1 {
		goto d
	}
	i = p
	h = o
i:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = i
	ba = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	Fn3826(m, b+3088, b+608, 86328, 1316600)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if bc != 1 {
		goto r
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_eq(cj, float64(22)) != 0 {
		goto s
	}
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if ay != 9 {
		goto t
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	Fn2006(m, b+944, b+240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
u:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bj == 1 {
		F = b + 944
		goto v
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	Fn1533(m, b+3088, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = b + 3088
v:
	k = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
x:
	if H&134217728 == 0 {
		goto y
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bn
	if 1 < uint64(h+-1) {
		goto z
	}
	ag = float64(0)
	if base.F64_gt(i, ag)|base.F64_lt(i, ag) == 1 {
		goto j
	}
b:
	cf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	Fn3826(m, b+3088, b, 148128, 1330136)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l6))) = am
	if base.I32_wrap_i64(Y) != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto h
	}
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 0 {
		goto A
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
B:
	m.G0 = b + 3104
	return
a:
	return
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		C = 0
		goto C
	}
	aa = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aa)), j)
	if base.F64_lt(u, float64(0)) != 0 {
		goto D
	}
	ab = u
E:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
C:
	D = C
	goto n
D:
	ab = base.F64_add(u, aa)
	goto E
p:
	E = base.I32_wrap_i64(t)
	if E&-129 != 67 {
		goto F
	}
	if q&127 == 67 {
		a4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
		a5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
		a6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = a6
		a7 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
		av = Fn3807(m, b+656, b+640)
		a = m.M
		r = av
		goto c
	}
F:
	if E != q {
		r = 0
		goto c
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(w) == base.I32_trunc_sat_f64_u(x))
	goto c
d:
	i = base.F64_convert_i32_s(r)
	h = 2
	goto i
q:
	if o == 0 {
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	aw = Fn3700(m, b+624)
	a = m.M
	if aw != 0 {
		i = p
		h = o
		goto i
	}
	goto d
s:
	bE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	Fn3826(m, b+3088, b+592, 148144, 1329920)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bG
	if base.I32_wrap_i64(T) != 7 {
		goto b
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(cm) != 0 {
		goto b
	}
	if 1 < uint64(h+-1) {
		goto G
	}
	ah = float64(0)
	if base.F64_gt(i, ah)|base.F64_lt(i, ah) == 1 {
		goto k
	}
e:
	b3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	Fn3826(m, b+912, b+400, 147848, 1330064)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if b5 == 1 {
		L = b + 912
		goto H
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b7
	Fn1533(m, b+3088, b+384)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	L = b + 3088
H:
	n = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
J:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	P = O & 134217728
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(P)
	if P == 0 {
		goto K
	}
	co = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = co
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	V = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	cb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	Fn467(m, b+896, l2, b+368, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
K:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ce
	goto b
t:
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	Fn3826(m, b+3088, b+256, 48512, 1316672)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bi
	goto u
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		G = 0
		goto L
	}
	ae = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ae)), k)
	if base.F64_lt(y, float64(0)) != 0 {
		goto M
	}
	af = y
N:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
L:
	H = G
	goto x
M:
	af = base.F64_add(y, ae)
	goto N
y:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	S = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	cl = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	bx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	Fn3653(m, b+3088, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	R = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	ck = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ck
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn467(m, b+928, l2, b+192, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
z:
	if h == 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	aC = Fn3700(m, b+208)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto j
k:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if aH != 9 {
		goto O
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bK
	Fn2006(m, b+3088, b+544)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bM
P:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if bR == 1 {
		I = b + 928
		goto Q
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bT
	Fn1533(m, b+3088, b+528)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = b + 3088
Q:
	l = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
S:
	if K&134225920 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = v
	U = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = U
	cn = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cn
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	bU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	bW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bU
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	Fn467(m, b+3088, l2, b+512, b+496, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b2
	goto b
G:
	if h == 0 {
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bI
	aG = Fn3700(m, b+576)
	a = m.M
	if aG == 0 {
		goto e
	}
	goto k
O:
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	Fn3826(m, b+3088, b+560, 48512, 1329992)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bQ
	goto P
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		J = 0
		goto T
	}
	ai = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), ai)), l)
	if base.F64_lt(z, float64(0)) != 0 {
		goto U
	}
	aj = z
V:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
T:
	K = J
	goto S
U:
	aj = base.F64_add(z, ai)
	goto V
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		N = 0
		goto W
	}
	ak = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ak)), n)
	if base.F64_lt(A, float64(0)) != 0 {
		goto X
	}
	al = A
Y:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
W:
	O = N
	goto J
X:
	al = base.F64_add(A, ak)
	goto Y
A:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto B
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, aw, ax, d, c, ay, az, aA, aB, y, p, aC, P, e, Q int32
	var z, aD, aE, aF, R, aG, aH, aI, aJ, aK, A, S, f, T, B, aL int32
	var aM, aN, U, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C, V int32
	var W, g, X, D, aZ, a0, a1, Y, a2, a3, a4, a5, a6, a7, a8 int32
	var q, Z, a9, ba, bb, aa, bc, bd, be, bf, bg, bh, bi, r, bj, bk int64
	var h, bl, E, ab, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, k, ac, bA, bB, i, bC, F, ad, bD, bE, G, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, s, bW int64
	var bX, bY, bZ, ae, b0, b1, b2, b3, b4, b5, b6, b7, af, H, j, b8 int64
	var I, ag, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var t, cn, co, cp, cq, cr, cs, ct, cu, J, cv, cw, cx, cy, cz, cA int64
	var cB int64
	var cC, ah, ai, aj, u, ak, l, cD, al, cE, w, x, am, n, cF, an float64
	var cG, K, cH, L, ao, ap, aq, cI, cJ, ar, N, o, cK, as, cL, v float64
	var at, O, au float64
	_ = aC
	av = m.G0
	b = av - 2752
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aw-(b+688)) < 131073 {
		goto p
	}
	Fn1437(m, b+688)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
p:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	cC = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cC
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	Fn2481(m, b+672, b+544, b+528)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aa+-1) {
		goto I
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto q
	}
r:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	Fn3826(m, b+2736, b+496, 148168, 1183184)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	r = bi
	u = aj
J:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	if 1 < uint64(r+-1) {
		goto K
	}
	ak = float64(0)
	if base.F64_gt(u, ak)|base.F64_lt(u, ak) == 1 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2752
	return
a:
	return
q:
	be = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto g
I:
	if aa == 0 {
		goto r
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	az = Fn3700(m, b+512)
	a = m.M
	if az == 0 {
		goto r
	}
	goto q
s:
	l = *(*float64)(unsafe.Add(a, uint32(c)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = l
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1280)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(y) & 255
	p = base.I32_wrap_i64(r)
	aC = base.B2i32(p != 72)
	if p != 72 {
		goto L
	}
	if y&255 != 1 {
		goto h
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto u
	}
	e = base.I32_trunc_sat_f64_u(l)
M:
	if 2147483646 < uint32(e) {
		goto v
	}
	if base.F64_ne(l, base.F64_convert_i32_u(e)) != 0 {
		goto v
	}
	Q = base.I32_trunc_sat_f64_u(u)
	z = d + Q
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aD) <= uint32(e) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(aE) <= uint32(e) {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aF+e<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	ac = 1
	x = base.F64_reinterpret_i64(h)
O:
	am = float64(0)
	if base.F64_gt(x, am)|base.F64_lt(x, am) != 1 {
		goto i
	}
	s = ac
	L = x
w:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	if 1 < uint64(s+-1) {
		goto P
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto x
	}
y:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	Fn3826(m, b+2736, b, 148168, 1183760)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = au
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	r = cB
	u = au
	goto J
K:
	if r == 0 {
		goto t
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	aB = Fn3700(m, b+480)
	a = m.M
	if aB == 0 {
		goto t
	}
	goto s
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(A) & 255
	if p != 72 {
		goto Q
	}
	if A&255 != 1 {
		goto j
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto z
	}
	f = base.I32_trunc_sat_f64_u(n)
R:
	if 2147483646 < uint32(f) {
		goto A
	}
	if base.F64_ne(n, base.F64_convert_i32_u(f)) != 0 {
		goto A
	}
	T = base.I32_trunc_sat_f64_u(u)
	B = d + T
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aL) <= uint32(f) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(aM) <= uint32(f) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aN+f<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto S
	}
	G = 1
	K = base.F64_reinterpret_i64(i)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = K
k:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+608))
	s = bV
	L = cH
	goto w
T:
	if k == 0 {
		goto i
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	aK = Fn3700(m, b+352)
	a = m.M
	if aK != 0 {
		s = k
		L = w
		goto w
	}
	goto i
C:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k
	if 1 < uint64(k+-1) {
		goto T
	}
	ac = k
	x = w
	goto O
d:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	k = bz
	w = cE
	goto C
h:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = by
	Fn2481(m, b+2736, b+432, b+416)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
L:
	if p&-129 != 67 {
		goto h
	}
	if y&255 != 1 {
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	Fn1689(m, b+2736, b+464, b+448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
u:
	if base.F64_gt(l, float64(0)) != 0 {
		goto U
	}
	P = 0
V:
	e = P
	goto M
U:
	P = -1
	goto V
v:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	Fn2481(m, b+2736, b+400, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(Q)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	Fn2167(m, b+2736, b+368, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
N:
	if h&4398046511104 == 0 {
		goto W
	}
	R = b + 2736
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	E = bl
	al = cD
X:
	if base.I32_wrap_i64(E) != 0 {
		k = E
		w = al
		goto C
	}
	goto b
W:
	E = int64(uint64(h)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto X
j:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	Fn2481(m, b+2736, b+304, b+288)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	goto k
Q:
	if p&-129 != 67 {
		goto j
	}
	if A&255 != 1 {
		goto j
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	Fn1689(m, b+2736, b+336, b+320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	goto k
z:
	if base.F64_gt(n, float64(0)) != 0 {
		goto Y
	}
	S = 0
Z:
	f = S
	goto R
Y:
	S = -1
	goto Z
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	Fn2481(m, b+608, b+272, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(T)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	Fn2167(m, b+2736, b+240, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	G = bE
	K = cG
	goto B
S:
	if i&4398046511104 == 0 {
		goto aa
	}
	U = b + 2736
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	F = bC
	an = cF
ab:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		K = an
		goto B
	}
	goto c
aa:
	F = int64(uint64(i)>>43) & 255
	an = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ab
x:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	Fn3826(m, b+2736, b+208, 146928, 1183256)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ae
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aq
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b1
	Fn3826(m, b+2736, b+192, 145080, 1183328)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+2744))
	if aV != 7 {
		goto l
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(cI) != 0 {
		goto l
	}
	if base.I32_wrap_i64(ae) != 7 {
		goto ac
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto m
	}
ac:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	Fn3826(m, b+624, b+176, 145080, 1183400)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aX != 7 {
		goto l
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto m
	}
l:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	Fn514(m, b+2736, l1, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b7
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if af != 7 {
		goto ad
	}
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto m
	}
ad:
	H = af
	N = ar
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	o = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(C) & 255
	V = base.I32_wrap_i64(H)
	if V != 72 {
		goto ae
	}
	if C&255 != 1 {
		goto n
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto E
	}
	g = base.I32_trunc_sat_f64_u(o)
af:
	if 2147483646 < uint32(g) {
		goto F
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto F
	}
	X = base.I32_trunc_sat_f64_u(N)
	D = d + X
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aZ) <= uint32(g) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(a0) <= uint32(g) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+a1+g<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	t = 1
	v = base.F64_reinterpret_i64(j)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	if 1 < uint64(t+-1) {
		goto ah
	}
	at = float64(0)
	if base.F64_gt(v, at)|base.F64_lt(v, at) == 1 {
		goto o
	}
H:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	Fn514(m, b+2736, l1, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cu
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if J != 7 {
		H = J
		N = O
		goto D
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		H = J
		N = O
		goto D
	}
m:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	goto g
P:
	if s == 0 {
		goto y
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	aS = Fn3700(m, b+224)
	a = m.M
	if aS == 0 {
		goto y
	}
	goto x
f:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	t = cm
	v = cL
	goto G
n:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	Fn2481(m, b+2736, b+112, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
ae:
	if V&-129 != 67 {
		goto n
	}
	if C&255 != 1 {
		goto n
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	Fn1689(m, b+2736, b+144, b+128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
E:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ai
	}
	W = 0
aj:
	g = W
	goto af
ai:
	W = -1
	goto aj
F:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn2481(m, b+2736, b+80, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(X)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	Fn2167(m, b+2736, b+48, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto f
ag:
	if j&4398046511104 == 0 {
		goto ak
	}
	Y = b + 2736
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	I = b8
	as = cK
al:
	if base.I32_wrap_i64(I) != 0 {
		t = I
		v = as
		goto G
	}
	goto e
ak:
	I = int64(uint64(j)>>43) & 255
	as = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto al
o:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto g
ah:
	if t == 0 {
		goto H
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	a6 = Fn3700(m, b+32)
	a = m.M
	if a6 == 0 {
		goto H
	}
	goto o
	goto o
}
func Fn645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bj, b, bk, bl, bm, bn, f, bo, I, J, K, bp, L, N, O, P int32
	var bq, Q, R, s, br, bs, bt, S, T, U, V, W, bu, bv, bw, X int32
	var Y, Z, bx, aa, ab, by, bz, bA, bB, ac, ad, ae, af, ag, bC, bD int32
	var ah, bE, bF, ai, aj, ak, al, bG, am, p, bH, bI, bJ, an, ao, ap int32
	var aq, bK, bL int32
	var q, bM, bN, bO, bP, bQ, bR, ar, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, as, at, b3, b4, b5, b6, b7, au, b8, b9, ca, av, aw int64
	var cb, cc, ax, cd, ce, cf, cg, ch, ay, ci, cj, ck, cl, t, cm, cn int64
	var az, aA, co, cp, cq, cr, cs, aB, ct, cu, cv, cw, cx, cy, cz, aC int64
	var aD, cA, cB, cC, aE, r, cD, cE, cF, aF, cG, cH, cI, aG, cJ, u int64
	var aH, aI, aJ, cK, cL, cM, cN, cO, aK, aL, aM, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aN int64
	var v, c4, g, aO, w, aP, h, aQ, x, aR, c5, i, aS, y, aT, j float64
	var aU, z, aV, d, k, aW, A, aX, aY, aZ, B, a0, l, a1, C, a2 float64
	var n, a3, D, a4, a5, a6, o, a7, E, a8, a9, F, ba, bb, bc, c6 float64
	var c7, c, bd, G, be, c8, c9, bf, da, e, bg, H, bh, bi, db float64
	bj = m.G0
	b = bj - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bk-(b+880)) < 131073 {
		goto c
	}
	Fn1437(m, b+880)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bP
	Fn633(m, b+864, l1, b+592, b+576)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	v = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = v
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bS
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	f = bn + l1
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	c4 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bT
	if ar == 1 {
		I = b + 864
		goto i
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	Fn1533(m, b+800, b+560)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	I = b + 800
i:
	g = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	Fn1533(m, b+784, b+544)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
m:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(K & (N ^ -1))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = v
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	c5 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b0
	i = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
o:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b2
	Fn1533(m, b+800, b+528)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
q:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	s = P & (R ^ -1)
	d = base.F64_convert_i32_s(s)
	*(*float64)(unsafe.Add(a, uint32(l3))) = d
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br == 0 {
		goto r
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	at = 4684300515104784384
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	Fn1787(m, b+848, b+512, b+496, -1053101416)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if b5 == 1 {
		S = b + 848
		goto s
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	Fn1533(m, b+800, b+480)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	S = b + 800
s:
	k = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
u:
	aY = base.F64_abs(d)
	if base.F64_lt(aY, float64(9.223372036854776e+18)) != 0 {
		W = s
		goto v
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		V = 0
		goto w
	}
	aZ = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aZ)), d)
	if base.F64_lt(B, float64(0)) != 0 {
		goto x
	}
	a0 = B
y:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
w:
	W = V
v:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(W | U)
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	Fn1569(m, b+864, b+464, 147280, b+448, 1220768, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = 4684301339738505216
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	Fn1787(m, b+800, b+432, b+416, 1918158314)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ax
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	if ax == 1 {
		X = b + 848
		goto z
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	Fn1533(m, b+784, b+400)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	X = b + 784
z:
	l = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
B:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	Fn1533(m, b+704, b+384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
D:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(Z & (ab ^ -1))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	Fn1569(m, b+800, b+368, 147304, b+352, 1220840, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cl
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = t
	if 1 < uint64(t+-1) {
		goto E
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto d
	}
b:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cz
	Fn3826(m, b+800, b+240, 147352, 1220984)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aD
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l5))) = aD
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cB
	bb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_gt(bb, float64(0)) == 0 {
		goto e
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	ah = base.B2i32(cC == 1)
	bc = bb
F:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = v
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1088)))
	c6 = *(*float64)(unsafe.Add(a, uint32(f)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	cD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cF
	Fn2474(m, b+800, b+224, b+208, b+192)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cG
	if aF == 1 {
		ai = b + 832
		goto G
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	Fn1533(m, b+800, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ai = b + 800
G:
	c7 = *(*float64)(unsafe.Add(a, uint32(ai)))
	c = base.F64_sub(float64(31), c7)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cJ
	al = base.I32_wrap_i64(aG)
	if al == 72 {
		goto J
	}
	if al != 0 {
		goto K
	}
	Fn3714(m, 42, 85048)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		J = 0
		goto L
	}
	aO = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aO)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto M
	}
	aP = w
N:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
L:
	K = J
	goto k
M:
	aP = base.F64_add(w, aO)
	goto N
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		L = 0
		goto O
	}
	aQ = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aQ)), h)
	if base.F64_lt(x, float64(0)) != 0 {
		goto P
	}
	aR = x
Q:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
O:
	N = L
	goto m
P:
	aR = base.F64_add(x, aQ)
	goto Q
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		O = 0
		goto R
	}
	aS = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aS)), i)
	if base.F64_lt(y, float64(0)) != 0 {
		goto S
	}
	aT = y
T:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
R:
	P = O
	goto o
S:
	aT = base.F64_add(y, aS)
	goto T
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Q = 0
		goto U
	}
	aU = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(z, float64(0)) != 0 {
		goto V
	}
	aV = z
W:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
U:
	R = Q
	goto q
V:
	aV = base.F64_add(z, aU)
	goto W
r:
	Fn3714(m, 42, 85048)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		T = 0
		goto X
	}
	aW = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(A, float64(0)) != 0 {
		goto Y
	}
	aX = A
Z:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
X:
	U = T
	goto u
Y:
	aX = base.F64_add(A, aW)
	goto Z
x:
	a0 = base.F64_add(B, aZ)
	goto y
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		Y = 0
		goto aa
	}
	a1 = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a1)), l)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ab
	}
	a2 = C
ac:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
aa:
	Z = Y
	goto B
ab:
	a2 = base.F64_add(C, a1)
	goto ac
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aa = 0
		goto ad
	}
	a3 = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a3)), n)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ae
	}
	a4 = D
af:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
ad:
	ab = aa
	goto D
ae:
	a4 = base.F64_add(D, a3)
	goto af
d:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	aA = 4684301889494319104
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aA
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	Fn1787(m, b+832, b+320, b+304, 602325391)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cq == 1 {
		ac = b + 832
		goto ag
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cs
	Fn1533(m, b+784, b+288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ac = b + 784
ag:
	o = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
ai:
	if base.F64_lt(aY, float64(9.223372036854776e+18)) != 0 {
		ag = s
		goto aj
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		af = 0
		goto ak
	}
	a9 = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), a9)), d)
	if base.F64_lt(F, float64(0)) != 0 {
		goto al
	}
	ba = F
am:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
ak:
	ag = af
aj:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(ag | ae)
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn1569(m, b+800, b+272, 147320, b+256, 1220912, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	goto b
E:
	if t == 0 {
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	bz = Fn3700(m, b+336)
	a = m.M
	if bz == 0 {
		goto b
	}
	goto d
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ad = 0
		goto an
	}
	a7 = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a7)), o)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ao
	}
	a8 = E
ap:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
an:
	ae = ad
	goto ai
ao:
	a8 = base.F64_add(E, a7)
	goto ap
al:
	ba = base.F64_add(F, a9)
	goto am
e:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	db = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = base.B2i32(cX != 1) | base.F64_ne(db, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aq)
	if aq != 1 {
		goto aq
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	Fn635(m, b+800, l1, b+32, b+16, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
aq:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 2928
	return
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		aj = 0
		goto ar
	}
	bd = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), bd)), c)
	if base.F64_lt(G, float64(0)) != 0 {
		goto as
	}
	be = G
at:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
ar:
	ak = aj
	goto I
as:
	be = base.F64_add(G, bd)
	goto at
f:
	if ah&1 != 0 {
		e = bc
		goto au
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	Fn1533(m, b+800, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = da
au:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	ap = ao & int32(int64(int32(1)<<(uint(ak)%32))^int64(int32(-1)))
	bi = base.F64_convert_i32_s(ap)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bi
	if 0 < ap {
		ah = 1
		bc = bi
		goto F
	}
	goto e
K:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	Fn1774(m, b+800, b+96, b+80, b+64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cU
	goto f
J:
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	p = base.I32_trunc_sat_f64_u(c)
ax:
	if 2147483646 < uint32(p) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(p)) != 0 {
		goto h
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	aH = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn3791(m, base.I32_trunc_sat_f64_u(c8), p, b+112)
	a = m.M
	aK = u
	bf = float64(-1)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bf
	goto f
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto az
	}
	am = 0
aA:
	p = am
	goto ax
az:
	am = -1
	goto aA
h:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	aJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cK
	Fn1774(m, b+800, b+160, b+144, b+128)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aK = cO
	bf = c9
	goto ay
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		an = 0
		goto aB
	}
	bg = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bg)), e)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aC
	}
	bh = H
aD:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
aB:
	ao = an
	goto aw
aC:
	bh = base.F64_add(H, bg)
	goto aD
}
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, at, b, E, l, n, s, t, u, F, au, av, aw, ax, i, o int32
	var p, q, ay, v, w, az, aA, G, H, aB, aC, I, x, y, k, J int32
	var aD, aE, K, aF, L, aG, N, O, c, d, e, f, g, P, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, z, A, B, a7, Q, R, C, S int32
	var T, a8, D, a9, ba, bb, bc, bd, be int32
	var h, U, bf, bg, bh, V, bi, W, X, Y, Z, aa, bj, bk, bl, bm int64
	var ab, ac, ad, bn, bo, ae, bp, bq, r, br, bs, bt, bu, af, ag, ah int64
	var bv, bw, bx, by, bz, bA, ai, bB, bC, bD, bE, aj, bF, bG, bH, bI int64
	var bJ, bK, bL, ak, bM, bN, bO, bP, bQ, bR, al, am, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, an, b0, b1, b2, b3, b4, b5, b6, b7, b8, ao, b9 int64
	var ca int64
	var cb, cc, cd, ce, ap, aq, cf, cg, ch, ar, as, ci float64
	_, _, _, _, _ = aC, aD, aN, aP, aR
	j = 0
	at = m.G0
	b = at - 2896
	m.G0 = b
	E = -1
	l = j
	n = j
	s = j
	t = j
	u = j
	F = j
m:
	if E == 1 {
		c = l
		d = n
		e = s
		f = t
		g = u
		P = F
		goto g
	}
	if 33030144 <= uint32(b+816) {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(au-(b+816)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = u
	Fn1437(m, b+816)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = aw
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ax + l1
	cb = *(*float64)(unsafe.Add(a, uint32(i)+40))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	o = b + 792
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = o
	p = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = p
	q = i + 40
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	Fn3826(m, b+768, b+400, 85752, 1119104)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bh
	V = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	cc = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = q
	v = i + 96
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = v
	w = i + 88
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	Fn3826(m, b+600, b+384, 94544, 1119176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = H
	W = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[26]))
	if G < aB {
		L = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = q
	aC = 0
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	x = *(*int32)(unsafe.Add(a, _consts[26]))
	if I <= x {
		J = x
		goto n
	}
	y = x
o:
	if y != 0 {
		goto p
	}
	k = 8
q:
	if k < I {
		y = k
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = k
	J = k
n:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[27]))
	K = Fn1433(m, aE, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = K
	if K != 0 {
		goto r
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 2896
	return
s:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	goto c
t:
	if an == 0 {
		goto u
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto c
a:
	a7 = int32(m.ExcTag)
	b6 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a7 == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
g:
	if P != 0 {
		goto x
	}
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = Y
	cd = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cd
	if Y != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	Fn3714(m, 42, 85048)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
i:
	aG = *(*int32)(unsafe.Add(a, _consts[27]))
	N = aG + L*164 + -164
	O = b + 420
	if O == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	c = w
	d = v
	e = o
	f = p
	g = q
	P = 0
	goto g
r:
	aF = *(*int32)(unsafe.Add(a, _consts[25]))
	L = aF
	goto i
p:
	k = y << 1
	goto q
z:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	cf = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cf
	if ah != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	Fn3714(m, 42, 85048)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
e:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = aS + -1
	goto d
x:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = aQ + -1
	af = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 1
	goto d
y:
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	Fn1569(m, b+584, b+368, 85752, b+352, 1119248, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bm
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ab
	ce = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = ce
	if ab != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	Fn3714(m, 42, 85048)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
B:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ac
	ad = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	Fn1569(m, b+552, b+336, 94544, b+320, 1119320, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ae+-1) {
		goto C
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto e
	}
D:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	Fn2485(m, b+520, b+288, b+272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = aO + -1
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 2
	goto d
C:
	if ae == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	aL = Fn3700(m, b+304)
	a = m.M
	if aL == 0 {
		goto e
	}
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	Fn1569(m, b+472, b+256, 85752, b+240, 1119392, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bA
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ai
	cg = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = cg
	if ai != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	Fn3714(m, 42, 85048)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	Fn1569(m, b+456, b+224, 94544, b+208, 1119464, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	ch = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	Fn3826(m, b+680, b+192, 94536, 1119536)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	Fn3826(m, b+664, b+176, 94384, 1119608)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	Fn2485(m, b+648, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+656))
	if 1 < uint64(ak+-1) {
		goto F
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+648))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto j
	}
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	if a4 != 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	Fn3712(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bO = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	Fn3826(m, b+632, b+112, 84560, 1119680)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	Fn3826(m, b+616, b+96, 84576, 1119752)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	am = 4681273559593517056
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	Fn2474(m, b+440, b+80, b+64, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bX
	goto f
F:
	if ak == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	bM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	a0 = Fn3700(m, b+128)
	a = m.M
	if a0 == 0 {
		goto f
	}
	goto j
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if a6 != 2 {
		goto t
	}
	if an == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = g
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	z = b + 32
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A < 6 {
		goto k
	}
	if A&2147483519 == 67 {
		goto k
	}
	ci = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ci) != 0) != 0 {
		B = z
		goto H
	}
k:
	B = b + 16
H:
	b4 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	goto c
v:
	Q = int32(b6)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	C = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 420
	T = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if T == 0 {
		goto l
	}
	if S == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a8 == S {
		goto I
	}
	D = 0
J:
	if D != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(b)+2892))
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2888))
		bb = *(*int32)(unsafe.Add(a, uint32(b)+2884))
		bc = *(*int32)(unsafe.Add(a, uint32(b)+2880))
		bd = *(*int32)(unsafe.Add(a, uint32(b)+2876))
		E = D
		l = bc
		n = bd
		s = bb
		t = ba
		u = a9
		F = R
		goto m
	}
	Fn21(m, C, R)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	D = T
	goto J
u:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto c
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ao, b, ap, aq, ar, c, k, q, r, d, s, as, at, t, au, l int32
	var i, u, av, aw, ax, v, j, ay, w, az, aA, aB, x, aC, aD, y int32
	var g, z, aE, aF, aG, A, h, B, aH, aI, aJ, C, e, aK, aL, D int32
	var aM, aN, aO, E, f, aP, aQ, F, aR, aS, aT, aU, aV, aW, aX int32
	var G, aY, aZ, H, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, I, ba int64
	var bb, bc, bd, be, bf, bg, J, bh, bi, bj, K, bk, bl, L, bm, bn int64
	var bo, bp, N, O, bq, br, bs, P, bt, bu, Q, bv, bw, bx, by, R int64
	var S, bz, bA, bB, bC, bD, bE, bF, bG, n, T, bH, bI, bJ, U, V int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, o, W, bS, bT, bU, X, Y, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, Z, b3, aa, b4, b5, b6, ab, ac, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ad, ch, ae, ci, cj, ck, af int64
	var ag, cl, cm, cn, co, ah, ai, cp, cq, aj, ak, cr, cs, ct, cu int64
	var p, al, am, cv, cw, cx, cy, cz, an, cA, cB, cC, cD, cE, cF, cG float64
	var cH, cI float64
	ao = m.G0
	b = ao - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ap-(b+960)) < 131073 {
		goto b
	}
	Fn1437(m, b+960)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	Fn3826(m, b+944, b+624, 88000, 1469024)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	p = *(*float64)(unsafe.Add(a, uint32(b)+944))
	al = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = al
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = c + l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+320)))
	am = *(*float64)(unsafe.Add(a, uint32(k)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = base.I64_extend_i32_u(q) & 255
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(l4)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	r = 5
	Fn1521(m, b+864, r)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+864))
	d = c + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = am
	cx = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cx
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a7)
	cy = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cy
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cv
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a4)
	cz = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cz
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(a9)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if s != 0 {
		goto d
	}
	as = Fn3794(m, 204888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(as)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	Fn2030(m, b+832, b+608, 1079000, b+592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l2))) = be
	t = base.I32_wrap_i64(H)
	if t != 0 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	an = float64(0)
f:
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto g
	}
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	cA = *(*float64)(unsafe.Add(a, uint32(k)+328))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+336)))
	l = 2
	Fn1521(m, b+880, l)
	a = m.M
	cB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	i = c + base.I32_trunc_sat_f64_u(cB)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = cA
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(l)
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if u != 0 {
		goto i
	}
	av = Fn3794(m, 204944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(av)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	bh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	Fn2030(m, b+832, b+576, 1079072, b+560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	L = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	Fn1788(m, b+928, b+544, b+528, b+512)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
k:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = by
	x = b + 832
	Fn1521(m, x, 2)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = S
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	Fn1569(m, x, b+416, 88288, b+400, 1079216, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	Fn3826(m, b+832, b+384, 88288, 1079288)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bE
	y = 4
	Fn1521(m, b+832, y)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bG
	cD = *(*float64)(unsafe.Add(a, uint32(b)+928))
	g = c + base.I32_trunc_sat_f64_u(cD)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16908802
	n = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = n
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if z != 0 {
		goto l
	}
	aE = Fn3794(m, 205008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aE)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	bH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	Fn2030(m, b+832, b+368, 1079360, b+352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	V = 4680804617884270592
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = V
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	bM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bN
	Fn1788(m, b+832, b+336, b+320, b+304)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bP
	A = 4
	Fn1521(m, b+832, A)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	cE = *(*float64)(unsafe.Add(a, uint32(b)+928))
	h = c + base.I32_trunc_sat_f64_u(cE)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 117572098
	o = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = o
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if B != 0 {
		goto n
	}
	aH = Fn3794(m, 205056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aH)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	bS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	Fn2030(m, b+832, b+288, 1079432, b+272)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
o:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	Y = 4680809015930781696
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Y
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	Fn1788(m, b+832, b+256, b+240, b+224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b2
	C = 4
	Fn1521(m, b+912, C)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+912))
	e = c + base.I32_trunc_sat_f64_u(cF)
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Z
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4607182418800017408
	aL = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(aL)
	cG = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cG
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(b3)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if D != 0 {
		goto p
	}
	aM = Fn3794(m, 205104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aM)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	Fn2030(m, b+832, b+208, 1079504, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
q:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	ac = 4680813413977292800
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ac
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	Fn1788(m, b+832, b+176, b+160, b+144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	E = 4
	Fn1521(m, b+832, E)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cg
	cH = *(*float64)(unsafe.Add(a, uint32(b)+912))
	f = c + base.I32_trunc_sat_f64_u(cH)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ad
	aP = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4607182418800017408
	aQ = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(aQ)
	cI = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cI
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ch)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if F != 0 {
		goto r
	}
	aR = Fn3794(m, 205152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aR)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	ci = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	Fn2030(m, b+832, b+128, 1079576, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
s:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	ag = 4680817812023803904
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ag
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	cn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	Fn1788(m, b+832, b+96, b+80, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = 4679895321768099840
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ah
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aU = Fn3700(m, b+48)
	a = m.M
	if aU == 0 {
		goto t
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	Fn3826(m, b+832, b+32, 85032, 1079648)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn1878(m, b+832, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	Fn1878(m, b+832, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
t:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	m.G0 = b + 3008
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto e
g:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bp
	v = 2
	Fn1521(m, b+896, v)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(b)+896))
	j = c + base.I32_trunc_sat_f64_u(cC)
	ay = 1794
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ay)
	N = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = N
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if w != 0 {
		goto u
	}
	az = Fn3794(m, 204976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(az)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	bq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	Fn2030(m, b+832, b+496, 1079144, b+480)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
v:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	Q = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bw
	Fn1788(m, b+928, b+464, b+448, b+432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = H
	if t != 7 {
		goto h
	}
	an = p
	goto f
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(u)
	goto j
u:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(w)
	goto v
l:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(z)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(B)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(D)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(F)
	goto s
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aF, b, aG, aH, i, d, aI, aJ, B, aK, C, D, E, aL, F, G int32
	var H, aM, aN, aO, aP, aQ, aR, aS, I, J, aT, aU, aV, aW, aX, aY int32
	var aZ, K, a0, L, a1, a2, N, O, P, r, j, a3, a4, a5, a6, g int32
	var a7, Q, k, R, a8, a9, ba, bb, bc, bd, S, T, U, s, l, be int32
	var bf, bg, h, n, V, bh, bi int32
	var c, bj, bk, bl, bm, bn, bo, bp, bq, br, W, X, bs, bt, bu, bv int64
	var bw, bx, Y, by, Z, aa, ab, ac, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, ad, bI, bJ, ae, bK, bL, bM, bN, bO, bP, bQ, af, bR, bS, bT int64
	var bU, ag, t, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, o int64
	var b7, b8, ah, ai, aj, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, u, v, cn, co, cp, cq, cr, cs, ct, cu, ak, cv, cw int64
	var cx, cy, cz, cA, cB, al int64
	var cC, am, f, an, w, ao, cD, e, ap, x, aq, cE, cF, cG, y, ar float64
	var z, A, cH, cI, p, as, cJ, at, au, av, cK, aw, ax, ay, az, q float64
	var aA, aB, aC, aD, cL, aE float64
	aF = m.G0
	b = aF - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aG-(b+912)) < 131073 {
		goto e
	}
	Fn1437(m, b+912)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bk
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if aI != 7 {
		goto k
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(cC) == 0 {
		goto l
	}
k:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	Fn3826(m, b+864, b+592, 122232, 1151000)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(d)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = am
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3344)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(B) & 255
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bn == 1 {
		C = b + 864
		goto m
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	Fn1533(m, b+2960, b+576)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = b + 2960
m:
	f = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	if B&255 == 1 {
		e = am
		goto p
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = br
	Fn1533(m, b+672, b+560)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+672))
	e = cD
p:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	H = G & E
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(H)
	if H == 0 {
		goto s
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
s:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	Fn3826(m, b+816, b+544, 5712, 1151072)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
		goto j
	}
a:
	return
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if aN != 7 {
		goto f
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(cE) != 0 {
		goto f
	}
	bw = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	Fn3826(m, b+2960, b+64, 84560, 1151144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cF
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	by = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	Fn3826(m, b+832, b+48, 84576, 1151216)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
	ab = 4684194137354797056
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn2474(m, b+2960, b+32, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto t
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
u:
	m.G0 = b + 2976
	return
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		D = 0
		goto v
	}
	an = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), an)), f)
	if base.F64_lt(w, float64(0)) != 0 {
		goto w
	}
	ao = w
x:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
v:
	E = D
	goto o
w:
	ao = base.F64_add(w, an)
	goto x
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		F = 0
		goto y
	}
	ap = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ap)), e)
	if base.F64_lt(x, float64(0)) != 0 {
		goto z
	}
	aq = x
A:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
y:
	G = F
	goto r
z:
	aq = base.F64_add(x, ap)
	goto A
f:
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bB
	cG = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cG
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bD
	Fn3826(m, b+832, b+528, 86568, 1151288)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	Fn2493(m, b+640, b+512, b+496)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(ad+-1) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	y = float64(0)
	ar = *(*float64)(unsafe.Add(a, uint32(b)+640))
	I = base.F64_gt(ar, y) | base.F64_lt(ar, y)
	if I != 0 {
		goto C
	}
	z = float64(1)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = z
	if I == 0 {
		goto c
	}
	q = z
g:
	aA = float64(0)
	if base.F64_gt(q, aA)|base.F64_lt(q, aA) != 1 {
		goto b
	}
E:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(b)+888)))
	if ah == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
G:
	if ah == 72 {
		aE = aB
		goto h
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	Fn3826(m, b+688, b+288, 88560, 1673432)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ck
	Fn2474(m, b+2960, b+272, b+256, b+240)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
H:
	if o == 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	a2 = Fn3700(m, b+304)
	a = m.M
	if a2 == 0 {
		goto b
	}
	goto E
c:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	cH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	bK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	Fn2491(m, b+880, b+464, b+448)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	Fn3826(m, b+784, b+432, 86568, 1151360)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	Fn3826(m, b+768, b+416, 144320, 1151432)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if af == 0 {
		p = float64(0)
		goto I
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+768))
	p = base.F64_convert_i32_u(base.B2i32(af != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cI) != 0))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = p
	as = float64(0)
	if base.F64_gt(p, as)|base.F64_lt(p, as) != 0 {
		goto J
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	Fn3826(m, b+736, b+400, 86568, 1151504)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	Fn3826(m, b+720, b+384, 144336, 1151576)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if base.B2i32(ag == 0) == 0 {
		goto K
	}
	at = float64(0)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = at
J:
	t = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	if 1 < uint64(t+-1) {
		goto M
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+752))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto d
	}
i:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b6
	o = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	az = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = az
	if 2 <= uint64(o+-1) {
		goto H
	}
	q = az
	goto g
B:
	if ad != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 4607182418800017408
	goto c
C:
	z = y
	goto D
N:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	J = Fn3700(m, b+480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	if J != 0 {
		goto O
	}
	A = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = A
	if J != 0 {
		q = A
		goto g
	}
	goto c
O:
	A = float64(0)
	goto P
K:
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	at = base.F64_convert_i32_u(base.B2i32(ag != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cJ) != 0))
	goto L
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aZ == 7 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4607182418800017408
R:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	Fn3826(m, b+704, b+352, 144360, 1151648)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if L != 33 {
		goto S
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	Fn1906(m, b+624, b+336)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b3
	a1 = Fn3806(m, b+320, 26696, 8)
	a = m.M
	ay = base.F64_convert_i32_s(a1)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ay
U:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b5
	goto i
M:
	if t == 0 {
		goto d
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	aY = Fn3700(m, b+368)
	a = m.M
	if aY != 0 {
		goto i
	}
	goto d
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	cK = *(*float64)(unsafe.Add(a, uint32(l5)))
	K = base.I32_trunc_sat_f64_u(cK)
	if K != 0 {
		goto V
	}
	aw = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aw
	if K == 0 {
		goto U
	}
	goto R
V:
	aw = float64(1)
	goto W
S:
	if L == 6 {
		goto X
	}
	ax = float64(0)
Y:
	ay = ax
	goto T
X:
	ax = float64(1)
	goto Y
h:
	bb = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(aE))+12))
	if bb == 0 {
		goto Z
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	Fn3826(m, b+2960, b+176, 88560, 1151720)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	cn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	Fn2474(m, b+2960, b+160, b+144, b+128)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	N = base.I32_trunc_sat_f64_u(aB)
	if N != 0 {
		goto aa
	}
	aC = float64(1)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aC
	if N != 0 {
		goto G
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	r = O * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if uint32(a3) <= uint32(j) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = j + P
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = 72
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(j)>>4)))) = uint8(a5)
	g = j
ad:
	a7 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Q + g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	R = g + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, Q+R, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+g))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	aD = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aD
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	cc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	Fn2494(m, b+800, b+224, b+208, b+192)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aE = aD
	goto h
aa:
	aC = float64(0)
	goto ab
ac:
	a6 = Fn3716(m, P, 72)
	a = m.M
	g = a6
	goto ad
Z:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	T = 72
	U = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	s = S * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(be) <= uint32(l) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = l + U
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(l)>>4)))) = uint8(T)
	h = l
af:
	n = i + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	Fn3788(m, h, V, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	cv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	Fn1784(m, b+2960, b+96, b+80)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
	goto b
ae:
	bg = Fn3716(m, U, T)
	a = m.M
	h = bg
	goto af
t:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto u
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ao, b, ap, aq, ar, c, k, q, r, d, s, as, at, t, au, l int32
	var i, u, av, aw, ax, v, j, ay, w, az, aA, aB, x, aC, aD, y int32
	var g, z, aE, aF, aG, A, h, B, aH, aI, aJ, C, e, aK, aL, D int32
	var aM, aN, aO, E, f, aP, aQ, F, aR, aS, aT, aU, aV, aW, aX int32
	var G, aY, aZ, H, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, I, ba int64
	var bb, bc, bd, be, bf, bg, J, bh, bi, bj, K, bk, bl, L, bm, bn int64
	var bo, bp, N, O, bq, br, bs, P, bt, bu, Q, bv, bw, bx, by, R int64
	var S, bz, bA, bB, bC, bD, bE, bF, bG, n, T, bH, bI, bJ, U, V int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, o, W, bS, bT, bU, X, Y, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, Z, b3, aa, b4, b5, b6, ab, ac, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ad, ch, ae, ci, cj, ck, af int64
	var ag, cl, cm, cn, co, ah, ai, cp, cq, aj, ak, cr, cs, ct, cu int64
	var p, al, am, cv, cw, cx, cy, cz, an, cA, cB, cC, cD, cE, cF, cG float64
	var cH, cI float64
	ao = m.G0
	b = ao - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ap-(b+960)) < 131073 {
		goto b
	}
	Fn1437(m, b+960)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	Fn3826(m, b+944, b+624, 88000, 1094408)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	p = *(*float64)(unsafe.Add(a, uint32(b)+944))
	al = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = al
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = c + l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+400)))
	am = *(*float64)(unsafe.Add(a, uint32(k)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = base.I64_extend_i32_u(q) & 255
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(l4)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	r = 5
	Fn1521(m, b+864, r)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+864))
	d = c + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = am
	cx = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cx
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a7)
	cy = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cy
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cv
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a4)
	cz = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cz
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(a9)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if s != 0 {
		goto d
	}
	as = Fn3794(m, 88024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(as)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	Fn2030(m, b+832, b+608, 1053368, b+592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l2))) = be
	t = base.I32_wrap_i64(H)
	if t != 0 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	an = float64(0)
f:
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto g
	}
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	cA = *(*float64)(unsafe.Add(a, uint32(k)+408))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+416)))
	l = 2
	Fn1521(m, b+880, l)
	a = m.M
	cB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	i = c + base.I32_trunc_sat_f64_u(cB)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = cA
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(l)
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if u != 0 {
		goto i
	}
	av = Fn3794(m, 88224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(av)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	bh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	Fn2030(m, b+832, b+576, 1053440, b+560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	L = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	Fn1788(m, b+928, b+544, b+528, b+512)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
k:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = by
	x = b + 832
	Fn1521(m, x, 2)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = S
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	Fn1569(m, x, b+416, 88288, b+400, 1053584, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	Fn3826(m, b+832, b+384, 88288, 1053656)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bE
	y = 4
	Fn1521(m, b+832, y)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bG
	cD = *(*float64)(unsafe.Add(a, uint32(b)+928))
	g = c + base.I32_trunc_sat_f64_u(cD)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16908802
	n = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = n
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if z != 0 {
		goto l
	}
	aE = Fn3794(m, 88320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aE)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	bH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	Fn2030(m, b+832, b+368, 1053728, b+352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	V = 4680804617884270592
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = V
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	bM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bN
	Fn1788(m, b+832, b+336, b+320, b+304)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bP
	A = 4
	Fn1521(m, b+832, A)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	cE = *(*float64)(unsafe.Add(a, uint32(b)+928))
	h = c + base.I32_trunc_sat_f64_u(cE)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 117572098
	o = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = o
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if B != 0 {
		goto n
	}
	aH = Fn3794(m, 88384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aH)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	bS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	Fn2030(m, b+832, b+288, 1053800, b+272)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
o:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	Y = 4680809015930781696
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Y
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	Fn1788(m, b+832, b+256, b+240, b+224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b2
	C = 4
	Fn1521(m, b+912, C)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+912))
	e = c + base.I32_trunc_sat_f64_u(cF)
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Z
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4607182418800017408
	aL = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(aL)
	cG = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cG
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(b3)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if D != 0 {
		goto p
	}
	aM = Fn3794(m, 88448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aM)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	Fn2030(m, b+832, b+208, 1053872, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
q:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	ac = 4680813413977292800
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ac
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	Fn1788(m, b+832, b+176, b+160, b+144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	E = 4
	Fn1521(m, b+832, E)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cg
	cH = *(*float64)(unsafe.Add(a, uint32(b)+912))
	f = c + base.I32_trunc_sat_f64_u(cH)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ad
	aP = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4607182418800017408
	aQ = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(aQ)
	cI = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cI
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ch)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if F != 0 {
		goto r
	}
	aR = Fn3794(m, 88512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aR)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	ci = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	Fn2030(m, b+832, b+128, 1053944, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
s:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	ag = 4680817812023803904
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ag
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	cn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	Fn1788(m, b+832, b+96, b+80, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = 4679895321768099840
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ah
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aU = Fn3700(m, b+48)
	a = m.M
	if aU == 0 {
		goto t
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	Fn3826(m, b+832, b+32, 85032, 1054016)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn1878(m, b+832, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	Fn1878(m, b+832, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
t:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	m.G0 = b + 3008
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto e
g:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bp
	v = 2
	Fn1521(m, b+896, v)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(b)+896))
	j = c + base.I32_trunc_sat_f64_u(cC)
	ay = 1794
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ay)
	N = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = N
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if w != 0 {
		goto u
	}
	az = Fn3794(m, 88256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(az)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	bq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	Fn2030(m, b+832, b+496, 1053512, b+480)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
v:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	Q = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bw
	Fn1788(m, b+928, b+464, b+448, b+432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = H
	if t != 7 {
		goto h
	}
	an = p
	goto f
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(u)
	goto j
u:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(w)
	goto v
l:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(z)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(B)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(D)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(F)
	goto s
}
func Fn1327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C int32
	var c, D, E, F, G, H, I, J, K, L, N, O, P, d, e, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, f, ai, aj, ak, al, am, an, g int64
	var ao, ap, aq, h, i float64
	j = m.G0
	a = j - 4464
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(k-(a+320)) < 131073 {
		goto d
	}
	Fn1437(m, a+320)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = E
	Fn3826(m, a+2416, a+272, 86328, 1230992)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if F != 1 {
		goto g
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	if base.F64_eq(ao, float64(13)) != 0 {
		goto h
	}
g:
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = H
	Fn3826(m, a+2416, a+256, 86328, 1231064)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if I != 1 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	if base.F64_ne(ap, float64(31)) != 0 {
		goto b
	}
h:
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = K
	Fn299(m, a+304, l1, a+240)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = N
	Fn287(m, a+2416, a+224)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = P
	if 33030144 <= uint32(a+2416) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(r-(a+2416)) < 131073 {
		goto e
	}
	Fn1437(m, a+2416)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = T
	Fn894(m, a+2368, l1, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = V
	Fn471(m, a+288, l1, a+144)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+296))
	if v != 7 {
		goto i
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+288))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto j
	}
i:
	W = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	aa = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Y
	Fn300(m, a+2416, l1, a+128, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	if 33030144 <= uint32(a+2416) {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(x-(a+2416)) < 131073 {
		goto f
	}
	Fn1437(m, a+2416)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	ac = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = af
	Fn1325(m, a+2400, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ah
	Fn3826(m, a+2400, a+48, 146928, 1222568)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if 1 < uint64(f+-1) {
		goto k
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 4464
	return
a:
	return
c:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a))) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	Fn1325(m, a+2384, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	if f == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aj
	B = Fn3700(m, a+32)
	b = m.M
	if B == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, aq, ar, as, i, j, at, k, l, au, av, aw, ax int32
	var ay, az, n, aA, aB, aC, aD, aE, aF, o, p, d, q, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var c, aU, aV, aW, aX, r, aY, aZ, s, t, a0, a1, a2, a3, u, v int64
	var a4, a5, a6, a7, w, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, x, e, bs, bt, bu, bv, bw int64
	var f, bx, by, bz, bA, bB, bC, y, bD, bE, z, A, bF, bG, B, C int64
	var D, bH, bI, bJ, bK, bL, bM, E, bN, bO, bP, bQ, bR, F, G, bS int64
	var bT, H, bU, bV, bW, bX, bY, bZ, I, J, b0, b1, K, L, g, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, N, O, cc, cd, P, Q, h int64
	var ce, cf, R, S, cg, ch, ci, cj, T, U, ck, cl, V, W, cm, cn int64
	var co, cp, X, Y, cq, cr, Z, aa, cs, ct, cu, cv int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, cw, cx, cy, al, am float64
	_, _ = ax, ay
	an = m.G0
	b = an - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ao-(b+1200)) < 131073 {
		goto h
	}
	Fn1437(m, b+1200)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq == 5 {
		goto e
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aX
	Fn1451(m, b+3248, b+832, b+816)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if 1 < uint64(r+-1) {
		goto l
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto e
	}
i:
	ax = 0
	be = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = be
	ay = 8
	bf = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bi
	Fn1769(m, b+1152, b+784, b+768)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bn
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 33 {
		goto m
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bp
	Fn1906(m, b+1072, b+752)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = br
	aA = Fn3806(m, b+736, 81240, 8)
	a = m.M
	ai = base.F64_convert_i32_s(aA)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ai
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bw
	Fn2479(m, b+1104, b+720, b+704, b+688, b+672)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bC
	Fn2479(m, b+1168, b+656, b+640, b+624, b+608)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(y+-1) {
		goto o
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto f
	}
p:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = A
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bG
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	Fn2481(m, b+1184, b+576, b+560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = C
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	Fn2481(m, b+3248, b+544, b+528)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = 2
	Fn1521(m, b+992, o)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bK
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	d = p + base.I32_trunc_sat_f64_u(cw)
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cx
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bL)
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cy
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bM)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	if q != 0 {
		goto q
	}
	aG = Fn3794(m, 81328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aG)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	Fn2030(m, b+992, b+512, 1049832, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
r:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bR
	F = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	Fn2481(m, b+960, b+480, b+464)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(H+-1) {
		goto s
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+960))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto g
	}
j:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cj
	T = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn2481(m, b+992, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = W
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn1569(m, b+992, b+176, 3152, b+160, 1050048, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cp
	X = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	Fn2481(m, b+992, b+144, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aa
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn1569(m, b+992, b+112, 3136, b+96, 1050120, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
t:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
k:
	m.G0 = b + 3264
	return
a:
	return
e:
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, _consts[50]))
	ae = *(*float64)(unsafe.Add(a, _consts[51]))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t != 1 {
		goto u
	}
	if s != 1 {
		goto b
	}
	if base.F64_ne(ad, ae) != 0 {
		goto b
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = w
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto k
l:
	if r == 0 {
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aZ
	as = Fn3700(m, b+800)
	a = m.M
	if as == 0 {
		goto i
	}
	goto e
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn1789(m, b+1184, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto v
b:
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = *(*int64)(unsafe.Add(a, _consts[52]))
	ag = *(*float64)(unsafe.Add(a, _consts[53]))
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if v != 1 {
		goto w
	}
	if u != 1 {
		goto d
	}
	if base.F64_ne(af, ag) != 0 {
		goto d
	}
	goto c
u:
	i = base.I32_wrap_i64(s)
	j = base.I32_wrap_i64(t)
	if j&-129 != 67 {
		goto x
	}
	if i&-129 == 67 {
		goto y
	}
x:
	if j != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ad) != base.I32_trunc_sat_f64_u(ae) {
		goto b
	}
	goto c
y:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	at = Fn3807(m, b+80, b+64)
	a = m.M
	if at != 0 {
		goto c
	}
	goto b
w:
	k = base.I32_wrap_i64(u)
	l = base.I32_wrap_i64(v)
	if l&-129 != 67 {
		goto z
	}
	if k&-129 == 67 {
		goto A
	}
z:
	if l != k {
		goto d
	}
	if base.I32_trunc_sat_f64_u(af) == base.I32_trunc_sat_f64_u(ag) {
		goto c
	}
	goto d
A:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	au = 0
	a6 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	av = Fn3807(m, b+48, b+32)
	a = m.M
	if av == au {
		goto d
	}
	goto c
m:
	if n == 6 {
		goto B
	}
	ah = float64(0)
C:
	ai = ah
	goto n
B:
	ah = float64(1)
	goto C
f:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto k
o:
	if y == 0 {
		goto f
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bE
	aD = Fn3700(m, b+592)
	a = m.M
	if aD != 0 {
		goto p
	}
	goto f
q:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto r
g:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bZ
	I = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	Fn2481(m, b+992, b+432, b+416)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = L
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	Fn2474(m, b+1136, b+400, b+384, b+368)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	Fn1569(m, b+992, b+352, 3120, b+336, 1049904, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ca
	cb = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cb
	N = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	Fn2481(m, b+992, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Q
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	Fn2474(m, b+992, b+288, b+272, b+256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = S
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn1569(m, b+992, b+240, 3128, b+224, 1049976, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto t
s:
	if H == 0 {
		goto j
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	aJ = Fn3700(m, b+448)
	a = m.M
	if aJ == 0 {
		goto j
	}
	goto g
	goto g
}
func Fn1480(m *base.Module, l0 int32) {
	a := m.M
	var bz, b, bA, bB, bC, Y, bD, F, f, r, s, Z, aa, bE, h, l int32
	var bF, bG, bH, G, bI, ab, H, t, bJ, bK, ac, bL, bM, bN, bO, ad int32
	var ae, I, u, bP, bQ, bR, af, bS, i, n, bT, bU, bV, J, bW, ag int32
	var K, v, bX, bY, ah, bZ, b0, b1, b2, w, b3, b4, ai, b5, b6, aj int32
	var b7, o, b8, ak, b9, ca, cb, cc, al, cd, am, ce, an, ao, L, x int32
	var cf, cg, ch, ci, y, cj, ck, ap, cl, cm, cn, co, N, aq, ar, as int32
	var at, cp, au, cq, O, av, aw, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, ax, ay, az, P, z, cD, cE, cF, cG, p, cH, aA, A int32
	var aB, aC, aD, aE, cI, cJ, cK, cL, cM, aF, aG, Q, B, cN, cO, cP int32
	var q, C, aH, cQ, cR, cS, cT, cU int32
	var c, cV, cW, aI, R, cX, cY, aJ, aK, S, aL, T, aM, aN, D, aO int64
	var aP, aQ, cZ, c0, c1, aR, U, c2, c3, aS, aT, V, aU, W, aV, aW int64
	var E, aX, aY, aZ, c4, j, c5, c6, g, c7, c8, a0, a1, a2, a3, c9 int64
	var da, db, dc, a4, a5, dd, de, df, dg, dh, di, dj, dk, a6, a7, a8 int64
	var a9, ba, bb, bc, X, dl, dm, bd, be, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, bf int64
	var bg, dZ, d0, d1, d2, d3, d4, d5, d6, bh, d7, d8, d9, ea, eb, bi int64
	var k, bj, bk, ec, ed, ee, ef, bl, bm, eg, eh, ei, ej, ek, el, bn int64
	var d, em, e, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by float64
	_, _, _, _, _, _, _ = bC, bG, bL, bO, bU, bZ, b2
	bz = m.G0
	b = bz - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bA-(b+928)) < 131073 {
		goto f
	}
	Fn1437(m, b+928)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	bC = 0
	Y = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Y + 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	bD = *(*int32)(unsafe.Add(a, _consts[62]))
	F = bD + Y<<4
	d = *(*float64)(unsafe.Add(a, uint32(F)+8))
	f = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	switch r + -4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 11:
		goto t
	}
	if r&-2 != 16 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[63]))
	o = base.I32_trunc_sat_f64_u(d)
	if uint32(b7) <= uint32(o) {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[64]))
	g = *(*int64)(unsafe.Add(a, uint32(b8+o<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
h:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c8
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if b9 != 0 {
		goto i
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(em) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d
	if r != 16 {
		goto w
	}
	Fn1521(m, b+864, 2)
	a = m.M
	a0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	a1 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	a3 = 4692300011952668672
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	Fn1787(m, b+688, b+112, b+96, 132808088)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	Fn1796(m, b+704, b+80, b+64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a4 = 4692300011952668672
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	dd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	Fn2520(m, b+896, b+48, b+32, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
x:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a7
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	cm = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(o) < uint32(cm) {
		goto y
	}
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[64]))
	N = o<<1 + 64
	aq = 3
	ar = Fn1433(m, co, N<<(uint(aq)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[64])) = ar
	as = *(*int32)(unsafe.Add(a, _consts[63]))
	at = (N - as) << (uint(aq) % 32)
	if at == cn {
		goto z
	}
	base.MemoryFill(m, ar+as<<3, int32(0), at)
z:
	*(*int32)(unsafe.Add(a, _consts[63])) = N
y:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto d
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	ba = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ba) {
		goto B
	}
	bb = ba
C:
	X = bb
j:
	cr = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(cr+o<<3))) = X
i:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
b:
	m.G0 = b + 2976
	return
a:
	return
D:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto b
E:
	Fn1480(m, b+896)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	bk = 4679802413035552768
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	ec = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ed
	Fn1519(m, b+720, b+560, b+544, b+528, b+512)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ef
	Fn1480(m, b+880)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	bm = 4680369761035485184
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	eg = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	Fn1790(m, b+704, b+496, b+480, b+464, 1390467095)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = el
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	bx = float64(0)
	if base.F64_ne(d, bx) != 0 {
		goto H
	}
	by = bx
I:
	*(*float64)(unsafe.Add(a, uint32(l0))) = by
	goto b
J:
	cC = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[2]))))
	P = ay * 12
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	cD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(cD) <= uint32(z) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = z + az
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	cF = 72
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(z)>>4)))) = uint8(cF)
	p = z
L:
	cH = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aA + p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	aB = p + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	base.MemoryFill(m, aA+aB, int32(0), int32(32))
	aC = ax + p
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	bt = float64(0)
	bu = base.F64_convert_i32_u(p)
	if base.F64_gt(d, bt) == aD {
		goto M
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	bv = bt
N:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bu
	cI = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if cI == 0 {
		goto O
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bf
	Fn3826(m, b+848, b+448, 81024, 1051416)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn1480(m, b+784)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d4
	Fn2474(m, b+880, b+432, b+416, b+400)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
P:
	bw = base.F64_add(bv, float64(1))
	if base.F64_lt(bw, d) != 0 {
		bv = bw
		goto N
	}
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = bu
	goto b
Q:
	Fn1521(m, b+896, 2)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dE
	bq = float64(0)
	if base.F64_gt(d, bq) == 0 {
		goto R
	}
	br = bq
S:
	Fn1480(m, b+736)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dI
	Fn1480(m, b+864)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cz != 1 {
		goto T
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dO
	Fn1774(m, b+848, b+288, b+272, b+256)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
U:
	bs = base.F64_add(br, float64(1))
	if base.F64_lt(bs, d) != 0 {
		br = bs
		goto S
	}
R:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
	goto b
V:
	Fn1480(m, b+832)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn1480(m, b+816)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	Fn3826(m, b+880, b+240, 81960, 1051344)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	Fn1480(m, b+800)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	bo = float64(0)
	if base.F64_ne(d, bo) != 0 {
		goto W
	}
	bp = bo
X:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bp
	dr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dC
	Fn2517(m, l0, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
w:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dk
	Fn1481(m, b+896, b+128)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto x
c:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	goto b
r:
	al = b + 912
	cd = *(*int32)(unsafe.Add(a, _consts[67]))
	am = f + 4
	if uint32(am) < 8193 {
		goto Y
	}
	ce = Fn3716(m, am, 195)
	a = m.M
	y = ce
k:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = ck + y
	*(*int32)(unsafe.Add(a, uint32(ap))) = f
	if f == cj {
		goto Z
	}
	base.MemoryCopy(m, ap+4, cd+base.I32_trunc_sat_f64_u(d), f)
Z:
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(y)
	goto c
t:
	b6 = *(*int32)(unsafe.Add(a, _consts[68]))
	j = *(*int64)(unsafe.Add(a, uint32(b6+base.I32_trunc_sat_f64_u(d)<<3)))
	if 18444492273895866367 < uint64(j) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
l:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c6
	goto c
s:
	s = f << 1
	Z = s + 4
	if uint32(Z) < 8193 {
		goto ab
	}
	aa = 67
	bE = m.G0
	h = bE - 32
	m.G0 = h
	l = Z
m:
	bF = *(*int32)(unsafe.Add(a, _consts[69]))
	if bF != 0 {
		goto ac
	}
	Fn3718(m)
	a = m.M
	goto m
e:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = b4 + w
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	if s == b3 {
		goto ad
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[67]))
	base.MemoryCopy(m, ai+4, b5+base.I32_trunc_sat_f64_u(d), s)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(w)
	goto c
ab:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+11)>>3))+uint32(_consts[70]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[2]))))
	I = ad * 12
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	if uint32(bP) <= uint32(u) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3]))) = u + ae
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	bR = 67
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(u)>>4)))) = uint8(bR)
	w = u
	goto e
af:
	w = ac
	goto e
ag:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bM
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	cZ = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cZ) >> 20)
	bN = *(*int32)(unsafe.Add(a, _consts[73]))
	bO = Fn3688(m, bN, 33562026, h)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = t + ab
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(t)>>4)))) = uint8(aa)
	ac = t
	goto n
ac:
	bG = 0
	cV = *(*int64)(unsafe.Add(a, _consts[74]))
	cW = *(*int64)(unsafe.Add(a, _consts[75]))
	aI = cV + cW
	R = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	cX = *(*int64)(unsafe.Add(a, _consts[77]))
	if cX < 51 {
		T = R
		goto ai
	}
	cY = *(*int64)(unsafe.Add(a, _consts[78]))
	aJ = cY << 1
	aK = 134217728
	if aJ < aK {
		goto aj
	}
	S = aK
ak:
	if R < S {
		goto al
	}
	aL = R
am:
	T = aL
ai:
	aM = 134217728
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(aN) < uint64(aM) {
		goto an
	}
	D = 0
ao:
	aO = 1048576
	if uint64(aO) < uint64(D) {
		goto ap
	}
	aP = aO
aq:
	if uint64(D) < uint64(T) {
		goto ar
	}
	aQ = T
as:
	if aI < aQ {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, aI)
	a = m.M
at:
	if uint32(l) < 8193 {
		goto au
	}
	bH = Fn3738(m, l, aa)
	a = m.M
	ac = bH
	goto n
aj:
	S = aJ
	goto ak
al:
	aL = S
	goto am
an:
	D = int64(uint64(aM-aN) >> 2)
	goto ao
ap:
	aP = D
	goto aq
ar:
	aQ = aP
	goto as
au:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[70]))))
	bI = Fn3736(m, G)
	a = m.M
	if bI == 0 {
		goto ag
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[2]))))
	H = G * 12
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(bJ) <= uint32(t) {
		l = ab
		goto m
	}
	goto ah
ae:
	af = 67
	bS = m.G0
	i = bS - 32
	m.G0 = i
	n = ae
o:
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	if bT != 0 {
		goto av
	}
	Fn3718(m)
	a = m.M
	goto o
aw:
	w = ah
	goto e
ax:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b0
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	c4 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c4) >> 20)
	b1 = *(*int32)(unsafe.Add(a, _consts[73]))
	b2 = Fn3688(m, b1, 33562026, i)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = v + ag
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(v)>>4)))) = uint8(af)
	ah = v
	goto p
av:
	bU = 0
	c0 = *(*int64)(unsafe.Add(a, _consts[74]))
	c1 = *(*int64)(unsafe.Add(a, _consts[75]))
	aR = c0 + c1
	U = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	c2 = *(*int64)(unsafe.Add(a, _consts[77]))
	if c2 < 51 {
		W = U
		goto az
	}
	c3 = *(*int64)(unsafe.Add(a, _consts[78]))
	aS = c3 << 1
	aT = 134217728
	if aS < aT {
		goto aA
	}
	V = aT
aB:
	if U < V {
		goto aC
	}
	aU = U
aD:
	W = aU
az:
	aV = 134217728
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(aW) < uint64(aV) {
		goto aE
	}
	E = 0
aF:
	aX = 1048576
	if uint64(aX) < uint64(E) {
		goto aG
	}
	aY = aX
aH:
	if uint64(E) < uint64(W) {
		goto aI
	}
	aZ = W
aJ:
	if aR < aZ {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, aR)
	a = m.M
aK:
	if uint32(n) < 8193 {
		goto aL
	}
	bV = Fn3738(m, n, af)
	a = m.M
	ah = bV
	goto p
aA:
	V = aS
	goto aB
aC:
	aU = V
	goto aD
aE:
	E = int64(uint64(aV-aW) >> 2)
	goto aF
aG:
	aY = E
	goto aH
aI:
	aZ = aY
	goto aJ
aL:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[70]))))
	bW = Fn3736(m, J)
	a = m.M
	if bW == 0 {
		goto ax
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[2]))))
	K = J * 12
	v = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	bX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(bX) <= uint32(v) {
		n = ag
		goto o
	}
	goto ay
aa:
	if j&4398046511104 != 0 {
		aj = b + 704
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
u:
	switch r + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto aM
	default:
		goto D
	case 11:
		goto J
	case 12:
		goto Q
	case 13:
		goto V
	case 14:
		goto c
	case 17:
		goto E
	}
v:
	if g&4398046511104 != 0 {
		ak = b + 704
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
Y:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+11)>>3))+uint32(_consts[70]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[2]))))
	L = an * 12
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	cf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if !(uint32(cf) <= uint32(x)) {
		*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = x + ao
		cg = *(*int32)(unsafe.Add(a, _consts[5]))
		ch = 195
		*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(x)>>4)))) = uint8(ch)
		y = x
		goto k
	}
	ci = Fn3716(m, ao, 195)
	a = m.M
	y = ci
	goto k
d:
	X = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
aN:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aO:
	X = base.I64_extend_i32_u(aw) | -2212217395085312
	goto j
B:
	bb = 9221120237041090560
	goto C
q:
	cp = 0
	au = Fn3694(m, cp, 4)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	O = au + cq
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(e, float64(0))
	if uint64(bc) < 4294967296 {
		goto aP
	}
	av = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = av
	aw = au
	goto aO
aP:
	av = 1
	goto aQ
W:
	bp = float64(1)
	goto X
T:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dU
	Fn1774(m, b+704, b+336, b+320, b+304)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dW
	goto U
K:
	cG = Fn3716(m, az, 72)
	a = m.M
	p = cG
	goto L
O:
	Fn1480(m, b+864)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aF = 72
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[2]))))
	Q = aE * 12
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if uint32(cN) <= uint32(B) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = B + aG
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(B)>>4)))) = uint8(aF)
	q = B
aS:
	C = ax + q
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q + 16
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d6
	Fn3788(m, q, aH, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d9
	Fn1784(m, b+704, b+368, b+352)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eb
	goto P
aR:
	cP = Fn3716(m, aG, aF)
	a = m.M
	q = cP
	goto aS
H:
	by = float64(1)
	goto I
}
func Fn1610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, dZ, d0, by, bz, bA, k, bB, d1, d2, d3, bC, d4, d5, l, bD int64
	var d6, d7, d8, d9, ea, bE, eb, ec, v, ed, ee, ef, eg, eh, ei, ej int64
	var ek, w, bF, Y, el, em, en, eo, bG, aD, ep, eq, bH, bI, aE, bJ int64
	var aF, bK, bL, Z, bM, bN, bO, er, es, et, bP, aG, eu, ev, bQ, bR int64
	var aH, bS, aI, bT, bU, aa, bV, bW, bX, ew, bY, ex, ey, ez, eA, bZ int64
	var aJ, n, b0, eB, eC, eD, eE, o, eF, aK, p, b1, eG, eH, eI, eJ int64
	var q, eK, aL int64
	var eL, b, b2, N, eM, eN, eO, aM, b3, b4, b5, aN, eP, eQ, aO, aP int32
	var b6, aQ, ab, ac, eR, b7, b8, b9, ca, aR, ad, cb, aS, cc, cd, aT int32
	var aU, ce, aV, cf, cg, ch, ci, aW, cj, ck, aX, ae, eS, eT, eU, eV int32
	var af, eW, cl, ag, cm, eX, cn, co, aY, ah, eY, eZ, e0, e1, ai, e2 int32
	var cp, aj, cq, e3, e4, cr, e5, e6, cs, aZ, e7, ct, r, e8, cu, ak int32
	var a0, x, e9, fa, fb, fc, fd, fe, ff, O, cv, a1, fg, cw, cx, fh int32
	var cy, d, fi, fj, cz, cA, s, cB, a2, t, al, cC, fk, fl, cD, fm int32
	var cE, cF, cG, a3, fn, fo, fp, cH, fq, fr, cI, y, fs, ft, fu, cJ int32
	var fv, fw, cK, cL, cM, cN, cO, fx, cP, am, a4, z, fy, fz, fA, fB int32
	var fC, fD, cQ, a5, cR, cS, an, fE, fF, ao, h, ap, fG, cT, fH, fI int32
	var fJ, cU, cV, a6, a7, cW, aq, cX, fK, cY, a8, cZ, fL, c0, c1, a9 int32
	var c2, c3, c4, fM, fN, c5, c6, c7, A, g, c8, fO, fP, c, c9, da int32
	var ar, fQ, fR, fS, db, dc, dd, ba, de, df, dg, fT, fU, B, dh, di int32
	var bb, dj, dk, dl, dm, bc, bd, fV, dn, do, dp, P, Q, dq, dr, fW int32
	var C, R, fX, fY, fZ, be, f0, as, bf, D, f1, f2, f3, f4, f5, bg int32
	var f6, f7, f8, f9, ds, at, bh, E, ga, gb, gc, gd, ge, F, S, gf int32
	var gg, gh, bi, gi, au, bj, G, gj, gk, gl, gm, gn, bk, gp, gq, gr int32
	var gs, T, dt, bl, du, bm, f, gt, gu, gv, av, dv, gw, dw, i, dx int32
	var dy, dz, bn, aw, ax, dA, ay, az, dB, gx, dC, dD, bo, aA, gy, gz int32
	var gA, gB, u, dE, dF, aB, dG, dH, j, aC, dI, gC, gD, dJ, gE, bp int32
	var gF, gG, gH, dK, gI, dL, dM, gJ, gK int32
	var gL, gM, U, dN, gN, gO, gP, bq, H, V, br, gQ, e, gR, dO, dP float64
	var dQ, dR, gS, gT, gU, gV, W, gW, gX, dS, dT, dU, gY, gZ, I, g0 float64
	var g1, g2, dV, bs, g3, bt, g4, g5, g6, dW, J, dX, bu, bv, g7, K float64
	var bw, g8, L, dY, bx float64
	_, _, _, _, _, _, _, _, _, _, _, _ = e5, fh, fE, fF, fO, fY, f6, f9, gg, gp, gs, gJ
	X = 0
	eL = m.G0
	b = eL - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d0
	b2 = b + 384
	N = Fn1750(m, b+224, l1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = 0
	eO = m.G0
	aM = eO - 16
	m.G0 = aM
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = b3 + N*24
	gL = *(*float64)(unsafe.Add(a, _consts[79]))
	b5 = base.I32_trunc_sat_f64_u(gL)
	aN = b4 + b5
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eP != 6 {
		aO = eN
		aP = 65535
		goto J
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = 1
	aP = eQ
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if b6 == -1 {
		aV = aO
		cf = aP
		cg = b5
		goto K
	}
	aQ = b6
	ab = aO
	ac = aP
L:
	Fn1730(m, aM, aQ)
	a = m.M
	eR = 0
	gM = *(*float64)(unsafe.Add(a, _consts[79]))
	b7 = base.I32_trunc_sat_f64_u(gM)
	b8 = b3 + aQ*24 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	ca = int32(uint32(b9) >> 16)
	if ca == eR {
		aT = ab
		aU = ac
		goto M
	}
	aR = b9 & 65535
	if aR < ac {
		goto N
	}
	ad = ac
O:
	cb = ad + ab
	aS = aR + ca
	if aS < cb {
		goto P
	}
	cc = aS
Q:
	if ab != 0 {
		goto R
	}
	cd = aS
S:
	aT = cd - ad
	aU = ad
M:
	ce = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if ce != -1 {
		aQ = ce
		ab = aT
		ac = aU
		goto L
	}
	aV = aT
	cf = aU
	cg = b7
K:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b2))) = by
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = by
	if aV != 0 {
		goto T
	}
	ch = 0
U:
	ci = 16
	*(*int32)(unsafe.Add(a, uint32(b4+cg)+20)) = ch | aV<<(uint(ci)%32)
	m.G0 = aM + ci
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aW
	*(*int32)(unsafe.Add(a, _consts[81])) = aW
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[2]))))
	aX = cj * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[3])))
	eS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	if uint32(eS) <= uint32(ae) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[3]))) = ae + ck
	eT = *(*int32)(unsafe.Add(a, _consts[5]))
	eU = 72
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(ae)>>4)))) = uint8(eU)
	af = ae
W:
	eW = 0
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = cl + af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 16
	cm = af + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW
	base.MemoryFill(m, cl+cm, int32(0), int32(128))
	*(*int64)(unsafe.Add(a, _consts[83])) = 72
	eX = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = base.F64_convert_i32_u(af)
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[2]))))
	aY = cn * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
	eY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4])))
	if uint32(eY) <= uint32(ah) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3]))) = ah + co
	eZ = *(*int32)(unsafe.Add(a, _consts[5]))
	e0 = 72
	*(*uint8)(unsafe.Add(a, uint32(eZ+int32(uint32(ah)>>4)))) = uint8(e0)
	ai = ah
Y:
	e2 = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = cp + ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 16
	cq = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(aj))) = eX
	base.MemoryFill(m, cp+cq, int32(0), int32(128))
	*(*int64)(unsafe.Add(a, _consts[85])) = 72
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(ai)
	Fn1743(m, b+384, N, e3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cr = b + 384
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[80]))
	cs = e6 + 1
	aZ = *(*int32)(unsafe.Add(a, _consts[87]))
	if cs <= aZ {
		goto Z
	}
	if aZ != 0 {
		goto aa
	}
	U = float64(4096)
ab:
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ct = base.I32_trunc_sat_f64_s(U)
ac:
	r = ct
ad:
	if r < cs {
		r = r << 1
		goto ad
	}
	if uint32(r) < 8193 {
		goto ae
	}
	e8 = Fn3716(m, r, 0)
	a = m.M
	O = e8
j:
	cv = 2147483647
	if uint32(O) < uint32(cv) {
		goto af
	}
	a1 = cv
ag:
	dN = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(dN, float64(0)) != 0 {
		goto s
	}
	fg = 0
	cw = *(*int32)(unsafe.Add(a, _consts[80]))
	if cw == fg {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cx+a1, cx+base.I32_trunc_sat_f64_u(dN), cw)
s:
	*(*int64)(unsafe.Add(a, _consts[89])) = 195
	fh = 0
	*(*float64)(unsafe.Add(a, _consts[88])) = base.F64_convert_i32_u(a1)
	*(*int32)(unsafe.Add(a, _consts[87])) = r
Z:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(cr))) = bz
	cy = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	gN = *(*float64)(unsafe.Add(a, _consts[88]))
	fi = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gN)+fi))) = uint8(cy)
	fj = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fj + 1
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	gO = *(*float64)(unsafe.Add(a, _consts[84]))
	cz = base.I32_trunc_sat_f64_u(gO)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(cz)
	gP = *(*float64)(unsafe.Add(a, _consts[86]))
	cA = base.I32_trunc_sat_f64_u(gP)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(cA)
	s = d + cA
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if cB == cy {
		goto ah
	}
	a2 = d + cz
	t = 0
	al = d
	cC = cB
	bq = float64(0)
ai:
	if base.F64_ne(bq, base.F64_convert_i32_u(t)) != 0 {
		goto aj
	}
	if uint32(cC) <= uint32(t) {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(fk) <= uint32(t) {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = *(*int64)(unsafe.Add(a, uint32(al+fl)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
l:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
al:
	H = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto t
	}
	cG = base.I32_trunc_sat_f64_s(H)
am:
	a3 = t + 1
	if t == 2147483646 {
		goto an
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(fn) <= uint32(a3) {
		goto m
	}
	fo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(fo) <= uint32(a3) {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = *(*int64)(unsafe.Add(a, uint32(al+fp+8)))
	if l == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(l) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
n:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ec
ap:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if fr != 1 {
		goto aq
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(V, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto u
	}
	y = base.I32_trunc_sat_f64_u(V)
ar:
	if 2147483646 < uint32(y) {
		goto v
	}
	if base.F64_ne(V, base.F64_convert_i32_u(y)) != 0 {
		goto v
	}
	br = float64(0)
	fs = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(fs) <= uint32(y) {
		e = br
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if uint32(ft) <= uint32(y) {
		e = br
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+fu+y<<3)))
	if v == 0 {
		e = br
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto as
	}
	e = base.F64_reinterpret_i64(v)
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cM = base.I32_trunc_sat_f64_s(e)
at:
	gR = *(*float64)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gR)+cG))) = cM
	cN = t + 2
	dO = base.F64_convert_i32_u(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(dO, base.F64_convert_i32_u(cO)) != 0 {
		t = cN
		al = al + 16
		cC = cO
		bq = dO
		goto ai
	}
ah:
	fx = 0
	dP = *(*float64)(unsafe.Add(a, _consts[90]))
	if base.F64_ne(dP, float64(0)) != 0 {
		dR = dP
		goto au
	}
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1)+uint32(_consts[2]))))
	a4 = cP * 12
	z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3])))
	fy = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	if uint32(fy) <= uint32(z) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3]))) = z + am
	fz = *(*int32)(unsafe.Add(a, _consts[5]))
	fA = -2
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(z)>>4)))) = uint8(fA)
	if am == 0 {
		cQ = z
		goto x
	}
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fC+z, fB, am)
	a5 = z
aw:
	*(*int64)(unsafe.Add(a, _consts[91])) = 195
	cR = 2147483647
	if uint32(a5) < uint32(cR) {
		goto ax
	}
	cS = cR
ay:
	dQ = base.F64_convert_i32_u(cS)
	*(*float64)(unsafe.Add(a, _consts[90])) = dQ
	dR = dQ
au:
	an = d + base.I32_trunc_sat_f64_u(dR)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(an))) = w
	fE = 8
	bF = 2
	*(*int64)(unsafe.Add(a, _consts[92])) = bF
	fF = 0
	*(*int64)(unsafe.Add(a, _consts[93])) = w
	*(*int64)(unsafe.Add(a, _consts[94])) = bF
	*(*int64)(unsafe.Add(a, _consts[95])) = w
	Fn1745(m, b+384, N)
	a = m.M
	gS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	gT = *(*float64)(unsafe.Add(a, _consts[79]))
	h = ao + N*24 + base.I32_trunc_sat_f64_u(gT)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch ap + -1 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		A = 1
		goto c
	default:
	}
	if ap&251 != 0 {
		goto aB
	}
	g = 0
b:
	c8 = b + 384
	fO = 0
	fP = m.G0
	c = fP - 64
	m.G0 = c
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	gX = *(*float64)(unsafe.Add(a, _consts[79]))
	da = N
aC:
	dS = float64(0)
	ar = c9 + base.I32_trunc_sat_f64_u(gX) + da*24
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch fQ + -4 {
	case 0:
		goto aD
	default:
		I = dS
	case 2, 5:
		goto aE
	case 4:
		goto aF
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(c8))) = I
	m.G0 = c + 64
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(g0, float64(0)) != 0 {
		P = 1
		Q = fx
		goto h
	}
	dg = 0
	if base.F64_eq(gS, float64(0)) != 0 {
		goto aG
	}
	P = dg
	Q = 0
h:
	dq = *(*int32)(unsafe.Add(a, _consts[80]))
	dr = dq + 40
	if uint32(dr) < 8193 {
		goto aH
	}
	fW = m.G0
	C = fW - 32
	m.G0 = C
	R = dr
y:
	fX = *(*int32)(unsafe.Add(a, _consts[69]))
	if fX != 0 {
		goto aI
	}
	Fn3718(m)
	a = m.M
	goto y
a:
	return 0
N:
	ad = aR
	goto O
P:
	cc = cb
	goto Q
R:
	cd = cc
	goto S
T:
	ch = cf
	goto U
V:
	eV = Fn3716(m, ck, 72)
	a = m.M
	af = eV
	goto W
X:
	e1 = Fn3716(m, co, 72)
	a = m.M
	ai = e1
	goto Y
r:
	e7 = Fn3703(m, U)
	a = m.M
	ct = e7
	goto ac
aa:
	U = base.F64_convert_i32_s(aZ)
	goto ab
ae:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[70]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[2]))))
	a0 = cu * 12
	x = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	if uint32(e9) <= uint32(x) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3]))) = x + ak
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[5]))
	fc = 254
	*(*uint8)(unsafe.Add(a, uint32(fb+int32(uint32(x)>>4)))) = uint8(fc)
	if ak == fa {
		O = x
		goto j
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fe+x, fd, ak)
	O = x
	goto j
aJ:
	ff = Fn3716(m, ak, 0)
	a = m.M
	O = ff
	goto j
af:
	a1 = O
	goto ag
k:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	goto l
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bq
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d3
	Fn1769(m, b+320, b+208, b+192)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto al
ak:
	if k&4398046511104 != 0 {
		cD = b + 384
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
t:
	if base.F64_lt(H, float64(0)) != 0 {
		goto aK
	}
	cE = 2147483647
aL:
	if base.F64_ne(H, H) != 0 {
		goto aM
	}
	cF = cE
aN:
	cG = cF
	goto am
aK:
	cE = -2147483648
	goto aL
aM:
	cF = 0
	goto aN
m:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	goto n
an:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(a3)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d8
	Fn1769(m, b+384, b+176, b+160)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ea
	goto ap
ao:
	if l&4398046511104 != 0 {
		cH = b + 384
		*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto n
o:
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = gQ
	goto d
aq:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ek
	Fn1769(m, b+384, b+144, b+128)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto o
u:
	if base.F64_gt(V, float64(0)) != 0 {
		goto aO
	}
	cI = 0
aP:
	y = cI
	goto ar
aO:
	cI = -1
	goto aP
v:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	Fn1769(m, b+384, b+112, b+96)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto o
as:
	if v&4398046511104 != 0 {
		cJ = b + 384
		*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto o
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
w:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aQ
	}
	cK = 2147483647
aR:
	if base.F64_ne(e, e) != 0 {
		goto aS
	}
	cL = cK
aT:
	cM = cL
	goto at
aQ:
	cK = -2147483648
	goto aR
aS:
	cL = 0
	goto aT
x:
	a5 = cQ
	goto aw
av:
	fD = Fn3716(m, am, 0)
	a = m.M
	cQ = fD
	goto x
ax:
	cS = a5
	goto ay
c:
	g = A
	goto b
aA:
	fH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fH != 0 {
		goto aU
	}
	g = 65535
	goto b
az:
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 65535 < fG {
		goto aV
	}
	cT = 1
aW:
	g = cT
	goto b
aV:
	cT = 2
	goto aW
aU:
	gU = *(*float64)(unsafe.Add(a, _consts[96]))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(gU)+fI<<3)))
	if 65535 < fJ {
		goto aX
	}
	cU = 1
aY:
	g = cU
	goto b
aX:
	cU = 2
	goto aY
aB:
	if ap&253 == 5 {
		g = 0
		goto b
	}
	switch ap + -6 {
	case 0, 3:
		goto aZ
	default:
		A = 0
		goto c
	case 2:
		goto a0
	case 4:
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c4 == c3 {
		A = c3
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fN = Fn1744(m, fM)
	a = m.M
	c5 = fN * c4
	c6 = 65535
	if c5 < c6 {
		goto a1
	}
	c7 = c6
a2:
	A = c7
	goto c
aZ:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cY == -1 {
		A = 0
		goto c
	}
	a8 = cY
	cZ = 0
a3:
	fL = Fn1744(m, a8)
	a = m.M
	c0 = fL + cZ
	c1 = 65535
	if c0 < c1 {
		goto a4
	}
	a9 = c1
a5:
	gW = *(*float64)(unsafe.Add(a, _consts[79]))
	c2 = *(*int32)(unsafe.Add(a, uint32(ao+a8*24+base.I32_trunc_sat_f64_u(gW))+16))
	if c2 != -1 {
		a8 = c2
		cZ = a9
		goto a3
	}
	A = a9
	goto c
a0:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cV == -1 {
		goto z
	}
	a6 = cV
	a7 = 65535
a6:
	cW = Fn1744(m, a6)
	a = m.M
	if cW < a7 {
		goto a7
	}
	aq = a7
a8:
	gV = *(*float64)(unsafe.Add(a, _consts[79]))
	cX = *(*int32)(unsafe.Add(a, uint32(ao+a6*24+base.I32_trunc_sat_f64_u(gV))+16))
	if cX != -1 {
		a6 = cX
		a7 = aq
		goto a6
	}
	if aq == 65535 {
		goto z
	}
	W = base.F64_convert_i32_s(aq)
a9:
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto A
	}
	g = base.I32_trunc_sat_f64_s(W)
	goto b
z:
	W = float64(0)
	goto a9
a7:
	aq = cW
	goto a8
A:
	fK = Fn3703(m, W)
	a = m.M
	g = fK
	goto b
a4:
	a9 = c0
	goto a5
a1:
	c7 = c5
	goto a2
ba:
	I = dS
	goto e
aE:
	df = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if df != -1 {
		da = df
		goto aC
	}
	goto ba
aF:
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if dd != -1 {
		goto bb
	}
	I = float64(1)
	goto e
aD:
	fR = *(*int32)(unsafe.Add(a, _consts[97]))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(fS)
	if fR&4 != 0 {
		goto bc
	}
	dT = float64(0)
bd:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = dT
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Y
	el = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = em
	db = Fn3821(m, c+16, c)
	a = m.M
	if db == 2 {
		goto be
	}
	dc = db
bf:
	I = base.F64_convert_i32_s(dc)
	goto e
bc:
	dT = float64(16)
	goto bd
be:
	dc = 0
	goto bf
bb:
	ba = dd
bg:
	Fn1729(m, c+48, ba)
	a = m.M
	dU = float64(0)
	gY = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(gY, dU) != 0 {
		I = dU
		goto e
	}
	gZ = *(*float64)(unsafe.Add(a, _consts[79]))
	de = *(*int32)(unsafe.Add(a, uint32(c9+ba*24+base.I32_trunc_sat_f64_u(gZ))+16))
	if de != -1 {
		ba = de
		goto bg
	}
	I = float64(1)
	goto e
aG:
	fT = 0
	g1 = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_ne(g1, float64(0)) != 0 {
		P = dg
		Q = fT
		goto h
	}
	fU = 0
	g2 = *(*float64)(unsafe.Add(a, _consts[90]))
	B = 1
	dh = fU
	di = -1
bh:
	bb = B + -1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(g2)+int32(uint32(bb)>>3)))))
	dk = int32(uint32(dj)>>(uint(bb&6)%32)) & 1
	if dk != 0 {
		goto bi
	}
	dl = di
bj:
	dm = int32(uint32(dj)>>(uint(B&7)%32)) & 1
	if dm != 0 {
		goto bk
	}
	bc = dl
bl:
	bd = dh + dk + dm
	if B != 255 {
		B = B + 2
		dh = bd
		di = bc
		goto bh
	}
	fV = 0
	dV = *(*float64)(unsafe.Add(a, _consts[93]))
	if bd != 1 {
		goto B
	}
	if base.F64_ne(dV, float64(0)) != 0 {
		goto B
	}
	P = 2
	Q = bc
	goto h
bi:
	dl = bb
	goto bj
bk:
	bc = B
	goto bl
B:
	dn = 3
	if base.F64_ne(dV, float64(0)) != 0 {
		goto bm
	}
	do = 0
bn:
	if bd != 0 {
		goto bo
	}
	dp = do
bp:
	P = dp
	Q = fV
	goto h
bm:
	do = dn
	goto bn
bo:
	dp = dn
	goto bp
i:
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	dt = 65535
	if g < dt {
		goto bq
	}
	bl = dt
br:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(bl)
	du = 2147483647
	if uint32(T) < uint32(du) {
		goto bs
	}
	bm = du
bt:
	f = d + bm
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	bs = float64(0)
	g3 = *(*float64)(unsafe.Add(a, _consts[93]))
	if base.F64_ne(g3, bs) != 0 {
		goto bu
	}
	bt = bs
bv:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bt
	gt = base.I32_trunc_sat_f64_s(bt)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(gt)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bl)
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(gv)
	g4 = *(*float64)(unsafe.Add(a, _consts[90]))
	av = d + base.I32_trunc_sat_f64_u(g4)
	ex = *(*int64)(unsafe.Add(a, uint32(av)))
	ey = *(*int64)(unsafe.Add(a, uint32(av)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(av)+16))
	eA = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eA
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ez
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ex
	dv = *(*int32)(unsafe.Add(a, _consts[80]))
	if dv == gu {
		goto bw
	}
	g5 = *(*float64)(unsafe.Add(a, _consts[88]))
	base.MemoryCopy(m, f+40, d+base.I32_trunc_sat_f64_u(g5), dv)
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	gw = 0
	g6 = *(*float64)(unsafe.Add(a, _consts[98]))
	dw = base.I32_trunc_sat_f64_u(g6)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(dw)
	i = d + dw
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if dx == gw {
		aL = bY
		bx = bs
		goto C
	}
	dW = base.F64_div(base.F64_convert_i32_u(dx), float64(3))
	J = base.F64_add(dW, dW)
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bn = base.I32_trunc_sat_f64_s(J)
bx:
	aw = 0
	if aw < bn {
		goto by
	}
	ax = aw
bz:
	dA = 4
	if dA < ax {
		goto bA
	}
	ay = dA
bB:
	if 16777217 <= ax {
		goto bC
	}
	az = ay << 3
	dB = az + 16
	if uint32(dB) < 8193 {
		goto bD
	}
	gx = Fn3716(m, dB, 72)
	a = m.M
	u = gx
E:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = dF + u
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ay
	dG = u + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(aB))) = aw
	if az == dE {
		goto bE
	}
	base.MemoryFill(m, dF+dG, int32(0), az)
bE:
	dX = base.F64_convert_i32_u(u)
	bZ = 72
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if dH == 0 {
		aL = bZ
		bx = dX
		goto C
	}
	j = aw
	aC = d
	dI = dH
	bu = float64(0)
bF:
	if j == 2147483647 {
		goto F
	}
	if base.F64_ne(bu, base.F64_convert_i32_u(j)) != 0 {
		goto F
	}
	bv = float64(0)
	aJ = 0
	if uint32(dI) <= uint32(j) {
		K = bv
		o = aJ
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gC) <= uint32(j) {
		K = bv
		o = aJ
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aC+gD)))
	if n == 0 {
		K = bv
		o = aJ
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto bG
	}
	K = base.F64_reinterpret_i64(n)
	o = 1
f:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	eF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eF
	Fn3799(m, b+384, u, b+48)
	a = m.M
	bp = j + 1
	if j == 2147483646 {
		goto bH
	}
	bw = float64(0)
	aK = 0
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(gF) <= uint32(bp) {
		L = bw
		q = aK
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gG) <= uint32(bp) {
		L = bw
		q = aK
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aC+gH+8)))
	if p == 0 {
		L = bw
		q = aK
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto bI
	}
	L = base.F64_reinterpret_i64(p)
	q = 1
g:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	eK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	Fn3799(m, b+384, u, b)
	a = m.M
	dL = j + 3
	dY = base.F64_convert_i32_u(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(dY, base.F64_convert_i32_u(dM)) != 0 {
		j = dL
		aC = aC + 24
		dI = dM
		bu = dY
		goto bF
	}
	aL = bZ
	bx = dX
C:
	*(*int64)(unsafe.Add(a, _consts[99])) = aL
	gJ = 0
	*(*float64)(unsafe.Add(a, _consts[100])) = bx
	gK = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[102])) = gK
	m.G0 = b + 400
	return bm
aH:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dq+47)>>3))+uint32(_consts[70]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[2]))))
	bh = ds * 12
	E = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	ga = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4])))
	if uint32(ga) <= uint32(E) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3]))) = E + at
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[5]))
	gd = 254
	*(*uint8)(unsafe.Add(a, uint32(gc+int32(uint32(E)>>4)))) = uint8(gd)
	if at == gb {
		T = E
		goto i
	}
	base.MemoryFill(m, d+E, int32(0), at)
	T = E
	goto i
bK:
	T = bg
	goto i
bL:
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = f7
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	er = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(er) >> 20)
	f8 = *(*int32)(unsafe.Add(a, _consts[73]))
	f9 = Fn3688(m, f8, 33562026, C)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = C + 32
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[3]))) = D + as
	f2 = *(*int32)(unsafe.Add(a, _consts[5]))
	f3 = -2
	*(*uint8)(unsafe.Add(a, uint32(f2+int32(uint32(D)>>4)))) = uint8(f3)
	if as == 0 {
		bg = D
		goto p
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, f5+D, f4, as)
	bg = D
	goto p
aI:
	fY = 0
	en = *(*int64)(unsafe.Add(a, _consts[74]))
	eo = *(*int64)(unsafe.Add(a, _consts[75]))
	bG = en + eo
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	ep = *(*int64)(unsafe.Add(a, _consts[77]))
	if ep < 51 {
		aF = aD
		goto bN
	}
	eq = *(*int64)(unsafe.Add(a, _consts[78]))
	bH = eq << 1
	bI = 134217728
	if bH < bI {
		goto bO
	}
	aE = bI
bP:
	if aD < aE {
		goto bQ
	}
	bJ = aD
bR:
	aF = bJ
bN:
	bK = 134217728
	bL = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(bL) < uint64(bK) {
		goto bS
	}
	Z = 0
bT:
	bM = 1048576
	if uint64(bM) < uint64(Z) {
		goto bU
	}
	bN = bM
bV:
	if uint64(Z) < uint64(aF) {
		goto bW
	}
	bO = aF
bX:
	if bG < bO {
		goto bY
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, bG)
	a = m.M
bY:
	if uint32(R) < 8193 {
		goto bZ
	}
	fZ = Fn3738(m, R, 0)
	a = m.M
	bg = fZ
	goto p
bO:
	aE = bH
	goto bP
bQ:
	bJ = aE
	goto bR
bS:
	Z = int64(uint64(bK-bL) >> 2)
	goto bT
bU:
	bN = Z
	goto bV
bW:
	bO = bN
	goto bX
bZ:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[70]))))
	f0 = Fn3736(m, be)
	a = m.M
	if f0 == 0 {
		goto bL
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[2]))))
	bf = be * 12
	D = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[3])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	if uint32(f1) <= uint32(D) {
		R = as
		goto y
	}
	goto bM
bJ:
	ge = m.G0
	F = ge - 32
	m.G0 = F
	S = at
G:
	gf = *(*int32)(unsafe.Add(a, _consts[69]))
	if gf != 0 {
		goto b0
	}
	Fn3718(m)
	a = m.M
	goto G
b1:
	T = bk
	goto i
b2:
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(F+16))) = gq
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	ew = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = int64(uint64(ew) >> 20)
	gr = *(*int32)(unsafe.Add(a, _consts[73]))
	gs = Fn3688(m, gr, 33562026, F)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = F + 32
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3]))) = G + au
	gk = *(*int32)(unsafe.Add(a, _consts[5]))
	gl = -2
	*(*uint8)(unsafe.Add(a, uint32(gk+int32(uint32(G)>>4)))) = uint8(gl)
	if au == 0 {
		bk = G
		goto q
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gn+G, gm, au)
	bk = G
	goto q
b0:
	gg = 0
	es = *(*int64)(unsafe.Add(a, _consts[74]))
	et = *(*int64)(unsafe.Add(a, _consts[75]))
	bP = es + et
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	eu = *(*int64)(unsafe.Add(a, _consts[77]))
	if eu < 51 {
		aI = aG
		goto b4
	}
	ev = *(*int64)(unsafe.Add(a, _consts[78]))
	bQ = ev << 1
	bR = 134217728
	if bQ < bR {
		goto b5
	}
	aH = bR
b6:
	if aG < aH {
		goto b7
	}
	bS = aG
b8:
	aI = bS
b4:
	bT = 134217728
	bU = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(bU) < uint64(bT) {
		goto b9
	}
	aa = 0
ca:
	bV = 1048576
	if uint64(bV) < uint64(aa) {
		goto cb
	}
	bW = bV
cc:
	if uint64(aa) < uint64(aI) {
		goto cd
	}
	bX = aI
ce:
	if bP < bX {
		goto cf
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, bP)
	a = m.M
cf:
	if uint32(S) < 8193 {
		goto cg
	}
	gh = Fn3738(m, S, 0)
	a = m.M
	bk = gh
	goto q
b5:
	aH = bQ
	goto b6
b7:
	bS = aH
	goto b8
b9:
	aa = int64(uint64(bT-bU) >> 2)
	goto ca
cb:
	bW = aa
	goto cc
cd:
	bX = bW
	goto ce
cg:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[70]))))
	gi = Fn3736(m, bi)
	a = m.M
	if gi == 0 {
		goto b2
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[2]))))
	bj = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if uint32(gj) <= uint32(G) {
		S = au
		goto G
	}
	goto b3
bq:
	bl = g
	goto br
bs:
	bm = T
	goto bt
bu:
	bt = float64(1)
	goto bv
D:
	if base.F64_lt(J, float64(0)) != 0 {
		goto ch
	}
	dy = 2147483647
ci:
	if base.F64_ne(J, J) != 0 {
		goto cj
	}
	dz = dy
ck:
	bn = dz
	goto bx
ch:
	dy = -2147483648
	goto ci
cj:
	dz = 0
	goto ck
by:
	ax = bn
	goto bz
bA:
	ay = ax
	goto bB
bC:
	Fn3784(m, base.I64_extend_i32_u(ay))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+23)>>3))+uint32(_consts[70]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[2]))))
	bo = dC * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	gy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if !(uint32(gy) <= uint32(aA)) {
		*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3]))) = aA + dD
		gz = *(*int32)(unsafe.Add(a, _consts[5]))
		gA = 72
		*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(aA)>>4)))) = uint8(gA)
		u = aA
		goto E
	}
	gB = Fn3716(m, dD, 72)
	a = m.M
	u = gB
	goto E
H:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	K = g7
	o = eE
	goto f
F:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bu
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	eB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	eD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	Fn1769(m, b+384, b+80, b+64)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto H
bG:
	if n&4398046511104 != 0 {
		dJ = b + 384
		*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto H
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	o = int64(uint64(n)>>43) & 255
	goto f
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	L = g8
	q = eJ
	goto g
bH:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(bp)
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	eG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	eI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	Fn1769(m, b+384, b+32, b+16)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto I
bI:
	if p&4398046511104 != 0 {
		dK = b + 384
		*(*int64)(unsafe.Add(a, uint32(dK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto I
	}
	L = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	q = int64(uint64(p)>>43) & 255
	goto g
}
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eg, eh, b, c, a5, p, ca, ei, ai, aj, N, cb, cc, O, a6, cd int32
	var ce, a7, cf, cg, ch, g, ak, a8, ci, cj, a9, ba, bb, P, ck, ej int32
	var al, am, Q, cl, cm, R, bc, cn, co, bd, cp, cq, cr, q, be, cs int32
	var ek, r, S, el, em, en, bf, eo, an, bg, s, ep, eq, er, es, et int32
	var bh, eu, ev, ew, ex, ct, ao, bi, t, ey, ez, eA, eB, eC, u, T int32
	var eD, eE, eF, bj, eG, ap, bk, v, eH, eI, eJ, eK, eL, bl, eM, eN int32
	var eO, eP, aq, cu, cv, ar, bm, bn, as, cw, cx, cy, cz, j, w, h int32
	var x, eQ, cA, cB, d, eR, bo, bp, cC, bq, k, cD, eS, y, U, eT int32
	var eU, eV, br, eW, at, bs, z, eX, eY, eZ, e0, e1, bt, e2, e3, e4 int32
	var e5, cE, au, bu, A, e6, e7, e8, e9, fa, B, V, fb, fc, fd, bv int32
	var fe, av, bw, C, ff, fg, fh, fi, fj, bx, fk, fl, fm, fn, W, cF int32
	var aw, cG, by, ax, cH, fo, fp, X, Y, Z, cI, ay, fq, aa, cJ, cK int32
	var cL, fr, cM, fs, ft, cN, cO, fu, fv, cP, cQ, az, aA, aB, aC, aD int32
	var bz, bA, bB, bC, cR, aE, ab, bD, fw, fx, i, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bE, aF, cS, fO, D int32
	var ac, fP, fQ, fR, bF, fS, aG, bG, E, fT, fU, fV, fW, fX, bH, fY int32
	var fZ, f0, f1, cT, aH, bI, F, f2, f3, f4, f5, f6, G, ad, f7, f8 int32
	var f9, bJ, ga, aI, bK, H, gb, gc, gd, ge, gf, bL, gg, gh, gi, gj int32
	var ae, cU, aJ, cV, aK, cW, cX int32
	var gk, aL, I, e, gl, gm, aM, J, f, l, aN, cY, cZ, bM, af, K float64
	var c0, c1, gn, gp, gq, ag, c2, c3, aO, L, gr, gs, aP, c4, c5, aQ float64
	var gt, n, c6, aR, aS, bN, bO, c7, c8, c9, gu, da float64
	var bP, gv, gw, db, gx, dc, gy, gz, dd, bQ, gA, gB, de, df, bR, dg int64
	var bS, dh, di, aT, dj, dk, dl, gC, gD, gE, dm, bT, gF, gG, dn, do int64
	var bU, dp, bV, dq, dr, aU, ds, dt, du, gH, dv, o, gI, gJ, gK, gL int64
	var gM, gN, dw, bW, gO, gP, dx, dy, bX, dz, bY, dA, dB, aV, dC, dD int64
	var dE, gQ, gR, gS, dF, bZ, gT, gU, dG, dH, b0, dI, b1, dJ, dK, aW int64
	var dL, dM, dN, gV, dO, aX, gW, gX, gY, dP, aY, gZ, g0, g1, dQ, dR int64
	var g2, b2, dS, g3, g4, g5, ah, g6, g7, g8, g9, ha, hb, hc, hd, aZ int64
	var b3, he, hf, a0, dT, a1, hg, hh, hi, dU, a2, hj, hk, hl, dV, dW int64
	var hm, dX, hn, ho, dY, b4, hp, hq, dZ, d0, b5, d1, b6, d2, d3, a3 int64
	var d4, d5, d6, hr, hs, ht, d7, b7, hu, hv, d8, d9, b8, ea, b9, eb int64
	var ec, a4, ed, ee, ef, hw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = em, eu, ex, eE, eM, eP, eU, e2, e5, fc, fk, fn, fQ, fY, f1, f8
	_, _ = gg, gj
	eg = 0
	eh = m.G0
	b = eh - 432
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gk = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = base.I32_trunc_sat_f64_u(gk)
	p = c + a5
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if ca != -1 {
		g = ca
		goto s
	}
	aL = float64(0)
	ei = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c+(ei-ai)+-4)))
	if aj < 0 {
		e = aL
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= N {
		goto P
	}
	O = 1
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < a6 {
		goto Q
	}
	if aj < ai {
		e = aL
		goto b
	}
	I = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aj-ai), base.F64_convert_i32_u(O)))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto t
	}
	a7 = base.I32_trunc_sat_f64_s(I)
R:
	if a7 < 0 {
		e = aL
		goto b
	}
	cf = a7
S:
	e = base.F64_convert_i32_u(cf)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto u
	}
	g = base.I32_trunc_sat_f64_s(e)
s:
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	gl = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = c + base.I32_trunc_sat_f64_u(gl)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	if a8&33 != 32 {
		ba = eg
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cj = 0
	if cj < ci {
		goto T
	}
	a9 = cj
U:
	if a9 <= g {
		ba = a9
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gw
i:
	m.G0 = b + 432
	return
P:
	if !(85 <= uint32(N)) {
		O = 2
		goto h
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto h
	}
	if N == 90 {
		goto V
	}
	cb = 8
W:
	if N == 89 {
		goto X
	}
	cc = cb
Y:
	O = cc
	goto h
V:
	cb = 4
	goto W
X:
	cc = 2
	goto Y
t:
	if base.F64_lt(I, float64(0)) != 0 {
		goto Z
	}
	cd = 2147483647
aa:
	if base.F64_ne(I, I) != 0 {
		goto ab
	}
	ce = cd
ac:
	a7 = ce
	goto R
Q:
	if a6*O+ai <= aj {
		cf = a6
		goto S
	}
	e = aL
	goto b
Z:
	cd = -2147483648
	goto aa
ab:
	ce = 0
	goto ac
u:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ad
	}
	cg = 2147483647
ae:
	if base.F64_ne(e, e) != 0 {
		goto af
	}
	ch = cg
ag:
	g = ch
	goto s
ad:
	cg = -2147483648
	goto ae
af:
	ch = 0
	goto ag
v:
	db = 195
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dc = gx & 4294967295
	bb = base.B2i32(bP == db) & base.B2i32(dc == db)
	gm = *(*float64)(unsafe.Add(a, uint32(l3)))
	P = c + base.I32_trunc_sat_f64_u(gm)
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if ck != -1 {
		q = ck
		goto w
	}
	aM = float64(0)
	ej = *(*int32)(unsafe.Add(a, uint32(P)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c+(ej-al)+-4)))
	if am < 0 {
		f = aM
		goto c
	}
	Q = base.I32_wrap_i64(dc)
	if 83 <= Q {
		goto ah
	}
	R = 1
j:
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if -1 < bc {
		goto ai
	}
	if am < al {
		f = aM
		goto c
	}
	J = base.F64_floor(base.F64_div(base.F64_convert_i32_s(am-al), base.F64_convert_i32_u(R)))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bd = base.I32_trunc_sat_f64_s(J)
aj:
	if bd < 0 {
		f = aM
		goto c
	}
	cp = bd
ak:
	f = base.F64_convert_i32_u(cp)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto y
	}
	q = base.I32_trunc_sat_f64_s(f)
w:
	be = q + g
	if bb == 0 {
		l = float64(0)
		goto z
	}
	cs = be + 24
	if uint32(cs) < 8193 {
		goto al
	}
	ek = m.G0
	r = ek - 32
	m.G0 = r
	S = cs
A:
	el = *(*int32)(unsafe.Add(a, _consts[69]))
	if el != 0 {
		goto am
	}
	Fn3718(m)
	a = m.M
	goto A
T:
	a9 = ci
	goto U
ah:
	if !(85 <= uint32(Q)) {
		R = 2
		goto j
	}
	if !(87 <= uint32(Q)) {
		R = 4
		goto j
	}
	if Q == 90 {
		goto an
	}
	cl = 8
ao:
	if Q == 89 {
		goto ap
	}
	cm = cl
aq:
	R = cm
	goto j
an:
	cl = 4
	goto ao
ap:
	cm = 2
	goto aq
x:
	if base.F64_lt(J, float64(0)) != 0 {
		goto ar
	}
	cn = 2147483647
as:
	if base.F64_ne(J, J) != 0 {
		goto at
	}
	co = cn
au:
	bd = co
	goto aj
ai:
	if bc*R+al <= am {
		cp = bc
		goto ak
	}
	f = aM
	goto c
ar:
	cn = -2147483648
	goto as
at:
	co = 0
	goto au
y:
	if base.F64_lt(f, float64(0)) != 0 {
		goto av
	}
	cq = 2147483647
aw:
	if base.F64_ne(f, f) != 0 {
		goto ax
	}
	cr = cq
ay:
	q = cr
	goto w
av:
	cq = -2147483648
	goto aw
ax:
	cr = 0
	goto ay
z:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ar = base.I32_trunc_sat_f64_s(l)
az:
	bm = a8 & 1
	bn = be + 16
	if ba <= g {
		goto aA
	}
	as = 0
	aN = float64(0)
	dv = 195
	if bm != 0 {
		aA = bn
		aB = as
		aR = aN
		aZ = dv
		aC = as
		aD = ar
		aS = aN
		goto d
	}
	bz = bn
	bA = as
	bN = aN
	b3 = dv
	bB = as
	bC = ar
	bO = aN
C:
	if base.F64_ne(bN, float64(0)) != 0 {
		cR = bz
		aE = bA
		a0 = b3
		ab = bB
		bD = bC
		c7 = bO
		goto D
	}
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hf
	goto i
e:
	l = base.F64_convert_i32_u(aq)
	goto z
al:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be+31)>>3))+uint32(_consts[70]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[2]))))
	bi = ct * 12
	t = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	ey = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[4])))
	if uint32(ey) <= uint32(t) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3]))) = t + ao
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	eB = 254
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(t)>>4)))) = uint8(eB)
	if ao == ez {
		aq = t
		goto e
	}
	base.MemoryFill(m, c+t, int32(0), ao)
	aq = t
	goto e
aC:
	aq = bh
	goto e
aD:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ev
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	gC = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(gC) >> 20)
	ew = *(*int32)(unsafe.Add(a, _consts[73]))
	ex = Fn3688(m, ew, 33562026, r)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = r + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))) = s + an
	eq = *(*int32)(unsafe.Add(a, _consts[5]))
	er = -2
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(s)>>4)))) = uint8(er)
	if an == 0 {
		bh = s
		goto k
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, et+s, es, an)
	bh = s
	goto k
am:
	em = 0
	gy = *(*int64)(unsafe.Add(a, _consts[74]))
	gz = *(*int64)(unsafe.Add(a, _consts[75]))
	dd = gy + gz
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	gA = *(*int64)(unsafe.Add(a, _consts[77]))
	if gA < 51 {
		bS = bQ
		goto aF
	}
	gB = *(*int64)(unsafe.Add(a, _consts[78]))
	de = gB << 1
	df = 134217728
	if de < df {
		goto aG
	}
	bR = df
aH:
	if bQ < bR {
		goto aI
	}
	dg = bQ
aJ:
	bS = dg
aF:
	dh = 134217728
	di = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(di) < uint64(dh) {
		goto aK
	}
	aT = 0
aL:
	dj = 1048576
	if uint64(dj) < uint64(aT) {
		goto aM
	}
	dk = dj
aN:
	if uint64(aT) < uint64(bS) {
		goto aO
	}
	dl = bS
aP:
	if dd < dl {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, dd)
	a = m.M
aQ:
	if uint32(S) < 8193 {
		goto aR
	}
	en = Fn3738(m, S, 0)
	a = m.M
	bh = en
	goto k
aG:
	bR = de
	goto aH
aI:
	dg = bR
	goto aJ
aK:
	aT = int64(uint64(dh-di) >> 2)
	goto aL
aM:
	dk = aT
	goto aN
aO:
	dl = dk
	goto aP
aR:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[70]))))
	eo = Fn3736(m, bf)
	a = m.M
	if eo == 0 {
		goto aD
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[2]))))
	bg = bf * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	ep = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if uint32(ep) <= uint32(s) {
		S = an
		goto A
	}
	goto aE
aB:
	eC = m.G0
	u = eC - 32
	m.G0 = u
	T = ao
E:
	eD = *(*int32)(unsafe.Add(a, _consts[69]))
	if eD != 0 {
		goto aS
	}
	Fn3718(m)
	a = m.M
	goto E
aT:
	aq = bl
	goto e
aU:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = eN
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	gH = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(gH) >> 20)
	eO = *(*int32)(unsafe.Add(a, _consts[73]))
	eP = Fn3688(m, eO, 33562026, u)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = u + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3]))) = v + ap
	eI = *(*int32)(unsafe.Add(a, _consts[5]))
	eJ = -2
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(v)>>4)))) = uint8(eJ)
	if ap == 0 {
		bl = v
		goto l
	}
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eL+v, eK, ap)
	bl = v
	goto l
aS:
	eE = 0
	gD = *(*int64)(unsafe.Add(a, _consts[74]))
	gE = *(*int64)(unsafe.Add(a, _consts[75]))
	dm = gD + gE
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	gF = *(*int64)(unsafe.Add(a, _consts[77]))
	if gF < 51 {
		bV = bT
		goto aW
	}
	gG = *(*int64)(unsafe.Add(a, _consts[78]))
	dn = gG << 1
	do = 134217728
	if dn < do {
		goto aX
	}
	bU = do
aY:
	if bT < bU {
		goto aZ
	}
	dp = bT
a0:
	bV = dp
aW:
	dq = 134217728
	dr = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(dr) < uint64(dq) {
		goto a1
	}
	aU = 0
a2:
	ds = 1048576
	if uint64(ds) < uint64(aU) {
		goto a3
	}
	dt = ds
a4:
	if uint64(aU) < uint64(bV) {
		goto a5
	}
	du = bV
a6:
	if dm < du {
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, dm)
	a = m.M
a7:
	if uint32(T) < 8193 {
		goto a8
	}
	eF = Fn3738(m, T, 0)
	a = m.M
	bl = eF
	goto l
aX:
	bU = dn
	goto aY
aZ:
	dp = bU
	goto a0
a1:
	aU = int64(uint64(dq-dr) >> 2)
	goto a2
a3:
	dt = aU
	goto a4
a5:
	du = dt
	goto a6
a8:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[70]))))
	eG = Fn3736(m, bj)
	a = m.M
	if eG == 0 {
		goto aU
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[2]))))
	bk = bj * 12
	v = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	eH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	if uint32(eH) <= uint32(v) {
		T = ap
		goto E
	}
	goto aV
B:
	if base.F64_lt(l, float64(0)) != 0 {
		goto a9
	}
	cu = 2147483647
ba:
	if base.F64_ne(l, l) != 0 {
		goto bb
	}
	cv = cu
bc:
	ar = cv
	goto az
a9:
	cu = -2147483648
	goto ba
bb:
	cv = 0
	goto bc
D:
	if bb != 0 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	c8 = base.F64_convert_i32_s(g)
	c9 = base.F64_convert_i32_s(aE)
	if bP != 195 {
		goto be
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c9
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c8
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dT
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	hg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	hh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hi
	Fn2118(m, b+368, b+64, b+48, b+32)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
bf:
	gu = *(*float64)(unsafe.Add(a, uint32(b)+368))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dV
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = gu
	dW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dV
	hm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = hm
	Fn3800(m, b+384, b+16, b)
	a = m.M
	da = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if dX&-129 != 67 {
		goto F
	}
	i = base.I32_trunc_sat_f64_u(da)
	fy = *(*int32)(unsafe.Add(a, _consts[103]))
	if fy != i {
		goto bg
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = fz
bg:
	fA = *(*int32)(unsafe.Add(a, _consts[105]))
	if fA != i {
		goto bh
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = fB
bh:
	fC = *(*int32)(unsafe.Add(a, _consts[107]))
	if fC != i {
		goto bi
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = fD
bi:
	fE = *(*int32)(unsafe.Add(a, _consts[109]))
	if fE != i {
		goto bj
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = fF
bj:
	fG = *(*int32)(unsafe.Add(a, _consts[111]))
	if fG != i {
		goto bk
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = fH
bk:
	fI = *(*int32)(unsafe.Add(a, _consts[113]))
	if fI != i {
		goto bl
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = fJ
bl:
	fK = *(*int32)(unsafe.Add(a, _consts[115]))
	if fK != i {
		goto bm
	}
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = fL
bm:
	fM = *(*int32)(unsafe.Add(a, _consts[117]))
	if fM != i {
		goto F
	}
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = fN
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	*(*float64)(unsafe.Add(a, uint32(l0))) = da
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	bz = aA
	bA = aB
	bN = aR
	b3 = aZ
	bB = aC
	bC = aD
	bO = aS
	goto C
aA:
	cw = a8 & 144
	if cw != 0 {
		goto bn
	}
	cY = float64(0)
bo:
	cx = 4
	cZ = float64(0)
	cy = 0
	cz = ba
	j = bn
	bM = cZ
	o = 195
	w = cy
	h = cy
	x = ar
	af = cZ
bp:
	gI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gL
	Fn1613(m, b+416, b+352, b+336, 2, cz)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto G
	}
	d = base.I32_trunc_sat_f64_s(K)
bq:
	if d != -1 {
		goto br
	}
	if bm != 0 {
		aA = j
		aB = w
		aR = bM
		aZ = o
		aC = h
		aD = x
		aS = af
		goto d
	}
	bz = j
	bA = w
	bN = bM
	b3 = o
	bB = h
	bC = x
	bO = af
	goto C
bn:
	cY = float64(1)
	goto bo
bs:
	aA = X
	aB = d
	aR = c6
	aZ = ah
	aC = Y
	aD = Z
	aS = ag
	goto d
a:
	return
G:
	if base.F64_lt(K, float64(0)) != 0 {
		goto bt
	}
	cA = 2147483647
bu:
	if base.F64_ne(K, K) != 0 {
		goto bv
	}
	cB = cA
bw:
	d = cB
	goto bq
bt:
	cA = -2147483648
	goto bu
bv:
	cB = 0
	goto bw
br:
	eR = 0
	bo = *(*int32)(unsafe.Add(a, _consts[119]))
	if bb == eR {
		goto bx
	}
	bp = bo - w
	cC = bp + h
	bq = cC + q
	if j < bq {
		goto by
	}
	by = j
	ax = x
H:
	cH = c + ax + 4
	if bp == 0 {
		goto bz
	}
	base.MemoryCopy(m, cH+h, p+cx+w, bp)
bz:
	if q == 0 {
		goto bA
	}
	base.MemoryCopy(m, cH+cC, P+cx, q)
bA:
	X = by
	ah = o
	Y = bq
	Z = ax
	ag = af
bB:
	if bm == 0 {
		cR = X
		aE = d
		a0 = ah
		ab = Y
		bD = Z
		c7 = ag
		goto D
	}
	if d != bo {
		az = d
		goto m
	}
	if d < g {
		goto bC
	}
	aA = X
	aB = d
	aR = float64(1)
	aZ = ah
	aC = Y
	aD = Z
	aS = ag
	goto d
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	c0 = base.F64_convert_i32_s(bo)
	c1 = base.F64_convert_i32_s(w)
	if bP != 195 {
		goto bD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c0
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dO
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	gW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	gX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gY
	Fn2118(m, b+368, b+272, b+256, b+240)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
bE:
	gn = *(*float64)(unsafe.Add(a, uint32(b)+368))
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dQ
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = gn
	dR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dQ
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g2
	Fn3800(m, b+384, b+224, b+208)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	dS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dS
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g4
	Fn3800(m, b+400, b+192, b+176)
	a = m.M
	gq = *(*float64)(unsafe.Add(a, uint32(b)+400))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	X = j
	ah = g5
	Y = h
	Z = x
	ag = gq
	goto bB
by:
	k = j
bF:
	if k < bq {
		k = k << 1
		goto bF
	}
	cD = k + 8
	if uint32(cD) < 8193 {
		goto bG
	}
	eS = m.G0
	y = eS - 32
	m.G0 = y
	U = cD
I:
	eT = *(*int32)(unsafe.Add(a, _consts[69]))
	if eT != 0 {
		goto bH
	}
	Fn3718(m)
	a = m.M
	goto I
f:
	cF = 2147483647
	if uint32(W) < uint32(cF) {
		goto bI
	}
	aw = cF
bJ:
	if h == 0 {
		by = k
		ax = aw
		goto H
	}
	cG = 4
	base.MemoryCopy(m, c+aw+cG, c+x+cG, h)
	by = k
	ax = aw
	goto H
bG:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+15)>>3))+uint32(_consts[70]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[2]))))
	bu = cE * 12
	A = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	if uint32(e6) <= uint32(A) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3]))) = A + au
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[5]))
	e9 = 254
	*(*uint8)(unsafe.Add(a, uint32(e8+int32(uint32(A)>>4)))) = uint8(e9)
	if au == e7 {
		W = A
		goto f
	}
	base.MemoryFill(m, c+A, int32(0), au)
	W = A
	goto f
bL:
	W = bt
	goto f
bM:
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = e3
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	gQ = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(gQ) >> 20)
	e4 = *(*int32)(unsafe.Add(a, _consts[73]))
	e5 = Fn3688(m, e4, 33562026, y)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = y + 32
	goto bL
bN:
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3]))) = z + at
	eY = *(*int32)(unsafe.Add(a, _consts[5]))
	eZ = -2
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(z)>>4)))) = uint8(eZ)
	if at == 0 {
		bt = z
		goto n
	}
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, e1+z, e0, at)
	bt = z
	goto n
bH:
	eU = 0
	gM = *(*int64)(unsafe.Add(a, _consts[74]))
	gN = *(*int64)(unsafe.Add(a, _consts[75]))
	dw = gM + gN
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	gO = *(*int64)(unsafe.Add(a, _consts[77]))
	if gO < 51 {
		bY = bW
		goto bO
	}
	gP = *(*int64)(unsafe.Add(a, _consts[78]))
	dx = gP << 1
	dy = 134217728
	if dx < dy {
		goto bP
	}
	bX = dy
bQ:
	if bW < bX {
		goto bR
	}
	dz = bW
bS:
	bY = dz
bO:
	dA = 134217728
	dB = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(dB) < uint64(dA) {
		goto bT
	}
	aV = 0
bU:
	dC = 1048576
	if uint64(dC) < uint64(aV) {
		goto bV
	}
	dD = dC
bW:
	if uint64(aV) < uint64(bY) {
		goto bX
	}
	dE = bY
bY:
	if dw < dE {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, dw)
	a = m.M
bZ:
	if uint32(U) < 8193 {
		goto b0
	}
	eV = Fn3738(m, U, 0)
	a = m.M
	bt = eV
	goto n
bP:
	bX = dx
	goto bQ
bR:
	dz = bX
	goto bS
bT:
	aV = int64(uint64(dA-dB) >> 2)
	goto bU
bV:
	dD = aV
	goto bW
bX:
	dE = dD
	goto bY
b0:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[70]))))
	eW = Fn3736(m, br)
	a = m.M
	if eW == 0 {
		goto bM
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[2]))))
	bs = br * 12
	z = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	eX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	if uint32(eX) <= uint32(z) {
		U = at
		goto I
	}
	goto bN
bK:
	fa = m.G0
	B = fa - 32
	m.G0 = B
	V = au
J:
	fb = *(*int32)(unsafe.Add(a, _consts[69]))
	if fb != 0 {
		goto b1
	}
	Fn3718(m)
	a = m.M
	goto J
b2:
	W = bx
	goto f
b3:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = fl
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	gV = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(gV) >> 20)
	fm = *(*int32)(unsafe.Add(a, _consts[73]))
	fn = Fn3688(m, fm, 33562026, B)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = B + 32
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[3]))) = C + av
	fg = *(*int32)(unsafe.Add(a, _consts[5]))
	fh = -2
	*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(C)>>4)))) = uint8(fh)
	if av == 0 {
		bx = C
		goto o
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fj+C, fi, av)
	bx = C
	goto o
b1:
	fc = 0
	gR = *(*int64)(unsafe.Add(a, _consts[74]))
	gS = *(*int64)(unsafe.Add(a, _consts[75]))
	dF = gR + gS
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	gT = *(*int64)(unsafe.Add(a, _consts[77]))
	if gT < 51 {
		b1 = bZ
		goto b5
	}
	gU = *(*int64)(unsafe.Add(a, _consts[78]))
	dG = gU << 1
	dH = 134217728
	if dG < dH {
		goto b6
	}
	b0 = dH
b7:
	if bZ < b0 {
		goto b8
	}
	dI = bZ
b9:
	b1 = dI
b5:
	dJ = 134217728
	dK = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(dK) < uint64(dJ) {
		goto ca
	}
	aW = 0
cb:
	dL = 1048576
	if uint64(dL) < uint64(aW) {
		goto cc
	}
	dM = dL
cd:
	if uint64(aW) < uint64(b1) {
		goto ce
	}
	dN = b1
cf:
	if dF < dN {
		goto cg
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, dF)
	a = m.M
cg:
	if uint32(V) < 8193 {
		goto ch
	}
	fd = Fn3738(m, V, 0)
	a = m.M
	bx = fd
	goto o
b6:
	b0 = dG
	goto b7
b8:
	dI = b0
	goto b9
ca:
	aW = int64(uint64(dJ-dK) >> 2)
	goto cb
cc:
	dM = aW
	goto cd
ce:
	dN = dM
	goto cf
ch:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[70]))))
	fe = Fn3736(m, bv)
	a = m.M
	if fe == 0 {
		goto b3
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[2]))))
	bw = bv * 12
	C = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[3])))
	ff = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	if uint32(ff) <= uint32(C) {
		V = av
		goto J
	}
	goto b4
bI:
	aw = W
	goto bJ
bD:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c0
	dP = 67
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dP
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g1
	Fn2175(m, b+368, b+320, b+304, b+288)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto bE
m:
	c6 = float64(1)
	if az <= g {
		cz = az
		j = X
		bM = c6
		o = ah
		w = d
		h = Y
		x = Z
		af = ag
		goto bp
	}
	goto bs
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	c2 = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cY
	if cw != 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	c3 = base.F64_add(c2, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c3
	n = c3
cj:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto K
	}
	az = base.I32_trunc_sat_f64_s(n)
	goto m
ci:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hb
	cI = b + 384
	ay = b + 160
	fq = m.G0
	aa = fq - 16
	m.G0 = aa
	aO = *(*float64)(unsafe.Add(a, uint32(b+144)))
	L = base.F64_add(aO, float64(1))
	gr = *(*float64)(unsafe.Add(a, uint32(b+128)))
	if base.F64_eq(gr, float64(0)) != 0 {
		aQ = L
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	gs = *(*float64)(unsafe.Add(a, uint32(ay)))
	cK = base.I32_trunc_sat_f64_u(gs)
	cL = *(*int32)(unsafe.Add(a, uint32(cJ+cK)))
	if cL != -1 {
		cM = cL
		goto ck
	}
	hc = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = hd
	fr = Fn1668(m, aa)
	a = m.M
	cM = fr
ck:
	if base.F64_ge(L, base.F64_convert_i32_s(cM)) != 0 {
		aQ = L
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if fs != 67 {
		aQ = L
		goto p
	}
	aP = base.F64_add(base.F64_add(aO, aO), base.F64_convert_i32_u(cK))
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto L
	}
	cN = base.I32_trunc_sat_f64_s(aP)
cl:
	cO = cJ + cN
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+6)))
	if uint32((fu+8192)&65535) < 64512 {
		goto cm
	}
	c4 = base.F64_add(aO, float64(2))
cn:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+4)))
	if fv&64512 != 55296 {
		goto co
	}
	c5 = c4
cp:
	aQ = c5
p:
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(cI))) = aQ
	m.G0 = aa + 16
	gt = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = gt
	goto cj
L:
	ft = Fn3703(m, aP)
	a = m.M
	cN = ft
	goto cl
cm:
	c4 = L
	goto cn
co:
	c5 = L
	goto cp
K:
	if base.F64_lt(n, float64(0)) != 0 {
		goto cq
	}
	cP = 2147483647
cr:
	if base.F64_ne(n, n) != 0 {
		goto cs
	}
	cQ = cP
ct:
	az = cQ
	goto m
cq:
	cP = -2147483648
	goto cr
cs:
	cQ = 0
	goto ct
bd:
	bE = g - aE
	aF = ab + bE
	if cR < aF {
		goto cu
	}
	aK = bD
M:
	cW = c + aK
	if bE == 0 {
		goto cv
	}
	cX = 4
	base.MemoryCopy(m, cW+ab+cX, p+aE+cX, bE)
cv:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(aK)
	*(*int32)(unsafe.Add(a, uint32(cW))) = aF
	goto i
be:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c9
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c8
	dU = 67
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	hj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	hk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	Fn2175(m, b+368, b+112, b+96, b+80)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto bf
cu:
	cS = aF + 8
	if uint32(cS) < 8193 {
		goto cw
	}
	fO = m.G0
	D = fO - 32
	m.G0 = D
	ac = cS
N:
	fP = *(*int32)(unsafe.Add(a, _consts[69]))
	if fP != 0 {
		goto cx
	}
	Fn3718(m)
	a = m.M
	goto N
g:
	cU = 2147483647
	if uint32(ae) < uint32(cU) {
		goto cy
	}
	aJ = cU
cz:
	if ab == 0 {
		aK = aJ
		goto M
	}
	cV = 4
	base.MemoryCopy(m, c+aJ+cV, c+bD+cV, ab)
	aK = aJ
	goto M
cw:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF+15)>>3))+uint32(_consts[70]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<1)+uint32(_consts[2]))))
	bI = cT * 12
	F = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	if uint32(f2) <= uint32(F) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3]))) = F + aH
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[5]))
	f5 = 254
	*(*uint8)(unsafe.Add(a, uint32(f4+int32(uint32(F)>>4)))) = uint8(f5)
	if aH == f3 {
		ae = F
		goto g
	}
	base.MemoryFill(m, c+F, int32(0), aH)
	ae = F
	goto g
cB:
	ae = bH
	goto g
cC:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = fZ
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	hr = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(hr) >> 20)
	f0 = *(*int32)(unsafe.Add(a, _consts[73]))
	f1 = Fn3688(m, f0, 33562026, D)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = D + 32
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[3]))) = E + aG
	fU = *(*int32)(unsafe.Add(a, _consts[5]))
	fV = -2
	*(*uint8)(unsafe.Add(a, uint32(fU+int32(uint32(E)>>4)))) = uint8(fV)
	if aG == 0 {
		bH = E
		goto q
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fX+E, fW, aG)
	bH = E
	goto q
cx:
	fQ = 0
	hn = *(*int64)(unsafe.Add(a, _consts[74]))
	ho = *(*int64)(unsafe.Add(a, _consts[75]))
	dY = hn + ho
	b4 = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	hp = *(*int64)(unsafe.Add(a, _consts[77]))
	if hp < 51 {
		b6 = b4
		goto cE
	}
	hq = *(*int64)(unsafe.Add(a, _consts[78]))
	dZ = hq << 1
	d0 = 134217728
	if dZ < d0 {
		goto cF
	}
	b5 = d0
cG:
	if b4 < b5 {
		goto cH
	}
	d1 = b4
cI:
	b6 = d1
cE:
	d2 = 134217728
	d3 = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(d3) < uint64(d2) {
		goto cJ
	}
	a3 = 0
cK:
	d4 = 1048576
	if uint64(d4) < uint64(a3) {
		goto cL
	}
	d5 = d4
cM:
	if uint64(a3) < uint64(b6) {
		goto cN
	}
	d6 = b6
cO:
	if dY < d6 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, dY)
	a = m.M
cP:
	if uint32(ac) < 8193 {
		goto cQ
	}
	fR = Fn3738(m, ac, 0)
	a = m.M
	bH = fR
	goto q
cF:
	b5 = dZ
	goto cG
cH:
	d1 = b5
	goto cI
cJ:
	a3 = int64(uint64(d2-d3) >> 2)
	goto cK
cL:
	d5 = a3
	goto cM
cN:
	d6 = d5
	goto cO
cQ:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[70]))))
	fS = Fn3736(m, bF)
	a = m.M
	if fS == 0 {
		goto cC
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[2]))))
	bG = bF * 12
	E = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[3])))
	fT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[4])))
	if uint32(fT) <= uint32(E) {
		ac = aG
		goto N
	}
	goto cD
cA:
	f6 = m.G0
	G = f6 - 32
	m.G0 = G
	ad = aH
O:
	f7 = *(*int32)(unsafe.Add(a, _consts[69]))
	if f7 != 0 {
		goto cR
	}
	Fn3718(m)
	a = m.M
	goto O
cS:
	ae = bL
	goto g
cT:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = gh
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	hw = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(hw) >> 20)
	gi = *(*int32)(unsafe.Add(a, _consts[73]))
	gj = Fn3688(m, gi, 33562026, G)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = G + 32
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3]))) = H + aI
	gc = *(*int32)(unsafe.Add(a, _consts[5]))
	gd = -2
	*(*uint8)(unsafe.Add(a, uint32(gc+int32(uint32(H)>>4)))) = uint8(gd)
	if aI == 0 {
		bL = H
		goto r
	}
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gf+H, ge, aI)
	bL = H
	goto r
cR:
	f8 = 0
	hs = *(*int64)(unsafe.Add(a, _consts[74]))
	ht = *(*int64)(unsafe.Add(a, _consts[75]))
	d7 = hs + ht
	b7 = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	hu = *(*int64)(unsafe.Add(a, _consts[77]))
	if hu < 51 {
		b9 = b7
		goto cV
	}
	hv = *(*int64)(unsafe.Add(a, _consts[78]))
	d8 = hv << 1
	d9 = 134217728
	if d8 < d9 {
		goto cW
	}
	b8 = d9
cX:
	if b7 < b8 {
		goto cY
	}
	ea = b7
cZ:
	b9 = ea
cV:
	eb = 134217728
	ec = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(ec) < uint64(eb) {
		goto c0
	}
	a4 = 0
c1:
	ed = 1048576
	if uint64(ed) < uint64(a4) {
		goto c2
	}
	ee = ed
c3:
	if uint64(a4) < uint64(b9) {
		goto c4
	}
	ef = b9
c5:
	if d7 < ef {
		goto c6
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, d7)
	a = m.M
c6:
	if uint32(ad) < 8193 {
		goto c7
	}
	f9 = Fn3738(m, ad, 0)
	a = m.M
	bL = f9
	goto r
cW:
	b8 = d8
	goto cX
cY:
	ea = b8
	goto cZ
c0:
	a4 = int64(uint64(eb-ec) >> 2)
	goto c1
c2:
	ee = a4
	goto c3
c4:
	ef = ee
	goto c5
c7:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[70]))))
	ga = Fn3736(m, bJ)
	a = m.M
	if ga == 0 {
		goto cT
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[2]))))
	bK = bJ * 12
	H = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	gb = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	if uint32(gb) <= uint32(H) {
		ad = aI
		goto O
	}
	goto cU
cy:
	aJ = ae
	goto cz
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, C, P, aU, aV, aW, aX, aY, aZ, a0, a1, a2, Q, a3, a4, R int64
	var a5, a6, a7, a8, S, T, a9, ba, bb, bc, bd, be, bf, U, V, bg int64
	var bh, bi, bj, bk, bl, D, bm, bn, bo, bp, bq, br, bs, bt, bu, W int64
	var X, bv, bw, bx, by, bz, bA, bB, bC, E, Y, g, Z, aa, ab, ac int64
	var bD, bE, ad, bF, ae, bG, bH, bI, bJ, F, bK, bL, bM, af, ag, bN int64
	var bO, bP, ah, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ai, aj int64
	var ak, b1, b2, b3, b4 int64
	var b5, b, G, b6, al, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, f, cj, am, ck, cl, an, ao, H, q, cm, cn, co, cp, h, cq int32
	var ap, r, aq, cr, I, cs, ct, cu, ar, cv, cw, cx, s, as, cy, t int32
	var u, n, at, au, o, J, av, aw, K, ax, ay, az, L, cz, aA, cA int32
	var cB, cC, cD, aB, v, cE, p, aC, aD, aE, cF, aF, cG, cH, aG, aH int32
	var cI, cJ, cK, N, cL, aI, aJ, cM, cN int32
	var aK, cO, cP, cQ, aL, aM, cR, w, aN, x, i, e, cS, cT, cU, j float64
	var O, aO, aP, y, aQ, aR, k, cV, z, l, cW, cX, A, aS, aT, B float64
	var cY, c float64
	d = 0
	b5 = m.G0
	b = b5 - 720
	m.G0 = b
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
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = base.I32_wrap_i64(C)
	if G&-129 == 67 {
		goto h
	}
	if G < 6 {
		goto h
	}
	P = C & 4294967295
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0) != 0 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU&4294967167 != 67 {
		goto w
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aW
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	if G != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aK
	if P != 9 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	Fn1937(m, b+704, b+496)
	a = m.M
	cO = *(*float64)(unsafe.Add(a, uint32(b)+704))
	al = base.I32_trunc_sat_f64_u(cO)
	if al == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+al))))
	if b8 != 0 {
		goto c
	}
y:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	R = 4676641866861510656
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	Fn1812(m, b+688, b+480, b+464)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ca != 6 {
		goto c
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cP) != 79640 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn1615(m, l0, b+16, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
i:
	m.G0 = b + 720
	return
h:
	Fn3714(m, 42, 50944)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	Fn1516(m, b+704, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		goto x
	}
a:
	return
c:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	T = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	Fn1812(m, b+608, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bb&4294967167 != 67 {
		goto z
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
A:
	U = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	Fn1696(m, b+704, b+400, 103)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(cQ, float64(0)) != 0 {
		goto B
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	Fn1576(m, l0, b+48, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto i
z:
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	Fn1516(m, b+704, b+416)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto A
B:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	Fn1696(m, b+704, b+384, 117)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	if 1 < uint64(D+-1) {
		goto C
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto j
	}
m:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cj != 9 {
		goto n
	}
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = f + base.I32_trunc_sat_f64_u(cR)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(am)+20)))
	if ck != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
D:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[2]))))
	H = an * 12
	q = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(cm) <= uint32(q) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = q + ao
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(q)>>4)))) = uint8(co)
	h = q
F:
	cq = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ap + h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	aq = h + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, ap+aq, int32(0), int32(32))
d:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn1576(m, b+704, b+288, b+272)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+704))
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Y = E & 4294967295
	if Y != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = w
o:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn1769(m, b+528, b+256, b+240)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
I:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	if ae&4294967167 != 67 {
		goto J
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
K:
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	Fn3799(m, b+704, h, b+208)
	a = m.M
	s = f + base.I32_trunc_sat_f64_u(aN)
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as != -1 {
		L = as
		goto p
	}
	x = float64(0)
	cy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f+(cy-t)+-4)))
	if u < 0 {
		e = x
		goto e
	}
	n = base.I32_wrap_i64(F)
	if 83 <= n {
		goto L
	}
	o = 1
k:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < J {
		goto M
	}
	if u < t {
		e = x
		goto e
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(o)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	K = base.I32_trunc_sat_f64_s(i)
N:
	if K < 0 {
		e = x
		goto e
	}
	ax = K
O:
	e = base.F64_convert_i32_u(ax)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	L = base.I32_trunc_sat_f64_s(e)
p:
	if L != 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cz != 9 {
		goto s
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = f + base.I32_trunc_sat_f64_u(cS)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+20)))
	if cA != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cB)
P:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	if base.I32_wrap_i64(ah) != 1 {
		goto Q
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = cT
R:
	O = float64(0)
	if base.F64_gt(j, O)|base.F64_lt(j, O) != 1 {
		k = O
		goto f
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		y = j
		goto S
	}
	aO = float64(0)
	aP = base.F64_trunc(j)
	if base.F64_eq(aP, aO) != 0 {
		k = aO
		goto f
	}
	y = aP
S:
	aQ = float64(0)
	if base.F64_le(y, aQ) != 0 {
		k = aQ
		goto f
	}
	aR = float64(9.007199254740991e+15)
	if base.F64_gt(y, aR) != 0 {
		k = aR
		goto f
	}
	k = y
f:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = k
	cV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(cV, float64(0)) != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(k, float64(1))
U:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cK != 9 {
		goto b
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = f + base.I32_trunc_sat_f64_u(cY)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+20)))
	if cL != 0 {
		goto b
	}
	if ai&4294967295 != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto V
	}
	if base.F64_lt(base.F64_div(float64(1), c), float64(0)) != 0 {
		goto b
	}
V:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = base.I32_trunc_sat_f64_s(c)
	goto d
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	Fn1696(m, b+704, b+352, 118)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	goto m
C:
	if D == 0 {
		goto j
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	ch = Fn3700(m, b+368)
	a = m.M
	if ch != 0 {
		goto m
	}
	goto j
n:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	X = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	Fn1774(m, b+688, b+336, b+320, b+304)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto D
E:
	cp = Fn3716(m, ao, 72)
	a = m.M
	h = cp
	goto F
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	goto I
u:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	goto g
H:
	cv = *(*int32)(unsafe.Add(a, uint32(f+h)))
	if cv != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
G:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = w
	if Y != 72 {
		goto o
	}
	I = f + base.I32_trunc_sat_f64_u(w)
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if cs == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ct == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+cu)))
	if g == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
		goto g
	}
	if g&4398046511104 != 0 {
		ar = b + 688
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	goto i
J:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	Fn1516(m, b+704, b+224)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto K
L:
	if !(85 <= uint32(n)) {
		o = 2
		goto k
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto k
	}
	if n == 90 {
		goto X
	}
	at = 8
Y:
	if n == 89 {
		goto Z
	}
	au = at
aa:
	o = au
	goto k
X:
	at = 4
	goto Y
Z:
	au = 2
	goto aa
q:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ab
	}
	av = 2147483647
ac:
	if base.F64_ne(i, i) != 0 {
		goto ad
	}
	aw = av
ae:
	K = aw
	goto N
M:
	if J*o+t <= u {
		ax = J
		goto O
	}
	e = x
	goto e
ab:
	av = -2147483648
	goto ac
ad:
	aw = 0
	goto ae
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto af
	}
	ay = 2147483647
ag:
	if base.F64_ne(e, e) != 0 {
		goto ah
	}
	az = ay
ai:
	L = az
	goto p
af:
	ay = -2147483648
	goto ag
ah:
	az = 0
	goto ai
s:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	ag = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ag
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	Fn1769(m, b+688, b+192, b+176)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto P
Q:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	Fn1524(m, b+704, b+160)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = cU
	goto R
T:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	aB = b + 688
	v = b + 144
	cE = m.G0
	p = cE - 16
	m.G0 = p
	z = *(*float64)(unsafe.Add(a, uint32(b+128)))
	l = base.F64_add(z, float64(1))
	cW = *(*float64)(unsafe.Add(a, uint32(b+112)))
	if base.F64_eq(cW, float64(0)) != 0 {
		B = l
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*float64)(unsafe.Add(a, uint32(v)))
	aD = base.I32_trunc_sat_f64_u(cX)
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	if aE != -1 {
		aF = aE
		goto aj
	}
	bY = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bZ
	cF = Fn1668(m, p)
	a = m.M
	aF = cF
aj:
	if base.F64_ge(l, base.F64_convert_i32_s(aF)) != 0 {
		B = l
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cG != 67 {
		B = l
		goto l
	}
	A = base.F64_add(base.F64_add(z, z), base.F64_convert_i32_u(aD))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aG = base.I32_trunc_sat_f64_s(A)
ak:
	aH = aC + aG
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+6)))
	if uint32((cI+8192)&65535) < 64512 {
		goto al
	}
	aS = base.F64_add(z, float64(2))
am:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
	if cJ&64512 != 55296 {
		goto an
	}
	aT = aS
ao:
	B = aT
l:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(aB))) = B
	m.G0 = p + 16
	goto U
v:
	cH = Fn3703(m, A)
	a = m.M
	aG = cH
	goto ak
al:
	aS = l
	goto am
an:
	aT = l
	goto ao
b:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	ak = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ak
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	Fn1774(m, b+688, b+96, b+80, b+64)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto d
t:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ap
	}
	aI = 2147483647
aq:
	if base.F64_ne(c, c) != 0 {
		goto ar
	}
	aJ = aI
as:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aJ
	goto d
ap:
	aI = -2147483648
	goto aq
ar:
	aJ = 0
	goto as
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ab, eU, b, J, b0, ac, ad, ae, eV, eW, eX, eY, eZ, n, K int32
	var e0, e1, e2, aO, e3, af, aP, o, e4, e5, e6, e7, e8, aQ, e9, fa int32
	var fb, fc, fd, b1, ag, aR, p, fe, ff, fg, fh, fi, fj, b2, aS, aT int32
	var fk, c, b3, b4, b5, b6, b7, b8, b9, ca, fl, q, cb, r, cc, i int32
	var ah, L, fm, fn, fo, cd, ce, fp, fq, fr, fs, ft, j, k, s, cf int32
	var cg, ch, ci, cj, fu, ck, fv, fw, cl, cm, ai, fx, aU, cn, fy, co int32
	var fz, cp, aV, cq, aj, cr, fA, cs, ct, aW, aX, fB, cu, aY, cv, cw int32
	var N, l, cx, ak, cy, fC, cz, O, aZ, fD, cA, fE, cB, cC, fF, cD int32
	var al, fG, a0, a1, am, cE, cF, fH, an, a2, ao, fI, cG, P, cH, cI int32
	var fJ, cJ, cK, fK, cL, a3, fL, fM, cM, a4, cN, cO, Q, cP, fN, fO int32
	var a5, a6, a7, fP, cQ, fQ, R, fR, cR, cS, cT, cU, ap, fS, a8, a9 int32
	var fT, cV, cW, fU, cX, cY, fV, cZ, c0, fW, c1, c2, c3, c4, fX, fY int32
	var c5, fZ, c6, c7, f0, ba, f1, t, S, f2, f3, f4, bb, f5, aq, bc int32
	var u, f6, f7, f8, f9, ga, bd, gb, gc, gd, ge, c8, ar, be, v, gf int32
	var gg, gh, gi, gj, w, T, gk, gl, gm, bf, gn, as, bg, x, gp, gq int32
	var gr, gs, gt, bh, gu, gv, gw, gx, U, c9, at, gy, gz, da, gA, gB int32
	var gC, gD, db, f, dc, dd, de, g, gE, bi, h, df, gF, gG, gH, dg int32
	var gI, bj, bk, gJ, gK, dh, di, bl, dj, gL, y, V, gM, gN, gO, bm int32
	var gP, au, bn, z, gQ, gR, gS, gT, gU, av, gV, gW, gX, gY, dk, dl int32
	var dm, aw, bo, A, gZ, g0, g1, g2, g3, B, W, g4, g5, g6, bp, g7 int32
	var ax, bq, C, g8, g9, ha, hb, hc, br, hd, he, hf, hg, ay, dn, bs int32
	var az, do, dp, aA, bt, dq, dr, aB, hh, hi, bu, bv, hj, D, X, hk int32
	var hl, hm, bw, hn, aC, bx, E, ho, hp, hq, hr, hs, by, ht, hu, hv int32
	var hw, ds, aD, bz, F, hx, hy, hz, hA, hB, G, Y, hC, hD, hE, bA int32
	var hF, aE, bB, H, hG, hH, hI, hJ, hK, bC, hL, hM, hN, hO, Z, hP int32
	var dt, du, hQ, hR, dv, hS, aF, bD, hT, dw, hU, hV, dx, dy, dz, dA int32
	var dB, hW, dC, dD, dE, dF, hX, dG, dH, d int32
	var bE, hY, aa, I float64
	var aG, hZ, h0, dI, bF, h1, h2, dJ, dK, bG, dL, bH, dM, dN, aH, dO int64
	var dP, dQ, h3, dR, h4, h5, dS, dT, dU, h6, h7, h8, dV, dW, dX, dY int64
	var h9, dZ, d0, d1, ia, ib, ic, d2, bI, id, ie, d3, d4, bJ, d5, bK int64
	var d6, d7, aI, d8, d9, ea, ig, ih, ii, eb, bL, ij, ik, ec, ed, bM int64
	var ee, bN, ef, eg, aJ, eh, ei, ej, il, im, in, io, ip, ek, bO, iq int64
	var ir, el, em, bP, en, bQ, eo, ep, aK, eq, er, es, is, it, iu, et int64
	var bR, iv, iw, eu, ev, bS, ew, bT, ex, ey, aL, ez, eA, eB, ix, iy int64
	var iz, eC, bU, iA, iB, eD, eE, bV, eF, bW, eG, eH, aM, eI, eJ, eK int64
	var iC, iD, iE, eL, bX, iF, iG, eM, eN, bY, eO, bZ, eP, eQ, aN, eR int64
	var eS, eT, iH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e1, e9, fc, fq, fZ, f3, gb, ge, gl, gu, gx, gB, gN, gV, gY, g5
	_, _, _, _, _, _, _, _, _, _, _ = hd, hg, hh, hl, ht, hw, hD, hL, hO, hP, hQ
	e = l0
	ab = l3
	eU = m.G0
	b = eU - 208
	m.G0 = b
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(bE)
	b0 = 2147483647
	if uint32(J) < uint32(b0) {
		goto K
	}
	ac = b0
L:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = base.I32_wrap_i64(aG)
	if ad == 5 {
		goto M
	}
	ae = l2
N:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[120]))
	if eW == eV {
		goto O
	}
	eX = *(*int32)(unsafe.Add(a, _consts[121]))
	aT = eX
P:
	fk = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*int32)(unsafe.Add(a, _consts[122]))
	b4 = 16
	b5 = ab<<8 ^ e<<(uint(b4)%32) ^ ae
	b6 = (int32(uint32(b5)>>15) ^ b5) * -2048144777
	b7 = (int32(uint32(b6)>>13) ^ b6) * -1028477379
	b8 = (b3 + -1) & (int32(uint32(b7)>>(uint(b4)%32)) ^ b7)
	b9 = b8 << 1
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+aT+b9))))
	if ca == fk {
		cj = b9
		goto Q
	}
	fl = *(*int32)(unsafe.Add(a, _consts[120]))
	q = aT
	cb = ca
	r = b3
	cc = b8
	i = fl
R:
	ah = cb & 65535
	L = c + i + ah*24
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if e != fm {
		j = q
		k = r
		s = i
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if fn != ae {
		j = q
		k = r
		s = i
		goto d
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(L)+20)))
	if ab != fo {
		j = q
		k = r
		s = i
		goto d
	}
	if e&-2 == 2 {
		d = ah
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cd == J {
		d = ah
		goto a
	}
	if ad == 5 {
		j = q
		k = r
		s = i
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L)+21)))
	if ce&255 == 5 {
		j = q
		k = r
		s = i
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	dR = base.I64_extend_i32_u(ce) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h5
	fp = Fn3807(m, b+144, b+128)
	a = m.M
	if fp != 0 {
		d = ah
		goto a
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[121]))
	fs = *(*int32)(unsafe.Add(a, _consts[122]))
	ft = *(*int32)(unsafe.Add(a, _consts[120]))
	j = fr
	k = fs
	s = ft
d:
	cf = 1
	cg = (k + -1) & (cc + cf)
	ch = cg << (uint(cf) % 32)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+j+ch))))
	if ci != 0 {
		q = j
		cb = ci
		r = k
		cc = cg
		i = s
		goto R
	}
	cj = ch
Q:
	fu = *(*int32)(unsafe.Add(a, _consts[123]))
	if fu <= 65534 {
		goto S
	}
	d = 0
a:
	m.G0 = b + 208
	return d
K:
	ac = J
	goto L
M:
	ae = ac
	goto N
O:
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = 4
	*(*int32)(unsafe.Add(a, _consts[124])) = 1024
	eZ = m.G0
	n = eZ - 32
	m.G0 = n
	K = 24576
p:
	e0 = *(*int32)(unsafe.Add(a, _consts[69]))
	if e0 != 0 {
		goto T
	}
	Fn3718(m)
	a = m.M
	goto p
U:
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = 4096
	*(*int32)(unsafe.Add(a, _consts[120])) = aQ
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[2]))))
	aR = b1 * 12
	p = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	fe = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	if uint32(fe) <= uint32(p) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3]))) = p + ag
	ff = *(*int32)(unsafe.Add(a, _consts[5]))
	fg = -2
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(p)>>4)))) = uint8(fg)
	if ag == 0 {
		b2 = p
		goto q
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fi+p, fh, ag)
	aS = p
W:
	*(*int32)(unsafe.Add(a, _consts[121])) = aS
	aT = aS
	goto P
X:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = fa
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	h3 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(h3) >> 20)
	fb = *(*int32)(unsafe.Add(a, _consts[73]))
	fc = Fn3688(m, fb, 33562026, n)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = n + 32
	goto U
Y:
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3]))) = o + af
	e5 = *(*int32)(unsafe.Add(a, _consts[5]))
	e6 = -2
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(o)>>4)))) = uint8(e6)
	if af == 0 {
		aQ = o
		goto h
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, e8+o, e7, af)
	aQ = o
	goto h
T:
	e1 = 0
	hZ = *(*int64)(unsafe.Add(a, _consts[74]))
	h0 = *(*int64)(unsafe.Add(a, _consts[75]))
	dI = hZ + h0
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	h1 = *(*int64)(unsafe.Add(a, _consts[77]))
	if h1 < 51 {
		bH = bF
		goto Z
	}
	h2 = *(*int64)(unsafe.Add(a, _consts[78]))
	dJ = h2 << 1
	dK = 134217728
	if dJ < dK {
		goto aa
	}
	bG = dK
ab:
	if bF < bG {
		goto ac
	}
	dL = bF
ad:
	bH = dL
Z:
	dM = 134217728
	dN = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(dN) < uint64(dM) {
		goto ae
	}
	aH = 0
af:
	dO = 1048576
	if uint64(dO) < uint64(aH) {
		goto ag
	}
	dP = dO
ah:
	if uint64(aH) < uint64(bH) {
		goto ai
	}
	dQ = bH
aj:
	if dI < dQ {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, dI)
	a = m.M
ak:
	if uint32(K) < 8193 {
		goto al
	}
	e2 = Fn3738(m, K, eY)
	a = m.M
	aQ = e2
	goto h
aa:
	bG = dJ
	goto ab
ac:
	dL = bG
	goto ad
ae:
	aH = int64(uint64(dM-dN) >> 2)
	goto af
ag:
	dP = aH
	goto ah
ai:
	dQ = dP
	goto aj
al:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[70]))))
	e3 = Fn3736(m, aO)
	a = m.M
	if e3 == 0 {
		goto X
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	aP = aO * 12
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if uint32(e4) <= uint32(o) {
		K = af
		goto p
	}
	goto Y
q:
	aS = b2
	goto W
V:
	fj = Fn3716(m, ag, fd)
	a = m.M
	b2 = fj
	goto q
S:
	ck = e + -4
	if 4294967293 < uint32(ck) {
		goto r
	}
	if e == 1 {
		goto b
	}
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[120]))
	cl = fw + e*24
	cm = c + cl
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+6)))
	if 11 < uint32(ai) {
		goto am
	}
	if ai == 0 {
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	aU = c + fx + 8
	cn = ai
an:
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fy == l2 {
		goto ao
	}
	co = cn + -1
	if co == 0 {
		goto r
	}
	aU = aU + 12
	cn = co
	goto an
b:
	fZ = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[123]))
	c7 = *(*int32)(unsafe.Add(a, _consts[124]))
	if c7 <= c6 {
		goto ap
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[120]))
	db = f0
	f = c6
aq:
	dc = f + 1
	if dc < f {
		goto ar
	}
	dd = dc
as:
	*(*int32)(unsafe.Add(a, _consts[123])) = dd
	de = c + db
	g = de + f*24
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(e)
	gE = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*uint16)(unsafe.Add(a, uint32(c+gE+cj))) = uint16(f)
	if 4294967293 < uint32(ck) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ac
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(ad)
	bi = de + e*24
	h = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+6)))
	df = h + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(df)
	im = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	gF = Fn1686(m, b)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto at
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+22)))
	dg = 0
	gI = base.B2i32(gF != -1) | base.B2i32(gH != dg)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(gI)
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bk = c + bj
	if bj == dg {
		goto t
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gJ != h {
		goto t
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if gK != h {
		bt = bj
		goto u
	}
t:
	dh = h << 1
	di = 4
	if uint32(di) < uint32(dh) {
		goto au
	}
	bl = di
av:
	dj = bl * 12
	if uint32(h) < 342 {
		goto aw
	}
	gL = m.G0
	y = gL - 32
	m.G0 = y
	V = dj + 8
v:
	gM = *(*int32)(unsafe.Add(a, _consts[69]))
	if gM != 0 {
		goto ax
	}
	Fn3718(m)
	a = m.M
	goto v
r:
	if e != 2 {
		goto b
	}
	if J == 0 {
		goto b
	}
	cp = 80
	aV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cq = aV + cp
	if aV < 4 {
		aW = cp
		aX = 374761393
		goto ay
	}
	aj = 84
	cr = 374761393
az:
	fA = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	cs = base.I32_rotl(fA*-1028477379+cr, int32(17)) * 668265263
	ct = aj + 4
	if ct <= cq {
		aj = ct
		cr = cs
		goto az
	}
	aW = aj + 0
	aX = cs
ay:
	if aW == cq {
		aY = aX
		goto aA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+aW)+4))
	cu = -1
	aY = base.I32_rotl(fB&int32(int64(cu<<(uint(aV<<3)%32))^int64(cu))*-1028477379+aX, int32(17)) * 668265263
aA:
	cv = (int32(uint32(aY)>>15) ^ aY) * -2048144777
	cw = (int32(uint32(cv)>>13) ^ cv) * -1028477379
	N = int32(uint32(cw)>>16) ^ cw
	l = c + J
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	switch cx {
	case 0:
		goto aB
	case 1:
		goto c
	default:
	}
	cR = *(*int32)(unsafe.Add(a, _consts[120]))
	cS = cx * 24
	cT = cR + cS
	cU = c + cT
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+6)))
	if 11 < uint32(ap) {
		goto aC
	}
	if ap == 0 {
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	a8 = c + fS + 8
	a9 = 0
aD:
	fT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fT == N {
		goto aE
	}
	cV = a9 + 1
	if ap != cV {
		a8 = a8 + 12
		a9 = cV
		goto aD
	}
c:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if c4&64 != 0 {
		goto aF
	}
	fX = c4 | 64
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(fX)
	d = 0
	goto a
am:
	fz = Fn2060(m, cl, ai, l2)
	a = m.M
	if fz == 0 {
		goto b
	}
	d = fv
	goto a
ao:
	d = 0
	goto a
w:
	if c3 != 0 {
		goto b
	}
	goto c
x:
	if base.F64_lt(I, float64(0)) != 0 {
		goto aG
	}
	c1 = 2147483647
aH:
	if base.F64_ne(I, I) != 0 {
		goto aI
	}
	c2 = c1
aJ:
	c3 = c2
	goto w
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = bE
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cy&8 != 0 {
		goto aK
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	cz = fC * 20
	if cz < 1 {
		goto c
	}
	O = ak
aL:
	aZ = c + O
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fD != N {
		goto aM
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if cA == 80 {
		R = O
		goto e
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cA)
	dT = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dS
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h6
	fE = Fn3807(m, b+64, b+48)
	a = m.M
	if fE != 0 {
		R = O
		goto e
	}
aM:
	cB = O + 20
	if cB < cz+ak {
		O = cB
		goto aL
	}
	goto c
e:
	if R == 0 {
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(R-fR), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto x
	}
	c3 = base.I32_trunc_sat_f64_s(I)
	goto w
aK:
	if cy&32 == 0 {
		goto aN
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h8
	cC = b + 192
	fF = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	hY = *(*float64)(unsafe.Add(a, uint32(b+112)))
	al = cD + base.I32_trunc_sat_f64_u(hY)
	fG = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a0 = cD + fG
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+19)))
	am = a1 & 31
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	cF = int32(1) << (uint(a1) % 32)
	if cF < 16 {
		an = fF
		goto y
	}
	if 15 < uint32(am) {
		goto aO
	}
	aa = base.F64_convert_i32_u(int32(5) << (uint(am) % 32))
aP:
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto z
	}
	an = base.I32_trunc_sat_f64_s(aa)
y:
	a2 = int32(int64(a0) + int64(int32(20)<<(uint(a1)%32)))
	if an == 0 {
		goto aQ
	}
	base.MemoryFill(m, a2, int32(0), an)
aQ:
	if cE < 1 {
		goto aR
	}
	ao = 0
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(a0+ao*20)))
	cG = fI
aT:
	P = cG & int32(int64(int32(2)<<(uint(am)%32))+int64(int32(-1)))
	if cF < 32769 {
		goto aU
	}
	cH = 2
	cI = a2 + int32(uint32(P)>>(uint(cH)%32))*20 + P<<(uint(cH)%32)&12
	fJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if fJ != 0 {
		goto A
	}
	cJ = ao + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	a3 = cJ
aV:
	if a3 != cE {
		ao = a3
		goto aS
	}
aR:
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(cC))) = dV
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = dV
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	fM = fL & 223
	*(*uint8)(unsafe.Add(a, uint32(al)+4)) = uint8(fM)
aN:
	cM = c + ak
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+19)))
	cN = int32(int64(cM) + int64(int32(20)<<(uint(a4)%32)))
	cO = N
aW:
	Q = cO & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a4)%32) < 32769 {
		goto aX
	}
	cP = 2
	fN = *(*int32)(unsafe.Add(a, uint32(cN+int32(uint32(Q)>>(uint(cP)%32))*20+Q<<(uint(cP)%32)&12)))
	a5 = fN
aY:
	if a5 == 0 {
		goto c
	}
	a6 = ak + -20 + a5*20
	a7 = c + a6
	fP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fP != N {
		goto aZ
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cQ == 80 {
		R = a6
		goto e
	}
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cQ)
	dX = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h9
	fQ = Fn3807(m, b+96, b+80)
	a = m.M
	if fQ != 0 {
		R = a6
		goto e
	}
aZ:
	cO = Q + 1
	goto aW
z:
	fH = Fn3703(m, aa)
	a = m.M
	an = fH
	goto y
aO:
	aa = base.F64_convert_i32_s(int32(10) << (uint(am) % 32))
	goto aP
a0:
	cL = ao + 1
	*(*uint16)(unsafe.Add(a, uint32(cK))) = uint16(cL)
	a3 = cL
	goto aV
A:
	cG = P + 1
	goto aT
aU:
	cK = a2 + P>>3*20 + P<<1&14
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	if fK == 0 {
		goto a0
	}
	goto A
aX:
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(cN+Q>>3*20+Q<<1&14))))
	a5 = fO
	goto aY
B:
	fV = *(*int32)(unsafe.Add(a, uint32(c+cX+cS)+8))
	cZ = c + fV + cY*12
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == 80 {
		goto b
	}
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(cZ+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(c0)
	d0 = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dZ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ia
	fW = Fn3807(m, b+32, b+16)
	a = m.M
	if fW == 0 {
		goto c
	}
	goto b
aE:
	cX = cR
	cY = a9 + 1
	goto B
aC:
	cW = Fn2060(m, cT, ap, N)
	a = m.M
	if cW == 0 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, _consts[120]))
	cX = fU
	cY = cW
	goto B
aG:
	c1 = -2147483648
	goto aH
aI:
	c2 = 0
	goto aJ
aF:
	fY = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[126]))
	if 2047 < c5 {
		d = fY
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = c5 + 1
	goto b
ap:
	ba = c7 * 48
	if uint32(ba) < 8193 {
		goto a1
	}
	f1 = m.G0
	t = f1 - 32
	m.G0 = t
	S = ba
C:
	f2 = *(*int32)(unsafe.Add(a, _consts[69]))
	if f2 != 0 {
		goto a2
	}
	Fn3718(m)
	a = m.M
	goto C
f:
	c9 = 2147483647
	if uint32(U) < uint32(c9) {
		goto a3
	}
	at = c9
a4:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[124]))
	da = gz * 24
	if da == gy {
		goto a5
	}
	gA = *(*int32)(unsafe.Add(a, _consts[120]))
	base.MemoryCopy(m, c+at, c+gA, da)
a5:
	gB = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = at
	gC = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = gC << 1
	gD = *(*int32)(unsafe.Add(a, _consts[123]))
	db = at
	f = gD
	goto aq
a1:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>3))+uint32(_consts[70]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1)+uint32(_consts[2]))))
	be = c8 * 12
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[3])))
	gf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[4])))
	if uint32(gf) <= uint32(v) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[3]))) = v + ar
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[5]))
	gi = 254
	*(*uint8)(unsafe.Add(a, uint32(gh+int32(uint32(v)>>4)))) = uint8(gi)
	if ar == gg {
		U = v
		goto f
	}
	base.MemoryFill(m, c+v, int32(0), ar)
	U = v
	goto f
a7:
	U = bd
	goto f
a8:
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = gc
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	ig = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(ig) >> 20)
	gd = *(*int32)(unsafe.Add(a, _consts[73]))
	ge = Fn3688(m, gd, 33562026, t)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = t + 32
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3]))) = u + aq
	f7 = *(*int32)(unsafe.Add(a, _consts[5]))
	f8 = -2
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(u)>>4)))) = uint8(f8)
	if aq == 0 {
		bd = u
		goto i
	}
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ga+u, f9, aq)
	bd = u
	goto i
a2:
	f3 = 0
	ib = *(*int64)(unsafe.Add(a, _consts[74]))
	ic = *(*int64)(unsafe.Add(a, _consts[75]))
	d2 = ib + ic
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	id = *(*int64)(unsafe.Add(a, _consts[77]))
	if id < 51 {
		bK = bI
		goto ba
	}
	ie = *(*int64)(unsafe.Add(a, _consts[78]))
	d3 = ie << 1
	d4 = 134217728
	if d3 < d4 {
		goto bb
	}
	bJ = d4
bc:
	if bI < bJ {
		goto bd
	}
	d5 = bI
be:
	bK = d5
ba:
	d6 = 134217728
	d7 = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(d7) < uint64(d6) {
		goto bf
	}
	aI = 0
bg:
	d8 = 1048576
	if uint64(d8) < uint64(aI) {
		goto bh
	}
	d9 = d8
bi:
	if uint64(aI) < uint64(bK) {
		goto bj
	}
	ea = bK
bk:
	if d2 < ea {
		goto bl
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, d2)
	a = m.M
bl:
	if uint32(S) < 8193 {
		goto bm
	}
	f4 = Fn3738(m, S, 0)
	a = m.M
	bd = f4
	goto i
bb:
	bJ = d3
	goto bc
bd:
	d5 = bJ
	goto be
bf:
	aI = int64(uint64(d6-d7) >> 2)
	goto bg
bh:
	d9 = aI
	goto bi
bj:
	ea = d9
	goto bk
bm:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[70]))))
	f5 = Fn3736(m, bb)
	a = m.M
	if f5 == 0 {
		goto a8
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[2]))))
	bc = bb * 12
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	if uint32(f6) <= uint32(u) {
		S = aq
		goto C
	}
	goto a9
a6:
	gj = m.G0
	w = gj - 32
	m.G0 = w
	T = ar
D:
	gk = *(*int32)(unsafe.Add(a, _consts[69]))
	if gk != 0 {
		goto bn
	}
	Fn3718(m)
	a = m.M
	goto D
bo:
	U = bh
	goto f
bp:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gv
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	il = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(il) >> 20)
	gw = *(*int32)(unsafe.Add(a, _consts[73]))
	gx = Fn3688(m, gw, 33562026, w)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = w + 32
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))) = x + as
	gq = *(*int32)(unsafe.Add(a, _consts[5]))
	gr = -2
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(x)>>4)))) = uint8(gr)
	if as == 0 {
		bh = x
		goto j
	}
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gt+x, gs, as)
	bh = x
	goto j
bn:
	gl = 0
	ih = *(*int64)(unsafe.Add(a, _consts[74]))
	ii = *(*int64)(unsafe.Add(a, _consts[75]))
	eb = ih + ii
	bL = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	ij = *(*int64)(unsafe.Add(a, _consts[77]))
	if ij < 51 {
		bN = bL
		goto br
	}
	ik = *(*int64)(unsafe.Add(a, _consts[78]))
	ec = ik << 1
	ed = 134217728
	if ec < ed {
		goto bs
	}
	bM = ed
bt:
	if bL < bM {
		goto bu
	}
	ee = bL
bv:
	bN = ee
br:
	ef = 134217728
	eg = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(eg) < uint64(ef) {
		goto bw
	}
	aJ = 0
bx:
	eh = 1048576
	if uint64(eh) < uint64(aJ) {
		goto by
	}
	ei = eh
bz:
	if uint64(aJ) < uint64(bN) {
		goto bA
	}
	ej = bN
bB:
	if eb < ej {
		goto bC
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, eb)
	a = m.M
bC:
	if uint32(T) < 8193 {
		goto bD
	}
	gm = Fn3738(m, T, 0)
	a = m.M
	bh = gm
	goto j
bs:
	bM = ec
	goto bt
bu:
	ee = bM
	goto bv
bw:
	aJ = int64(uint64(ef-eg) >> 2)
	goto bx
by:
	ei = aJ
	goto bz
bA:
	ej = ei
	goto bB
bD:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[70]))))
	gn = Fn3736(m, bf)
	a = m.M
	if gn == 0 {
		goto bp
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[2]))))
	bg = bf * 12
	x = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	gp = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if uint32(gp) <= uint32(x) {
		T = as
		goto D
	}
	goto bq
a3:
	at = U
	goto a4
ar:
	dd = 2147483647
	goto as
s:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[123]))
	bu = *(*int32)(unsafe.Add(a, _consts[122]))
	if hi<<1 <= bu {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = bu << 1
	bv = bu << 2
	if uint32(bv) < 8193 {
		goto bE
	}
	hj = m.G0
	D = hj - 32
	m.G0 = D
	X = bv
E:
	hk = *(*int32)(unsafe.Add(a, _consts[69]))
	if hk != 0 {
		goto bF
	}
	Fn3718(m)
	a = m.M
	goto E
at:
	return 0
u:
	dq = c + bt
	*(*int32)(unsafe.Add(a, uint32(dq))) = df
	dr = 12
	aB = dq + h*dr
	*(*uint8)(unsafe.Add(a, uint32(aB+17))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(aB+16))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(aB+dr))) = ac
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bt
	goto s
au:
	bl = dh
	goto av
k:
	*(*int32)(unsafe.Add(a, uint32(c+aA)+4)) = bl
	bt = aA
	goto u
F:
	do = h * 12
	if do == 0 {
		aA = az
		goto k
	}
	dp = 8
	base.MemoryCopy(m, c+az+dp, bk+dp, do)
	aA = az
	goto k
aw:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dj+15)>>3))+uint32(_consts[70]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dm<<1)+uint32(_consts[2]))))
	bo = dm * 12
	A = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if uint32(gZ) <= uint32(A) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3]))) = A + aw
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[5]))
	g2 = 254
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(A)>>4)))) = uint8(g2)
	if aw == g0 {
		ay = A
		goto G
	}
	base.MemoryFill(m, c+A, int32(0), aw)
	ay = A
G:
	dn = 2147483647
	if uint32(ay) < uint32(dn) {
		goto bH
	}
	bs = dn
bI:
	if h == 0 {
		aA = bs
		goto k
	}
	az = bs
	goto F
bJ:
	dk = 2147483647
	if uint32(av) < uint32(dk) {
		goto bK
	}
	dl = dk
bL:
	az = dl
	goto F
bM:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = gW
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	is = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(is) >> 20)
	gX = *(*int32)(unsafe.Add(a, _consts[73]))
	gY = Fn3688(m, gX, 33562026, y)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = y + 32
	goto bJ
bN:
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3]))) = z + au
	gR = *(*int32)(unsafe.Add(a, _consts[5]))
	gS = -2
	*(*uint8)(unsafe.Add(a, uint32(gR+int32(uint32(z)>>4)))) = uint8(gS)
	if au == 0 {
		av = z
		goto l
	}
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gU+z, gT, au)
	av = z
	goto l
ax:
	gN = 0
	io = *(*int64)(unsafe.Add(a, _consts[74]))
	ip = *(*int64)(unsafe.Add(a, _consts[75]))
	ek = io + ip
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	iq = *(*int64)(unsafe.Add(a, _consts[77]))
	if iq < 51 {
		bQ = bO
		goto bO
	}
	ir = *(*int64)(unsafe.Add(a, _consts[78]))
	el = ir << 1
	em = 134217728
	if el < em {
		goto bP
	}
	bP = em
bQ:
	if bO < bP {
		goto bR
	}
	en = bO
bS:
	bQ = en
bO:
	eo = 134217728
	ep = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(ep) < uint64(eo) {
		goto bT
	}
	aK = 0
bU:
	eq = 1048576
	if uint64(eq) < uint64(aK) {
		goto bV
	}
	er = eq
bW:
	if uint64(aK) < uint64(bQ) {
		goto bX
	}
	es = bQ
bY:
	if ek < es {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, ek)
	a = m.M
bZ:
	if uint32(V) < 8193 {
		goto b0
	}
	gO = Fn3738(m, V, 0)
	a = m.M
	av = gO
	goto l
bP:
	bP = el
	goto bQ
bR:
	en = bP
	goto bS
bT:
	aK = int64(uint64(eo-ep) >> 2)
	goto bU
bV:
	er = aK
	goto bW
bX:
	es = er
	goto bY
b0:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[70]))))
	gP = Fn3736(m, bm)
	a = m.M
	if gP == 0 {
		goto bM
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[2]))))
	bn = bm * 12
	z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	if uint32(gQ) <= uint32(z) {
		V = au
		goto v
	}
	goto bN
bK:
	dl = av
	goto bL
bG:
	g3 = m.G0
	B = g3 - 32
	m.G0 = B
	W = aw
H:
	g4 = *(*int32)(unsafe.Add(a, _consts[69]))
	if g4 != 0 {
		goto b1
	}
	Fn3718(m)
	a = m.M
	goto H
b2:
	ay = br
	goto G
b3:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = he
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	ix = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(ix) >> 20)
	hf = *(*int32)(unsafe.Add(a, _consts[73]))
	hg = Fn3688(m, hf, 33562026, B)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = B + 32
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3]))) = C + ax
	g9 = *(*int32)(unsafe.Add(a, _consts[5]))
	ha = -2
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(C)>>4)))) = uint8(ha)
	if ax == 0 {
		br = C
		goto m
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hc+C, hb, ax)
	br = C
	goto m
b1:
	g5 = 0
	it = *(*int64)(unsafe.Add(a, _consts[74]))
	iu = *(*int64)(unsafe.Add(a, _consts[75]))
	et = it + iu
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	iv = *(*int64)(unsafe.Add(a, _consts[77]))
	if iv < 51 {
		bT = bR
		goto b5
	}
	iw = *(*int64)(unsafe.Add(a, _consts[78]))
	eu = iw << 1
	ev = 134217728
	if eu < ev {
		goto b6
	}
	bS = ev
b7:
	if bR < bS {
		goto b8
	}
	ew = bR
b9:
	bT = ew
b5:
	ex = 134217728
	ey = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(ey) < uint64(ex) {
		goto ca
	}
	aL = 0
cb:
	ez = 1048576
	if uint64(ez) < uint64(aL) {
		goto cc
	}
	eA = ez
cd:
	if uint64(aL) < uint64(bT) {
		goto ce
	}
	eB = bT
cf:
	if et < eB {
		goto cg
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, et)
	a = m.M
cg:
	if uint32(W) < 8193 {
		goto ch
	}
	g6 = Fn3738(m, W, 0)
	a = m.M
	br = g6
	goto m
b6:
	bS = eu
	goto b7
b8:
	ew = bS
	goto b9
ca:
	aL = int64(uint64(ex-ey) >> 2)
	goto cb
cc:
	eA = aL
	goto cd
ce:
	eB = eA
	goto cf
ch:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[70]))))
	g7 = Fn3736(m, bp)
	a = m.M
	if g7 == 0 {
		goto b3
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[2]))))
	bq = bp * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	if uint32(g8) <= uint32(C) {
		W = ax
		goto H
	}
	goto b4
bH:
	bs = ay
	goto bI
g:
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = Z
	dt = *(*int32)(unsafe.Add(a, _consts[123]))
	if dt < 5 {
		d = f
		goto a
	}
	du = c + Z
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[122]))
	dv = hR + -1
	hS = *(*int32)(unsafe.Add(a, _consts[120]))
	aF = 4
ci:
	bD = c + hS + aF*24
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+4)))
	dw = 16
	hU = *(*int32)(unsafe.Add(a, uint32(bD)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+20)))
	dx = hT<<(uint(dw)%32) ^ hU ^ hV<<8
	dy = (int32(uint32(dx)>>15) ^ dx) * -2048144777
	dz = (int32(uint32(dy)>>13) ^ dy) * -1028477379
	dA = (int32(uint32(dz)>>(uint(dw)%32)) ^ dz) & dv
	dB = du + dA<<1
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(dB))))
	if hW == 0 {
		dG = dB
		goto cj
	}
	dC = dA
ck:
	dD = 1
	dE = (dC + dD) & dv
	dF = du + dE<<(uint(dD)%32)
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if hX != 0 {
		dC = dE
		goto ck
	}
	dG = dF
cj:
	*(*uint16)(unsafe.Add(a, uint32(dG))) = uint16(aF)
	dH = aF + 1
	if dH < dt {
		aF = dH
		goto ci
	}
	d = f
	goto a
bE:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bv+7)>>3))+uint32(_consts[70]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[2]))))
	bz = ds * 12
	F = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	hx = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	if uint32(hx) <= uint32(F) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3]))) = F + aD
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[5]))
	hA = 254
	*(*uint8)(unsafe.Add(a, uint32(hz+int32(uint32(F)>>4)))) = uint8(hA)
	if aD == hy {
		Z = F
		goto g
	}
	base.MemoryFill(m, c+F, int32(0), aD)
	Z = F
	goto g
cm:
	Z = by
	goto g
cn:
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hu
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	iC = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(iC) >> 20)
	hv = *(*int32)(unsafe.Add(a, _consts[73]))
	hw = Fn3688(m, hv, 33562026, D)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = D + 32
	goto cm
co:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3]))) = E + aC
	hp = *(*int32)(unsafe.Add(a, _consts[5]))
	hq = -2
	*(*uint8)(unsafe.Add(a, uint32(hp+int32(uint32(E)>>4)))) = uint8(hq)
	if aC == 0 {
		by = E
		goto n
	}
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hs+E, hr, aC)
	by = E
	goto n
bF:
	hl = 0
	iy = *(*int64)(unsafe.Add(a, _consts[74]))
	iz = *(*int64)(unsafe.Add(a, _consts[75]))
	eC = iy + iz
	bU = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	iA = *(*int64)(unsafe.Add(a, _consts[77]))
	if iA < 51 {
		bW = bU
		goto cp
	}
	iB = *(*int64)(unsafe.Add(a, _consts[78]))
	eD = iB << 1
	eE = 134217728
	if eD < eE {
		goto cq
	}
	bV = eE
cr:
	if bU < bV {
		goto cs
	}
	eF = bU
ct:
	bW = eF
cp:
	eG = 134217728
	eH = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(eH) < uint64(eG) {
		goto cu
	}
	aM = 0
cv:
	eI = 1048576
	if uint64(eI) < uint64(aM) {
		goto cw
	}
	eJ = eI
cx:
	if uint64(aM) < uint64(bW) {
		goto cy
	}
	eK = bW
cz:
	if eC < eK {
		goto cA
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, eC)
	a = m.M
cA:
	if uint32(X) < 8193 {
		goto cB
	}
	hm = Fn3738(m, X, 0)
	a = m.M
	by = hm
	goto n
cq:
	bV = eD
	goto cr
cs:
	eF = bV
	goto ct
cu:
	aM = int64(uint64(eG-eH) >> 2)
	goto cv
cw:
	eJ = aM
	goto cx
cy:
	eK = eJ
	goto cz
cB:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[70]))))
	hn = Fn3736(m, bw)
	a = m.M
	if hn == 0 {
		goto cn
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[2]))))
	bx = bw * 12
	E = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	ho = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	if uint32(ho) <= uint32(E) {
		X = aC
		goto E
	}
	goto co
cl:
	hB = m.G0
	G = hB - 32
	m.G0 = G
	Y = aD
I:
	hC = *(*int32)(unsafe.Add(a, _consts[69]))
	if hC != 0 {
		goto cC
	}
	Fn3718(m)
	a = m.M
	goto I
cD:
	Z = bC
	goto g
cE:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = hM
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	iH = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(iH) >> 20)
	hN = *(*int32)(unsafe.Add(a, _consts[73]))
	hO = Fn3688(m, hN, 33562026, G)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = G + 32
	goto cD
J:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3]))) = H + aE
	hH = *(*int32)(unsafe.Add(a, _consts[5]))
	hI = -2
	*(*uint8)(unsafe.Add(a, uint32(hH+int32(uint32(H)>>4)))) = uint8(hI)
	if aE == 0 {
		bC = H
		goto o
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hK+H, hJ, aE)
	bC = H
	goto o
cC:
	hD = 0
	iD = *(*int64)(unsafe.Add(a, _consts[74]))
	iE = *(*int64)(unsafe.Add(a, _consts[75]))
	eL = iD + iE
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	iF = *(*int64)(unsafe.Add(a, _consts[77]))
	if iF < 51 {
		bZ = bX
		goto cF
	}
	iG = *(*int64)(unsafe.Add(a, _consts[78]))
	eM = iG << 1
	eN = 134217728
	if eM < eN {
		goto cG
	}
	bY = eN
cH:
	if bX < bY {
		goto cI
	}
	eO = bX
cJ:
	bZ = eO
cF:
	eP = 134217728
	eQ = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(eQ) < uint64(eP) {
		goto cK
	}
	aN = 0
cL:
	eR = 1048576
	if uint64(eR) < uint64(aN) {
		goto cM
	}
	eS = eR
cN:
	if uint64(aN) < uint64(bZ) {
		goto cO
	}
	eT = bZ
cP:
	if eL < eT {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn3737(m, eL)
	a = m.M
cQ:
	if uint32(Y) < 8193 {
		goto cR
	}
	hE = Fn3738(m, Y, 0)
	a = m.M
	bC = hE
	goto o
cG:
	bY = eM
	goto cH
cI:
	eO = bY
	goto cJ
cK:
	aN = int64(uint64(eP-eQ) >> 2)
	goto cL
cM:
	eS = aN
	goto cN
cO:
	eT = eS
	goto cP
cR:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[70]))))
	hF = Fn3736(m, bA)
	a = m.M
	if hF == 0 {
		goto cE
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[2]))))
	bB = bA * 12
	H = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	hG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	if uint32(hG) <= uint32(H) {
		Y = aE
		goto I
	}
	goto J
	goto J
}
func Fn1904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, aH, n, r, D, f, E, aI, aJ, F, G, aK, aL, s, H int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, t int64
	var a1, a2, a3, a4, a5, a6, I, J, a7, a8, K, L, u, a9, ba, bb int64
	var bc, N, bd, be, bf, O, bg, bh, bi, bj, P, Q, bk, bl, bm, R int64
	var S, bn, bo, T, U, bp, bq, br, V, W, bs, bt, X, Y, bu, bv int64
	var Z, aa, bw, bx, ab, ac, by, bz, ad, bA, bB int64
	var bC, b, p, h, bD, bE, bF, ae, bG, bH, bI, af, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, ag, ah, ai, bS, bT, v, aj, bU, bV, bW, bX int32
	var bY, bZ, b0, ak, al, am, b1, b2, b3, b4, an, ao, ap, b5, aq, ar int32
	var as, b6, w, at, au, av, aw, b7, ax, ay, az, b8, x, b9, ca, cb int32
	var cc, cd, q, y, aA, z, A, B, i, C, c, ce, cf, aB, aC, cg float64
	var o, aD, ch, ci, j, k, cj, l, aE, aF, aG, g float64
	d = 0
	bC = m.G0
	b = bC - 848
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = p + base.I32_trunc_sat_f64_u(cc)
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bD) < 2 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bE) < 2 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(p+bF)+8))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	y = base.F64_reinterpret_i64(e)
	r = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = y
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if bG == 0 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bH != 0 {
		goto w
	}
v:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
d:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aJ
	F = 4677275185559109632
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	aK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = G
	Fn1897(m, b+832, b+560, b+544)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+832))
	s = *(*int64)(unsafe.Add(a, uint32(b)+840))
	H = s & 4294967295
	if H != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn1788(m, b+832, b+32, b+16, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 848
	return
x:
	Fn3714(m, 42, 62680)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn3714(m, 42, 62592)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3714(m, 42, 62408)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	Fn1789(m, b+720, b+432, b+416)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	J = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	Fn1787(m, b+832, b+400, b+384, 378559351)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	K = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	u = *(*int64)(unsafe.Add(a, uint32(b)+840))
	B = *(*float64)(unsafe.Add(a, uint32(b)+832))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	Fn1888(m, b+816, b+368, b+352)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ai = base.I32_trunc_sat_f64_s(i)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	if 1 < uint64(u+-1) {
		goto A
	}
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto f
	}
	c = C
l:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if bT != 0 {
		goto m
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(ce) != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if v&-129 == 67 {
		goto e
	}
	if v < 6 {
		goto e
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cf) == 0) != 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bd
	aj = base.I32_wrap_i64(N)
	if aj == 7 {
		goto n
	}
	if aj != 33 {
		goto B
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	Fn1827(m, b+832, b+80)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(O+-1) {
		goto C
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aC = float64(0)
	o = base.F64_convert_i32_u(base.F64_gt(aB, aC) | base.F64_lt(aB, aC) ^ 1)
g:
	aD = float64(0)
	if base.F64_gt(o, aD)|base.F64_lt(o, aD) == 1 {
		goto e
	}
D:
	if base.F64_ne(c, float64(0)) != 0 {
		goto E
	}
	g = float64(1)
	goto b
c:
	Fn3714(m, 42, 26296)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if e&4398046511104 == 0 {
		goto F
	}
	ae = b + 832
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+832))
	q = cd
	n = aH
G:
	if n == 0 {
		goto c
	}
	if n != 7 {
		y = q
		r = n
		goto h
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto c
	}
	y = q
	r = n
	goto h
F:
	q = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	n = int64(uint64(e)>>43) & 255
	goto G
w:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+bI)))
	if f == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = E
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		af = b + 832
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
a:
	return
i:
	if H != 6 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	aS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	Fn3653(m, b+832, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+832))
	t = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = z
	if 1 < uint64(t+-1) {
		goto I
	}
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		g = A
		goto b
	}
	goto j
H:
	Fn3714(m, 42, 62336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if t == 0 {
		g = float64(0)
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	bM = Fn3700(m, b+448)
	a = m.M
	if bM != 0 {
		goto j
	}
	g = float64(0)
	goto b
k:
	if base.F64_lt(i, float64(0)) != 0 {
		goto J
	}
	ag = 2147483647
K:
	if base.F64_ne(i, i) != 0 {
		goto L
	}
	ah = ag
M:
	ai = ah
	goto z
J:
	ag = -2147483648
	goto K
L:
	ah = 0
	goto M
f:
	c = base.F64_convert_i32_u(ai & 1)
	goto l
A:
	if u == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	bS = Fn3700(m, b+336)
	a = m.M
	if bS != 0 {
		c = float64(0)
		goto l
	}
	goto f
m:
	P = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	Fn1787(m, b+832, b+320, b+304, 378559351)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	am = base.I32_trunc_sat_f64_s(c)
N:
	if bm != 2 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(ch) != 1 {
		goto p
	}
	if am&1 != 0 {
		goto y
	}
p:
	R = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	Fn1787(m, b+832, b+288, b+272, 378559351)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	T = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn1787(m, b+736, b+256, b+240, 1217607948)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	W = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	Fn1787(m, b+704, b+224, b+208, 1217607948)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	X = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	Fn1888(m, b+832, b+192, b+176)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ap = base.I32_trunc_sat_f64_s(j)
O:
	Z = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn1888(m, b+800, b+160, b+144)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto r
	}
	as = base.I32_trunc_sat_f64_s(k)
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if b6 != 2 {
		aw = 0
		goto Q
	}
	w = 0
	if base.I32_trunc_sat_f64_u(ci) != 0 {
		goto R
	}
	at = (as | ap) & 1
S:
	if br != 2 {
		goto T
	}
	au = at
U:
	cj = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(cj) != 1 {
		goto V
	}
	av = au
W:
	aw = av
Q:
	ab = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn1888(m, b+832, b+128, b+112)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto s
	}
	az = base.I32_trunc_sat_f64_s(l)
X:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ad+-1) {
		goto Y
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aF = float64(0)
	x = base.F64_gt(aE, aF) | base.F64_lt(aE, aF) ^ 1
t:
	aG = float64(1)
	if x == 0 {
		g = aG
		goto b
	}
	if aw&az != 0 {
		goto x
	}
	g = aG
	goto b
n:
	cg = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(cg))+4)))
	o = base.F64_convert_i32_u(bY & 1)
	goto g
B:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	Fn1777(m, b+816, b+48)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bX != 7 {
		goto D
	}
	goto n
C:
	if base.B2i32(O == 0) != 0 {
		o = base.F64_convert_i32_u(int32(1))
		goto g
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bV = Fn3700(m, b+64)
	a = m.M
	o = base.F64_convert_i32_u(base.B2i32(bV == 0))
	goto g
E:
	Fn3714(m, 42, 62488)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto Z
	}
	ak = 2147483647
aa:
	if base.F64_ne(c, c) != 0 {
		goto ab
	}
	al = ak
ac:
	am = al
	goto N
Z:
	ak = -2147483648
	goto aa
ab:
	al = 0
	goto ac
q:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ad
	}
	an = 2147483647
ae:
	if base.F64_ne(j, j) != 0 {
		goto af
	}
	ao = an
ag:
	ap = ao
	goto O
ad:
	an = -2147483648
	goto ae
af:
	ao = 0
	goto ag
r:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ah
	}
	aq = 2147483647
ai:
	if base.F64_ne(k, k) != 0 {
		goto aj
	}
	ar = aq
ak:
	as = ar
	goto P
ah:
	aq = -2147483648
	goto ai
aj:
	ar = 0
	goto ak
R:
	at = w
	goto S
T:
	au = w
	goto U
V:
	av = w
	goto W
s:
	if base.F64_lt(l, float64(0)) != 0 {
		goto al
	}
	ax = 2147483647
am:
	if base.F64_ne(l, l) != 0 {
		goto an
	}
	ay = ax
ao:
	az = ay
	goto X
al:
	ax = -2147483648
	goto am
an:
	ay = 0
	goto ao
Y:
	if base.B2i32(ad == 0) != 0 {
		x = 1
		goto t
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	b8 = Fn3700(m, b+96)
	a = m.M
	x = base.B2i32(b8 == 0)
	goto t
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, aU, b, W, d, e, f, g, h, i, w, X, G, Y, aV, aW int32
	var aX, aY, H, Z, aZ, a0, aa, I, D, ab, ac, a1, c, B, a2, a3 int32
	var ad, J, l, K, a4, a5, L, a6, a7, a8, ae, a9, ba, af, bb, bc int32
	var N, ag, p, q, n, r, s, t, u, O, ah, bd, be, bf, bg, ai int32
	var bh, bi, aj, ak, bj, bk, al, P, Q, C, am, bl, bm, an, bn, ao int32
	var bo, ap, aq, bp, bq, br, bs, bt, bu, bv, bw, ar, as, R, at, au int32
	var bx, S, by, bz, bA, bB, bC, bD, bE, bF int32
	var j, bG, bH, bI, T, av, aw, ax, ay, az, aA, x, aB, bJ, aC, aD float64
	var aE, E, aF, o, aG, aH, bK float64
	var k, bL, bM, aI, aJ, aK, bN, bO, bP, bQ, bR, bS, aL, bT, bU, bV int64
	var bW, aM, U, aN, bX, bY, bZ, b0, b1, y, z, aO, aP, aQ, aR, V int64
	var b2, b3, b4, b5, b6, A, aS, b7, b8, aT, b9, ca, cb, cc, F, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv int64
	_, _, _, _, _ = bi, bk, bl, bq, bs
	v = 0
	aU = m.G0
	b = aU - 576
	m.G0 = b
	W = -1
	j = float64(0)
	d = v
	e = v
	f = v
	g = v
	h = v
	i = v
	w = v
	X = v
t:
	if W != 1 {
		goto u
	}
	ag = 1
	aF = j
	p = d
	q = e
	n = f
	r = g
	s = h
	t = i
	u = w
v:
	O = ag
	o = aF
	ah = X
j:
	switch O {
	case 0:
		goto w
	default:
	}
	if ah != 0 {
		goto x
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	*(*int64)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	cf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	Fn3653(m, b+296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = br + -1
	cl = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cm
	O = 0
	o = base.F64_add(o, float64(1))
	goto j
b:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	m.G0 = b + 576
	return
k:
	goto y
a:
	bw = int32(m.ExcTag)
	ct = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bw == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
c:
	N = l + J
	ag = 0
	aF = E
	p = b + 432
	q = b + 400
	n = b + 320
	r = N + 4
	s = N + 8
	t = N
	u = l
	goto v
d:
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	if 1 < uint64(V+-1) {
		goto B
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto l
	}
	E = float64(1)
	goto c
f:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	goto d
e:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	E = float64(0)
	goto c
m:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	goto e
u:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G&-129 == 67 {
		goto n
	}
	if G < 6 {
		goto n
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = 0
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bG) == Y) == Y {
		goto C
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn3714(m, 42, 55080)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
C:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 6 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	Fn2127(m, b+472, b+240)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn3714(m, 42, 55120)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
D:
	bH = *(*float64)(unsafe.Add(a, uint32(l3)))
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	if H&-129 == 67 {
		goto o
	}
	if H < 6 {
		goto o
	}
	Z = 0
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bI) == Z) == Z {
		goto E
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn3714(m, 42, 55168)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
E:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	aK = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	Fn1787(m, b+520, b+224, b+208, 1083501751)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	aa = b + 488
	I = b + 192
	D = b + 176
	ab = 1
	ac = 0
	aL = 0
	a1 = m.G0
	c = a1 - 96
	m.G0 = c
	B = Fn3785(m, ac, 6)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bU
	Fn3791(m, B, ac, c+48)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bW
	Fn3791(m, B, ab, c+32)
	a = m.M
	aM = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aM
	Fn3791(m, B, 2, c+16)
	a = m.M
	U = int64(*(*uint32)(unsafe.Add(a, uint32(D)+8)))
	T = *(*float64)(unsafe.Add(a, uint32(D)))
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	switch a2 + -53 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		x = float64(0)
	}
g:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto p
	}
	ad = base.I32_trunc_sat_f64_s(x)
I:
	if ad&1 != 0 {
		goto J
	}
	aB = base.F64_convert_i32_s(ab)
K:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aB
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	bX = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = bX
	Fn3791(m, B, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(B)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 72
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+488))
	J = base.I32_trunc_sat_f64_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = base.F64_convert_i32_u(J)
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	K = l + base.I32_trunc_sat_f64_u(bH)
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	bY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	Fn1691(m, b+360, b+160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	L = l + J
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(a6) < 3 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(a7) <= 2 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	y = *(*int64)(unsafe.Add(a, uint32(l+a8)+16))
	if y == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	goto d
F:
	if base.I32_trunc_sat_f64_u(T) == 75264 {
		goto N
	}
	az = float64(0)
O:
	if U == 6 {
		goto P
	}
	aA = float64(0)
Q:
	x = aA
	goto g
H:
	if base.I32_trunc_sat_f64_u(T) == 75368 {
		goto R
	}
	ax = float64(0)
S:
	if U == 6 {
		goto T
	}
	ay = float64(0)
U:
	x = ay
	goto g
G:
	if base.I32_trunc_sat_f64_u(T) == 75352 {
		goto V
	}
	av = float64(0)
W:
	if U == 6 {
		goto X
	}
	aw = float64(0)
Y:
	x = aw
	goto g
V:
	av = float64(1)
	goto W
X:
	aw = av
	goto Y
R:
	ax = float64(1)
	goto S
T:
	ay = ax
	goto U
N:
	az = float64(1)
	goto O
P:
	aA = az
	goto Q
p:
	a3 = Fn3703(m, x)
	a = m.M
	ad = a3
	goto I
J:
	aB = float64(4)
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if a9 == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = *(*int64)(unsafe.Add(a, uint32(l+ba)))
	if z == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(z) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	goto e
M:
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		ae = b + 344
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto d
Z:
	if z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		af = b + 328
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	Fn3714(m, 42, 61440)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
B:
	aE = float64(1)
	if V == 0 {
		E = aE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	bb = Fn3700(m, b+144)
	a = m.M
	if bb == 0 {
		E = aE
		goto c
	}
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	Fn1691(m, b+408, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(be) < 3 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bf) <= 2 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int64)(unsafe.Add(a, uint32(u+bg)+16))
	if A != 0 {
		goto aa
	}
q:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
h:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	aT = *(*int64)(unsafe.Add(a, uint32(p)))
	if 1 < uint64(aT+-1) {
		goto ab
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto i
	}
	goto k
aa:
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(n))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
		goto h
	}
	if A&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
		ai = b + 312
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto h
i:
	bi = 0
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	ak = aj + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = ak
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	if aj < bj {
		ao = ak
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	bk = 0
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	if al <= P {
		am = P
		goto ac
	}
	Q = P
ad:
	if Q != 0 {
		goto ae
	}
	C = 8
af:
	if C < al {
		Q = C
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = C
	am = C
ac:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[27]))
	an = Fn1433(m, bm, am*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = an
	if an != 0 {
		goto ag
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if aT == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	bh = Fn3700(m, b)
	a = m.M
	if bh != 0 {
		goto k
	}
	goto i
r:
	bo = *(*int32)(unsafe.Add(a, _consts[27]))
	ap = bo + ao*164 + -164
	aq = b + 260
	if aq == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	O = 1
	ah = 0
	goto j
ag:
	bn = *(*int32)(unsafe.Add(a, _consts[25]))
	ao = bn
	goto r
ae:
	C = Q << 1
	goto af
ah:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bt + -1
	cn = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	cp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	Fn2128(m, b+264, b+128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	cr = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	Fn3712(m, b+112)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
z:
	ar = int32(ct)
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	R = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = b + 260
	au = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if au == 0 {
		goto s
	}
	if at == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if bx == at {
		goto ai
	}
	S = 0
aj:
	if S != 0 {
		by = *(*int32)(unsafe.Add(a, uint32(b)+572))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+568))
		bA = *(*int32)(unsafe.Add(a, uint32(b)+564))
		bB = *(*int32)(unsafe.Add(a, uint32(b)+560))
		bC = *(*int32)(unsafe.Add(a, uint32(b)+556))
		bD = *(*int32)(unsafe.Add(a, uint32(b)+552))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+548))
		bK = *(*float64)(unsafe.Add(a, uint32(b)+536))
		W = S
		j = bK
		d = bE
		e = bD
		f = bC
		g = bB
		h = bA
		i = bz
		w = by
		X = as
		goto t
	}
	Fn21(m, R, as)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	S = au
	goto aj
}
func Fn2329(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var al, a, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, i, a0, j, a1 int32
	var c, k, a2, a3, a4, a5, a6, a7, a8, l, a9, ba, bb, bc, n, o int64
	var bd, be, p, h, bf, bg, q, bh, bi, r, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, s, bt, bu, t, bv, bw, u, e, v, bx, by, w int64
	var bz, bA, bB, bC, bD, bE, x, y, bF, bG, z, bH, bI, bJ, bK, bL int64
	var bM, A, B, bN, bO, C, bP, bQ, f, D, bR, bS, E, bT, bU, F int64
	var bV, bW, G, H, bX, bY, I, J, K, bZ, b0, L, g, N, b1, b2 int64
	var O, b3, b4, b5, b6, b7, b8, b9, P, Q, ca, cb, R, cc, cd, ce int64
	var cf, cg, S, ch, ci, cj, ck, cl, T, cm, cn, co, cp, cq, U int64
	var cr, V, W, X, Y, cs, Z, aa, ab, ac, ct, cu, cv, cw, ad, ae float64
	var af, ag, ah, ai, cx, cy, d, cz, cA, aj, ak float64
	al = m.G0
	a = al - 3088
	m.G0 = a
	if 33030144 <= uint32(a+1024) {
		goto j
	}
	am = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(am-(a+1024)) < 131073 {
		goto j
	}
	Fn1437(m, a+1024)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	a2 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = k
	Fn2481(m, a+1008, a+720, a+704)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a5
	ap = Fn3806(m, a+688, 460112, 1)
	b = m.M
	if ap != 0 {
		goto d
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a7
	aq = Fn3806(m, a+672, 371216, 1)
	b = m.M
	if aq != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = 4691505614801600512
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	l = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = l
	if a8&4294967167 != l {
		goto n
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bc
	ar = Fn3807(m, a+656, a+640)
	b = m.M
	if ar != 0 {
		goto d
	}
n:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
e:
	m.G0 = a + 3088
	return
a:
	return
d:
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = n
	o = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = o
	bd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = n
	Fn2480(m, a+992, a+624, a+608)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = p
	h = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1000)))
	if h != 72 {
		goto o
	}
	at = *(*int32)(unsafe.Add(b, _consts[0]))
	cr = *(*float64)(unsafe.Add(b, uint32(a)+992))
	au = *(*int32)(unsafe.Add(b, uint32(at+base.I32_trunc_sat_f64_u(cr))))
	W = base.F64_convert_i32_u(au)
p:
	if base.F64_eq(W, float64(2)) != 0 {
		goto k
	}
f:
	if h != 72 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(b, _consts[0]))
	cs = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aB = *(*int32)(unsafe.Add(b, uint32(aA+base.I32_trunc_sat_f64_u(cs))))
	aa = base.F64_convert_i32_u(aB)
q:
	if base.F64_eq(aa, float64(4)) != 0 {
		goto l
	}
h:
	if h != 72 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[0]))
	cw = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aK = *(*int32)(unsafe.Add(b, uint32(aJ+base.I32_trunc_sat_f64_u(cw))))
	ae = base.F64_convert_i32_u(aK)
r:
	if base.F64_eq(ae, float64(5)) != 0 {
		goto m
	}
b:
	U = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(b, uint32(l0))) = U
	goto e
c:
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = 4627167142146473984
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = S
	ch = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if ch != S {
		goto s
	}
	cz = *(*float64)(unsafe.Add(b, uint32(a)+976))
	i = base.F64_gt(cz, float64(23))
t:
	if i != 0 {
		goto u
	}
	if base.F64_gt(d, float64(59)) == 0 {
		goto v
	}
u:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(b, uint32(l0))) = T
	goto e
m:
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = B
	bN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bO
	C = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = B
	Fn2481(m, a+848, a+352, a+336)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bQ
	aN = Fn3806(m, a+320, 363736, 1)
	b = m.M
	if aN == 0 {
		goto b
	}
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = f
	D = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = f
	bR = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bS
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	Fn2477(m, a+960, a+304, a+288, a+272)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bU
	Fn2290(m, a+3072, a+256)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if 1 < uint64(F+-1) {
		goto w
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto b
	}
x:
	G = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = H
	bX = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	Fn2480(m, a+3072, a+224, a+208)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	Fn2290(m, a+3072, a+192)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if 1 < uint64(K+-1) {
		goto y
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto b
	}
z:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = L
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = g
	N = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = g
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn2477(m, a+3072, a+160, a+144, a+128)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = O
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b3
	if base.I32_wrap_i64(O) != 1 {
		goto A
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = b5
B:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b9
	P = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = P
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Q
	ca = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	Fn2480(m, a+3072, a+96, a+80)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = R
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cc
	if base.I32_wrap_i64(R) != 1 {
		goto C
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = ce
	cx = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	d = cx
	goto c
D:
	if base.I32_wrap_i64(A) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ad) != 5 {
		goto b
	}
	goto m
i:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bM
	Fn2475(m, a+3072, a+368)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	A = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if A != 1 {
		goto D
	}
	ae = ad
	goto r
l:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bu
	Fn2290(m, a+3072, a+512)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if 1 < uint64(t+-1) {
		goto E
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto h
	}
F:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = u
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = e
	v = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = e
	bx = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	Fn2477(m, a+3072, a+480, a+464, a+448)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	w = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = ct
	if base.I32_wrap_i64(w) != 1 {
		goto G
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bA
H:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bE
	x = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = y
	bF = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = y
	Fn2480(m, a+3072, a+416, a+400)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	z = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = cu
	if base.I32_wrap_i64(z) != 1 {
		goto I
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bI
J:
	cv = *(*float64)(unsafe.Add(b, uint32(a)+880))
	d = cv
	goto c
K:
	if base.I32_wrap_i64(s) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(Z) != 4 {
		goto i
	}
	goto l
g:
	br = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bs
	Fn2475(m, a+3072, a+528)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	s = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if s != 1 {
		goto K
	}
	aa = Z
	goto q
k:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bi
	Fn2290(m, a+3072, a+576)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if 1 < uint64(r+-1) {
		goto L
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto f
	}
M:
	ay = *(*int32)(unsafe.Add(b, uint32(a)+1000))
	if ay != 1 {
		goto N
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bm
O:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bq
	d = float64(0)
	goto c
P:
	if base.I32_wrap_i64(q) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(V) != 2 {
		goto g
	}
	goto k
o:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bg
	Fn2475(m, a+3072, a+592)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	q = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if q != 1 {
		goto P
	}
	W = V
	goto p
L:
	if r == 0 {
		goto f
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bk
	ax = Fn3700(m, a+560)
	b = m.M
	if ax == 0 {
		goto f
	}
	goto M
N:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bo
	Fn1524(m, a+3072, a+544)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto O
E:
	if t == 0 {
		goto h
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bw
	aE = Fn3700(m, a+496)
	b = m.M
	if aE == 0 {
		goto h
	}
	goto F
G:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bC
	Fn1524(m, a+880, a+432)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto H
I:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bK
	Fn1524(m, a+880, a+384)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto J
w:
	if F == 0 {
		goto b
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bW
	aQ = Fn3700(m, a+240)
	b = m.M
	if aQ == 0 {
		goto b
	}
	goto x
y:
	if K == 0 {
		goto b
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b0
	aT = Fn3700(m, a+176)
	b = m.M
	if aT == 0 {
		goto b
	}
	goto z
A:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b7
	Fn1524(m, a+3072, a+112)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto B
C:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cg
	Fn1524(m, a+3072, a+64)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	d = cy
	goto c
s:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cl
	aY = Fn3820(m, a+48, a+32)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	i = base.B2i32(aY == 1)
	goto t
v:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if cm == 1 {
		j = a + 976
		goto Q
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = co
	Fn1533(m, a+3072, a+16)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	j = a + 3072
Q:
	cA = *(*float64)(unsafe.Add(b, uint32(j)))
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a))) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cq
	a1 = Fn3806(m, a, 460112, 1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	aj = base.F64_add(base.F64_mul(cA, float64(60)), d)
	if a1 != 0 {
		goto R
	}
	ak = base.F64_neg(aj)
S:
	*(*float64)(unsafe.Add(b, uint32(l0))) = ak
	goto e
R:
	ak = aj
	goto S
}
func Fn2408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, f, d, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP int32
	var e, g, h, i, k, l, aQ, aR, aS, aT, aU, aV, aW, n, o, aX float64
	var aY, aZ, a0, a1, a2, a3, a4, j, a5, a6, c float64
	var p, q, r, a7, a8, s, t, a9, ba, bb, bc, u, bd, be, v, bf int64
	var bg, bh, bi, bj, w, bk, bl, bm, bn, bo, x, bp, bq, br, bs, bt int64
	var y, bu, bv, bw, bx, by, z, bz, bA, bB, bC, bD, A, bE, bF, bG int64
	var bH, bI, B, C, bJ, bK, D, bL, bM, bN, bO, bP, bQ, bR, E, bS int64
	var bT, F, bU, bV, bW, bX, bY, G, bZ, b0, b1, b2, b3, H, b4, b5 int64
	var b6, b7, b8, I, b9, ca, cb, cc, cd, J, ce, cf, cg, ch, ci, K int64
	var cj, ck, cl, cm, cn, L, co, cp, cq, cr, cs, N, ct, cu, cv, cw int64
	var cx, O, P, cy, cz, Q, R, cA, cB, S, cC, cD, cE, cF, cG, T int64
	var cH, cI, cJ, cK, cL int64
	_, _ = X, Y
	U = m.G0
	b = U - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(V-(b+848)) < 131073 {
		goto n
	}
	Fn1437(m, b+848)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
n:
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if p != 1 {
		goto x
	}
	g = float64(494656)
	if base.F64_eq(e, float64(32)) != 0 {
		c = g
		goto a
	}
	if base.F64_eq(e, float64(9)) != 0 {
		c = g
		goto a
	}
	if base.F64_eq(e, float64(10)) != 0 {
		c = g
		goto a
	}
	if base.F64_ne(e, float64(13)) != 0 {
		goto d
	}
	c = g
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2912
	return
b:
	return
d:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	r = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = r
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	i = float64(494656)
	Z = Fn3824(m, b+752, b+736)
	a = m.M
	if Z != 0 {
		c = i
		goto a
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	t = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = t
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	aa = Fn3824(m, b+720, b+704)
	a = m.M
	if aa != 0 {
		c = i
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	Fn2388(m, b+2896, b+688)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(u+-1) {
		goto y
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto e
	}
	c = i
	goto a
x:
	f = base.I32_trunc_sat_f64_u(e)
	h = float64(494656)
	d = base.I32_wrap_i64(p)
	X = base.B2i32(d != 1)
	if d != 1 {
		goto z
	}
	if f == 32 {
		c = h
		goto a
	}
z:
	if d != 1 {
		goto A
	}
	if f == 9 {
		c = h
		goto a
	}
A:
	Y = base.B2i32(d != 1)
	if d != 1 {
		goto B
	}
	if f == 10 {
		c = h
		goto a
	}
B:
	if d != 1 {
		goto d
	}
	if f == 13 {
		c = h
		goto a
	}
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4631952216750555136
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = v
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf != v {
		goto C
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aQ, float64(48)) != 0 {
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4634274385308418048
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = x
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp != x {
		goto D
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aS, float64(65)) != 0 {
		goto p
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4636526185122103296
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = z
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz != z {
		goto E
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aU, float64(97)) != 0 {
		goto q
	}
h:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	C = 4636385447633747968
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	ap = Fn3824(m, b+464, b+448)
	a = m.M
	if ap != 0 {
		c = float64(494664)
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4638707616191610880
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = D
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL != D {
		goto F
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(aW, float64(128)) == 0 {
		goto r
	}
	c = float64(494672)
	goto a
y:
	if u == 0 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	ac = Fn3700(m, b+672)
	a = m.M
	if ac != 0 {
		c = i
		goto a
	}
	goto e
c:
	c = float64(494664)
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4633218854145753088
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = w
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk != w {
		goto G
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aR, float64(57)) == 0 {
		goto f
	}
	goto c
C:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	ad = Fn3820(m, b+656, b+640)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if 1 < uint32(ad) {
		goto f
	}
	goto o
G:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	af = Fn3820(m, b+624, b+608)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 1 {
		goto c
	}
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4636033603912859648
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = y
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bu != y {
		goto H
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aT, float64(90)) == 0 {
		goto g
	}
	goto c
D:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	ah = Fn3820(m, b+592, b+576)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if 1 < uint32(ah) {
		goto g
	}
	goto p
H:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	aj = Fn3820(m, b+560, b+544)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj < 1 {
		goto c
	}
	goto g
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4638285403726544896
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = A
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bE != A {
		goto I
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aV, float64(122)) == 0 {
		goto h
	}
	goto c
E:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	al = Fn3820(m, b+528, b+512)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if 1 < uint32(al) {
		goto h
	}
	goto q
I:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	an = Fn3820(m, b+496, b+480)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an < 1 {
		goto c
	}
	goto h
r:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	Fn2394(m, b+2896, b+400)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(E+-1) {
		goto J
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto i
	}
	c = float64(494672)
	goto a
F:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	aq = Fn3820(m, b+432, b+416)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != -1 {
		goto r
	}
	c = float64(494672)
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4679204965904809984
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = F
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU != F {
		goto K
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aX, float64(65281)) != 0 {
		goto s
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4679208401878646784
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = H
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b4 != H {
		goto L
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aZ, float64(65306)) != 0 {
		goto t
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4667981563525332992
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = J
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce != J {
		goto M
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a1, float64(12289)) != 0 {
		goto u
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4667985411816030208
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = L
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if co != L {
		goto N
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a3, float64(12296)) != 0 {
		goto v
	}
m:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	P = 4667986511327657984
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	j = float64(494672)
	aK = Fn3824(m, b+112, b+96)
	a = m.M
	if aK != 0 {
		c = j
		goto a
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	R = 4667987061083471872
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	aL = Fn3824(m, b+80, b+64)
	a = m.M
	if aL != 0 {
		c = j
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4677832637954392064
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = S
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cC != S {
		goto O
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a5, float64(55296)) != 0 {
		goto w
	}
	goto c
J:
	if E == 0 {
		goto i
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	at = Fn3700(m, b+384)
	a = m.M
	if at == 0 {
		goto i
	}
	c = float64(494672)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4679206890050158592
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = G
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bZ != G {
		goto P
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aY, float64(65295)) == 0 {
		goto j
	}
	c = float64(494672)
	goto a
K:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	au = Fn3820(m, b+368, b+352)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if 1 < uint32(au) {
		goto j
	}
	goto s
P:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	aw = Fn3820(m, b+336, b+320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if 1 <= aw {
		goto j
	}
	c = float64(494672)
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4679209226512367616
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = I
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b9 != I {
		goto Q
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a0, float64(65312)) == 0 {
		goto k
	}
	c = float64(494672)
	goto a
L:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	ay = Fn3820(m, b+304, b+288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if 1 < uint32(ay) {
		goto k
	}
	goto t
Q:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	aA = Fn3820(m, b+272, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if 1 <= aA {
		goto k
	}
	c = float64(494672)
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4667982663036960768
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = K
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cj != K {
		goto R
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a2, float64(12291)) == 0 {
		goto l
	}
	c = float64(494672)
	goto a
M:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ci
	aC = Fn3820(m, b+240, b+224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if 1 < uint32(aC) {
		goto l
	}
	goto u
R:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	aE = Fn3820(m, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if 1 <= aE {
		goto l
	}
	c = float64(494672)
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4667990359618355200
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = N
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ct != N {
		goto S
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a4, float64(12305)) == 0 {
		goto m
	}
	c = float64(494672)
	goto a
N:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	aG = Fn3820(m, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if 1 < uint32(aG) {
		goto m
	}
	goto v
S:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	aI = Fn3820(m, b+144, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if 1 <= aI {
		goto m
	}
	c = float64(494672)
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4678113975492149248
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = T
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cH != T {
		goto T
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a6, float64(57343)) == 0 {
		goto c
	}
	c = j
	goto a
O:
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cG
	aM = Fn3820(m, b+48, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if 1 < uint32(aM) {
		goto c
	}
	goto w
T:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	aO = Fn3820(m, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO < 1 {
		c = j
		goto a
	}
	goto c
	goto c
}
