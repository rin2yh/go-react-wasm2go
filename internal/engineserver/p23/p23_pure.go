package p23

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p22"
	"math"
	"unsafe"
)

func Fn81(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aY, b, aZ, a0, J, j, a1, a2, c, K, u, a3, a4, a5, L, N int32
	var O, P, v, a6, w, x, a7, a8, k, a9, ba, bb, bc, y, bd, be int32
	var bf, p, bg, bh, bi, bj, bk, bl, q, bm, bn, Q, R, bo, S, bp int32
	var z, T, U, bq, V, W, X, Y, A, r, br, bs, bt, l, h, Z int32
	var bu, aa, bv, B, ab, ac, bw, ad, bx, by, bz, ae, af, bA, ag, bB int32
	var C, ah, ai, bC, bD, bE, bF, bG, bH, bI int32
	var d, bJ, bK, aj, i, ak, al, bL, bM, bN, bO, bP, am, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, s, b4, b5, D, E int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, an, ao, ap, aq, F, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var ar, as, at, au, av, t, aw, ax, cx, cy, cz, cA, cB, cC, cD, ay int64
	var az, aA, aB, G, cE, cF, cG, cH, cI, cJ, n, o, cK, cL, cM, cN int64
	var aC, aD, aE, cO, cP, cQ, cR, aF, aG, aH, cS, cT, cU, cV, aI, aJ int64
	var aK, cW, cX, cY, cZ, aL, aM, aN, c0, c1, c2, c3, aO, aP, aQ, c4 int64
	var c5, c6, c7 int64
	var c8, c9, da, aR, aS, db, aT, aU, aV, aW, aX, H, I, dc, dd, de float64
	var e, df, f, g, dg, dh, di, dj, dk float64
	aY = m.G0
	b = aY - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aZ-(b+960)) < 131073 {
		goto g
	}
	Fn390(m, b+960)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	J = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if J != 33 {
		goto v
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	j = b + 848
	a1 = 0
	a2 = m.G0
	c = a2 - 48
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*float64)(unsafe.Add(a, uint32(b+608)))
	u = K + base.I32_trunc_sat_f64_u(c8)
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a3 == a1 {
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a4 != 0 {
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
b:
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	bL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bL
	L = base.I32_wrap_i64(al)
	if L == 33 {
		goto y
	}
	if L != 6 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
h:
	m.G0 = c + 48
	bO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	N = b + 592
	O = 7648
	P = 8
	am = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if am&-129 == 67 {
		goto A
	}
	k = 0
c:
	aS = base.F64_convert_i32_s(k)
B:
	if base.F64_eq(aS, float64(0)) != 0 {
		goto i
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	Fn80(m, b+944, l1, b+576, b+560)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if ba != 7 {
		goto C
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto D
	}
C:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	Fn1867(m, b+928, b+544, 320, 1171200)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l9))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	Fn1867(m, b+912, b+528, 80048, 1171272)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+912))
	s = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(s+-1) {
		goto E
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		goto d
	}
	I = aT
	E = s
j:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(l5))) = I
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b7
	Fn1867(m, b+896, b+496, 95632, 1171344)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l6))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cb
	Fn1867(m, b+880, b+480, 80032, 1171416)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l7))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cf
	Fn1867(m, b+832, b+464, 95648, 1171488)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = cg
	*(*float64)(unsafe.Add(a, uint32(l8))) = dc
	ch = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ci
	Fn1867(m, b+832, b+448, 80024, 1171560)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	*(*float64)(unsafe.Add(a, uint32(l0))) = dd
i:
	aC = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if aC == 0 {
		goto k
	}
	if aC != 7 {
		goto F
	}
	dg = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(dg) == 0 {
		goto k
	}
F:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aD
	aE = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aE
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	cQ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cR
	Fn221(m, b+832, l1, b+224, b+208, b+192)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
k:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aF == 0 {
		goto l
	}
	if aF != 7 {
		goto G
	}
	dh = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dh) == 0 {
		goto l
	}
G:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	aH = 4680316984477351936
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aH
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	cU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	Fn221(m, b+832, l1, b+176, b+160, b+144)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
l:
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if aI == 0 {
		goto m
	}
	if aI != 7 {
		goto H
	}
	di = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(di) == 0 {
		goto m
	}
H:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	aK = 4681305995186536448
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	cY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	Fn221(m, b+832, l1, b+128, b+112, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if aL == 0 {
		goto n
	}
	if aL != 7 {
		goto I
	}
	dj = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(dj) == 0 {
		goto n
	}
I:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aM
	aN = 4681303796163280896
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aN
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	c2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c3
	Fn221(m, b+832, l1, b+80, b+64, b+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
n:
	aO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if aO == 0 {
		goto o
	}
	if aO != 7 {
		goto J
	}
	dk = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(dk) == 0 {
		goto o
	}
J:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	aQ = 4681304895674908672
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aQ
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	c6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	Fn221(m, b+832, l1, b+32, b+16, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
o:
	m.G0 = b + 3008
	return
a:
	return
v:
	if J == 6 {
		goto K
	}
	aR = float64(0)
L:
	aS = aR
	goto B
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(K+a5)))
	if i == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
		goto b
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto b
	}
	if i&4398046511104 != 0 {
		Fn1739(m, c+32, i)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto h
y:
	bM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bN
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	c9 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c9))
	goto h
A:
	da = *(*float64)(unsafe.Add(a, uint32(N)))
	v = base.I32_trunc_sat_f64_u(da)
	if O == v {
		k = 1
		goto c
	}
	a6 = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + v
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a7 != P {
		goto M
	}
	if am == 195 {
		goto N
	}
	a8 = Fn1848(m, O, v, P)
	a = m.M
	k = a8
	goto c
M:
	k = a6
	goto c
N:
	bQ = *(*int64)(unsafe.Add(a, uint32(x+4)))
	bR = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	bS = *(*int64)(unsafe.Add(a, uint32(x+4)))
	bT = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	k = base.B2i32(bQ == bR) & base.B2i32(bS == bT)
	goto c
K:
	aR = float64(1)
	goto L
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bk != 72 {
		goto O
	}
	bl = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(de))+12))
	if bm == bl {
		goto P
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	Fn1867(m, b+896, b+368, 68168, 1171632)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cn
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	Q = q + l1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = -536561674281192
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = -536561674273480
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = -536561674273024
	e = *(*float64)(unsafe.Add(a, uint32(Q)+216))
	switch R + -1 {
	case 0:
		goto Q
	default:
	case 3:
		goto R
	}
S:
	F = base.I64_extend_i32_u(R)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
p:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = -536561674272952
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = F
	co = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cq
	Fn1195(m, b+912, b+352, b+336, b+320, 5, b+776)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
T:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cB
U:
	n = 7
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = o
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l6))) = o
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l7))) = o
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l9))) = o
	*(*int64)(unsafe.Add(a, uint32(l8))) = o
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = n
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	Fn253(m, b+832, l1, b+256, b+240)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto i
d:
	I = float64(0)
	E = 195
	goto j
E:
	if s == 0 {
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b5
	y = b + 512
	D = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if D != 1 {
		goto V
	}
	aW = *(*float64)(unsafe.Add(a, uint32(y)))
	aX = float64(0)
	p = base.F64_gt(aW, aX) | base.F64_lt(aW, aX)
e:
	if p != 0 {
		I = aT
		E = s
		goto j
	}
	goto d
V:
	H = *(*float64)(unsafe.Add(a, uint32(y)))
	if D&-129 == 67 {
		bd = 0
		be = *(*int32)(unsafe.Add(a, _consts[0]))
		bf = *(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(H))))
		p = base.B2i32(bf != bd)
		goto e
	}
	if D == 4 {
		p = base.F64_ne(H, float64(0))
		goto e
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto e
O:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cD
	Fn1867(m, b+864, b+432, 68168, 1276032)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ay
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = bz + l1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = -536561674273024
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -536561674273480
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = -536561674281192
	g = *(*float64)(unsafe.Add(a, uint32(ae)+216))
	switch af + -1 {
	case 0:
		goto W
	default:
	case 3:
		goto X
	}
Y:
	G = base.I64_extend_i32_u(af)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
q:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = -536561674272952
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	cE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cG
	Fn1195(m, b+928, b+416, b+400, b+384, 5, b+704)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto U
P:
	V = q + l1
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(V)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cu
	df = *(*float64)(unsafe.Add(a, uint32(V)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = df
	W = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	X = 72
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[4]))))
	A = W * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	br = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	if uint32(br) <= uint32(r) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5]))) = r + Y
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(r)>>4)))) = uint8(X)
	l = r
aa:
	h = q + l
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = -536561674273024
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = -536561674273480
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -536561674281192
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	Z = b + 304
	f = *(*float64)(unsafe.Add(a, uint32(Z)))
	ar = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto f
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ab
	}
	at = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(at) {
		goto ac
	}
	au = at
ad:
	t = au
r:
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bw + l
	*(*int32)(unsafe.Add(a, uint32(ad))) = 4
	if t == 0 {
		goto ae
	}
	aw = t
af:
	*(*int64)(unsafe.Add(a, uint32(ad+24)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = -536561674272952
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(l)
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	Fn804(m, b+912, b+288, b+272)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto T
R:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto S
	}
ag:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	U = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ah:
	F = base.I64_extend_i32_u(U) | -2212217395085312
	goto p
Q:
	ao = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ao) {
		goto ai
	}
	ap = ao
aj:
	F = ap
	goto p
ai:
	ap = 9221120237041090560
	goto aj
s:
	bo = 0
	S = Fn1738(m, bo, 4)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	z = S + bp
	aq = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aq) < 4294967296 {
		goto ak
	}
	T = 2
al:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = T
	U = S
	goto ah
ak:
	T = 1
	goto al
Z:
	bt = Fn1760(m, Y, X)
	a = m.M
	l = bt
	goto aa
f:
	t = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
ab:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
am:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	ac = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
an:
	t = base.I64_extend_i32_u(ac) | -2212217395085312
	goto r
ac:
	au = 9221120237041090560
	goto ad
t:
	bu = 0
	aa = Fn1738(m, bu, 4)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aa + bv
	av = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(f, float64(0))
	if uint64(av) < 4294967296 {
		goto ao
	}
	ab = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	ac = aa
	goto an
ao:
	ab = 1
	goto ap
ae:
	aw = -2243003720663040
	goto af
X:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto Y
	}
aq:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	ai = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ar:
	G = base.I64_extend_i32_u(ai) | -2212217395085312
	goto q
W:
	az = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(az) {
		goto as
	}
	aA = az
at:
	G = aA
	goto q
as:
	aA = 9221120237041090560
	goto at
u:
	bA = 0
	ag = Fn1738(m, bA, 4)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ag + bB
	aB = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(g, float64(0))
	if uint64(aB) < 4294967296 {
		goto au
	}
	ah = 2
av:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ah
	ai = ag
	goto ar
au:
	ah = 1
	goto av
}
func Fn85(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, aA, aB, g, e, aC, aD, y, aE, aF, aG, aH, aI, aJ, aK int32
	var q, z, h, A, r, aL, aM, aN, B, aO, aP, aQ, s, C, i, D int32
	var t, aR, aS, aT, E, aU, aV, aW, aX, aY, aZ, a0, F, G, u, n int32
	var a1, a2, a3, l, o, H, a4, I, a5, v, J, K, a6, a7, L, a8 int32
	var a9, ba, w, bb, bc, bd, be, bf, bg, bh int32
	var d, bi, bj, bk, bl, bm, bn, bo, N, bp, bq, O, P, br, bs, bt int64
	var bu, bv, bw, bx, by, j, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, k, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, Q, R, S, T, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, U, V, ch, W, ci, cj, ck, cl, cm int64
	var X, Y, Z, aa, ab, p, ac, ad, cn, co, cp, ae, af, cq, ag, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, ah, ai, cA, cB, cC, aj, ak, x int64
	var al, am, cD, an, ao, ap, cE, cF, cG, cH, aq int64
	var cI, ar, c, as, at, au, cJ, av, aw, cK, f, ax, cL, ay float64
	az = m.G0
	b = az - 3008
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+928)) < 131073 {
		goto j
	}
	Fn390(m, b+928)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	cI = *(*float64)(unsafe.Add(a, uint32(e)+552))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cI
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bk
	Fn1867(m, b+896, b+624, 67200, 1091136)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	Fn222(m, b+2992, l1, b+608, b+592)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	ar = base.F64_convert_i32_u(l1)
	c = float64(0)
d:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = N
	as = *(*float64)(unsafe.Add(a, uint32(e)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = as
	if N != 72 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(as))))
	au = base.F64_convert_i32_u(aE)
s:
	if base.F64_lt(c, au) != 0 {
		goto k
	}
t:
	ax = *(*float64)(unsafe.Add(a, uint32(e)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ax
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(w)
	if w == 72 {
		goto u
	}
	if w == 0 {
		goto v
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	cA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	Fn529(m, b+2992, b+480, 304, b+464, 1091280, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	ay = cL
	an = cC
w:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ay
	be = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if be == 0 {
		goto x
	}
	ao = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	Fn529(m, b+2992, b+448, 82576, b+432, 1091352, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto y
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
z:
	m.G0 = b + 3008
	return
a:
	return
k:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI != 72 {
		goto A
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cJ))+12))
	if aJ == 0 {
		goto B
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	Fn1867(m, b+880, b+320, 68168, 1091208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = by
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	av = *(*float64)(unsafe.Add(a, uint32(e)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(q)
	if q != 72 {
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
	A = base.I32_trunc_sat_f64_u(av)
	r = g + A
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aL) <= uint32(h) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aM) <= uint32(h) {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+aN+h<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = j
f:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cq
	if base.I32_wrap_i64(af) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(A)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	cr = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	Fn1040(m, b+784, b+208, h)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
F:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
g:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	Fn1159(m, b+2992, b+192, b+176, b+160)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto d
G:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	aG = Fn1862(m, b+560, b+544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != -1 {
		goto t
	}
	goto k
r:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn1167(m, b+2992, b+576)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	O = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = at
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = P
	if O != P {
		goto G
	}
	au = at
	goto s
e:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ae
	goto f
b:
	F = 72
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[4]))))
	u = y * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	if uint32(a1) <= uint32(n) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5]))) = n + G
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(n)>>4)))) = uint8(F)
	l = n
I:
	o = g + l
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	cl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	H = b + 32
	f = *(*float64)(unsafe.Add(a, uint32(H)))
	X = *(*int64)(unsafe.Add(a, uint32(H)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto h
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto J
	}
	Z = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Z) {
		goto K
	}
	aa = Z
L:
	p = aa
n:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = a7 + l
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	if p == 0 {
		goto M
	}
	ac = p
N:
	*(*int64)(unsafe.Add(a, uint32(L+a6)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l)
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	Fn804(m, b+2992, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto d
c:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	if base.I32_wrap_i64(V) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(D)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn1040(m, b+832, b+48, i)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
O:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ck
	goto b
i:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = U
	goto c
A:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	Fn1867(m, b+2992, b+416, 68168, 1257888)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	cK = *(*float64)(unsafe.Add(a, uint32(e)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	Fn1160(m, b+768, b+400, b+384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	Fn1159(m, b+2992, b+368, b+352, b+336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto d
B:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	aw = *(*float64)(unsafe.Add(a, uint32(e)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = base.I64_extend_i32_u(s)
	if s != 72 {
		goto P
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	i = base.I32_trunc_sat_f64_u(c)
Q:
	if 2147483646 < uint32(i) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto p
	}
	D = base.I32_trunc_sat_f64_u(aw)
	t = g + D
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aR) <= uint32(i) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aS) <= uint32(i) {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+aT+i<<3)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = k
	goto c
C:
	if q&127 != 67 {
		goto S
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	Fn584(m, b+2992, b+272, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bI
	goto g
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	z = 0
U:
	h = z
	goto D
T:
	z = -1
	goto U
m:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	Fn1160(m, b+800, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
E:
	if j&4398046511104 != 0 {
		B = b + 2992
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
S:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	Fn1160(m, b+2992, b+304, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bO
	goto g
P:
	if s&127 != 67 {
		goto V
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	Fn584(m, b+2992, b+112, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bY
	goto b
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto W
	}
	C = 0
X:
	i = C
	goto Q
W:
	C = -1
	goto X
p:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	Fn1160(m, b+848, b+80, b+64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
R:
	if k&4398046511104 != 0 {
		E = b + 2992
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
V:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	Fn1160(m, b+2992, b+144, b+128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b4
	goto b
H:
	a3 = Fn1760(m, G, F)
	a = m.M
	l = a3
	goto I
h:
	p = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
J:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
Y:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
Z:
	p = base.I64_extend_i32_u(K) | -2212217395085312
	goto n
K:
	aa = 9221120237041090560
	goto L
q:
	a4 = 0
	I = Fn1738(m, a4, 4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = I + a5
	ab = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(f, float64(0))
	if uint64(ab) < 4294967296 {
		goto aa
	}
	J = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	K = I
	goto Z
aa:
	J = 1
	goto ab
M:
	ac = -2243003720663040
	goto N
v:
	Fn1758(m, 42, 67216)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ax))
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	cD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	Fn610(m, b+2992, b+528, b+512, b+496)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ay = float64(0)
	an = x
	goto w
x:
	Fn1758(m, 42, 67216)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto z
}
func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var by, b, bz, bA, E, n, bB, bC, c, X, F, bD, bE, bF, Y, Z int32
	var aa, ab, G, bG, H, I, bH, bI, bJ, bK, bL, bM, o, ac, bN, bO int32
	var p, ad, J, bP, bQ, bR, u, bS, bT, ae, bU, bV, K, bW, bX, bY int32
	var L, bZ, b0, af, ag, ah, N, v, b1, b2, b3, q, w, ai, b4, aj int32
	var b5, O, ak, al, b6, b7, am, b8, b9, P, ca, cb, cc, cd, an, ao int32
	var ap, Q, x, ce, cf, cg, r, y, aq, ch, ar, ci, R, as, at, cj int32
	var ck, au, cl, cm, cn, co, av, aw, ax, S, z, cp, cq, cr, s, A int32
	var ay, cs, az, ct, T, aA, aB, cu, cv, aC, cw, cx, cy int32
	var d, U, aD, cz, cA, aE, l, aF, aG, cB, cC, cD, cE, cF, aH, aI int64
	var aJ, cG, cH, cI, cJ, cK, aK, t, aL, cL, cM, V, cN, cO, aM, aN int64
	var cP, cQ, cR, cS, aO, aP, cT, cU, cV, cW, cX, cY, cZ, c0, aQ, aR int64
	var c1, c2, c3, c4, aS, aT, c5, c6, c7, c8, aU, aV, aW, aX, aY, B int64
	var aZ, a0, c9, da, db, dc, dd, a1, a2, de, df, dg, dh, a3, a4, di int64
	var dj, dk, dl, dm, dn, do, dp, a5, a6, a7, a8, a9, ba, bb, bc, C int64
	var bd, j, be, bf, bg, dq, e, dr, ds, dt, du, bh, bi, bj, bk, bl int64
	var bm, bn, D, bo, k, bp, bq, br, dv, f, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, bs, dF, dG, bt, bu, bv, bw, bx, W, dH, g float64
	var h, i float64
	by = m.G0
	b = by - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bz-(b+1360)) < 131073 {
		goto l
	}
	Fn390(m, b+1360)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
l:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U == d {
		goto b
	}
	if U != 7 {
		goto x
	}
	dA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto b
	}
x:
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aD == 0 {
		goto y
	}
	if aD != 7 {
		goto m
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dB) != 0 {
		goto m
	}
y:
	E = base.I32_wrap_i64(U)
	if E != 33 {
		goto z
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cA
	n = b + 1072
	bB = 0
	bC = m.G0
	c = bC - 48
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*float64)(unsafe.Add(a, uint32(b+608)))
	F = X + base.I32_trunc_sat_f64_u(dC)
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if bD == bB {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bE != 0 {
		goto B
	}
A:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aE
c:
	aG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG
	cB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cB
	Y = base.I32_wrap_i64(aG)
	if Y == 33 {
		goto C
	}
	if Y != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
n:
	m.G0 = c + 48
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cF
	Z = b + 592
	aa = 7664
	ab = 6
	aH = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if aH&-129 == 67 {
		goto E
	}
	o = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	if o != 0 {
		goto F
	}
	bs = float64(1)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bs
	if o != 0 {
		goto o
	}
p:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	av = 72
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[4]))))
	S = aw * 12
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	cp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	if uint32(cp) <= uint32(z) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))) = z + ax
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(z)>>4)))) = uint8(av)
	s = z
I:
	A = co + s
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	bh = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	ay = b + 144
	i = *(*float64)(unsafe.Add(a, uint32(ay)))
	bj = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	bk = bj + -1
	if 3 < uint64(bk) {
		goto e
	}
	switch base.I32_wrap_i64(bk) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	bl = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bl) {
		goto K
	}
	bm = bl
L:
	D = bm
q:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = cv + s
	*(*int32)(unsafe.Add(a, uint32(aC))) = 1
	if D == 0 {
		goto M
	}
	bo = D
N:
	*(*int64)(unsafe.Add(a, uint32(aC+cu)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	bp = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(s)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	dv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	Fn214(m, b+1328, b+128, b+112, b+96, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	Fn471(m, b+944, b+64, b+48, b+32, b+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = dz
	Fn1756(m, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	an = 72
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[4]))))
	Q = ao * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	if uint32(ce) <= uint32(x) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5]))) = x + ap
	cf = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(x)>>4)))) = uint8(an)
	r = x
P:
	y = cd + r
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	a6 = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a6
	aq = b + 768
	h = *(*float64)(unsafe.Add(a, uint32(aq)))
	a8 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto f
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Q
	}
	ba = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ba) {
		goto R
	}
	bb = ba
S:
	C = bb
r:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	au = ck + r
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	if C == 0 {
		goto T
	}
	bd = C
U:
	*(*int64)(unsafe.Add(a, uint32(au+cj)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j
	be = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(r)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bg
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dq
	Fn214(m, b+1344, b+752, b+736, b+720, b+704)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ds
	Fn471(m, b+1136, b+688, b+672, b+656, b+640)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = du
	Fn1756(m, b+624)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 3408
	return
o:
	aI = 4681051458244706304
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aJ
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	Fn616(m, b+1056, b+576, b+560)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_eq(dF, float64(0)) != 0 {
		goto p
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cJ
	Fn1867(m, b+1344, b+544, 91896, 1144344)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cK
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aK
	dG = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = base.I32_trunc_sat_f64_u(dG)
	t = aK & 4294967295
	if t == 7 {
		goto V
	}
	ad = base.B2i32(p != 0)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u((base.B2i32(t != 0) | ad) & 1)
X:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(aL+-1) {
		goto Y
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto s
	}
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	ac = base.B2i32(uint32(E&-5) < 3) | base.B2i32(E&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(ac)
	if ac != 0 {
		goto p
	}
	goto o
B:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(X+bF)))
	if l == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aF
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aF
		goto c
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto c
	}
	if l&4398046511104 != 0 {
		Fn1739(m, c+32, l)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto n
C:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cD
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	dD = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dD))
	goto n
E:
	dE = *(*float64)(unsafe.Add(a, uint32(Z)))
	G = base.I32_trunc_sat_f64_u(dE)
	if aa == G {
		o = 1
		goto d
	}
	bG = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + G
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if bH != ab {
		goto Z
	}
	if aH == 195 {
		goto aa
	}
	bI = Fn1848(m, aa, G, ab)
	a = m.M
	o = bI
	goto d
Z:
	o = bG
	goto d
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	bL = *(*int32)(unsafe.Add(a, uint32(I+6)))
	bM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	o = base.B2i32(bJ == bK) & base.B2i32(bL == bM)
	goto d
F:
	bs = float64(0)
	goto G
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	if p != 0 {
		goto ab
	}
	bt = float64(0)
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bt
	if p == 0 {
		goto X
	}
	ad = 1
	goto W
ab:
	bt = float64(1)
	goto ac
s:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bS != 72 {
		goto ad
	}
	bT = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(dH))+12))
	if bU == bT {
		goto ae
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	Fn1867(m, b+1296, b+384, 68168, 1144416)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	K = base.I32_wrap_i64(t)
	if K < 6 {
		goto g
	}
	if base.B2i32(K == 7)&base.B2i32(p == 0) != 0 {
		goto g
	}
	if K|128 == 195 {
		goto g
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aM
	aN = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	Fn795(m, b+1280, b+368, b+352)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
af:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cU
	Fn740(m, b+1264, b+336, b+320)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cX
	Fn1159(m, b+1056, b+304, b+288, b+272)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
Y:
	if aL == 0 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cM
	J = b + 528
	V = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if V != 1 {
		goto ag
	}
	bw = *(*float64)(unsafe.Add(a, uint32(J)))
	bx = float64(0)
	u = base.F64_gt(bw, bx) | base.F64_lt(bw, bx)
h:
	if u == 0 {
		goto b
	}
	goto s
ag:
	W = *(*float64)(unsafe.Add(a, uint32(J)))
	if V&-129 == 67 {
		bP = 0
		bQ = *(*int32)(unsafe.Add(a, _consts[0]))
		bR = *(*int32)(unsafe.Add(a, uint32(bQ+base.I32_trunc_sat_f64_u(W))))
		u = base.B2i32(bR != bP)
		goto h
	}
	if V == 4 {
		u = base.F64_ne(W, float64(0))
		goto h
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(W) != 0)
	goto h
ad:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dd
	Fn1867(m, b+1280, b+512, 68168, 1272792)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	P = base.I32_wrap_i64(t)
	if P < 6 {
		goto i
	}
	if base.B2i32(P == 7)&base.B2i32(p == 0) != 0 {
		goto i
	}
	if P|128 == 195 {
		goto i
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a1
	a2 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a2
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	Fn795(m, b+1248, b+496, b+480)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
ah:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	di = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dj
	Fn740(m, b+1232, b+464, b+448)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dm
	Fn1159(m, b+1056, b+432, b+416, b+400)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
ae:
	L = base.I32_wrap_i64(t)
	if L < 6 {
		goto j
	}
	if base.B2i32(L == 7)&base.B2i32(p == 0) != 0 {
		goto j
	}
	if L|128 == 195 {
		goto j
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	aR = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aR
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn795(m, b+1312, b+256, b+240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
ai:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	Fn740(m, b+1296, b+224, b+208)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	ag = 72
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[4]))))
	N = af * 12
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	if uint32(b1) <= uint32(v) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5]))) = v + ah
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(v)>>4)))) = uint8(ag)
	q = v
ak:
	w = ae + q
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	ai = b + 192
	g = *(*float64)(unsafe.Add(a, uint32(ai)))
	aU = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto k
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto al
	}
	aW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aW) {
		goto am
	}
	aX = aW
an:
	B = aX
t:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	am = b7 + q
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	if B == 0 {
		goto ao
	}
	aZ = B
ap:
	*(*int64)(unsafe.Add(a, uint32(am+b6)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(q)
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	Fn804(m, b+1056, b+176, b+160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
g:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cS
	goto af
j:
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c4
	goto ai
aj:
	b3 = Fn1760(m, ah, ag)
	a = m.M
	q = b3
	goto ak
k:
	B = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
al:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aq:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	al = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ar:
	B = base.I64_extend_i32_u(al) | -2212217395085312
	goto t
am:
	aX = 9221120237041090560
	goto an
u:
	b4 = 0
	aj = Fn1738(m, b4, 4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aj + b5
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(g, float64(0))
	if uint64(aY) < 4294967296 {
		goto as
	}
	ak = 2
at:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	al = aj
	goto ar
as:
	ak = 1
	goto at
ao:
	aZ = -2243003720663040
	goto ap
i:
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dh
	goto ah
O:
	cg = Fn1760(m, ap, an)
	a = m.M
	r = cg
	goto P
f:
	C = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto r
Q:
	if base.F64_ge(h, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
au:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
av:
	C = base.I64_extend_i32_u(at) | -2212217395085312
	goto r
R:
	bb = 9221120237041090560
	goto S
v:
	ch = 0
	ar = Fn1738(m, ch, 4)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ar + ci
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(h, float64(0))
	if uint64(bc) < 4294967296 {
		goto aw
	}
	as = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = as
	at = ar
	goto av
aw:
	as = 1
	goto ax
T:
	bd = -2243003720663040
	goto U
H:
	cr = Fn1760(m, ax, av)
	a = m.M
	s = cr
	goto I
e:
	D = bj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto q
J:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
ay:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
az:
	D = base.I64_extend_i32_u(aB) | -2212217395085312
	goto q
K:
	bm = 9221120237041090560
	goto L
w:
	cs = 0
	az = Fn1738(m, cs, 4)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	T = az + ct
	bn = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(i, float64(0))
	if uint64(bn) < 4294967296 {
		goto aA
	}
	aA = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aA
	aB = az
	goto az
aA:
	aA = 1
	goto aB
M:
	bo = -2243003720663040
	goto N
}
func Fn195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var ao, b, ap, aq, p, ar, as, at, au, q, w, e, av, aw, ax, ay int32
	var az, x, y, r, f, aA, aB, aC, g, h, aD, aE, aF, aG, aH, aI int32
	var z, A, s, i, aJ, aK, aL, j, k, aM, aN, aO, l, aP, aQ, aR int32
	var t, aS, aT, aU, n, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var d, a6, a7, a8, a9, ba, B, bb, bc, C, D, bd, be, E, bf, bg int64
	var bh, bi, F, G, H, I, bj, bk, bl, bm, J, bn, bo, bp, bq, br int64
	var bs, bt, K, L, bu, bv, bw, bx, N, O, P, Q, R, S, by, bz int64
	var bA, bB, T, bC, bD, bE, bF, bG, bH, bI, U, V, W, X, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, Y, bS, bT, u, bU, bV, bW, Z, o int64
	var aa, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, ab, ac, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ad int64
	var ae, cp, cq, cr, cs, ct, cu, af, ag, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, ah int64
	var cF, cG, ai, aj, cH, cI, c, cJ, ak, al, am, an, v, cK float64
	ao = m.G0
	b = ao - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+1072)) < 131073 {
		goto f
	}
	Fn390(m, b+1072)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	p = 1
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if a6 != 1 {
		goto k
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.F64_eq(cF, float64(0)) != 0 {
		l = p
		goto c
	}
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a8
	Fn1867(m, b+3120, b+800, 93008, 1165656)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+3128))
	if as != 7 {
		goto l
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		l = p
		goto c
	}
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ba
	Fn1867(m, b+3120, b+784, 83880, 1165728)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = B
	ai = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ai
	if base.I32_wrap_i64(B) != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		l = p
		goto c
	}
m:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bc
	Fn1867(m, b+3120, b+768, 83024, 1165800)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = C
	aj = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aj
	D = C & 4294967295
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	w = q + base.I32_trunc_sat_f64_u(aj)
	e = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cH = *(*float64)(unsafe.Add(a, uint32(l7)))
	be = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	cI = *(*float64)(unsafe.Add(a, uint32(l8)))
	c = float64(0)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = c
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = E
	if bd != E {
		goto n
	}
	if base.F64_lt(c, cH) != 0 {
		goto g
	}
o:
	l = 0
c:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bM
	Fn1867(m, b+3120, b+400, 94096, 1166016)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = bN
	*(*float64)(unsafe.Add(a, uint32(l7))) = cJ
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 0 {
		goto p
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bR
	Fn529(m, b+3120, b+384, 94096, b+368, 1166088, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(Y+-1) {
		goto q
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l6)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto h
	}
i:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = co
	if l != 0 {
		goto r
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	ae = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn196(m, b+3120, l1, b+144, b+128, b+112, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	Fn529(m, b+3120, b+16, 94096, b, 1166520, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		ah = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
		*(*int64)(unsafe.Add(a, uint32(l0))) = ah
		m.G0 = b + 3136
		return
	}
a:
	return
g:
	if be != 1 {
		goto j
	}
	if base.F64_ne(c, cI) != 0 {
		goto j
	}
	if D != 72 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ax == 0 {
		goto t
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	Fn1867(m, b+1008, b+656, 68168, 1165872)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	I = 4681233977174917120
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bm
	Fn1159(m, b+1040, b+640, b+624, b+608)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
n:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bi
	av = Fn1862(m, b+752, b+736)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto o
	}
	goto g
j:
	if D != 72 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aG == 0 {
		goto v
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	Fn1867(m, b+3120, b+496, 68168, 1165944)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Q
	R = 4681235076686544896
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	Fn1159(m, b+3120, b+480, b+464, b+448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bB
	c = base.F64_add(c, float64(1))
	goto b
s:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	Fn1867(m, b+992, b+720, 68168, 1274448)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = 4681233977174917120
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	bu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	Fn1159(m, b+3120, b+704, b+688, b+672)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
t:
	x = 72
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[4]))))
	r = e * 12
	f = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	if uint32(aA) <= uint32(f) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5]))) = f + y
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>4)))) = uint8(x)
	g = f
x:
	h = q + g
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -536561674260136
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(g)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	Fn804(m, b+3120, b+592, b+576)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = br
	c = base.F64_add(c, float64(1))
	goto b
w:
	aC = Fn1760(m, y, x)
	a = m.M
	g = aC
	goto x
u:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	Fn1867(m, b+3120, b+560, 68168, 1274520)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = V
	W = 4681235076686544896
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	Fn1159(m, b+3120, b+544, b+528, b+512)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
v:
	z = 72
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[4]))))
	s = e * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if uint32(aJ) <= uint32(i) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = i + A
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(i)>>4)))) = uint8(z)
	j = i
z:
	k = q + j
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -536561674260120
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(j)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	Fn804(m, b+3120, b+432, b+416)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bG
	c = base.F64_add(c, float64(1))
	goto b
y:
	aL = Fn1760(m, A, z)
	a = m.M
	j = aL
	goto z
A:
	Fn1758(m, 42, 67216)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1758(m, 42, 67216)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	Fn1867(m, b+3120, b+336, 92968, 1166160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(l4))) = cK
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bW
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Z
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	Fn54(m, b+1024, l1, b+320, b+304, b+288)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if aX == 0 {
		goto A
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	Fn529(m, b+3120, b+272, 92968, b+256, 1166376, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b6
	ab = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ac
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn196(m, b+3120, l1, b+240, b+224, b+208, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	Fn529(m, b+3120, b+176, 92968, b+160, 1166448, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
q:
	if Y == 0 {
		goto i
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bT
	t = b + 352
	u = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if u != 1 {
		goto B
	}
	am = *(*float64)(unsafe.Add(a, uint32(t)))
	an = float64(0)
	n = base.F64_gt(am, an) | base.F64_lt(am, an)
e:
	if n == 0 {
		goto i
	}
	goto h
B:
	v = *(*float64)(unsafe.Add(a, uint32(t)))
	if u&-129 == 67 {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[0]))
		aU = *(*int32)(unsafe.Add(a, uint32(aT+base.I32_trunc_sat_f64_u(v))))
		n = base.B2i32(aU != aS)
		goto e
	}
	if u == 4 {
		n = base.F64_ne(v, float64(0))
		goto e
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto e
r:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = af
	ag = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ag
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	Fn197(m, b+3120, l1, b+80, b+64, b+48, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aA, b, y, z, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, A int32
	var B, aM, aN, C, o, p, g, D, aO, aP, E, aQ, F, aR, G, H int32
	var q, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, I, a3, J, a4 int32
	var a5, r, a6, a7, a8, i, a9, ba, bb, K, bc, bd, be, L, N, O int32
	var s, j, bf, bg, bh, h, k, P, bi, Q, bj, t, R, S, bk, bl int32
	var T, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, U, V, u int32
	var W, X, by, v, bz int32
	var c, bA, bB, bC, bD, bE, bF, Y, Z, bG, bH, bI, bJ, aa, e, ab int64
	var l, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ac, ad, bU, bV, bW int64
	var bX, ae, af, ag, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, ah, ai, cg, ch, ci, cj, ck, cl, aj, f int64
	var cm, cn, co, cp, cq, cr, cs, ak, ct, cu, w, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, al, am, an, ao, ap, n, aq, ar, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, as int64
	var cX, cY, cZ, c0, c1, c2, at, au, c3, c4, c5, c6, c7, c8, c9, av int64
	var da, aw, ax, ay, az, x, db, d float64
	_, _, _, _, _ = aL, aN, aO, bp, br
	aA = m.G0
	b = aA - 3392
	m.G0 = b
	y = -1
	z = 0
o:
	if y == 1 {
		q = z
		goto f
	}
	if 33030144 <= uint32(b+1344) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aB-(b+1344)) < 131073 {
		goto g
	}
	Fn390(m, b+1344)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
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
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	Fn1867(m, b+1312, b+776, 93984, 1158672)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	Fn1867(m, b+1120, b+760, 83856, 1158744)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	Fn1867(m, b+1264, b+744, 94072, 1158816)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	Fn191(m, b+1280, b+728, b+712, b+696, b+680, b+664, b+648)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if aH != 0 {
		goto p
	}
	Fn1758(m, 42, 67216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 3392
	return
a:
	bx = int32(m.ExcTag)
	c9 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bx == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
f:
	if q != 0 {
		goto t
	}
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ae != 0 {
		goto u
	}
	Fn1758(m, 42, 67216)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
p:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bR
	Fn529(m, b+1040, b+632, 82880, b+616, 1158888, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bT
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ad
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	Fn529(m, b+1024, b+600, 82856, b+584, 1158960, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = A + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = B
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bX
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	if A < aM {
		F = B
		goto h
	}
	aN = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	if C <= o {
		D = o
		goto v
	}
	p = o
w:
	if p != 0 {
		goto x
	}
	g = 8
y:
	if g < C {
		p = g
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = g
	D = g
v:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	E = Fn386(m, aP, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = E
	if E != 0 {
		goto z
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	G = aR + F*164 + -164
	H = b + 796
	if H == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	q = 0
	goto f
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	F = aQ
	goto h
x:
	g = p << 1
	goto y
A:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if base.I32_wrap_i64(as) != 0 {
		goto B
	}
	Fn1758(m, 42, 67216)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
t:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bs + -1
	cU = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cU
	cV = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cV
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	as = cW
	goto i
u:
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ag
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	Fn529(m, b+992, b+568, 93984, b+552, 1159032, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	Fn529(m, b+960, b+536, 83880, b+520, 1159104, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cf
	Fn196(m, b+944, l1, b+504, b+488, b+472, b+456)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ai
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	Fn529(m, b+928, b+440, 68192, b+424, 1237800, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aX != 7 {
		goto j
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(da) != 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY != 0 {
		goto C
	}
	Fn1758(m, 42, 67216)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
b:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bq + -1
	as = ae
	goto i
j:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[16]))
	I = Fn1738(m, a1, 6)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	J = I + a3
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2 + 288
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aj
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cq
	Fn175(m, b+864, b+408, l1, b+392, b+376, b+360, b+344)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cs
	Fn1867(m, b+1232, b+328, 82856, 1237944)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(ak+-1) {
		goto D
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto k
	}
	goto b
C:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	Fn529(m, b+1232, b+104, 82320, b+88, 1237872, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
k:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	Fn1867(m, b+1200, b+296, 84016, 1238016)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if ba != 72 {
		goto E
	}
	bb = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	db = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bc = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(db))+12))
	if bc == bb {
		goto F
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	Fn1867(m, b+1152, b+216, 68168, 1238088)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cE
	Fn1159(m, b+1168, b+200, b+184, b+168)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
G:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cL
	goto b
D:
	if ak == 0 {
		goto b
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	r = b + 312
	w = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if w != 1 {
		goto H
	}
	ay = *(*float64)(unsafe.Add(a, uint32(r)))
	az = float64(0)
	i = base.F64_gt(ay, az) | base.F64_lt(ay, az)
d:
	if i == 0 {
		goto b
	}
	goto k
H:
	x = *(*float64)(unsafe.Add(a, uint32(r)))
	if w&-129 == 67 {
		a6 = 0
		a7 = *(*int32)(unsafe.Add(a, _consts[0]))
		a8 = *(*int32)(unsafe.Add(a, uint32(a7+base.I32_trunc_sat_f64_u(x))))
		i = base.B2i32(a8 != a6)
		goto d
	}
	if w == 4 {
		i = base.F64_ne(x, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto d
E:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cN
	Fn1867(m, b+1136, b+280, 68168, 1284024)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cT
	Fn1159(m, b+1184, b+264, b+248, b+232)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
F:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	N = 72
	O = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[4]))))
	s = L * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if uint32(bf) <= uint32(j) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = j + O
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(j)>>4)))) = uint8(N)
	h = j
J:
	k = K + h
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	P = b + 152
	d = *(*float64)(unsafe.Add(a, uint32(P)))
	al = *(*int64)(unsafe.Add(a, uint32(P)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto e
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	an = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(an) {
		goto L
	}
	ao = an
M:
	n = ao
l:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bl + h
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	if n == 0 {
		goto N
	}
	aq = n
O:
	*(*int64)(unsafe.Add(a, uint32(T+bk)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(h)
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn804(m, b+1168, b+136, b+120)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto G
I:
	bh = Fn1760(m, O, N)
	a = m.M
	h = bh
	goto J
e:
	n = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
K:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Q:
	n = base.I64_extend_i32_u(S) | -2212217395085312
	goto l
L:
	ao = 9221120237041090560
	goto M
m:
	bi = 0
	Q = Fn1738(m, bi, 4)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Q + bj
	ap = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(d, float64(0))
	if uint64(ap) < 4294967296 {
		goto R
	}
	R = 2
S:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = R
	S = Q
	goto Q
R:
	R = 1
	goto S
N:
	aq = -2243003720663040
	goto O
B:
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	Fn529(m, b+832, b+72, 93984, b+56, 1238160, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c2
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = au
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	Fn529(m, b+816, b+40, 83880, b+24, 1238232, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c6
	if q == 0 {
		goto q
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c8
	Fn1756(m, b+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto c
r:
	U = int32(c9)
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	u = *(*int32)(unsafe.Add(a, uint32(U)))
	W = b + 796
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if X == 0 {
		goto n
	}
	if W == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if by == W {
		goto T
	}
	v = 0
U:
	if v != 0 {
		goto V
	}
	Fn22(m, u, V)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	y = v
	z = V
	goto o
n:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	v = X
	goto U
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, aV, aW, h, J, K, L, t, i, aX, aY, aZ, j, k, a0 int32
	var N, u, a1, a2, a3, l, a4, a5, a6, a7, a8, v, a9, ba, bb, n int32
	var bc, O, bd, P, Q, w, o, be, bf, bg, bh, p, bi, bj, q, R int32
	var S, T, r, bk, U, bl, bm, d, bn, g, x, V, y, bo, bp, bq int32
	var z, A, B, br, bs, W, X, bt, bu, bv, bw, bx, C, by, bz, bA int32
	var bB, bC, bD, bE, bF int32
	var c, D, e, Y, Z, bG, aa, bH, bI, ab, bJ, bK, E, ac, ad, ae int64
	var af, ag, ah, bL, bM, bN, bO, ai, aj, ak, al, bP, bQ, bR, bS, bT int64
	var bU, am, an, ao, ap, bV, bW, bX, bY, aq, bZ, b0, F, b1, b2, b3 int64
	var b4, b5, ar, as, b6, at, b7, b8, b9, ca, cb, au, f, cc, cd, ce int64
	var cf, cg, ch, G, av, aw, ci, cj, ax, ay, az, ck, cl, cm, cn, aA int64
	var co, cp, aB, cq, cr, aC, aD, cs, ct, cu, cv, aE, aF, cw, cx, aG int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aH, cL, cM int64
	var aI, aJ, s, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aK, aL, cX int64
	var cY, cZ, c0 int64
	var c1, aM, aN, aO, aP, H, aQ, aR, aS, aT, I, c2, c3, c4, c5, c6 float64
	var c7, c8, c9, da float64
	aU = m.G0
	b = aU - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aV-(b+1280)) < 131073 {
		goto e
	}
	Fn390(m, b+1280)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	K = 72
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[4]))))
	t = J * 12
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	if uint32(aX) <= uint32(i) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5]))) = i + L
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(i)>>4)))) = uint8(K)
	j = i
n:
	k = h + j
	D = 4648524056004395008
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(j)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = D
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	Fn214(m, b+1264, b+784, b+768, b+752, b+736)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(l1)
	N = h + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(N)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aa
	c1 = *(*float64)(unsafe.Add(a, uint32(N)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = c1
	if aa != 6 {
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	Fn993(m, b+1040, b+640)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ab+-1) {
		goto p
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto f
	}
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = an
	ao = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bV
	Fn1159(m, b+1200, b+528, b+512, b+496)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
q:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bY
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(aq+-1) {
		goto s
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto h
	}
i:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = au
t:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cf
	Fn471(m, l0, b+416, b+400, b+384, b+368)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	Fn1867(m, b+960, b+352, 97320, 1220376)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = G
	av = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = av
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l2))) = av
	if base.I32_wrap_i64(G) != 0 {
		goto u
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(c4) == 0 {
		goto v
	}
u:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cj
	ax = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn1173(m, b+1136, b+336, b+320)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ay
	az = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = az
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	Fn807(m, b+1248, b+304, b+288, -2059810993)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if C < 6 {
		goto b
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(c5) == 0) != 0 {
		goto b
	}
	if C|128 == 195 {
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	co = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cp
	aB = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	Fn795(m, b+1232, b+272, b+256)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
w:
	aC = 4674789189768708096
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aD
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	Fn740(m, b+960, b+240, b+224)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cv
	aE = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aF
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	Fn807(m, b+960, b+208, b+192, 1841185875)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aG
	cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if cz != 1 {
		goto j
	}
	if aG != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_add(c6, c7)
x:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if cG != 1 {
		goto k
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_ne(c8, float64(-1)) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 0
l:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	Fn1037(m, b+960, b+112, b+96)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cW
y:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	aL = 4681424192686522368
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aL
	cX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	Fn810(m, b+960, b+80, b+64, b+48, 1970251400)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
z:
	m.G0 = b + 3328
	return
a:
	return
m:
	aZ = Fn1760(m, L, K)
	a = m.M
	j = aZ
	goto n
o:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ai
	Fn1867(m, b+1120, b+720, 66696, 1282584)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	al = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = al
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bT
	Fn1166(m, b+1216, b+704, b+688, b+672, b+656)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto r
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	Fn1867(m, b+1168, b+608, 66696, 1220232)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bN
	Fn1166(m, b+1200, b+592, b+576, b+560, b+544)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto q
p:
	if ab == 0 {
		goto g
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bK
	u = b + 624
	E = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if E != 1 {
		goto A
	}
	aO = *(*float64)(unsafe.Add(a, uint32(u)))
	aP = float64(0)
	l = base.F64_gt(aO, aP) | base.F64_lt(aO, aP)
c:
	if l == 0 {
		goto g
	}
	goto f
A:
	H = *(*float64)(unsafe.Add(a, uint32(u)))
	if E&-129 == 67 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[0]))
		a3 = *(*int32)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(H))))
		l = base.B2i32(a3 != a1)
		goto c
	}
	if E == 4 {
		l = base.F64_ne(H, float64(0))
		goto c
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto c
h:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	Fn1867(m, b+1184, b+464, 5520, 1220304)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b4
	O = b + 1152
	bd = 2
	P = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[4]))))
	w = P * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	if uint32(be) <= uint32(o) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5]))) = o + Q
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = 7
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(o)>>4)))) = uint8(bg)
	p = o
C:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(p)
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	q = bj + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bd)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	R = p + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto D
	}
	T = S
E:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	r = h + base.I32_trunc_sat_f64_u(c2)
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = c3
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(b5)
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bk)
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if U != 0 {
		goto F
	}
	bl = 0
	bm = m.G0
	d = bm - 32
	m.G0 = d
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[19])))
	x = Fn1828(m, g, g)
	a = m.M
	V = g << 3
	if V == bl {
		goto G
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bo, y+98048, V)
G:
	if g < 1 {
		goto H
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 98048
	A = bp
	B = bq
I:
	ar = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ar&-8796093022208 != -1618481116086272 {
		W = B
		goto J
	}
	br = Fn1837(m, base.I32_wrap_i64(ar))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(br)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b6
	Fn1834(m, x, A, d)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bs
J:
	X = A + 1
	if g != X {
		z = z + 8
		A = X
		B = W
		goto I
	}
H:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(x)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	Fn721(m, b+960, b+448, 1060608, b+432)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
K:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cb
	goto t
s:
	if aq == 0 {
		goto i
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	v = b + 480
	F = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if F != 1 {
		goto L
	}
	aS = *(*float64)(unsafe.Add(a, uint32(v)))
	aT = float64(0)
	n = base.F64_gt(aS, aT) | base.F64_lt(aS, aT)
d:
	if n == 0 {
		goto i
	}
	goto h
L:
	I = *(*float64)(unsafe.Add(a, uint32(v)))
	if F&-129 == 67 {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[0]))
		bb = *(*int32)(unsafe.Add(a, uint32(ba+base.I32_trunc_sat_f64_u(I))))
		n = base.B2i32(bb != a9)
		goto d
	}
	if F == 4 {
		n = base.F64_ne(I, float64(0))
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(I) != 0)
	goto d
B:
	bh = Fn1760(m, Q, 7)
	a = m.M
	p = bh
	goto C
D:
	T = R
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(U)
	goto K
v:
	aI = 4681424192686522368
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn810(m, b+960, b+32, b+16, b, 1970251400)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto z
b:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cr
	goto w
j:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cD
	Fn1037(m, b+960, b+176, b+160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cF
	goto x
k:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	Fn1188(m, b+960, b+144, b+128)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aH
	cL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cM != 1 {
		goto l
	}
	if aH != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	da = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_add(c9, da)
	goto y
}
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b9, b, ca, cb, cc, cd, aw, ax, H, z, ce, cf, cg, ch, g, ci int32
	var A, ay, az, cj, aA, ck, aB, aC, cl, B, o, cm, aD, cn, aE, aF int32
	var co, cp, aG, aH, cq, cr, cs, ct, aI, aJ, cu, cv, cw, cx, aK, cy int32
	var aL, cz, I, cA, cB, cC, C, cD, k, cE, cF, c, aM, J, cG, cH int32
	var cI, aN, aO, aP, aQ, K, cJ, L, N, cK, cL, p, aR, aS, aT, O int32
	var cM, P, Q, cN, cO, cP, cQ, cR, cS, q, aU, aV, aW, R, cT, S int32
	var T, cU, cV, cW, cX, cY, cZ, r, c0, c1, c2, aX, aY, aZ, U, c3 int32
	var V, W, c4, c5, c6, c7, c8, c9, s, a0, da, a1, db, a2, dc, dd int32
	var a3, a4, a5, X, de, Y, Z, df, dg, t, a6, a7, a8, aa, dh, ab int32
	var ac, di, dj, dk, dl, dm, dn, u, a9, ba, bb, ad, do, ae, af, dp int32
	var dq, dr, ds, dt, du, v, dv, dw, dx, dy, dz, dA, dB, l, dC, dD int32
	var d, bc, ag, dE, dF, dG, bd, be, bf, bg, ah, dH, ai, aj, dI, dJ int32
	var w, dK, dL, ak, dM, bh, dN, bi, bj, dO, dP, bk, bl, bm, al, dQ int32
	var am, an, dR, dS, x, n, dT, dU, e, bn, ao, dV, dW, dX, bo, bp int32
	var bq, br, ap, dY, aq, ar, dZ, d0, y, d1, d2, bs, d3, bt, d4 int32
	var f, bu, bv, d5, d6, bw, bx, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, by, bz, eh, ei, ej, ek, el, em, en, eo, bA, ep, eq, as, er int64
	var es, et, eu, ev, ew, bB, h, bC, bD, ex, ey, ez, eA, eB, bE, eC int64
	var eD, eE, eF, eG, eH, bF, eI, eJ, bG, bH, eK, eL, eM, eN, eO, eP int64
	var eQ, bI, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, bJ, e1, e2, e3 int64
	var e4, e5, e6, bK, e7, e8, bL, D, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, bM, i, bN, bO, fB, fC, fD, fE, fF, bP, fG, fH int64
	var fI, fJ, bQ, E, fK, fL, fM, fN, fO, F, fP, fQ, fR, fS, fT, fU int64
	var bR, fV, fW, fX, fY, bS, fZ, f0, f1, f2, f3, f4, bT, j, bU, bV int64
	var f5, f6, f7, f8, f9, bW, ga, gb, gc, gd, G, ge, gf, gg, gh, gi int64
	var gj int64
	var gk, bX, bY, bZ, b0, b1, b2, b3, b4, at, gl, gm, gn, b5, au, gp float64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, b6, b7, gz, gA, gB, gC, gD float64
	var b8, av float64
	_, _ = dz, dA
	b9 = m.G0
	b = b9 - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ca-(b+1040)) < 131073 {
		goto u
	}
	Fn390(m, b+1040)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
u:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[4]))))
	H = aw * 12
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	if uint32(ce) <= uint32(z) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))) = z + ax
	cf = *(*int32)(unsafe.Add(a, _consts[7]))
	cg = 37
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(z)>>4)))) = uint8(cg)
	g = z
H:
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ci+g))) = cc
	A = g + 32
	ay = 0
I:
	az = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = cj + A
	*(*uint8)(unsafe.Add(a, uint32(aA+-16))) = uint8(az)
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(aA+-24))) = bu
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = ck + A
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(aB+-8))) = bu
	aC = ay + 2
	if 2 != aC {
		A = A + 32
		ay = aC
		goto I
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cl+g)+4)) = 2
	B = cd + g
	gk = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(B)+8)) = gk
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(bv)
	o = base.I32_wrap_i64(bv)
	if uint32(o) < 3 {
		goto r
	}
	cm = 0
	aD = *(*int32)(unsafe.Add(a, _consts[20]))
	if aD == cm {
		goto r
	}
	if uint32(g) < uint32(aD) {
		goto J
	}
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	aE = int32(uint32(g) >> 5)
	aF = cn + aE&134217472 + aE&224
	d5 = *(*int64)(unsafe.Add(a, uint32(aF)))
	d6 = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if d5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(d6^-1) == 0 {
		goto r
	}
J:
	co = *(*int32)(unsafe.Add(a, _consts[21]))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(g)>>9)))) = uint8(cp)
r:
	bX = *(*float64)(unsafe.Add(a, uint32(l3)))
	bw = *(*int64)(unsafe.Add(a, _consts[23]))
	bY = *(*float64)(unsafe.Add(a, _consts[24]))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bx != 1 {
		goto K
	}
	if bw != 1 {
		goto c
	}
	if base.F64_ne(bX, bY) != 0 {
		goto c
	}
v:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ee
	Fn789(m, b+1024, b+752, b+736)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
b:
	m.G0 = b + 3104
	return
a:
	return
G:
	ch = Fn1760(m, ax, 37)
	a = m.M
	g = ch
	goto H
c:
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct != 5 {
		goto L
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	by = *(*int64)(unsafe.Add(a, _consts[25]))
	b0 = *(*float64)(unsafe.Add(a, _consts[26]))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bz != 1 {
		goto M
	}
	if by != 1 {
		goto d
	}
	if base.F64_ne(bZ, b0) != 0 {
		goto d
	}
w:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[27]))
	aK = Fn1738(m, cw, 6)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = aK + cy
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aL))) = cx + 24
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aK)
	goto b
K:
	aG = base.I32_wrap_i64(bw)
	aH = base.I32_wrap_i64(bx)
	if aH&-129 != 67 {
		goto N
	}
	if aG&-129 == 67 {
		goto O
	}
N:
	if aH != aG {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bX) == base.I32_trunc_sat_f64_u(bY) {
		goto v
	}
	goto c
O:
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d8
	cq = 0
	d9 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ea
	cr = Fn1850(m, b+784, b+768)
	a = m.M
	if cr == cq {
		goto c
	}
	goto v
d:
	fj = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fj
	fk = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fm
	Fn1157(m, b+1008, b+336, b+320)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if dx != 0 {
		goto x
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(gv) != 0 {
		goto x
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	Fn1160(m, l0, b+16, b)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
L:
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eo
	Fn404(m, b+3088, b+720, b+704)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bA+-1) {
		goto P
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto y
	}
z:
	if o != 33 {
		goto Q
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ew
	k = b + 816
	cE = 0
	cF = m.G0
	c = cF - 48
	m.G0 = c
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = *(*float64)(unsafe.Add(a, uint32(b+640)))
	J = aM + base.I32_trunc_sat_f64_u(gl)
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if cG == cE {
		goto R
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cH != 0 {
		goto S
	}
R:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bB
e:
	bD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD
	ex = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ex
	aN = base.I32_wrap_i64(bD)
	if aN == 33 {
		goto T
	}
	if aN != 6 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
A:
	m.G0 = c + 48
	eA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eB
	aO = b + 624
	aP = 63936
	aQ = 8
	bE = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if bE&-129 == 67 {
		goto V
	}
	p = 0
f:
	au = base.F64_convert_i32_s(p)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = au
	if base.F64_eq(au, float64(0)) != 0 {
		goto B
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eH
	aR = b + 608
	aS = 63816
	aT = 4
	bF = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if bF&-129 == 67 {
		goto X
	}
	q = 0
g:
	if q != 0 {
		goto Y
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eJ
	aU = b + 592
	aV = 63824
	aW = 5
	bG = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if bG&-129 == 67 {
		goto Z
	}
	r = 0
h:
	if r == 0 {
		goto aa
	}
Y:
	c0 = Fn655(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(c0)
	bH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	eK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eM
	Fn789(m, b+960, b+576, b+560)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eO
	goto b
M:
	aI = base.I32_wrap_i64(by)
	aJ = base.I32_wrap_i64(bz)
	if aJ&-129 != 67 {
		goto ab
	}
	if aI&-129 == 67 {
		goto ac
	}
ab:
	if aJ != aI {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bZ) == base.I32_trunc_sat_f64_u(b0) {
		goto w
	}
	goto d
ac:
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	cu = 0
	ej = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ek
	cv = Fn1850(m, b+368, b+352)
	a = m.M
	if cv == cu {
		goto d
	}
	goto w
y:
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eu
	Fn1160(m, l0, b+672, b+656)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
P:
	if bA == 0 {
		goto z
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eq
	I = b + 688
	as = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if as != 1 {
		goto ad
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(I)))
	b4 = float64(0)
	C = base.F64_gt(b3, b4) | base.F64_lt(b3, b4)
s:
	if C == 0 {
		goto z
	}
	goto y
ad:
	at = *(*float64)(unsafe.Add(a, uint32(I)))
	if as&-129 == 67 {
		cA = 0
		cB = *(*int32)(unsafe.Add(a, _consts[0]))
		cC = *(*int32)(unsafe.Add(a, uint32(cB+base.I32_trunc_sat_f64_u(at))))
		C = base.B2i32(cC != cA)
		goto s
	}
	if as == 4 {
		C = base.F64_ne(at, float64(0))
		goto s
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto s
Q:
	if o == 6 {
		goto ae
	}
	b5 = float64(0)
af:
	au = b5
	goto W
S:
	cI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h = *(*int64)(unsafe.Add(a, uint32(aM+cI)))
	if h == 0 {
		bC = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bC
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bC
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn1739(m, c+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
U:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto A
T:
	ey = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ez
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	gm = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gm))
	goto A
V:
	gn = *(*float64)(unsafe.Add(a, uint32(aO)))
	K = base.I32_trunc_sat_f64_u(gn)
	if aP == K {
		p = 1
		goto f
	}
	cJ = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + K
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if cK != aQ {
		goto ag
	}
	if bE == 195 {
		goto ah
	}
	cL = Fn1848(m, aP, K, aQ)
	a = m.M
	p = cL
	goto f
ag:
	p = cJ
	goto f
ah:
	eC = *(*int64)(unsafe.Add(a, uint32(N+4)))
	eD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	eE = *(*int64)(unsafe.Add(a, uint32(N+4)))
	eF = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	p = base.B2i32(eC == eD) & base.B2i32(eE == eF)
	goto f
ae:
	b5 = float64(1)
	goto af
B:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eS
	eT = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU
	Fn789(m, b+1024, b+528, b+512)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eY
	Fn400(m, b+912, b+496, b+480)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e0
	a3 = b + 464
	a4 = 2424
	a5 = 8
	bJ = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if bJ&-129 == 67 {
		goto ai
	}
	t = 0
i:
	if t != 0 {
		goto C
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e6
	a6 = b + 448
	a7 = 2440
	a8 = 7
	bK = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if bK&-129 == 67 {
		goto aj
	}
	u = 0
j:
	if u != 0 {
		goto C
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e8
	a9 = b + 432
	ba = 63848
	bb = 4
	bL = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if bL&-129 == 67 {
		goto ak
	}
	v = 0
k:
	if v == 0 {
		goto al
	}
C:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fa
	fb = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fb
	fc = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fc
	Fn1159(m, b+3088, b+416, b+400, b+384)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fe
am:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fi
	goto b
aa:
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eQ
	aX = b + 544
	aY = 63840
	aZ = 4
	bI = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if bI&-129 == 67 {
		goto an
	}
	s = 0
l:
	if s == 0 {
		goto B
	}
	a0 = 0
	da = *(*int32)(unsafe.Add(a, _consts[27]))
	a1 = Fn1738(m, a0, 6)
	a = m.M
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = a1 + db
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2))) = da + 26
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a1)
	goto b
X:
	gp = *(*float64)(unsafe.Add(a, uint32(aR)))
	O = base.I32_trunc_sat_f64_u(gp)
	if aS == O {
		q = 1
		goto g
	}
	cM = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = P + O
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cN != aT {
		goto ao
	}
	if bF == 195 {
		goto ap
	}
	cO = Fn1848(m, aS, O, aT)
	a = m.M
	q = cO
	goto g
ao:
	q = cM
	goto g
ap:
	cP = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	cR = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	q = base.B2i32(cP == cQ) & base.B2i32(cR == cS)
	goto g
Z:
	gq = *(*float64)(unsafe.Add(a, uint32(aU)))
	R = base.I32_trunc_sat_f64_u(gq)
	if aV == R {
		r = 1
		goto h
	}
	cT = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = S + R
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	if cU != aW {
		goto aq
	}
	if bG == 195 {
		goto ar
	}
	cV = Fn1848(m, aV, R, aW)
	a = m.M
	r = cV
	goto h
aq:
	r = cT
	goto h
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	cY = *(*int32)(unsafe.Add(a, uint32(T+5)))
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	r = base.B2i32(cW == cX) & base.B2i32(cY == cZ)
	goto h
an:
	gr = *(*float64)(unsafe.Add(a, uint32(aX)))
	U = base.I32_trunc_sat_f64_u(gr)
	if aY == U {
		s = 1
		goto l
	}
	c3 = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = V + U
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if c4 != aZ {
		goto as
	}
	if bI == 195 {
		goto at
	}
	c5 = Fn1848(m, aY, U, aZ)
	a = m.M
	s = c5
	goto l
as:
	s = c3
	goto l
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	c8 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	s = base.B2i32(c6 == c7) & base.B2i32(c8 == c9)
	goto l
al:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fg
	goto am
ai:
	gs = *(*float64)(unsafe.Add(a, uint32(a3)))
	X = base.I32_trunc_sat_f64_u(gs)
	if a4 == X {
		t = 1
		goto i
	}
	de = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = Y + X
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if df != a5 {
		goto au
	}
	if bJ == 195 {
		goto av
	}
	dg = Fn1848(m, a4, X, a5)
	a = m.M
	t = dg
	goto i
au:
	t = de
	goto i
av:
	e1 = *(*int64)(unsafe.Add(a, uint32(Z+4)))
	e2 = *(*int64)(unsafe.Add(a, uint32(Y+2428)))
	e3 = *(*int64)(unsafe.Add(a, uint32(Z+4)))
	e4 = *(*int64)(unsafe.Add(a, uint32(Y+2428)))
	t = base.B2i32(e1 == e2) & base.B2i32(e3 == e4)
	goto i
aj:
	gt = *(*float64)(unsafe.Add(a, uint32(a6)))
	aa = base.I32_trunc_sat_f64_u(gt)
	if a7 == aa {
		u = 1
		goto j
	}
	dh = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = ab + aa
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if di != a8 {
		goto aw
	}
	if bK == 195 {
		goto ax
	}
	dj = Fn1848(m, a7, aa, a8)
	a = m.M
	u = dj
	goto j
aw:
	u = dh
	goto j
ax:
	dk = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	dl = *(*int32)(unsafe.Add(a, uint32(ab+2444)))
	dm = *(*int32)(unsafe.Add(a, uint32(ac+7)))
	dn = *(*int32)(unsafe.Add(a, uint32(ab+2447)))
	u = base.B2i32(dk == dl) & base.B2i32(dm == dn)
	goto j
ak:
	gu = *(*float64)(unsafe.Add(a, uint32(a9)))
	ad = base.I32_trunc_sat_f64_u(gu)
	if ba == ad {
		v = 1
		goto k
	}
	do = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = ae + ad
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if dp != bb {
		goto ay
	}
	if bL == 195 {
		goto az
	}
	dq = Fn1848(m, ba, ad, bb)
	a = m.M
	v = dq
	goto k
ay:
	v = do
	goto k
az:
	dr = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	dt = *(*int32)(unsafe.Add(a, uint32(af+4)))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	v = base.B2i32(dr == ds) & base.B2i32(dt == du)
	goto k
x:
	dz = 0
	fr = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fr
	dA = 8
	fs = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fs
	ft = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ft
	fu = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fv
	Fn789(m, b+960, b+304, b+288)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if o != 33 {
		goto aA
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fA
	l = b + 896
	dC = 0
	dD = m.G0
	d = dD - 48
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	gw = *(*float64)(unsafe.Add(a, uint32(b+272)))
	ag = bc + base.I32_trunc_sat_f64_u(gw)
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dE == dC {
		goto aB
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if dF != 0 {
		goto aC
	}
aB:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bM
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bM
m:
	bO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bO
	fB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fB
	bd = base.I32_wrap_i64(bO)
	if bd == 33 {
		goto aD
	}
	if bd != 6 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
D:
	m.G0 = d + 48
	fE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fF
	be = b + 256
	bf = 63936
	bg = 8
	bP = *(*int64)(unsafe.Add(a, uint32(be)+8))
	if bP&-129 == 67 {
		goto aF
	}
	w = 0
n:
	b7 = base.F64_convert_i32_s(w)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = b7
	bQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bQ
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	fK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	fM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	fO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fO
	Fn1166(m, b+928, b+240, b+224, b+208, b+192)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fU
	Fn1166(m, b+992, b+176, b+160, b+144, b+128)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = gz
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(B)+32)) = uint8(bR)
	ak = base.I32_wrap_i64(bR)
	if uint32(ak) < 3 {
		goto t
	}
	dM = 0
	bh = *(*int32)(unsafe.Add(a, _consts[20]))
	if bh == dM {
		goto t
	}
	if uint32(g) < uint32(bh) {
		goto aH
	}
	dN = *(*int32)(unsafe.Add(a, _consts[22]))
	bi = int32(uint32(g) >> 5)
	bj = dN + bi&134217472 + bi&224
	fV = *(*int64)(unsafe.Add(a, uint32(bj)))
	fW = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	if fV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(fW^-1) == 0 {
		goto t
	}
aH:
	dO = *(*int32)(unsafe.Add(a, _consts[21]))
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(g)>>9)))) = uint8(dP)
t:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	bk = b + 112
	bl = 63728
	bm = 8
	bS = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	if bS&-129 == 67 {
		goto aI
	}
	x = 0
o:
	if x == 0 {
		goto E
	}
	if ak != 33 {
		goto aJ
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f4
	n = b + 848
	dT = 0
	dU = m.G0
	e = dU - 48
	m.G0 = e
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	gB = *(*float64)(unsafe.Add(a, uint32(b+96)))
	ao = bn + base.I32_trunc_sat_f64_u(gB)
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dV == dT {
		goto aK
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if dW != 0 {
		goto aL
	}
aK:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bT
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bT
p:
	bV = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bV
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f5
	bo = base.I32_wrap_i64(bV)
	if bo == 33 {
		goto aM
	}
	if bo != 6 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
F:
	m.G0 = e + 48
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
	bp = b + 80
	bq = 63936
	br = 8
	bW = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if bW&-129 == 67 {
		goto aO
	}
	y = 0
q:
	av = base.F64_convert_i32_s(y)
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = av
	if base.F64_eq(av, float64(0)) != 0 {
		goto E
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[27]))
	bs = Fn1738(m, d1, 6)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = bs + d3
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bt))) = d2 + 25
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bs)
aQ:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto b
aA:
	if o == 6 {
		goto aR
	}
	b6 = float64(0)
aS:
	b7 = b6
	goto aG
aC:
	dG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = *(*int64)(unsafe.Add(a, uint32(bc+dG)))
	if i == 0 {
		bN = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bN
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bN
		goto m
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto m
	}
	if i&4398046511104 != 0 {
		Fn1739(m, d+32, i)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
aE:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto D
aD:
	fC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fD
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	gx = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gx))
	goto D
aF:
	gy = *(*float64)(unsafe.Add(a, uint32(be)))
	ah = base.I32_trunc_sat_f64_u(gy)
	if bf == ah {
		w = 1
		goto n
	}
	dH = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = ai + ah
	dI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dI != bg {
		goto aT
	}
	if bP == 195 {
		goto aU
	}
	dJ = Fn1848(m, bf, ah, bg)
	a = m.M
	w = dJ
	goto n
aT:
	w = dH
	goto n
aU:
	fG = *(*int64)(unsafe.Add(a, uint32(aj+4)))
	fH = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	fI = *(*int64)(unsafe.Add(a, uint32(aj+4)))
	fJ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	w = base.B2i32(fG == fH) & base.B2i32(fI == fJ)
	goto n
aR:
	b6 = float64(1)
	goto aS
E:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	ge = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gf
	gg = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gg
	gh = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	Fn1159(m, b+1024, b+64, b+48, b+32)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aQ
aI:
	gA = *(*float64)(unsafe.Add(a, uint32(bk)))
	al = base.I32_trunc_sat_f64_u(gA)
	if bl == al {
		x = 1
		goto o
	}
	dQ = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = am + al
	dR = *(*int32)(unsafe.Add(a, uint32(an)))
	if dR != bm {
		goto aV
	}
	if bS == 195 {
		goto aW
	}
	dS = Fn1848(m, bl, al, bm)
	a = m.M
	x = dS
	goto o
aV:
	x = dQ
	goto o
aW:
	fZ = *(*int64)(unsafe.Add(a, uint32(an+4)))
	f0 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[42])))
	f1 = *(*int64)(unsafe.Add(a, uint32(an+4)))
	f2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[42])))
	x = base.B2i32(fZ == f0) & base.B2i32(f1 == f2)
	goto o
aJ:
	if ak == 6 {
		goto aX
	}
	b8 = float64(0)
aY:
	av = b8
	goto aP
aL:
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	j = *(*int64)(unsafe.Add(a, uint32(bn+dX)))
	if j == 0 {
		bU = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bU
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bU
		goto p
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
		goto p
	}
	if j&4398046511104 != 0 {
		Fn1739(m, e+32, j)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto p
aN:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto F
aM:
	f6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f7
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	gC = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gC))
	goto F
aO:
	gD = *(*float64)(unsafe.Add(a, uint32(bp)))
	ap = base.I32_trunc_sat_f64_u(gD)
	if bq == ap {
		y = 1
		goto q
	}
	dY = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = aq + ap
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dZ != br {
		goto aZ
	}
	if bW == 195 {
		goto a0
	}
	d0 = Fn1848(m, bq, ap, br)
	a = m.M
	y = d0
	goto q
aZ:
	y = dY
	goto q
a0:
	ga = *(*int64)(unsafe.Add(a, uint32(ar+4)))
	gb = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	gc = *(*int64)(unsafe.Add(a, uint32(ar+4)))
	gd = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	y = base.B2i32(ga == gb) & base.B2i32(gc == gd)
	goto q
aX:
	b8 = float64(1)
	goto aY
}
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bh, b, bi, bj, bk, bl, v, bm, bn, bo, k, P, Q, bp, R, S int32
	var bq, br, bs, bt, bu, bv, T, g, bw, bx, c, U, w, by, bz, bA int32
	var V, W, X, Y, x, bB, y, z, bC, bD, i, bE, bF, A, bG, bH int32
	var bI, l, bJ, bK, Z, bL, aa, ab, B, n, bM, bN, bO, bP, o, bQ int32
	var bR, p, ac, ad, ae, af, h, bS, ag, bT, bU, e, bV, j, C, ah int32
	var D, bW, bX, bY, E, F, G, bZ, b0, ai, aj, b1, b2, H, b3, b4 int32
	var b5, q, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var d, cg, ch, ci, cj, ak, ck, cl, I, al, am, cm, cn, co, cp, an int64
	var ao, cq, cr, cs, ct, ap, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, aq, f, ar, as, cM, cN, cO, cP int64
	var cQ, at, cR, cS, cT, cU, au, r, cV, cW, cX, cY, cZ, s, c0, c1 int64
	var c2, c3, c4, c5, av, c6, c7, J, aw, ax, c8, c9, ay, az, aA, da int64
	var db, dc, dd, de, df, aB, aC, dg, aD, dh, di, dj, dk, dl, aE, aF int64
	var dm, dn, aG, do, dp, K, dq, dr, ds, dt, aH, aI, du, dv, aJ, aK int64
	var t, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, aL, aM, dG, dH, aN int64
	var aO, u, dI, dJ, aP, aQ, dK, dL, dM, dN, aR, aS, dO, dP, aT, aU int64
	var dQ, dR, dS, dT, aV, aW, dU, dV, aX, aY, dW, dX, dY, dZ int64
	var aZ, a0, a1, a2, L, a3, a4, a5, a6, d0, d1, d2, a7, a8, a9, ba float64
	var bb, bc, N, d3, d4, d5, bd, be, bf, bg, O float64
	_, _ = bt, bu
	bh = m.G0
	b = bh - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bi-(b+1200)) < 131073 {
		goto l
	}
	Fn390(m, b+1200)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk == 5 {
		goto g
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	Fn404(m, b+3248, b+832, b+816)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if 1 < uint64(ak+-1) {
		goto r
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto g
	}
m:
	bt = 0
	cA = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cA
	bu = 8
	cB = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cC
	cD = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cE
	Fn789(m, b+1152, b+784, b+768)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cJ
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T != 33 {
		goto s
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cL
	g = b + 1072
	bw = 0
	bx = m.G0
	c = bx - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = *(*float64)(unsafe.Add(a, uint32(b+752)))
	w = U + base.I32_trunc_sat_f64_u(d0)
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if by == bw {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bz != 0 {
		goto u
	}
t:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aq
e:
	as = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	cM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cM
	V = base.I32_wrap_i64(as)
	if V == 33 {
		goto v
	}
	if V != 6 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
n:
	m.G0 = c + 48
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	W = b + 736
	X = 63936
	Y = 8
	at = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if at&-129 == 67 {
		goto x
	}
	i = 0
f:
	a8 = base.F64_convert_i32_s(i)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a8
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = au
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = r
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cZ
	Fn1166(m, b+1104, b+720, b+704, b+688, b+672)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c5
	Fn1166(m, b+1168, b+656, b+640, b+624, b+608)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(av+-1) {
		goto z
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto h
	}
A:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c9
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	Fn1160(m, b+1184, b+576, b+560)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = az
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	da = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = db
	Fn1160(m, b+3248, b+544, b+528)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Z = b + 992
	bL = 2
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[4]))))
	B = aa * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	if uint32(bM) <= uint32(n) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5]))) = n + ab
	bN = *(*int32)(unsafe.Add(a, _consts[7]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(n)>>4)))) = uint8(bO)
	o = n
C:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(o)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	p = bR + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	ac = o + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto D
	}
	ae = ad
E:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ae
	dc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dd
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	h = af + base.I32_trunc_sat_f64_u(d3)
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = d4
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(de)
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = d5
	df = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(df)
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bS)
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[47])))
	if ag != 0 {
		goto F
	}
	bT = 0
	bU = m.G0
	e = bU - 32
	m.G0 = e
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[48])))
	C = Fn1828(m, j, j)
	a = m.M
	ah = j << 3
	if ah == bT {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+bW, D+64024, ah)
G:
	if j < 1 {
		goto H
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 64024
	F = bX
	G = bY
I:
	aB = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if aB&-8796093022208 != -1618481116086272 {
		ai = G
		goto J
	}
	bZ = Fn1837(m, base.I32_wrap_i64(aB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bZ)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aC
	dg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dg
	Fn1834(m, C, F, e)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = b0
J:
	aj = F + 1
	if j != aj {
		E = E + 8
		F = aj
		G = ai
		goto I
	}
H:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(C)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dj
	Fn721(m, b+992, b+512, 1049728, b+496)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
K:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dl
	aE = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	Fn1160(m, b+960, b+480, b+464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aG+-1) {
		goto L
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+960))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto o
	}
p:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dN
	aR = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aS
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	Fn1160(m, b+992, b+208, b+192)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aU
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	Fn529(m, b+992, b+176, 4392, b+160, 1049944, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dT
	aV = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dV
	Fn1160(m, b+992, b+144, b+128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aY
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn529(m, b+992, b+112, 6232, b+96, 1050016, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
M:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dZ
q:
	m.G0 = b + 3264
	return
a:
	return
g:
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, _consts[23]))
	a4 = *(*float64)(unsafe.Add(a, _consts[24]))
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto N
	}
	if al != 1 {
		goto b
	}
	if base.F64_ne(a3, a4) != 0 {
		goto b
	}
c:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
O:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto q
r:
	if ak == 0 {
		goto m
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	v = b + 800
	I = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if I != 1 {
		goto P
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(v)))
	a2 = float64(0)
	k = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
i:
	if k == 0 {
		goto m
	}
	goto g
P:
	L = *(*float64)(unsafe.Add(a, uint32(v)))
	if I&-129 == 67 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(L))))
		k = base.B2i32(bo != bm)
		goto i
	}
	if I == 4 {
		k = base.F64_ne(L, float64(0))
		goto i
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto i
d:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	Fn809(m, b+1184, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto O
b:
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, _consts[43]))
	a6 = *(*float64)(unsafe.Add(a, _consts[44]))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ao != 1 {
		goto Q
	}
	if an != 1 {
		goto d
	}
	if base.F64_ne(a5, a6) != 0 {
		goto d
	}
	goto c
N:
	P = base.I32_wrap_i64(al)
	Q = base.I32_wrap_i64(am)
	if Q&-129 != 67 {
		goto R
	}
	if P&-129 == 67 {
		goto S
	}
R:
	if Q != P {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a3) != base.I32_trunc_sat_f64_u(a4) {
		goto b
	}
	goto c
S:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	bp = Fn1850(m, b+80, b+64)
	a = m.M
	if bp != 0 {
		goto c
	}
	goto b
Q:
	R = base.I32_wrap_i64(an)
	S = base.I32_wrap_i64(ao)
	if S&-129 != 67 {
		goto T
	}
	if R&-129 == 67 {
		goto U
	}
T:
	if S != R {
		goto d
	}
	if base.I32_trunc_sat_f64_u(a5) == base.I32_trunc_sat_f64_u(a6) {
		goto c
	}
	goto d
U:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	bq = 0
	cs = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	br = Fn1850(m, b+48, b+32)
	a = m.M
	if br == bq {
		goto d
	}
	goto c
s:
	if T == 6 {
		goto V
	}
	a7 = float64(0)
W:
	a8 = a7
	goto y
u:
	bA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(U+bA)))
	if f == 0 {
		ar = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ar
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ar
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn1739(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto n
v:
	cN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cO
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d1))
	goto n
x:
	d2 = *(*float64)(unsafe.Add(a, uint32(W)))
	x = base.I32_trunc_sat_f64_u(d2)
	if X == x {
		i = 1
		goto f
	}
	bB = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y + x
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if bC != Y {
		goto X
	}
	if at == 195 {
		goto Y
	}
	bD = Fn1848(m, X, x, Y)
	a = m.M
	i = bD
	goto f
X:
	i = bB
	goto f
Y:
	cR = *(*int64)(unsafe.Add(a, uint32(z+4)))
	cS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	cT = *(*int64)(unsafe.Add(a, uint32(z+4)))
	cU = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	i = base.B2i32(cR == cS) & base.B2i32(cT == cU)
	goto f
V:
	a7 = float64(1)
	goto W
h:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto q
z:
	if av == 0 {
		goto h
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c7
	A = b + 592
	J = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if J != 1 {
		goto Z
	}
	bb = *(*float64)(unsafe.Add(a, uint32(A)))
	bc = float64(0)
	l = base.F64_gt(bb, bc) | base.F64_lt(bb, bc)
j:
	if l != 0 {
		goto A
	}
	goto h
Z:
	N = *(*float64)(unsafe.Add(a, uint32(A)))
	if J&-129 == 67 {
		bG = 0
		bH = *(*int32)(unsafe.Add(a, _consts[0]))
		bI = *(*int32)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(N))))
		l = base.B2i32(bI != bG)
		goto j
	}
	if J == 4 {
		l = base.F64_ne(N, float64(0))
		goto j
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto j
B:
	bP = Fn1760(m, ab, 7)
	a = m.M
	o = bP
	goto C
D:
	ae = ac
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ag)
	goto K
o:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dr
	ds = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dt
	aH = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aI
	du = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	Fn1160(m, b+992, b+432, b+416)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aK
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	Fn1159(m, b+1136, b+400, b+384, b+368)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dB
	Fn529(m, b+992, b+352, 63464, b+336, 1049800, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dD
	dE = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = dE
	dF = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dF
	aL = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dH
	Fn1160(m, b+992, b+320, b+304)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	Fn1159(m, b+992, b+288, b+272, b+256)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aQ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn529(m, b+992, b+240, 63456, b+224, 1049872, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto M
L:
	if aG == 0 {
		goto p
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dp
	H = b + 448
	K = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if K != 1 {
		goto aa
	}
	bf = *(*float64)(unsafe.Add(a, uint32(H)))
	bg = float64(0)
	q = base.F64_gt(bf, bg) | base.F64_lt(bf, bg)
k:
	if q == 0 {
		goto p
	}
	goto o
aa:
	O = *(*float64)(unsafe.Add(a, uint32(H)))
	if K&-129 == 67 {
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[0]))
		b5 = *(*int32)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(O))))
		q = base.B2i32(b5 != b3)
		goto k
	}
	if K == 4 {
		q = base.F64_ne(O, float64(0))
		goto k
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto k
}
func Fn433(m *base.Module, l0 int32) {
	a := m.M
	var b6, b, b7, b8, b9, aj, ca, O, g, s, t, ak, al, cb, i, n int32
	var cc, cd, ce, P, cf, am, Q, u, cg, ch, an, ci, cj, ck, cl, ao int32
	var ap, R, v, cm, cn, co, aq, cp, j, o, cq, cr, cs, S, ct, ar int32
	var T, w, cu, cv, as, cw, cx, cy, cz, x, cA, cB, at, cC, cD, au int32
	var cE, p, cF, av, cG, aw, cH, ax, ay, U, y, cI, cJ, cK, cL, z int32
	var cM, cN, A, az, aA, aB, cO, cP, cQ, aC, cR, aD, cS, aE, aF, V int32
	var B, cT, cU, cV, cW, C, cX, cY, aG, cZ, c0, c1, c2, W, aH, aI int32
	var aJ, aK, c3, aL, c4, X, aM, aN, c5, c6, c7, c8, c9, da, aO, db int32
	var aP, aQ, Y, D, dc, dd, de, df, E, dg, dh, F, aR, aS, aT, di int32
	var dj, dk, dl, dm, dn, aU, aV, aW, Z, G, do, dp, dq, dr, q, ds int32
	var aX, H, aY, aZ, a0, a1, dt, du, dv, dw, dx, a2, a3, aa, I, dy int32
	var dz, dA, r, J, a4, dB, a5, dC, ab, a6, a7, dD, dE, a8, dF, dG int32
	var dH, dI, dJ int32
	var c, dK, dL, a9, ac, dM, dN, ba, bb, ad, bc, ae, bd, be, K, bf int64
	var bg, bh, dO, dP, dQ, bi, af, dR, dS, bj, bk, ag, bl, ah, bm, bn int64
	var L, bo, bp, bq, dT, k, dU, dV, h, dW, dX, br, bs, bt, bu, dY int64
	var dZ, d0, d1, bv, bw, d2, d3, d4, d5, d6, d7, d8, d9, bx, by, bz int64
	var bA, bB, bC, bD, ai, ea, eb, bE, bF, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bG int64
	var bH, eO, eP, eQ, eR, eS, eT, eU, eV, bI, bJ, bK, bL, bM, N, bN int64
	var bO, eW, eX, eY, eZ, e0, bP, l, bQ, bR, e1, e2, e3, e4, bS, bT int64
	var e5, e6, e7, e8, e9, fa, bU int64
	var d, fb, e, bV, bW, bX, bY, bZ, b0, b1, b2, f, b3, b4, b5 float64
	_, _, _, _, _, _, _ = b9, cd, ci, cl, cr, cw, cz
	b6 = m.G0
	b = b6 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b7-(b+928)) < 131073 {
		goto g
	}
	Fn390(m, b+928)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
g:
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
	b9 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = aj + 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	ca = *(*int32)(unsafe.Add(a, _consts[50]))
	O = ca + aj<<4
	d = *(*float64)(unsafe.Add(a, uint32(O)+8))
	g = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	switch s + -4 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 11:
		goto w
	}
	if s&-2 != 16 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, _consts[51]))
	p = base.I32_trunc_sat_f64_u(d)
	if uint32(cE) <= uint32(p) {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, _consts[52]))
	h = *(*int64)(unsafe.Add(a, uint32(cF+p<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
i:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dX
h:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if cG != 0 {
		goto j
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(fb) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d
	if s != 16 {
		goto z
	}
	aw = b + 864
	cH = 2
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[4]))))
	U = ax * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	cI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	if uint32(cI) <= uint32(y) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5]))) = y + ay
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	cK = 7
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(y)>>4)))) = uint8(cK)
	z = y
B:
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_convert_i32_u(z)
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	A = cN + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cH)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cM)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	az = z + 16
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto C
	}
	aB = aA
D:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aB
	br = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = br
	bs = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bt
	bu = 4681892034884141056
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	Fn807(m, b+688, b+112, b+96, 132808088)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d1
	Fn816(m, b+704, b+80, b+64)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bv = 4681892034884141056
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bv
	bw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	Fn1192(m, b+896, b+48, b+32, b+16)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
E:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = by
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	c0 = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(p) < uint32(c0) {
		goto F
	}
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[52]))
	W = p<<1 + 64
	aH = 3
	aI = Fn386(m, c2, W<<(uint(aH)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = aI
	aJ = *(*int32)(unsafe.Add(a, _consts[51]))
	aK = (W - aJ) << (uint(aH) % 32)
	if aK == c1 {
		goto G
	}
	base.MemoryFill(m, aI+aJ<<3, int32(0), aK)
G:
	*(*int32)(unsafe.Add(a, _consts[51])) = W
F:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto d
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	bB = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bB) {
		goto I
	}
	bC = bB
J:
	ai = bC
k:
	c5 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c5+p<<3))) = ai
j:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
b:
	m.G0 = b + 2976
	return
a:
	return
K:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	goto b
L:
	Fn433(m, b+896)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	bQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	bR = 4678098719768313856
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e2
	Fn471(m, b+720, b+560, b+544, b+528, b+512)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e4
	Fn433(m, b+880)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	bT = 4679119066558889984
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e8
	Fn810(m, b+704, b+496, b+480, b+464, 1390467095)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fa
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	b4 = float64(0)
	if base.F64_ne(d, b4) != 0 {
		goto O
	}
	b5 = b4
P:
	*(*float64)(unsafe.Add(a, uint32(l0))) = b5
	goto b
Q:
	dn = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[4]))))
	Z = aV * 12
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	do = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(do) <= uint32(G) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))) = G + aW
	dp = *(*int32)(unsafe.Add(a, _consts[7]))
	dq = 72
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(G)>>4)))) = uint8(dq)
	q = G
S:
	ds = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aX + q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aY = q + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(H))) = dn
	base.MemoryFill(m, aX+aY, int32(0), int32(32))
	aZ = aU + q
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	b0 = float64(0)
	b1 = base.F64_convert_i32_u(q)
	if base.F64_gt(d, b0) == a0 {
		goto T
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	b2 = b0
U:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = b1
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if dt == 0 {
		goto V
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	Fn1867(m, b+848, b+448, 63720, 1051240)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn433(m, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eT
	Fn1159(m, b+880, b+432, b+416, b+400)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
W:
	b3 = base.F64_add(b2, float64(1))
	if base.F64_lt(b3, d) != 0 {
		b2 = b3
		goto U
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = b1
	goto b
X:
	aO = b + 896
	db = 2
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[4]))))
	Y = aP * 12
	D = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	if uint32(dc) <= uint32(D) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))) = D + aQ
	dd = *(*int32)(unsafe.Add(a, _consts[7]))
	de = 7
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(D)>>4)))) = uint8(de)
	E = D
Z:
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_convert_i32_u(E)
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	F = dh + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(db)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	aR = E + 16
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto aa
	}
	aT = aS
ab:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aT
	es = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = et
	bX = float64(0)
	if base.F64_gt(d, bX) == 0 {
		goto ac
	}
	bY = bX
ad:
	Fn433(m, b+736)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ex
	Fn433(m, b+864)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if dk != 1 {
		goto ae
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eD
	Fn794(m, b+848, b+288, b+272, b+256)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
af:
	bZ = base.F64_add(bY, float64(1))
	if base.F64_lt(bZ, d) != 0 {
		bY = bZ
		goto ad
	}
ac:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
	goto b
ag:
	Fn433(m, b+832)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn433(m, b+816)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn1867(m, b+880, b+240, 64640, 1051168)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ef
	Fn433(m, b+800)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	bV = float64(0)
	if base.F64_ne(d, bV) != 0 {
		goto ah
	}
	bW = bV
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bW
	eg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = er
	Fn1697(m, l0, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
z:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d9
	Fn434(m, b+896, b+128)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto E
c:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d7
	goto b
u:
	aC = b + 912
	cR = *(*int32)(unsafe.Add(a, _consts[56]))
	aD = g + 4
	if uint32(aD) < 8193 {
		goto aj
	}
	cS = Fn1760(m, aD, 195)
	a = m.M
	C = cS
l:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cY + C
	*(*int32)(unsafe.Add(a, uint32(aG))) = g
	if g == cX {
		goto ak
	}
	base.MemoryCopy(m, aG+4, cR+base.I32_trunc_sat_f64_u(d), g)
ak:
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(C)
	goto c
w:
	cD = *(*int32)(unsafe.Add(a, _consts[57]))
	k = *(*int64)(unsafe.Add(a, uint32(cD+base.I32_trunc_sat_f64_u(d)<<3)))
	if 18444492273895866367 < uint64(k) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
m:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dV
	goto c
v:
	t = g << 1
	ak = t + 4
	if uint32(ak) < 8193 {
		goto am
	}
	al = 67
	cb = m.G0
	i = cb - 32
	m.G0 = i
	n = ak
n:
	cc = *(*int32)(unsafe.Add(a, _consts[20]))
	if cc != 0 {
		goto an
	}
	Fn1762(m)
	a = m.M
	goto n
e:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	at = cB + x
	*(*int32)(unsafe.Add(a, uint32(at))) = g
	if t == cA {
		goto ao
	}
	cC = *(*int32)(unsafe.Add(a, _consts[56]))
	base.MemoryCopy(m, at+4, cC+base.I32_trunc_sat_f64_u(d), t)
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(x)
	goto c
am:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+11)>>3))+uint32(_consts[58]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[4]))))
	R = ao * 12
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	cm = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	if uint32(cm) <= uint32(v) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5]))) = v + ap
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	co = 67
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(v)>>4)))) = uint8(co)
	x = v
	goto e
aq:
	x = an
	goto e
ar:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cj
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	dO = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dO) >> 20)
	ck = *(*int32)(unsafe.Add(a, _consts[61]))
	cl = Fn1732(m, ck, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = i + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5]))) = u + am
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(u)>>4)))) = uint8(al)
	an = u
	goto o
an:
	cd = 0
	dK = *(*int64)(unsafe.Add(a, _consts[62]))
	dL = *(*int64)(unsafe.Add(a, _consts[63]))
	a9 = dK + dL
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	dM = *(*int64)(unsafe.Add(a, _consts[65]))
	if dM < 51 {
		ae = ac
		goto at
	}
	dN = *(*int64)(unsafe.Add(a, _consts[66]))
	ba = dN << 1
	bb = 134217728
	if ba < bb {
		goto au
	}
	ad = bb
av:
	if ac < ad {
		goto aw
	}
	bc = ac
ax:
	ae = bc
at:
	bd = 134217728
	be = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(be) < uint64(bd) {
		goto ay
	}
	K = 0
az:
	bf = 1048576
	if uint64(bf) < uint64(K) {
		goto aA
	}
	bg = bf
aB:
	if uint64(K) < uint64(ae) {
		goto aC
	}
	bh = ae
aD:
	if a9 < bh {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, a9)
	a = m.M
aE:
	if uint32(n) < 8193 {
		goto aF
	}
	ce = Fn1782(m, n, al)
	a = m.M
	an = ce
	goto o
au:
	ad = ba
	goto av
aw:
	bc = ad
	goto ax
ay:
	K = int64(uint64(bd-be) >> 2)
	goto az
aA:
	bg = K
	goto aB
aC:
	bh = bg
	goto aD
aF:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[58]))))
	cf = Fn1780(m, P)
	a = m.M
	if cf == 0 {
		goto ar
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[4]))))
	Q = P * 12
	u = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	if uint32(cg) <= uint32(u) {
		n = am
		goto n
	}
	goto as
ap:
	aq = 67
	cp = m.G0
	j = cp - 32
	m.G0 = j
	o = ap
p:
	cq = *(*int32)(unsafe.Add(a, _consts[20]))
	if cq != 0 {
		goto aG
	}
	Fn1762(m)
	a = m.M
	goto p
aH:
	x = as
	goto e
aI:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cx
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	dT = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dT) >> 20)
	cy = *(*int32)(unsafe.Add(a, _consts[61]))
	cz = Fn1732(m, cy, 33561946, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = j + 32
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))) = w + ar
	cv = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(w)>>4)))) = uint8(aq)
	as = w
	goto q
aG:
	cr = 0
	dP = *(*int64)(unsafe.Add(a, _consts[62]))
	dQ = *(*int64)(unsafe.Add(a, _consts[63]))
	bi = dP + dQ
	af = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	dR = *(*int64)(unsafe.Add(a, _consts[65]))
	if dR < 51 {
		ah = af
		goto aK
	}
	dS = *(*int64)(unsafe.Add(a, _consts[66]))
	bj = dS << 1
	bk = 134217728
	if bj < bk {
		goto aL
	}
	ag = bk
aM:
	if af < ag {
		goto aN
	}
	bl = af
aO:
	ah = bl
aK:
	bm = 134217728
	bn = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(bn) < uint64(bm) {
		goto aP
	}
	L = 0
aQ:
	bo = 1048576
	if uint64(bo) < uint64(L) {
		goto aR
	}
	bp = bo
aS:
	if uint64(L) < uint64(ah) {
		goto aT
	}
	bq = ah
aU:
	if bi < bq {
		goto aV
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, bi)
	a = m.M
aV:
	if uint32(o) < 8193 {
		goto aW
	}
	cs = Fn1782(m, o, aq)
	a = m.M
	as = cs
	goto q
aL:
	ag = bj
	goto aM
aN:
	bl = ag
	goto aO
aP:
	L = int64(uint64(bm-bn) >> 2)
	goto aQ
aR:
	bp = L
	goto aS
aT:
	bq = bp
	goto aU
aW:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[58]))))
	ct = Fn1780(m, S)
	a = m.M
	if ct == 0 {
		goto aI
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[4]))))
	T = S * 12
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	cu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	if uint32(cu) <= uint32(w) {
		o = ar
		goto p
	}
	goto aJ
al:
	if k&4398046511104 != 0 {
		au = b + 704
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
x:
	switch s + -1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto aX
	default:
		goto K
	case 11:
		goto Q
	case 12:
		goto X
	case 13:
		goto ag
	case 14:
		goto c
	case 17:
		goto L
	}
y:
	if h&4398046511104 != 0 {
		av = b + 704
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
A:
	cL = Fn1760(m, ay, 7)
	a = m.M
	z = cL
	goto B
C:
	aB = az
	goto D
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
aj:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+11)>>3))+uint32(_consts[58]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[4]))))
	V = aE * 12
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	cT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	if !(uint32(cT) <= uint32(B)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))) = B + aF
		cU = *(*int32)(unsafe.Add(a, _consts[7]))
		cV = 195
		*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(B)>>4)))) = uint8(cV)
		C = B
		goto l
	}
	cW = Fn1760(m, aF, 195)
	a = m.M
	C = cW
	goto l
d:
	ai = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
aY:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aZ:
	ai = base.I64_extend_i32_u(aN) | -2212217395085312
	goto k
I:
	bC = 9221120237041090560
	goto J
r:
	c3 = 0
	aL = Fn1738(m, c3, 4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aL + c4
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(e, float64(0))
	if uint64(bD) < 4294967296 {
		goto a0
	}
	aM = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aM
	aN = aL
	goto aZ
a0:
	aM = 1
	goto a1
ah:
	bW = float64(1)
	goto ai
Y:
	df = Fn1760(m, aQ, 7)
	a = m.M
	E = df
	goto Z
aa:
	aT = aR
	goto ab
ae:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eJ
	Fn794(m, b+704, b+336, b+320, b+304)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eL
	goto af
R:
	dr = Fn1760(m, aW, 72)
	a = m.M
	q = dr
	goto S
V:
	Fn433(m, b+864)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	a2 = 72
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[4]))))
	aa = a1 * 12
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	if uint32(dy) <= uint32(I) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5]))) = I + a3
	dz = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(I)>>4)))) = uint8(a2)
	r = I
a3:
	J = aU + r
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	eU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eV
	a4 = b + 384
	f = *(*float64)(unsafe.Add(a, uint32(a4)))
	bI = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	bJ = bI + -1
	if 3 < uint64(bJ) {
		goto f
	}
	switch base.I32_wrap_i64(bJ) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto a4
	}
	bK = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bK) {
		goto a5
	}
	bL = bK
a6:
	N = bL
s:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = dE + r
	*(*int32)(unsafe.Add(a, uint32(a8))) = 1
	if N == 0 {
		goto a7
	}
	bN = N
a8:
	*(*int64)(unsafe.Add(a, uint32(a8+dD)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(r)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	eW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eY
	Fn804(m, b+704, b+368, b+352)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e0
	goto W
a2:
	dA = Fn1760(m, a3, a2)
	a = m.M
	r = dA
	goto a3
f:
	N = bI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
a4:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
a9:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	a7 = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ba:
	N = base.I64_extend_i32_u(a7) | -2212217395085312
	goto s
a5:
	bL = 9221120237041090560
	goto a6
t:
	dB = 0
	a5 = Fn1738(m, dB, 4)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = a5 + dC
	bM = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(f, float64(0))
	if uint64(bM) < 4294967296 {
		goto bb
	}
	a6 = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a6
	a7 = a5
	goto ba
bb:
	a6 = 1
	goto bc
a7:
	bN = -2243003720663040
	goto a8
O:
	b5 = float64(1)
	goto P
}
func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, L, e, aV, aW, aX, aY, aZ, ad, a0, a1, a2, a3, f, ae, N int64
	var O, a4, a5, af, a6, a7, ag, ah, a8, a9, P, g, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var ai, bu, bv, bw, bx, aj, Q, by, bz, ak, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, h, al, am int64
	var an, i, ao, ap, aq, bT, bU, bV, bW, bX, bY int64
	var bZ, b, R, S, b0, t, b1, b2, u, j, v, o, w, ar, x, y int32
	var as, b3, at, au, T, z, b4, b5, b6, b7, k, av, aw, A, ax, U int32
	var B, ay, C, D, az, b8, aA, aB, V, E, b9, ca, cb, cc, l, aC int32
	var aD, F, aE, W, aF, d, G, X, cd, ce, cf, aG, cg, ch, ci, Y int32
	var cj, ck, cl, H, cm, aH, p, cn, co, cp, aI, cq, cr, cs, ct, Z int32
	var cu, aJ, I, cv, aK, aL, J, aM, cw, n, aN, cx, cy, cz, cA, aa int32
	var ab, q, K, cB, cC, cD, aO, cE, cF, cG, aP, cH, aQ int32
	var cI, cJ, cK, cL, cM, cN, aR, aS, aT, aU, ac, s, cO, r float64
	_ = cu
	c = 0
	bZ = m.G0
	b = bZ - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R&-129 == 67 {
		goto d
	}
	if R < 6 {
		goto d
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(R == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cI) == 0) != 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto q
	}
	if L != 7 {
		goto B
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto q
	}
B:
	S = base.I32_wrap_i64(L)
	if uint32(S+-1) < 2 {
		goto r
	}
	if S == 195 {
		goto r
	}
	if S != 67 {
		goto C
	}
r:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	Fn896(m, b+496, b+448, b+432, b+416)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
D:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aZ
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	t = base.I32_wrap_i64(ad)
	if t&-129 == 67 {
		goto e
	}
	if t < 6 {
		goto e
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cK) == 0) != 0 {
		goto e
	}
	if t != 33 {
		goto E
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn849(m, b+688, b+384)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
F:
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+688))
	v = j + base.I32_trunc_sat_f64_u(cL)
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	if u < o {
		goto G
	}
	w = u
H:
	ar = 4
	if ar < w {
		goto I
	}
	x = ar
J:
	if 16777217 <= w {
		goto K
	}
	y = x << 3
	as = y + 16
	if uint32(as) < 8193 {
		goto L
	}
	b3 = Fn1760(m, as, 72)
	a = m.M
	k = b3
s:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aw + k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	ax = k + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A))) = u
	if y == av {
		goto M
	}
	base.MemoryFill(m, aw+ax, int32(0), y)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(k)
	U = 0
	if U < o {
		goto N
	}
	B = U
O:
	ay = 4
	if ay < B {
		goto P
	}
	C = ay
Q:
	if 16777217 <= B {
		goto R
	}
	D = C << 3
	az = D + 16
	if uint32(az) < 8193 {
		goto S
	}
	b8 = Fn1760(m, az, 72)
	a = m.M
	l = b8
t:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aD + l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	aE = l + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(F))) = U
	if D == aC {
		goto T
	}
	base.MemoryFill(m, aD+aE, int32(0), D)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	if o < 1 {
		goto f
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	W = j + base.I32_trunc_sat_f64_u(cM)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+664))
	d = u
	G = 0
	X = j
U:
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(cd) <= uint32(G) {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ce) <= uint32(G) {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int64)(unsafe.Add(a, uint32(X+cf)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
h:
	N = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	Fn809(m, b+576, b+368, b+352)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ch != 0 {
		goto W
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		n = d
		goto b
	}
W:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	ag = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	Fn807(m, b+592, b+336, b+320, -2091850227)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(ah+-1) {
		goto X
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto u
	}
	n = d
b:
	aN = G + 1
	if o == aN {
		goto Y
	}
	d = n
	G = aN
	X = X + 8
	goto U
f:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	m.G0 = b + 704
	return
Y:
	if n < 1 {
		goto f
	}
	aa = j + l
	ab = j + k
	q = 0
	K = j
Z:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(cB) <= uint32(q) {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(cC) <= uint32(q) {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h = *(*int64)(unsafe.Add(a, uint32(K+cD)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	cE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(cE) <= uint32(q) {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(cF) <= uint32(q) {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	i = *(*int64)(unsafe.Add(a, uint32(K+cG)))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn808(m, b+688, b+32, b+16, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aQ = q + 1
	if n != aQ {
		q = aQ
		K = K + 8
		goto Z
	}
	goto f
d:
	Fn1758(m, 42, 31752)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1758(m, 42, 5200)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aY
	goto D
a:
	return
e:
	Fn1758(m, 42, 31784)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a3
	Fn814(m, b+688, b+400, 3)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto F
G:
	w = o
	goto H
I:
	x = w
	goto J
K:
	Fn1827(m, base.I64_extend_i32_u(x))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+23)>>3))+uint32(_consts[58]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[4]))))
	T = at * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	if !(uint32(b4) <= uint32(z)) {
		*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))) = z + au
		b5 = *(*int32)(unsafe.Add(a, _consts[7]))
		b6 = 72
		*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(z)>>4)))) = uint8(b6)
		k = z
		goto s
	}
	b7 = Fn1760(m, au, 72)
	a = m.M
	k = b7
	goto s
N:
	B = o
	goto O
P:
	C = B
	goto Q
R:
	Fn1827(m, base.I64_extend_i32_u(C))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+23)>>3))+uint32(_consts[58]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[4]))))
	V = aA * 12
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	if !(uint32(b9) <= uint32(E)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))) = E + aB
		ca = *(*int32)(unsafe.Add(a, _consts[7]))
		cb = 72
		*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(E)>>4)))) = uint8(cb)
		l = E
		goto t
	}
	cc = Fn1760(m, aB, 72)
	a = m.M
	l = cc
	goto t
ac:
	Fn1758(m, 42, 31816)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ae
	goto h
V:
	if f&4398046511104 != 0 {
		aG = b + 688
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
m:
	goto ac
u:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if cm != 1 {
		goto ad
	}
	switch aF + -67 {
	case 0:
		goto v
	case 1, 2, 3, 4:
		goto ae
	case 5:
		goto af
	default:
	}
	if aF == 195 {
		goto v
	}
ae:
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	Fn789(m, b+688, b+192, b+176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	Z = base.I32_wrap_i64(Q)
	if Z&-129 == 67 {
		goto m
	}
	if Z < 6 {
		goto m
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.B2i32(Z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cO) == 0) != 0 {
		goto m
	}
	r = base.F64_convert_i32_s(d)
	cu = base.B2i32(-1 < d)
	if -1 < d {
		I = d
		goto ag
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto ah
	}
	aJ = 0
ai:
	I = aJ
ag:
	if 2147483646 < uint32(I) {
		goto w
	}
	if base.F64_ne(r, base.F64_convert_i32_u(I)) != 0 {
		goto w
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	Fn1834(m, k, I, b+112)
	a = m.M
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = r
	aK = d + 1
	if -1 < d {
		J = d
		goto ak
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto al
	}
	aL = 0
am:
	J = aL
ak:
	if aK < d {
		goto an
	}
	aM = aK
ao:
	if 2147483646 < uint32(J) {
		goto x
	}
	if base.F64_ne(r, base.F64_convert_i32_u(J)) != 0 {
		goto x
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	Fn1834(m, l, J, b+48)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bI
ap:
	n = aM
	goto b
X:
	if ah == 0 {
		n = d
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	Y = b + 304
	P = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if P != 1 {
		goto aq
	}
	aT = *(*float64)(unsafe.Add(a, uint32(Y)))
	aU = float64(0)
	H = base.F64_gt(aT, aU) | base.F64_lt(aT, aU)
o:
	if H == 0 {
		n = d
		goto b
	}
	goto u
aq:
	ac = *(*float64)(unsafe.Add(a, uint32(Y)))
	if P&-129 == 67 {
		cj = 0
		ck = *(*int32)(unsafe.Add(a, _consts[0]))
		cl = *(*int32)(unsafe.Add(a, uint32(ck+base.I32_trunc_sat_f64_u(ac))))
		H = base.B2i32(cl != cj)
		goto o
	}
	if P == 4 {
		H = base.F64_ne(ac, float64(0))
		goto o
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0)
	goto o
y:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	goto n
c:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	goto y
p:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	goto c
v:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	Fn584(m, b+544, b+256, b+240)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto n
ad:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	Fn789(m, b+688, b+288, b+272)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	goto n
af:
	s = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto z
	}
	p = base.I32_trunc_sat_f64_u(s)
ar:
	if 2147483646 < uint32(p) {
		goto A
	}
	if base.F64_ne(s, base.F64_convert_i32_u(p)) != 0 {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(cn) <= uint32(p) {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(co) <= uint32(p) {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+cp+p<<3)))
	if g == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(g) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	goto c
z:
	if base.F64_gt(s, float64(0)) != 0 {
		goto at
	}
	aH = 0
au:
	p = aH
	goto ar
at:
	aH = -1
	goto au
A:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	Fn789(m, b+528, b+224, b+208)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto y
as:
	if g&4398046511104 != 0 {
		aI = b + 688
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
ah:
	aJ = -1
	goto ai
w:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	bA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	bC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	Fn794(m, b+688, b+160, b+144, b+128)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aj
al:
	aL = -1
	goto am
an:
	aM = 2147483647
	goto ao
x:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	Fn794(m, b+688, b+96, b+80, b+64)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	goto ap
i:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = al
	goto j
aa:
	if h&4398046511104 != 0 {
		aO = b + 688
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
k:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ao
	goto l
ab:
	if i&4398046511104 != 0 {
		aP = b + 688
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
}
func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, H, f, aM, aN, aO, aP, aQ, T, aR, aS, aT, U, V, aU int64
	var aV, W, aW, aX, s, X, aY, aZ, a0, t, Y, a1, u, a2, a3, I int64
	var Z, a4, a5, a6, a7, aa, a8, a9, ba, ab, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, ac, v, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, h, bC, bD, bE, bF, ad, bG, bH, bI int64
	var ae, bJ, bK, bL, bM, bN, af, w, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, ag, bZ, b0, ah, x, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb int64
	var cc, b, cd, J, ce, ai, cf, cg, ch, aj, ak, ci, al, y, cj, z int32
	var A, am, n, an, ao, o, K, ck, L, N, cl, ap, aq, cm, cn, co int32
	var B, ar, cp, cq, cr, cs, O, ct, cu, cv, C, P, cw, cx, as, cy int32
	var cz, cA, cB, cC, cD, cE, cF, at, i, au, av, D, cG, cH, cI, aw int32
	var j, cJ, cK, cL, ax, cM, cN, cO, cP, cQ int32
	var cR, ay, E, cS, F, g, az, cT, k, Q, aA, aB, G, aC, aD, e float64
	var cU, aE, aF, l, p, aG, aH, aI, R, aJ, q, r, cV, aK, cW, c float64
	var cX, aL float64
	d = 0
	cc = m.G0
	b = cc - 1008
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd != 0 {
		goto v
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l3))) = S
v:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto j
	}
	if H != 7 {
		goto w
	}
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cR) == 0 {
		goto j
	}
w:
	J = base.I32_wrap_i64(H)
	if uint32(J+-1) < 2 {
		goto k
	}
	if J == 195 {
		goto k
	}
	if J != 67 {
		goto x
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aN
	Fn896(m, b+960, b+720, b+704, b+688)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aQ
	T = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	ay = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ai = base.I32_wrap_i64(T)
	if ai != 72 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+base.I32_trunc_sat_f64_u(ay))))
	e = base.F64_convert_i32_u(cg)
b:
	co = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if co != 6 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = B + base.I32_trunc_sat_f64_u(cU)
	cp = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(cp)
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	X = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	aY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	aE = float64(0)
	cq = Fn1861(m, b+608, b+592)
	a = m.M
	if base.F64_ne(e, aE) != 0 {
		goto B
	}
	if cq == -1 {
		goto C
	}
B:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	cr = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(cr)
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	Y = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a1
	cs = Fn1861(m, b+576, b+560)
	a = m.M
	if cs != -1 {
		q = aE
		goto l
	}
	aF = float64(0)
	u = 2
	l = aF
	p = aF
D:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = u
	if 1 < uint64(u+-1) {
		goto E
	}
	aG = float64(0)
	P = base.F64_gt(p, aG) | base.F64_lt(p, aG) ^ 1
m:
	if base.F64_lt(l, e) == 0 {
		goto n
	}
	if P == 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = l
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	Fn791(m, b+992, b+48, b+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_eq(aJ, float64(0)) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = l
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ba = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	Fn792(m, l0, b+16, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
F:
	u = a7
	l = base.F64_add(l, float64(1))
	p = aJ
	goto D
c:
	m.G0 = b + 1008
	return
G:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	cW = *(*float64)(unsafe.Add(a, uint32(b)+944))
	at = base.I32_trunc_sat_f64_u(cW)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(at)
	if base.F64_lt(q, e) == 0 {
		goto c
	}
	i = B + at
	c = q
H:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	D = base.I32_trunc_sat_f64_s(c)
I:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cG) <= uint32(D) {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(cH) <= uint32(D) {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(B+cI+D<<3)))
	if bz == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto p
	}
	j = base.I32_trunc_sat_f64_u(c)
J:
	if 2147483646 < uint32(j) {
		goto q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cJ) <= uint32(j) {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(cK) <= uint32(j) {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = *(*int64)(unsafe.Add(a, uint32(B+cL+j<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h
g:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b0
L:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	Fn1697(m, b+992, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
r:
	aL = base.F64_add(c, float64(1))
	if base.F64_lt(aL, e) != 0 {
		c = aL
		goto H
	}
	goto c
M:
	Fn1758(m, 42, 39400)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1758(m, 42, 39400)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1758(m, 42, 39368)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1758(m, 42, 5200)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aP
	goto y
a:
	return
z:
	if 11 < uint32(ai+-80) {
		goto N
	}
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(ch+base.I32_trunc_sat_f64_u(ay))))
	if aj != -1 {
		aq = aj
		goto O
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aS
	ak = b + 624
	E = float64(0)
	ci = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = *(*float64)(unsafe.Add(a, uint32(ak)))
	y = al + base.I32_trunc_sat_f64_u(cS)
	cj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(al+(cj-z)+-4)))
	if A < ci {
		g = E
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < am {
		N = am
		goto s
	}
	aT = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	n = base.I32_wrap_i64(aT)
	if 83 <= n {
		goto P
	}
	o = 1
h:
	K = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < K {
		goto Q
	}
	if A < z {
		g = E
		goto d
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(o)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto t
	}
	L = base.I32_trunc_sat_f64_s(F)
R:
	if L < 0 {
		g = E
		goto d
	}
	N = L
s:
	g = base.F64_convert_i32_u(N)
d:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ap = base.I32_trunc_sat_f64_s(g)
S:
	aq = ap
O:
	e = base.F64_convert_i32_s(aq)
	goto b
N:
	U = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	aU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	Fn789(m, b+992, b+672, b+656)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+992))
	W = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = az
	if base.I32_wrap_i64(W) == 1 {
		k = az
		goto T
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	Fn477(m, b+992, b+640)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+992))
	k = cT
T:
	Q = float64(0)
	if base.F64_gt(k, Q)|base.F64_lt(k, Q) != 1 {
		e = Q
		goto b
	}
	if base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		G = k
		goto U
	}
	aA = float64(0)
	aB = base.F64_trunc(k)
	if base.F64_eq(aB, aA) != 0 {
		e = aA
		goto b
	}
	G = aB
U:
	aC = float64(0)
	if base.F64_le(G, aC) != 0 {
		e = aC
		goto b
	}
	aD = float64(9.007199254740991e+15)
	if base.F64_gt(G, aD) != 0 {
		e = aD
		goto b
	}
	e = G
	goto b
P:
	if !(85 <= uint32(n)) {
		o = 2
		goto h
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto h
	}
	if n == 90 {
		goto V
	}
	an = 8
W:
	if n == 89 {
		goto X
	}
	ao = an
Y:
	o = ao
	goto h
V:
	an = 4
	goto W
X:
	ao = 2
	goto Y
t:
	ck = Fn1747(m, F)
	a = m.M
	L = ck
	goto R
Q:
	if K*o+z <= A {
		N = K
		goto s
	}
	g = E
	goto d
u:
	cl = Fn1747(m, g)
	a = m.M
	ap = cl
	goto S
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if as == 72 {
		goto G
	}
	if base.F64_lt(q, e) == 0 {
		goto c
	}
	r = q
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = r
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	Fn791(m, b+992, b+528, b+512)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_eq(cV, float64(0)) != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = r
	if base.B2i32(as|128 == 195) == 0 {
		goto ab
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	Fn584(m, b+864, b+496, b+480)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
ac:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = r
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	bu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	Fn1697(m, b+992, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
aa:
	aK = base.F64_add(r, float64(1))
	if base.F64_lt(aK, e) != 0 {
		r = aK
		goto Z
	}
	goto c
ad:
	if base.F64_eq(p, float64(0)) != 0 {
		goto M
	}
	q = l
	goto l
E:
	if base.B2i32(u == 0) != 0 {
		P = 1
		goto m
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	O = b + 544
	I = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if I != 1 {
		goto ae
	}
	aH = *(*float64)(unsafe.Add(a, uint32(O)))
	aI = float64(0)
	C = base.F64_gt(aH, aI) | base.F64_lt(aH, aI)
i:
	P = base.B2i32(C == 0)
	goto m
ae:
	R = *(*float64)(unsafe.Add(a, uint32(O)))
	if I&-129 == 67 {
		ct = 0
		cu = *(*int32)(unsafe.Add(a, _consts[0]))
		cv = *(*int32)(unsafe.Add(a, uint32(cu+base.I32_trunc_sat_f64_u(R))))
		C = base.B2i32(cv != ct)
		goto i
	}
	if I == 4 {
		C = base.F64_ne(R, float64(0))
		goto i
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto i
n:
	goto ad
ab:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bl
	Fn789(m, b+992, b+464, b+448)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bn
	goto ac
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto af
	}
	au = 2147483647
ag:
	if base.F64_ne(c, c) != 0 {
		goto ah
	}
	av = au
ai:
	D = av
	goto I
af:
	au = -2147483648
	goto ag
ah:
	av = 0
	goto ai
f:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ag
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	bG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	Fn791(m, b+992, b+208, b+192)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_eq(cX, float64(0)) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = c
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	Fn789(m, b+864, b+176, b+160)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = w
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	Fn1697(m, b+992, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto r
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aj
	}
	aw = 0
ak:
	j = aw
	goto J
aj:
	aw = -1
	goto ak
q:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bF
	Fn789(m, b+880, b+336, b+320)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto L
K:
	if h&4398046511104 != 0 {
		ax = b + 992
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
}
func Fn674(m *base.Module) int32 {
	b := m.M
	var aH, a, g, aI, h, i, j, e, d, aJ, aK, aL, c, f, k, l int32
	var n, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, o int32
	var p, q, r, s, t, a8, u, v, w, x, a9, ba, y, z, A, B int64
	var bb, bc, C, D, E, F, bd, be, G, H, I, J, bf, bg, K, L int64
	var N, O, bh, bi, P, Q, R, S, bj, bk, T, U, V, W, bl, bm int64
	var X, Y, Z, aa, bn, bo, ab, ac, ad, ae, bp, bq, af, ag, ah, ai int64
	var br, bs, aj, ak, al, am, bt, bu, an, ao, ap, aq, bv, bw, ar, as int64
	var at, au, bx, by, av, aw, ax, ay, bz, bA, az, aA, bB, bC, bD, bE int64
	var aB, aC, aD, aE, bF, bG, aF, aG, bH, bI, bJ, bK int64
	_ = a4
	aH = m.G0
	a = aH - 1456
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[67]))
	if g != 0 {
		o = g
		goto b
	}
	aI = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[4]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	if uint32(aJ) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5]))) = d + j
	aK = *(*int32)(unsafe.Add(b, _consts[7]))
	*(*uint8)(unsafe.Add(b, uint32(aK+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = aI + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474980380672
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[67])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(c)
	p = 4676238346094116864
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = p
	q = 4678862880349618176
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = t
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = q
	Fn646(m, a+1392, a+848, a+832, a+816, 10)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	u = 4676239445605744640
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = v
	w = 4678863979861245952
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = x
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ba
	Fn646(m, a+1392, a+800, a+784, a+768, 10)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	y = 4676241644629000192
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = z
	A = 4678870576931012608
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = B
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bc
	Fn646(m, a+1392, a+752, a+736, a+720, 10)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	C = 4676243843652255744
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = D
	E = 4678868377907757056
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = F
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = be
	Fn646(m, a+1392, a+704, a+688, a+672, 10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = 4676156982233661440
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = H
	I = 4678860681326362624
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = J
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bg
	Fn646(m, a+1392, a+656, a+640, a+624, 10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = 4676159181256916992
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = L
	N = 4678861780837990400
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = O
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bi
	Fn646(m, a+1392, a+608, a+592, a+576, 10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	P = 4676161380280172544
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = Q
	R = 4678859581814734848
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = S
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bk
	Fn646(m, a+1392, a+560, a+544, a+528, 10)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = 4676246042675511296
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = U
	V = 4678869477419384832
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = W
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bm
	Fn646(m, a+1392, a+512, a+496, a+480, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	X = 4676152584187150336
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = Y
	Z = 4678866178884501504
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aa
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bo
	Fn646(m, a+1392, a+464, a+448, a+432, 10)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ab = 4676248241698766848
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ac
	ad = 4678872775954268160
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ae
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bq
	Fn646(m, a+1392, a+416, a+400, a+384, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = 4676163579303428096
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ag
	ah = 4678858482303107072
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ai
	br = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bs
	Fn646(m, a+1392, a+368, a+352, a+336, 10)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aj = 4676249341210394624
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ak
	al = 4678865079372873728
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = am
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	Fn646(m, a+1392, a+320, a+304, a+288, 10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	an = 4676251540233650176
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ao
	ap = 4678867278396129280
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bw
	Fn646(m, a+1392, a+272, a+256, a+240, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ar = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = as
	at = 4678871676442640384
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = au
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = by
	Fn646(m, a+1392, a+224, a+208, a+192, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	av = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aw
	ax = 4678873875465895936
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ay
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	Fn646(m, a+1392, a+176, a+160, a+144, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	az = 4678856283279851520
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bC
	bD = *(*int64)(unsafe.Add(b, _consts[69]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bD
	bE = *(*int64)(unsafe.Add(b, _consts[70]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bE
	Fn646(m, a+1392, a+128, a+112, a+96, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aB = 4676253739256905728
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aC
	aD = 4678857382791479296
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bG
	Fn646(m, a+1392, a+80, a+64, a+48, 10)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = 4625196817309499392
	a3 = *(*int32)(unsafe.Add(b, _consts[71]))
	if a3 != 0 {
		goto g
	}
	a4 = Fn673(m)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
g:
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aF
	aG = 4678111913907847168
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bK
	*(*int64)(unsafe.Add(b, uint32(a))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aF
	Fn646(m, a+1392, a+32, a+16, a, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[67]))
	o = a7
b:
	m.G0 = a + 1456
	return o
c:
	aL = Fn1760(m, j, i)
	b = m.M
	c = aL
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn689(m *base.Module) int32 {
	b := m.M
	var aN, a, r, aO, s, t, u, p, d, aP, aQ, aR, c, q, v, w int32
	var x, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, y int32
	var z, A, B, C, D, e, be, E, F, G, H, bf, bg, I, J, K int64
	var L, f, bh, bi, N, O, P, Q, g, bj, bk, R, S, T, U, h int64
	var bl, bm, V, W, X, Y, i, bn, bo, Z, aa, ab, ac, j, bp, bq int64
	var ad, ae, af, ag, k, br, bs, ah, ai, aj, ak, l, bt, bu, al, am int64
	var an, ao, n, bv, bw, ap, aq, ar, as, o, bx, by, at, au, av, aw int64
	var bz, bA, ax, ay, az, aA, bB, bC, aB, aC, aD, aE, bD, bE, aF, aG int64
	var bF, bG, bH, bI, aH, aI, bJ, bK, bL, bM, aJ, aK, bN, bO, bP, bQ int64
	var aL, bR, bS, bT, bU, bV int64
	var aM float64
	aN = m.G0
	a = aN - 1744
	m.G0 = a
	r = *(*int32)(unsafe.Add(b, _consts[72]))
	if r != 0 {
		y = r
		goto b
	}
	aO = *(*int32)(unsafe.Add(b, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[73])))
	t = 7
	u = int32(*(*uint16)(unsafe.Add(b, uint32(s<<1)+uint32(_consts[4]))))
	p = s * 12
	d = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[5])))
	aP = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[6])))
	if uint32(aP) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[5]))) = d + u
	aQ = *(*int32)(unsafe.Add(b, _consts[7]))
	*(*uint8)(unsafe.Add(b, uint32(aQ+int32(uint32(d)>>4)))) = uint8(t)
	c = d
d:
	q = aO + c
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 281474978283520
	v = c + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto e
	}
	x = w
f:
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(b, _consts[72])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(c)
	z = 4674750706861735936
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = z
	A = 4678836492070551552
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = A
	B = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = D
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = D
	be = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
	Fn649(m, a+1664, a+1008, a+992, a+976, a+960, 3)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = 4676081115931344896
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = F
	G = 4678834293047296000
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = H
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bg
	Fn646(m, a+1664, a+944, a+928, a+912, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	I = 4674752905884991488
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = J
	K = 4678829895000784896
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = L
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bi
	Fn649(m, a+1664, a+896, a+880, a+864, a+848, 3)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	N = 4675852417512767488
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = O
	P = 4678830994512412672
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = Q
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = g
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bk
	Fn649(m, a+1664, a+832, a+816, a+800, a+784, 3)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = 4675854616536023040
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = S
	T = 4678833193535668224
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = U
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = h
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bm
	Fn649(m, a+1664, a+768, a+752, a+736, a+720, 3)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	V = 4675856815559278592
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = W
	X = 4678835392558923776
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = Y
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bo
	Fn649(m, a+1664, a+704, a+688, a+672, a+656, 3)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = 4675859014582534144
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aa
	ab = 4678827695977529344
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ac
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bq
	Fn649(m, a+1664, a+640, a+624, a+608, a+592, 3)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ad = 4675861213605789696
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ae
	af = 4678840890117062656
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ag
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = k
	br = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bs
	Fn649(m, a+1664, a+576, a+560, a+544, a+528, 3)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ah = 4675865611652300800
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ai
	aj = 4678837591582179328
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ak
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bu
	Fn649(m, a+1664, a+512, a+496, a+480, a+464, 3)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	al = 4675850218489511936
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = am
	an = 4678832094024040448
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ao
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bw
	Fn649(m, a+1664, a+448, a+432, a+416, a+400, 3)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ap = 4675863412629045248
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aq
	ar = 4678841989628690432
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = as
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = by
	Fn649(m, a+1664, a+384, a+368, a+352, a+336, 3)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	at = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = au
	av = 4678839790605434880
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aw
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bA
	Fn646(m, a+1664, a+320, a+304, a+288, 10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ax = 4674204249582731264
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ay
	az = 4678828795489157120
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bC
	Fn646(m, a+1664, a+272, a+256, a+240, 10)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aB = 4676084414466228224
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aC
	aD = 4678838691093807104
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aE
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bE
	Fn646(m, a+1664, a+224, a+208, a+192, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aF = 4678824397442646016
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aG
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bG
	bH = *(*int64)(unsafe.Add(b, _consts[74]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bH
	bI = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bI
	Fn646(m, a+1664, a+176, a+160, a+144, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aH = 4678825496954273792
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bK
	bL = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bL
	bM = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bM
	Fn646(m, a+1664, a+128, a+112, a+96, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aJ = 4678826596465901568
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aK
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bO
	bP = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bP
	bQ = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bQ
	Fn646(m, a+1664, a+80, a+64, a+48, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4625196817309499392
	a9 = *(*int32)(unsafe.Add(b, _consts[80]))
	if a9 != 0 {
		aM = float64(57312)
		goto g
	}
	ba = Fn891(m)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aM = base.F64_convert_i32_u(ba)
g:
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = aM
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aL
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aL
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a))) = bV
	Fn646(m, a+1664, a+32, a+16, a, 10)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[72]))
	y = bd
b:
	m.G0 = a + 1744
	return y
c:
	aR = Fn1760(m, u, t)
	b = m.M
	c = aR
	goto d
e:
	x = v
	goto f
a:
	return 0
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, a5, n, v, U, f, V, a6, a7, W, X, a8, a9, w, Y int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, x int64
	var bp, bq, y, br, bs, bt, bu, Z, aa, bv, bw, ab, ac, z, bx, by int64
	var bz, bA, A, bB, ad, bC, bD, ae, bE, bF, B, bG, bH, af, ag, bI int64
	var bJ, bK, ah, ai, bL, bM, aj, ak, bN, bO, bP, al, am, bQ, bR, an int64
	var ao, bS, bT, ap, aq, bU, bV, ar, as, bW, bX, at, bY, bZ, C int64
	var b0, b, p, h, b1, b2, b3, au, b4, b5, b6, av, b7, b8, b9, D int32
	var ca, cb, cc, q, cd, ce, cf, cg, ch, aw, ax, ay, E, ci, cj, ck int32
	var r, cl, F, az, cm, G, cn, co, cp, s, cq, cr, cs, ct, cu, aA int32
	var aB, aC, cv, cw, cx, cy, aD, aE, aF, cz, aG, aH, aI, cA, H, aJ int32
	var aK, aL, aM, cB, aN, aO, aP, I, cC, cD, cE, t, J, cF, cG, cH int32
	var cI, cJ, u, K, aQ, L, N, aR, aS, O, P, i, Q, aT, aU, R float64
	var c, cK, cL, aV, aW, aX, aY, S, cM, o, aZ, cN, cO, j, k, cP float64
	var l, a0, a1, a2, a3, T, a4, g float64
	d = 0
	b0 = m.G0
	b = b0 - 848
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
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = p + base.I32_trunc_sat_f64_u(cI)
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(b1) < 2 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(b2) < 2 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(p+b3)+8))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto y
	}
	K = base.F64_reinterpret_i64(e)
	v = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = K
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b4 == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b5 != 0 {
		goto A
	}
z:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = U
d:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	W = 4675510469396529152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Fn723(m, b+832, b+560, b+544)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	w = *(*int64)(unsafe.Add(a, uint32(b)+840))
	Y = w & 4294967295
	if Y != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto m
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn808(m, b+832, b+32, b+16, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	g = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 848
	return
B:
	Fn1758(m, 42, 48528)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1758(m, 42, 48440)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1758(m, 42, 48256)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	Fn809(m, b+720, b+432, b+416)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	aa = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	Fn807(m, b+832, b+400, b+384, 378559351)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ab = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	z = *(*int64)(unsafe.Add(a, uint32(b)+840))
	P = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn616(m, b+816, b+368, b+352)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	ay = base.I32_trunc_sat_f64_s(i)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = z
	if 1 < uint64(z+-1) {
		goto E
	}
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto f
	}
	c = Q
p:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if cl != 0 {
		goto q
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(cK) != 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if F&-129 == 67 {
		goto e
	}
	if F < 6 {
		goto e
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cL) == 0) != 0 {
		goto e
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ad
	az = base.I32_wrap_i64(ad)
	if az == 7 {
		goto r
	}
	if az != 33 {
		goto F
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	Fn501(m, b+832, b+80)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(ae+-1) {
		goto G
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aW = float64(0)
	o = base.F64_convert_i32_u(base.F64_gt(aV, aW) | base.F64_lt(aV, aW) ^ 1)
g:
	aZ = float64(0)
	if base.F64_gt(o, aZ)|base.F64_lt(o, aZ) == 1 {
		goto e
	}
H:
	if base.F64_ne(c, float64(0)) != 0 {
		goto I
	}
	g = float64(1)
	goto b
c:
	Fn1758(m, 42, 7248)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if e&4398046511104 == 0 {
		goto J
	}
	au = b + 832
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	u = cJ
	n = a5
K:
	if n == 0 {
		goto c
	}
	if n != 7 {
		K = u
		v = n
		goto l
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto c
	}
	K = u
	v = n
	goto l
J:
	u = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	n = int64(uint64(e)>>43) & 255
	goto K
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+b6)))
	if f == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = V
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		av = b + 832
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
a:
	return
m:
	if Y != 6 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	Fn1696(m, b+832, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+832))
	x = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = L
	if 1 < uint64(x+-1) {
		goto M
	}
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		g = N
		goto b
	}
	goto n
L:
	Fn1758(m, 42, 48184)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if x == 0 {
		g = float64(0)
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	D = b + 448
	y = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if y != 1 {
		goto N
	}
	aR = *(*float64)(unsafe.Add(a, uint32(D)))
	aS = float64(0)
	q = base.F64_gt(aR, aS) | base.F64_lt(aR, aS)
h:
	if q != 0 {
		goto n
	}
	g = float64(0)
	goto b
N:
	O = *(*float64)(unsafe.Add(a, uint32(D)))
	if y&-129 == 67 {
		ca = 0
		cb = *(*int32)(unsafe.Add(a, _consts[0]))
		cc = *(*int32)(unsafe.Add(a, uint32(cb+base.I32_trunc_sat_f64_u(O))))
		q = base.B2i32(cc != ca)
		goto h
	}
	if y == 4 {
		q = base.F64_ne(O, float64(0))
		goto h
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto h
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto O
	}
	aw = 2147483647
P:
	if base.F64_ne(i, i) != 0 {
		goto Q
	}
	ax = aw
R:
	ay = ax
	goto D
O:
	aw = -2147483648
	goto P
Q:
	ax = 0
	goto R
f:
	c = base.F64_convert_i32_u(ay & 1)
	goto p
E:
	if z == 0 {
		goto f
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	E = b + 336
	A = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if A != 1 {
		goto S
	}
	aT = *(*float64)(unsafe.Add(a, uint32(E)))
	aU = float64(0)
	r = base.F64_gt(aT, aU) | base.F64_lt(aT, aU)
i:
	if r != 0 {
		c = float64(0)
		goto p
	}
	goto f
S:
	R = *(*float64)(unsafe.Add(a, uint32(E)))
	if A&-129 == 67 {
		ci = 0
		cj = *(*int32)(unsafe.Add(a, _consts[0]))
		ck = *(*int32)(unsafe.Add(a, uint32(cj+base.I32_trunc_sat_f64_u(R))))
		r = base.B2i32(ck != ci)
		goto i
	}
	if A == 4 {
		r = base.F64_ne(R, float64(0))
		goto i
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto i
q:
	af = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	bI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	Fn807(m, b+832, b+320, b+304, 378559351)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aC = base.I32_trunc_sat_f64_s(c)
T:
	if bK != 2 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(cN) != 1 {
		goto t
	}
	if aC&1 != 0 {
		goto C
	}
t:
	ah = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn807(m, b+832, b+288, b+272, 378559351)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aj = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	cO = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn807(m, b+736, b+256, b+240, 1217607948)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	am = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	Fn807(m, b+704, b+224, b+208, 1217607948)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	an = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	Fn616(m, b+832, b+192, b+176)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aF = base.I32_trunc_sat_f64_s(j)
U:
	ap = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aq
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn616(m, b+800, b+160, b+144)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aI = base.I32_trunc_sat_f64_s(k)
V:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if cA != 2 {
		aM = 0
		goto W
	}
	H = 0
	if base.I32_trunc_sat_f64_u(cO) != 0 {
		goto X
	}
	aJ = (aI | aF) & 1
Y:
	if bP != 2 {
		goto Z
	}
	aK = aJ
aa:
	cP = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(cP) != 1 {
		goto ab
	}
	aL = aK
ac:
	aM = aL
W:
	ar = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn616(m, b+832, b+128, b+112)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aP = base.I32_trunc_sat_f64_s(l)
ad:
	at = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(at+-1) {
		goto ae
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	a1 = float64(0)
	J = base.F64_gt(a0, a1) | base.F64_lt(a0, a1) ^ 1
x:
	a4 = float64(1)
	if J == 0 {
		g = a4
		goto b
	}
	if aM&aP != 0 {
		goto B
	}
	g = a4
	goto b
r:
	cM = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(cM))+4)))
	o = base.F64_convert_i32_u(cs & 1)
	goto g
F:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn797(m, b+816, b+48)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if cr != 7 {
		goto H
	}
	goto r
G:
	if base.B2i32(ae == 0) != 0 {
		o = base.F64_convert_i32_u(int32(1))
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	G = b + 64
	B = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if B != 1 {
		goto af
	}
	aX = *(*float64)(unsafe.Add(a, uint32(G)))
	aY = float64(0)
	s = base.F64_gt(aX, aY) | base.F64_lt(aX, aY)
j:
	o = base.F64_convert_i32_u(base.B2i32(s == 0))
	goto g
af:
	S = *(*float64)(unsafe.Add(a, uint32(G)))
	if B&-129 == 67 {
		cn = 0
		co = *(*int32)(unsafe.Add(a, _consts[0]))
		cp = *(*int32)(unsafe.Add(a, uint32(co+base.I32_trunc_sat_f64_u(S))))
		s = base.B2i32(cp != cn)
		goto j
	}
	if B == 4 {
		s = base.F64_ne(S, float64(0))
		goto j
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(S) != 0)
	goto j
I:
	Fn1758(m, 42, 48336)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ag
	}
	aA = 2147483647
ah:
	if base.F64_ne(c, c) != 0 {
		goto ai
	}
	aB = aA
aj:
	aC = aB
	goto T
ag:
	aA = -2147483648
	goto ah
ai:
	aB = 0
	goto aj
u:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ak
	}
	aD = 2147483647
al:
	if base.F64_ne(j, j) != 0 {
		goto am
	}
	aE = aD
an:
	aF = aE
	goto U
ak:
	aD = -2147483648
	goto al
am:
	aE = 0
	goto an
v:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ao
	}
	aG = 2147483647
ap:
	if base.F64_ne(k, k) != 0 {
		goto aq
	}
	aH = aG
ar:
	aI = aH
	goto V
ao:
	aG = -2147483648
	goto ap
aq:
	aH = 0
	goto ar
X:
	aJ = H
	goto Y
Z:
	aK = H
	goto aa
ab:
	aL = H
	goto ac
w:
	if base.F64_lt(l, float64(0)) != 0 {
		goto as
	}
	aN = 2147483647
at:
	if base.F64_ne(l, l) != 0 {
		goto au
	}
	aO = aN
av:
	aP = aO
	goto ad
as:
	aN = -2147483648
	goto at
au:
	aO = 0
	goto av
ae:
	if base.B2i32(at == 0) != 0 {
		J = 1
		goto x
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	I = b + 96
	C = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if C != 1 {
		goto aw
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(I)))
	a3 = float64(0)
	t = base.F64_gt(a2, a3) | base.F64_lt(a2, a3)
k:
	J = base.B2i32(t == 0)
	goto x
aw:
	T = *(*float64)(unsafe.Add(a, uint32(I)))
	if C&-129 == 67 {
		cC = 0
		cD = *(*int32)(unsafe.Add(a, _consts[0]))
		cE = *(*int32)(unsafe.Add(a, uint32(cD+base.I32_trunc_sat_f64_u(T))))
		t = base.B2i32(cE != cC)
		goto k
	}
	if C == 4 {
		t = base.F64_ne(T, float64(0))
		goto k
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(T) != 0)
	goto k
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, N, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, O, p, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, q, P, bT, bU, bV int64
	var bW, bX, bY, bZ, Q, R, b0, b1, S, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, T, U, ce, cf int64
	var cg, b, E, V, ch, W, ci, X, cj, ck, r, s, Y, cl, t, u int32
	var j, Z, aa, k, F, ab, ac, G, ad, ae, af, H, cm, cn, co, v int32
	var ag, cp, w, x, l, ah, ai, n, I, aj, ak, J, al, am, an, y int32
	var cq, cr, cs, ao, ap, o, ct, cu, cv, cw, cx, cy, cz, aq, ar, K int32
	var z, cA, cB, cC, cD, A, cE, as, B, at, cF, cG, cH, cI int32
	var cJ, L, cK, C, h, c, cL, D, i, d, cM, e, au, cN float64
	f = 0
	cg = m.G0
	b = cg - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E&-129 == 67 {
		goto b
	}
	if E < 6 {
		goto b
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = 0
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cJ) != V) == V {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	Fn832(m, b+864, b+720, b+704)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if g == 1 {
		goto e
	}
	if base.I32_wrap_i64(g) != 6 {
		goto s
	}
	W = base.I32_trunc_sat_f64_u(L)
	if W != 62520 {
		X = W
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn876(m, l0, b+96, b+80, b+64)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
f:
	m.G0 = b + 880
	return
b:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM&4294967167 == 67 {
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN&4294967167 != 67 {
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aT
t:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(cK)
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y != -1 {
		H = Y
		goto k
	}
	C = float64(0)
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(r+(cl-t)+-4)))
	if u < 0 {
		c = C
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto w
	}
	k = 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < F {
		goto x
	}
	if u < t {
		c = C
		goto c
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(h)
y:
	if G < 0 {
		c = C
		goto c
	}
	ad = G
z:
	c = base.F64_convert_i32_u(ad)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	H = base.I32_trunc_sat_f64_s(c)
k:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU&4294967167 != 67 {
		goto A
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
B:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn == 6 {
		goto C
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a1&4294967167 != 67 {
		goto D
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a7
C:
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = r + base.I32_trunc_sat_f64_u(cL)
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag != -1 {
		y = ag
		goto n
	}
	D = float64(0)
	cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(r+(cp-w)+-4)))
	if x < 0 {
		d = D
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= l {
		goto F
	}
	n = 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < I {
		goto G
	}
	if x < w {
		d = D
		goto d
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(n)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_s(i)
H:
	if J < 0 {
		d = D
		goto d
	}
	al = J
I:
	d = base.F64_convert_i32_u(al)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(d)
n:
	if y != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	e = float64(0)
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(e)
L:
	if o != -1 {
		goto M
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto f
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1166(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
j:
	if g != 7 {
		goto e
	}
	if X == 0 {
		goto b
	}
	goto e
s:
	if g == 0 {
		goto b
	}
	X = base.I32_trunc_sat_f64_u(L)
	goto j
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	Fn694(m, b+864, b+688)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto v
w:
	if !(85 <= uint32(j)) {
		k = 2
		goto g
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto g
	}
	if j == 90 {
		goto N
	}
	Z = 8
O:
	if j == 89 {
		goto P
	}
	aa = Z
Q:
	k = aa
	goto g
N:
	Z = 4
	goto O
P:
	aa = 2
	goto Q
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto R
	}
	ab = 2147483647
S:
	if base.F64_ne(h, h) != 0 {
		goto T
	}
	ac = ab
U:
	G = ac
	goto y
x:
	if F*k+t <= u {
		ad = F
		goto z
	}
	c = C
	goto c
R:
	ab = -2147483648
	goto S
T:
	ac = 0
	goto U
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto V
	}
	ae = 2147483647
W:
	if base.F64_ne(c, c) != 0 {
		goto X
	}
	af = ae
Y:
	H = af
	goto k
V:
	ae = -2147483648
	goto W
X:
	af = 0
	goto Y
A:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	Fn694(m, b+864, b+672)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto B
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	Fn694(m, b+864, b+656)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto E
F:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto Z
	}
	ah = 8
aa:
	if l == 89 {
		goto ab
	}
	ai = ah
ac:
	n = ai
	goto h
Z:
	ah = 4
	goto aa
ab:
	ai = 2
	goto ac
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ad
	}
	aj = 2147483647
ae:
	if base.F64_ne(i, i) != 0 {
		goto af
	}
	ak = aj
ag:
	J = ak
	goto H
G:
	if I*n+w <= x {
		al = I
		goto I
	}
	d = D
	goto d
ad:
	aj = -2147483648
	goto ae
af:
	ak = 0
	goto ag
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ah
	}
	am = 2147483647
ai:
	if base.F64_ne(d, d) != 0 {
		goto aj
	}
	an = am
ak:
	y = an
	goto n
ah:
	am = -2147483648
	goto ai
aj:
	an = 0
	goto ak
J:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cq != 195 {
		goto al
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	Fn597(m, b+848, b+592, b+576, b+560)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
am:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	cM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = cM
	goto K
al:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	Fn628(m, b+848, b+640, b+624, b+608)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto am
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto an
	}
	ao = 2147483647
ao:
	if base.F64_ne(e, e) != 0 {
		goto ap
	}
	ap = ao
aq:
	o = ap
	goto L
an:
	ao = -2147483648
	goto ao
ap:
	ap = 0
	goto aq
M:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	au = base.F64_convert_i32_s(o)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = au
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ct != 195 {
		goto ar
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	Fn1001(m, b+832, b+496, b+480, b+464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
as:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = au
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	if cw != 6 {
		goto at
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn1696(m, b+864, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bK&4294967167 != 67 {
		goto au
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn739(m, b+784, b+256, b+240)
	a = m.M
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(o + y)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(H)
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cG != 195 {
		goto av
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn1001(m, b+832, b+176, b+160, b+144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
r:
	T = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn739(m, l0, b+128, b+112)
	a = m.M
	goto f
ar:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn634(m, b+832, b+544, b+528, b+512)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto as
at:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn619(m, b+848, b+448, 36)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ne(cN, float64(0)) != 0 {
		goto aw
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	goto i
au:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	Fn694(m, b+736, b+272)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto i
aw:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[4]))))
	K = aq * 12
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	if uint32(cA) <= uint32(z) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))) = z + ar
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = 72
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(z)>>4)))) = uint8(cC)
	A = z
ay:
	cE = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	B = as + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	at = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, as+at, int32(0), int32(32))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(A)
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	Fn766(m, b+736, b+432, b+416, o, b+400, b+384, b+368)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto i
ax:
	cD = Fn1760(m, ar, 72)
	a = m.M
	A = cD
	goto ay
av:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	Fn634(m, b+832, b+224, b+208, b+192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eW = *(*int32)(unsafe.Add(a, _consts[81]))
	if eW == eV {
		goto O
	}
	eX = *(*int32)(unsafe.Add(a, _consts[82]))
	aT = eX
P:
	fk = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*int32)(unsafe.Add(a, _consts[83]))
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
	fl = *(*int32)(unsafe.Add(a, _consts[81]))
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
	fp = Fn1850(m, b+144, b+128)
	a = m.M
	if fp != 0 {
		d = ah
		goto a
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[82]))
	fs = *(*int32)(unsafe.Add(a, _consts[83]))
	ft = *(*int32)(unsafe.Add(a, _consts[81]))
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
	fu = *(*int32)(unsafe.Add(a, _consts[84]))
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
	*(*int32)(unsafe.Add(a, _consts[84])) = 4
	*(*int32)(unsafe.Add(a, _consts[85])) = 1024
	eZ = m.G0
	n = eZ - 32
	m.G0 = n
	K = 24576
p:
	e0 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e0 != 0 {
		goto T
	}
	Fn1762(m)
	a = m.M
	goto p
U:
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = 4096
	*(*int32)(unsafe.Add(a, _consts[81])) = aQ
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[4]))))
	aR = b1 * 12
	p = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5])))
	fe = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	if uint32(fe) <= uint32(p) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5]))) = p + ag
	ff = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int32)(unsafe.Add(a, _consts[82])) = aS
	aT = aS
	goto P
X:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = fa
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	h3 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(h3) >> 20)
	fb = *(*int32)(unsafe.Add(a, _consts[61]))
	fc = Fn1732(m, fb, 33561946, n)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = n + 32
	goto U
Y:
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5]))) = o + af
	e5 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	hZ = *(*int64)(unsafe.Add(a, _consts[62]))
	h0 = *(*int64)(unsafe.Add(a, _consts[63]))
	dI = hZ + h0
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	h1 = *(*int64)(unsafe.Add(a, _consts[65]))
	if h1 < 51 {
		bH = bF
		goto Z
	}
	h2 = *(*int64)(unsafe.Add(a, _consts[66]))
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
	dN = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, dI)
	a = m.M
ak:
	if uint32(K) < 8193 {
		goto al
	}
	e2 = Fn1782(m, K, eY)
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
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[58]))))
	e3 = Fn1780(m, aO)
	a = m.M
	if e3 == 0 {
		goto X
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[4]))))
	aP = aO * 12
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	if uint32(e4) <= uint32(o) {
		K = af
		goto p
	}
	goto Y
q:
	aS = b2
	goto W
V:
	fj = Fn1760(m, ag, fd)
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
	fw = *(*int32)(unsafe.Add(a, _consts[81]))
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
	c6 = *(*int32)(unsafe.Add(a, _consts[84]))
	c7 = *(*int32)(unsafe.Add(a, _consts[85]))
	if c7 <= c6 {
		goto ap
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[81]))
	db = f0
	f = c6
aq:
	dc = f + 1
	if dc < f {
		goto ar
	}
	dd = dc
as:
	*(*int32)(unsafe.Add(a, _consts[84])) = dd
	de = c + db
	g = de + f*24
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(e)
	gE = *(*int32)(unsafe.Add(a, _consts[82]))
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
	gF = Fn609(m, b)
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
	gM = *(*int32)(unsafe.Add(a, _consts[20]))
	if gM != 0 {
		goto ax
	}
	Fn1762(m)
	a = m.M
	goto v
r:
	if e != 2 {
		goto b
	}
	if J == 0 {
		goto b
	}
	cp = 16
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = aV + cp
	if aV < 4 {
		aW = cp
		aX = 374761393
		goto ay
	}
	aj = 20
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
	cR = *(*int32)(unsafe.Add(a, _consts[81]))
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
	fz = Fn942(m, cl, ai, l2)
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
	if cA == 16 {
		R = O
		goto e
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cA)
	dT = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dS
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h6
	fE = Fn1850(m, b+64, b+48)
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
	if cQ == 16 {
		R = a6
		goto e
	}
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cQ)
	dX = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h9
	fQ = Fn1850(m, b+96, b+80)
	a = m.M
	if fQ != 0 {
		R = a6
		goto e
	}
aZ:
	cO = Q + 1
	goto aW
z:
	fH = Fn1747(m, aa)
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
	if c0 == 16 {
		goto b
	}
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(cZ+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(c0)
	d0 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dZ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ia
	fW = Fn1850(m, b+32, b+16)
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
	cW = Fn942(m, cT, ap, N)
	a = m.M
	if cW == 0 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, _consts[81]))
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
	c5 = *(*int32)(unsafe.Add(a, _consts[87]))
	if 2047 < c5 {
		d = fY
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = c5 + 1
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
	f2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if f2 != 0 {
		goto a2
	}
	Fn1762(m)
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
	gz = *(*int32)(unsafe.Add(a, _consts[85]))
	da = gz * 24
	if da == gy {
		goto a5
	}
	gA = *(*int32)(unsafe.Add(a, _consts[81]))
	base.MemoryCopy(m, c+at, c+gA, da)
a5:
	gB = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = at
	gC = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = gC << 1
	gD = *(*int32)(unsafe.Add(a, _consts[84]))
	db = at
	f = gD
	goto aq
a1:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>3))+uint32(_consts[58]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1)+uint32(_consts[4]))))
	be = c8 * 12
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	gf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	if uint32(gf) <= uint32(v) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5]))) = v + ar
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gc = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = gc
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	ig = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(ig) >> 20)
	gd = *(*int32)(unsafe.Add(a, _consts[61]))
	ge = Fn1732(m, gd, 33561946, t)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = t + 32
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5]))) = u + aq
	f7 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ib = *(*int64)(unsafe.Add(a, _consts[62]))
	ic = *(*int64)(unsafe.Add(a, _consts[63]))
	d2 = ib + ic
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	id = *(*int64)(unsafe.Add(a, _consts[65]))
	if id < 51 {
		bK = bI
		goto ba
	}
	ie = *(*int64)(unsafe.Add(a, _consts[66]))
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
	d7 = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, d2)
	a = m.M
bl:
	if uint32(S) < 8193 {
		goto bm
	}
	f4 = Fn1782(m, S, 0)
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
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[58]))))
	f5 = Fn1780(m, bb)
	a = m.M
	if f5 == 0 {
		goto a8
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[4]))))
	bc = bb * 12
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[6])))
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
	gk = *(*int32)(unsafe.Add(a, _consts[20]))
	if gk != 0 {
		goto bn
	}
	Fn1762(m)
	a = m.M
	goto D
bo:
	U = bh
	goto f
bp:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gv
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	il = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(il) >> 20)
	gw = *(*int32)(unsafe.Add(a, _consts[61]))
	gx = Fn1732(m, gw, 33561946, w)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = w + 32
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5]))) = x + as
	gq = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ih = *(*int64)(unsafe.Add(a, _consts[62]))
	ii = *(*int64)(unsafe.Add(a, _consts[63]))
	eb = ih + ii
	bL = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	ij = *(*int64)(unsafe.Add(a, _consts[65]))
	if ij < 51 {
		bN = bL
		goto br
	}
	ik = *(*int64)(unsafe.Add(a, _consts[66]))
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
	eg = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, eb)
	a = m.M
bC:
	if uint32(T) < 8193 {
		goto bD
	}
	gm = Fn1782(m, T, 0)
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[58]))))
	gn = Fn1780(m, bf)
	a = m.M
	if gn == 0 {
		goto bp
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[4]))))
	bg = bf * 12
	x = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	gp = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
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
	hi = *(*int32)(unsafe.Add(a, _consts[84]))
	bu = *(*int32)(unsafe.Add(a, _consts[83]))
	if hi<<1 <= bu {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = bu << 1
	bv = bu << 2
	if uint32(bv) < 8193 {
		goto bE
	}
	hj = m.G0
	D = hj - 32
	m.G0 = D
	X = bv
E:
	hk = *(*int32)(unsafe.Add(a, _consts[20]))
	if hk != 0 {
		goto bF
	}
	Fn1762(m)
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
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dj+15)>>3))+uint32(_consts[58]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dm<<1)+uint32(_consts[4]))))
	bo = dm * 12
	A = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	if uint32(gZ) <= uint32(A) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5]))) = A + aw
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gW = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = gW
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	is = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(is) >> 20)
	gX = *(*int32)(unsafe.Add(a, _consts[61]))
	gY = Fn1732(m, gX, 33561946, y)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = y + 32
	goto bJ
bN:
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5]))) = z + au
	gR = *(*int32)(unsafe.Add(a, _consts[7]))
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
	io = *(*int64)(unsafe.Add(a, _consts[62]))
	ip = *(*int64)(unsafe.Add(a, _consts[63]))
	ek = io + ip
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	iq = *(*int64)(unsafe.Add(a, _consts[65]))
	if iq < 51 {
		bQ = bO
		goto bO
	}
	ir = *(*int64)(unsafe.Add(a, _consts[66]))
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
	ep = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, ek)
	a = m.M
bZ:
	if uint32(V) < 8193 {
		goto b0
	}
	gO = Fn1782(m, V, 0)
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
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[58]))))
	gP = Fn1780(m, bm)
	a = m.M
	if gP == 0 {
		goto bM
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[4]))))
	bn = bm * 12
	z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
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
	g4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if g4 != 0 {
		goto b1
	}
	Fn1762(m)
	a = m.M
	goto H
b2:
	ay = br
	goto G
b3:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = he
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	ix = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(ix) >> 20)
	hf = *(*int32)(unsafe.Add(a, _consts[61]))
	hg = Fn1732(m, hf, 33561946, B)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = B + 32
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[5]))) = C + ax
	g9 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	it = *(*int64)(unsafe.Add(a, _consts[62]))
	iu = *(*int64)(unsafe.Add(a, _consts[63]))
	et = it + iu
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	iv = *(*int64)(unsafe.Add(a, _consts[65]))
	if iv < 51 {
		bT = bR
		goto b5
	}
	iw = *(*int64)(unsafe.Add(a, _consts[66]))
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
	ey = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, et)
	a = m.M
cg:
	if uint32(W) < 8193 {
		goto ch
	}
	g6 = Fn1782(m, W, 0)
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
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[58]))))
	g7 = Fn1780(m, bp)
	a = m.M
	if g7 == 0 {
		goto b3
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[4]))))
	bq = bp * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[5])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[6])))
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
	*(*int32)(unsafe.Add(a, _consts[82])) = Z
	dt = *(*int32)(unsafe.Add(a, _consts[84]))
	if dt < 5 {
		d = f
		goto a
	}
	du = c + Z
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[83]))
	dv = hR + -1
	hS = *(*int32)(unsafe.Add(a, _consts[81]))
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
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bv+7)>>3))+uint32(_consts[58]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[4]))))
	bz = ds * 12
	F = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5])))
	hx = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[6])))
	if uint32(hx) <= uint32(F) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5]))) = F + aD
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[7]))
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
	hu = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hu
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	iC = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(iC) >> 20)
	hv = *(*int32)(unsafe.Add(a, _consts[61]))
	hw = Fn1732(m, hv, 33561946, D)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = D + 32
	goto cm
co:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[5]))) = E + aC
	hp = *(*int32)(unsafe.Add(a, _consts[7]))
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
	iy = *(*int64)(unsafe.Add(a, _consts[62]))
	iz = *(*int64)(unsafe.Add(a, _consts[63]))
	eC = iy + iz
	bU = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	iA = *(*int64)(unsafe.Add(a, _consts[65]))
	if iA < 51 {
		bW = bU
		goto cp
	}
	iB = *(*int64)(unsafe.Add(a, _consts[66]))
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
	eH = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, eC)
	a = m.M
cA:
	if uint32(X) < 8193 {
		goto cB
	}
	hm = Fn1782(m, X, 0)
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
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[58]))))
	hn = Fn1780(m, bw)
	a = m.M
	if hn == 0 {
		goto cn
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[4]))))
	bx = bw * 12
	E = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[5])))
	ho = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6])))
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
	hC = *(*int32)(unsafe.Add(a, _consts[20]))
	if hC != 0 {
		goto cC
	}
	Fn1762(m)
	a = m.M
	goto I
cD:
	Z = bC
	goto g
cE:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = hM
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	iH = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(iH) >> 20)
	hN = *(*int32)(unsafe.Add(a, _consts[61]))
	hO = Fn1732(m, hN, 33561946, G)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = G + 32
	goto cD
J:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5]))) = H + aE
	hH = *(*int32)(unsafe.Add(a, _consts[7]))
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
	iD = *(*int64)(unsafe.Add(a, _consts[62]))
	iE = *(*int64)(unsafe.Add(a, _consts[63]))
	eL = iD + iE
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	iF = *(*int64)(unsafe.Add(a, _consts[65]))
	if iF < 51 {
		bZ = bX
		goto cF
	}
	iG = *(*int64)(unsafe.Add(a, _consts[66]))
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
	eQ = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, eL)
	a = m.M
cQ:
	if uint32(Y) < 8193 {
		goto cR
	}
	hE = Fn1782(m, Y, 0)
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[58]))))
	hF = Fn1780(m, bA)
	a = m.M
	if hF == 0 {
		goto cE
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[4]))))
	bB = bA * 12
	H = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	hG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[6])))
	if uint32(hG) <= uint32(H) {
		Y = aE
		goto I
	}
	goto J
	goto J
}
func Fn852(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = Fn770(m, b+224, l1)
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
	gL = *(*float64)(unsafe.Add(a, _consts[88]))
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
	Fn751(m, aM, aQ)
	a = m.M
	eR = 0
	gM = *(*float64)(unsafe.Add(a, _consts[88]))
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
	*(*int32)(unsafe.Add(a, _consts[89])) = aW
	*(*int32)(unsafe.Add(a, _consts[90])) = aW
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[4]))))
	aX = cj * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5])))
	eS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	if uint32(eS) <= uint32(ae) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5]))) = ae + ck
	eT = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int64)(unsafe.Add(a, _consts[92])) = 72
	eX = 0
	*(*float64)(unsafe.Add(a, _consts[93])) = base.F64_convert_i32_u(af)
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[4]))))
	aY = cn * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[5])))
	eY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6])))
	if uint32(eY) <= uint32(ah) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[5]))) = ah + co
	eZ = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int64)(unsafe.Add(a, _consts[94])) = 72
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[95])) = base.F64_convert_i32_u(ai)
	Fn763(m, b+384, N, e3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cr = b + 384
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[89]))
	cs = e6 + 1
	aZ = *(*int32)(unsafe.Add(a, _consts[96]))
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
	e8 = Fn1760(m, r, 0)
	a = m.M
	O = e8
j:
	cv = 2147483647
	if uint32(O) < uint32(cv) {
		goto af
	}
	a1 = cv
ag:
	dN = *(*float64)(unsafe.Add(a, _consts[97]))
	if base.F64_eq(dN, float64(0)) != 0 {
		goto s
	}
	fg = 0
	cw = *(*int32)(unsafe.Add(a, _consts[89]))
	if cw == fg {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cx+a1, cx+base.I32_trunc_sat_f64_u(dN), cw)
s:
	*(*int64)(unsafe.Add(a, _consts[98])) = 195
	fh = 0
	*(*float64)(unsafe.Add(a, _consts[97])) = base.F64_convert_i32_u(a1)
	*(*int32)(unsafe.Add(a, _consts[96])) = r
Z:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(cr))) = bz
	cy = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	gN = *(*float64)(unsafe.Add(a, _consts[97]))
	fi = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gN)+fi))) = uint8(cy)
	fj = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = fj + 1
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	gO = *(*float64)(unsafe.Add(a, _consts[93]))
	cz = base.I32_trunc_sat_f64_u(gO)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(cz)
	gP = *(*float64)(unsafe.Add(a, _consts[95]))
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
	gR = *(*float64)(unsafe.Add(a, _consts[97]))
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
	dP = *(*float64)(unsafe.Add(a, _consts[99]))
	if base.F64_ne(dP, float64(0)) != 0 {
		dR = dP
		goto au
	}
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1)+uint32(_consts[4]))))
	a4 = cP * 12
	z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[5])))
	fy = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6])))
	if uint32(fy) <= uint32(z) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[5]))) = z + am
	fz = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int64)(unsafe.Add(a, _consts[100])) = 195
	cR = 2147483647
	if uint32(a5) < uint32(cR) {
		goto ax
	}
	cS = cR
ay:
	dQ = base.F64_convert_i32_u(cS)
	*(*float64)(unsafe.Add(a, _consts[99])) = dQ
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
	*(*int64)(unsafe.Add(a, _consts[101])) = bF
	fF = 0
	*(*int64)(unsafe.Add(a, _consts[102])) = w
	*(*int64)(unsafe.Add(a, _consts[103])) = bF
	*(*int64)(unsafe.Add(a, _consts[104])) = w
	Fn765(m, b+384, N)
	a = m.M
	gS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	gT = *(*float64)(unsafe.Add(a, _consts[88]))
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
	gX = *(*float64)(unsafe.Add(a, _consts[88]))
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
	dq = *(*int32)(unsafe.Add(a, _consts[89]))
	dr = dq + 40
	if uint32(dr) < 8193 {
		goto aH
	}
	fW = m.G0
	C = fW - 32
	m.G0 = C
	R = dr
y:
	fX = *(*int32)(unsafe.Add(a, _consts[20]))
	if fX != 0 {
		goto aI
	}
	Fn1762(m)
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
	eV = Fn1760(m, ck, 72)
	a = m.M
	af = eV
	goto W
X:
	e1 = Fn1760(m, co, 72)
	a = m.M
	ai = e1
	goto Y
r:
	e7 = Fn1747(m, U)
	a = m.M
	ct = e7
	goto ac
aa:
	U = base.F64_convert_i32_s(aZ)
	goto ab
ae:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[58]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[4]))))
	a0 = cu * 12
	x = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6])))
	if uint32(e9) <= uint32(x) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5]))) = x + ak
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ff = Fn1760(m, ak, 0)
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
	Fn789(m, b+320, b+208, b+192)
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
	Fn789(m, b+384, b+176, b+160)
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
	Fn789(m, b+384, b+144, b+128)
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
	Fn789(m, b+384, b+112, b+96)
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
	fD = Fn1760(m, am, 0)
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
	gU = *(*float64)(unsafe.Add(a, _consts[105]))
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
	fN = Fn764(m, fM)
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
	fL = Fn764(m, a8)
	a = m.M
	c0 = fL + cZ
	c1 = 65535
	if c0 < c1 {
		goto a4
	}
	a9 = c1
a5:
	gW = *(*float64)(unsafe.Add(a, _consts[88]))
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
	cW = Fn764(m, a6)
	a = m.M
	if cW < a7 {
		goto a7
	}
	aq = a7
a8:
	gV = *(*float64)(unsafe.Add(a, _consts[88]))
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
	fK = Fn1747(m, W)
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
	fR = *(*int32)(unsafe.Add(a, _consts[106]))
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
	db = Fn1863(m, c+16, c)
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
	Fn750(m, c+48, ba)
	a = m.M
	dU = float64(0)
	gY = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(gY, dU) != 0 {
		I = dU
		goto e
	}
	gZ = *(*float64)(unsafe.Add(a, _consts[88]))
	de = *(*int32)(unsafe.Add(a, uint32(c9+ba*24+base.I32_trunc_sat_f64_u(gZ))+16))
	if de != -1 {
		ba = de
		goto bg
	}
	I = float64(1)
	goto e
aG:
	fT = 0
	g1 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_ne(g1, float64(0)) != 0 {
		P = dg
		Q = fT
		goto h
	}
	fU = 0
	g2 = *(*float64)(unsafe.Add(a, _consts[99]))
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
	dV = *(*float64)(unsafe.Add(a, _consts[102]))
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
	g3 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	gv = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(gv)
	g4 = *(*float64)(unsafe.Add(a, _consts[99]))
	av = d + base.I32_trunc_sat_f64_u(g4)
	ex = *(*int64)(unsafe.Add(a, uint32(av)))
	ey = *(*int64)(unsafe.Add(a, uint32(av)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(av)+16))
	eA = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eA
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ez
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ex
	dv = *(*int32)(unsafe.Add(a, _consts[89]))
	if dv == gu {
		goto bw
	}
	g5 = *(*float64)(unsafe.Add(a, _consts[97]))
	base.MemoryCopy(m, f+40, d+base.I32_trunc_sat_f64_u(g5), dv)
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	gw = 0
	g6 = *(*float64)(unsafe.Add(a, _consts[107]))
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
	gx = Fn1760(m, dB, 72)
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
	Fn1842(m, b+384, u, b+48)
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
	Fn1842(m, b+384, u, b)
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
	*(*int64)(unsafe.Add(a, _consts[108])) = aL
	gJ = 0
	*(*float64)(unsafe.Add(a, _consts[109])) = bx
	gK = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[111])) = gK
	m.G0 = b + 400
	return bm
aH:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dq+47)>>3))+uint32(_consts[58]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[4]))))
	bh = ds * 12
	E = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5])))
	ga = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[6])))
	if uint32(ga) <= uint32(E) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5]))) = E + at
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[7]))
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
	f7 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = f7
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	er = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(er) >> 20)
	f8 = *(*int32)(unsafe.Add(a, _consts[61]))
	f9 = Fn1732(m, f8, 33561946, C)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = C + 32
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5]))) = D + as
	f2 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	en = *(*int64)(unsafe.Add(a, _consts[62]))
	eo = *(*int64)(unsafe.Add(a, _consts[63]))
	bG = en + eo
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	ep = *(*int64)(unsafe.Add(a, _consts[65]))
	if ep < 51 {
		aF = aD
		goto bN
	}
	eq = *(*int64)(unsafe.Add(a, _consts[66]))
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
	bL = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, bG)
	a = m.M
bY:
	if uint32(R) < 8193 {
		goto bZ
	}
	fZ = Fn1782(m, R, 0)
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
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[58]))))
	f0 = Fn1780(m, be)
	a = m.M
	if f0 == 0 {
		goto bL
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[4]))))
	bf = be * 12
	D = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[6])))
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
	gf = *(*int32)(unsafe.Add(a, _consts[20]))
	if gf != 0 {
		goto b0
	}
	Fn1762(m)
	a = m.M
	goto G
b1:
	T = bk
	goto i
b2:
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(F+16))) = gq
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	ew = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = int64(uint64(ew) >> 20)
	gr = *(*int32)(unsafe.Add(a, _consts[61]))
	gs = Fn1732(m, gr, 33561946, F)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = F + 32
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[5]))) = G + au
	gk = *(*int32)(unsafe.Add(a, _consts[7]))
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
	es = *(*int64)(unsafe.Add(a, _consts[62]))
	et = *(*int64)(unsafe.Add(a, _consts[63]))
	bP = es + et
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	eu = *(*int64)(unsafe.Add(a, _consts[65]))
	if eu < 51 {
		aI = aG
		goto b4
	}
	ev = *(*int64)(unsafe.Add(a, _consts[66]))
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
	bU = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, bP)
	a = m.M
cf:
	if uint32(S) < 8193 {
		goto cg
	}
	gh = Fn1782(m, S, 0)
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
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[58]))))
	gi = Fn1780(m, bi)
	a = m.M
	if gi == 0 {
		goto b2
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[4]))))
	bj = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[5])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6])))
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
	Fn1827(m, base.I64_extend_i32_u(ay))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+23)>>3))+uint32(_consts[58]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[4]))))
	bo = dC * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	gy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	if !(uint32(gy) <= uint32(aA)) {
		*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5]))) = aA + dD
		gz = *(*int32)(unsafe.Add(a, _consts[7]))
		gA = 72
		*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(aA)>>4)))) = uint8(gA)
		u = aA
		goto E
	}
	gB = Fn1760(m, dD, 72)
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
	Fn789(m, b+384, b+80, b+64)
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
	Fn789(m, b+384, b+32, b+16)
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
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	el = *(*int32)(unsafe.Add(a, _consts[20]))
	if el != 0 {
		goto am
	}
	Fn1762(m)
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
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be+31)>>3))+uint32(_consts[58]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[4]))))
	bi = ct * 12
	t = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[5])))
	ey = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6])))
	if uint32(ey) <= uint32(t) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[5]))) = t + ao
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ev = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ev
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	gC = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(gC) >> 20)
	ew = *(*int32)(unsafe.Add(a, _consts[61]))
	ex = Fn1732(m, ew, 33561946, r)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = r + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5]))) = s + an
	eq = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gy = *(*int64)(unsafe.Add(a, _consts[62]))
	gz = *(*int64)(unsafe.Add(a, _consts[63]))
	dd = gy + gz
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	gA = *(*int64)(unsafe.Add(a, _consts[65]))
	if gA < 51 {
		bS = bQ
		goto aF
	}
	gB = *(*int64)(unsafe.Add(a, _consts[66]))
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
	di = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, dd)
	a = m.M
aQ:
	if uint32(S) < 8193 {
		goto aR
	}
	en = Fn1782(m, S, 0)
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[58]))))
	eo = Fn1780(m, bf)
	a = m.M
	if eo == 0 {
		goto aD
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[4]))))
	bg = bf * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	ep = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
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
	eD = *(*int32)(unsafe.Add(a, _consts[20]))
	if eD != 0 {
		goto aS
	}
	Fn1762(m)
	a = m.M
	goto E
aT:
	aq = bl
	goto e
aU:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = eN
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	gH = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(gH) >> 20)
	eO = *(*int32)(unsafe.Add(a, _consts[61]))
	eP = Fn1732(m, eO, 33561946, u)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = u + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5]))) = v + ap
	eI = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gD = *(*int64)(unsafe.Add(a, _consts[62]))
	gE = *(*int64)(unsafe.Add(a, _consts[63]))
	dm = gD + gE
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	gF = *(*int64)(unsafe.Add(a, _consts[65]))
	if gF < 51 {
		bV = bT
		goto aW
	}
	gG = *(*int64)(unsafe.Add(a, _consts[66]))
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
	dr = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, dm)
	a = m.M
a7:
	if uint32(T) < 8193 {
		goto a8
	}
	eF = Fn1782(m, T, 0)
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
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[58]))))
	eG = Fn1780(m, bj)
	a = m.M
	if eG == 0 {
		goto aU
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[4]))))
	bk = bj * 12
	v = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	eH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6])))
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
	Fn1001(m, b+368, b+64, b+48, b+32)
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
	Fn1843(m, b+384, b+16, b)
	a = m.M
	da = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if dX&-129 != 67 {
		goto F
	}
	i = base.I32_trunc_sat_f64_u(da)
	fy = *(*int32)(unsafe.Add(a, _consts[112]))
	if fy != i {
		goto bg
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = fz
bg:
	fA = *(*int32)(unsafe.Add(a, _consts[114]))
	if fA != i {
		goto bh
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = fB
bh:
	fC = *(*int32)(unsafe.Add(a, _consts[116]))
	if fC != i {
		goto bi
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = fD
bi:
	fE = *(*int32)(unsafe.Add(a, _consts[118]))
	if fE != i {
		goto bj
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = fF
bj:
	fG = *(*int32)(unsafe.Add(a, _consts[120]))
	if fG != i {
		goto bk
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = fH
bk:
	fI = *(*int32)(unsafe.Add(a, _consts[122]))
	if fI != i {
		goto bl
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = fJ
bl:
	fK = *(*int32)(unsafe.Add(a, _consts[124]))
	if fK != i {
		goto bm
	}
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = fL
bm:
	fM = *(*int32)(unsafe.Add(a, _consts[126]))
	if fM != i {
		goto F
	}
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = fN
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
	Fn855(m, b+416, b+352, b+336, 2, cz)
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
	bo = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn1001(m, b+368, b+272, b+256, b+240)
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
	Fn1843(m, b+384, b+224, b+208)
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
	Fn1843(m, b+400, b+192, b+176)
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
	eT = *(*int32)(unsafe.Add(a, _consts[20]))
	if eT != 0 {
		goto bH
	}
	Fn1762(m)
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
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+15)>>3))+uint32(_consts[58]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[4]))))
	bu = cE * 12
	A = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6])))
	if uint32(e6) <= uint32(A) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5]))) = A + au
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	e3 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = e3
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	gQ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(gQ) >> 20)
	e4 = *(*int32)(unsafe.Add(a, _consts[61]))
	e5 = Fn1732(m, e4, 33561946, y)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = y + 32
	goto bL
bN:
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5]))) = z + at
	eY = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gM = *(*int64)(unsafe.Add(a, _consts[62]))
	gN = *(*int64)(unsafe.Add(a, _consts[63]))
	dw = gM + gN
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	gO = *(*int64)(unsafe.Add(a, _consts[65]))
	if gO < 51 {
		bY = bW
		goto bO
	}
	gP = *(*int64)(unsafe.Add(a, _consts[66]))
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
	dB = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, dw)
	a = m.M
bZ:
	if uint32(U) < 8193 {
		goto b0
	}
	eV = Fn1782(m, U, 0)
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
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[58]))))
	eW = Fn1780(m, br)
	a = m.M
	if eW == 0 {
		goto bM
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[4]))))
	bs = br * 12
	z = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	eX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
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
	fb = *(*int32)(unsafe.Add(a, _consts[20]))
	if fb != 0 {
		goto b1
	}
	Fn1762(m)
	a = m.M
	goto J
b2:
	W = bx
	goto f
b3:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = fl
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	gV = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(gV) >> 20)
	fm = *(*int32)(unsafe.Add(a, _consts[61]))
	fn = Fn1732(m, fm, 33561946, B)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = B + 32
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5]))) = C + av
	fg = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gR = *(*int64)(unsafe.Add(a, _consts[62]))
	gS = *(*int64)(unsafe.Add(a, _consts[63]))
	dF = gR + gS
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	gT = *(*int64)(unsafe.Add(a, _consts[65]))
	if gT < 51 {
		b1 = bZ
		goto b5
	}
	gU = *(*int64)(unsafe.Add(a, _consts[66]))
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
	dK = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, dF)
	a = m.M
cg:
	if uint32(V) < 8193 {
		goto ch
	}
	fd = Fn1782(m, V, 0)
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[58]))))
	fe = Fn1780(m, bv)
	a = m.M
	if fe == 0 {
		goto b3
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[4]))))
	bw = bv * 12
	C = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	ff = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[6])))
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
	Fn634(m, b+368, b+320, b+304, b+288)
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
	fr = Fn580(m, aa)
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
	ft = Fn1747(m, aP)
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
	Fn634(m, b+368, b+112, b+96, b+80)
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
	fP = *(*int32)(unsafe.Add(a, _consts[20]))
	if fP != 0 {
		goto cx
	}
	Fn1762(m)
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
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF+15)>>3))+uint32(_consts[58]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<1)+uint32(_consts[4]))))
	bI = cT * 12
	F = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[5])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[6])))
	if uint32(f2) <= uint32(F) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[5]))) = F + aH
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	fZ = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = fZ
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	hr = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(hr) >> 20)
	f0 = *(*int32)(unsafe.Add(a, _consts[61]))
	f1 = Fn1732(m, f0, 33561946, D)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = D + 32
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[5]))) = E + aG
	fU = *(*int32)(unsafe.Add(a, _consts[7]))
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
	hn = *(*int64)(unsafe.Add(a, _consts[62]))
	ho = *(*int64)(unsafe.Add(a, _consts[63]))
	dY = hn + ho
	b4 = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	hp = *(*int64)(unsafe.Add(a, _consts[65]))
	if hp < 51 {
		b6 = b4
		goto cE
	}
	hq = *(*int64)(unsafe.Add(a, _consts[66]))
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
	d3 = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, dY)
	a = m.M
cP:
	if uint32(ac) < 8193 {
		goto cQ
	}
	fR = Fn1782(m, ac, 0)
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
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[58]))))
	fS = Fn1780(m, bF)
	a = m.M
	if fS == 0 {
		goto cC
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[4]))))
	bG = bF * 12
	E = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[5])))
	fT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[6])))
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
	f7 = *(*int32)(unsafe.Add(a, _consts[20]))
	if f7 != 0 {
		goto cR
	}
	Fn1762(m)
	a = m.M
	goto O
cS:
	ae = bL
	goto g
cT:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = gh
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	hw = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(hw) >> 20)
	gi = *(*int32)(unsafe.Add(a, _consts[61]))
	gj = Fn1732(m, gi, 33561946, G)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = G + 32
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5]))) = H + aI
	gc = *(*int32)(unsafe.Add(a, _consts[7]))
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
	hs = *(*int64)(unsafe.Add(a, _consts[62]))
	ht = *(*int64)(unsafe.Add(a, _consts[63]))
	d7 = hs + ht
	b7 = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	hu = *(*int64)(unsafe.Add(a, _consts[65]))
	if hu < 51 {
		b9 = b7
		goto cV
	}
	hv = *(*int64)(unsafe.Add(a, _consts[66]))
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
	ec = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn1781(m, d7)
	a = m.M
c6:
	if uint32(ad) < 8193 {
		goto c7
	}
	f9 = Fn1782(m, ad, 0)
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
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[58]))))
	ga = Fn1780(m, bJ)
	a = m.M
	if ga == 0 {
		goto cT
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[4]))))
	bK = bJ * 12
	H = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5])))
	gb = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[6])))
	if uint32(gb) <= uint32(H) {
		ad = aI
		goto O
	}
	goto cU
cy:
	aJ = ae
	goto cz
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, a5, b, ad, d, e, f, g, h, i, w, ae, J, af, a6, a7 int32
	var a8, a9, K, ag, ba, bb, ah, L, D, ai, aj, bc, c, B, bd, be int32
	var ak, N, l, O, bf, bg, P, bh, bi, bj, al, bk, bl, am, Q, bm int32
	var bn, bo, E, bp, R, an, p, q, n, r, s, t, u, S, ao, bq int32
	var br, bs, bt, ap, bu, bv, bw, F, bx, aq, ar, by, bz, as, T, U int32
	var C, at, bA, bB, au, bC, av, bD, aw, ax, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, ay, az, V, aA, aB, bM, W, bN, bO, bP, bQ, bR, bS, bT int32
	var bU int32
	var j, bV, bW, bX, X, aC, aD, aE, aF, aG, aH, x, aI, bY, aJ, aK float64
	var aL, aM, aN, Y, G, aO, o, aP, aQ, aR, aS, Z, bZ float64
	var k, b0, b1, aT, aU, aV, b2, b3, b4, b5, b6, b7, aW, b8, b9, ca int64
	var cb, aX, aa, aY, cc, cd, ce, cf, cg, y, z, aZ, a0, a1, a2, ab int64
	var ch, ci, cj, ac, ck, cl, A, a3, cm, cn, a4, H, co, cp, cq, I int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ int64
	_, _, _, _, _ = bx, bz, bA, bF, bH
	v = 0
	a5 = m.G0
	b = a5 - 576
	m.G0 = b
	ad = -1
	j = float64(0)
	d = v
	e = v
	f = v
	g = v
	h = v
	i = v
	w = v
	ae = v
v:
	if ad != 1 {
		goto w
	}
	an = 1
	aO = j
	p = d
	q = e
	n = f
	r = g
	s = h
	t = i
	u = w
x:
	S = an
	o = aO
	ao = ae
l:
	switch S {
	case 0:
		goto y
	default:
	}
	if ao != 0 {
		goto z
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	*(*int64)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	ct = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	Fn1696(m, b+296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bG + -1
	cz = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	S = 0
	o = base.F64_add(o, float64(1))
	goto l
b:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	m.G0 = b + 576
	return
m:
	goto A
a:
	bL = int32(m.ExcTag)
	cH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bL == 0 {
		goto B
	}
	m.ExcPending = 1
C:
	return
c:
	R = l + N
	an = 0
	aO = G
	p = b + 432
	q = b + 400
	n = b + 320
	r = R + 4
	s = R + 8
	t = R
	u = l
	goto x
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	ch = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	if 1 < uint64(ab+-1) {
		goto D
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto n
	}
	G = float64(1)
	goto c
f:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	goto d
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	G = float64(0)
	goto c
o:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	goto e
w:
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
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J&-129 == 67 {
		goto p
	}
	if J < 6 {
		goto p
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = 0
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bV) == af) == af {
		goto E
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn1758(m, 42, 41000)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 6 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b1
	Fn1011(m, b+472, b+240)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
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
	Fn1758(m, 42, 41040)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
F:
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	if K&-129 == 67 {
		goto q
	}
	if K < 6 {
		goto q
	}
	ag = 0
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bX) == ag) == ag {
		goto G
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn1758(m, 42, 41088)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
G:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	aV = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	Fn807(m, b+520, b+224, b+208, 1083501751)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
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
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	ah = b + 488
	L = b + 192
	D = b + 176
	ai = 1
	aj = 0
	aW = 0
	bc = m.G0
	c = bc - 96
	m.G0 = c
	B = Fn1828(m, aj, 6)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b9
	Fn1834(m, B, aj, c+48)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cb
	Fn1834(m, B, ai, c+32)
	a = m.M
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	Fn1834(m, B, 2, c+16)
	a = m.M
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(D)+8)))
	X = *(*float64)(unsafe.Add(a, uint32(D)))
	bd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	switch bd + -53 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		x = float64(0)
	}
g:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ak = base.I32_trunc_sat_f64_s(x)
K:
	if ak&1 != 0 {
		goto L
	}
	aI = base.F64_convert_i32_s(ai)
M:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aI
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	cc = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = cc
	Fn1834(m, B, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u(B)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 72
	bY = *(*float64)(unsafe.Add(a, uint32(b)+488))
	N = base.I32_trunc_sat_f64_u(bY)
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = base.F64_convert_i32_u(N)
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	O = l + base.I32_trunc_sat_f64_u(bW)
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	cd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	Fn613(m, b+360, b+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cg
	P = l + N
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bh) < 3 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(bi) <= 2 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = *(*int64)(unsafe.Add(a, uint32(l+bj)+16))
	if y == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	goto d
H:
	if base.I32_trunc_sat_f64_u(X) == 58568 {
		goto P
	}
	aG = float64(0)
Q:
	if aa == 6 {
		goto R
	}
	aH = float64(0)
S:
	x = aH
	goto g
J:
	if base.I32_trunc_sat_f64_u(X) == 58616 {
		goto T
	}
	aE = float64(0)
U:
	if aa == 6 {
		goto V
	}
	aF = float64(0)
W:
	x = aF
	goto g
I:
	if base.I32_trunc_sat_f64_u(X) == 58600 {
		goto X
	}
	aC = float64(0)
Y:
	if aa == 6 {
		goto Z
	}
	aD = float64(0)
aa:
	x = aD
	goto g
X:
	aC = float64(1)
	goto Y
Z:
	aD = aC
	goto aa
T:
	aE = float64(1)
	goto U
V:
	aF = aE
	goto W
P:
	aG = float64(1)
	goto Q
R:
	aH = aG
	goto S
r:
	be = Fn1747(m, x)
	a = m.M
	ak = be
	goto K
L:
	aI = float64(4)
	goto M
N:
	bk = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if bk == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	z = *(*int64)(unsafe.Add(a, uint32(l+bl)))
	if z == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(z) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	goto e
O:
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		al = b + 344
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto d
ab:
	if z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		am = b + 328
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	Fn1758(m, 42, 45144)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
D:
	aL = float64(1)
	if ab == 0 {
		G = aL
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
	ci = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	Q = b + 144
	ac = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if ac != 1 {
		goto ac
	}
	aM = *(*float64)(unsafe.Add(a, uint32(Q)))
	aN = float64(0)
	E = base.F64_gt(aM, aN) | base.F64_lt(aM, aN)
h:
	if E == 0 {
		G = aL
		goto c
	}
	goto n
ac:
	Y = *(*float64)(unsafe.Add(a, uint32(Q)))
	if ac&-129 == 67 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(Y))))
		E = base.B2i32(bo != bm)
		goto h
	}
	if ac == 4 {
		E = base.F64_ne(Y, float64(0))
		goto h
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	ck = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	Fn613(m, b+408, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(br) < 3 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bs) <= 2 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int64)(unsafe.Add(a, uint32(u+bt)+16))
	if A != 0 {
		goto ad
	}
s:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
i:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	if 1 < uint64(a4+-1) {
		goto ae
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto j
	}
	goto m
ad:
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(n))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
		goto i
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
		ap = b + 312
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto i
j:
	bx = 0
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = aq + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = ar
	by = *(*int32)(unsafe.Add(a, _consts[12]))
	if aq < by {
		av = ar
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	bz = 0
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	if as <= T {
		at = T
		goto af
	}
	U = T
ag:
	if U != 0 {
		goto ah
	}
	C = 8
ai:
	if C < as {
		U = C
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = C
	at = C
af:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[13]))
	au = Fn386(m, bB, at*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = au
	if au != 0 {
		goto aj
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if a4 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	H = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	co = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	if H != 1 {
		goto ak
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)))
	aS = float64(0)
	F = base.F64_gt(aR, aS) | base.F64_lt(aR, aS)
k:
	if F != 0 {
		goto m
	}
	goto j
ak:
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	if H&-129 == 67 {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[0]))
		bw = *(*int32)(unsafe.Add(a, uint32(bv+base.I32_trunc_sat_f64_u(Z))))
		F = base.B2i32(bw != bu)
		goto k
	}
	if H == 4 {
		F = base.F64_ne(Z, float64(0))
		goto k
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto k
t:
	bD = *(*int32)(unsafe.Add(a, _consts[13]))
	aw = bD + av*164 + -164
	ax = b + 260
	if ax == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	S = 1
	ao = 0
	goto l
aj:
	bC = *(*int32)(unsafe.Add(a, _consts[11]))
	av = bC
	goto t
ah:
	C = U << 1
	goto ai
al:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bI + -1
	cB = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	cD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	Fn1012(m, b+264, b+128)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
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
	cF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	Fn1756(m, b+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
B:
	ay = int32(cH)
	m.G0 = b
	az = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	V = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = b + 260
	aB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aB == 0 {
		goto u
	}
	if aA == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if bM == aA {
		goto am
	}
	W = 0
an:
	if W != 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(b)+572))
		bO = *(*int32)(unsafe.Add(a, uint32(b)+568))
		bP = *(*int32)(unsafe.Add(a, uint32(b)+564))
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+560))
		bR = *(*int32)(unsafe.Add(a, uint32(b)+556))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+552))
		bT = *(*int32)(unsafe.Add(a, uint32(b)+548))
		bZ = *(*float64)(unsafe.Add(a, uint32(b)+536))
		ad = W
		j = bZ
		d = bT
		e = bS
		f = bR
		g = bQ
		h = bP
		i = bO
		w = bN
		ae = az
		goto v
	}
	Fn22(m, V, az)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	W = aB
	goto an
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var co, fu, b, fv, fw, fx, cp, cq, g, o, k, K, L, fy, aq, aN int32
	var cr, fz, fA, fB, aO, fC, fD, cs, ct, aP, fE, fF, aQ, cu, W, aR int32
	var aS, cv, cw, aT, cx, cy, cz, fG, aU, fH, fI, fJ, fK, aV, fL, fM int32
	var cA, cB, aW, fN, fO, aX, cC, X, aY, aZ, cD, cE, ar, a0, fP, fQ int32
	var cF, cG, a1, fR, fS, a2, cH, Y, a3, a4, cI, cJ, as, at, fT, fU int32
	var fV, fW, cK, fX, a5, fY, fZ, Z, B, d, a6, cL, cM, cN, cO, cP int32
	var cQ, cR, a7, a8, au, aa, a9, ba, f0, cS, n, C, e, f, ab, bb int32
	var f1, cT, cU, bc, f2, cV, cW, c, N, ac, f3, O, s, cX, cY, f4 int32
	var f5, f6, bd, f7, f8, cZ, c0, be, f9, ga, bf, c1, ad, bg, bh, c2 int32
	var c3, bi, c4, c5, c6, gb, av, gc, bj, bk, bl, c7, gd, c8, c9, bm int32
	var ge, gf, bn, da, ae, bo, bp, db, dc, gg, gh, bq, br, aw, gi, dd int32
	var de, df, dg, dh, di, ax, gj, gk, gl, gm, gn, x, bs, dj, dk, dl int32
	var dm, dn, ay, do, t, gp, y, dp, dq, dr, ds, bt, q, bu, dt, az int32
	var du, aA, dv, dw, bv, dx, dy, dz, aB, aC, af, gq, P, dA, bw, gr int32
	var bx, dB, dC, z, by, Q, bz, gs, gt, dD, dE, bA, gu, gv, bB, dF int32
	var ag, bC, bD, dG, dH, bE, gw, R, bF, dI, ah, aD, bG, bH, dJ, dK int32
	var dL, gx, dM, gy, dN, dO, aE, dP, dQ, bI, aF, dR, dS, gz, dT, dU int32
	var D, gA, ai, dV, dW, dX, dY, dZ, gB, d0, bJ, gC, bK, d1, S, bL int32
	var aG, bM, gD, gE, d2, d3, bN, gF, gG, bO, d4, aj, bP, bQ, d5, d6 int32
	var bR, gH, bS, d7, d8, d9, aH, bT, gI, gJ, ea, eb, bU, gK, gL, bV int32
	var ec, ak, bW, bX, ed, ee, bY, gM, bZ, gN, gO, ef, eg, b0, gP, gQ int32
	var b1, eh, al, b2, b3, ei, ej, ek, gR, aI, am, aJ, u, r, el, em int32
	var en, gS, gT, h, i, j, gU, gV, b4, b5, b6, b7, eo, ep, E, F int32
	var G, eq, T, an, H, I, er, aK, b8, es, et, gW, eu, ev, ew, gX int32
	var ex, aL, b9, ey, ez, gY, eA, eB, eC, gZ, eD, U, V int32
	var l, g0, ca, eE, eF, eG, eH, g1, g2, g3, cb, eI, eJ, eK, eL, g4 int64
	var cc, eM, eN, eO, eP, g5, g6, g7, cd, eQ, eR, eS, eT, g8, g9, ce int64
	var ao, ha, cf, eU, eV, eW, eX, hb, ap, hc, hd, J, p, v, cg, eY int64
	var eZ, e0, e1, he, hf, hg, e2, e3, ch, e4, A, ci, e5, e6, e7, e8 int64
	var e9, hh, aM, hi, hj, fa, w, hk, cj, fb, fc, fd, fe, hl, ck, ff int64
	var fg, fh, fi, hm, cl, fj, fk, fl, fm, hn, cm, fn, fo, fp, fq, ho int64
	var hp, fr, hq, cn, fs, ft int64
	_, _, _, _ = fw, f1, f2, f3
	co = 0
	fu = m.G0
	b = fu - 320
	m.G0 = b
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fv != 0 {
		goto T
	}
	fw = Fn1132(m, l0)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fx == 0 {
		eD = b
		goto U
	}
T:
	cp = b + 32
	cq = cp | 10
	g = l1
	o = l2
	k = 0
	l = 0
	K = co
	L = co
d:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch fy {
	case 0:
		U = b
		V = k
		goto g
	default:
	case 9, 10, 11, 12, 13, 32:
		goto V
	case 37:
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fH - fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fJ
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fK != 37 {
		goto Y
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aV == fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ar = fM
aa:
	if uint32(ar+-9) < 5 {
		goto q
	}
	if ar == 32 {
		goto q
	}
	as = g + 1
	at = ar
r:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at == fT {
		goto ab
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g5 < 0 {
		goto ac
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU + -1
ac:
	if -1 < at {
		U = b
		V = k
		goto g
	}
	if k != 0 {
		U = b
		V = k
		goto g
	}
	eD = b
U:
	U = eD
	V = -1
g:
	m.G0 = U + 320
	return V
h:
	if an == 0 {
		U = b
		V = T
		goto g
	}
	if H == 0 {
		goto s
	}
	fs = *(*int64)(unsafe.Add(a, uint32(H+-8)))
	er = int32(1) << (uint(base.I32_wrap_i64(fs)) % 32)
	aK = H - er
	b8 = int32(int64(base.I32_wrap_i64(int64(uint64(fs)>>5))) + int64(er))
	if 32768 < uint32(b8+4) {
		goto ad
	}
	es = 32 - base.I32_clz(b8+3)
	et = es & 65535 << 2
	gW = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(es)&65535)%64))+-4))) = gW
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[129]))) = aK
ae:
	if I == 0 {
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(I+-8)))
	ex = int32(1) << (uint(base.I32_wrap_i64(ft)) % 32)
	aL = I - ex
	b9 = int32(int64(base.I32_wrap_i64(int64(uint64(ft)>>5))) + int64(ex))
	if 32768 < uint32(b9+4) {
		goto af
	}
	ey = 32 - base.I32_clz(b9+3)
	ez = ey & 65535 << 2
	gY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ey)&65535)%64))+-4))) = gY
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[129]))) = aL
ag:
	U = b
	V = T
	goto g
e:
	if k != 0 {
		goto ah
	}
	eq = -1
ai:
	T = eq
	an = E
	H = F
	I = G
	goto h
u:
	ep = 0
	E = 1
	F = ep
	G = ep
	goto e
v:
	E = n
	F = eo
	G = z
	goto e
aj:
	eo = 0
	goto v
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a6+-48)&255) <= 9 {
		goto ak
	}
	au = Z
	aa = 0
	a9 = a6
al:
	if a9&255 == 109 {
		goto am
	}
	cS = a9
	n = 0
	C = au
	e = K
	f = L
an:
	ab = C + 1
	switch cS&255 + -65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto ao
	default:
		E = n
		F = e
		G = f
		goto e
	case 11:
		goto ap
	case 39:
		goto aq
	case 41:
		c = ab
		N = 3
		goto f
	case 43:
		goto ar
	case 51, 57:
		goto as
	}
at:
	cK = aU + -48
	if 9 < uint32(cK) {
		goto w
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fX != 36 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = o
	if 49 < uint32(aU) {
		goto au
	}
	a5 = o
av:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5 + 4
	fY = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = g + 3
	B = o
	d = fY
	goto n
aw:
	Z = g + 2
	B = o
	d = 0
	goto n
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch aU + -37 {
	case 0:
		goto X
	default:
		goto at
	case 5:
		goto aw
	}
V:
	aq = g
x:
	aN = aq + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(cr+-9) < 5 {
		aq = aN
		goto x
	}
	if cr == 32 {
		aq = aN
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fz - fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fB
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aO == fC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO + 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aT = fD
ay:
	if uint32(aT+-9) < 5 {
		goto y
	}
	if aT == 32 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g1 < 0 {
		cz = cx
		goto az
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	cz = cy
az:
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = aq + 1
	l = g2 + l + base.I64_extend_i32_s(cz-fG)
	goto d
ax:
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ca = g0 + base.I64_extend_i32_s(cs-ct)
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eE == 0 {
		goto aA
	}
	if eE <= ca {
		aQ = cs
		cu = ct
		goto aB
	}
aA:
	aP = Fn1133(m, l0)
	a = m.M
	if -1 < aP {
		goto aC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = fE
	cu = fF
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ca + base.I64_extend_i32_s(cu-aQ)
	cw = -1
aD:
	aT = cw
	goto ay
aC:
	eF = ca + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eG == 0 {
		aS = aR
		goto z
	}
	eH = eG - eF
	if base.I64_extend_i32_s(aR-W) <= eH {
		aS = aR
		goto z
	}
	aS = W + base.I32_wrap_i64(eH)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eF + base.I64_extend_i32_s(cv-W)
	if uint32(cv) < uint32(W) {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(W+-1))) = uint8(aP)
aE:
	cw = aP
	goto aD
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a0 == fP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0 + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	as = g
	at = fQ
	goto r
Z:
	g3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cb = g3 + base.I64_extend_i32_s(cA-cB)
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eI == 0 {
		goto aG
	}
	if eI <= cb {
		aX = cA
		cC = cB
		goto aH
	}
aG:
	aW = Fn1133(m, l0)
	a = m.M
	if -1 < aW {
		goto aI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = fN
	cC = fO
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cb + base.I64_extend_i32_s(cC-aX)
	cE = -1
aJ:
	ar = cE
	goto aa
aI:
	eJ = cb + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK == 0 {
		aZ = aY
		goto A
	}
	eL = eK - eJ
	if base.I64_extend_i32_s(aY-X) <= eL {
		aZ = aY
		goto A
	}
	aZ = X + base.I32_wrap_i64(eL)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aZ
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eJ + base.I64_extend_i32_s(cD-X)
	if uint32(cD) < uint32(X) {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(X+-1))) = uint8(aW)
aK:
	cE = aW
	goto aJ
aF:
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cc = g4 + base.I64_extend_i32_s(cF-cG)
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eM == 0 {
		goto aL
	}
	if eM <= cc {
		a2 = cF
		cH = cG
		goto aM
	}
aL:
	a1 = Fn1133(m, l0)
	a = m.M
	if -1 < a1 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = fR
	cH = fS
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cc + base.I64_extend_i32_s(cH-a2)
	cJ = -1
aO:
	as = g
	at = cJ
	goto r
aN:
	eN = cc + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eO == 0 {
		a4 = a3
		goto B
	}
	eP = eO - eN
	if base.I64_extend_i32_s(a3-Y) <= eP {
		a4 = a3
		goto B
	}
	a4 = Y + base.I32_wrap_i64(eP)
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a4
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eN + base.I64_extend_i32_s(cI-Y)
	if uint32(cI) < uint32(Y) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(Y+-1))) = uint8(a1)
aP:
	cJ = a1
	goto aO
ab:
	g6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = as + 1
	l = g6 + l + base.I64_extend_i32_s(fV-fW)
	goto d
w:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = g + 1
	B = o + 4
	d = fZ
	goto n
au:
	a5 = o + cK<<2 + -4
	goto av
ak:
	cL = Z
	cM = 0
	cN = a6
aQ:
	cO = 10
	cP = 255
	cQ = -48
	cR = cM*cO + cN&cP + cQ
	a7 = cL + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if uint32((a8+cQ)&cP) < uint32(cO) {
		cL = a7
		cM = cR
		cN = a8
		goto aQ
	}
	au = a7
	aa = cR
	a9 = a8
	goto al
am:
	ba = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	cS = f0
	n = base.B2i32(d != ba)
	C = au + 1
	e = ba
	f = ba
	goto an
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f3 = base.B2i32(ac&47 == 3)
	if ac&47 == 3 {
		goto aR
	}
	O = N
aS:
	if ac&47 == 3 {
		goto aT
	}
	s = ac
aU:
	switch s + -91 {
	case 0:
		ce = l
		av = aa
		goto C
	default:
	case 8:
		goto aV
	case 19:
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(f4 - f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f6
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bd == f7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd + 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	bi = f8
aY:
	if uint32(bi+-9) < 5 {
		goto D
	}
	if bi == 32 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g8 < 0 {
		c6 = c4
		goto aZ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	c6 = c5
aZ:
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ce = g9 + l + base.I64_extend_i32_s(c6-gb)
	av = aa
C:
	ao = base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ao
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(gc - bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		bl = bk
		goto E
	}
	if base.I64_extend_i32_s(bk-bj) <= ao {
		bl = bk
		goto E
	}
	bl = bj + base.I32_wrap_i64(ao)
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bl
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c7 == gd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7 + 1
a1:
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if hb < 0 {
		goto a2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg + -1
a2:
	switch s + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto a3
	default:
		h = e
		i = f
		j = c
	case 23, 47, 55:
		ax = 16
		goto j
	case 26, 34, 50:
		goto a4
	case 35, 52:
		goto a5
	case 40:
		goto a6
	case 46:
		goto a7
	}
a:
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b4 = k + base.B2i32(d != 0)
	cn = hq + ce + base.I64_extend_i32_s(gU-gV)
	b5 = h
	b6 = i
	b7 = j
F:
	g = b7 + 1
	o = B
	k = b4
	l = cn
	K = b5
	L = b6
	goto d
ao:
	c = C
	N = 0
	goto f
ap:
	c = ab
	N = 2
	goto f
as:
	c = ab
	N = 1
	goto f
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f2 = base.B2i32(bc == 108)
	if bc == 108 {
		goto a8
	}
	cV = ab
a9:
	if bc == 108 {
		goto ba
	}
	cW = 1
bb:
	c = cV
	N = cW
	goto f
aq:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f1 = base.B2i32(bb == 104)
	if bb == 104 {
		goto bc
	}
	cT = ab
bd:
	if bb == 104 {
		goto be
	}
	cU = -1
bf:
	c = cT
	N = cU
	goto f
bc:
	cT = C + 2
	goto bd
be:
	cU = -2
	goto bf
a8:
	cV = C + 2
	goto a9
ba:
	cW = 3
	goto bb
aR:
	O = 1
	goto aS
aW:
	if d == 0 {
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	}
	switch O + 2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2, 3:
		goto bi
	default:
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	case 5:
		goto bj
	}
aV:
	cX = 1
	if cX < aa {
		goto bk
	}
	cY = cX
bl:
	ce = l
	av = cY
	goto C
aT:
	s = ac | 32
	goto aU
bk:
	cY = aa
	goto bl
bj:
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bi:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bh:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bg:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
aX:
	g7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cd = g7 + base.I64_extend_i32_s(cZ-c0)
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eQ == 0 {
		goto bm
	}
	if eQ <= cd {
		bf = cZ
		c1 = c0
		goto bn
	}
bm:
	be = Fn1133(m, l0)
	a = m.M
	if -1 < be {
		goto bo
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = f9
	c1 = ga
bn:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cd + base.I64_extend_i32_s(c1-bf)
	c3 = -1
bp:
	bi = c3
	goto aY
bo:
	eR = cd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eS == 0 {
		bh = bg
		goto G
	}
	eT = eS - eR
	if base.I64_extend_i32_s(bg-ad) <= eT {
		bh = bg
		goto G
	}
	bh = ad + base.I32_wrap_i64(eT)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bh
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eR + base.I64_extend_i32_s(c2-ad)
	if uint32(c2) < uint32(ad) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(ad+-1))) = uint8(be)
bq:
	c3 = be
	goto bp
a0:
	ha = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cf = ha + base.I64_extend_i32_s(c8-c9)
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eU == 0 {
		goto br
	}
	if eU <= cf {
		bn = c8
		da = c9
		goto bs
	}
br:
	bm = Fn1133(m, l0)
	a = m.M
	if -1 < bm {
		goto bt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = ge
	da = gf
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cf + base.I64_extend_i32_s(da-bn)
	dc = -1
bu:
	if dc < 0 {
		E = n
		F = e
		G = f
		goto e
	}
	goto a1
bt:
	eV = cf + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eW == 0 {
		bp = bo
		goto H
	}
	eX = eW - eV
	if base.I64_extend_i32_s(bo-ae) <= eX {
		bp = bo
		goto H
	}
	bp = ae + base.I32_wrap_i64(eX)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bp
	db = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eV + base.I64_extend_i32_s(db-ae)
	if uint32(db) < uint32(ae) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(ae+-1))) = uint8(bm)
bv:
	dc = bm
	goto bu
o:
	gq = base.B2i32(s != 99)
	if s != 99 {
		goto bw
	}
	P = av + 1
bx:
	if O != 1 {
		goto by
	}
	if n == 0 {
		dB = d
		goto bz
	}
	dA = P << 2
	bw = Fn384(m, dA+16, 4)
	a = m.M
	if bw == 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = base.I64_extend_i32_u(dA)<<5 | 4
	bx = bw + 16
bB:
	if bx == 0 {
		goto u
	}
	dB = bx
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	dC = 0
	z = dB
	by = P
bC:
	Q = dC
p:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bz == gs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bE = gt
bE:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bE+1))))
	if gw == 0 {
		goto bF
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bE)
	R = b + 28
	bF = b + 27
	dI = b + 304
	if dI != 0 {
		goto bG
	}
	ah = 33730016
bH:
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bF != 0 {
		goto bI
	}
	if aD != 0 {
		goto k
	}
	D = 0
i:
	if D == -2 {
		goto p
	}
	if D == -1 {
		goto aj
	}
	if z == 0 {
		ai = Q
		goto bJ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(z+Q<<2))) = gA
	ai = Q + 1
bJ:
	if n == 0 {
		Q = ai
		goto p
	}
	if ai != by {
		Q = ai
		goto p
	}
	dV = 1
	dW = by<<(uint(dV)%32) | dV
	dX = Fn386(m, z, dW<<2)
	a = m.M
	if dX != 0 {
		dC = ai
		z = dX
		by = dW
		goto bC
	}
	E = 1
	F = 0
	G = z
	goto e
I:
	q = dd
	bu = ds
J:
	switch bu {
	case 0:
		goto bK
	default:
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 45 {
		goto bL
	}
	if az == 0 {
		E = n
		F = e
		G = f
		goto e
	}
	if az != 93 {
		aB = q
		aC = az
		goto l
	}
	af = q
	goto o
bM:
	ds = 1
	bt = aw ^ 1
	goto I
a3:
	Fn1138(m, b, l0, O, 0)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hd == 0-base.I64_extend_i32_s(gl-gm) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	switch O {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		h = e
		i = f
		j = c
		goto a
	}
j:
	ap = Fn1137(m, l0, ax, 0, -1)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hc == 0-base.I64_extend_i32_s(gj-gk) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if s != 112 {
		goto K
	}
	if d == 0 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
a6:
	ax = 0
	goto j
a5:
	ax = 10
	goto j
a7:
	ax = 8
	goto j
a4:
	switch s + -99 {
	case 0, 16:
		goto bQ
	default:
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = base.B2i32(br == 94)
	base.MemoryFill(m, b+32, aw, int32(257))
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gi)
	if br == 94 {
		goto bR
	}
	dd = c + 1
bS:
	if br == 94 {
		goto bT
	}
	de = 1
bU:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c+de))))
	if df == 45 {
		goto bV
	}
	if df == 93 {
		goto bW
	}
	goto bM
bQ:
	base.MemoryFill(m, b+32, int32(255), int32(257))
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gh)
	if s != 115 {
		af = c
		goto o
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = bq
	*(*uint8)(unsafe.Add(a, uint32(cq)+4)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bq)
	af = c
	goto o
bR:
	dd = c + 2
	goto bS
L:
	ds = 0
	bt = di
	goto I
bW:
	dh = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(dh)
	di = dh
	goto L
bV:
	dg = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(dg)
	di = dg
	goto L
bT:
	de = 2
	goto bU
K:
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	switch O + 2 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2, 3:
		goto bZ
	default:
		h = e
		i = f
		j = c
		goto a
	case 5:
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	h = e
	i = f
	j = c
	goto a
bZ:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
bY:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ap)
	h = e
	i = f
	j = c
	goto a
bX:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	h = e
	i = f
	j = c
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	h = e
	i = f
	j = c
	goto a
bO:
	gp = m.G0
	y = gp - 32
	m.G0 = y
	A = J & 9223372036854775807
	if uint64(A+-4899634919602388992) <= uint64(A+-4323737117252386816) {
		goto b0
	}
	ci = int64(uint64(p)>>60) | A<<4
	e5 = p & 1152921504606846975
	if uint64(e5) <= 576460752303423488 {
		goto b1
	}
	w = ci + 4611686018427387905
b:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_reinterpret_i64(w | J&int64(-9223372036854775807-1))
	h = e
	i = f
	j = c
	goto a
bN:
	gn = m.G0
	x = gn - 32
	m.G0 = x
	v = J & 9223372036854775807
	if uint64(v+-4647433340469641216) <= uint64(v+-4575938696385134592) {
		goto b2
	}
	bs = base.I32_wrap_i64(int64(uint64(v) >> 25))
	cg = v & 33554431
	eY = 16777216
	if cg == eY {
		goto b3
	}
	dj = base.B2i32(uint64(eY) < uint64(cg))
b4:
	if dj == 0 {
		goto b5
	}
	t = bs + 1073741825
c:
	m.G0 = x + 32
	*(*float32)(unsafe.Add(a, uint32(d))) = base.F32_reinterpret_i32(t | base.I32_wrap_i64(int64(uint64(J)>>32))&-2147483648)
	h = e
	i = f
	j = c
	goto a
b2:
	eZ = 9223090561878065152
	if v == eZ {
		goto b6
	}
	dl = base.B2i32(uint64(eZ) < uint64(v))
b7:
	if dl != 0 {
		goto b8
	}
	if uint64(v) <= 4647433340469641215 {
		goto b9
	}
	t = 2139095040
	goto c
b5:
	dk = bs + 1073741824
	if p|(cg^16777216) != 0 {
		t = dk
		goto c
	}
	t = dk + bs&1
	goto c
b3:
	dj = base.B2i32(p != 0)
	goto b4
b8:
	t = base.I32_wrap_i64(int64(uint64(v)>>25))&4194303 | 2143289344
	goto c
b6:
	dl = base.B2i32(p != 0)
	goto b7
b9:
	dm = base.I32_wrap_i64(int64(uint64(v) >> 48))
	dn = 16257 - dm
	if !(uint32(dn) <= 112) {
		t = 0
		goto c
	}
	e0 = J&281474976710655 | 281474976710656
	Fn1925(m, x+16, p, e0, (dm+-1)&127)
	a = m.M
	Fn1924(m, x, p, e0, dn)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ay = base.I32_wrap_i64(int64(uint64(e1) >> 25))
	he = *(*int64)(unsafe.Add(a, uint32(x)))
	hf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	hg = *(*int64)(unsafe.Add(a, uint32(x)+24))
	e2 = 0
	e3 = he | base.I64_extend_i32_u(base.B2i32(hf|hg != e2))
	ch = e1 & 33554431
	e4 = 16777216
	if ch == e4 {
		goto ca
	}
	do = base.B2i32(uint64(ch) < uint64(e4))
cb:
	if do == 0 {
		t = ay + 1
		goto c
	}
	if e3|(ch^16777216) != 0 {
		t = ay
		goto c
	}
	t = ay&1 + ay
	goto c
ca:
	do = base.B2i32(e3 == e2)
	goto cb
b0:
	e7 = 9223090561878065152
	if A == e7 {
		goto cc
	}
	dp = base.B2i32(uint64(e7) < uint64(A))
cd:
	if dp != 0 {
		goto ce
	}
	if uint64(A) <= 4899634919602388991 {
		goto cf
	}
	w = 9218868437227405312
	goto b
b1:
	e6 = ci + 4611686018427387904
	if e5 != 576460752303423488 {
		w = e6
		goto b
	}
	w = e6 + ci&1
	goto b
ce:
	w = (int64(uint64(p)>>60)|A<<4)&2251799813685247 | 9221120237041090560
	goto b
cc:
	dp = base.B2i32(p != 0)
	goto cd
cf:
	dq = base.I32_wrap_i64(int64(uint64(A) >> 48))
	dr = 15361 - dq
	if !(uint32(dr) <= 112) {
		w = 0
		goto b
	}
	e8 = J&281474976710655 | 281474976710656
	Fn1925(m, y+16, p, e8, (dq+-1)&127)
	a = m.M
	Fn1924(m, y, p, e8, dr)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(y)))
	hh = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aM = int64(uint64(e9)>>60) | hh<<4
	hi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	hj = *(*int64)(unsafe.Add(a, uint32(y)+24))
	fa = e9&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(hi|hj != 0))
	if !(uint64(fa) < 576460752303423489) {
		w = aM + 1
		goto b
	}
	if fa != 576460752303423488 {
		w = aM
		goto b
	}
	w = aM&1 + aM
	goto b
bK:
	dt = 1
	q = q + dt
	bu = dt
	goto J
l:
	*(*uint8)(unsafe.Add(a, uint32(b+32+aC)+1)) = uint8(bt)
	q = aB
	bu = 0
	goto J
bL:
	du = 45
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aA == 0 {
		aB = q
		aC = du
		goto l
	}
	if aA == 93 {
		aB = q
		aC = du
		goto l
	}
	dv = q + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if uint32(dw) < uint32(aA) {
		goto cg
	}
	dz = aA
ch:
	aB = dv
	aC = dz
	goto l
cg:
	bv = dw
ci:
	*(*uint8)(unsafe.Add(a, uint32(cp|1+bv))) = uint8(bt)
	dx = bv + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32(dx) < uint32(dy) {
		bv = dx
		goto ci
	}
	dz = dy
	goto ch
bw:
	P = 31
	goto bx
m:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ho < 0 {
		en = el
		goto cj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	en = em
cj:
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fr = hp + base.I64_extend_i32_s(en-gS)
	if fr == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if gq|base.B2i32(fr == ao) == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if n == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
ck:
	if s == 99 {
		h = u
		i = r
		j = af
		goto a
	}
	if r == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(r+am<<2))) = 0
cl:
	if u != 0 {
		goto cm
	}
	h = 0
	i = r
	j = af
	goto a
by:
	if n == 0 {
		goto cn
	}
	bJ = Fn384(m, P+16, 4)
	a = m.M
	if bJ == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = base.I64_extend_i32_u(P)<<5 | 4
	bK = bJ + 16
cp:
	if bK == 0 {
		goto u
	}
	d1 = 0
	S = bK
	bL = P
cq:
	aG = d1
cr:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bM == gD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bR = gE
ct:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bR+1))))
	if gH != 0 {
		goto cu
	}
	am = aG
	aJ = S
	u = S
	r = 0
	goto m
bA:
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 48
	bx = gr
	goto bB
bF:
	dY = 0
	dZ = b + 304
	if dZ != 0 {
		goto cv
	}
	d0 = 1
cw:
	if d0 != 0 {
		am = Q
		aJ = z
		u = dY
		r = z
		goto m
	}
	eo = dY
	goto v
bD:
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cj = hk + base.I64_extend_i32_s(dD-dE)
	fb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fb == 0 {
		goto cx
	}
	if fb <= cj {
		bB = dD
		dF = dE
		goto cy
	}
cx:
	bA = Fn1133(m, l0)
	a = m.M
	if -1 < bA {
		goto cz
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = gu
	dF = gv
cy:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cj + base.I64_extend_i32_s(dF-bB)
	dH = -1
cA:
	bE = dH
	goto bE
cz:
	fc = cj + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fd == 0 {
		bD = bC
		goto M
	}
	fe = fd - fc
	if base.I64_extend_i32_s(bC-ag) <= fe {
		bD = bC
		goto M
	}
	bD = ag + base.I32_wrap_i64(fe)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bD
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fc + base.I64_extend_i32_s(dG-ag)
	if uint32(dG) < uint32(ag) {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(ag+-1))) = uint8(bA)
cB:
	dH = bA
	goto cA
bG:
	ah = dI
	goto bH
N:
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	D = -2
	goto i
O:
	D = dT
	goto i
k:
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 25
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	dT = -1
	goto O
bI:
	if aD == 0 {
		goto cC
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dO = int32(uint32(dN) >> 3)
	if 7 < uint32(dO+-16|(aD>>26+dO)) {
		goto k
	}
	aE = 0
	dP = aD
	dQ = dN
	bI = b + 28
cD:
	aF = dQ&255 + -128 | dP<<6
	if aF < 0 {
		goto cE
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if R == dR {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
cF:
	D = 1 - aE
	goto i
cC:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	bH = base.I32_extend8_s(bG)
	if bH < 0 {
		goto cG
	}
	if R == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
cH:
	D = base.B2i32(bH != 0)
	goto i
cG:
	dJ = *(*int32)(unsafe.Add(a, _consts[131]))
	if dJ != 0 {
		dL = dJ
		goto cI
	}
	dK = 33729988
	*(*int32)(unsafe.Add(a, _consts[131])) = dK
	dL = dK
cI:
	gx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gx != 0 {
		goto cJ
	}
	if R == 0 {
		dT = 1
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH & 57343
	D = 1
	goto i
cJ:
	dM = bG + -194
	if 50 < uint32(dM) {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[132])))
	dU = gy
	goto N
cE:
	if aE == 0 {
		dU = aF
		goto N
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	if dS < -64 {
		aE = aE + -1
		dP = aF
		dQ = dS
		bI = bI + 1
		goto cD
	}
	goto k
cv:
	gB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = base.B2i32(gB == 0)
	goto cw
cn:
	if d == 0 {
		goto P
	}
	aH = 0
cK:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bT == gI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT + 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bY = gJ
cM:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bY+1))))
	if gM != 0 {
		goto cN
	}
	am = aH
	aJ = d
	u = d
	r = 0
	goto m
co:
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 48
	bK = gC
	goto cp
cO:
	E = 1
	F = S
	G = 0
	goto e
cP:
	d7 = 1
	d8 = bL<<(uint(d7)%32) | d7
	d9 = Fn386(m, S, d8)
	a = m.M
	if d9 != 0 {
		d1 = bS
		S = d9
		bL = d8
		goto cq
	}
	goto cO
cs:
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = hl + base.I64_extend_i32_s(d2-d3)
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ff == 0 {
		goto cQ
	}
	if ff <= ck {
		bO = d2
		d4 = d3
		goto cR
	}
cQ:
	bN = Fn1133(m, l0)
	a = m.M
	if -1 < bN {
		goto cS
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bO = gF
	d4 = gG
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ck + base.I64_extend_i32_s(d4-bO)
	d6 = -1
cT:
	bR = d6
	goto ct
cS:
	fg = ck + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fh == 0 {
		bQ = bP
		goto Q
	}
	fi = fh - fg
	if base.I64_extend_i32_s(bP-aj) <= fi {
		bQ = bP
		goto Q
	}
	bQ = aj + base.I32_wrap_i64(fi)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bQ
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fg + base.I64_extend_i32_s(d5-aj)
	if uint32(d5) < uint32(aj) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aj+-1))) = uint8(bN)
cU:
	d6 = bN
	goto cT
cu:
	*(*uint8)(unsafe.Add(a, uint32(S+aG))) = uint8(bR)
	bS = aG + 1
	if bL != bS {
		aG = bS
		goto cr
	}
	goto cP
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bZ == gN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ek = gO
cW:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+ek+1))))
	if gR != 0 {
		goto P
	}
	aI = 0
	am = aI
	aJ = aI
	u = aI
	r = aI
	goto m
cL:
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cl = hm + base.I64_extend_i32_s(ea-eb)
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fj == 0 {
		goto cX
	}
	if fj <= cl {
		bV = ea
		ec = eb
		goto cY
	}
cX:
	bU = Fn1133(m, l0)
	a = m.M
	if -1 < bU {
		goto cZ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bV = gK
	ec = gL
cY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cl + base.I64_extend_i32_s(ec-bV)
	ee = -1
c0:
	bY = ee
	goto cM
cZ:
	fk = cl + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fl == 0 {
		bX = bW
		goto R
	}
	fm = fl - fk
	if base.I64_extend_i32_s(bW-ak) <= fm {
		bX = bW
		goto R
	}
	bX = ak + base.I32_wrap_i64(fm)
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bX
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fk + base.I64_extend_i32_s(ed-ak)
	if uint32(ed) < uint32(ak) {
		goto c1
	}
	*(*uint8)(unsafe.Add(a, uint32(ak+-1))) = uint8(bU)
c1:
	ee = bU
	goto c0
cN:
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(bY)
	aH = aH + 1
	goto cK
cV:
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cm = hn + base.I64_extend_i32_s(ef-eg)
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fn == 0 {
		goto c2
	}
	if fn <= cm {
		b1 = ef
		eh = eg
		goto c3
	}
c2:
	b0 = Fn1133(m, l0)
	a = m.M
	if -1 < b0 {
		goto c4
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b1 = gP
	eh = gQ
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cm + base.I64_extend_i32_s(eh-b1)
	ej = -1
c5:
	ek = ej
	goto cW
c4:
	fo = cm + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fp == 0 {
		b3 = b2
		goto S
	}
	fq = fp - fo
	if base.I64_extend_i32_s(b2-al) <= fq {
		b3 = b2
		goto S
	}
	b3 = al + base.I32_wrap_i64(fq)
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b3
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fo + base.I64_extend_i32_s(ei-al)
	if uint32(ei) < uint32(al) {
		goto c6
	}
	*(*uint8)(unsafe.Add(a, uint32(al+-1))) = uint8(b0)
c6:
	ej = b0
	goto c5
cm:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(u+am))) = uint8(gT)
	h = u
	i = r
	j = af
	goto a
ah:
	eq = k
	goto ai
s:
	goto ae
ad:
	eu = 16
	ev = 32 - base.I32_clz(int32(uint32(b8+65543)>>(uint(eu)%32))+-1)
	ew = ev & 65535 << 2
	gX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ev)&65535)%64))<<(uint(eu)%32)+-4))) = gX
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[133]))) = aK
	goto s
t:
	goto ag
af:
	eA = 16
	eB = 32 - base.I32_clz(int32(uint32(b9+65543)>>(uint(eA)%32))+-1)
	eC = eB & 65535 << 2
	gZ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eB)&65535)%64))<<(uint(eA)%32)+-4))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[133]))) = aL
	goto t
}
