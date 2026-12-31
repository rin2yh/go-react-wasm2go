package p27

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p26"
	"math"
	"unsafe"
)

func Fn17(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn78(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, b, bd, be, p, A, n, bf, bg, bh, S, bi, bj, bk, bl, T int32
	var bm, B, bn, bo, bp, r, bq, br, bs, U, V, W, C, s, bt, bu int32
	var bv, j, o, X, bw, Y, bx, D, Z, aa, by, bz, ab, ac, bA, ad int32
	var bB, E, ae, af, bC, ag, ah, bD, ai, bE, F, aj, ak, bF, al, bG int32
	var bH, G, H, I, am, an, ao, J, t, bI, bJ, bK, q, u, ap, bL int32
	var aq, bM, K, ar, as, bN, bO, at, bP, bQ, bR int32
	var v, k, bS, L, au, bT, bU, av, l, bV, N, aw, bW, bX, O, bY int64
	var bZ, ax, b0, b1, P, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var ay, az, aA, aB, aC, w, aD, cd, ce, aE, aF, aG, aH, aI, x, aJ int64
	var cf, cg, aK, aL, aM, aN, aO, y, aP, d, aQ, aR, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aS, aT, aU, aV, aW int64
	var aX, aY, z, aZ, i, a0, a1, a2, cw, a3, a4, c, cx, cy int64
	var cz, cA, a5, cB, a6, cC, a7, cD, Q, a8, a9, ba, bb, R, cE, cF float64
	var cG, e, f, g, cH, h float64
	bc = m.G0
	b = bc - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bd-(b+720)) < 131073 {
		goto j
	}
	Fn390(m, b+720)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*float64)(unsafe.Add(a, uint32(l6)))
	A = base.I32_trunc_sat_f64_u(cz)
	n = p + A
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bf) < 3 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bg) < 3 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = *(*int64)(unsafe.Add(a, uint32(p+bh)+16))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
l:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bj) < 3 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bk) < 3 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	l = *(*int64)(unsafe.Add(a, uint32(p+bl)+16))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto A
	}
	O = 1
	Q = base.F64_reinterpret_i64(l)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = Q
B:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ax+-1) {
		goto C
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto n
	}
c:
	am = 72
	an = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[2]))))
	J = an * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if uint32(bI) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3]))) = t + ao
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(t)>>4)))) = uint8(am)
	q = t
E:
	u = p + q
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aS = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	ap = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(ap)))
	aU = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto e
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	aW = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aW) {
		goto G
	}
	aX = aW
H:
	z = aX
o:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bO + q
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	if z == 0 {
		goto I
	}
	aZ = z
J:
	*(*int64)(unsafe.Add(a, uint32(at+bN)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	a0 = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(q)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	cw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	Fn75(m, b+672, b+128, b+112, b+96, b+80)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a4
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn471(m, b+544, b+64, b+48, b+32, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	Fn1756(m, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
	goto B
p:
	if base.I32_wrap_i64(av) != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto k
	}
	goto l
d:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(A)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	bT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	Fn1040(m, b+672, b+416, 2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+680)))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+672))
	av = bU
	a6 = cB
	goto p
z:
	if k&4398046511104 == 0 {
		goto K
	}
	S = b + 672
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+680)))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+672))
	L = bS
	a5 = cA
L:
	if base.I32_wrap_i64(L) != 0 {
		av = L
		a6 = a5
		goto p
	}
	goto d
K:
	L = int64(uint64(k)>>43) & 255
	a5 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto L
b:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(A)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	bW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	Fn1040(m, b+672, b+400, 2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+672))
	O = bX
	Q = cD
	goto m
A:
	if l&4398046511104 == 0 {
		goto M
	}
	T = b + 672
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+672))
	N = bV
	a7 = cC
N:
	if base.I32_wrap_i64(N) != 0 {
		O = N
		Q = a7
		goto m
	}
	goto b
M:
	N = int64(uint64(l)>>43) & 255
	a7 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto N
n:
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	Fn1867(m, b+688, b+368, 71016, 1077888)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if b4 != 1 {
		goto O
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(cE, float64(1)) != 0 {
		goto q
	}
O:
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	Fn1867(m, b+672, b+352, 71016, 1077960)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if b7 != 1 {
		goto P
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(cF, float64(9)) != 0 {
		goto q
	}
P:
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn1867(m, b+672, b+336, 71016, 1078032)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if ca != 1 {
		goto c
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(cG, float64(11)) != 0 {
		goto c
	}
q:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	V = 72
	W = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[2]))))
	C = U * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bt) <= uint32(s) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = s + W
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(s)>>4)))) = uint8(V)
	j = s
R:
	o = p + j
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	X = b + 320
	e = *(*float64)(unsafe.Add(a, uint32(X)))
	ay = *(*int64)(unsafe.Add(a, uint32(X)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto f
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto S
	}
	aA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aA) {
		goto T
	}
	aB = aA
U:
	w = aB
r:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bz + j
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	if w == 0 {
		goto V
	}
	aD = w
W:
	*(*int64)(unsafe.Add(a, uint32(ab+by)+16)) = aD
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ce
	ac = b + 304
	f = *(*float64)(unsafe.Add(a, uint32(ac)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	aF = aE + -1
	if 3 < uint64(aF) {
		goto g
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto X
	}
	aG = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aG) {
		goto Y
	}
	aH = aG
Z:
	x = aH
s:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = bC + j
	*(*int32)(unsafe.Add(a, uint32(ag))) = 2
	if x == 0 {
		goto aa
	}
	aJ = x
ab:
	*(*int64)(unsafe.Add(a, uint32(ag+8)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = -2190227162529792
	cf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ah = b + 288
	g = *(*float64)(unsafe.Add(a, uint32(ah)))
	aK = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto h
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ac
	}
	aM = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aM) {
		goto ad
	}
	aN = aM
ae:
	y = aN
t:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	al = bF + j
	*(*int32)(unsafe.Add(a, uint32(al))) = 4
	if y == 0 {
		goto af
	}
	aP = y
ag:
	*(*int64)(unsafe.Add(a, uint32(al+24)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(o))) = 4
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	aQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	cl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cl
	Fn77(m, b+672, l1, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cn
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH == 0 {
		goto ah
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	G = b + 176
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H < 6 {
		goto u
	}
	if H&2147483519 == 67 {
		goto u
	}
	cH = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cH) != 0) != 0 {
		I = G
		goto ai
	}
u:
	I = b + 160
ai:
	cs = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
aj:
	m.G0 = b + 2768
	return
C:
	if ax == 0 {
		goto c
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	B = b + 384
	P = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if P != 1 {
		goto ak
	}
	ba = *(*float64)(unsafe.Add(a, uint32(B)))
	bb = float64(0)
	r = base.F64_gt(ba, bb) | base.F64_lt(ba, bb)
i:
	if r == 0 {
		goto c
	}
	goto n
ak:
	R = *(*float64)(unsafe.Add(a, uint32(B)))
	if P&-129 == 67 {
		bn = 0
		bo = *(*int32)(unsafe.Add(a, _consts[0]))
		bp = *(*int32)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(R))))
		r = base.B2i32(bp != bn)
		goto i
	}
	if P == 4 {
		r = base.F64_ne(R, float64(0))
		goto i
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto i
Q:
	bv = Fn1760(m, W, V)
	a = m.M
	j = bv
	goto R
f:
	w = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto r
S:
	if base.F64_ge(e, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
al:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
am:
	w = base.I64_extend_i32_u(aa) | -2212217395085312
	goto r
T:
	aB = 9221120237041090560
	goto U
v:
	bw = 0
	Y = Fn1738(m, bw, 4)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	D = Y + bx
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(e, float64(0))
	if uint64(aC) < 4294967296 {
		goto an
	}
	Z = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	aa = Y
	goto am
an:
	Z = 1
	goto ao
V:
	aD = -2243003720663040
	goto W
g:
	x = aE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
X:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
ap:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aq:
	x = base.I64_extend_i32_u(af) | -2212217395085312
	goto s
Y:
	aH = 9221120237041090560
	goto Z
w:
	bA = 0
	ad = Fn1738(m, bA, 4)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ad + bB
	aI = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(f, float64(0))
	if uint64(aI) < 4294967296 {
		goto ar
	}
	ae = 2
as:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ae
	af = ad
	goto aq
ar:
	ae = 1
	goto as
aa:
	aJ = -2243003720663040
	goto ab
h:
	y = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
ac:
	if base.F64_ge(g, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
at:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	ak = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
au:
	y = base.I64_extend_i32_u(ak) | -2212217395085312
	goto t
ad:
	aN = 9221120237041090560
	goto ae
x:
	bD = 0
	ai = Fn1738(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ai + bE
	aO = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(g, float64(0))
	if uint64(aO) < 4294967296 {
		goto av
	}
	aj = 2
aw:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aj
	ak = ai
	goto au
av:
	aj = 1
	goto aw
af:
	aP = -2243003720663040
	goto ag
ah:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	goto aj
D:
	bK = Fn1760(m, ao, am)
	a = m.M
	q = bK
	goto E
e:
	z = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto o
F:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
ax:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	as = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ay:
	z = base.I64_extend_i32_u(as) | -2212217395085312
	goto o
G:
	aX = 9221120237041090560
	goto H
y:
	bL = 0
	aq = Fn1738(m, bL, 4)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aq + bM
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(h, float64(0))
	if uint64(aY) < 4294967296 {
		goto az
	}
	ar = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ar
	as = aq
	goto ay
az:
	ar = 1
	goto aA
I:
	aZ = -2243003720663040
	goto J
}
func Fn161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var L, b, N, O, d, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, i, ag, ah, j, ai, aj, ak, al, k, am int32
	var an, ao, e, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, l, aF, aG int32
	var c, n, aH, r, aI, aJ, s, aK, aL, t, u, aM, aN, v, aO, aP int64
	var w, aQ, aR, x, aS, aT, y, aU, aV, aW, aX, aY, aZ, a0, f, a1 int64
	var a2, z, a3, A, a4, B, C, a5, a6, a7, a8, a9, ba, D, E, bb int64
	var bc, o, bd, F, be, bf, bg, bh, bi, bj, bk, bl, bm, p, g, G int64
	var H, bn, bo, bp, bq, br, bs, I, bt, bu, J int64
	var K, bv, bw, bx, by, bz, bA, bB, bC, bD, q, h float64
	L = m.G0
	b = L - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(N-(b+656)) < 131073 {
		goto g
	}
	Fn390(m, b+656)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	c = 0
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
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n&-129 != 67 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(K)
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if P != d {
		goto k
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = Q
k:
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	if R != d {
		goto l
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = S
l:
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	if T != d {
		goto m
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = U
m:
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	if V != d {
		goto n
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = W
n:
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	if X != d {
		goto o
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = Y
o:
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
	if Z != d {
		goto p
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = aa
p:
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	if ab != d {
		goto q
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ac
q:
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	if ad != d {
		goto h
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ae
h:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	Fn1867(m, b+624, b+384, 84384, 1150176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if i < 6 {
		goto b
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bv) == 0) != 0 {
		goto b
	}
	if i|128 == 195 {
		goto b
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	s = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	Fn795(m, b+608, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
r:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = 4680534687779651584
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	Fn740(m, b+592, b+336, b+320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if j < 6 {
		goto c
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bw) == 0) != 0 {
		goto c
	}
	if j|128 == 195 {
		goto c
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	w = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	Fn795(m, b+576, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
s:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	y = 4680536337047093248
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	Fn740(m, b+560, b+272, b+256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aU != 1 {
		goto i
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aV != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	bx = *(*float64)(unsafe.Add(a, uint32(b)+560))
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(bx, by)
t:
	if base.F64_gt(l3, float64(0)) != 0 {
		goto u
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = bz
	g = a0
v:
	if g&-129 != 67 {
		goto j
	}
	e = base.I32_trunc_sat_f64_u(h)
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	if ap != e {
		goto w
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aq
w:
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	if ar != e {
		goto x
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = as
x:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	if at != e {
		goto y
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = au
y:
	av = *(*int32)(unsafe.Add(a, _consts[14]))
	if av != e {
		goto z
	}
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = aw
z:
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
	if ax != e {
		goto A
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ay
A:
	az = *(*int32)(unsafe.Add(a, _consts[18]))
	if az != e {
		goto B
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = aA
B:
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	if aB != e {
		goto C
	}
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = aC
C:
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	if aD != e {
		goto j
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = aE
j:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	l = base.I32_wrap_i64(g)
	if l < 6 {
		goto d
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(h) == 0)&base.B2i32(l == 7) != 0 {
		goto d
	}
	if l|128 == 195 {
		goto d
	}
	G = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn795(m, b+480, b+48, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
D:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	bt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	J = 4680534687779651584
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn740(m, l0, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		m.G0 = b + 2704
		return
	}
a:
	return
b:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	goto r
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aR
	goto s
i:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	Fn1037(m, l1, b+240, b+224)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto t
u:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = l3
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a2
	z = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn703(m, b+480, b+208, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	k = base.I32_wrap_i64(A)
	if k < 6 {
		goto e
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bA) == 0) != 0 {
		goto e
	}
	if k|128 == 195 {
		goto e
	}
	B = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn795(m, b+480, b+176, b+160)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a8
E:
	D = 4679374153256534016
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	Fn740(m, b+480, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	bd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	F = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if F&4294967167 != 67 {
		goto F
	}
	if o&4294967167 != 67 {
		goto f
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	Fn1843(m, b+480, b+80, b+64)
	a = m.M
G:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+480))
	q = bD
	p = bm
H:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l1))) = q
	h = q
	g = p
	goto v
e:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	goto E
f:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	Fn845(m, b+480, b+112, b+96)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto G
F:
	if F != 1 {
		goto f
	}
	if o != 1 {
		goto f
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+560))
	q = base.F64_add(bB, bC)
	p = 1
	goto H
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
	goto D
}
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, o, j, q, N, O, P, Q, R, r, S, T int32
	var U, V, W, s, X, Y, Z, t, u, aa, ab, ac, ad, ae, v, af int32
	var ag, ah, ai, aj, ak, al, am, an, w, ao, ap, aq, ar, as, x, at int32
	var au, y, av, z, A, aw, ax int32
	var c, B, ay, az, aA, aB, d, aC, aD, aE, aF, aG, k, e, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, C, D, aP, aQ, aR, aS, f, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, g, a9, ba int64
	var bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, i, bl, bm, E int64
	var p, F, bn, l, G, H, bo, bp, n float64
	I = m.G0
	b = I - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(J-(b+832)) < 131073 {
		goto g
	}
	Fn390(m, b+832)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	o = L + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1056)))
	p = *(*float64)(unsafe.Add(a, uint32(o)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = base.I64_extend_i32_u(j)
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	if j != 1 {
		goto m
	}
	if B != 1 {
		goto b
	}
	if base.F64_ne(p, F) != 0 {
		goto b
	}
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2880
	return
a:
	return
b:
	if j != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		goto h
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = Fn1738(m, O, 6)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Q + R
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 178
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn167(m, b+736, b+48, l1, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = bn
	i = aG
e:
	*(*uint8)(unsafe.Add(a, uint32(o)+1056)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(o)+1048)) = n
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	au = 0
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	if y == au {
		goto i
	}
	if uint32(l1) < uint32(y) {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	z = int32(uint32(l1) >> 5)
	A = av + z&134217472 + z&224
	bl = *(*int64)(unsafe.Add(a, uint32(A)))
	bm = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bm^-1) == 0 {
		goto i
	}
n:
	aw = *(*int32)(unsafe.Add(a, _consts[27]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(l1)>>9)))) = uint8(ax)
i:
	goto d
m:
	q = base.I32_wrap_i64(B)
	if j&127 != 67 {
		goto o
	}
	if q&-129 == 67 {
		goto p
	}
o:
	if j != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(p) != base.I32_trunc_sat_f64_u(F) {
		goto b
	}
	goto d
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	N = Fn1850(m, b+512, b+496)
	a = m.M
	if N != 0 {
		goto d
	}
	goto b
h:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if k != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto j
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	V = Fn1738(m, T, 6)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	s = V + W
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 177
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	aH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	Fn166(m, b+736, b+112, l1, b+96, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = l
	i = k
	goto e
j:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	Fn1867(m, b+768, b+480, 94032, 1156656)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	Fn1867(m, b+752, b+464, 94032, 1156728)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+768))
	C = *(*int64)(unsafe.Add(a, uint32(b)+760))
	H = *(*float64)(unsafe.Add(a, uint32(b)+752))
	D = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if D != 1 {
		goto q
	}
	if C != 1 {
		goto c
	}
	if base.F64_ne(G, H) != 0 {
		goto c
	}
k:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = Fn1738(m, ab, 6)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ad + ae
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 176
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	Fn165(m, b+624, b+416, l1, b+400, b+384, b+368, b+352)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = l
	i = k
	goto e
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	Fn1867(m, b+720, b+336, 94032, 1157376)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn1867(m, b+704, b+320, 94032, 1157448)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if a3 != 1 {
		goto l
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if a4 != 1 {
		goto l
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_gt(bo, bp) != 0 {
		goto f
	}
r:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	ar = Fn1738(m, ap, 6)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ar + as
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 180
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	bf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	Fn169(m, b+624, b+272, l1, b+256, b+240, b+224, b+208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l
	i = k
	goto e
q:
	t = base.I32_wrap_i64(C)
	u = base.I32_wrap_i64(D)
	if u&-129 != 67 {
		goto s
	}
	if t&-129 == 67 {
		goto t
	}
s:
	if u != t {
		goto c
	}
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto k
	}
	goto c
t:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	aa = Fn1850(m, b+448, b+432)
	a = m.M
	if aa == 0 {
		goto c
	}
	goto k
f:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	am = Fn1738(m, ak, 6)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	w = am + an
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(w))) = al + 179
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	Fn168(m, b+624, b+192, l1, b+176, b+160, b+144, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = l
	i = k
	goto e
l:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	ai = Fn1862(m, b+304, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 1 {
		goto r
	}
	goto f
	goto f
}
func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, y, z, al, am, an, ao, ap, aq, ar, n, f, as, at, c int32
	var A, o, au, av, aw, B, C, D, E, p, ax, q, r, ay, az, aA int32
	var aB, aC, aD, h, aE, F, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, G, H, aR, aS, I, s, t, i, J, aT, aU, K, aV, L int32
	var aW, N, O, P, aX, aY, aZ, a0, a1, Q, a2, R, S, u, j, a3 int32
	var a4, a5, a6, k, a7, a8, l, T, U, V, a9, ba, bb, W, X, v int32
	var Y, Z, bc, w, bd int32
	var g, be, bf, bg, aa, ab, bh, bi, bj, bk, x, bl, bm, bn, ac, d int64
	var ad, ae, bo, bp, bq, br, bs, af, ag, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ah int64
	var ca, cb, cc, cd, ce, ai, cf, cg, e, aj, ch, ci float64
	_, _, _, _, _ = aQ, aS, aT, aY, a0
	ak = m.G0
	b = ak - 2704
	m.G0 = b
	y = -1
	z = 0
n:
	if y == 1 {
		P = z
		goto f
	}
	if 33030144 <= uint32(b+608) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(al-(b+608)) < 131073 {
		goto g
	}
	Fn390(m, b+608)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	Fn1867(m, b+528, b+376, 68192, 1250616)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bg != 1 {
		goto h
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_ne(ca, float64(12)) != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao != 0 {
		goto o
	}
	Fn1758(m, 42, 67216)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	m.G0 = b + 2704
	return
b:
	goto q
a:
	bb = int32(m.ExcTag)
	b9 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bb == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
f:
	if P != 0 {
		goto t
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	Fn249(m, b+432, l1, b+24, b+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aZ + -1
	goto b
h:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	Fn1867(m, b+464, b+168, 68192, 1250904)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bI != 1 {
		goto u
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(ch, float64(13)) != 0 {
		goto b
	}
u:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	Fn1867(m, b+592, b+152, 82280, 1250976)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if aM != 7 {
		goto b
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(ci) != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN != 0 {
		goto v
	}
	Fn1758(m, 42, 67216)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto p
o:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	ab = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	Fn529(m, b+512, b+360, 68192, b+344, 1250688, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	Fn1867(m, b+592, b+328, 93728, 1250760)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = x
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bl
	cb = *(*float64)(unsafe.Add(a, uint32(b)+592))
	n = base.I32_wrap_i64(x)
	if n != 33 {
		goto w
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	f = b + 2672
	as = 0
	at = m.G0
	c = at - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(b+312)))
	o = A + base.I32_trunc_sat_f64_u(cc)
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if au == as {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if av != 0 {
		goto y
	}
x:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
c:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	bo = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bo
	B = base.I32_wrap_i64(ae)
	if B == 33 {
		goto z
	}
	if B != 6 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
i:
	m.G0 = c + 48
	br = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	C = b + 296
	D = 7664
	E = 6
	af = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if af&-129 == 67 {
		goto B
	}
	h = 0
d:
	if h != 0 {
		goto j
	}
	e = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = e
	aj = float64(0)
	if base.F64_gt(e, aj)|base.F64_lt(e, aj) != 1 {
		goto C
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	Fn231(m, l2, l1, b+248)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
C:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	Fn1867(m, b+560, b+232, 98056, 1250832)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	Fn1159(m, b+480, b+216, b+200, b+184)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
j:
	if x&4294967295 != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(cb) != 0 {
		goto k
	}
	e = float64(0)
	goto e
w:
	ai = float64(0)
	if uint32(n&-5) < 3 {
		e = ai
		goto e
	}
	if n&-129 == 67 {
		e = ai
		goto e
	}
	goto j
y:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(A+aw)))
	if d == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto i
z:
	bp = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bq
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	cd = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cd))
	goto i
B:
	ce = *(*float64)(unsafe.Add(a, uint32(C)))
	p = base.I32_trunc_sat_f64_u(ce)
	if D == p {
		h = 1
		goto d
	}
	ax = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + p
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if ay != E {
		goto D
	}
	if af == 195 {
		goto E
	}
	az = Fn1848(m, D, p, E)
	a = m.M
	h = az
	goto d
D:
	h = ax
	goto d
E:
	aA = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	aC = *(*int32)(unsafe.Add(a, uint32(r+6)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	h = base.B2i32(aA == aB) & base.B2i32(aC == aD)
	goto d
k:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aE + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(F)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ag
	cf = *(*float64)(unsafe.Add(a, uint32(F)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = cf
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	Fn1160(m, b+2656, b+280, b+264)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	e = base.F64_convert_i32_u(base.B2i32(aG == 2) & base.B2i32(base.I32_trunc_sat_f64_u(cg) == 1))
	goto e
v:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	Fn529(m, b+448, b+136, 82280, b+120, 1251048, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 0
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = H
	bP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	aR = *(*int32)(unsafe.Add(a, _consts[31]))
	if G < aR {
		L = H
		goto l
	}
	aS = 0
	I = *(*int32)(unsafe.Add(a, _consts[28]))
	s = *(*int32)(unsafe.Add(a, _consts[31]))
	if I <= s {
		J = s
		goto F
	}
	t = s
G:
	if t != 0 {
		goto H
	}
	i = 8
I:
	if i < I {
		t = i
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = i
	J = i
F:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	K = Fn386(m, aU, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = K
	if K != 0 {
		goto J
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	N = aW + L*164 + -164
	O = b + 396
	if O == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 0
	goto f
J:
	aV = *(*int32)(unsafe.Add(a, _consts[28]))
	L = aV
	goto l
H:
	i = t << 1
	goto I
K:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = a1 + -1
	bV = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	Q = b + 576
	a2 = 2
	R = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	u = R * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(a3) <= uint32(j) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = j + S
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = 7
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(j)>>4)))) = uint8(a5)
	k = j
M:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(k)
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = a8 + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(a2)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	T = k + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto N
	}
	V = U
O:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	Fn209(m, b+416, l1, b+104, b+88, b+72)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	Fn247(m, b+400, l1, b+56, b+40)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
L:
	a6 = Fn1760(m, S, 7)
	a = m.M
	k = a6
	goto M
N:
	V = T
	goto O
r:
	W = int32(b9)
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = b + 396
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Z == 0 {
		goto m
	}
	if Y == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if bc == Y {
		goto P
	}
	w = 0
Q:
	if w != 0 {
		goto R
	}
	Fn22(m, v, X)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	y = w
	z = X
	goto n
m:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	w = Z
	goto Q
}
func Fn213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, as, b, y, i, j, z, at, au, A, B, r, k, av, aw, ax int32
	var ay, e, az, l, C, D, aA, E, aB, F, G, aC, aD, g, aE, H int32
	var aF, I, J, aG, aH, aI, K, L, aJ, aK, N, s, t, h, O, aL int32
	var aM, P, aN, Q, aO, R, S, c, d, T, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, U, aX, V, W, aY, aZ, a0, a1, a2, X, a3, Y, a4, a5 int32
	var a6, Z, a7, a8, a9, ba, bb, bc, bd, aa, be, ab, ac, u, n, bf int32
	var bg, bh, bi, o, bj, bk, p, ad, ae, af, bl, bm, bn, bo, bp, ag int32
	var ah, v, ai, aj, bq, w, br, bs, bt int32
	var f, ak, al, bu, bv, bw, bx, by, bz, bA, bB, am, bC, bD, bE, bF int64
	var bG, bH, bI, an, bJ, bK, x, bL, ao, bM, bN, bO, bP, bQ, bR, bS int64
	var ap, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, aq int64
	var cd, ce, cf, cg, ch, ar float64
	_, _, _, _, _ = aI, aK, aL, ba, bc
	q = 0
	as = m.G0
	b = as - 2560
	m.G0 = b
	y = -1
	i = q
	j = q
	z = q
m:
	if y == 1 {
		c = i
		d = j
		T = z
		goto d
	}
	if 33030144 <= uint32(b+480) {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(at-(b+480)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = j
	Fn390(m, b+480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = i
	A = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[2]))))
	r = A * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if uint32(av) <= uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = k + B
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = 37
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(k)>>4)))) = uint8(ax)
	e = k
o:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(az+e))) = l1
	l = e + 32
	C = 0
p:
	D = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aA + l
	*(*uint8)(unsafe.Add(a, uint32(E+-16))) = uint8(D)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(E+-24))) = ak
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aB + l
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(F+-8))) = ak
	G = C + 2
	if 2 != G {
		l = l + 32
		C = G
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aC+e)+4)) = 2
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	g = aD + e
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = cd
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(al)
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = g
	aE = 0
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	if H == aE {
		goto b
	}
	if uint32(e) < uint32(H) {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, _consts[26]))
	I = int32(uint32(e) >> 5)
	J = aF + I&134217472 + I&224
	bu = *(*int64)(unsafe.Add(a, uint32(J)))
	bv = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if bu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bv^-1) == 0 {
		goto b
	}
q:
	aG = *(*int32)(unsafe.Add(a, _consts[27]))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(e)>>9)))) = uint8(aH)
b:
	aI = 0
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = L
	aJ = *(*int32)(unsafe.Add(a, _consts[31]))
	if K < aJ {
		Q = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = g
	aK = 0
	N = *(*int32)(unsafe.Add(a, _consts[28]))
	s = *(*int32)(unsafe.Add(a, _consts[31]))
	if N <= s {
		O = s
		goto r
	}
	t = s
s:
	if t != 0 {
		goto t
	}
	h = 8
u:
	if h < N {
		t = h
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = h
	O = h
r:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	P = Fn386(m, aM, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = P
	if P != 0 {
		goto v
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 2560
	return
g:
	goto w
a:
	bp = int32(m.ExcTag)
	cc = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bp == 0 {
		goto x
	}
	m.ExcPending = 1
y:
	return
d:
	if T != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch aP + -11 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	Fn1867(m, b+464, b+168, 80968, 1250328)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 0
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = am
	bC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bC != am {
		goto C
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_gt(ce, float64(0)) != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	Fn1867(m, b+352, b+56, 82280, 1250472)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	bT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	if base.I32_wrap_i64(ap) == 7 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4607182418800017408
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	Fn1867(m, b+416, b+40, 82280, 1250544)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	Fn249(m, b+336, a8, b+24, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
F:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bb + -1
	goto g
n:
	ay = Fn1760(m, B, 37)
	a = m.M
	e = ay
	goto o
f:
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	R = aO + Q*164 + -164
	S = b + 300
	if S == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	c = e
	d = g
	T = 0
	goto d
v:
	aN = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = aN
	goto f
t:
	h = t << 1
	goto u
G:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	b0 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	aa = b + 448
	be = 2
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[2]))))
	u = ab * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(bf) <= uint32(n) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = n + ac
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	bh = 7
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(n)>>4)))) = uint8(bh)
	o = n
I:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(o)
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	p = bk + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(be)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	ad = o + 16
	ae = 2147483647
	if uint32(ad) < uint32(ae) {
		goto J
	}
	af = ae
K:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = af
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b7
	Fn209(m, b+320, bl, b+280, b+264, b+248)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	Fn247(m, b+304, bn, b+232, b+216)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	Fn963(m, b+464, b+200)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	Fn913(m, b+464, b+184)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	Fn1867(m, b+448, b+120, 93728, 1250400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(an)
	cf = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cf
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	aW = 0
	U = *(*int32)(unsafe.Add(a, _consts[25]))
	if U == aW {
		goto c
	}
	if uint32(c) < uint32(U) {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, _consts[26]))
	V = int32(uint32(c) >> 5)
	W = aX + V&134217472 + V&224
	bJ = *(*int64)(unsafe.Add(a, uint32(W)))
	bK = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if bJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bK^-1) == 0 {
		goto c
	}
L:
	aY = *(*int32)(unsafe.Add(a, _consts[27]))
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(c)>>9)))) = uint8(aZ)
c:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	if x == 0 {
		goto M
	}
	if x != 7 {
		goto k
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(cg) != 0 {
		goto k
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	Fn1758(m, 42, 68032)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	aT = Fn1862(m, b+152, b+136)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != -1 {
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[24]))
	X = Fn1738(m, a1, 6)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = X + a3
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 303
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(X)
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn1183(m, b+384, b+104, b+88)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	Fn1181(m, b+368, b+72)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
D:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	ch = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Z = base.I32_trunc_sat_f64_u(ch)
	if Z != 0 {
		goto N
	}
	ar = float64(0)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ar
	if Z == 0 {
		goto F
	}
	goto E
N:
	ar = float64(1)
	goto O
H:
	bi = Fn1760(m, ac, 7)
	a = m.M
	o = bi
	goto I
J:
	af = ad
	goto K
x:
	ag = int32(cc)
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = b + 300
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aj == 0 {
		goto l
	}
	if ai == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if bq == ai {
		goto P
	}
	w = 0
Q:
	if w != 0 {
		br = *(*int32)(unsafe.Add(a, uint32(b)+2556))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+2552))
		y = w
		i = br
		j = bs
		z = ah
		goto m
	}
	Fn22(m, v, ah)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	w = aj
	goto Q
}
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bL, b, bM, bN, z, p, bO, bP, c, V, A, bQ, bR, bS, W, X int32
	var Y, Z, B, bT, C, D, bU, bV, q, aa, ab, bW, bX, ac, bY, bZ int32
	var b0, ad, b1, E, ae, af, b2, ag, b3, F, ah, ai, b4, aj, ak, al int32
	var G, r, b5, b6, b7, e, s, am, b8, an, b9, H, ao, ap, ca, cb int32
	var aq, ar, cc, as, cd, I, at, au, ce, av, aw, cf, ax, cg, J, ay int32
	var az, ch, aA, aB, ci, aC, cj, K, aD, aE, ck, aF, aG, cl, aH, cm int32
	var L, aI, aJ, cn, aK, co, cp, cq, aL, cr, N, aM, aN, cs, aO, ct int32
	var O, aP, aQ, cu, cv int32
	var n, cw, cx, aR, o, aS, aT, cy, cz, cA, cB, cC, aU, cD, cE, cF int64
	var cG, P, t, cH, cI, Q, cJ, cK, aV, aW, aX, aY, aZ, R, a0, a1 int64
	var a2, a3, a4, S, cL, cM, cN, cO, cP, cQ, cR, cS, a5, a6, a7, a8 int64
	var a9, u, ba, cT, cU, bb, bc, bd, be, bf, v, bg, cV, cW, bh, bi int64
	var bj, bk, bl, w, bm, cX, cY, bn, bo, bp, bq, br, x, bs, cZ, c0 int64
	var bt, bu, bv, bw, bx, y, by, bz, c1, c2, c3, c4, c5, bA, bB, bC int64
	var bD, bE, T, bF, bG, bH, bI, bJ, U, c6, c7, c8, c9, da, db, bK int64
	var dc, dd, de, df, d, f, g, h, i, j, k, l float64
	bL = m.G0
	b = bL - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bM-(b+544)) < 131073 {
		goto n
	}
	Fn390(m, b+544)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
n:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if z != 33 {
		goto I
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	p = b + 432
	bO = 0
	bP = m.G0
	c = bP - 48
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = *(*float64)(unsafe.Add(a, uint32(b+272)))
	A = V + base.I32_trunc_sat_f64_u(dc)
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if bQ == bO {
		goto J
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bR != 0 {
		goto K
	}
J:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aR
b:
	aT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	cy = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cy
	W = base.I32_wrap_i64(aT)
	if W == 33 {
		goto L
	}
	if W != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665131079630323712
o:
	m.G0 = c + 48
	cB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cC
	X = b + 256
	Y = 7648
	Z = 8
	aU = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if aU&-129 == 67 {
		goto N
	}
	q = 0
c:
	aa = base.B2i32(q == 0)
O:
	if aa == 0 {
		goto d
	}
	switch z + -2 {
	case 0, 3:
		goto d
	default:
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = base.I32_trunc_sat_f64_u(df)
	if P != 7 {
		goto P
	}
	if ab == 0 {
		goto p
	}
P:
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cI
	Fn252(m, b+528, l1, b+240)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4680353268361068544
	if base.I32_wrap_i64(P) != 72 {
		goto Q
	}
	bX = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, uint32(ac+ab)+12))
	if bY == bX {
		goto R
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	Fn1867(m, b+464, b+160, 68168, 1087032)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = -536561674281192
	aW = t + -1
	if 3 < uint64(aW) {
		goto e
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto S
	}
	aX = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aX) {
		goto T
	}
	aY = aX
U:
	R = aY
q:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = -536561674273024
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	f = *(*float64)(unsafe.Add(a, uint32(b)+528))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto f
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto V
	}
	a2 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(a2) {
		goto W
	}
	a3 = a2
X:
	S = a3
r:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -536561674272952
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	cL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cN
	Fn1195(m, b+416, b+144, b+128, b+112, 5, b+360)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
d:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	m.G0 = b + 2592
	return
a:
	return
I:
	aa = base.B2i32(z != 6)
	goto O
K:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = *(*int64)(unsafe.Add(a, uint32(V+bS)))
	if o == 0 {
		aS = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aS
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aS
		goto b
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto b
	}
	if o&4398046511104 != 0 {
		Fn1739(m, c+32, o)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665148671816368128
	goto o
L:
	cz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cA
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	dd = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dd))
	goto o
N:
	de = *(*float64)(unsafe.Add(a, uint32(X)))
	B = base.I32_trunc_sat_f64_u(de)
	if Y == B {
		q = 1
		goto c
	}
	bT = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + B
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if bU != Z {
		goto Y
	}
	if aU == 195 {
		goto Z
	}
	bV = Fn1848(m, Y, B, Z)
	a = m.M
	q = bV
	goto c
Y:
	q = bT
	goto c
Z:
	cD = *(*int64)(unsafe.Add(a, uint32(D+4)))
	cE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[36])))
	cF = *(*int64)(unsafe.Add(a, uint32(D+4)))
	cG = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[36])))
	q = base.B2i32(cD == cE) & base.B2i32(cF == cG)
	goto c
p:
	Fn1758(m, 42, 68032)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c5
	Fn1867(m, b+448, b+224, 68168, 1255872)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = -536561674281192
	bB = t + -1
	if 3 < uint64(bB) {
		goto g
	}
	switch base.I32_wrap_i64(bB) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aa
	}
	bC = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bC) {
		goto ab
	}
	bD = bC
ac:
	T = bD
s:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = -536561674273024
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	l = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto h
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ad
	}
	bH = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bH) {
		goto ae
	}
	bI = bH
af:
	U = bI
t:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -536561674272952
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	Fn1195(m, b+416, b+208, b+192, b+176, 5, b+288)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto d
R:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	G = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	if uint32(b5) <= uint32(r) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))) = r + al
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(r)>>4)))) = uint8(ak)
	e = r
ah:
	s = ac + e
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	cR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cS
	am = b + 96
	g = *(*float64)(unsafe.Add(a, uint32(am)))
	a5 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto i
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ai
	}
	a7 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a7) {
		goto aj
	}
	a8 = a7
ak:
	u = a8
u:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = cb + e
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if u == 0 {
		goto al
	}
	ba = u
am:
	*(*int64)(unsafe.Add(a, uint32(aq+ca)+16)) = ba
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	ar = b + 80
	h = *(*float64)(unsafe.Add(a, uint32(ar)))
	bb = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	bc = bb + -1
	if 3 < uint64(bc) {
		goto j
	}
	switch base.I32_wrap_i64(bc) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto an
	}
	bd = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bd) {
		goto ao
	}
	be = bd
ap:
	v = be
v:
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	av = ce + e
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	if v == 0 {
		goto aq
	}
	bg = v
ar:
	*(*int64)(unsafe.Add(a, uint32(av+8)+16)) = bg
	cV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	aw = b + 64
	i = *(*float64)(unsafe.Add(a, uint32(aw)))
	bh = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	bi = bh + -1
	if 3 < uint64(bi) {
		goto k
	}
	switch base.I32_wrap_i64(bi) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto as
	}
	bj = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bj) {
		goto at
	}
	bk = bj
au:
	w = bk
w:
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = ch + e
	*(*int32)(unsafe.Add(a, uint32(aA))) = 3
	if w == 0 {
		goto av
	}
	bm = w
aw:
	*(*int64)(unsafe.Add(a, uint32(aA+16)+16)) = bm
	cX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	aB = b + 48
	j = *(*float64)(unsafe.Add(a, uint32(aB)))
	bn = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	bo = bn + -1
	if 3 < uint64(bo) {
		goto l
	}
	switch base.I32_wrap_i64(bo) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ax
	}
	bp = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bp) {
		goto ay
	}
	bq = bp
az:
	x = bq
x:
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = ck + e
	*(*int32)(unsafe.Add(a, uint32(aF))) = 4
	if x == 0 {
		goto aA
	}
	bs = x
aB:
	*(*int64)(unsafe.Add(a, uint32(aF+24)+16)) = bs
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c0
	aG = b + 32
	k = *(*float64)(unsafe.Add(a, uint32(aG)))
	bt = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	bu = bt + -1
	if 3 < uint64(bu) {
		goto m
	}
	switch base.I32_wrap_i64(bu) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aC
	}
	bv = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bv) {
		goto aD
	}
	bw = bv
aE:
	y = bw
y:
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = cn + e
	*(*int32)(unsafe.Add(a, uint32(aK))) = 5
	if y == 0 {
		goto aF
	}
	by = y
aG:
	*(*int64)(unsafe.Add(a, uint32(aK+32)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(s))) = 5
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(e)
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	Fn804(m, b+416, b+16, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
e:
	R = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto q
S:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aH
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
aH:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
aI:
	R = base.I64_extend_i32_u(af) | -2212217395085312
	goto q
T:
	aY = 9221120237041090560
	goto U
z:
	b0 = 0
	ad = Fn1738(m, b0, 4)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ad + b1
	aZ = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(d, float64(0))
	if uint64(aZ) < 4294967296 {
		goto aJ
	}
	ae = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ae
	af = ad
	goto aI
aJ:
	ae = 1
	goto aK
f:
	S = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
V:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
aL:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	ai = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aM:
	S = base.I64_extend_i32_u(ai) | -2212217395085312
	goto r
W:
	a3 = 9221120237041090560
	goto X
A:
	b2 = 0
	ag = Fn1738(m, b2, 4)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ag + b3
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(f, float64(0))
	if uint64(a4) < 4294967296 {
		goto aN
	}
	ah = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ah
	ai = ag
	goto aM
aN:
	ah = 1
	goto aO
ag:
	b7 = Fn1760(m, al, ak)
	a = m.M
	e = b7
	goto ah
i:
	u = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto u
ai:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto i
	}
aP:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aQ:
	u = base.I64_extend_i32_u(ap) | -2212217395085312
	goto u
aj:
	a8 = 9221120237041090560
	goto ak
B:
	b8 = 0
	an = Fn1738(m, b8, 4)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = an + b9
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(g, float64(0))
	if uint64(a9) < 4294967296 {
		goto aR
	}
	ao = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ao
	ap = an
	goto aQ
aR:
	ao = 1
	goto aS
al:
	ba = -2243003720663040
	goto am
j:
	v = bb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto v
an:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
aT:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aU:
	v = base.I64_extend_i32_u(au) | -2212217395085312
	goto v
ao:
	be = 9221120237041090560
	goto ap
C:
	cc = 0
	as = Fn1738(m, cc, 4)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	I = as + cd
	bf = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(h, float64(0))
	if uint64(bf) < 4294967296 {
		goto aV
	}
	at = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = at
	au = as
	goto aU
aV:
	at = 1
	goto aW
aq:
	bg = -2243003720663040
	goto ar
k:
	w = bh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
as:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto k
	}
aX:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aY:
	w = base.I64_extend_i32_u(az) | -2212217395085312
	goto w
at:
	bk = 9221120237041090560
	goto au
D:
	cf = 0
	ax = Fn1738(m, cf, 4)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	J = ax + cg
	bl = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(i, float64(0))
	if uint64(bl) < 4294967296 {
		goto aZ
	}
	ay = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ay
	az = ax
	goto aY
aZ:
	ay = 1
	goto a0
av:
	bm = -2243003720663040
	goto aw
l:
	x = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto x
ax:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto l
	}
a1:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
a2:
	x = base.I64_extend_i32_u(aE) | -2212217395085312
	goto x
ay:
	bq = 9221120237041090560
	goto az
E:
	ci = 0
	aC = Fn1738(m, ci, 4)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aC + cj
	br = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(j, float64(0))
	if uint64(br) < 4294967296 {
		goto a3
	}
	aD = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	aE = aC
	goto a2
a3:
	aD = 1
	goto a4
aA:
	bs = -2243003720663040
	goto aB
m:
	y = bt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto y
aC:
	if base.F64_ge(k, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto m
	}
a5:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	aJ = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
a6:
	y = base.I64_extend_i32_u(aJ) | -2212217395085312
	goto y
aD:
	bw = 9221120237041090560
	goto aE
F:
	cl = 0
	aH = Fn1738(m, cl, 4)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aH + cm
	bx = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(k, float64(0))
	if uint64(bx) < 4294967296 {
		goto a7
	}
	aI = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aI
	aJ = aH
	goto a6
a7:
	aI = 1
	goto a8
aF:
	by = -2243003720663040
	goto aG
g:
	T = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto s
aa:
	if base.F64_ge(d, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto g
	}
a9:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ba:
	T = base.I64_extend_i32_u(aN) | -2212217395085312
	goto s
ab:
	bD = 9221120237041090560
	goto ac
G:
	cq = 0
	aL = Fn1738(m, cq, 4)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aL + cr
	bE = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(d, float64(0))
	if uint64(bE) < 4294967296 {
		goto bb
	}
	aM = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aM
	aN = aL
	goto ba
bb:
	aM = 1
	goto bc
h:
	U = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto t
ad:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
bd:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
be:
	U = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto t
ae:
	bI = 9221120237041090560
	goto af
H:
	cs = 0
	aO = Fn1738(m, cs, 4)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aO + ct
	bJ = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(l, float64(0))
	if uint64(bJ) < 4294967296 {
		goto bf
	}
	aP = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aP
	aQ = aO
	goto be
bf:
	aP = 1
	goto bg
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, o, E, F, p, i, aw, ax, ay, az, d, aA, G int32
	var aB, H, aC, j, q, aD, I, aE, J, K, aF, aG, aH, L, N, O int32
	var r, aI, s, t, aJ, aK, e, P, Q, R, u, aL, v, w, aM, aN int32
	var f, aO, S, T, aP, aQ, U, V, aR, aS, aT, W, X, aU, Y, aV int32
	var Z, aW, aa, aX, aY, aZ, a0, ab, ac, ad, x, a1, y, z, a2, a3 int32
	var g, ae, af, ag, A, a4, B, C, a5, a6, h, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, D int32
	var c, ah, bg, bh, bi, bj, bk, bl, ai, bm, bn, bo, bp, bq, br, aj int64
	var bs, bt, bu, bv, bw, bx, by, k, bz, bA, bB, bC, bD, bE, bF, bG int64
	var l, bH, bI, bJ, bK, bL, bM, ak, al, bN, bO, n, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, am, bY, bZ, b0, b1, b2, b3, b4, b5, b6, an int64
	var ao, ap, b7, b8, b9, ca, cb, cc, aq, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, ar, as, cA, cB, cC, cD float64
	at = m.G0
	b = at - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(au-(b+688)) < 131073 {
		goto h
	}
	Fn390(m, b+688)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	p = E * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if uint32(aw) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3]))) = i + F
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(i)>>4)))) = uint8(ay)
	d = i
l:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA+d))) = l1
	G = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aB + d + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(G)
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aC+d)+4)) = 1
	j = o + d
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = cx
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ah)
	q = base.I32_wrap_i64(ah)
	if uint32(q) < 3 {
		goto f
	}
	aD = 0
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	if I == aD {
		goto f
	}
	if uint32(d) < uint32(I) {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	J = int32(uint32(d) >> 5)
	K = aE + J&134217472 + J&224
	bg = *(*int64)(unsafe.Add(a, uint32(K)))
	bh = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bh^-1) == 0 {
		goto f
	}
m:
	aF = *(*int32)(unsafe.Add(a, _consts[27]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>9)))) = uint8(aG)
f:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	Fn1867(m, b+672, b+496, 68192, 1066872)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	L = b + 480
	N = 68208
	O = 9
	ai = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if ai&-129 == 67 {
		goto n
	}
	e = 0
b:
	if e != 0 {
		goto o
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	P = b + 448
	Q = 68224
	R = 8
	aj = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if aj&-129 == 67 {
		goto p
	}
	f = 0
c:
	if f != 0 {
		goto q
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	Fn1867(m, b+656, b+400, 68192, 1067088)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if by&4294967167 != 67 {
		goto r
	}
	if q != 32 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(S)
	T = o + S
	k = int64(*(*uint8)(unsafe.Add(a, uint32(T)+80)))
	ar = *(*float64)(unsafe.Add(a, uint32(T)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	bC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	Fn734(m, b+640, b+144, b+128, b+112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
g:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	Fn1867(m, b+512, b+96, 68192, 1067664)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ab = b + 80
	ac = 68208
	ad = 9
	ap = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if ap&-129 == 67 {
		goto t
	}
	g = 0
d:
	if g != 0 {
		goto u
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	ae = b + 48
	af = 68224
	ag = 8
	aq = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if aq&-129 == 67 {
		goto v
	}
	h = 0
e:
	if h != 0 {
		goto w
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	Fn1756(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	az = Fn1760(m, F, 37)
	a = m.M
	d = az
	goto l
i:
	cv = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	m.G0 = b + 2736
	return
w:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn1867(m, b+624, b+32, 68240, 1067808)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	Fn1756(m, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	Fn1867(m, b+624, b+64, 4392, 1067736)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	D = b + 624
	goto i
j:
	Fn1758(m, 42, 68032)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1758(m, 42, 67216)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	Fn1867(m, b+656, b+432, 68240, 1067016)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	Fn1756(m, b+416)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	Fn1867(m, b+656, b+464, 4392, 1066944)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	D = b + 656
	goto i
n:
	cy = *(*float64)(unsafe.Add(a, uint32(L)))
	r = base.I32_trunc_sat_f64_u(cy)
	if N == r {
		e = 1
		goto b
	}
	aI = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + r
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aJ != O {
		goto y
	}
	if ai == 195 {
		goto z
	}
	aK = Fn1848(m, N, r, O)
	a = m.M
	e = aK
	goto b
y:
	e = aI
	goto b
z:
	bm = *(*int64)(unsafe.Add(a, uint32(t+4)))
	bn = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	bo = *(*int64)(unsafe.Add(a, uint32(t+5)))
	bp = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	e = base.B2i32(bm == bn) & base.B2i32(bo == bp)
	goto b
p:
	cz = *(*float64)(unsafe.Add(a, uint32(P)))
	u = base.I32_trunc_sat_f64_u(cz)
	if Q == u {
		f = 1
		goto c
	}
	aL = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = v + u
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM != R {
		goto A
	}
	if aj == 195 {
		goto B
	}
	aN = Fn1848(m, Q, u, R)
	a = m.M
	f = aN
	goto c
A:
	f = aL
	goto c
B:
	bs = *(*int64)(unsafe.Add(a, uint32(w+4)))
	bt = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	bu = *(*int64)(unsafe.Add(a, uint32(w+4)))
	bv = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	f = base.B2i32(bs == bt) & base.B2i32(bu == bv)
	goto c
r:
	if q == 0 {
		goto x
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	al = 4679426929814667264
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	Fn529(m, b+640, b+384, 68192, b+368, 1067160, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	if n == 0 {
		goto j
	}
	if n != 7 {
		goto C
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto j
	}
C:
	aT = 0
	W = *(*int32)(unsafe.Add(a, _consts[24]))
	X = Fn1738(m, aT, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = X + aU
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y))) = W + 26
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(X)
	aV = 0
	Z = Fn1738(m, aV, 6)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Z + aW
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aa))) = W + 27
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(Z)
	if base.I32_wrap_i64(n) != 32 {
		goto D
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	Fn734(m, b+576, b+272, b+256, b+240)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
s:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn1867(m, b+608, b+224, 31320, 1254720)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(U)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	V = o + U
	as = *(*float64)(unsafe.Add(a, uint32(V)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = as
	l = int64(*(*uint8)(unsafe.Add(a, uint32(V)+80)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	bM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Fn1166(m, b+640, b+208, b+192, b+176, b+160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto g
D:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	Fn1867(m, b+560, b+352, 31320, 1254792)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cB
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	bY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b4
	Fn1166(m, b+576, b+336, b+320, b+304, b+288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto g
t:
	cC = *(*float64)(unsafe.Add(a, uint32(ab)))
	x = base.I32_trunc_sat_f64_u(cC)
	if ac == x {
		g = 1
		goto d
	}
	a1 = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y + x
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a2 != ad {
		goto E
	}
	if ap == 195 {
		goto F
	}
	a3 = Fn1848(m, ac, x, ad)
	a = m.M
	g = a3
	goto d
E:
	g = a1
	goto d
F:
	b7 = *(*int64)(unsafe.Add(a, uint32(z+4)))
	b8 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	b9 = *(*int64)(unsafe.Add(a, uint32(z+5)))
	ca = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	g = base.B2i32(b7 == b8) & base.B2i32(b9 == ca)
	goto d
v:
	cD = *(*float64)(unsafe.Add(a, uint32(ae)))
	A = base.I32_trunc_sat_f64_u(cD)
	if af == A {
		h = 1
		goto e
	}
	a4 = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + A
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a5 != ag {
		goto G
	}
	if aq == 195 {
		goto H
	}
	a6 = Fn1848(m, af, A, ag)
	a = m.M
	h = a6
	goto e
G:
	h = a4
	goto e
H:
	cd = *(*int64)(unsafe.Add(a, uint32(C+4)))
	ce = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	cf = *(*int64)(unsafe.Add(a, uint32(C+4)))
	cg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	h = base.B2i32(cd == ce) & base.B2i32(cf == cg)
	goto e
}
func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, aB, b, F, e, G, aC, aD, aE, aF, aG, H, j, aH, aI, c int32
	var I, q, aJ, aK, aL, J, K, L, N, r, aM, s, t, aN, aO, l int32
	var aP, aQ, p, O, k, aR, aS, d, P, u, aT, aU, aV, Q, R, S int32
	var T, v, aW, w, x, aX, aY, n, aZ, a0, U, V, a1, a2, W, y int32
	var z, o, X, a3, a4, Y, a5, Z, a6, aa, ab, f, ac, a7, a8, a9 int32
	var ad, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, ae, af, A, ag, ah int32
	var bk, B, bl, bm, bn int32
	var g, ai, bo, bp, bq, aj, h, ak, al, br, bs, bt, bu, bv, am, bw int64
	var bx, by, bz, an, ao, bA, bB, bC, bD, ap, i, aq, ar, bE, bF, bG int64
	var bH, bI, as, bJ, bK, bL, bM, bN, bO, at, au, av, bP, bQ, aw, ax int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ay, az, C, D, b2 int64
	var b3, b4, b5, b6, b7, b8, aA int64
	var b9, ca, cb, cc, cd, ce, cf float64
	_, _, _, _, _, _ = a0, a2, a3, bb, bd, bf
	E = 0
	aB = m.G0
	b = aB - 2560
	m.G0 = b
	F = -1
	e = E
	G = E
r:
	if F == 1 {
		f = e
		ac = G
		goto h
	}
	if 33030144 <= uint32(b+496) {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aC-(b+496)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	Fn390(m, b+496)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	aE = Fn690(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	Fn1867(m, b+464, b+264, 71984, 1054776)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+472))
	switch H {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 33:
		goto y
	case 67:
		goto j
	default:
	}
	if H == 195 {
		goto j
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665148671816368128
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	bu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	K = b + 232
	L = 2584
	N = 9
	am = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if am&-129 == 67 {
		goto z
	}
	l = 0
c:
	if l != 0 {
		goto k
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = 4679683116023939072
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn1041(m, b+432, b+216, 1159059753)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	bA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	Fn1867(m, b+416, b+200, 72024, 1085088)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	p = b + 424
	O = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if O == 6 {
		goto l
	}
	if O != 33 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = p
	bC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	k = b + 368
	aR = 0
	aS = m.G0
	d = aS - 48
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(b+184)))
	u = P + base.I32_trunc_sat_f64_u(cc)
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aT == aR {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aU != 0 {
		goto B
	}
A:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ap
d:
	ar = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar
	bE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bE
	Q = base.I32_wrap_i64(ar)
	if Q == 33 {
		goto C
	}
	if Q != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
m:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = p
	bH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	R = b + 168
	S = 7648
	T = 8
	as = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if as&-129 == 67 {
		goto E
	}
	n = 0
e:
	if n != 0 {
		goto l
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ == 0 {
		goto F
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
g:
	m.G0 = b + 2560
	return
G:
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn == 0 {
		goto H
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto g
n:
	goto G
a:
	bj = int32(m.ExcTag)
	b6 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bj == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
h:
	if ac != 0 {
		goto K
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	av = 4679683116023939072
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn1041(m, b+480, b+72, 1159059753)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	Fn1867(m, b+336, b+56, 72024, 1085160)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l2)
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = a9 + l2
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bR
	cf = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	Fn1159(m, b+320, b+40, b+24, b+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bc + -1
	goto n
j:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4642648265865560064
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	j = b + 448
	aH = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*float64)(unsafe.Add(a, uint32(b+248)))
	q = I + base.I32_trunc_sat_f64_u(b9)
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ == aH {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aK != 0 {
		goto M
	}
L:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
f:
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	br = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = br
	J = base.I32_wrap_i64(al)
	if J == 33 {
		goto N
	}
	if J != 6 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
o:
	m.G0 = c + 48
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679384048861184000
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665131079630323712
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4657900691166068736
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679382949349556224
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658340495817179136
	goto b
M:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = *(*int64)(unsafe.Add(a, uint32(I+aL)))
	if h == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
		goto f
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto f
	}
	if h&4398046511104 != 0 {
		Fn1739(m, c+32, h)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
O:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto o
N:
	bs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bt
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	ca = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ca))
	goto o
z:
	cb = *(*float64)(unsafe.Add(a, uint32(K)))
	r = base.I32_trunc_sat_f64_u(cb)
	if L == r {
		l = 1
		goto c
	}
	aM = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + r
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN != N {
		goto P
	}
	if am == 195 {
		goto Q
	}
	aO = Fn1848(m, L, r, N)
	a = m.M
	l = aO
	goto c
P:
	l = aM
	goto c
Q:
	bw = *(*int64)(unsafe.Add(a, uint32(t+4)))
	bx = *(*int64)(unsafe.Add(a, uint32(s+2588)))
	by = *(*int64)(unsafe.Add(a, uint32(t+5)))
	bz = *(*int64)(unsafe.Add(a, uint32(s+2589)))
	l = base.B2i32(bw == bx) & base.B2i32(by == bz)
	goto c
l:
	a0 = 0
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = V
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	if U < a1 {
		Z = V
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = p
	a2 = 0
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	y = *(*int32)(unsafe.Add(a, _consts[31]))
	if W <= y {
		X = y
		goto R
	}
	z = y
S:
	if z != 0 {
		goto T
	}
	o = 8
U:
	if o < W {
		z = o
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = o
	X = o
R:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	Y = Fn386(m, a4, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = Y
	if Y != 0 {
		goto V
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(P+aV)))
	if i == 0 {
		aq = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aq
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aq
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn1739(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
D:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto m
C:
	bF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bG
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	cd = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cd))
	goto m
E:
	ce = *(*float64)(unsafe.Add(a, uint32(R)))
	v = base.I32_trunc_sat_f64_u(ce)
	if S == v {
		n = 1
		goto e
	}
	aW = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + v
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if aX != T {
		goto W
	}
	if as == 195 {
		goto X
	}
	aY = Fn1848(m, S, v, T)
	a = m.M
	n = aY
	goto e
W:
	n = aW
	goto e
X:
	bJ = *(*int64)(unsafe.Add(a, uint32(x+4)))
	bK = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	bL = *(*int64)(unsafe.Add(a, uint32(x+4)))
	bM = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	n = base.B2i32(bJ == bK) & base.B2i32(bL == bM)
	goto e
F:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto g
p:
	a6 = *(*int32)(unsafe.Add(a, _consts[32]))
	aa = a6 + Z*164 + -164
	ab = b + 284
	if ab == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	f = p
	ac = 0
	goto h
V:
	a5 = *(*int32)(unsafe.Add(a, _consts[28]))
	Z = a5
	goto p
T:
	o = z << 1
	goto U
Y:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = be + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bY = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bf = 8
	bZ = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	Fn1867(m, b+480, b+152, 67864, 1085232)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	Fn1867(m, b+304, b+136, 67664, 1085304)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	Fn1159(m, b+288, b+120, b+104, b+88)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto n
I:
	ae = int32(b6)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 284
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ah == 0 {
		goto q
	}
	if ag == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if bk == ag {
		goto Z
	}
	B = 0
aa:
	if B != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(b)+2556))
		F = B
		e = bl
		G = af
		goto r
	}
	Fn22(m, A, af)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	B = ah
	goto aa
H:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto g
}
func Fn501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, aw, h, u, O, d, P, ax, ay, Q, R, az, aA, v, S int64
	var T, aB, aC, U, aD, aE, w, aF, aG, V, aH, aI, aJ, aK, aL, aM int64
	var x, aN, aO, y, W, aP, aQ, X, aR, aS, z, aT, aU, Y, aV, o int64
	var aW, aX int64
	var aY, b, i, e, aZ, a0, a1, Z, a2, a3, a4, aa, a5, j, ab, a6 int32
	var A, a7, a8, a9, p, ba, ac, bb, bc, B, bd, be, bf, q, C, k int32
	var ad, bg, D, bh, bi, bj, r, bk, ae, bl, bm, bn, bo, bp int32
	var bq, br, s, E, af, F, ag, ah, ai, aj, ak, G, bs, f, H, al float64
	var I, am, an, ao, J, ap, K, aq, ar, as, at, au, L, bt, g, N float64
	var av, t, l float64
	n = 0
	aY = m.G0
	b = aY - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = i + base.I32_trunc_sat_f64_u(bq)
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aZ) < 2 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(a0) < 2 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+a1)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto p
	}
	E = base.F64_reinterpret_i64(c)
	u = 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = E
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 != 0 {
		goto r
	}
q:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
c:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	Q = 4675530260605829120
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn723(m, b+304, b+208, b+192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+304))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	S = v & 4294967295
	if S != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto l
	}
	F = float64(0)
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	j = base.I32_wrap_i64(T)
	if j&-129 == 67 {
		l = F
		goto d
	}
	if j < 6 {
		l = F
		goto d
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ab = base.I32_trunc_sat_f64_u(ag)
	if base.B2i32(j == 7)&base.B2i32(ab == 0) != 0 {
		l = F
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	if j == 7 {
		ac = ab
		goto m
	}
	if j != 33 {
		goto s
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn501(m, b+304, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(U+-1) {
		goto t
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ai = float64(0)
	f = base.F64_convert_i32_u(base.F64_gt(ah, ai) | base.F64_lt(ah, ai) ^ 1)
e:
	H = float64(0)
	if base.F64_gt(f, H)|base.F64_lt(f, H) != 0 {
		goto u
	}
	al = float64(1)
v:
	l = al
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 320
	return
b:
	Fn1758(m, 42, 7248)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if c&4398046511104 == 0 {
		goto w
	}
	Z = b + 304
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	br = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = br
	h = aw
x:
	if h == 0 {
		goto b
	}
	if h != 7 {
		E = s
		u = h
		goto k
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto b
	}
	E = s
	u = h
	goto k
w:
	s = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = int64(uint64(c)>>43) & 255
	goto x
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+a4)))
	if d == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		aa = b + 304
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
l:
	if S != 6 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn1159(m, b+304, b+176, b+160, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+304))
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	if 1 < uint64(x+-1) {
		goto z
	}
	am = float64(0)
	C = base.F64_gt(I, am) | base.F64_lt(I, am)
n:
	ap = base.F64_convert_i32_s(C)
	K = float64(0)
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	k = base.I32_wrap_i64(W)
	if k&-129 == 67 {
		t = K
		goto g
	}
	if k < 6 {
		t = K
		goto g
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ad = base.I32_trunc_sat_f64_u(aq)
	if base.B2i32(k == 7)&base.B2i32(ad == 0) != 0 {
		t = K
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	if k == 7 {
		ae = ad
		goto o
	}
	if k != 33 {
		goto A
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	Fn501(m, b+304, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(X+-1) {
		goto B
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+304))
	as = float64(0)
	g = base.F64_convert_i32_u(base.F64_gt(ar, as) | base.F64_lt(ar, as) ^ 1)
f:
	N = float64(0)
	if base.F64_gt(g, N)|base.F64_lt(g, N) != 0 {
		goto C
	}
	av = float64(1)
D:
	t = av
g:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = t
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	aW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	bm = Fn1863(m, b+64, b+48)
	a = m.M
	switch bm {
	case 0, 2:
		goto E
	default:
		l = ap
		goto d
	}
m:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac)+4)))
	f = base.F64_convert_i32_u(bb & 1)
	goto e
s:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn797(m, b+304, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	if base.I32_wrap_i64(V) != 7 {
		f = float64(0)
		goto e
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ac = base.I32_trunc_sat_f64_u(bs)
	goto m
t:
	if base.B2i32(U == 0) != 0 {
		f = base.F64_convert_i32_u(int32(1))
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	A = b + 16
	w = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if w != 1 {
		goto F
	}
	aj = *(*float64)(unsafe.Add(a, uint32(A)))
	ak = float64(0)
	p = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
h:
	f = base.F64_convert_i32_u(base.B2i32(p == 0))
	goto e
F:
	G = *(*float64)(unsafe.Add(a, uint32(A)))
	if w&-129 == 67 {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[0]))
		a9 = *(*int32)(unsafe.Add(a, uint32(a8+base.I32_trunc_sat_f64_u(G))))
		p = base.B2i32(a9 != a7)
		goto h
	}
	if w == 4 {
		p = base.F64_ne(G, float64(0))
		goto h
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(G) != 0)
	goto h
u:
	al = H
	goto v
E:
	Fn1758(m, 42, 46496)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1758(m, 42, 46424)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.B2i32(x == 0) != 0 {
		C = 0
		goto n
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	B = b + 128
	y = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if y != 1 {
		goto G
	}
	an = *(*float64)(unsafe.Add(a, uint32(B)))
	ao = float64(0)
	q = base.F64_gt(an, ao) | base.F64_lt(an, ao)
i:
	C = q
	goto n
G:
	J = *(*float64)(unsafe.Add(a, uint32(B)))
	if y&-129 == 67 {
		bd = 0
		be = *(*int32)(unsafe.Add(a, _consts[0]))
		bf = *(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(J))))
		q = base.B2i32(bf != bd)
		goto i
	}
	if y == 4 {
		q = base.F64_ne(J, float64(0))
		goto i
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(J) != 0)
	goto i
o:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+ae)+4)))
	g = base.F64_convert_i32_u(bl & 1)
	goto f
A:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn797(m, b+304, b+80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	if base.I32_wrap_i64(Y) != 7 {
		g = float64(0)
		goto f
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ae = base.I32_trunc_sat_f64_u(bt)
	goto o
B:
	if base.B2i32(X == 0) != 0 {
		g = base.F64_convert_i32_u(int32(1))
		goto f
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	D = b + 96
	z = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if z != 1 {
		goto H
	}
	at = *(*float64)(unsafe.Add(a, uint32(D)))
	au = float64(0)
	r = base.F64_gt(at, au) | base.F64_lt(at, au)
j:
	g = base.F64_convert_i32_u(base.B2i32(r == 0))
	goto f
H:
	L = *(*float64)(unsafe.Add(a, uint32(D)))
	if z&-129 == 67 {
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[0]))
		bj = *(*int32)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(L))))
		r = base.B2i32(bj != bh)
		goto j
	}
	if z == 4 {
		r = base.F64_ne(L, float64(0))
		goto j
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto j
C:
	av = N
	goto D
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, ao, b, v, i, k, ap, aq, F, ar, l, as, at, G, n, au int32
	var av, c, H, w, aw, ax, ay, I, az, o, x, aA, d, J, aB, K int32
	var y, aC, aD, aE, aF, aG, aH, aI, L, aJ, N, O, z, q, aK, aL int32
	var aM, aN, r, aO, aP, s, P, Q, R, aQ, aR, aS, aT, A, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2 int32
	var j, a3, a4, S, e, T, a5, a6, f, a7, p, B, a8, a9, U, g int64
	var V, W, ba, bb, bc, bd, be, X, h, Y, Z, aa, ab, ac, bf, bg int64
	var C, ad, ae, af, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, ag, ah, ai, bE, bF int64
	var D, aj, bG, t, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW int64
	var bX, bY, u, E, bZ, b0, b1, b2, b3, ak, al, am float64
	an = 0
	j = 0
	ao = m.G0
	b = ao - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = v + base.I32_trunc_sat_f64_u(bX)
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == an {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ap != 0 {
		goto n
	}
m:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = S
	l = k
c:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	if uint32(l) < 2 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(as) < 2 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(v+at)+8))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto o
	}
	E = base.F64_reinterpret_i64(f)
	B = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	n = b + 592
	au = 0
	av = m.G0
	c = av - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*float64)(unsafe.Add(a, uint32(b+432)))
	w = H + base.I32_trunc_sat_f64_u(bZ)
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if aw == au {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ax != 0 {
		goto q
	}
p:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
d:
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	ba = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba
	I = base.I32_wrap_i64(W)
	if I == 33 {
		goto r
	}
	if I != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 4607182418800017408
i:
	m.G0 = c + 48
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(b0, float64(0)) != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto u
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	o = b + 592
	x = b + 416
	aA = m.G0
	d = aA - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if J == 6 {
		goto v
	}
	if J != 33 {
		goto w
	}
	aB = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*float64)(unsafe.Add(a, uint32(x)))
	y = K + base.I32_trunc_sat_f64_u(b1)
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if aC == aB {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if aD != 0 {
		goto y
	}
x:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = X
e:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(d))) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	Fn726(m, o, d)
	a = m.M
j:
	m.G0 = d + 48
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(b3, float64(0)) != 0 {
		goto z
	}
	ab = 4664867196839657472
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	Fn723(m, b+592, b+400, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+592))
	C = *(*int64)(unsafe.Add(a, uint32(b)+600))
	ad = C & 4294967295
	if ad != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto k
	}
	L = b + 528
	aJ = 4
	N = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[2]))))
	z = N * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(aK) <= uint32(q) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = q + O
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(q)>>4)))) = uint8(aM)
	r = q
B:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_convert_i32_u(r)
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	s = aP + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(aJ)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	P = r + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto C
	}
	R = Q
D:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	af = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	Fn807(m, b+512, b+288, b+272, 132808088)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	Fn816(m, b+592, b+256, b+240)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn1703(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
f:
	m.G0 = b + 608
	return
n:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(v+aq)))
	if e == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = T
		l = k
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
		l = k
		goto c
	}
	if e&4398046511104 != 0 {
		F = b + 592
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		ar = *(*int32)(unsafe.Add(a, uint32(i)))
		l = ar
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto c
E:
	Fn1758(m, 42, 7424)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1758(m, 42, 7496)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1758(m, 42, 7424)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1758(m, 42, 7336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1758(m, 42, 7296)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 7248)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if f&4398046511104 == 0 {
		goto G
	}
	G = b + 592
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+592))
	u = bY
	p = a7
H:
	if p == 0 {
		goto b
	}
	if p != 7 {
		E = u
		B = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto b
	}
	E = u
	B = p
	goto h
G:
	u = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto H
q:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = *(*int64)(unsafe.Add(a, uint32(H+ay)))
	if g == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn1739(m, c+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
r:
	bb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bc
	Fn731(m, n, c)
	a = m.M
	goto i
u:
	ah = 4665016730421035008
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn723(m, b+592, b+160, b+144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+592))
	D = *(*int64)(unsafe.Add(a, uint32(b)+600))
	aj = D & 4294967295
	if aj != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto l
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(b2))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(aH)>>4) & 1)
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto j
y:
	aE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(K+aE)))
	if h == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn1739(m, d+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
a:
	return
k:
	if ad != 6 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ak
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	Fn1696(m, b+528, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+536))
	A = base.I32_wrap_i64(ag)
	if A&-129 == 67 {
		goto g
	}
	if A < 6 {
		goto g
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(al) == 0) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	goto f
A:
	aN = Fn1760(m, O, 7)
	a = m.M
	r = aN
	goto B
C:
	R = P
	goto D
l:
	if aj != 6 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = am
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	bO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	Fn1696(m, b+528, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto f
}
func Fn547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, i, j, d, k, D, E, F, l, n, G, H, o, e, f int32
	var c, p, I, J, q, K, r, L, s, t, u, v, N, O, P, w int32
	var Q, R, S, T, U, x, y, g, z, A, V, h, W, X, Y, Z int32
	var aa int32
	var ab, ac, ad float64
	var ae, af, B, ag, ah, ai, aj, ak, al int64
	_, _, _, _, _ = F, H, I, X, Z
	C = m.G0
	b = C - 96
	m.G0 = b
	i = -1
	j = 0
h:
	if i == 1 {
		u = j
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto e
	}
	if d < 6 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == k) == k {
		goto i
	}
e:
	Fn1758(m, 42, 38560)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aa + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = Y + -1
	goto b
a:
	U = int32(m.ExcTag)
	al = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
d:
	if u != 0 {
		goto k
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	v = base.I32_wrap_i64(B)
	if v == 33 {
		goto n
	}
	if v == 7 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn797(m, b+64, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 7 {
		goto c
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+64))
	w = P + base.I32_trunc_sat_f64_u(ac)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	R = Q | 1
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(R)
	goto c
i:
	if d != 33 {
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn722(m, l0, b+40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
p:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[28]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if l < G {
		r = n
		goto f
	}
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	e = *(*int32)(unsafe.Add(a, _consts[31]))
	if o <= e {
		p = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < o {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	p = c
q:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	q = Fn386(m, J, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = q
	if q != 0 {
		goto u
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	s = L + r*164 + -164
	t = b + 60
	if t == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto d
u:
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	r = K
	goto f
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn722(m, b+80, b+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(ad, float64(0)) != 0 {
		goto c
	}
	Fn1758(m, 42, 56624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
l:
	x = int32(al)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 60
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 0 {
		goto g
	}
	if z == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == z {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn22(m, g, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = y
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = A
	goto x
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gp, l, c, aQ, cr, cs, gq, ct, ah, gr, ai, aj, cu, L, cv, cw int32
	var N, aR, gs, aS, aT, gt, cx, r, ak, cy, cz, gu, C, O, gv, gw int32
	var gx, aU, gy, cA, aV, al, gz, gA, cB, gB, gC, gD, gE, cC, cD, aW int32
	var am, gF, gG, gH, cE, gI, D, P, gJ, gK, gL, aX, gM, cF, aY, an int32
	var gN, gO, cG, gP, gQ, gR, gS, s, t, gT, f, cH, cI, cJ, cK, gU int32
	var gV, gW, cL, cM, gX, gY, gZ, cN, cO, aZ, i, ao, cP, cQ, cR, cS int32
	var cT, ap, a0, cU, g0, cV, cW, cX, a1, cY, a2, a3, a4, cZ, c0, c1 int32
	var c2, a5, a6, a7, c3, c4, c5, c6, c7, c8, g1, g, c9, da, db, dc int32
	var g2, g3, g4, dd, de, g5, g6, g7, df, dg, a8, j, aq, dh, di, dj int32
	var dk, dl, ar, a9, x, dm, dn, do, dp, ba, dq, Q, dr, n, ds, bb int32
	var bc, b, h, y, g8, g9, d, dt, du, dv, dw, dx, dy, bd, dz, dA int32
	var as, be, bf, E, dB, dC, at, R, au, S, dD, T, z, av, bg, bh int32
	var dE, bi, dF, bj, dG, dH, dI, dJ, dK, bk, bl, dL, bm, dM, dN, dO int32
	var bn, bo, dP, bp, dQ, dR, dS, dT, dU, dV, aw, F, bq, br, dW, bs int32
	var dX, bt, dY, dZ, d0, d1, d2, bu, bv, d3, bw, d4, d5, d6, bx, by int32
	var d7, bz, d8, d9, ea, eb, ec, ed, ee, ax, ef, U, V, eg, W, A int32
	var ay, bA, bB, eh, bC, ei, bD, ej, ek, el, em, en, bE, bF, eo, bG int32
	var ep, eq, er, bH, bI, es, bJ, et, eu, ev, ew, ex, ey, az, bK, bL int32
	var ez, bM, eA, bN, eB, eC, eD, eE, eF, bO, eG, bP, bQ, eH, eI, eJ int32
	var bR, bS, eK, bT, eL, eM, eN, eO, eP, eQ, bU, eR, eS, eT, eU, bV int32
	var eV, e, X, ha, bW, hb, eW, hc, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var hd, e5, bX, bY, e6, bZ, b0, he, aA, b1, hf, hg, e7, e8, aB, e9 int32
	var b2, hh, b3, hi, hj, Y, fa, u, G, fb, fc, fd, fe, ff, fg, hk int32
	var H, Z, hl, hm, hn, b4, ho, fh, b5, aC, hp, hq, fi, hr, hs, ht int32
	var hu, fj, fk, b6, aD, hv, hw, hx, fl, hy, I, aa, hz, hA, hB, b7 int32
	var hC, fm, b8, aE, hD, hE, fn, hF, hG, hH, hI, aF, b9, fo, ab, fp int32
	var hJ, ca, cb, ac, fq, hK, fr, cc, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, hL, hM, o, p, v, fB, cd, fC, fD int32
	var hN, aG, hO, aH, w, ce, ad, aI, ae, af, aJ, ag, k, J, hP, B float64
	var hQ, hR, fE, fF, hS, fG, K, q, fH, fI float64
	var hT, hU, hV, fJ, hW, hX, fK, cf, hY, hZ, fL, fM, cg, fN, ch, fO int64
	var fP, aK, fQ, fR, fS, h0, h1, h2, fT, ci, h3, h4, fU, fV, cj, fW int64
	var ck, fX, fY, aL, fZ, f0, f1, h5, aM, f2, f3, h6, aN, f4, f5, h7 int64
	var h8, h9, ia, ib, f6, cl, ic, id, f7, f8, cm, f9, cn, ga, gb, aO int64
	var gc, gd, ge, ie, ig, ih, gf, co, ii, ij, gg, gh, cp, gi, cq, gj int64
	var gk, aP, gl, gm, gn, ik int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, gB, gE, gK, gP, gS, hb, hc, he, hm, hr, hu, hA, hF, hI
	gp = m.G0
	l = gp - 48
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	hN = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = base.I32_trunc_sat_f64_u(hN)
	cr = *(*int32)(unsafe.Add(a, uint32(c+aQ)))
	if cr != -1 {
		r = cr
		goto I
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hU
	cs = l + 16
	aG = float64(0)
	gq = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	hO = *(*float64)(unsafe.Add(a, uint32(cs)))
	ah = ct + base.I32_trunc_sat_f64_u(hO)
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ct+(gr-ai)+-4)))
	if aj < gq {
		w = aG
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if -1 < cu {
		aT = cu
		goto o
	}
	hV = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	L = base.I32_wrap_i64(hV)
	if 83 <= L {
		goto J
	}
	N = 1
h:
	aR = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if -1 < aR {
		goto K
	}
	if aj < ai {
		w = aG
		goto e
	}
	aH = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aj-ai), base.F64_convert_i32_u(N)))
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aS = base.I32_trunc_sat_f64_s(aH)
L:
	if aS < 0 {
		w = aG
		goto e
	}
	aT = aS
o:
	w = base.F64_convert_i32_u(aT)
e:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	cx = base.I32_trunc_sat_f64_s(w)
M:
	r = cx
I:
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ak = r << 1
	cy = ak + 6
	if uint32(cy) < 8193 {
		goto N
	}
	cz = 67
	gu = m.G0
	C = gu - 32
	m.G0 = C
	O = cy
r:
	gv = *(*int32)(unsafe.Add(a, _consts[25]))
	if gv != 0 {
		goto O
	}
	Fn1762(m)
	a = m.M
	goto r
J:
	if !(85 <= uint32(L)) {
		N = 2
		goto h
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto h
	}
	if L == 90 {
		goto P
	}
	cv = 8
Q:
	if L == 89 {
		goto R
	}
	cw = cv
S:
	N = cw
	goto h
P:
	cv = 4
	goto Q
R:
	cw = 2
	goto S
p:
	gs = Fn1747(m, aH)
	a = m.M
	aS = gs
	goto L
K:
	if aR*N+ai <= aj {
		aT = aR
		goto o
	}
	w = aG
	goto e
q:
	gt = Fn1747(m, w)
	a = m.M
	cx = gt
	goto M
i:
	if uint32(aQ) < 2147483647 {
		goto T
	}
	t = 2147483647
U:
	ce = base.F64_convert_i32_u(s)
	if fJ == 67 {
		goto V
	}
	gT = m.G0
	f = gT - 64
	m.G0 = f
	if l2 != 0 {
		goto W
	}
	cH = 33731488
X:
	aM = *(*int64)(unsafe.Add(a, uint32(cH)))
	if l2 != 0 {
		goto Y
	}
	cI = 33731480
Z:
	ad = *(*float64)(unsafe.Add(a, uint32(cI)))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ad
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = f2
	f3 = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = f2
	h6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h6
	cJ = Fn1863(m, f+16, f)
	a = m.M
	if cJ != 2 {
		cL = cJ
		goto aa
	}
	if base.I32_wrap_i64(aM) == 2 {
		ae = ad
		goto c
	}
	if aM&4294967167 != 67 {
		ae = ad
		goto c
	}
	cK = base.I32_trunc_sat_f64_u(ad)
	if cK == 0 {
		goto ab
	}
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	gW = *(*int32)(unsafe.Add(a, uint32(gV+cK)))
	cL = base.B2i32(gW == gU)
aa:
	if cL == 0 {
		ae = ad
		goto c
	}
ab:
	if l2 != 0 {
		goto ac
	}
	cM = 3
ad:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	cN = Fn1738(m, gZ, gX)
	a = m.M
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto ae
	}
	aZ = cO
af:
	i = 0
	ao = gY + aZ
ag:
	if 127 < uint32(i) {
		goto ah
	}
	if l2 != 0 {
		goto ai
	}
	if uint32(i+-65) < 26 {
		goto aj
	}
	cP = i
ak:
	cT = cP
al:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cT)
am:
	i = i + 1
	ao = ao + 2
	goto ag
N:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+13)>>3))+uint32(_consts[46]))))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[2]))))
	aW = cC * 12
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	gF = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4])))
	if uint32(gF) <= uint32(am) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3]))) = am + cD
	gG = *(*int32)(unsafe.Add(a, _consts[5]))
	gH = 67
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(am)>>4)))) = uint8(gH)
	s = am
	goto i
ao:
	s = cB
	goto i
ap:
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = gC
	*(*int32)(unsafe.Add(a, uint32(C))) = O
	h0 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(h0) >> 20)
	gD = *(*int32)(unsafe.Add(a, _consts[49]))
	gE = Fn1732(m, gD, 33561946, C)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = C + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = al + cA
	gA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gA+int32(uint32(al)>>4)))) = uint8(cz)
	cB = al
	goto s
O:
	gw = 0
	hW = *(*int64)(unsafe.Add(a, _consts[50]))
	hX = *(*int64)(unsafe.Add(a, _consts[51]))
	fK = hW + hX
	cf = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	hY = *(*int64)(unsafe.Add(a, _consts[53]))
	if hY < 51 {
		ch = cf
		goto ar
	}
	hZ = *(*int64)(unsafe.Add(a, _consts[54]))
	fL = hZ << 1
	fM = 134217728
	if fL < fM {
		goto as
	}
	cg = fM
at:
	if cf < cg {
		goto au
	}
	fN = cf
av:
	ch = fN
ar:
	fO = 134217728
	fP = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	if uint64(fP) < uint64(fO) {
		goto aw
	}
	aK = 0
ax:
	fQ = 1048576
	if uint64(fQ) < uint64(aK) {
		goto ay
	}
	fR = fQ
az:
	if uint64(aK) < uint64(ch) {
		goto aA
	}
	fS = ch
aB:
	if fK < fS {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn1781(m, fK)
	a = m.M
aC:
	if uint32(O) < 8193 {
		goto aD
	}
	gx = Fn1782(m, O, cz)
	a = m.M
	cB = gx
	goto s
as:
	cg = fL
	goto at
au:
	fN = cg
	goto av
aw:
	aK = int64(uint64(fO-fP) >> 2)
	goto ax
ay:
	fR = aK
	goto az
aA:
	fS = fR
	goto aB
aD:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[46]))))
	gy = Fn1780(m, aU)
	a = m.M
	if gy == 0 {
		goto ap
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[2]))))
	aV = aU * 12
	al = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	gz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(gz) <= uint32(al) {
		O = cA
		goto r
	}
	goto aq
an:
	cE = 67
	gI = m.G0
	D = gI - 32
	m.G0 = D
	P = cD
t:
	gJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if gJ != 0 {
		goto aE
	}
	Fn1762(m)
	a = m.M
	goto t
aF:
	s = cG
	goto i
aG:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = gQ
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	h5 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(h5) >> 20)
	gR = *(*int32)(unsafe.Add(a, _consts[49]))
	gS = Fn1732(m, gR, 33561946, D)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = D + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3]))) = an + cF
	gO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gO+int32(uint32(an)>>4)))) = uint8(cE)
	cG = an
	goto u
aE:
	gK = 0
	h1 = *(*int64)(unsafe.Add(a, _consts[50]))
	h2 = *(*int64)(unsafe.Add(a, _consts[51]))
	fT = h1 + h2
	ci = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	h3 = *(*int64)(unsafe.Add(a, _consts[53]))
	if h3 < 51 {
		ck = ci
		goto aI
	}
	h4 = *(*int64)(unsafe.Add(a, _consts[54]))
	fU = h4 << 1
	fV = 134217728
	if fU < fV {
		goto aJ
	}
	cj = fV
aK:
	if ci < cj {
		goto aL
	}
	fW = ci
aM:
	ck = fW
aI:
	fX = 134217728
	fY = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	if uint64(fY) < uint64(fX) {
		goto aN
	}
	aL = 0
aO:
	fZ = 1048576
	if uint64(fZ) < uint64(aL) {
		goto aP
	}
	f0 = fZ
aQ:
	if uint64(aL) < uint64(ck) {
		goto aR
	}
	f1 = ck
aS:
	if fT < f1 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn1781(m, fT)
	a = m.M
aT:
	if uint32(P) < 8193 {
		goto aU
	}
	gL = Fn1782(m, P, cE)
	a = m.M
	cG = gL
	goto u
aJ:
	cj = fU
	goto aK
aL:
	fW = cj
	goto aM
aN:
	aL = int64(uint64(fX-fY) >> 2)
	goto aO
aP:
	f0 = aL
	goto aQ
aR:
	f1 = f0
	goto aS
aU:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[46]))))
	gM = Fn1780(m, aX)
	a = m.M
	if gM == 0 {
		goto aG
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[2]))))
	aY = aX * 12
	an = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
	gN = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4])))
	if uint32(gN) <= uint32(an) {
		P = cF
		goto t
	}
	goto aH
T:
	t = aQ
	goto U
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = fI
	m.G0 = l + 48
	return
w:
	if r <= Q {
		fC = Q
		fH = ce
		goto aV
	}
	if l2 != 0 {
		goto aW
	}
	n = 3
aX:
	if l2 != 0 {
		goto aY
	}
	ds = 36360
aZ:
	bb = c + ds
	bc = c + t
	b = Q
	h = Q
	k = ce
	y = r
a0:
	if fJ != 67 {
		goto a1
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(bc+h<<1)+4)))
	d = g8
a2:
	if 127 < uint32(d) {
		goto a3
	}
	if l2 == 0 {
		goto a4
	}
	if uint32(d+-97) < 26 {
		goto a5
	}
	dt = d
a6:
	dv = dt
a7:
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(dw)%32))+4)) = uint16(dv)
	dx = b + dw
	if dx < b {
		goto a8
	}
	dy = dx
a9:
	o = dy
	p = h
	q = k
	v = y
a:
	fB = p + 1
	if fB < p {
		goto ba
	}
	cd = fB
bb:
	if cd < r {
		b = o
		h = cd
		k = q
		y = v
		goto a0
	}
	fC = o
	fH = q
aV:
	fD = base.I32_trunc_sat_f64_u(fH)
	*(*int32)(unsafe.Add(a, uint32(c+fD))) = fC
	fI = base.F64_convert_i32_u(fD)
	goto v
V:
	if ak < 1 {
		goto x
	}
	ap = ak + t
	a0 = t
	cU = 0
bc:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+4+a0))))
	cV = cU | g0
	cW = a0 + 2
	if cW < ap {
		a0 = cW
		cU = cV
		goto bc
	}
	if 127 < cV {
		goto bd
	}
	cX = 2147483647
	if uint32(s) < uint32(cX) {
		goto be
	}
	a1 = cX
bf:
	if l2 == 0 {
		goto bg
	}
	cY = c + 4
	a2 = cY + a1
	a3 = t
bh:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+a3))))
	if uint32((a4+-97)&65535) < 26 {
		goto bi
	}
	cZ = a4
bj:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(cZ)
	c0 = 2
	c1 = a3 + c0
	if c1 < ap {
		a2 = a2 + c0
		a3 = c1
		goto bh
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+s))) = r
	fI = ce
	goto v
bk:
	Q = 0
	dr = base.I32_trunc_sat_f64_u(ae)
	goto w
W:
	cH = 33731472
	goto X
Y:
	cI = 33731464
	goto Z
c:
	m.G0 = f + 64
	goto bk
ac:
	cM = 2
	goto ad
ae:
	aZ = cN
	goto af
ah:
	cR = Fn948(m, cM, i)
	a = m.M
	if 1114111 < cR {
		goto bl
	}
	cS = cR
bm:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cS)
	if i != 1535 {
		goto am
	}
	aI = base.F64_convert_i32_u(aZ)
	if l2 == 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	*(*float64)(unsafe.Add(a, _consts[56])) = aI
	ae = aI
	goto c
ai:
	if uint32(i+-97) < 26 {
		goto bo
	}
	cQ = i
bp:
	cT = cQ
	goto al
aj:
	cP = i + 32
	goto ak
bo:
	cQ = i + -32
	goto bp
bl:
	cS = 0
	goto bm
bn:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	*(*float64)(unsafe.Add(a, _consts[58])) = aI
	ae = aI
	goto c
bd:
	c6 = c + 4
	c7 = 2147483647
	if uint32(s) < uint32(c7) {
		goto bq
	}
	c8 = c7
br:
	g1 = m.G0
	g = g1 - 64
	m.G0 = g
	if l2 != 0 {
		goto bs
	}
	c9 = 33731488
bt:
	aN = *(*int64)(unsafe.Add(a, uint32(c9)))
	if l2 != 0 {
		goto bu
	}
	da = 33731480
bv:
	af = *(*float64)(unsafe.Add(a, uint32(da)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = af
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = f4
	f5 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = f4
	h7 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h7
	db = Fn1863(m, g+16, g)
	a = m.M
	if db != 2 {
		dd = db
		goto bw
	}
	if base.I32_wrap_i64(aN) == 2 {
		ag = af
		goto d
	}
	if aN&4294967167 != 67 {
		ag = af
		goto d
	}
	dc = base.I32_trunc_sat_f64_u(af)
	if dc == 0 {
		goto bx
	}
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+dc)))
	dd = base.B2i32(g4 == g2)
bw:
	if dd == 0 {
		ag = af
		goto d
	}
bx:
	if l2 != 0 {
		goto by
	}
	de = 3
bz:
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	df = Fn1738(m, g7, g5)
	a = m.M
	dg = 2147483647
	if uint32(df) < uint32(dg) {
		goto bA
	}
	a8 = dg
bB:
	j = 0
	aq = g6 + a8
bC:
	if 127 < uint32(j) {
		goto bD
	}
	if l2 != 0 {
		goto bE
	}
	if uint32(j+-65) < 26 {
		goto bF
	}
	dh = j
bG:
	dl = dh
bH:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(dl)
bI:
	j = j + 1
	aq = aq + 2
	goto bC
be:
	a1 = s
	goto bf
bg:
	c2 = c + 4
	a5 = c2 + a1
	a6 = t
bJ:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c2+a6))))
	if uint32((a7+-65)&65535) < 26 {
		goto bK
	}
	c3 = a7
bL:
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(c3)
	c4 = 2
	c5 = a6 + c4
	if c5 < ap {
		a5 = a5 + c4
		a6 = c5
		goto bJ
	}
	goto x
bi:
	cZ = a4 + -32
	goto bj
bK:
	c3 = a7 | 32
	goto bL
bq:
	c8 = s
	goto br
bM:
	ar = t
	a9 = c6 + c8
bN:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c6+ar))))
	if 127 < uint32(x) {
		dq = ar
		goto bO
	}
	if l2 == 0 {
		goto bP
	}
	if uint32((x+-97)&65535) < 26 {
		goto bQ
	}
	dm = x
bR:
	do = dm
bS:
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(do)
	dp = 2
	ba = ar + dp
	if ba < ap {
		ar = ba
		a9 = a9 + dp
		goto bN
	}
	dq = ba
bO:
	Q = (dq - t) >> 1
	dr = base.I32_trunc_sat_f64_u(ag)
	goto w
bs:
	c9 = 33731472
	goto bt
bu:
	da = 33731464
	goto bv
d:
	m.G0 = g + 64
	goto bM
by:
	de = 2
	goto bz
bA:
	a8 = df
	goto bB
bD:
	dj = Fn948(m, de, j)
	a = m.M
	if 1114111 < dj {
		goto bT
	}
	dk = dj
bU:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(dk)
	if j != 1535 {
		goto bI
	}
	aJ = base.F64_convert_i32_u(a8)
	if l2 == 0 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	*(*float64)(unsafe.Add(a, _consts[56])) = aJ
	ag = aJ
	goto d
bE:
	if uint32(j+-97) < 26 {
		goto bW
	}
	di = j
bX:
	dl = di
	goto bH
bF:
	dh = j + 32
	goto bG
bW:
	di = j + -32
	goto bX
bT:
	dk = 0
	goto bU
bV:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	*(*float64)(unsafe.Add(a, _consts[58])) = aJ
	ag = aJ
	goto d
bP:
	if uint32((x+-65)&65535) < 26 {
		goto bY
	}
	dn = x
bZ:
	do = dn
	goto bS
bQ:
	dm = x + -32
	goto bR
bY:
	dn = x | 32
	goto bZ
aW:
	n = 2
	goto aX
aY:
	ds = 35536
	goto aZ
a1:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+h)+4)))
	d = g9
	goto a2
a3:
	if 1535 < uint32(d) {
		goto b0
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+dr+d<<1))))
	if l2 != 0 {
		goto y
	}
	if d != 931 {
		goto y
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = h9
	dz = l + 32
	J = float64(0)
	dA = h + -1
	if dA < 0 {
		B = J
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	hP = *(*float64)(unsafe.Add(a, uint32(l)))
	be = base.I32_trunc_sat_f64_u(hP)
	bf = *(*int32)(unsafe.Add(a, uint32(as+be)))
	E = as + 34540
	dB = 2147483647
	if uint32(be) < uint32(dB) {
		goto b1
	}
	dC = dB
b2:
	at = as + dC
	R = dA
b3:
	au = R + -1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(at+R<<1)+4)))
	if R != 0 {
		goto b4
	}
	T = au
	z = S
j:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = av
	bg = av
	bh = av
	dE = av
b5:
	bi = bg + 1
	dF = int32(*(*int8)(unsafe.Add(a, uint32(E+bg))))
	bj = int32(int64(dF&127<<(uint(bh)%32)) | int64(dE))
	if dF < 0 {
		bg = bi
		bh = bh + 7
		dE = bj
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bi
	if bj < 1 {
		goto z
	}
	dG = 0
	dH = bi
	dI = dG
	dJ = dG
b6:
	dK = 0
	bk = dH
	bl = dK
	dL = dK
b7:
	bm = bk + 1
	dM = int32(*(*int8)(unsafe.Add(a, uint32(E+bk))))
	dN = int32(int64(dM&127<<(uint(bl)%32)) | int64(dL))
	if dM < 0 {
		bk = bm
		bl = bl + 7
		dL = dN
		goto b7
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bm
	bn = bm
	bo = dO
	dP = dO
b8:
	bp = bn + 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(E+bn))))
	dR = int32(int64(dQ&127<<(uint(bo)%32)) | int64(dP))
	if dQ < 0 {
		bn = bp
		bo = bo + 7
		dP = dR
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bp
	dS = dN + dJ
	if z < dS {
		goto z
	}
	dT = dR + dS
	if z <= dT {
		goto b9
	}
	dU = 1
	dV = dI + dU
	if dV != bj {
		dH = bp
		dI = dV
		dJ = dT + dU
		goto b6
	}
z:
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = aw
	F = as + 34180
	bq = aw
	br = aw
	dW = aw
ca:
	bs = bq + 1
	dX = int32(*(*int8)(unsafe.Add(a, uint32(F+bq))))
	bt = int32(int64(dX&127<<(uint(br)%32)) | int64(dW))
	if dX < 0 {
		bq = bs
		br = br + 7
		dW = bt
		goto ca
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bs
	if bt < 1 {
		B = J
		goto b
	}
	dY = 0
	dZ = bs
	d0 = dY
	d1 = dY
cb:
	d2 = 0
	bu = dZ
	bv = d2
	d3 = d2
cc:
	bw = bu + 1
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(F+bu))))
	d5 = int32(int64(d4&127<<(uint(bv)%32)) | int64(d3))
	if d4 < 0 {
		bu = bw
		bv = bv + 7
		d3 = d5
		goto cc
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bw
	bx = bw
	by = d6
	d7 = d6
cd:
	bz = bx + 1
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(F+bx))))
	d9 = int32(int64(d8&127<<(uint(by)%32)) | int64(d7))
	if d8 < 0 {
		bx = bz
		by = by + 7
		d7 = d9
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bz
	ea = d5 + d1
	if z < ea {
		B = J
		goto b
	}
	eb = d9 + ea
	if z <= eb {
		goto ce
	}
	ec = 1
	ed = d0 + ec
	if ed != bt {
		dZ = bz
		d0 = ed
		d1 = eb + ec
		goto cb
	}
	B = J
b:
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(dz))) = B
	hQ = *(*float64)(unsafe.Add(a, uint32(l)+32))
	if base.F64_ne(hQ, float64(0)) != 0 {
		eR = 962
		goto cf
	}
y:
	if bd != 0 {
		goto cg
	}
	bU = 1114112
ch:
	if 1535 < uint32(bU) {
		fa = d
		u = h
		G = bU
		goto A
	}
	eR = bd
cf:
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(eS)%32))+4)) = uint16(eR)
	eT = b + eS
	if eT < b {
		goto ci
	}
	eU = eT
cj:
	o = eU
	p = h
	q = k
	v = y
	goto a
a4:
	if uint32(d+-65) < 26 {
		goto ck
	}
	du = d
cl:
	dv = du
	goto a7
a5:
	dt = d + -32
	goto a6
ck:
	du = d | 32
	goto cl
a8:
	dy = 2147483647
	goto a9
cm:
	fA = c + base.I32_trunc_sat_f64_u(k) + b<<1
	hL = G&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(fA)+6)) = uint16(hL)
	hM = int32(uint32(G+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(fA)+4)) = uint16(hM)
	o = b + 2
	p = u
	q = k
	v = y
	goto a
B:
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(fx)%32))+4)) = uint16(fv)
	fy = b + fx
	if fy < b {
		goto cn
	}
	fz = fy
co:
	o = fz
	p = fw
	q = k
	v = y
	goto a
A:
	if G < 1114112 {
		goto cp
	}
	fb = r + (u ^ -1)
	fc = b + 3
	if y < fb+fc {
		goto cq
	}
	K = k
	ab = y
	fp = b << 1
cr:
	hJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	ca = hJ >> 2
	if ca < 1 {
		goto k
	}
	cb = bb + 4
	ac = bb + 8 + ca<<1
	fq = ca
cs:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if fa != hK {
		goto ct
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(ac+-4))))
	if fr == 0 {
		goto k
	}
	cc = c + base.I32_trunc_sat_f64_u(K) + fp + 4
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(fr)
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(ac+-2))))
	if fs != 0 {
		goto cu
	}
	o = 1 + b
	p = u
	q = K
	v = ab
	goto a
b0:
	bV = h + 1
	if bV < r {
		goto cv
	}
	e = d
	X = h
l:
	if e&-2048 != 55296 {
		goto cw
	}
	fv = e
	fw = X
	goto B
b1:
	dC = be
	goto b2
cx:
	B = J
	goto b
b4:
	if S&64512 != 56320 {
		T = au
		z = S
		goto j
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(at+au<<1)+4)))
	if dD&64512 != 55296 {
		T = au
		z = S
		goto j
	}
	T = R + -2
	z = S + dD<<10 + -56613888
	goto j
b9:
	if 0 <= T {
		R = T
		goto b3
	}
	goto cx
ce:
	ee = h + 1
	if bf <= ee {
		goto f
	}
	ax = ee
cy:
	ef = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(at+ax<<(uint(ef)%32))+4)))
	V = ax + ef
	if V < bf {
		goto cz
	}
	W = V
	A = U
m:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = ay
	bA = ay
	bB = ay
	eh = ay
cA:
	bC = bA + 1
	ei = int32(*(*int8)(unsafe.Add(a, uint32(E+bA))))
	bD = int32(int64(ei&127<<(uint(bB)%32)) | int64(eh))
	if ei < 0 {
		bA = bC
		bB = bB + 7
		eh = bD
		goto cA
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bC
	if bD < 1 {
		goto C
	}
	ej = 0
	ek = bC
	el = ej
	em = ej
cB:
	en = 0
	bE = ek
	bF = en
	eo = en
cC:
	bG = bE + 1
	ep = int32(*(*int8)(unsafe.Add(a, uint32(E+bE))))
	eq = int32(int64(ep&127<<(uint(bF)%32)) | int64(eo))
	if ep < 0 {
		bE = bG
		bF = bF + 7
		eo = eq
		goto cC
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bG
	bH = bG
	bI = er
	es = er
cD:
	bJ = bH + 1
	et = int32(*(*int8)(unsafe.Add(a, uint32(E+bH))))
	eu = int32(int64(et&127<<(uint(bI)%32)) | int64(es))
	if et < 0 {
		bH = bJ
		bI = bI + 7
		es = eu
		goto cD
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bJ
	ev = eq + em
	if A < ev {
		goto C
	}
	ew = eu + ev
	if A <= ew {
		goto cE
	}
	ex = 1
	ey = el + ex
	if ey != bD {
		ek = bJ
		el = ey
		em = ew + ex
		goto cB
	}
C:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = az
	bK = az
	bL = az
	ez = az
cF:
	bM = bK + 1
	eA = int32(*(*int8)(unsafe.Add(a, uint32(F+bK))))
	bN = int32(int64(eA&127<<(uint(bL)%32)) | int64(ez))
	if eA < 0 {
		bK = bM
		bL = bL + 7
		ez = bN
		goto cF
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bM
	if bN < 1 {
		goto f
	}
	eB = 0
	eC = bM
	eD = eB
	eE = eB
cG:
	eF = 0
	bO = eC
	eG = eF
	bP = eF
cH:
	bQ = bO + 1
	eH = int32(*(*int8)(unsafe.Add(a, uint32(F+bO))))
	eI = int32(int64(eH&127<<(uint(bP)%32)) | int64(eG))
	if eH < 0 {
		bO = bQ
		eG = eI
		bP = bP + 7
		goto cH
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bQ
	bR = bQ
	bS = eJ
	eK = eJ
cI:
	bT = bR + 1
	eL = int32(*(*int8)(unsafe.Add(a, uint32(F+bR))))
	eM = int32(int64(eL&127<<(uint(bS)%32)) | int64(eK))
	if eL < 0 {
		bR = bT
		bS = bS + 7
		eK = eM
		goto cI
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bT
	eN = eI + eE
	if A < eN {
		goto f
	}
	eO = eM + eN
	if A <= eO {
		B = J
		goto b
	}
	eP = 1
	eQ = eD + eP
	if eQ != bN {
		eC = bT
		eD = eQ
		eE = eO + eP
		goto cG
	}
f:
	B = float64(1)
	goto b
cz:
	if U&64512 != 55296 {
		W = V
		A = U
		goto m
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(at+V<<1)+4)))
	if eg&64512 != 56320 {
		W = V
		A = U
		goto m
	}
	W = ax + 2
	A = U<<10 + eg + -56613888
	goto m
cE:
	if W < bf {
		ax = W
		goto cy
	}
	goto f
cg:
	bU = bd
	goto ch
ci:
	eU = 2147483647
	goto cj
cv:
	if d&64512 != 55296 {
		e = d
		X = h
		goto l
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bc+bV<<1)+4)))
	if eV&64512 != 56320 {
		e = d
		X = h
		goto l
	}
	e = d<<10 + eV + -56613888
	X = bV
	goto l
cw:
	ha = m.G0
	bW = ha - 16
	m.G0 = bW
	Fn868(m, bW, n)
	a = m.M
	hb = base.B2i32(n == 2)
	if n == 2 {
		goto cJ
	}
	eW = 33731176
cK:
	hc = base.B2i32(n == 1)
	if n == 1 {
		goto cL
	}
	eX = eW
cM:
	if n != 0 {
		goto cN
	}
	eY = 33731128
cO:
	hR = *(*float64)(unsafe.Add(a, uint32(eY)))
	eZ = base.I32_trunc_sat_f64_u(hR)
	if n == 2 {
		goto cP
	}
	e0 = 33732012
cQ:
	if n == 1 {
		goto cR
	}
	e1 = e0
cS:
	if n != 0 {
		goto cT
	}
	e2 = 33732000
cU:
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = e3 + -1
	if e4 < 1 {
		goto cV
	}
	hd = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = hd
	bY = e4
cW:
	e6 = 1
	bZ = int32(uint32(bY+bX+e6) >> (uint(e6) % 32))
	b0 = *(*int32)(unsafe.Add(a, uint32(e5+eZ+bZ<<4)))
	he = base.B2i32(e < b0)
	if e < b0 {
		goto cX
	}
	aA = bZ
cY:
	if e < b0 {
		goto cZ
	}
	b1 = bY
c0:
	if aA < b1 {
		bX = aA
		bY = b1
		goto cW
	}
	e7 = aA << 4
	e8 = e5
c1:
	aB = e8 + eZ + e7
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if e < e9 {
		Y = e
		goto g
	}
	b2 = e - e9
	fE = base.F64_convert_i32_s(b2)
	hh = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fF = base.F64_convert_i32_s(b3)
	if b2 < 1 {
		goto D
	}
	if b3 < 1 {
		goto D
	}
	hi = base.I32_rem_u_s(b2, b3)
	fG = base.F64_convert_i32_u(hi)
c2:
	if base.F64_ne(fG, float64(0)) != 0 {
		Y = e
		goto g
	}
	if base.F64_ge(base.F64_div(fE, fF), base.F64_convert_i32_s(hh)) != 0 {
		Y = e
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	Y = hj + e
g:
	m.G0 = bW + 16
	fa = e
	u = X
	G = Y
	goto A
cJ:
	eW = 33731160
	goto cK
cL:
	eX = 33731144
	goto cM
cN:
	eY = eX
	goto cO
cV:
	if e3 == 0 {
		Y = e
		goto g
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = hf
	e8 = hg
	goto c1
cP:
	e0 = 33732008
	goto cQ
cR:
	e1 = 33732004
	goto cS
cT:
	e2 = e1
	goto cU
cX:
	aA = bX
	goto cY
cZ:
	b1 = bZ + -1
	goto c0
D:
	hS = Fn1903(m, fE, fF)
	a = m.M
	fG = hS
	goto c2
cp:
	if 65536 <= G {
		goto cm
	}
	fv = G
	fw = u
	goto B
cq:
	fd = fb*3 + fc
	fe = fd << 1
	ff = fe + 6
	if uint32(ff) < 8193 {
		goto c3
	}
	fg = 67
	hk = m.G0
	H = hk - 32
	m.G0 = H
	Z = ff
E:
	hl = *(*int32)(unsafe.Add(a, _consts[25]))
	if hl != 0 {
		goto c4
	}
	Fn1762(m)
	a = m.M
	goto E
n:
	b9 = b << 1
	if b9 == 0 {
		goto c5
	}
	fo = 4
	base.MemoryCopy(m, c+aF+fo, c+base.I32_trunc_sat_f64_u(k)+fo, b9)
c5:
	K = base.F64_convert_i32_u(aF)
	ab = fd
	fp = b9
	goto cr
c3:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fe+13)>>3))+uint32(_consts[46]))))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj<<1)+uint32(_consts[2]))))
	b6 = fj * 12
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[3])))
	hv = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[4])))
	if uint32(hv) <= uint32(aD) {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[3]))) = aD + fk
	hw = *(*int32)(unsafe.Add(a, _consts[5]))
	hx = 67
	*(*uint8)(unsafe.Add(a, uint32(hw+int32(uint32(aD)>>4)))) = uint8(hx)
	aF = aD
	goto n
c7:
	aF = fi
	goto n
c8:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = hs
	*(*int32)(unsafe.Add(a, uint32(H))) = Z
	ie = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(ie) >> 20)
	ht = *(*int32)(unsafe.Add(a, _consts[49]))
	hu = Fn1732(m, ht, 33561946, H)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = H + 32
	goto c7
c9:
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[3]))) = aC + fh
	hq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(aC)>>4)))) = uint8(fg)
	fi = aC
	goto F
c4:
	hm = 0
	ia = *(*int64)(unsafe.Add(a, _consts[50]))
	ib = *(*int64)(unsafe.Add(a, _consts[51]))
	f6 = ia + ib
	cl = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	ic = *(*int64)(unsafe.Add(a, _consts[53]))
	if ic < 51 {
		cn = cl
		goto da
	}
	id = *(*int64)(unsafe.Add(a, _consts[54]))
	f7 = id << 1
	f8 = 134217728
	if f7 < f8 {
		goto db
	}
	cm = f8
dc:
	if cl < cm {
		goto dd
	}
	f9 = cl
de:
	cn = f9
da:
	ga = 134217728
	gb = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	if uint64(gb) < uint64(ga) {
		goto df
	}
	aO = 0
dg:
	gc = 1048576
	if uint64(gc) < uint64(aO) {
		goto dh
	}
	gd = gc
di:
	if uint64(aO) < uint64(cn) {
		goto dj
	}
	ge = cn
dk:
	if f6 < ge {
		goto dl
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn1781(m, f6)
	a = m.M
dl:
	if uint32(Z) < 8193 {
		goto dm
	}
	hn = Fn1782(m, Z, fg)
	a = m.M
	fi = hn
	goto F
db:
	cm = f7
	goto dc
dd:
	f9 = cm
	goto de
df:
	aO = int64(uint64(ga-gb) >> 2)
	goto dg
dh:
	gd = aO
	goto di
dj:
	ge = gd
	goto dk
dm:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[46]))))
	ho = Fn1780(m, b4)
	a = m.M
	if ho == 0 {
		goto c8
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[2]))))
	b5 = b4 * 12
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[3])))
	hp = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	if uint32(hp) <= uint32(aC) {
		Z = fh
		goto E
	}
	goto c9
c6:
	fl = 67
	hy = m.G0
	I = hy - 32
	m.G0 = I
	aa = fk
G:
	hz = *(*int32)(unsafe.Add(a, _consts[25]))
	if hz != 0 {
		goto dn
	}
	Fn1762(m)
	a = m.M
	goto G
do:
	aF = fn
	goto n
dp:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(I+16))) = hG
	*(*int32)(unsafe.Add(a, uint32(I))) = aa
	ik = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = int64(uint64(ik) >> 20)
	hH = *(*int32)(unsafe.Add(a, _consts[49]))
	hI = Fn1732(m, hH, 33561946, I)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = I + 32
	goto do
dq:
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[3]))) = aE + fm
	hE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(aE)>>4)))) = uint8(fl)
	fn = aE
	goto H
dn:
	hA = 0
	ig = *(*int64)(unsafe.Add(a, _consts[50]))
	ih = *(*int64)(unsafe.Add(a, _consts[51]))
	gf = ig + ih
	co = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	ii = *(*int64)(unsafe.Add(a, _consts[53]))
	if ii < 51 {
		cq = co
		goto dr
	}
	ij = *(*int64)(unsafe.Add(a, _consts[54]))
	gg = ij << 1
	gh = 134217728
	if gg < gh {
		goto ds
	}
	cp = gh
dt:
	if co < cp {
		goto du
	}
	gi = co
dv:
	cq = gi
dr:
	gj = 134217728
	gk = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	if uint64(gk) < uint64(gj) {
		goto dw
	}
	aP = 0
dx:
	gl = 1048576
	if uint64(gl) < uint64(aP) {
		goto dy
	}
	gm = gl
dz:
	if uint64(aP) < uint64(cq) {
		goto dA
	}
	gn = cq
dB:
	if gf < gn {
		goto dC
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn1781(m, gf)
	a = m.M
dC:
	if uint32(aa) < 8193 {
		goto dD
	}
	hB = Fn1782(m, aa, fl)
	a = m.M
	fn = hB
	goto H
ds:
	cp = gg
	goto dt
du:
	gi = cp
	goto dv
dw:
	aP = int64(uint64(gj-gk) >> 2)
	goto dx
dy:
	gm = aP
	goto dz
dA:
	gn = gm
	goto dB
dD:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[46]))))
	hC = Fn1780(m, b7)
	a = m.M
	if hC == 0 {
		goto dp
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[2]))))
	b8 = b7 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[3])))
	hD = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[4])))
	if uint32(hD) <= uint32(aE) {
		aa = fm
		goto G
	}
	goto dq
k:
	o = 0 + b
	p = u
	q = K
	v = ab
	goto a
ct:
	fu = fq + -1
	if fu != 0 {
		cb = cb + 2
		ac = ac + 6
		fq = fu
		goto cs
	}
	goto k
cu:
	*(*uint16)(unsafe.Add(a, uint32(cc)+2)) = uint16(fs)
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ft == 0 {
		o = 2 + b
		p = u
		q = K
		v = ab
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(cc)+4)) = uint16(ft)
	o = 3 + b
	p = u
	q = K
	v = ab
	goto a
cn:
	fz = 2147483647
	goto co
ba:
	cd = 2147483647
	goto bb
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, c, bX, d, E, aJ, bY, aK, F, bZ, G, H, aL, v, aM, aN int32
	var w, ab, b0, ac, ad, b1, aO, i, aP, I, o, J, ae, af, ag, ah int32
	var aQ, x, ai, b2, aR, j, f, aS, aT, aU, aV, aW, b3, p, y, b4 int32
	var b5, b6, aj, b7, aX, ak, K, b8, b9, aY, ca, cb, cc, cd, aZ, a0 int32
	var al, L, ce, cf, cg, a1, ch, q, z, ci, cj, ck, am, cl, a2, an int32
	var N, cm, cn, a3, co, cp, cq, cr, r, a4, s, a5, ao, a6, ap, O int32
	var P, Q, cs, a7, ct, a8, cu, cv, aq, ar, a9, as, at, ba, cw, bb int32
	var bc, bd, e, g, h, cx, cy, be, bf, b, bg, au, bh, bi, k, cz int32
	var cA, cB, cC, R, cD, cE, cF, cG, bj, bk, av, bl, bm, aw, bn, bo int32
	var ax, cH, cI, bp, bq, A, S, t, T, u, U, V, ay, cJ, cK, cL int32
	var br, az, cM, bs, cN, cO, bt, aA, cP, bu, cQ, cR, bv, aB, cS, bw int32
	var cT, cU, W, B, C, bx, aC, by, bz, bA, bB, bC int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, D, c5, c6, bD, aD, c7 int64
	var c8, bE, bF, aE, bG, aF, bH, bI, X, bJ, bK, bL, c9, da, db, bM int64
	var aG, dc, dd, bN, bO, aH, bP, aI, bQ, bR, Y, bS, bT, bU, de int64
	var df, Z, dg, aa, l, bV, n float64
	_, _, _, _, _, _ = b5, ca, cd, cj, co, cr
	bW = m.G0
	c = bW - 48
	m.G0 = c
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cV&4294967167 != 67 {
		goto x
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cX
y:
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = base.I32_trunc_sat_f64_u(df)
	aJ = *(*int32)(unsafe.Add(a, uint32(d+E)))
	if aJ != -1 {
		i = aJ
		goto z
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c3
	Z = float64(0)
	bY = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*float64)(unsafe.Add(a, uint32(c)))
	F = aK + base.I32_trunc_sat_f64_u(dg)
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aK+(bZ-G)+-4)))
	if H < bY {
		l = Z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < aL {
		ad = aL
		goto i
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = base.I32_wrap_i64(c4)
	if 83 <= v {
		goto A
	}
	w = 1
d:
	ab = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < ab {
		goto B
	}
	if H < G {
		l = Z
		goto b
	}
	aa = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ac = base.I32_trunc_sat_f64_s(aa)
C:
	if ac < 0 {
		l = Z
		goto b
	}
	ad = ac
i:
	l = base.F64_convert_i32_u(ad)
b:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aO = base.I32_trunc_sat_f64_s(l)
D:
	i = aO
z:
	aP = 2147483647
	if uint32(E) < uint32(aP) {
		goto E
	}
	I = aP
F:
	o = d + I
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if D != 67 {
		goto G
	}
	if 1 <= i {
		goto H
	}
	f = 0
l:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ne(bV, float64(0)) != 0 {
		goto I
	}
	aS = 9
J:
	if D != 67 {
		goto K
	}
	aT = aS
L:
	aU = f + aT*(i-f)
	aV = aU + 6
	if uint32(aV) < 8193 {
		goto M
	}
	aW = 195
	b3 = m.G0
	p = b3 - 32
	m.G0 = p
	y = aV
m:
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b4 != 0 {
		goto N
	}
	Fn1762(m)
	a = m.M
	goto m
x:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cZ
	Fn694(m, c+32, c+16)
	a = m.M
	bX = m.ExcPending
	if bX == 0 {
		goto y
	}
n:
	return
A:
	if !(85 <= uint32(v)) {
		w = 2
		goto d
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto d
	}
	if v == 90 {
		goto O
	}
	aM = 8
P:
	if v == 89 {
		goto Q
	}
	aN = aM
R:
	w = aN
	goto d
O:
	aM = 4
	goto P
Q:
	aN = 2
	goto R
j:
	b0 = Fn1747(m, aa)
	a = m.M
	ac = b0
	goto C
B:
	if ab*w+G <= H {
		ad = ab
		goto i
	}
	l = Z
	goto b
k:
	b1 = Fn1747(m, l)
	a = m.M
	aO = b1
	goto D
E:
	I = E
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bC)
	m.G0 = c + 48
	return
a:
	if D == 67 {
		f = j
		goto l
	}
	if j == i {
		bC = E
		goto o
	}
	f = j
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	if i < 1 {
		j = aQ
		goto a
	}
	x = 0
S:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o+4+x))))
	if ai < 0 {
		j = x
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+32+int32(uint32(ai)>>3)&536870908)))
	if int32(uint32(b2)>>(uint(ai)%32))&1 == 0 {
		j = x
		goto a
	}
	aR = x + 1
	if i != aR {
		x = aR
		goto S
	}
	j = i
	goto a
H:
	J = 0
	ae = o + 4
T:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if uint32((af+-128)&65535) < 65440 {
		j = J
		goto a
	}
	switch int32(uint32(af+-32)>>5) + -1 {
	case 0:
		ag = l3
		goto p
	case 1:
		goto U
	default:
	}
	ag = l2
p:
	if int32(uint32(ag)>>(uint(af)%32))&1 == 0 {
		j = J
		goto a
	}
	ah = J + 1
	if ah < i {
		J = ah
		ae = ae + 2
		goto T
	}
	j = ah
	goto a
U:
	ag = l4
	goto p
e:
	a4 = 2147483647
	if uint32(r) < uint32(a4) {
		goto V
	}
	s = a4
W:
	if D != 67 {
		goto X
	}
	if f < 1 {
		goto c
	}
	a5 = f & 3
	if uint32(f) < 4 {
		ar = 0
		goto Y
	}
	ao = s
	a6 = 0
	ap = I
Z:
	O = d + ao
	P = 4
	Q = d + ap
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+P))))
	*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(cs)
	a7 = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Q+a7))))
	*(*uint8)(unsafe.Add(a, uint32(O+5))) = uint8(ct)
	a8 = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Q+a8))))
	*(*uint8)(unsafe.Add(a, uint32(O+a7))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Q+10))))
	*(*uint8)(unsafe.Add(a, uint32(O+7))) = uint8(cv)
	aq = a6 + P
	if f&2147483644 != aq {
		ao = ao + P
		a6 = aq
		ap = ap + a8
		goto Z
	}
	if a5 == 0 {
		goto c
	}
	ar = aq
Y:
	a9 = 4
	as = ar + s + d + a9
	at = I + ar<<1 + d + a9
	ba = a5
aa:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cw)
	bb = ba + -1
	if bb != 0 {
		as = as + 1
		at = at + 2
		ba = bb
		goto aa
	}
c:
	bd = s + f
	if i <= f {
		by = bd
		goto ab
	}
	e = d + 33632
	g = f
	h = bd
ac:
	if D != 67 {
		goto ad
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1)+4)))
	n = base.F64_convert_i32_u(cx)
ae:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b = base.I32_trunc_sat_f64_s(n)
af:
	bg = b + -32
	if 95 < uint32(bg) {
		goto r
	}
	switch int32(uint32(bg)>>5) + -1 {
	case 0:
		au = l3
		goto s
	case 1:
		goto ag
	default:
	}
	au = l2
s:
	if int32(uint32(au)>>(uint(b)%32))&1 == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(d+h)+4)) = uint8(b)
	bh = h + 1
	if bh < h {
		goto ah
	}
	bi = bh
ai:
	B = g
	C = bi
f:
	bx = B + 1
	if bx < B {
		goto aj
	}
	aC = bx
ak:
	if aC < i {
		g = aC
		h = C
		goto ac
	}
	by = C
ab:
	bz = by - s
	bA = 0
	if bA < bz {
		goto al
	}
	bB = bA
am:
	*(*int32)(unsafe.Add(a, uint32(d+r))) = bB
	bC = r
	goto o
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU+13)>>3))+uint32(_consts[46]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[2]))))
	al = aZ * 12
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	ce = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	if uint32(ce) <= uint32(L) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3]))) = L + a0
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = 195
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(L)>>4)))) = uint8(cg)
	r = L
	goto e
I:
	aS = 6
	goto J
K:
	aT = 3
	goto L
ao:
	r = aY
	goto e
ap:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = cb
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	c9 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(c9) >> 20)
	cc = *(*int32)(unsafe.Add(a, _consts[49]))
	cd = Fn1732(m, cc, 33561946, p)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3]))) = K + aX
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(K)>>4)))) = uint8(aW)
	aY = K
	goto t
N:
	b5 = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[50]))
	c6 = *(*int64)(unsafe.Add(a, _consts[51]))
	bD = c5 + c6
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	c7 = *(*int64)(unsafe.Add(a, _consts[53]))
	if c7 < 51 {
		aF = aD
		goto ar
	}
	c8 = *(*int64)(unsafe.Add(a, _consts[54]))
	bE = c8 << 1
	bF = 134217728
	if bE < bF {
		goto as
	}
	aE = bF
at:
	if aD < aE {
		goto au
	}
	bG = aD
av:
	aF = bG
ar:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	if uint64(bI) < uint64(bH) {
		goto aw
	}
	X = 0
ax:
	bJ = 1048576
	if uint64(bJ) < uint64(X) {
		goto ay
	}
	bK = bJ
az:
	if uint64(X) < uint64(aF) {
		goto aA
	}
	bL = aF
aB:
	if bD < bL {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn1781(m, bD)
	a = m.M
aC:
	if uint32(y) < 8193 {
		goto aD
	}
	b6 = Fn1782(m, y, aW)
	a = m.M
	aY = b6
	goto t
as:
	aE = bE
	goto at
au:
	bG = aE
	goto av
aw:
	X = int64(uint64(bH-bI) >> 2)
	goto ax
ay:
	bK = X
	goto az
aA:
	bL = bK
	goto aB
aD:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[46]))))
	b7 = Fn1780(m, aj)
	a = m.M
	if b7 == 0 {
		goto ap
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	ak = aj * 12
	K = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	if uint32(b8) <= uint32(K) {
		y = aX
		goto m
	}
	goto aq
an:
	a1 = 195
	ch = m.G0
	q = ch - 32
	m.G0 = q
	z = a0
u:
	ci = *(*int32)(unsafe.Add(a, _consts[25]))
	if ci != 0 {
		goto aE
	}
	Fn1762(m)
	a = m.M
	goto u
aF:
	r = a3
	goto e
aG:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	de = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(de) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[49]))
	cr = Fn1732(m, cq, 33561946, q)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3]))) = N + a2
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(N)>>4)))) = uint8(a1)
	a3 = N
	goto v
aE:
	cj = 0
	da = *(*int64)(unsafe.Add(a, _consts[50]))
	db = *(*int64)(unsafe.Add(a, _consts[51]))
	bM = da + db
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	dc = *(*int64)(unsafe.Add(a, _consts[53]))
	if dc < 51 {
		aI = aG
		goto aI
	}
	dd = *(*int64)(unsafe.Add(a, _consts[54]))
	bN = dd << 1
	bO = 134217728
	if bN < bO {
		goto aJ
	}
	aH = bO
aK:
	if aG < aH {
		goto aL
	}
	bP = aG
aM:
	aI = bP
aI:
	bQ = 134217728
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	if uint64(bR) < uint64(bQ) {
		goto aN
	}
	Y = 0
aO:
	bS = 1048576
	if uint64(bS) < uint64(Y) {
		goto aP
	}
	bT = bS
aQ:
	if uint64(Y) < uint64(aI) {
		goto aR
	}
	bU = aI
aS:
	if bM < bU {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn1781(m, bM)
	a = m.M
aT:
	if uint32(z) < 8193 {
		goto aU
	}
	ck = Fn1782(m, z, a1)
	a = m.M
	a3 = ck
	goto v
aJ:
	aH = bN
	goto aK
aL:
	bP = aH
	goto aM
aN:
	Y = int64(uint64(bQ-bR) >> 2)
	goto aO
aP:
	bT = Y
	goto aQ
aR:
	bU = bT
	goto aS
aU:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[46]))))
	cl = Fn1780(m, am)
	a = m.M
	if cl == 0 {
		goto aG
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[2]))))
	an = am * 12
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	if uint32(cm) <= uint32(N) {
		z = a2
		goto u
	}
	goto aH
V:
	s = r
	goto W
X:
	if f == 0 {
		goto c
	}
	bc = 4
	base.MemoryCopy(m, d+s+bc, o+bc, f)
	goto c
ad:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(o+g)+4)))
	n = base.F64_convert_i32_u(cy)
	goto ae
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aV
	}
	be = 2147483647
aW:
	if base.F64_ne(n, n) != 0 {
		goto aX
	}
	bf = be
aY:
	b = bf
	goto af
aV:
	be = -2147483648
	goto aW
aX:
	bf = 0
	goto aY
r:
	if base.F64_eq(bV, float64(0)) != 0 {
		goto aZ
	}
	k = d + h
	cz = 37
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(cz)
	if 255 < b {
		goto a0
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e+b>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(cB)
	B = g
	C = h + 3
	goto f
ag:
	au = l4
	goto s
ah:
	bi = 2147483647
	goto ai
aZ:
	if b&-2048 != 55296 {
		goto a1
	}
	if 56319 < uint32(b) {
		goto w
	}
	bj = g + 1
	if bj == i {
		goto w
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1+6))))
	if uint32((bk+8192)&65535) <= 64511 {
		goto a2
	}
	aw = b<<10 + bk + -56613888
	bn = bj
a3:
	bo = 18
	ax = 1
	A = int32(uint32(aw)>>(uint(bo)%32)) | 240
	S = ax
	t = aw
	T = bn
	u = bo
	U = ax
	V = ax
g:
	ay = d + h
	cJ = 37
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e+A>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+5)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e+A&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+6)) = uint8(cL)
	br = h + 3
	if U != 0 {
		goto a4
	}
	W = br
h:
	B = T
	C = W
	goto f
a0:
	cC = 117
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(cC)
	R = 15
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>12)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>8)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>4)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(cG)
	B = g
	C = h + 6
	goto f
a5:
	bp = 12
	bq = 1
	A = int32(uint32(b)>>(uint(bp)%32)) | 224
	S = bq
	t = b
	T = g
	u = bp
	U = bq
	V = 0
	goto g
a2:
	Fn1758(m, 47, 33656)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1758(m, 47, 33656)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if !(128 <= b) {
		av = 0
		A = b
		S = av
		t = b
		T = g
		u = av
		U = 0
		V = av
		goto g
	}
	if !(2047 < uint32(b)) {
		bl = 6
		bm = 0
		A = int32(uint32(b)>>(uint(bl)%32)) | 192
		S = bm
		t = b
		T = g
		u = bl
		U = 1
		V = bm
		goto g
	}
	if uint32(b) <= 65535 {
		goto a5
	}
	aw = b
	bn = g
	goto a3
a4:
	az = d + br
	cM = 37
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(cM)
	bs = int32(uint32(t) >> (uint(u+-6) % 32))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bs)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(az)+5)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e+bs&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(az)+6)) = uint8(cO)
	bt = h + 6
	if S == 0 {
		W = bt
		goto h
	}
	aA = d + bt
	cP = 37
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(cP)
	bu = int32(uint32(t) >> (uint(u+-12) % 32))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bu)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e+bu&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+6)) = uint8(cR)
	bv = h + 9
	if V == 0 {
		W = bv
		goto h
	}
	aB = d + bv
	cS = 37
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(cS)
	bw = int32(uint32(t) >> (uint(u+-18) % 32))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bw)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+5)) = uint8(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(e+bw&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+6)) = uint8(cU)
	W = h + 12
	goto h
aj:
	aC = 2147483647
	goto ak
al:
	bB = bz
	goto am
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, aq, O, bT, bU, ar, as, P, at, Q, au, av, v int64
	var aw, ax, ay, bV, bW, bX, az, R, bY, bZ, aA, aB, S, aC, T, aD int64
	var aE, w, aF, aG, aH, b0, aI, b1, b2, b3, aJ, l, b4, aK, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, aL, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, aM, cq, cr, cs, ct, cu, cv, cw int64
	var cx, b, aN, cy, cz, cA, cB, U, e, f, aO, aP, cC, aQ, aR, V int32
	var x, cD, cE, cF, cG, g, aS, aT, W, X, y, z, A, cH, aU, cI int32
	var aV, cJ, cK, Y, Z, aW, aa, ab, aX, cL, aY, cM, c, ac, aZ, a0 int32
	var cN, a1, B, cO, C, D, a2, n, a3, a4, o, ad, cP, ae, af, cQ int32
	var a5, E, a6, a7, a8, a9, cR, h, p, cS, cT, cU, ag, cV, ba, ah int32
	var F, cW, cX, bb, cY, cZ, c0, c1, bc, bd, ai, G, c2, c3, c4, be int32
	var c5, i, q, c6, c7, c8, aj, c9, bf, ak, H, da, db, bg, dc, dd int32
	var de, df, r, I, bh, J, dg, dh, di, bi, bj, al, s, bk, bl, t int32
	var bm, bn, am, j, K, bo, dj, bp, bq, dk, br, an, bs, bt, bu, dl int32
	var bv, bw, bx, by, bz, dm, dn, do, dp, dq int32
	var dr, ds, dt, L, du, N, d, ao, dv, k, u, dw, dx float64
	_, _, _, _, _, _ = cT, cY, c1, c7, dc, df
	ap = 0
	cx = m.G0
	b = cx - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aN {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto s
	default:
	}
	if aN == 67 {
		goto g
	}
f:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA&4294967167 != 67 {
		goto t
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
u:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bG
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cB != 195 {
		goto g
	}
	ds = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(ds)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+U)))
	aO = f << 1
	aP = aO + 6
	if uint32(aP) < 8193 {
		goto v
	}
	cC = Fn1760(m, aP, 67)
	a = m.M
	g = cC
h:
	*(*int32)(unsafe.Add(a, uint32(e+g))) = f
	if f == 0 {
		goto i
	}
	aS = f & 3
	if uint32(f) < 4 {
		Z = 0
		goto w
	}
	aT = 0
	W = g
	X = U
x:
	y = e + W
	z = 4
	A = e + X
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(cH)
	aU = 6
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	*(*uint16)(unsafe.Add(a, uint32(y+aU))) = uint16(cI)
	aV = 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+aU))))
	*(*uint16)(unsafe.Add(a, uint32(y+aV))) = uint16(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(A+7))))
	*(*uint16)(unsafe.Add(a, uint32(y+10))) = uint16(cK)
	Y = aT + z
	if f&-4 != Y {
		aT = Y
		W = W + aV
		X = X + z
		goto x
	}
	if aS == 0 {
		goto i
	}
	Z = Y
w:
	aW = 4
	aa = Z + U + e + aW
	ab = g + Z<<1 + e + aW
	aX = aS
y:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(cL)
	aY = aX + -1
	if aY != 0 {
		aa = aa + 1
		ab = ab + 2
		aX = aY
		goto y
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
g:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH&4294967167 != 67 {
		goto z
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
A:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bN
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = c + base.I32_trunc_sat_f64_u(dt)
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aZ != -1 {
		E = aZ
		goto B
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	a0 = b + 224
	L = float64(0)
	cN = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*float64)(unsafe.Add(a, uint32(a0)))
	B = a1 + base.I32_trunc_sat_f64_u(du)
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(a1+(cO-C)+-4)))
	if D < cN {
		d = L
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if -1 < a2 {
		af = a2
		goto j
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	n = base.I32_wrap_i64(bQ)
	if 83 <= n {
		goto C
	}
	o = 1
c:
	ad = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < ad {
		goto D
	}
	if D < C {
		d = L
		goto b
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(o)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ae = base.I32_trunc_sat_f64_s(N)
E:
	if ae < 0 {
		d = L
		goto b
	}
	af = ae
j:
	d = base.F64_convert_i32_u(af)
b:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	a5 = base.I32_trunc_sat_f64_s(d)
F:
	E = a5
B:
	a6 = 6
	a7 = E * a6
	a8 = a7 + a6
	if uint32(a8) < 8193 {
		goto G
	}
	a9 = 195
	cR = m.G0
	h = cR - 32
	m.G0 = h
	p = a8
m:
	cS = *(*int32)(unsafe.Add(a, _consts[25]))
	if cS != 0 {
		goto H
	}
	Fn1762(m)
	a = m.M
	goto m
s:
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dr) != 0 {
		goto f
	}
	Fn1758(m, 42, 39728)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1758(m, 42, 39728)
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
t:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	Fn694(m, b+336, b+256)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto u
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO+13)>>3))+uint32(_consts[46]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[2]))))
	V = aQ * 12
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if !(uint32(cD) <= uint32(x)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = x + aR
		cE = *(*int32)(unsafe.Add(a, _consts[5]))
		cF = 67
		*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(x)>>4)))) = uint8(cF)
		g = x
		goto h
	}
	cG = Fn1760(m, aR, 67)
	a = m.M
	g = cG
	goto h
z:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	Fn694(m, b+336, b+240)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto A
C:
	if !(85 <= uint32(n)) {
		o = 2
		goto c
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto c
	}
	if n == 90 {
		goto I
	}
	a3 = 8
J:
	if n == 89 {
		goto K
	}
	a4 = a3
L:
	o = a4
	goto c
I:
	a3 = 4
	goto J
K:
	a4 = 2
	goto L
k:
	cP = Fn1747(m, N)
	a = m.M
	ae = cP
	goto E
D:
	if ad*o+C <= D {
		af = ad
		goto j
	}
	d = L
	goto b
l:
	cQ = Fn1747(m, d)
	a = m.M
	a5 = cQ
	goto F
d:
	I = c + r
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if E < 1 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh|128 != 195 {
		goto N
	}
	ao = float64(0)
	J = 0
O:
	if bh != 195 {
		goto P
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dg <= J {
		u = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ac+J)+4)))
	k = base.F64_convert_i32_u(dh)
Q:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		u = k
		goto e
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		u = k
		goto e
	}
	al = base.I32_trunc_sat_f64_s(k)
R:
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	if al == 34 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(I+s)+4)) = uint8(al)
	bk = -1
	if bk < s {
		goto T
	}
	bl = bk
U:
	by = bl + 1
V:
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	bz = J + 1
	if bz != E {
		ao = base.F64_add(ao, float64(1))
		J = bz
		goto O
	}
M:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(r)
	aJ = 4675713879047667712
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	Fn739(m, b+304, b+176, b+160)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4675716078070923264
	if aK&4294967167 == 67 {
		goto W
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Fn694(m, b+336, b+144)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
W:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	Fn739(m, b+336, b+128, b+112)
	a = m.M
	dx = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dx
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ce
	if aL&4294967167 == 67 {
		goto X
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	Fn694(m, b+336, b+96)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
X:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if cj&4294967167 == 67 {
		goto Y
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	Fn694(m, b+320, b+80)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
Y:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn739(m, b+288, b+64, b+48)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	cq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4675717177582551040
	if aM&4294967167 == 67 {
		goto Z
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn694(m, b+320, b+32)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
Z:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn739(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 352
	return
G:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7+13)>>3))+uint32(_consts[46]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[2]))))
	ai = bc * 12
	G = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	if uint32(c2) <= uint32(G) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3]))) = G + bd
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	c4 = 195
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(G)>>4)))) = uint8(c4)
	r = G
	goto d
ab:
	r = bb
	goto d
ac:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cZ
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	bV = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bV) >> 20)
	c0 = *(*int32)(unsafe.Add(a, _consts[49]))
	c1 = Fn1732(m, c0, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3]))) = F + ba
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(F)>>4)))) = uint8(a9)
	bb = F
	goto n
H:
	cT = 0
	bR = *(*int64)(unsafe.Add(a, _consts[50]))
	bS = *(*int64)(unsafe.Add(a, _consts[51]))
	aq = bR + bS
	O = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	bT = *(*int64)(unsafe.Add(a, _consts[53]))
	if bT < 51 {
		Q = O
		goto ae
	}
	bU = *(*int64)(unsafe.Add(a, _consts[54]))
	ar = bU << 1
	as = 134217728
	if ar < as {
		goto af
	}
	P = as
ag:
	if O < P {
		goto ah
	}
	at = O
ai:
	Q = at
ae:
	au = 134217728
	av = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	if uint64(av) < uint64(au) {
		goto aj
	}
	v = 0
ak:
	aw = 1048576
	if uint64(aw) < uint64(v) {
		goto al
	}
	ax = aw
am:
	if uint64(v) < uint64(Q) {
		goto an
	}
	ay = Q
ao:
	if aq < ay {
		goto ap
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn1781(m, aq)
	a = m.M
ap:
	if uint32(p) < 8193 {
		goto aq
	}
	cU = Fn1782(m, p, a9)
	a = m.M
	bb = cU
	goto n
af:
	P = ar
	goto ag
ah:
	at = P
	goto ai
aj:
	v = int64(uint64(au-av) >> 2)
	goto ak
al:
	ax = v
	goto am
an:
	ay = ax
	goto ao
aq:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[46]))))
	cV = Fn1780(m, ag)
	a = m.M
	if cV == 0 {
		goto ac
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[2]))))
	ah = ag * 12
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	if uint32(cW) <= uint32(F) {
		p = ba
		goto m
	}
	goto ad
aa:
	be = 195
	c5 = m.G0
	i = c5 - 32
	m.G0 = i
	q = bd
o:
	c6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c6 != 0 {
		goto ar
	}
	Fn1762(m)
	a = m.M
	goto o
as:
	r = bg
	goto d
at:
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = dd
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	b0 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(b0) >> 20)
	de = *(*int32)(unsafe.Add(a, _consts[49]))
	df = Fn1732(m, de, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3]))) = H + bf
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(H)>>4)))) = uint8(be)
	bg = H
	goto p
ar:
	c7 = 0
	bW = *(*int64)(unsafe.Add(a, _consts[50]))
	bX = *(*int64)(unsafe.Add(a, _consts[51]))
	az = bW + bX
	R = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	bY = *(*int64)(unsafe.Add(a, _consts[53]))
	if bY < 51 {
		T = R
		goto av
	}
	bZ = *(*int64)(unsafe.Add(a, _consts[54]))
	aA = bZ << 1
	aB = 134217728
	if aA < aB {
		goto aw
	}
	S = aB
ax:
	if R < S {
		goto ay
	}
	aC = R
az:
	T = aC
av:
	aD = 134217728
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	if uint64(aE) < uint64(aD) {
		goto aA
	}
	w = 0
aB:
	aF = 1048576
	if uint64(aF) < uint64(w) {
		goto aC
	}
	aG = aF
aD:
	if uint64(w) < uint64(T) {
		goto aE
	}
	aH = T
aF:
	if az < aH {
		goto aG
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn1781(m, az)
	a = m.M
aG:
	if uint32(q) < 8193 {
		goto aH
	}
	c8 = Fn1782(m, q, be)
	a = m.M
	bg = c8
	goto p
aw:
	S = aA
	goto ax
ay:
	aC = S
	goto az
aA:
	w = int64(uint64(aD-aE) >> 2)
	goto aB
aC:
	aG = w
	goto aD
aE:
	aH = aG
	goto aF
aH:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[46]))))
	c9 = Fn1780(m, aj)
	a = m.M
	if c9 == 0 {
		goto at
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	ak = aj * 12
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	da = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	if uint32(da) <= uint32(H) {
		q = bf
		goto o
	}
	goto au
N:
	Fn1758(m, 42, 39792)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aI
	}
	bi = 2147483647
aJ:
	if base.F64_ne(u, u) != 0 {
		goto aK
	}
	bj = bi
aL:
	al = bj
	goto R
P:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	Fn577(m, b+336, b+208, b+192)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = dv
	goto Q
aI:
	bi = -2147483648
	goto aJ
aK:
	bj = 0
	goto aL
S:
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if t < 1 {
		goto q
	}
	bm = s + r
	bn = 2147483647
	if uint32(bm) < uint32(bn) {
		goto aM
	}
	am = bn
aN:
	if t == 1 {
		bt = am
		bu = 39864
		goto aO
	}
	j = am
	K = 0
aP:
	bo = c + K
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(c+j)+4)) = uint8(dj)
	bp = j + 1
	if bp < j {
		goto aQ
	}
	bq = bp
aR:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c+bq)+4)) = uint8(dk)
	br = j + 2
	if br < j {
		goto aS
	}
	an = br
aT:
	bs = K + 2
	if t&2147483646 != bs {
		j = an
		K = bs
		goto aP
	}
	if t&1 == 0 {
		goto q
	}
	bt = an
	bu = K + 39866
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+bu)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+bt)+4)) = uint8(dl)
q:
	bv = t + s
	bw = 0
	if bw < bv {
		goto aU
	}
	bx = bw
aV:
	by = bx
	goto V
T:
	bl = s
	goto U
aM:
	am = bm
	goto aN
aQ:
	bq = 2147483647
	goto aR
aS:
	an = 2147483647
	goto aT
aU:
	bx = bv
	goto aV
}
func Fn641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, X, Y, Z, bb, aa, u, bc, bd, be, bf, ab, h, ac, ad, ae int64
	var af, i, ag, ah, ai, bg, bh, aj, j, ak, al, am, f, bi, bj, bk int64
	var bl, an, ao, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, l, bC, ap, v, bD, aq int64
	var bE, b, bF, w, ar, as, at, J, x, bG, bH, bI, K, n, L, au int32
	var av, aw, bJ, d, bK, y, z, N, ax, O, ay, bL, bM, az, aA, P int32
	var A, bN, bO, bP, bQ, k, bR, aB, B, aC, aD, o, bS, bT, bU, aE int32
	var bV, bW, bX, aF, q, Q, bY, c, aG, bZ, aH, R, b0, b1, b2, b3 int32
	var b4, b5, aI, aJ, S, C, b6, b7, b8, b9, g, ca, aK, D, aL, aM int32
	var cb, r, aN, aO, T, E, cc, cd, ce, cf, e, cg, aP, ch, aQ, ci int32
	var aR, cj, ck, aS, cl, aT, aU, cm, cn, co, cp, aV, cq, aW, aX, aY int32
	var U, F, cr, cs, ct, cu, s, cv, aZ, G, a0, a1, a2, a3, V, H int32
	var cw, cx, cy, I, W, a4, a5, a6, cz, cA, cB, p, cC, cD, cE, a7 int32
	var cF, cG, cH, a8, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, a9, ba float64
	t = 0
	bE = m.G0
	b = bE - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bF != 6 {
		goto g
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cL) != 57280 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	as = 32
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[2]))))
	J = ar * 12
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if uint32(bG) <= uint32(x) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3]))) = x + at
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(x)>>4)))) = uint8(as)
	K = x
k:
	n = w + K
	X = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = X
	Y = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(n))) = Y
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = X
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+34)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(K)
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	au = b + 384
	av = 48
	aw = b + av
	bJ = m.G0
	d = bJ - av
	m.G0 = d
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn1836(m, L, 2)
	a = m.M
	z = bK + y
	cM = *(*float64)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = cM
	aa = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*uint8)(unsafe.Add(a, uint32(z)+32)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto l
	}
	Fn1787(m, y)
	a = m.M
l:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	ax = 0
	O = Fn1828(m, ax, N)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	bL = Fn1835(m, ay+N, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(bL)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	bc = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bc
	Fn1834(m, O, ax, d+16)
	a = m.M
	bM = Fn1835(m, ay+3, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(bM)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	bd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	Fn1834(m, O, 1, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(O)
	m.G0 = d + 48
	cN = *(*float64)(unsafe.Add(a, uint32(b)+384))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[2]))))
	P = az * 12
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	bN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(bN) <= uint32(A) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = A + aA
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	bP = 72
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(A)>>4)))) = uint8(bP)
	k = A
n:
	bR = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aB + k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aC = k + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aB+aC, int32(0), int32(32))
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	aD = 0
	Fn1834(m, k, aD, b+32)
	a = m.M
	o = w + base.I32_trunc_sat_f64_u(cN)
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if bS == aD {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bT != 0 {
		goto p
	}
o:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn1834(m, k, 1, b+16)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bV) < 2 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 < uint32(bW) {
		goto r
	}
q:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1834(m, k, 2, b)
	a = m.M
	ba = base.F64_convert_i32_u(k)
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 416
	return
b:
	Fn1758(m, 42, 31480)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1758(m, 42, 31528)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1758(m, 42, 31328)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	q = b + 400
	Q = b + 256
	bY = m.G0
	c = bY - 48
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aG == 6 {
		goto u
	}
	if aG != 33 {
		goto v
	}
	bZ = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = *(*float64)(unsafe.Add(a, uint32(Q)))
	R = aH + base.I32_trunc_sat_f64_u(cO)
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b0 == bZ {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if b1 != 0 {
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
f:
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	Fn726(m, q, c)
	a = m.M
h:
	m.G0 = c + 48
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_eq(cQ, float64(0)) != 0 {
		goto t
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[2]))))
	S = aI * 12
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if uint32(b6) <= uint32(C) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))) = C + aJ
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	b8 = 72
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(C)>>4)))) = uint8(b8)
	g = C
z:
	ca = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aK + g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	aL = g + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	base.MemoryFill(m, aK+aL, int32(0), int32(32))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	aM = 1
	Fn1834(m, g, aM, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	Fn1834(m, g, 2, b+224)
	a = m.M
	cb = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[2]))))
	T = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(cc) <= uint32(E) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = E + aO
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	ce = 37
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(E)>>4)))) = uint8(ce)
	e = E
B:
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cg+e))) = cb
	aP = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = ch + e + aP
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+16)) = uint8(aP)
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ci+e)+4)) = aM
	aR = r + e
	cj = 72
	*(*uint8)(unsafe.Add(a, uint32(aR)+16)) = uint8(cj)
	a9 = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(aR)+8)) = a9
	ck = 0
	aS = *(*int32)(unsafe.Add(a, _consts[25]))
	if aS == ck {
		goto i
	}
	if uint32(e) < uint32(aS) {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, _consts[26]))
	aT = int32(uint32(e) >> 5)
	aU = cl + aT&134217472 + aT&224
	bi = *(*int64)(unsafe.Add(a, uint32(aU)))
	bj = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	if bi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bj^-1) == 0 {
		goto i
	}
C:
	cm = *(*int32)(unsafe.Add(a, _consts[27]))
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(e)>>9)))) = uint8(cn)
i:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[63]))
	aV = Fn1738(m, co, 6)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = aV + cq
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = cp + 4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aV)
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[2]))))
	U = aX * 12
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	cr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	if uint32(cr) <= uint32(F) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3]))) = F + aY
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	ct = 72
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(F)>>4)))) = uint8(ct)
	s = F
E:
	cv = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aZ + s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	a0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, aZ+a0, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(s)
	bk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn1834(m, s, 0, b+208)
	a = m.M
	a1 = 7
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[2]))))
	V = a2 * 12
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(cw) <= uint32(H) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = H + a3
	cx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(H)>>4)))) = uint8(a1)
	I = H
G:
	W = r + I
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 281474976972800
	a4 = I + 16
	a5 = 2147483647
	if uint32(a4) < uint32(a5) {
		goto H
	}
	a6 = a5
I:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 7
	an = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(I)
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	Fn807(m, b+368, b+192, b+176, 132808088)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn816(m, b+272, b+160, b+144)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	Fn1703(m, b+336, b+128, b+112, b+96, b+80)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	Fn1834(m, g, 0, b+64)
	a = m.M
	p = r + g
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cC) < 2 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cD) < 2 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(r+cE)+8))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	goto b
j:
	bI = Fn1760(m, at, as)
	a = m.M
	K = bI
	goto k
m:
	bQ = Fn1760(m, aA, 72)
	a = m.M
	k = bQ
	goto n
p:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+bU)))
	if h == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		aE = b + 352
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
r:
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(w+bX)+8))
	if i == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		aF = b + 352
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
u:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = *(*float64)(unsafe.Add(a, uint32(Q)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+base.I32_trunc_sat_f64_u(cP))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(b5)>>4) & 1)
	goto h
v:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto h
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aH+b2)))
	if j == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn1739(m, c+32, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
y:
	b9 = Fn1760(m, aJ, 72)
	a = m.M
	g = b9
	goto z
A:
	cf = Fn1760(m, aO, 37)
	a = m.M
	e = cf
	goto B
D:
	cu = Fn1760(m, aY, 72)
	a = m.M
	s = cu
	goto E
F:
	cy = Fn1760(m, a3, a1)
	a = m.M
	I = cy
	goto G
H:
	a6 = a4
	goto I
a:
	return
J:
	if l&4398046511104 == 0 {
		goto K
	}
	a7 = b + 272
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+280)))
	ap = bC
L:
	if ap != 6 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cF) < 3 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cG) < 3 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = *(*int64)(unsafe.Add(a, uint32(r+cH)+16))
	if uint64(v) < 18444492273895866368 {
		goto e
	}
	if v&4398046511104 == 0 {
		goto M
	}
	a8 = b + 272
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+280)))
	aq = bD
N:
	if aq != 6 {
		goto e
	}
	ba = a9
	goto s
K:
	ap = int64(uint64(l)>>43) & 255
	goto L
M:
	aq = int64(uint64(v)>>43) & 255
	goto N
}
func Fn660(m *base.Module) int32 {
	b := m.M
	var Z, a, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap int32
	var d, e, f, g, h, i, j, aq, ar, k, l, n, o, as, at, p int64
	var q, r, s, au, av, t, u, v, w, aw, ax, x, y, c, ay, az int64
	var z, A, B, C, aA, aB, D, E, F, G, aC, aD, H, I, J, K int64
	var aE, aF, L, N, O, P, aG, aH, Q, R, S, T, aI, aJ, U, V int64
	var W, X, aK, aL, Y, aM, aN, aO, aP, aQ int64
	Z = m.G0
	a = Z - 1024
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = d
	aa = *(*int32)(unsafe.Add(b, _consts[64]))
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[64])) = 1
	e = 4678103117814824960
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = f
	Fn797(m, a+1008, a+576)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g
	h = 4675965667210428416
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = h
	i = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = j
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ar
	Fn498(m, a+944, a+560, a+544, a+528, 0)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 4676295520698761216
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = l
	n = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = n
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = o
	as = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = at
	Fn498(m, a+944, a+512, a+496, a+480, 0)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = 4676298819233644544
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = q
	r = -4503599627370496
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s
	au = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = av
	Fn498(m, a+944, a+464, a+448, a+432, 0)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 4676302117768527872
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = u
	v = 9218868437227405311
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = v
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = w
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ax
	Fn498(m, a+944, a+416, a+400, a+384, 0)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 4676304316791783424
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = y
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = az
	Fn498(m, a+944, a+368, a+352, a+336, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 4676306515815038976
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = A
	B = 4845873199050653695
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = B
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aB
	Fn498(m, a+944, a+320, a+304, a+288, 0)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 4676309814349922304
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = E
	F = -4377498837804122113
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = G
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aD
	Fn498(m, a+944, a+272, a+256, a+240, 0)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = 4676313112884805632
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = I
	J = 4372995238176751616
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aF
	Fn498(m, a+944, a+224, a+208, a+192, 0)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = 4675988756954611712
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = N
	O = 4678249352861319168
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aH
	Fn498(m, a+944, a+176, a+160, a+144, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = 4676315311908061184
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = R
	S = 4678247153838063616
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aJ
	Fn498(m, a+944, a+128, a+112, a+96, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	U = 4676317510931316736
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = V
	W = 4678248253349691392
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aL
	Fn498(m, a+944, a+80, a+64, a+48, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = 4644477853214179328
	an = Fn661(m)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(an)
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = aQ
	Fn498(m, a+944, a+32, a+16, a, 0)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = a + 1024
	return 57264
a:
	return 0
}
func Fn672(m *base.Module) int32 {
	b := m.M
	var ae, a, h, af, i, j, k, f, d, ag, ah, ai, c, g, l, n int32
	var o, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var p int32
	var q, r, s, t, u, e, ay, v, w, x, y, az, aA, z, A, B int64
	var C, aB, aC, D, E, F, G, aD, aE, H, I, J, K, aF, aG, L int64
	var N, O, P, aH, aI, Q, R, S, T, aJ, aK, U, V, W, X, aL int64
	var aM, Y, Z, aN, aO, aP, aQ, aa, ab, aR, aS, aT, aU, ac, ad, aV int64
	var aW, aX, aY int64
	_ = at
	ae = m.G0
	a = ae - 912
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[65]))
	if h != 0 {
		p = h
		goto b
	}
	af = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[2]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[3])))
	ag = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[4])))
	if uint32(ag) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[3]))) = d + k
	ah = *(*int32)(unsafe.Add(b, _consts[5]))
	*(*uint8)(unsafe.Add(b, uint32(ah+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = af + c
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
	*(*int32)(unsafe.Add(b, _consts[65])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(c)
	q = 4676232848535977984
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = q
	r = 4678851885233340416
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = u
	ay = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	Fn649(m, a+832, a+528, a+512, a+496, a+480, 3)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 4676174574419705856
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = w
	x = 4678854084256595968
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = y
	az = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aA
	Fn646(m, a+832, a+464, a+448, a+432, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = 4675509369884901376
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = A
	B = 4678850785721712640
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = C
	aB = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aC
	Fn646(m, a+832, a+416, a+400, a+384, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 4674867255094280192
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = E
	F = 4678846387675201536
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = G
	aD = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aE
	Fn646(m, a+832, a+368, a+352, a+336, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = 4676233948047605760
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = I
	J = 4678848586698457088
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = K
	aF = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aG
	Fn646(m, a+832, a+320, a+304, a+288, 10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = 4676236147070861312
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = N
	O = 4678847487186829312
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = P
	aH = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aI
	Fn646(m, a+832, a+272, a+256, a+240, 10)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = 4676165778326683648
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = R
	S = 4678849686210084864
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = T
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aK
	Fn646(m, a+832, a+224, a+208, a+192, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = V
	W = 4678852984744968192
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = X
	aL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aM
	Fn646(m, a+832, a+176, a+160, a+144, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Y = 4678845288163573760
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Y
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	aN = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aO
	aP = *(*int64)(unsafe.Add(b, _consts[67]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[68]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aQ
	Fn646(m, a+832, a+128, a+112, a+96, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 4625196817309499392
	as = *(*int32)(unsafe.Add(b, _consts[69]))
	if as != 0 {
		goto g
	}
	at = Fn671(m)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aa
	ab = 4678110814396219392
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ab
	aR = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aa
	Fn646(m, a+832, a+80, a+64, a+48, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ac = 4674635258140819456
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ad
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	aV = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aW
	aX = *(*int64)(unsafe.Add(b, _consts[70]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aY
	Fn646(m, a+832, a+32, a+16, a, 2)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, _consts[65]))
	p = ax
b:
	m.G0 = a + 912
	return p
c:
	ai = Fn1760(m, k, j)
	b = m.M
	c = ai
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, aI, b, R, p, j, q, S, aJ, aK, aL, aM, T, U, V, D int32
	var t, aN, aO, aP, k, E, u, l, W, X, aQ, c, aR, v, w, F int32
	var Y, G, Z, aS, aT, aU, aa, ab, ac, aV, aW, ad, H, I, r, ae int32
	var aX, aY, af, aZ, ag, a0, ah, ai, d, e, f, aj, n, x, a1, a2 int32
	var ak, a3, a4, a5, J, a6, a7, a8, al, a9, y, ba, bb, am, bc, bd int32
	var be, K, bf, bg, bh, z, bi, L, an, bj, bk, ao, ap, N, aq, ar int32
	var bl, O, bm, bn, bo, bp int32
	var o, as, at, au, bq, av, A, br, bs, bt, bu, g, bv, bw, h, aw int64
	var bx, by, B, bz, bA, bB, bC, ax, bD, bE, i, ay, az, aA, C, bF int64
	var bG, bH, bI, aB, bJ, bK, P, aC, aD, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, aE, aF, aG, aH, Q, bU, bV float64
	_, _, _, _, _ = aU, aW, aX, a4, bd
	s = 0
	aI = m.G0
	b = aI - 480
	m.G0 = b
	R = -1
	p = s
	j = s
	q = s
	S = s
n:
	if R == 1 {
		d = p
		e = j
		f = q
		aj = S
		goto j
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aJ != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	Fn1758(m, 42, 31176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = b + 480
	return
a:
	goto q
b:
	bk = int32(m.ExcTag)
	bR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bk == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
j:
	if aj != 0 {
		goto t
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	n = d + e
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a1 == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+a2)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	y = x
d:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	if uint32(y) < 2 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ba) <= 1 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bb)+8))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	bH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn1166(m, b+272, b+136, b+120, b+104, b+88)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = be + -1
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aB+-1) {
		goto x
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto k
	}
	goto a
o:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL == 6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	Fn1758(m, 42, 31216)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	T = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	U = 32
	V = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[2]))))
	D = T * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if uint32(aN) <= uint32(t) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3]))) = t + V
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(t)>>4)))) = uint8(U)
	k = t
A:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	E = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	l = u + k
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = as
	at = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(l))) = at
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = as
	*(*uint8)(unsafe.Add(a, uint32(l)+34)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = at
	au = 32
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	W = b + 336
	X = b + 200
	aQ = m.G0
	c = aQ - 48
	m.G0 = c
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1836(m, E, 2)
	a = m.M
	w = aR + v
	bS = *(*float64)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = bS
	av = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+32)) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto B
	}
	Fn1787(m, v)
	a = m.M
B:
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	Y = 0
	G = Fn1828(m, Y, F)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	aS = Fn1835(m, Z+F, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aS)
	A = 6
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	br = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = br
	Fn1834(m, G, Y, c+16)
	a = m.M
	aT = Fn1835(m, Z+3, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aT)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	bs = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bs
	Fn1834(m, G, 1, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(G)
	m.G0 = c + 48
	aU = 0
	aa = *(*int32)(unsafe.Add(a, _consts[28]))
	ab = aa + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = ab
	bT = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ac = base.I32_trunc_sat_f64_u(bT)
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	if aa < aV {
		ag = ab
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	aW = 0
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	if ad <= H {
		ae = H
		goto C
	}
	I = H
D:
	if I != 0 {
		goto E
	}
	r = 8
F:
	if r < ad {
		I = r
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = r
	ae = r
C:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[32]))
	af = Fn386(m, aY, ae*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = af
	if af != 0 {
		goto G
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aP = Fn1760(m, V, U)
	a = m.M
	k = aP
	goto A
l:
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
	ah = a0 + ag*164 + -164
	ai = b + 220
	if ai == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	d = u
	e = ac
	f = k
	aj = 0
	goto j
G:
	aZ = *(*int32)(unsafe.Add(a, _consts[28]))
	ag = aZ
	goto l
E:
	r = I << 1
	goto F
H:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	y = x
	goto d
t:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = a5 + -1
	bv = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	J = d + e
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(a6) < 2 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(a7) <= 1 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+a8)+8))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
h:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	bB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	Fn1159(m, b+224, b+184, b+168, b+152)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto w
u:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		ak = b + 320
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		a3 = *(*int32)(unsafe.Add(a, uint32(n)))
		y = a3
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	y = x
	goto d
g:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	goto h
I:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		al = b + 256
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
e:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	goto f
v:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		am = b + 304
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
k:
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bU) == 57280 {
		goto a
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	aD = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn807(m, b+448, b+56, b+40, 132808088)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if L&-129 == 67 {
		goto a
	}
	if L < 6 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+448))
	an = 0
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bV) != an) == an {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	Fn816(m, b+416, b+24, b+8)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto a
x:
	if aB == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	K = b + 72
	P = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if P != 1 {
		goto J
	}
	aG = *(*float64)(unsafe.Add(a, uint32(K)))
	aH = float64(0)
	z = base.F64_gt(aG, aH) | base.F64_lt(aG, aH)
i:
	if z == 0 {
		goto a
	}
	goto k
J:
	Q = *(*float64)(unsafe.Add(a, uint32(K)))
	if P&-129 == 67 {
		bf = 0
		bg = *(*int32)(unsafe.Add(a, _consts[0]))
		bh = *(*int32)(unsafe.Add(a, uint32(bg+base.I32_trunc_sat_f64_u(Q))))
		z = base.B2i32(bh != bf)
		goto i
	}
	if P == 4 {
		z = base.F64_ne(Q, float64(0))
		goto i
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto i
r:
	ao = int32(bR)
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = b + 220
	ar = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ar == 0 {
		goto m
	}
	if aq == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if bl == aq {
		goto K
	}
	O = 0
L:
	if O != 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(b)+476))
		bn = *(*int32)(unsafe.Add(a, uint32(b)+472))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+468))
		R = O
		p = bn
		j = bo
		q = bm
		S = ap
		goto n
	}
	Fn22(m, N, ap)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	O = ar
	goto L
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bs, b, H, bt, bu, t, I, ag, g, u, J, ah, ai, aj, ak, K int32
	var al, L, k, am, an, ao, ap, v, N, l, aq, ar, as, O, P, at int32
	var au, av, aw, ax, w, bv, ay, Q, bw, bx, by, R, x, az, aA, bz int32
	var aB, y, S, bA, aC, T, aD, aE, n, aF, aG, e, aH, c, h, z int32
	var bB, U, o, aI, aJ, aK, aL, A, aM, bC, bD, aN, aO, p, V, bE int32
	var aP, bF, aQ, aR, bG, aS, B, bH, W, X, C, aT, aU, bI, D, Y int32
	var E, bJ, aV, q, aW, aX, bK, aY, aZ, bL, a0, Z, bM, bN, a1, aa int32
	var a2, a3, r, a4, bO, bP, ab, ac, ad, bQ, a5, bR, i, bS, a6, bT int32
	var bU, F, a7, bV, bW, a8, a9, ba, bb, bc, G, bX, ae, af, bY, bd int32
	var be, bZ, bf, bg, b0, bh, bi, b1, bj, bk, bl, b2 int32
	var bm, b3, b4, b5, b6, f, b7, b8, b9, bn, ca, cb, cc, cd, bo, bp int64
	var ce, cf, bq, cg, ch, ci, cj, ck, cl int64
	var cm, d, br, cn, co, s, j float64
	bs = m.G0
	b = bs - 256
	m.G0 = b
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = base.I32_wrap_i64(bm)
	if H == 7 {
		goto n
	}
	if H == 72 {
		goto o
	}
	if H != 33 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	Fn533(m, b+192, b+48, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bu != 0 {
		goto p
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
f:
	m.G0 = b + 256
	return
a:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn616(m, l0, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
	goto f
g:
	aH = base.I32_trunc_sat_f64_u(br)
	if aH == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + aH
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if z != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = br
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	U = bB * 20
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = U + o
	if t != 5 {
		goto r
	}
	if U < 1 {
		goto a
	}
	aJ = base.I32_trunc_sat_f64_u(d)
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto s
	}
	aL = aK
t:
	A = o
u:
	aM = c + A
	bC = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if bC != aL {
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aM+18))))
	if bD&255 == 5 {
		i = A
		goto b
	}
v:
	aN = A + 20
	if aN < aI {
		A = aN
		goto u
	}
	goto a
c:
	aF = (int32(uint32(n)>>15) ^ n) * -2048144777
	aG = (int32(uint32(aF)>>13) ^ aF) * -1028477379
	e = int32(uint32(aG)>>16) ^ aG
	goto g
w:
	R = J + g
	if J < 4 {
		y = g
		S = 374761393
		goto x
	}
	x = g
	az = 374761393
y:
	aA = x + 4
	bz = *(*int32)(unsafe.Add(a, uint32(u+4+x)))
	aB = base.I32_rotl(bz*-1028477379+az, int32(17)) * 668265263
	if x+8 <= R {
		x = aA
		az = aB
		goto y
	}
	y = aA
	S = aB
x:
	if R == y {
		T = S
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u+y)+4))
	aC = -1
	T = base.I32_rotl(bA&int32(int64(aC<<(uint((R-y)<<3)%32))^int64(aC))*-1028477379+S, int32(17)) * 668265263
z:
	aD = (int32(uint32(T)>>15) ^ T) * -2048144777
	aE = (int32(uint32(aD)>>13) ^ aD) * -1028477379
	e = int32(uint32(aE)>>16) ^ aE
	goto g
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	w = Fn609(m, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	if w == -1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = ay + base.I32_trunc_sat_f64_u(cn)
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bw) <= uint32(w) {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(bx) <= uint32(w) {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b9 = *(*int64)(unsafe.Add(a, uint32(ay+by+w<<3)))
	if b9 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
n:
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_wrap_i64(f)
	if t == 5 {
		e = 0
		goto g
	}
	I = base.I32_trunc_sat_f64_u(d)
	ag = 2147483647
	if uint32(I) < uint32(ag) {
		goto A
	}
	g = ag
B:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(u+I)))
	if t != 67 {
		goto w
	}
	ah = 1
	ai = J << (uint(ah) % 32)
	if ah <= ai {
		goto C
	}
	n = 374761393
	goto c
e:
	return
A:
	g = I
	goto B
C:
	aj = ai + g
	ak = 0
	K = ak
	al = ak
	L = 374761393
	k = g + 2
D:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u+k+2))))
	an = int32(int64(am&255<<(uint(K)%32)) | int64(al))
	ao = K + 8
	if ao != 32 {
		v = ao
		N = an
		l = L
		goto E
	}
	ap = 0
	v = ap
	N = ap
	l = base.I32_rotl(an*-1028477379+L, int32(17)) * 668265263
E:
	aq = int32(uint32(am) >> 8)
	if aq == 0 {
		O = v
		P = N
		goto F
	}
	ar = int32(int64(aq<<(uint(v)%32)) | int64(N))
	as = v + 8
	if as == 32 {
		goto G
	}
	O = as
	P = ar
F:
	if aj <= k {
		goto H
	}
	av = O
	aw = P
	ax = l
I:
	K = av
	al = aw
	L = ax
	k = k + 2
	goto D
H:
	if O == 0 {
		n = l
		goto c
	}
	n = base.I32_rotl(P*-1028477379+l, int32(17)) * 668265263
	goto c
G:
	at = base.I32_rotl(ar*-1028477379+l, int32(17)) * 668265263
	au = 0
	if k < aj {
		av = au
		aw = au
		ax = at
		goto I
	}
	n = at
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
h:
	if bl == 0 {
		goto a
	}
	goto d
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto J
	}
	bj = 2147483647
K:
	if base.F64_ne(j, j) != 0 {
		goto L
	}
	bk = bj
M:
	bl = bk
	goto h
q:
	if t != 5 {
		goto N
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if a6 == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[72]))
	bU = *(*int32)(unsafe.Add(a, uint32(c+bT+z*24)+8))
	F = bU + c + 17
	a7 = a6
O:
	bV = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if bV != base.I32_trunc_sat_f64_u(d) {
		goto P
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bW&255 == 5 {
		goto d
	}
P:
	a8 = a7 + -1
	if a8 == 0 {
		goto a
	}
	F = F + 12
	a7 = a8
	goto O
b:
	if i == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-bS), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto i
	}
	bl = base.I32_trunc_sat_f64_s(j)
	goto h
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aO&8 != 0 {
		goto Q
	}
	if U < 1 {
		goto a
	}
	p = o
R:
	V = c + p
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if bE != e {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aP == base.I32_trunc_sat_f64_u(d) {
		i = p
		goto b
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(V+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	ca = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	bF = Fn1850(m, b+80, b+64)
	a = m.M
	if bF != 0 {
		i = p
		goto b
	}
S:
	aQ = p + 20
	if aQ < aI {
		p = aQ
		goto R
	}
	goto a
s:
	aL = aJ
	goto t
Q:
	if aO&32 == 0 {
		goto T
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	aR = b + 240
	bG = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(b+128)))
	B = aS + base.I32_trunc_sat_f64_u(co)
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	W = aS + bH
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+19)))
	C = X & 31
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	aU = int32(1) << (uint(X) % 32)
	if aU < 16 {
		D = bG
		goto j
	}
	if 15 < uint32(C) {
		goto U
	}
	s = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
V:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto k
	}
	D = base.I32_trunc_sat_f64_s(s)
j:
	Y = int32(int64(W) + int64(int32(20)<<(uint(X)%32)))
	if D == 0 {
		goto W
	}
	base.MemoryFill(m, Y, int32(0), D)
W:
	if aT < 1 {
		goto X
	}
	E = 0
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(W+E*20)))
	aV = bJ
Z:
	q = aV & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aU < 32769 {
		goto aa
	}
	aW = 2
	aX = Y + int32(uint32(q)>>(uint(aW)%32))*20 + q<<(uint(aW)%32)&12
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bK != 0 {
		goto l
	}
	aY = E + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	Z = aY
ab:
	if Z != aT {
		E = Z
		goto Y
	}
X:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = bo
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = bo
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bN = bM & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bN)
T:
	a1 = c + o
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+19)))
	a2 = int32(int64(a1) + int64(int32(20)<<(uint(aa)%32)))
	a3 = e
ac:
	r = a3 & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aa)%32) < 32769 {
		goto ad
	}
	a4 = 2
	bO = *(*int32)(unsafe.Add(a, uint32(a2+int32(uint32(r)>>(uint(a4)%32))*20+r<<(uint(a4)%32)&12)))
	ab = bO
ae:
	if ab == 0 {
		goto a
	}
	ac = o + -20 + ab*20
	ad = c + ac
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bQ != e {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a5 == base.I32_trunc_sat_f64_u(d) {
		i = ac
		goto b
	}
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	ce = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	bR = Fn1850(m, b+112, b+96)
	a = m.M
	if bR != 0 {
		i = ac
		goto b
	}
af:
	a3 = r + 1
	goto ac
k:
	bI = Fn1747(m, s)
	a = m.M
	D = bI
	goto j
U:
	s = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto V
ag:
	a0 = E + 1
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(a0)
	Z = a0
	goto ab
l:
	aV = q + 1
	goto Z
aa:
	aZ = Y + q>>3*20 + q<<1&14
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if bL == 0 {
		goto ag
	}
	goto l
ad:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(a2+r>>3*20+r<<1&14))))
	ab = bP
	goto ae
N:
	if z == 1 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[72]))
	ba = z * 24
	bb = a9 + ba
	bc = c + bb
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+6)))
	if 11 < uint32(G) {
		goto ah
	}
	if G == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ae = c + bX + 8
	af = 0
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bY == e {
		goto aj
	}
	bd = af + 1
	if G != bd {
		ae = ae + 12
		af = bd
		goto ai
	}
	goto a
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(c+bg+ba)+8))
	bh = c + b0 + bf*12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(bh+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(bi)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	cg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	b1 = Fn1850(m, b+160, b+144)
	a = m.M
	if b1 == 0 {
		goto a
	}
	goto d
aj:
	bf = af + 1
	bg = a9
	goto m
ah:
	be = Fn942(m, bb, G, e)
	a = m.M
	if be == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[72]))
	bf = be
	bg = bZ
	goto m
J:
	bj = -2147483648
	goto K
L:
	bk = 0
	goto M
}
func Fn722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, aa, i, p, B, e, C, ab, ac, D, E, ad, ae, q, F int64
	var af, ag, ah, ai, aj, ak, al, G, am, an, r, ao, H, ap, aq, I int64
	var ar, as, s, at, au int64
	var av, b, j, g, aw, ax, ay, J, az, aA, aB, K, aC, aD, aE, t int32
	var aF, aG, aH, k, l, u, L, aI, v, aJ, aK, aL, n, aM, aN, aO int32
	var N, O, P, aP, aQ, aR int32
	var aS, aT, o, w, Q, R, S, T, U, x, y, aU, V, W, X, Y float64
	var z, aV, h, A, Z, c float64
	f = 0
	av = m.G0
	b = av - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = j + base.I32_trunc_sat_f64_u(aS)
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aw) < 2 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ax) < 2 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+ay)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	w = base.F64_reinterpret_i64(d)
	p = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = w
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aA != 0 {
		goto o
	}
n:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
c:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	D = 4675536857675595776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn723(m, b+256, b+144, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+256))
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	F = q & 4294967295
	if F != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn547(m, l0, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
p:
	m.G0 = b + 272
	return
q:
	Fn1758(m, 42, 56544)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1758(m, 42, 56472)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 7248)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if d&4398046511104 == 0 {
		goto s
	}
	J = b + 256
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+256))
	o = aT
	i = aa
t:
	if i == 0 {
		goto b
	}
	if i != 7 {
		w = o
		p = i
		goto h
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto b
	}
	w = o
	p = i
	goto h
s:
	o = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	i = int64(uint64(d)>>43) & 255
	goto t
o:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aB)))
	if e == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		K = b + 256
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
i:
	if F != 6 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn1159(m, b+192, b+112, b+96, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(G+-1) {
		goto u
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+192))
	S = float64(0)
	l = base.F64_gt(R, S) | base.F64_lt(R, S)
j:
	y = float64(0)
	u = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if u&-129 == 67 {
		c = y
		goto e
	}
	if u < 6 {
		c = y
		goto e
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aU) == 0) != 0 {
		c = y
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	L = base.I32_wrap_i64(H)
	if L == 7 {
		goto k
	}
	if L != 33 {
		goto v
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	Fn501(m, b+256, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(I+-1) {
		goto w
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+256))
	W = float64(0)
	h = base.F64_convert_i32_u(base.F64_gt(V, W) | base.F64_lt(V, W) ^ 1)
d:
	A = float64(0)
	if base.F64_gt(h, A)|base.F64_lt(h, A) != 0 {
		goto x
	}
	Z = float64(1)
y:
	c = Z
e:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	P = base.I32_trunc_sat_f64_s(c)
z:
	if P&l != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
	goto p
u:
	if base.B2i32(G == 0) != 0 {
		l = 0
		goto j
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	t = b + 64
	r = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if r != 1 {
		goto A
	}
	T = *(*float64)(unsafe.Add(a, uint32(t)))
	U = float64(0)
	k = base.F64_gt(T, U) | base.F64_lt(T, U)
f:
	l = k
	goto j
A:
	x = *(*float64)(unsafe.Add(a, uint32(t)))
	if r&-129 == 67 {
		aF = 0
		aG = *(*int32)(unsafe.Add(a, _consts[0]))
		aH = *(*int32)(unsafe.Add(a, uint32(aG+base.I32_trunc_sat_f64_u(x))))
		k = base.B2i32(aH != aF)
		goto f
	}
	if r == 4 {
		k = base.F64_ne(x, float64(0))
		goto f
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto f
k:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+240))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(aV))+4)))
	h = base.F64_convert_i32_u(aO & 1)
	goto d
v:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn797(m, b+240, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aN != 7 {
		h = float64(0)
		goto d
	}
	goto k
w:
	if base.B2i32(I == 0) != 0 {
		h = base.F64_convert_i32_u(int32(1))
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	v = b + 32
	s = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if s != 1 {
		goto B
	}
	X = *(*float64)(unsafe.Add(a, uint32(v)))
	Y = float64(0)
	n = base.F64_gt(X, Y) | base.F64_lt(X, Y)
g:
	h = base.F64_convert_i32_u(base.B2i32(n == 0))
	goto d
B:
	z = *(*float64)(unsafe.Add(a, uint32(v)))
	if s&-129 == 67 {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[0]))
		aL = *(*int32)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(z))))
		n = base.B2i32(aL != aJ)
		goto g
	}
	if s == 4 {
		n = base.F64_ne(z, float64(0))
		goto g
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto g
x:
	Z = A
	goto y
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto C
	}
	N = 2147483647
D:
	if base.F64_ne(c, c) != 0 {
		goto E
	}
	O = N
F:
	P = O
	goto z
C:
	N = -2147483648
	goto D
E:
	O = 0
	goto F
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, k, l, f, n, h, s, t, u, o, v, w, x, y int32
	var z int32
	var g, i, A, B, d float64
	var j, e, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, c, p int64
	q = m.G0
	b = q - 144
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto j
	default:
	}
	if k == 195 {
		goto d
	}
i:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn789(m, b+128, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = B
	c = T
b:
	if c == 0 {
		goto k
	}
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto e
	}
k:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
l:
	m.G0 = b + 144
	return
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn584(m, b+128, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn789(m, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_u(g)
m:
	if 2147483646 < uint32(f) {
		goto g
	}
	if base.F64_ne(g, base.F64_convert_i32_u(f)) != 0 {
		goto g
	}
	i = float64(0)
	j = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = n + base.I32_trunc_sat_f64_u(A)
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(s) <= uint32(f) {
		d = i
		c = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(t) <= uint32(f) {
		d = i
		c = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+u+f<<3)))
	if e == 0 {
		d = i
		c = j
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto n
	}
	d = base.F64_reinterpret_i64(e)
	c = 1
	goto b
f:
	if base.F64_gt(g, float64(0)) != 0 {
		goto o
	}
	l = 0
p:
	f = l
	goto m
o:
	l = -1
	goto p
g:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn789(m, b+128, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
n:
	if e&4398046511104 != 0 {
		o = b + 128
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	c = int64(uint64(e)>>43) & 255
	goto b
a:
	return
q:
	Fn1758(m, 42, 7376)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.I32_wrap_i64(c) != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto l
}
func Fn733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, a8, a9, ba, T, U, V, bb, bc, bd, W, X, Y, Z, be, aa int64
	var ab, ac, bf, ad, o, bg, ae, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var af, bq, ag, br, bs, bt, ah, ai int64
	var bu, b, c, y, bv, aj, z, ak, p, al, bw, am, an, A, B, bx int32
	var ao, C, e, ap, aq, ar, g, h, as, q, at, by, au, i, D, bz int32
	var av, bA, aw, ax, bB, ay, r, bC, E, F, s, az, aA, bD, t, G int32
	var u, bE, aB, j, aC, aD, bF, aE, aF, bG, aG, H, bH, bI, aH, I int32
	var aI, aJ, k, aK, bJ, bK, J, K, L, bL, aL, bM, l, bN, aM, aN int32
	var aO, aP, aQ, aR, aS, v, bO, N, O, bP, aT, aU, bQ, aV, aW, bR int32
	var aX, aY, bS, d, aZ, bT, bU, bV, a0, bW, w, P, bX, bY, Q, bZ int32
	var b0, R, b1, b2, a1, a2, a3, a4, a5, b3, a6 int32
	var b4, a7, b5, n, f, x, b6 float64
	S = 0
	bu = m.G0
	b = bu - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b4))))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	Fn797(m, b+320, b+240)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	aj = 2752
	z = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	ak = z + aj
	if z < 4 {
		A = aj
		B = 374761393
		goto j
	}
	p = 2756
	al = 374761393
k:
	bw = *(*int32)(unsafe.Add(a, uint32(c+p)))
	am = base.I32_rotl(bw*-1028477379+al, int32(17)) * 668265263
	an = p + 4
	if an <= ak {
		p = an
		al = am
		goto k
	}
	A = p + 0
	B = am
j:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if A == ak {
		C = B
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+A)+4))
	ao = -1
	C = base.I32_rotl(bx&int32(int64(ao<<(uint(z<<3)%32))^int64(ao))*-1028477379+B, int32(17)) * 668265263
l:
	e = 0
	ap = base.I32_trunc_sat_f64_u(a7)
	if ap == e {
		d = e
		goto a
	}
	aq = (int32(uint32(C)>>15) ^ C) * -2048144777
	ar = (int32(uint32(aq)>>13) ^ aq) * -1028477379
	g = int32(uint32(ar)>>16) ^ ar
	h = c + ap
	as = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	switch as {
	case 0:
		goto m
	case 1:
		d = e
		goto a
	default:
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[72]))
	aQ = as * 24
	aR = aP + aQ
	aS = c + aR
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if 11 < uint32(v) {
		goto n
	}
	if v == 0 {
		d = aO
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	N = c + bO + 8
	O = 0
o:
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if bP == g {
		goto p
	}
	aT = O + 1
	if v != aT {
		N = N + 12
		O = aT
		goto o
	}
	d = 0
a:
	if y == 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	if y < 1 {
		goto q
	}
	aZ = y
	x = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = x
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	bg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn703(m, b+352, b+112, b+96)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = x
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn584(m, b+304, b+80, b+64)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn646(m, b+368, b+48, b+32, b+16, 4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		x = base.F64_add(x, float64(1))
		goto r
	}
q:
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	bq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	ag = af & 4294967295
	if ag == 7 {
		ah = ag
		goto s
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn797(m, b+368, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	ah = bt
s:
	if base.I32_wrap_i64(ah) != 7 {
		goto b
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	w = c + base.I32_trunc_sat_f64_u(b6)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(w)+6)))
	if P != 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = bX
u:
	if Q < 1 {
		goto b
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[72]))
	R = bZ
v:
	if P != 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a1 = 20
	a2 = c + b1
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+a1*R)))
	a4 = int32(uint32(a3)>>3) & 252
	a5 = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73]))) = int32(int64(a5<<(uint(a3)%32)) | int64(b3))
	a6 = R + a5
	if Q != a6 {
		R = a6
		goto v
	}
b:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 384
	return
c:
	return
m:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a7
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if at&8 != 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	au = by * 20
	if au < 1 {
		d = e
		goto a
	}
	i = q
z:
	D = c + i
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if bz != g {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if av == 2752 {
		l = i
		goto d
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(D+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(av)
	U = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bA = Fn1850(m, b+176, b+160)
	a = m.M
	if bA != 0 {
		l = i
		goto d
	}
A:
	aw = i + 20
	if aw < au+q {
		i = aw
		goto z
	}
	d = e
	goto a
d:
	if l == 0 {
		d = e
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = base.F64_add(base.F64_div(base.F64_convert_i32_s(l-bN), float64(20)), float64(1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	d = base.I32_trunc_sat_f64_s(f)
	goto a
y:
	if at&32 == 0 {
		goto B
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	ax = b + 368
	bB = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	r = ay + base.I32_trunc_sat_f64_u(b5)
	bC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = ay + bC
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+19)))
	s = F & 31
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = int32(1) << (uint(F) % 32)
	if aA < 16 {
		t = bB
		goto f
	}
	if 15 < uint32(s) {
		goto C
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(s) % 32))
D:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
	t = base.I32_trunc_sat_f64_s(n)
f:
	G = int32(int64(E) + int64(int32(20)<<(uint(F)%32)))
	if t == 0 {
		goto E
	}
	base.MemoryFill(m, G, int32(0), t)
E:
	if az < 1 {
		goto F
	}
	u = 0
G:
	bE = *(*int32)(unsafe.Add(a, uint32(E+u*20)))
	aB = bE
H:
	j = aB & int32(int64(int32(2)<<(uint(s)%32))+int64(int32(-1)))
	if aA < 32769 {
		goto I
	}
	aC = 2
	aD = G + int32(uint32(j)>>(uint(aC)%32))*20 + j<<(uint(aC)%32)&12
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bF != 0 {
		goto h
	}
	aE = u + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	H = aE
J:
	if H != az {
		u = H
		goto G
	}
F:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(ax))) = W
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = W
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bI = bH & 223
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(bI)
B:
	aH = c + q
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+19)))
	aI = int32(int64(aH) + int64(int32(20)<<(uint(I)%32)))
	aJ = g
K:
	k = aJ & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if int32(1)<<(uint(I)%32) < 32769 {
		goto L
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+int32(uint32(k)>>(uint(aK)%32))*20+k<<(uint(aK)%32)&12)))
	J = bJ
M:
	if J == 0 {
		d = e
		goto a
	}
	K = q + -20 + J*20
	L = c + K
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if bL != g {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aL == 2752 {
		l = K
		goto d
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(aL)
	Y = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	be = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bM = Fn1850(m, b+208, b+192)
	a = m.M
	if bM != 0 {
		l = K
		goto d
	}
N:
	aJ = k + 1
	goto K
g:
	bD = Fn1747(m, n)
	a = m.M
	t = bD
	goto f
C:
	n = base.F64_convert_i32_s(int32(10) << (uint(s) % 32))
	goto D
O:
	aG = u + 1
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(aG)
	H = aG
	goto J
h:
	aB = j + 1
	goto H
I:
	aF = G + j>>3*20 + j<<1&14
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bG == 0 {
		goto O
	}
	goto h
L:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aI+k>>3*20+k<<1&14))))
	J = bK
	goto M
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto P
	}
	aM = 2147483647
Q:
	if base.F64_ne(f, f) != 0 {
		goto R
	}
	aN = aM
S:
	d = aN
	goto a
P:
	aM = -2147483648
	goto Q
R:
	aN = 0
	goto S
i:
	bR = *(*int32)(unsafe.Add(a, uint32(c+aW+aQ)+8))
	aX = c + bR + aV*12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 2752 {
		goto b
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(aX+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(aY)
	ab = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bS = Fn1850(m, b+144, b+128)
	a = m.M
	if bS != 0 {
		goto b
	}
	d = 0
	goto a
p:
	aV = O + 1
	aW = aP
	goto i
n:
	aU = Fn942(m, aR, v, g)
	a = m.M
	if aU == 0 {
		d = aO
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[72]))
	aV = aU
	aW = bQ
	goto i
t:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	Q = bY
	goto u
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+b0+P*24)+8))
	a1 = 12
	a2 = c + b2 + 8
	goto x
}
func Fn758(m *base.Module) int32 {
	a := m.M
	var bb, bc, b, c, f, Z, bd, aa, n, D, o, be, bf, E, v, ab int32
	var F, p, i, G, ac, ad, bg, bh, bi, bj, bk, bl, q, g, ae, H int32
	var h, j, I, af, bm, bn, ag, ah, J, bo, bp, ai, bq, br, K, aj int32
	var d, bs, bt, bu, ak, bv, bw, al, am, w, r, x, an, bx, by, ao int32
	var ap, e, aq, ar, L, N, y, bz, s, bA, O, P, bB, as, at, au int32
	var av, aw, z, ax, Q, A, t, bC, bD, ay, bE, bF, bG, az, aA, aB int32
	var aC, bH, bI, aD, u, k, aE, bJ, bK, bL, aF, aG, aH, aI, bM, bN int32
	var aJ, R, bO, l, bP, bQ, bR, aK, S, aL, bS, bT, bU, T int32
	var aM, aN, aO, aP, aQ, aR, bV, aS, aT, aU, aV, aW, aX, B, aY, bW int64
	var aZ, a0, C, a1, bX, a2, a3, a4, a5, a6, a7 int64
	var bY, bZ, a8, U, b0, b1, a9, V, W, X, b2, b3, b4, b5, ba, Y float64
	_, _, _, _, _, _, _, _, _ = bb, bd, bp, bA, bB, bF, bH, bJ, bM
	bb = 0
	aM = 0
	bc = m.G0
	b = bc - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	if Z <= f {
		p = f
		i = -1
		goto e
	}
	bd = 0
	bY = *(*float64)(unsafe.Add(a, _consts[76]))
	bZ = *(*float64)(unsafe.Add(a, _consts[77]))
	aa = base.I32_trunc_sat_f64_u(bZ) + c + 4
	n = -1
	D = f << 1
	o = f
t:
	if base.F64_eq(bY, float64(0)) != 0 {
		goto u
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aa+D))))
	E = be
v:
	if E != 125 {
		goto w
	}
	p = o
	i = n
e:
	if i == -1 {
		goto x
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = 4665597272560500736
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	G = Fn1061(m, f, i, b+192)
	a = m.M
	if G == -1 {
		goto y
	}
	ac = i + 1
	if G == 0 {
		q = ac
		goto f
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = 4676922242326593536
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	ad = Fn1061(m, ac, p, b+176)
	a = m.M
	if ad == -1 {
		goto z
	}
	if G == 2 {
		goto A
	}
	a8 = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a8
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	bV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bg = Fn1065(m, ad, b+160)
	a = m.M
	T = bg
g:
	m.G0 = b + 352
	return T
C:
	p = v
	i = F
	goto e
u:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aa+o))))
	E = bf
	goto v
w:
	v = o + 1
	*(*int32)(unsafe.Add(a, _consts[74])) = v
	if n == -1 {
		goto D
	}
	ab = n
E:
	if E == 61 {
		goto F
	}
	F = n
G:
	if v < Z {
		n = F
		D = D + 2
		o = v
		goto t
	}
	goto C
D:
	ab = o
	goto E
F:
	F = ab
	goto G
y:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = 4665658845211656192
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn749(m, b, b+128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = 4665825970979078144
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn749(m, b, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if g < 1 {
		goto b
	}
	ae = c + 8424
	H = p - q
	h = 0
I:
	if H < 1 {
		goto J
	}
	j = 0
	I = q<<1 + c + 4
K:
	af = h + j
	if af < 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if bm <= af {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+j)+uint32(_consts[79]))))
	J = bn
L:
	switch J + -59 {
	case 0, 2:
		goto c
	default:
	}
	bo = *(*int32)(unsafe.Add(a, _consts[75]))
	if bo <= q+j {
		K = -1
		goto i
	}
	bp = 0
	b0 = *(*float64)(unsafe.Add(a, _consts[77]))
	ai = base.I32_trunc_sat_f64_u(b0)
	b1 = *(*float64)(unsafe.Add(a, _consts[76]))
	if base.F64_eq(b1, float64(0)) != 0 {
		goto M
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(I+ai))))
	K = bq
i:
	if J != K {
		goto c
	}
	aj = j + 1
	if aj < H {
		j = aj
		I = I + 2
		goto K
	}
J:
	a9 = math.Float64frombits(uint64(0x7ff8000000000000))
	d = h + H
	if d < 0 {
		V = a9
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if bs <= d {
		V = a9
		goto j
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ae+d)+4)))
	V = base.F64_convert_i32_u(bt)
j:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	aY = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	bW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	bu = Fn1863(m, b+64, b+48)
	a = m.M
	switch bu {
	case 0, 2:
		goto c
	default:
	}
	if d < -1 {
		goto k
	}
	ak = d + 1
	aZ = base.I64_extend_i32_u(ak)
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	if a0 <= aZ {
		goto N
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ak)+4)))
	w = bv
l:
	if g <= d+2 {
		y = 0
		goto m
	}
	r = d
	x = 0
O:
	an = r + 2
	if an < 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if bx <= an {
		goto n
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+8430+r))))
	e = by
P:
	if e == 59 {
		y = x
		goto m
	}
	if w != 103 {
		goto Q
	}
	aq = e + -48
	if uint32(aq) < 10 {
		L = aq
		goto o
	}
	if 5 < uint32(e+-97) {
		goto R
	}
	L = e + -87
o:
	N = L + x<<4
S:
	if r+3 < g {
		r = r + 1
		x = N
		goto O
	}
	y = N
m:
	if w != 103 {
		goto T
	}
	bz = m.G0
	s = bz - 16
	m.G0 = s
	b2 = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_ne(b2, float64(0)) != 0 {
		goto U
	}
	Fn867(m, s)
	a = m.M
U:
	bA = 0
	O = *(*int32)(unsafe.Add(a, _consts[81]))
	P = *(*int32)(unsafe.Add(a, _consts[82]))
	if P < 1 {
		R = O
		goto p
	}
	bB = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, _consts[80]))
	at = base.I32_trunc_sat_f64_u(b3)
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto V
	}
	av = au
W:
	aw = as + av
	z = O
	ax = P
	Q = aw + P<<2
	A = aw
	t = -1
X:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if int32(uint32(y)>>(uint(bC)%32))&1 == 0 {
		goto Y
	}
	if t == -1 {
		goto Z
	}
	u = z
	k = t
d:
	aE = ax + -1
	if aE != 0 {
		z = u
		ax = aE
		Q = Q + 1
		A = A + 4
		t = k
		goto X
	}
	if k == -1 {
		R = u
		goto p
	}
	Fn861(m, s, 1)
	a = m.M
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*int32)(unsafe.Add(a, _consts[81]))
	b5 = *(*float64)(unsafe.Add(a, _consts[83]))
	aF = bL<<3 + base.I32_trunc_sat_f64_u(b5)
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto aa
	}
	aH = aG
ab:
	aI = bK + aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(aI))) = k
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[81]))
	aJ = bN + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = aJ
	R = aJ
p:
	m.G0 = s + 16
	T = R - O
	goto g
x:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	aV = 4665742408095367168
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	bi = Fn1061(m, f, p, b+112)
	a = m.M
	if bi == -1 {
		q = f
		goto f
	}
	bj = 0
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bk&128 == bj {
		goto H
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = 4665711621769789440
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	Fn749(m, b, b+96)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = 4665711621769789440
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn749(m, b, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a8 = float64(1)
	goto B
a:
	return 0
b:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = 4665711621769789440
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn749(m, b, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	goto b
c:
	if g <= h {
		S = h
		goto q
	}
	l = h
ad:
	ba = math.Float64frombits(uint64(0x7ff8000000000000))
	if l < 0 {
		Y = ba
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if bP <= l {
		Y = ba
		goto r
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8428+l))))
	Y = base.F64_convert_i32_u(bQ)
r:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	a1 = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	bX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	bR = Fn1863(m, b+32, b+16)
	a = m.M
	switch bR {
	case 0, 2:
		goto ae
	default:
		S = l
	}
q:
	aL = S + 1
	if aL < g {
		h = aL
		goto I
	}
	goto ac
h:
	U = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(U, float64(0)) != 0 {
		goto af
	}
	ag = 2147483647
ag:
	if base.F64_ne(U, U) != 0 {
		goto ah
	}
	ah = ag
ai:
	J = ah
	goto L
af:
	ag = -2147483648
	goto ag
ah:
	ah = 0
	goto ai
M:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+q+(j+ai)+4))))
	K = br
	goto i
k:
	W = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(W, float64(0)) != 0 {
		goto aj
	}
	al = 2147483647
ak:
	if base.F64_ne(W, W) != 0 {
		goto al
	}
	am = al
am:
	w = am
	goto l
N:
	if a0 <= aZ {
		goto k
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+uint32(_consts[85]))))
	w = bw
	goto l
aj:
	al = -2147483648
	goto ak
al:
	am = 0
	goto am
n:
	X = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(X, float64(0)) != 0 {
		goto an
	}
	ao = 2147483647
ao:
	if base.F64_ne(X, X) != 0 {
		goto ap
	}
	ap = ao
aq:
	e = ap
	goto P
an:
	ao = -2147483648
	goto ao
ap:
	ap = 0
	goto aq
Q:
	N = x*10 + e + -48
	goto S
R:
	if uint32(e+-65) < 6 {
		goto ar
	}
	ar = -1
as:
	L = ar
	goto o
ar:
	ar = e + -55
	goto as
T:
	if i != -1 {
		goto b
	}
	bO = Fn1057(m, y)
	a = m.M
	T = bO
	goto g
V:
	av = at
	goto W
Y:
	ay = -1
	if t == ay {
		u = z
		k = ay
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn861(m, s, 1)
	a = m.M
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[81]))
	b4 = *(*float64)(unsafe.Add(a, _consts[83]))
	az = bG<<3 + base.I32_trunc_sat_f64_u(b4)
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto at
	}
	aB = aA
au:
	aC = as + aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = t
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[81]))
	aD = bI + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = aD
	u = aD
	k = -1
	goto d
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	u = z
	k = bD
	goto d
at:
	aB = az
	goto au
aa:
	aH = aF
	goto ab
s:
	S = g
	goto q
ae:
	aK = l + 1
	if g != aK {
		l = aK
		goto ad
	}
	goto s
	goto s
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, R, S, T, U, V, W, i, X, Y, Z, aa, ab, ac, p, q int64
	var r, f, ad, ae, s, t, af, ag, u, ah, ai, aj, ak, v, w, al int64
	var am, x, an, ao, ap, aq, y, ar, as, at, au, c, z, A, av, aw int64
	var B, C, ax, ay, j, az, aA, aB, aC, aD, D, E, aE, aF, k, aG int64
	var aH, aI, aJ, aK, d, F int64
	var aL, b, g, G, aM, aN, l, H, aO, aP, aQ, I, aR, aS, aT, aU int32
	var aV, aW, aX, J, K, aY, aZ, a0, L, a1, a2, a3, a4, N, a5 int32
	var a6, a7, O, h, P, a8, a9, n, Q, ba, bb, o float64
	e = 0
	aL = m.G0
	b = aL - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 == 67 {
		goto i
	}
	if g < 6 {
		goto i
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a6) == G) == G {
		goto m
	}
i:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
b:
	m.G0 = b + 544
	return
m:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	V = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	Fn789(m, b+512, b+416, b+400)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if i == 0 {
		goto j
	}
	if i != 7 {
		goto n
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto j
	}
n:
	if base.I32_wrap_i64(i) != 6 {
		goto o
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn1159(m, b+528, b+384, b+368, b+352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+528))
	p = *(*int64)(unsafe.Add(a, uint32(b)+536))
	l = base.I32_wrap_i64(p)
	if l&-129 == 67 {
		goto k
	}
	if l < 6 {
		goto k
	}
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(O) != 0) != 0 {
		goto p
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	goto b
a:
	return
c:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	K = Fn1863(m, b+144, b+128)
	a = m.M
	if K != 2 {
		L = K
		goto q
	}
	if 1 < uint64(f+-1) {
		goto g
	}
	if f == 2 {
		goto r
	}
	Q = h
s:
	if base.F64_ne(Q, float64(0)) != 0 {
		goto g
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+240))
	L = base.B2i32(a0 == aY)
q:
	if L == 0 {
		goto g
	}
	B = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn807(m, b+528, b+112, b+96, -1308455042)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	if j == 0 {
		goto d
	}
	if j != 7 {
		goto t
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto d
	}
t:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn1170(m, b+528, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
u:
	d = *(*int64)(unsafe.Add(a, uint32(b)+536))
	o = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto e
	}
v:
	N = base.I32_wrap_i64(d)
	if N < 6 {
		goto w
	}
	if N&-129 != 67 {
		goto e
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto b
l:
	c = *(*int64)(unsafe.Add(a, uint32(b)+536))
	n = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	if c == 0 {
		goto c
	}
	if c != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
x:
	J = base.I32_wrap_i64(c)
	if J < 6 {
		goto y
	}
	if J&-129 != 67 {
		goto c
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto b
p:
	Fn1758(m, 42, 192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1758(m, 42, 152)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 2 < uint32(g+-34) {
		goto z
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	r = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	H = Fn1863(m, b+304, b+288)
	a = m.M
	if H != 2 {
		I = H
		goto A
	}
	if 1 < uint64(f+-1) {
		goto h
	}
	if f == 2 {
		goto B
	}
	P = h
C:
	if base.F64_ne(P, float64(0)) != 0 {
		goto h
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+240))
	I = base.B2i32(aQ == aO)
A:
	if I == 0 {
		goto h
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Fn807(m, b+496, b+272, b+256, 1769632442)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if u == 0 {
		goto f
	}
	if u != 7 {
		goto D
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto f
	}
D:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn1170(m, b+528, b+240, b+224)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
z:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn487(m, l0, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	goto c
h:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn807(m, b+496, b+208, b+192, -1308455042)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if x == 0 {
		goto f
	}
	if x != 7 {
		goto E
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto f
	}
E:
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn1170(m, b+528, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto l
B:
	P = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
	goto C
e:
	Fn1758(m, 42, 192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	goto e
g:
	D = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn807(m, b+528, b+48, b+32, 1769632442)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto F
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto d
	}
F:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn1170(m, b+528, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto u
r:
	Q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
	goto s
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, Q, i, p, e, q, R, S, r, s, T, U, j, t, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var k, am, an, u, v, ao, ap, w, x, aq, ar, y, z, as, at, A int64
	var B, au, av, C, D, aw, ax, ay, az, aA, aB, E, F, aC, aD int64
	var aE, b, l, f, aF, aG, aH, G, aI, aJ, aK, H, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, I, J, K, aT, L, N, O, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3 int32
	var a4, a5, n, P, o, a6, a7, g, h, a8, a9, ba float64
	c = 0
	aE = m.G0
	b = aE - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = l + base.I32_trunc_sat_f64_u(a4)
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aF) < 2 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aG) < 2 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+aH)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ != 0 {
		goto k
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	r = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	Fn723(m, b+624, b+400, b+384)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+624))
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	t = j & 4294967295
	if t != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn716(m, l0, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	m.G0 = b + 640
	return
f:
	Fn1758(m, 42, 45360)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1758(m, 42, 45200)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1758(m, 42, 7248)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+aK)))
	if e != 0 {
		goto o
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	goto d
i:
	if d&4398046511104 == 0 {
		goto p
	}
	G = b + 624
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = Q
	n = a5
q:
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI == 0 {
		goto l
	}
	goto j
p:
	i = int64(uint64(d)>>43) & 255
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto q
o:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		H = b + 624
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
e:
	if t != 6 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	Fn1696(m, b+624, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	k = *(*int64)(unsafe.Add(a, uint32(b)+632))
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn809(m, b+512, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aP != 0 {
		goto s
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto b
	}
s:
	u = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Fn807(m, b+624, b+256, b+240, 378559351)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aR != 2 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto b
	}
	w = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	Fn616(m, b+624, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(g)
t:
	y = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn616(m, b+592, b+192, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto h
	}
	O = base.I32_trunc_sat_f64_s(h)
u:
	if O|K == 0 {
		goto v
	}
	A = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn807(m, b+624, b+160, b+144, 1217607948)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aV != 2 {
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = o
	C = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn807(m, b+496, b+128, b+112, 344506837)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn607(m, b+624, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(a9, float64(0)) != 0 {
		goto b
	}
	Fn1758(m, 42, 45272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto m
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	I = 2147483647
x:
	if base.F64_ne(g, g) != 0 {
		goto y
	}
	J = I
z:
	K = J
	goto t
w:
	I = -2147483648
	goto x
y:
	J = 0
	goto z
h:
	if base.F64_lt(h, float64(0)) != 0 {
		goto A
	}
	L = 2147483647
B:
	if base.F64_ne(h, h) != 0 {
		goto C
	}
	N = L
D:
	O = N
	goto u
A:
	L = -2147483648
	goto B
C:
	N = 0
	goto D
v:
	E = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn807(m, b+624, b+64, b+48, -1892672149)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if a0 != 0 {
		goto b
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto b
	}
	if base.I32_wrap_i64(k) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, ag, h, r, B, e, C, ah, ai, D, E, aj, ak, s, F int64
	var l, al, am, an, ao, ap, G, aq, ar, t, as, at, au, av, aw, n int64
	var i, ax, ay, H, az, aA, u, aB, aC, I, aD, aE, aF, aG, aH, aI int64
	var J, aJ, aK, v, K, L, aL int64
	var aM, b, f, g, aN, aO, aP, N, aQ, aR, aS, O, aT, P, w, aU int32
	var aV, Q, R, aW, aX, aY, S, o, c, aZ, x, a0, a1, a2, p, a3 int32
	var T, a4, a5, a6, U, V, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, q, y, W, X, bi, bj, Y, Z, z, aa, ab, ac, ad, A float64
	var bk, j, ae, bl, bm, af, bn float64
	k = 0
	aM = m.G0
	b = aM - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = f + base.I32_trunc_sat_f64_u(bg)
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aN) < 2 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aO) < 2 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+aP)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto t
	}
	y = base.F64_reinterpret_i64(d)
	r = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = y
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aR != 0 {
		goto v
	}
u:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	D = 4675544554256990208
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn723(m, b+336, b+208, b+192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+336))
	s = *(*int64)(unsafe.Add(a, uint32(b)+344))
	F = s & 4294967295
	if F != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto h
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if l == 0 {
		goto i
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+272))
	P = base.I32_trunc_sat_f64_u(X)
	if l != 7 {
		goto w
	}
	if P == 0 {
		goto i
	}
w:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	w = base.I32_wrap_i64(l)
	if w == 7 {
		Q = P
		goto j
	}
	if w != 33 {
		goto x
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	Fn799(m, b+304, b+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+304))
	t = an
	Y = bi
y:
	if base.I32_wrap_i64(t) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
l:
	m.G0 = b + 352
	return
z:
	Fn1758(m, 42, 45584)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1758(m, 42, 5720)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1758(m, 42, 45520)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1758(m, 42, 45448)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1758(m, 42, 5720)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 7248)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if d&4398046511104 == 0 {
		goto B
	}
	N = b + 336
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+336))
	q = bh
	h = ag
C:
	if h == 0 {
		goto b
	}
	if h != 7 {
		y = q
		r = h
		goto g
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto b
	}
	y = q
	r = h
	goto g
B:
	q = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto C
v:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+aS)))
	if e == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		O = b + 336
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
h:
	if F != 6 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	Fn1159(m, b+336, b+176, b+160, b+144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	S = base.I32_wrap_i64(n)
	if S < 6 {
		goto n
	}
	if S&-129 == 67 {
		goto n
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	z = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = base.I32_trunc_sat_f64_u(z)
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	c = base.I32_wrap_i64(i)
	if c&-129 == 67 {
		goto d
	}
	if c < 6 {
		goto d
	}
	if base.B2i32(c == 7)&base.B2i32(o == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = z
	if c == 7 {
		T = o
		goto o
	}
	if c != 33 {
		goto D
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	Fn501(m, b+336, b+128)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(H+-1) {
		goto E
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ab = float64(0)
	j = base.F64_convert_i32_u(base.F64_gt(aa, ab) | base.F64_lt(aa, ab) ^ 1)
e:
	ae = float64(0)
	if base.F64_gt(j, ae)|base.F64_lt(j, ae) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l0))) = Z
	goto l
k:
	Fn714(m, l0, w)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto l
j:
	R = f + Q
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	aW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	t = ar
	Y = base.F64_convert_i32_s(aW)
	goto y
x:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn797(m, b+336, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	if base.I32_wrap_i64(G) != 7 {
		goto k
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Q = base.I32_trunc_sat_f64_u(bj)
	goto j
p:
	if i != 7 {
		goto F
	}
	if o == 0 {
		goto m
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = z
	if c == 7 {
		U = o
		goto r
	}
	if c != 33 {
		goto G
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn799(m, b+304, b+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+304))
	v = aG
	af = bl
H:
	if base.I32_wrap_i64(v) == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = af
I:
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	aL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn607(m, b+320, b+48, b+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_eq(bn, float64(0)) != 0 {
		goto z
	}
	goto q
d:
	if i == 0 {
		goto m
	}
	goto p
o:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+T)+4)))
	j = base.F64_convert_i32_u(a4 & 1)
	goto e
D:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Fn797(m, b+320, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	if base.I32_wrap_i64(I) != 7 {
		goto q
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+304))
	T = base.I32_trunc_sat_f64_u(bk)
	goto o
E:
	if base.B2i32(H == 0) != 0 {
		j = base.F64_convert_i32_u(int32(1))
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	x = b + 112
	u = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if u != 1 {
		goto J
	}
	ac = *(*float64)(unsafe.Add(a, uint32(x)))
	ad = float64(0)
	p = base.F64_gt(ac, ad) | base.F64_lt(ac, ad)
f:
	j = base.F64_convert_i32_u(base.B2i32(p == 0))
	goto e
J:
	A = *(*float64)(unsafe.Add(a, uint32(x)))
	if u&-129 == 67 {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[0]))
		a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(A))))
		p = base.B2i32(a2 != a0)
		goto f
	}
	if u == 4 {
		p = base.F64_ne(A, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto f
s:
	Fn714(m, b+224, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto I
r:
	V = f + U
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(V)+5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = aK
	af = base.F64_convert_i32_s(a7)
	goto H
G:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn797(m, b+336, b+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	if base.I32_wrap_i64(J) != 7 {
		goto s
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+320))
	U = base.I32_trunc_sat_f64_u(bm)
	goto r
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, G, am, h, an, ao, H, ap, aq, r, ar, as, I, at, J, au int64
	var av, aw, ax, ay, e, K, az, aA, aB, aC, L, aD, aE, aF, aG, aH int64
	var s, d, aI, aJ, aK, aL, N, O, aM, aN, f, P, Q, R, aO, aP int64
	var aQ, aR, S, aS, aT, aU int64
	var aV, b, j, g, i, aW, T, l, aX, aY, U, V, t, W, aZ, u int32
	var a0, a1, a2, n, v, w, a3, X, Y, a4, Z, aa, a5, x, k, a6 int32
	var a7, a8, ab, y, ac, o, a9, ad, z, ba, bb, p, A, bc, bd, be int32
	var ae, bf, af, bg, bh, bi int32
	var bj, bk, q, ag, ah, ai, aj, B, bl, C, bm, bn, D, E, ak, F float64
	var al float64
	c = 0
	aV = m.G0
	b = aV - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = j + base.I32_trunc_sat_f64_u(bj)
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aW != 72 {
		goto b
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = base.I32_trunc_sat_f64_u(bk)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(T)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	l = *(*int32)(unsafe.Add(a, uint32(j+T)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	Fn993(m, b+448, b+288)
	a = m.M
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[88]))
	U = base.B2i32(-1 < l) & base.B2i32(aY == aX)
	q = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if h != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = q
	w = 1
n:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	Fn797(m, b+432, b+240)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	if base.I32_wrap_i64(I) != 7 {
		Z = w
		aa = 1
		goto o
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+416))
	X = w
	Y = base.I32_trunc_sat_f64_u(bl)
p:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+Y)+4)))
	Z = X
	aa = (a4 ^ -1) & 1
o:
	if U&(Z|aa) == 0 {
		goto b
	}
	if h == 0 {
		goto h
	}
q:
	if h != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto h
	}
r:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l)
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Fn991(m, b+448, b+80, b+64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
h:
	if i < 1 {
		goto s
	}
	x = j
	k = 0
t:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a6) <= uint32(k) {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a7) <= uint32(k) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(x+a8)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
d:
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	y = l + k
	C = base.F64_convert_i32_s(y)
	bm = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if -1 < y {
		o = y
		goto v
	}
	if base.F64_gt(C, float64(0)) != 0 {
		goto w
	}
	ac = 0
x:
	o = ac
v:
	if 2147483646 < uint32(o) {
		goto i
	}
	if base.F64_ne(C, base.F64_convert_i32_u(o)) != 0 {
		goto i
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	Fn1834(m, base.I32_trunc_sat_f64_u(bm), o, b)
	a = m.M
y:
	ad = k + 1
	if i != ad {
		x = x + 8
		k = ad
		goto t
	}
s:
	al = base.F64_convert_i32_s(l + i)
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 464
	return
j:
	Fn1758(m, 42, 5200)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1758(m, 42, 5248)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto j
	}
	if s != 7 {
		goto B
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto j
	}
B:
	z = base.I32_wrap_i64(s)
	if uint32(z+-1) < 2 {
		goto k
	}
	if z == 195 {
		goto k
	}
	if z != 67 {
		goto C
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	Fn896(m, b+416, b+224, b+208, b+192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
D:
	N = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Fn790(m, b+448, b+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(base.F64_add(D, base.F64_convert_i32_s(i)), float64(9.007199254740991e+15)) != 0 {
		goto A
	}
	if i < 1 {
		F = D
		goto E
	}
	p = 0
	A = j
	E = D
F:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = E
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bc) <= uint32(p) {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bd) <= uint32(p) {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(A+be)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	ak = base.F64_add(E, float64(1))
	Fn805(m, b+448, b+160, b+144, b+128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	af = p + 1
	if i != af {
		p = af
		A = A + 8
		E = ak
		goto F
	}
	F = ak
E:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = F
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn991(m, b+448, b+112, b+96)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	al = F
	goto z
m:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = q
	V = base.I32_trunc_sat_f64_u(q)
	t = base.B2i32(h == 7) & base.B2i32(V == 0)
	W = base.I32_wrap_i64(h)
	if W == 7 {
		X = t
		Y = V
		goto p
	}
	if W != 33 {
		w = t
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	Fn501(m, b+448, b+272)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(H+-1) {
		goto H
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ah = float64(0)
	v = base.F64_gt(ag, ah) | base.F64_lt(ag, ah) ^ 1
l:
	if U&(t|(v^1)) == 0 {
		goto b
	}
	goto q
a:
	return
H:
	if base.B2i32(H == 0) != 0 {
		v = 1
		goto l
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	u = b + 256
	r = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if r != 1 {
		goto I
	}
	ai = *(*float64)(unsafe.Add(a, uint32(u)))
	aj = float64(0)
	n = base.F64_gt(ai, aj) | base.F64_lt(ai, aj)
g:
	v = base.B2i32(n == 0)
	goto l
I:
	B = *(*float64)(unsafe.Add(a, uint32(u)))
	if r&-129 == 67 {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[0]))
		a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(B))))
		n = base.B2i32(a2 != a0)
		goto g
	}
	if r == 4 {
		n = base.F64_ne(B, float64(0))
		goto g
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(B) != 0)
	goto g
c:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	goto d
u:
	if e&4398046511104 != 0 {
		ab = b + 448
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
w:
	ac = -1
	goto x
i:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = C
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn794(m, b+352, b+48, b+32, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto y
C:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	goto D
e:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = P
	goto f
G:
	if f&4398046511104 != 0 {
		ae = b + 448
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, ad, h, q, B, e, C, ae, af, D, E, ag, ah, r, F int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, G, at, au, s, i int64
	var av, aw, H, ax, ay, t, az, aA, I, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, J, aL, aM, u, K, L, aN, aO int64
	var aP, b, j, g, aQ, aR, aS, N, aT, aU, aV, O, aW, aX, aY, v int32
	var aZ, a0, a1, l, a2, a3, n, c, a4, w, a5, a6, a7, o, a8, P int32
	var a9, ba, bb, Q, R, bc, bd, be, bf, bg int32
	var bh, bi, p, x, S, T, U, V, W, y, z, X, Y, Z, aa, A float64
	var bj, k, ab, bk, bl, ac, bm float64
	f = 0
	aP = m.G0
	b = aP - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = j + base.I32_trunc_sat_f64_u(bh)
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aQ) < 2 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aR) < 2 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+aS)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto r
	}
	x = base.F64_reinterpret_i64(d)
	q = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = x
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU != 0 {
		goto t
	}
s:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	D = 4675558847908151296
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	Fn723(m, b+384, b+240, b+224)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+384))
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	F = r & 4294967295
	if F != 0 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto j
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn829(m, l0, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	m.G0 = b + 400
	return
u:
	Fn1758(m, 42, 45752)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1758(m, 42, 5720)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = base.I32_trunc_sat_f64_u(z)
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	c = base.I32_wrap_i64(i)
	if c&-129 == 67 {
		goto e
	}
	if c < 6 {
		goto e
	}
	if base.B2i32(c == 7)&base.B2i32(n == 0) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = z
	if c == 7 {
		P = n
		goto m
	}
	if c != 33 {
		goto v
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn501(m, b+384, b+128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(H+-1) {
		goto w
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Y = float64(0)
	k = base.F64_convert_i32_u(base.F64_gt(X, Y) | base.F64_lt(X, Y) ^ 1)
f:
	ab = float64(0)
	if base.F64_gt(k, ab)|base.F64_lt(k, ab) != 1 {
		goto n
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
x:
	if i != 7 {
		goto y
	}
	if n == 0 {
		goto k
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = z
	if c == 7 {
		Q = n
		goto o
	}
	if c != 33 {
		goto z
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	Fn799(m, b+352, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+352))
	u = aI
	ac = bk
A:
	if base.I32_wrap_i64(u) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ac
B:
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn607(m, b+384, b+48, b+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(bm, float64(0)) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
C:
	Fn1758(m, 42, 45680)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 7248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if d&4398046511104 == 0 {
		goto D
	}
	N = b + 384
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = bi
	h = ad
E:
	if h == 0 {
		goto b
	}
	if h != 7 {
		x = p
		q = h
		goto i
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto b
	}
	x = p
	q = h
	goto i
D:
	p = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto E
t:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aV)))
	if e == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = C
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		O = b + 384
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
j:
	if F != 6 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn1166(m, b+304, b+208, b+192, b+176, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(G+-1) {
		goto F
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto l
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
F:
	if G == 0 {
		goto q
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	v = b + 144
	s = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if s != 1 {
		goto G
	}
	V = *(*float64)(unsafe.Add(a, uint32(v)))
	W = float64(0)
	l = base.F64_gt(V, W) | base.F64_lt(V, W)
g:
	if l != 0 {
		goto l
	}
	goto q
G:
	y = *(*float64)(unsafe.Add(a, uint32(v)))
	if s&-129 == 67 {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		a1 = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(y))))
		l = base.B2i32(a1 != aZ)
		goto g
	}
	if s == 4 {
		l = base.F64_ne(y, float64(0))
		goto g
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto g
e:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	if i == 0 {
		goto k
	}
	goto x
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
m:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+P)+4)))
	k = base.F64_convert_i32_u(a9 & 1)
	goto f
v:
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn797(m, b+368, b+96)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	if base.I32_wrap_i64(I) != 7 {
		goto n
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	P = base.I32_trunc_sat_f64_u(bj)
	goto m
w:
	if base.B2i32(H == 0) != 0 {
		k = base.F64_convert_i32_u(int32(1))
		goto f
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	w = b + 112
	t = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if t != 1 {
		goto H
	}
	Z = *(*float64)(unsafe.Add(a, uint32(w)))
	aa = float64(0)
	o = base.F64_gt(Z, aa) | base.F64_lt(Z, aa)
h:
	k = base.F64_convert_i32_u(base.B2i32(o == 0))
	goto f
H:
	A = *(*float64)(unsafe.Add(a, uint32(w)))
	if t&-129 == 67 {
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[0]))
		a7 = *(*int32)(unsafe.Add(a, uint32(a6+base.I32_trunc_sat_f64_u(A))))
		o = base.B2i32(a7 != a5)
		goto h
	}
	if t == 4 {
		o = base.F64_ne(A, float64(0))
		goto h
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto h
p:
	Fn714(m, b+256, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto B
o:
	R = j + Q
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	bc = *(*int32)(unsafe.Add(a, uint32(R)+8))
	u = aM
	ac = base.F64_convert_i32_s(bc)
	goto A
z:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	Fn797(m, b+384, b+64)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	if base.I32_wrap_i64(J) != 7 {
		goto p
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+368))
	Q = base.I32_trunc_sat_f64_u(bl)
	goto o
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, G, ax, ay, H, s, c, g, I, az, aA, aB, J, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, N, O, P, Q int64
	var aN, z, h, R, aO, aP, aQ, S, aR, aS, aT, aU, i, t int64
	var aV, b, T, U, aW, aX, aY, V, A, j, W, aZ, n, X, f, B int32
	var a0, Y, o, a1, a2, a3, Z, a4, aa, a5, ab, a6, ac, a7, a8, ad int32
	var ae, af, ag, ah, a9, ai, aj, ak, ba, al, am, an, C, u, bb, bc int32
	var bd, be, v, bf, ao, w, ap, aq, p, bg, bh, bi, ar, bj, as, D int32
	var bk int32
	var bl, bm, bn, at, au, k, d, av, E, F, x, l, aw, y float64
	_, _, _ = a0, a7, a8
	e = 0
	aV = m.G0
	b = aV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	T = Fn1863(m, b+224, b+208)
	a = m.M
	if T != 2 {
		V = T
		goto i
	}
	if G == 2 {
		goto b
	}
	if G&4294967167 != 67 {
		goto b
	}
	U = base.I32_trunc_sat_f64_u(bl)
	if U != 0 {
		goto r
	}
	t = r
	y = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 368
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	W = j + A
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ != 0 {
		goto s
	}
	t = 1
	y = float64(0)
	goto c
i:
	if V == 0 {
		goto b
	}
	t = r
	y = float64(0)
	goto c
r:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+U)))
	V = base.B2i32(aY == aW)
	goto i
s:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = j + A
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(bn)
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	f = 0
	c = 1
	k = au
	d = au
	B = W
t:
	a0 = base.B2i32(-1 < f)
	if -1 < f {
		o = f
		goto u
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	o = Y
u:
	if 2147483646 < uint32(o) {
		goto j
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(a1) <= uint32(o) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a2) <= uint32(o) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a3+o<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aa = Fn1863(m, b+160, b+144)
	a = m.M
	if aa != 2 {
		ab = aa
		goto z
	}
	if base.B2i32(base.I32_wrap_i64(H) != 2)&base.B2i32(H&4294967167 == 67) == 0 {
		goto k
	}
	if X == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+X)))
	ab = base.B2i32(a5 == 0)
z:
	if ab == 0 {
		goto k
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
B:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	av = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ac = Fn1863(m, b+96, b+80)
	a = m.M
	if ac != 2 {
		ai = ac
		goto l
	}
	a7 = base.B2i32(s&4294967295 == 2)
	if s&4294967295 == 2 {
		goto C
	}
	E = at
D:
	a8 = base.B2i32(base.I32_wrap_i64(q) == 2)
	if base.I32_wrap_i64(q) == 2 {
		goto E
	}
	F = av
F:
	if s&4294967295 == 2 {
		goto G
	}
	N = s
H:
	ad = base.I32_wrap_i64(N)
	if base.I32_wrap_i64(q) == 2 {
		goto I
	}
	O = q
J:
	ae = base.I32_wrap_i64(O)
	if ae&-129 != 67 {
		goto m
	}
	if ad != 1 {
		goto m
	}
	if base.F64_ne(E, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	af = base.I32_trunc_sat_f64_u(F)
	if af != 0 {
		ah = af
		goto n
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aj = Fn1863(m, b+64, b+48)
	a = m.M
	if aj != 2 {
		al = aj
		goto K
	}
	if c&4294967167 != 67 {
		z = c
		x = d
		goto p
	}
	ak = base.I32_trunc_sat_f64_u(d)
	if ak == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	al = base.B2i32(ba == 0)
K:
	if al == 0 {
		z = c
		x = d
		goto p
	}
L:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[2]))))
	C = am * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bb) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = u + an
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	v = u
N:
	bf = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ao + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	ap = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, ao+ap, int32(0), int32(32))
	z = 72
	x = base.F64_convert_i32_u(v)
p:
	if -1 < f {
		p = f
		goto O
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto P
	}
	aq = 0
Q:
	p = aq
O:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bg) <= uint32(p) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bh) <= uint32(p) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bi+p<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
S:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn1842(m, b+352, base.I32_trunc_sat_f64_u(x), b)
	a = m.M
	i = z
	l = x
a:
	as = f + 1
	if as < f {
		goto T
	}
	D = as
U:
	aw = base.F64_convert_i32_s(D)
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aw, base.F64_convert_i32_u(bk)) != 0 {
		f = D
		c = i
		k = aw
		d = l
		B = n
		goto t
	}
	t = i
	y = l
	goto c
v:
	Y = -1
	goto w
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn789(m, b+304, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	goto y
x:
	if g&4398046511104 != 0 {
		Z = b + 352
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
h:
	return
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn1066(m, b+256, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto h
	}
	goto B
l:
	if ai == 0 {
		i = c
		l = d
		goto a
	}
	goto o
C:
	E = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(at))
	goto D
E:
	F = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(av))
	goto F
G:
	N = 1
	goto H
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	ai = base.B2i32(a9 == 0)
	goto l
m:
	if ae != 1 {
		i = c
		l = d
		goto a
	}
	if ad&-129 != 67 {
		i = c
		l = d
		goto a
	}
	if base.F64_ne(F, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	ag = base.I32_trunc_sat_f64_u(E)
	if ag == 0 {
		goto o
	}
	ah = ag
	goto n
I:
	O = 1
	goto J
M:
	be = Fn1760(m, an, 72)
	a = m.M
	v = be
	goto N
P:
	aq = -1
	goto Q
f:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto g
q:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn789(m, b+288, b+32, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto h
	}
	goto S
R:
	if h&4398046511104 != 0 {
		ar = b + 352
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
T:
	D = 2147483647
	goto U
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, S, aP, aQ, v, T, U, aR, aS, aT, aU, aV, aW, V, d, W int64
	var aX, aY, X, e, Y, aZ, a0, Z, a1, a2, w, aa, ab, a3, a4, a5 int64
	var a6, a7, a8, ac, a9, ba, x, ad, ae, bb, bc, bd, be, bf, bg int64
	var bh, b, y, af, g, bi, ag, ah, z, i, bj, bk, bl, bm, j, bn int32
	var ai, k, aj, A, bo, bp, bq, l, br, B, ak, bs, bt, bu, al, bv int32
	var bw, bx, by, am, an, ao, ap, C, D, n, aq, o, p, ar, bz, as int32
	var at, E, q, bA, bB, bC, bD, f, au, av, r, aw, ax, h, s, F int32
	var G, H, ay, az, bE, bF, I, J, bG, bH, bI, t, bJ, K, aA, bK int32
	var L, bL, bM, bN, u, bO, N, aB, bP, bQ int32
	var bR, aC, aD, aE, aF, O, bS, bT, c, aG, aH, aI, aJ, aK, P, bU float64
	var bV, aL, aM, aN, aO, Q, bW, bX float64
	R = 0
	bh = m.G0
	b = bh - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = base.I32_trunc_sat_f64_u(bR)
	g = y + af
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bi {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(af)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ac+-1) {
		goto s
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto h
	}
a:
	m.G0 = b + 288
	return
t:
	Fn1758(m, 45, 5960)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt != 0 {
		goto u
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
c:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bv != 1 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if bw == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bx != 0 {
		goto w
	}
v:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	aG = float64(0)
	if base.F64_gt(c, aG) == 0 {
		goto i
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto i
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		an = 0
		goto x
	}
i:
	an = base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0))
x:
	if base.F64_lt(c, aG)|base.F64_gt(c, float64(4.294967295e+09))|an == 1 {
		goto t
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	C = base.I32_trunc_sat_f64_s(c)
y:
	D = 0
	if D < C {
		goto z
	}
	n = D
A:
	aq = 4
	if aq < n {
		goto B
	}
	o = aq
C:
	if 16777217 <= n {
		goto D
	}
	p = o << 3
	ar = p + 16
	if uint32(ar) < 8193 {
		goto E
	}
	bz = Fn1760(m, ar, 72)
	a = m.M
	f = bz
k:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	r = av + f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	aw = f + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if p == au {
		goto F
	}
	base.MemoryFill(m, av+aw, int32(0), p)
F:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(c)
G:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	F = s + f
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(h) {
		I = s
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(h) {
		I = s
		goto m
	}
	if uint32(G) < uint32(H) {
		goto H
	}
	ay = H
I:
	az = (ay - h) << 3
	if az == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, s+bE+h<<3, int32(0), az)
J:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	I = bF
m:
	*(*int32)(unsafe.Add(a, uint32(I+f))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Z+-1) {
		goto K
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto n
	}
	goto a
p:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[2]))))
	z = ag * 12
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(bj) <= uint32(i) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = i + ah
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(i)>>4)))) = uint8(bl)
	j = i
M:
	bn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ai + j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	aj = j + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, ai+aj, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(S+-1) {
		goto N
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto o
	}
	goto a
L:
	bm = Fn1760(m, ah, 72)
	a = m.M
	j = bm
	goto M
o:
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bS) == 57208 {
		goto a
	}
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn807(m, b+272, b+128, b+112, 132808088)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if B&-129 == 67 {
		goto a
	}
	if B < 6 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ak = 0
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bT) != ak) == ak {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn816(m, b+240, b+96, b+80)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto a
N:
	if S == 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	A = b + 144
	v = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if v != 1 {
		goto O
	}
	aE = *(*float64)(unsafe.Add(a, uint32(A)))
	aF = float64(0)
	l = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
e:
	if l == 0 {
		goto a
	}
	goto o
O:
	O = *(*float64)(unsafe.Add(a, uint32(A)))
	if v&-129 == 67 {
		bo = 0
		bp = *(*int32)(unsafe.Add(a, _consts[0]))
		bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(O))))
		l = base.B2i32(bq != bo)
		goto e
	}
	if v == 4 {
		l = base.F64_ne(O, float64(0))
		goto e
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto e
b:
	return
u:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(y+bu)))
	if d == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		al = b + 272
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
w:
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(y+by)))
	if e == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		am = b + 272
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto P
	}
	ao = 2147483647
Q:
	if base.F64_ne(c, c) != 0 {
		goto R
	}
	ap = ao
S:
	C = ap
	goto y
P:
	ao = -2147483648
	goto Q
R:
	ap = 0
	goto S
z:
	n = C
	goto A
B:
	o = n
	goto C
D:
	Fn1827(m, base.I64_extend_i32_u(o))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+23)>>3))+uint32(_consts[46]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[2]))))
	E = as * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if !(uint32(bA) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = q + at
		bB = *(*int32)(unsafe.Add(a, _consts[5]))
		bC = 72
		*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(q)>>4)))) = uint8(bC)
		f = q
		goto k
	}
	bD = Fn1760(m, at, 72)
	a = m.M
	f = bD
	goto k
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	ax = 0
U:
	h = ax
	goto G
T:
	ax = -1
	goto U
H:
	ay = G
	goto I
n:
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bU) == 57208 {
		goto a
	}
	aa = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn807(m, b+272, b+208, b+192, 132808088)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if K&-129 == 67 {
		goto a
	}
	if K < 6 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aA = 0
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bV) != aA) == aA {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	Fn816(m, b+240, b+176, b+160)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	goto a
K:
	if Z == 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	J = b + 224
	w = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if w != 1 {
		goto V
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(J)))
	aK = float64(0)
	t = base.F64_gt(aJ, aK) | base.F64_lt(aJ, aK)
f:
	if t == 0 {
		goto a
	}
	goto n
V:
	P = *(*float64)(unsafe.Add(a, uint32(J)))
	if w&-129 == 67 {
		bG = 0
		bH = *(*int32)(unsafe.Add(a, _consts[0]))
		bI = *(*int32)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(P))))
		t = base.B2i32(bI != bG)
		goto f
	}
	if w == 4 {
		t = base.F64_ne(P, float64(0))
		goto f
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto f
h:
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bW) == 57208 {
		goto a
	}
	ad = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn807(m, b+272, b+48, b+32, 132808088)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if N&-129 == 67 {
		goto a
	}
	if N < 6 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aB = 0
	if base.B2i32(N != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bX) != aB) == aB {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn816(m, b+240, b+16, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto a
s:
	if ac == 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	L = b + 64
	x = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if x != 1 {
		goto W
	}
	aN = *(*float64)(unsafe.Add(a, uint32(L)))
	aO = float64(0)
	u = base.F64_gt(aN, aO) | base.F64_lt(aN, aO)
g:
	if u == 0 {
		goto a
	}
	goto h
W:
	Q = *(*float64)(unsafe.Add(a, uint32(L)))
	if x&-129 == 67 {
		bL = 0
		bM = *(*int32)(unsafe.Add(a, _consts[0]))
		bN = *(*int32)(unsafe.Add(a, uint32(bM+base.I32_trunc_sat_f64_u(Q))))
		u = base.B2i32(bN != bL)
		goto g
	}
	if x == 4 {
		u = base.F64_ne(Q, float64(0))
		goto g
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto g
}
func Fn995(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, av, aw, ax, ay, az, aA, aB, u, e, aC, aD, aE, aF, I, J int64
	var aG, K, aH, aI, aJ, L, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, g, N, O, P, Q, aX, aY, aZ, R, a0, a1, a2 int64
	var a3, b, i, S, p, f, a4, c, n, j, a5, a6, T, U, V, a7 int32
	var k, a8, a9, W, X, v, o, h, Y, Z, aa, w, ab, x, ac, ad int32
	var ba, bb, ae, af, bc, ag, ah, bd, be, bf, ai, bg, bh, y, bi, bj int32
	var bk, z, bl, bm, aj, bn, bo, bp, q, A, B, C, ak, al, bq, br int32
	var D, E, bs, bt, bu, bv, bw, bx, am, an, r, F, by, bz, bA, ao int32
	var bB, ap, bC, bD, bE, bF int32
	var bG, bH, bI, l, bJ, s, aq, ar, as, G, t, bK, H, at, au float64
	d = 0
	a3 = m.G0
	b = a3 - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = base.I32_trunc_sat_f64_u(bG)
	p = i + S
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 != 72 {
		goto c
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bH)
	n = i + c
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if j < 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(c)
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a5 < j {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn802(m, b+448, b+304)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bI, float64(0)) != 0 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	Fn823(m, b+448, b+288)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	V = base.I32_trunc_sat_f64_s(l)
m:
	if j != 0 {
		goto n
	}
	o = 1
d:
	if o&V == 0 {
		goto c
	}
l:
	h = j + f
	if f < 1 {
		goto b
	}
	Y = Fn1833(m, c, h)
	a = m.M
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto o
	}
	aa = Z
p:
	w = i + aa
	ab = 3
	x = f << (uint(ab) % 32)
	ac = j << (uint(ab) % 32)
	if ac == 0 {
		goto q
	}
	base.MemoryCopy(m, w+x, w, ac)
q:
	ad = 0
	ba = Fn1833(m, S, ad)
	a = m.M
	if x == ad {
		goto r
	}
	base.MemoryCopy(m, w, i+ba, x)
r:
	if c == 0 {
		goto b
	}
	bb = 0
	ae = *(*int32)(unsafe.Add(a, _consts[25]))
	if ae == bb {
		goto b
	}
	af = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ae) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = int32(uint32(c) >> 5)
	ah = bc + ag&134217472 + ag&224
	aA = *(*int64)(unsafe.Add(a, uint32(ah)))
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(af))%64))&(aB^-1) == 0 {
		goto t
	}
s:
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(c)>>9)))) = uint8(be)
t:
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bf+af))))
	if ai == 72 {
		goto b
	}
	if ai == 246 {
		goto b
	}
	bg = 72
	bh = *(*int32)(unsafe.Add(a, _consts[89]))
	y = int32(uint32(c) >> 13)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+y))))
	switch bi + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	A = q + c
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) <= uint32(h) {
		D = q
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(C) <= uint32(h) {
		D = q
		goto h
	}
	if uint32(B) < uint32(C) {
		goto w
	}
	ak = C
x:
	al = (ak - h) << 3
	if al == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	base.MemoryFill(m, q+bq+h<<3, int32(0), al)
y:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	D = br
h:
	*(*int32)(unsafe.Add(a, uint32(D+c))) = h
	au = base.F64_convert_i32_s(h)
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 464
	return
i:
	Fn1758(m, 42, 5200)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1758(m, 42, 37968)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1758(m, 45, 38016)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto i
	}
	if u != 7 {
		goto C
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto i
	}
C:
	E = base.I32_wrap_i64(u)
	if uint32(E+-1) < 2 {
		goto j
	}
	if E == 195 {
		goto j
	}
	if E != 67 {
		goto D
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	Fn896(m, b+336, b+272, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
E:
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	Fn790(m, b+448, b+224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if f < 1 {
		goto F
	}
	aq = base.F64_convert_i32_u(f)
	ar = base.F64_add(s, aq)
	if base.F64_gt(ar, float64(9.007199254740991e+15)) != 0 {
		goto A
	}
	if base.F64_gt(ar, float64(4.294967295e+09)) == 0 {
		goto G
	}
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if aG == 72 {
		goto B
	}
G:
	as = float64(0)
	if base.F64_gt(s, as) == 0 {
		goto H
	}
	G = s
I:
	t = base.F64_add(G, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = t
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn791(m, b+448, b+208, b+192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(base.F64_add(G, aq), float64(-1))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(bK, float64(0)) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = t
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	Fn792(m, b+352, b+144, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	Fn805(m, b+448, b+112, b+96, b+80)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
K:
	if base.F64_gt(t, float64(0)) != 0 {
		G = t
		goto I
	}
H:
	am = 1
	if am < f {
		goto L
	}
	an = am
M:
	r = 0
	F = i
	H = as
N:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(by) <= uint32(r) {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bz) <= uint32(r) {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(F+bA)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	Fn805(m, b+448, b+64, b+48, b+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = r + 1
	if an != ap {
		r = ap
		F = F + 8
		H = base.F64_add(H, float64(1))
		goto N
	}
F:
	at = base.F64_add(s, base.F64_convert_i32_s(f))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = at
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn991(m, b+448, b+16, b)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		au = at
		goto z
	}
a:
	return
g:
	if base.F64_lt(l, float64(0)) != 0 {
		goto P
	}
	T = 2147483647
Q:
	if base.F64_ne(l, l) != 0 {
		goto R
	}
	U = T
S:
	V = U
	goto m
P:
	T = -2147483648
	goto Q
R:
	U = 0
	goto S
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	k = 0
T:
	if uint32(k) < uint32(a7) {
		goto U
	}
	o = 0
	goto d
V:
	o = W
	goto d
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if !(uint32(k) < uint32(a8)) {
		o = 0
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	az = *(*int64)(unsafe.Add(a, uint32(i+a9+k<<3)))
	if base.B2i32(az == 0) != 0 {
		o = 0
		goto d
	}
	W = 1
	X = k + W
	if X < k {
		goto W
	}
	v = X
X:
	if v < j {
		k = v
		goto T
	}
	goto V
W:
	v = 2147483647
	goto X
o:
	aa = Y
	goto p
k:
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(c)>>4)))) = uint8(bg)
	goto b
v:
	if c&8191 != 0 {
		goto b
	}
	goto k
u:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[90]))
	z = bk + y*12
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if bl&8 == bj {
		aj = y
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aj = bm
Y:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bo = base.I32_rem_u_s(c-aj<<13, bn)
	if bo == 0 {
		goto k
	}
	goto b
w:
	ak = B
	goto x
D:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	goto E
J:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn510(m, b+448, b+176, b+160)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto K
L:
	an = f
	goto M
e:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	goto f
O:
	if g&4398046511104 != 0 {
		ao = b + 448
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a3, b, e, c, f, s, a4, B, k, T, U, V, W, t, X, a5 int32
	var a6, Y, Z, l, C, a7, aa, a8, ab, ac, a9, ad, u, ba, D, E int32
	var v, ae, af, bb, w, F, x, bc, ag, n, ah, ai, bd, aj, ak, be int32
	var al, G, bf, bg, am, H, an, ao, o, ap, bh, bi, I, J, K, bj int32
	var aq, bk, i, bl, ar, as, at, bm, bn, bo, y, L, bp, bq, au, av int32
	var aw, ax, ay, az, z, br, N, O, bs, aA, aB, bt, A, aC, bu, aD int32
	var aE, bv, aF, d, bw, P, aG, bx, p, aH, by, aI, bz, aJ, aK, aL int32
	var bA, aM, aN, bB, aO, aP, bC, bD, bE, aQ, bF, bG, Q, bH, bI, bJ int32
	var R, bK, bL, aR, bM, bN, bO, bP, bQ int32
	var aS, g, aT, bR, bS, bT, bU, aU, aV, bV, bW, aW, bX, bY, bZ, b0 int64
	var S, b1, b2, b3, b4, q, aX, b5, aY, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch int64
	var aZ, h, ci, r, j, a0, a1, cj, a2 float64
	a3 = m.G0
	b = a3 - 288
	m.G0 = b
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(aS) != 7 {
		goto d
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aZ)
	if e == 0 {
		goto d
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + e
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if s != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = a4 * 20
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = B + k
	if base.I32_wrap_i64(g) != 5 {
		goto m
	}
	if B < 1 {
		goto e
	}
	U = base.I32_trunc_sat_f64_u(h)
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto n
	}
	W = V
o:
	t = k
p:
	X = c + t
	a5 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if a5 != W {
		goto q
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+18))))
	if a6&255 == 5 {
		i = t
		goto c
	}
q:
	Y = t + 20
	if Y < T {
		t = Y
		goto p
	}
e:
	d = 0
a:
	if d == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, _consts[72]))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if P != 0 {
		goto r
	}
	aG = f + 12
s:
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = d + -1
	if P != 0 {
		goto t
	}
	aH = 20
u:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+bx+p*aH+16))))
	if by&9 != 8 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn503(m, b+272, b)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if bz != 0 {
		goto v
	}
	aJ = c + aI + p*20
	*(*uint8)(unsafe.Add(a, uint32(aJ)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = a0
w:
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	bA = 0
	aM = *(*int32)(unsafe.Add(a, _consts[25]))
	if aM == bA {
		goto b
	}
	aN = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aM) {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, _consts[26]))
	aO = int32(uint32(e) >> 5)
	aP = bB + aO&134217472 + aO&224
	b1 = *(*int64)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(aN))%64))&(b2^-1) == 0 {
		goto y
	}
x:
	bC = *(*int32)(unsafe.Add(a, _consts[27]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(e)>>9)))) = uint8(bD)
y:
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aN))))
	if aQ == 7 {
		goto b
	}
	if aQ == 246 {
		goto b
	}
	bF = 7
	bG = *(*int32)(unsafe.Add(a, _consts[89]))
	Q = int32(uint32(e) >> 13)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+Q))))
	switch bH + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
f:
	m.G0 = b + 288
	return
d:
	a1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 58 {
		aY = q
		a2 = a1
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	Fn1847(m, b+272, b+112)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aY = b5
	a2 = cj
B:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aY
	*(*float64)(unsafe.Add(a, uint32(l4))) = a2
	if l5 == 0 {
		goto C
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	Fn810(m, l0, b+96, b+80, b+64, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto D
	}
	goto f
l:
	if base.I32_wrap_i64(g) != 5 {
		goto E
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if at != 0 {
		goto F
	}
	d = 0
	goto a
c:
	if i != 0 {
		goto G
	}
	d = 0
	goto a
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Z&8 != 0 {
		goto H
	}
	if B < 1 {
		goto e
	}
	l = k
I:
	C = c + l
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 != l3 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if aa == base.I32_trunc_sat_f64_u(h) {
		i = l
		goto c
	}
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(C+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	bR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	a8 = Fn1850(m, b+144, b+128)
	a = m.M
	if a8 != 0 {
		i = l
		goto c
	}
J:
	ab = l + 20
	if ab < T {
		l = ab
		goto I
	}
	goto e
n:
	W = U
	goto o
H:
	if Z&32 == 0 {
		goto K
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	ac = b + 272
	a9 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*float64)(unsafe.Add(a, uint32(b+192)))
	u = ad + base.I32_trunc_sat_f64_u(ci)
	ba = *(*int32)(unsafe.Add(a, uint32(u)+12))
	D = ad + ba
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+19)))
	v = E & 31
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = int32(1) << (uint(E) % 32)
	if af < 16 {
		w = a9
		goto g
	}
	if 15 < uint32(v) {
		goto L
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(v) % 32))
M:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	w = base.I32_trunc_sat_f64_s(r)
g:
	F = int32(int64(D) + int64(int32(20)<<(uint(E)%32)))
	if w == 0 {
		goto N
	}
	base.MemoryFill(m, F, int32(0), w)
N:
	if ae < 1 {
		goto O
	}
	x = 0
P:
	bc = *(*int32)(unsafe.Add(a, uint32(D+x*20)))
	ag = bc
Q:
	n = ag & int32(int64(int32(2)<<(uint(v)%32))+int64(int32(-1)))
	if af < 32769 {
		goto R
	}
	ah = 2
	ai = F + int32(uint32(n)>>(uint(ah)%32))*20 + n<<(uint(ah)%32)&12
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bd != 0 {
		goto i
	}
	aj = x + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	G = aj
S:
	if G != ae {
		x = G
		goto P
	}
O:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = aU
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = aU
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	bg = bf & 223
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(bg)
K:
	am = c + k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	an = int32(int64(am) + int64(int32(20)<<(uint(H)%32)))
	ao = l3
T:
	o = ao & int32(int64(int32(2)<<(uint(H)%32))+int64(int32(-1)))
	if int32(1)<<(uint(H)%32) < 32769 {
		goto U
	}
	ap = 2
	bh = *(*int32)(unsafe.Add(a, uint32(an+int32(uint32(o)>>(uint(ap)%32))*20+o<<(uint(ap)%32)&12)))
	I = bh
V:
	if I == 0 {
		goto e
	}
	J = k + -20 + I*20
	K = c + J
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if bj != l3 {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aq == base.I32_trunc_sat_f64_u(h) {
		i = J
		goto c
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	bV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bk = Fn1850(m, b+176, b+160)
	a = m.M
	if bk != 0 {
		i = J
		goto c
	}
W:
	ao = o + 1
	goto T
h:
	bb = Fn1747(m, r)
	a = m.M
	w = bb
	goto g
L:
	r = base.F64_convert_i32_s(int32(10) << (uint(v) % 32))
	goto M
X:
	al = x + 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(al)
	G = al
	goto S
i:
	ag = n + 1
	goto Q
R:
	ak = F + n>>3*20 + n<<1&14
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if be == 0 {
		goto X
	}
	goto i
U:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(an+o>>3*20+o<<1&14))))
	I = bi
	goto V
G:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-bl), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(j)
		goto a
	}
Y:
	if base.F64_lt(j, float64(0)) != 0 {
		goto Z
	}
	ar = 2147483647
aa:
	if base.F64_ne(j, j) != 0 {
		goto ab
	}
	as = ar
ac:
	d = as
	goto a
Z:
	ar = -2147483648
	goto aa
ab:
	as = 0
	goto ac
ad:
	d = L + 1
	goto a
E:
	if s != 1 {
		goto ae
	}
	d = 0
	goto a
F:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[72]))
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn+s*24)+8))
	y = bo + c + 17
	L = bm
af:
	bp = *(*int32)(unsafe.Add(a, uint32(y+-5)))
	if bp != base.I32_trunc_sat_f64_u(h) {
		goto ag
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq&255 == 5 {
		goto ad
	}
ag:
	au = L + 1
	if at != au {
		y = y + 12
		L = au
		goto af
	}
	d = 0
	goto a
ae:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[72]))
	ax = s * 24
	ay = aw + ax
	az = c + ay
	z = int32(*(*uint16)(unsafe.Add(a, uint32(az)+6)))
	if 11 < uint32(z) {
		goto ah
	}
	if z == 0 {
		d = av
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(az)+8))
	N = 0
	O = c + br + 8
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if bs == l3 {
		goto aj
	}
	aA = N + 1
	if z != aA {
		N = aA
		O = O + 12
		goto ai
	}
	d = 0
	goto a
j:
	bu = *(*int32)(unsafe.Add(a, uint32(c+aC+ax)+8))
	aD = c + bu + A*12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != base.I32_trunc_sat_f64_u(h) {
		goto ak
	}
	d = A
	goto a
aj:
	A = N + 1
	aC = aw
	goto j
ah:
	aB = Fn942(m, ay, z, l3)
	a = m.M
	if aB == 0 {
		d = av
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[72]))
	A = aB
	aC = bt
	goto j
ak:
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bv = Fn1850(m, b+224, b+208)
	a = m.M
	if bv != 0 {
		goto al
	}
	aF = 0
am:
	d = aF
	goto a
al:
	aF = A
	goto am
r:
	aG = c + bw + P*24 + 8
	goto s
t:
	aH = 12
	goto u
v:
	aK = c + aI
	aL = p << 3
	*(*float64)(unsafe.Add(a, uint32(aK+aL+p&-8+8))) = a0
	*(*uint8)(unsafe.Add(a, uint32(aK+p+aL&-64))) = uint8(S)
	goto w
k:
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(e)>>4)))) = uint8(bF)
	goto b
A:
	if e&8191 != 0 {
		goto b
	}
	goto k
z:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[90]))
	R = bJ + Q*12
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if bK&8 == bI {
		aR = Q
		goto an
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aR = bL
an:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bN = base.I32_rem_u_s(e-aR<<13, bM)
	if bN == 0 {
		goto k
	}
	goto b
C:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	Fn725(m, l0, b+48, b+32, b+16, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		goto f
	}
D:
	return
}
func Fn1057(m *base.Module, l0 int32) int32 {
	a := m.M
	var bQ, fl, b, d, aA, bR, W, bS, aB, fm, aC, A, fn, bT, bU, aD int32
	var aE, fo, aF, bV, aG, bW, aH, bX, aI, bY, X, aJ, aK, bZ, aL, b0 int32
	var aM, b1, aN, aO, b2, b3, e, b4, fp, c, b5, b6, b7, b8, fq, aP int32
	var aQ, b9, aR, ca, cb, cc, aS, aT, cd, ce, cf, cg, fr, fs, ch, aU int32
	var ft, ci, f, fu, cj, Y, aV, o, fv, fw, fx, fy, fz, fA, fB, B int32
	var ck, aW, fC, fD, cl, cm, fE, fF, fG, cn, co, cp, cq, cr, cs, fH int32
	var fI, aX, ct, cu, C, fJ, D, fK, aY, aZ, fL, cv, cw, cx, cy, cz int32
	var Z, cA, a0, aa, E, fM, fN, cB, fO, fP, fQ, cC, cD, cE, cF, fR int32
	var fS, cG, F, p, cH, fT, fU, fV, cI, cJ, cK, cL, fW, fX, cM, a1 int32
	var ab, fY, a2, fZ, a3, ac, a4, cN, cO, cP, f0, f1, cQ, a5, f2, cR int32
	var g, f3, cS, ad, a6, q, f4, f5, f6, f7, f8, f9, ga, G, cT, a7 int32
	var gb, gc, cU, cV, gd, ge, gf, cW, cX, cY, cZ, c0, gg, gh, c1, c2 int32
	var a8, a9, c3, c4, gi, gj, c5, ba, gk, c6, h, gl, c7, ae, bb, r int32
	var gm, gn, gp, gq, gr, gs, gt, H, c8, bc, gu, gv, c9, da, gw, gx int32
	var gy, db, dc, dd, de, gz, gA, df, I, bd, af, be, dg, dh, di, gB int32
	var gC, dj, bf, gD, dk, i, gE, dl, ag, bg, s, gF, gG, gH, gI, gJ int32
	var gK, gL, J, dm, bh, gM, gN, dn, do, gO, gP, gQ, dp, dq, dr, ds int32
	var dt, gR, gS, du, dv, bi, bj, dw, dx, gT, gU, dy, bk, gV, dz, j int32
	var gW, dA, ah, bl, t, gX, gY, gZ, g0, g1, g2, g3, K, dB, bm, g4 int32
	var g5, dC, dD, g6, g7, g8, dE, dF, dG, dH, g9, ha, dI, k, dJ, dK int32
	var bn, bo, dL, dM, dN, dO, dP, dQ, dR, bp, ai, aj, hb, bq, hc, hd int32
	var dS, br, he, dT, l, hf, dU, ak, bs, u, hg, hh, hi, hj, hk, hl int32
	var hm, L, dV, bt, hn, ho, dW, dX, hp, hq, hr, dY, dZ, d0, d1, hs int32
	var ht, d2, al, d3, d4, v, d5, d6, bu, bv, d7, d8, d9, ea, eb, ec int32
	var ed, bw, am, an, hu, bx, hv, hw, ee, by, hx, ef, n, hy, eg, ao int32
	var bz, w, hz, hA, hB, hC, hD, hE, hF, N, eh, bA, hG, hH, ei, ej int32
	var hI, hJ, hK, ek, el, em, en, hL, hM, eo, ap, ep, eq, aq, ar, er int32
	var es, et, bB, hN, bC, bD, eu, x, bE, ev, hO, ew, O, ex, ey, ez int32
	var eA, eB, eC, eD, hP, eE, eF, bF, eG, eH, eI, eJ, eK, bG, hQ, as int32
	var at, eL, au, y, eM, bH, bI, eN, eO, eP, hR, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, av, eY, bJ, eZ int32
	var P, e0, hS, hT, hU, hV, hW, hX, bK, Q, e1, e2, bL, R, e3, e4 float64
	var e5, bM, S, e6, e7, bN, T, e8, e9, aw, bO, U, fa, fb, ax, z float64
	var bP, V, fc, fd, ay, az, hY, hZ float64
	var fe, ff, fg, fh, fi, fj, fk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fr, fE, fF, fH, fK, fL, fP, fR, fT, fW, f0, gd, ge, gg, gi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, gx, gz, gB, gO, gP, gR, gT, g6, g7, g9, hc, hp, hq, hs, hv
	_, _, _, _, _ = hI, hJ, hL, hN, hQ
	bQ = 0
	fl = m.G0
	b = fl - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[59])) = bQ
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 < 1 {
		aF = bQ
		goto k
	}
	aA = d + 19404
	if l0 == 1 {
		bU = 0
		goto E
	}
	bR = 0
	W = bR
	bS = bR
l:
	aB = W + 1
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aA+W))))
	if fm < 0 {
		W = aB
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = aB
	aC = aB
F:
	A = aC + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(aA+aC))))
	if fn < 0 {
		aC = A
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = A
	bT = bS + 2
	if bT != l0&2147483646 {
		W = A
		bS = bT
		goto l
	}
	if l0&1 == 0 {
		aF = A
		goto k
	}
	bU = A
E:
	aD = bU
G:
	aE = aD + 1
	fo = int32(*(*int8)(unsafe.Add(a, uint32(aA+aD))))
	if fo < 0 {
		aD = aE
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = aE
	aF = aE
k:
	bV = 0
	aG = bV
	bW = bV
	aH = aF + d + 19404
H:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	aI = int32(int64(bX&127<<(uint(aG)%32)) | int64(bW))
	if bX < 0 {
		aG = aG + 7
		bW = aI
		aH = aH + 1
		goto H
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = aI
	X = d + 19516
	aJ = aI
	aK = bY
	bZ = bY
I:
	aL = aJ + 1
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(X+aJ))))
	aM = int32(int64(b0&127<<(uint(aK)%32)) | int64(bZ))
	if b0 < 0 {
		aJ = aL
		aK = aK + 7
		bZ = aM
		goto I
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = aL
	aN = aL
	aO = b1
	b2 = b1
J:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(X+aN))))
	e = int32(int64(b3&127<<(uint(aO)%32)) | int64(b2))
	b4 = aN + 1
	if b3 < 0 {
		aN = b4
		aO = aO + 7
		b2 = e
		goto J
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = b4
	c = *(*int32)(unsafe.Add(a, _consts[81]))
	if e < 1 {
		C = c
		goto K
	}
	b5 = 0
	b6 = b5
	b7 = b5
L:
	b8 = 0
	fq = *(*int32)(unsafe.Add(a, _consts[59]))
	aP = fq
	aQ = b8
	b9 = b8
M:
	aR = aP + 1
	ca = int32(*(*int8)(unsafe.Add(a, uint32(X+aP))))
	cb = int32(int64(ca&127<<(uint(aQ)%32)) | int64(b9))
	if ca < 0 {
		aP = aR
		aQ = aQ + 7
		b9 = cb
		goto M
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = aR
	aS = aR
	aT = cc
	cd = cc
N:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(X+aS))))
	cf = int32(int64(ce&127<<(uint(aT)%32)) | int64(cd))
	cg = aS + 1
	if ce < 0 {
		aS = cg
		aT = aT + 7
		cd = cf
		goto N
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = cg
	fs = *(*int32)(unsafe.Add(a, _consts[81]))
	ch = (fs + 1) << 3
	aU = *(*int32)(unsafe.Add(a, _consts[91]))
	if ch <= aU {
		goto O
	}
	if aU != 0 {
		goto P
	}
	P = float64(4096)
Q:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ci = base.I32_trunc_sat_f64_s(P)
R:
	f = ci
S:
	if f < ch {
		f = f << 1
		goto S
	}
	if uint32(f) < 8193 {
		goto T
	}
	fu = Fn1760(m, f, 0)
	a = m.M
	B = fu
a:
	ck = 2147483647
	if uint32(B) < uint32(ck) {
		goto U
	}
	aW = ck
V:
	e0 = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(e0, float64(0)) != 0 {
		goto n
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[81]))
	cl = fD << 3
	if cl == fC {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cm+aW, cm+base.I32_trunc_sat_f64_u(e0), cl)
n:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	fE = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, _consts[91])) = f
O:
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[81]))
	hS = *(*float64)(unsafe.Add(a, _consts[83]))
	cn = fG<<3 + base.I32_trunc_sat_f64_u(hS)
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto W
	}
	cp = co
X:
	cq = d + cp
	cr = cb + b7
	cs = cf + cr
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[81]))
	aX = 1
	ct = fI + aX
	*(*int32)(unsafe.Add(a, _consts[81])) = ct
	cu = b6 + aX
	if cu != e {
		b6 = cu
		b7 = cs + aX
		goto L
	}
	C = ct
K:
	if aM == 0 {
		eZ = e
		goto Y
	}
	fJ = m.G0
	D = fJ - 16
	m.G0 = D
	hT = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_ne(hT, float64(0)) != 0 {
		goto Z
	}
	Fn867(m, D)
	a = m.M
Z:
	fK = 0
	aY = *(*int32)(unsafe.Add(a, _consts[81]))
	aZ = *(*int32)(unsafe.Add(a, _consts[82]))
	if aZ < 1 {
		a1 = aY
		goto o
	}
	fL = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	hU = *(*float64)(unsafe.Add(a, _consts[80]))
	cw = base.I32_trunc_sat_f64_u(hU)
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto aa
	}
	cy = cx
ab:
	cz = cv + cy
	Z = aY
	cA = aZ
	a0 = cz + aZ<<2
	aa = cz
	E = -1
ac:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if int32(uint32(aM)>>(uint(fM)%32))&1 == 0 {
		goto ad
	}
	if E == -1 {
		goto ae
	}
	F = Z
	p = E
b:
	cH = cA + -1
	if cH != 0 {
		Z = F
		cA = cH
		a0 = a0 + 1
		aa = aa + 4
		E = p
		goto ac
	}
	if p == -1 {
		a1 = F
		goto o
	}
	Fn861(m, D, 1)
	a = m.M
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = *(*int32)(unsafe.Add(a, _consts[81]))
	hW = *(*float64)(unsafe.Add(a, _consts[83]))
	cI = fV<<3 + base.I32_trunc_sat_f64_u(hW)
	cJ = 2147483647
	if uint32(cI) < uint32(cJ) {
		goto af
	}
	cK = cJ
ag:
	cL = fU + cK
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(cL))) = p
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[81]))
	cM = fX + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = cM
	a1 = cM
o:
	m.G0 = D + 16
	ab = a1 - aY
	fY = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[81]))
	if e < 1 {
		c4 = fY
		goto ah
	}
	fZ = 0
	hX = *(*float64)(unsafe.Add(a, _consts[83]))
	a3 = fZ
	ac = d + c<<3
	a4 = c + 1
	cN = a2
	bK = hX
ai:
	cO = base.I32_trunc_sat_f64_u(bK)
	cP = *(*int32)(unsafe.Add(a, uint32(ac+cO)))
	if cP <= a3 {
		c2 = cO
		a8 = cN
		bL = bK
		goto aj
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[81]))
	cQ = (f1 + 1) << 3
	a5 = *(*int32)(unsafe.Add(a, _consts[91]))
	if cQ <= a5 {
		goto ak
	}
	if a5 != 0 {
		goto al
	}
	Q = float64(4096)
am:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto p
	}
	cR = base.I32_trunc_sat_f64_s(Q)
an:
	g = cR
ao:
	if g < cQ {
		g = g << 1
		goto ao
	}
	if uint32(g) < 8193 {
		goto ap
	}
	f3 = Fn1760(m, g, 0)
	a = m.M
	G = f3
c:
	cT = 2147483647
	if uint32(G) < uint32(cT) {
		goto aq
	}
	a7 = cT
ar:
	e1 = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(e1, float64(0)) != 0 {
		goto q
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[81]))
	cU = gc << 3
	if cU == gb {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cV+a7, cV+base.I32_trunc_sat_f64_u(e1), cU)
q:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	gd = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(a7)
	*(*int32)(unsafe.Add(a, _consts[91])) = g
ak:
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[81]))
	e2 = *(*float64)(unsafe.Add(a, _consts[83]))
	cW = base.I32_trunc_sat_f64_u(e2)
	cX = gf<<3 + cW
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto as
	}
	cZ = cY
at:
	c0 = d + cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = a3
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[81]))
	c1 = gh + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = c1
	c2 = cW
	a8 = c1
	bL = e2
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(ac+c2+4)))
	c3 = a9 + 1
	if 1114110 < a9 {
		goto au
	}
	if a4 < c+e {
		a3 = c3
		ac = ac + 8
		a4 = a4 + 1
		cN = a8
		bK = bL
		goto ai
	}
au:
	if 1114110 < a9 {
		I = a8
		e5 = bL
		goto av
	}
	c4 = c3
ah:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[81]))
	c5 = (gj + 1) << 3
	ba = *(*int32)(unsafe.Add(a, _consts[91]))
	if c5 <= ba {
		goto aw
	}
	if ba != 0 {
		goto ax
	}
	R = float64(4096)
ay:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto r
	}
	c6 = base.I32_trunc_sat_f64_s(R)
az:
	h = c6
aA:
	if h < c5 {
		h = h << 1
		goto aA
	}
	if uint32(h) < 8193 {
		goto aB
	}
	gl = Fn1760(m, h, 0)
	a = m.M
	H = gl
d:
	c8 = 2147483647
	if uint32(H) < uint32(c8) {
		goto aC
	}
	bc = c8
aD:
	e3 = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(e3, float64(0)) != 0 {
		goto s
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[81]))
	c9 = gv << 3
	if c9 == gu {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, da+bc, da+base.I32_trunc_sat_f64_u(e3), c9)
s:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	gw = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(bc)
	*(*int32)(unsafe.Add(a, _consts[91])) = h
aw:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[81]))
	e4 = *(*float64)(unsafe.Add(a, _consts[83]))
	db = gy<<3 + base.I32_trunc_sat_f64_u(e4)
	dc = 2147483647
	if uint32(db) < uint32(dc) {
		goto aE
	}
	dd = dc
aF:
	de = d + dd
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(de))) = c4
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[81]))
	df = gA + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = df
	I = df
	e5 = e4
av:
	if ab < 1 {
		dx = 0
		goto aG
	}
	bd = 0
	af = d + C<<3
	be = C + 1
	bM = e5
	dg = I
aH:
	dh = base.I32_trunc_sat_f64_u(bM)
	di = *(*int32)(unsafe.Add(a, uint32(af+dh)))
	if di <= bd {
		dv = dh
		bN = bM
		bi = dg
		goto aI
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[81]))
	dj = (gC + 1) << 3
	bf = *(*int32)(unsafe.Add(a, _consts[91]))
	if dj <= bf {
		goto aJ
	}
	if bf != 0 {
		goto aK
	}
	S = float64(4096)
aL:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	dk = base.I32_trunc_sat_f64_s(S)
aM:
	i = dk
aN:
	if i < dj {
		i = i << 1
		goto aN
	}
	if uint32(i) < 8193 {
		goto aO
	}
	gE = Fn1760(m, i, 0)
	a = m.M
	J = gE
e:
	dm = 2147483647
	if uint32(J) < uint32(dm) {
		goto aP
	}
	bh = dm
aQ:
	e6 = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(e6, float64(0)) != 0 {
		goto u
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[81]))
	dn = gN << 3
	if dn == gM {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, do+bh, do+base.I32_trunc_sat_f64_u(e6), dn)
u:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	gO = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(bh)
	*(*int32)(unsafe.Add(a, _consts[91])) = i
aJ:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[81]))
	e7 = *(*float64)(unsafe.Add(a, _consts[83]))
	dp = base.I32_trunc_sat_f64_u(e7)
	dq = gQ<<3 + dp
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto aR
	}
	ds = dr
aS:
	dt = d + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = di + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = bd
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[81]))
	du = gS + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = du
	dv = dp
	bN = e7
	bi = du
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(af+dv+4)))
	dw = bj + 1
	if 1114110 < bj {
		goto aT
	}
	if be < ab+C {
		bd = dw
		af = af + 8
		be = be + 1
		bM = bN
		dg = bi
		goto aH
	}
aT:
	if 1114110 < bj {
		aw = bN
		k = bi
		goto aU
	}
	dx = dw
aG:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[81]))
	dy = (gU + 1) << 3
	bk = *(*int32)(unsafe.Add(a, _consts[91]))
	if dy <= bk {
		goto aV
	}
	if bk != 0 {
		goto aW
	}
	T = float64(4096)
aX:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto v
	}
	dz = base.I32_trunc_sat_f64_s(T)
aY:
	j = dz
aZ:
	if j < dy {
		j = j << 1
		goto aZ
	}
	if uint32(j) < 8193 {
		goto a0
	}
	gW = Fn1760(m, j, 0)
	a = m.M
	K = gW
f:
	dB = 2147483647
	if uint32(K) < uint32(dB) {
		goto a1
	}
	bm = dB
a2:
	e8 = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto w
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[81]))
	dC = g5 << 3
	if dC == g4 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dD+bm, dD+base.I32_trunc_sat_f64_u(e8), dC)
w:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	g6 = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(bm)
	*(*int32)(unsafe.Add(a, _consts[91])) = j
aV:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[81]))
	e9 = *(*float64)(unsafe.Add(a, _consts[83]))
	dE = g8<<3 + base.I32_trunc_sat_f64_u(e9)
	dF = 2147483647
	if uint32(dE) < uint32(dF) {
		goto a3
	}
	dG = dF
a4:
	dH = d + dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(dH))) = dx
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[81]))
	dI = ha + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = dI
	aw = e9
	k = dI
aU:
	if 1 <= ab {
		goto a5
	}
	z = aw
	v = k
g:
	if e < 1 {
		az = z
		aq = v
		goto h
	}
	d5 = k - I
	if d5 < 1 {
		az = z
		aq = v
		goto h
	}
	d6 = 0
	bu = d6
	bv = d6
	bP = z
	d7 = v
a6:
	d8 = d + base.I32_trunc_sat_f64_u(bP)
	d9 = 3
	ea = d8 + (bu+c)<<(uint(d9)%32)
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = d8 + (bv+I)<<(uint(d9)%32)
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ed < eb {
		goto a7
	}
	bw = ed
a8:
	am = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	hu = base.B2i32(am < an)
	if am < an {
		goto a9
	}
	bx = an
ba:
	if bx < bw {
		ay = bP
		ap = d7
		goto bb
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[81]))
	ee = (hw + 1) << 3
	by = *(*int32)(unsafe.Add(a, _consts[91]))
	if ee <= by {
		goto bc
	}
	if by != 0 {
		goto bd
	}
	V = float64(4096)
be:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto x
	}
	ef = base.I32_trunc_sat_f64_s(V)
bf:
	n = ef
bg:
	if n < ee {
		n = n << 1
		goto bg
	}
	if uint32(n) < 8193 {
		goto bh
	}
	hy = Fn1760(m, n, 0)
	a = m.M
	N = hy
i:
	eh = 2147483647
	if uint32(N) < uint32(eh) {
		goto bi
	}
	bA = eh
bj:
	fc = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto y
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[81]))
	ei = hH << 3
	if ei == hG {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ej+bA, ej+base.I32_trunc_sat_f64_u(fc), ei)
y:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	hI = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(bA)
	*(*int32)(unsafe.Add(a, _consts[91])) = n
bc:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[81]))
	fd = *(*float64)(unsafe.Add(a, _consts[83]))
	ek = hK<<3 + base.I32_trunc_sat_f64_u(fd)
	el = 2147483647
	if uint32(ek) < uint32(el) {
		goto bk
	}
	em = el
bl:
	en = d + em
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(en))) = bw
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[81]))
	eo = hM + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = eo
	ay = fd
	ap = eo
bb:
	ep = bu + hu
	if e <= ep {
		az = ay
		aq = ap
		goto h
	}
	eq = bv + base.B2i32(an <= am)
	if eq < d5 {
		bu = ep
		bv = eq
		bP = ay
		d7 = ap
		goto a6
	}
	az = ay
	aq = ap
h:
	ar = aq - k
	er = ar << 3
	if er == 0 {
		goto bm
	}
	es = d + base.I32_trunc_sat_f64_u(az)
	et = 3
	base.MemoryCopy(m, es+c<<(uint(et)%32), es+k<<(uint(et)%32), er)
bm:
	bB = ar + c
	*(*int32)(unsafe.Add(a, _consts[81])) = bB
	if ar < 2 {
		goto bn
	}
	hN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	hY = *(*float64)(unsafe.Add(a, _consts[83]))
	bD = base.I32_trunc_sat_f64_u(hY)
	eu = bC + bD
	x = c + 1
bo:
	bE = x << 3
	ev = eu + bE
	hO = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if x <= c {
		bF = bE
		goto z
	}
	O = bE
	ex = x + -1
bp:
	ey = eu + O
	ez = *(*int32)(unsafe.Add(a, uint32(ey+-8)))
	if ez <= ew {
		bF = O
		goto z
	}
	eA = bD + O
	eB = 2147483647
	if uint32(eA) < uint32(eB) {
		goto bq
	}
	eC = eB
br:
	eD = bC + eC
	hP = *(*int32)(unsafe.Add(a, uint32(ey+-4)))
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(eD))) = ez
	eE = O + -8
	eF = ex + -1
	if c <= eF {
		O = eE
		ex = eF
		goto bp
	}
	bF = eE
z:
	eG = bF + bD
	eH = 2147483647
	if uint32(eG) < uint32(eH) {
		goto bs
	}
	eI = eH
bt:
	eJ = bC + eI
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = hO
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ew
	eK = x + 1
	if eK < x {
		goto bu
	}
	bG = eK
bv:
	if bG < bB {
		x = bG
		goto bo
	}
bn:
	if ar < 1 {
		bJ = c
		goto bw
	}
	hQ = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = *(*float64)(unsafe.Add(a, _consts[83]))
	at = base.I32_trunc_sat_f64_u(hZ)
	eL = as + at
	au = as + (at + c<<3)
	y = c
	eM = c
bx:
	bH = y << 3
	bI = *(*int32)(unsafe.Add(a, uint32(au+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if y <= c {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eL+bH+-4)))
	if eO+1 < eN {
		goto A
	}
	if bI <= eO {
		av = y
		goto B
	}
	eP = bH + -8
	hR = *(*int32)(unsafe.Add(a, uint32(eL+eP)))
	eQ = eP + at
	eR = 2147483647
	if uint32(eQ) < uint32(eR) {
		goto by
	}
	eS = eR
bz:
	eT = as + eS
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(eT))) = hR
	av = y
B:
	eY = eM + 1
	if eY < bB {
		au = au + 8
		y = av
		eM = eY
		goto bx
	}
	bJ = av
bw:
	*(*int32)(unsafe.Add(a, _consts[81])) = bJ
	eZ = bJ - c
Y:
	m.G0 = b + 16
	return eZ
m:
	ft = Fn1747(m, P)
	a = m.M
	ci = ft
	goto R
P:
	P = base.F64_convert_i32_s(aU)
	goto Q
T:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[46]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[2]))))
	aV = cj * 12
	o = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(fv) <= uint32(o) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = o + Y
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[5]))
	fy = 254
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(o)>>4)))) = uint8(fy)
	if Y == fw {
		B = o
		goto a
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fA+o, fz, Y)
	B = o
	goto a
bA:
	fB = Fn1760(m, Y, 0)
	a = m.M
	B = fB
	goto a
U:
	aW = B
	goto V
W:
	cp = cn
	goto X
aa:
	cy = cw
	goto ab
ad:
	cB = -1
	if E == cB {
		F = Z
		p = cB
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn861(m, D, 1)
	a = m.M
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[81]))
	hV = *(*float64)(unsafe.Add(a, _consts[83]))
	cC = fQ<<3 + base.I32_trunc_sat_f64_u(hV)
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bB
	}
	cE = cD
bC:
	cF = cv + cE
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = E
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[81]))
	cG = fS + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = cG
	F = cG
	p = -1
	goto b
ae:
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = Z
	p = fN
	goto b
bB:
	cE = cC
	goto bC
af:
	cK = cI
	goto ag
p:
	f2 = Fn1747(m, Q)
	a = m.M
	cR = f2
	goto an
al:
	Q = base.F64_convert_i32_s(a5)
	goto am
ap:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[46]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[2]))))
	a6 = cS * 12
	q = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if uint32(f4) <= uint32(q) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3]))) = q + ad
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[5]))
	f7 = 254
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(q)>>4)))) = uint8(f7)
	if ad == f5 {
		G = q
		goto c
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, f9+q, f8, ad)
	G = q
	goto c
bD:
	ga = Fn1760(m, ad, 0)
	a = m.M
	G = ga
	goto c
aq:
	a7 = G
	goto ar
as:
	cZ = cX
	goto at
r:
	gk = Fn1747(m, R)
	a = m.M
	c6 = gk
	goto az
ax:
	R = base.F64_convert_i32_s(ba)
	goto ay
aB:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[46]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[2]))))
	bb = c7 * 12
	r = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	gm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if uint32(gm) <= uint32(r) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3]))) = r + ae
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[5]))
	gq = 254
	*(*uint8)(unsafe.Add(a, uint32(gp+int32(uint32(r)>>4)))) = uint8(gq)
	if ae == gn {
		H = r
		goto d
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gs+r, gr, ae)
	H = r
	goto d
bE:
	gt = Fn1760(m, ae, 0)
	a = m.M
	H = gt
	goto d
aC:
	bc = H
	goto aD
aE:
	dd = db
	goto aF
t:
	gD = Fn1747(m, S)
	a = m.M
	dk = gD
	goto aM
aK:
	S = base.F64_convert_i32_s(bf)
	goto aL
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[46]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[2]))))
	bg = dl * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	gF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if uint32(gF) <= uint32(s) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))) = s + ag
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[5]))
	gI = 254
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(s)>>4)))) = uint8(gI)
	if ag == gG {
		J = s
		goto e
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gK+s, gJ, ag)
	J = s
	goto e
bF:
	gL = Fn1760(m, ag, 0)
	a = m.M
	J = gL
	goto e
aP:
	bh = J
	goto aQ
aR:
	ds = dq
	goto aS
v:
	gV = Fn1747(m, T)
	a = m.M
	dz = gV
	goto aY
aW:
	T = base.F64_convert_i32_s(bk)
	goto aX
a0:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[46]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[2]))))
	bl = dA * 12
	t = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if uint32(gX) <= uint32(t) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3]))) = t + ah
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[5]))
	g0 = 254
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(t)>>4)))) = uint8(g0)
	if ah == gY {
		K = t
		goto f
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g2+t, g1, ah)
	K = t
	goto f
bG:
	g3 = Fn1760(m, ah, 0)
	a = m.M
	K = g3
	goto f
a1:
	bm = K
	goto a2
a3:
	dG = dE
	goto a4
a5:
	dJ = I - a2
	if !(1 <= dJ) {
		z = aw
		v = k
		goto g
	}
	dK = 0
	bn = dK
	bo = dK
	bO = aw
	dL = k
bH:
	dM = d + base.I32_trunc_sat_f64_u(bO)
	dN = 3
	dO = dM + (bn+C)<<(uint(dN)%32)
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = dM + (bo+a2)<<(uint(dN)%32)
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR < dP {
		goto bI
	}
	bp = dR
bJ:
	ai = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	hb = base.B2i32(ai < aj)
	if ai < aj {
		goto bK
	}
	bq = aj
bL:
	if bq < bp {
		ax = bO
		al = dL
		goto bM
	}
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[81]))
	dS = (hd + 1) << 3
	br = *(*int32)(unsafe.Add(a, _consts[91]))
	if dS <= br {
		goto bN
	}
	if br != 0 {
		goto bO
	}
	U = float64(4096)
bP:
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto C
	}
	dT = base.I32_trunc_sat_f64_s(U)
bQ:
	l = dT
bR:
	if l < dS {
		l = l << 1
		goto bR
	}
	if uint32(l) < 8193 {
		goto bS
	}
	hf = Fn1760(m, l, 0)
	a = m.M
	L = hf
j:
	dV = 2147483647
	if uint32(L) < uint32(dV) {
		goto bT
	}
	bt = dV
bU:
	fa = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto D
	}
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[81]))
	dW = ho << 3
	if dW == hn {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dX+bt, dX+base.I32_trunc_sat_f64_u(fa), dW)
D:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	hp = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(bt)
	*(*int32)(unsafe.Add(a, _consts[91])) = l
bN:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(b))) = fj
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[81]))
	fb = *(*float64)(unsafe.Add(a, _consts[83]))
	dY = hr<<3 + base.I32_trunc_sat_f64_u(fb)
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto bV
	}
	d0 = dZ
bW:
	d1 = d + d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d1))) = bp
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[81]))
	d2 = ht + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = d2
	ax = fb
	al = d2
bM:
	d3 = bn + hb
	if ab <= d3 {
		z = ax
		v = al
		goto g
	}
	d4 = bo + base.B2i32(aj <= ai)
	if d4 < dJ {
		bn = d3
		bo = d4
		bO = ax
		dL = al
		goto bH
	}
	z = ax
	v = al
	goto g
bI:
	bp = dP
	goto bJ
bK:
	bq = ai
	goto bL
C:
	he = Fn1747(m, U)
	a = m.M
	dT = he
	goto bQ
bO:
	U = base.F64_convert_i32_s(br)
	goto bP
bS:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[46]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[2]))))
	bs = dU * 12
	u = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	hg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	if uint32(hg) <= uint32(u) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3]))) = u + ak
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[5]))
	hj = 254
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(u)>>4)))) = uint8(hj)
	if ak == hh {
		L = u
		goto j
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hl+u, hk, ak)
	L = u
	goto j
bX:
	hm = Fn1760(m, ak, 0)
	a = m.M
	L = hm
	goto j
bT:
	bt = L
	goto bU
bV:
	d0 = dY
	goto bW
a7:
	bw = eb
	goto a8
a9:
	bx = am
	goto ba
x:
	hx = Fn1747(m, V)
	a = m.M
	ef = hx
	goto bf
bd:
	V = base.F64_convert_i32_s(by)
	goto be
bh:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[46]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<1)+uint32(_consts[2]))))
	bz = eg * 12
	w = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	hz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	if uint32(hz) <= uint32(w) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3]))) = w + ao
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[5]))
	hC = 254
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(w)>>4)))) = uint8(hC)
	if ao == hA {
		N = w
		goto i
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hE+w, hD, ao)
	N = w
	goto i
bY:
	hF = Fn1760(m, ao, 0)
	a = m.M
	N = hF
	goto i
bi:
	bA = N
	goto bj
bk:
	em = ek
	goto bl
bq:
	eC = eA
	goto br
bs:
	eI = eG
	goto bt
bu:
	bG = 2147483647
	goto bv
A:
	eU = bH + at
	eV = 2147483647
	if uint32(eU) < uint32(eV) {
		goto bZ
	}
	eW = eV
b0:
	eX = as + eW
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(eX))) = eN
	av = y + 1
	goto B
by:
	eS = eQ
	goto bz
bZ:
	eW = eU
	goto b0
}
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fk, b, aF, fl, fm, bL, bM, aG, fn, fo, aH, bN, J, aI, aJ, bO int32
	var bP, aK, as, aL, fp, fq, bQ, bR, aM, fr, fs, aN, bS, K, aO, aP int32
	var bT, bU, bV, L, aQ, ft, fu, bW, bX, aR, fv, fw, aS, bY, N, aT int32
	var aU, bZ, b0, b1, aV, fx, fy, b2, b3, aW, fz, fA, aX, b4, O, aY int32
	var aZ, b5, b6, a0, a1, fB, fC, b7, b8, a2, fD, fE, a3, b9, P, a4 int32
	var a5, ca, cb, a6, cc, cd, ce, cf, a7, a8, a9, q, h, B, at, x int32
	var cg, ch, ci, z, cj, fF, Q, ck, cl, cm, cn, ba, fG, R, co, fH int32
	var cp, S, T, U, bb, bc, bd, be, bf, fI, fJ, cq, cr, bg, fK, fL int32
	var bh, cs, V, bi, bj, ct, cu, bk, fM, fN, fO, cv, fP, W, cw, cx int32
	var cy, cz, C, fQ, fR, fS, fT, cA, fU, X, cB, cC, fV, Y, cD, cE int32
	var cF, cG, cH, cI, fW, cJ, Z, cK, cL, cM, cN, cO, D, au, cP, fX int32
	var fY, cQ, aa, cR, cS, bl, cT, cU, cV, av, cW, fZ, ab, cX, cY, cZ int32
	var c0, c1, i, c2, c3, c4, c5, ac, f0, ad, c6, c7, f1, ae, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, E, di, bm, bn, f2, af, dj, dk int32
	var f3, dl, ag, dm, f4, dn, ah, do, f5, dp, ai, dq, dr, ds, dt, du int32
	var F, dv, dw, j, f6, c, dx, dy, dz, dA, aj, dB, f7, ak, dC, dD int32
	var dE, dF int32
	var f8, bo, dG, dH, dI, dJ, f9, bp, dK, dL, dM, dN, ga, bq, dO, dP int64
	var dQ, dR, gb, br, dS, dT, dU, dV, dW, gc, bs, dX, dY, dZ, d0, d1 int64
	var bt, aw, ax, r, l, n, s, d, d2, d3, gd, d4, ge, d5, d6, gf int64
	var gg, d7, d8, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, al int64
	var am, an, ao, bu, bv, bw, bx, by, bz, gu, bA, d9, ea, eb, ec, gv int64
	var ed, t, ee, gw, gx, ay, az, gy, gz, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, gA, ep, eq, gB, bB, er, u, es, gC, gD, aA, aB, gE int64
	var gF, et, aC, eu, ev, gG, ew, gH, ex, ey, gI, gJ, ez, eA, gK, gL int64
	var gM, gN, o, g, eB, gO, gP, G, A, bC, eC, eD, gQ, eE, gR, eF int64
	var gS, gT, eG, eH, eI, y, p, bD, eJ, eK, eL, gU, eM, gV, eN, eO int64
	var eP, gW, gX, eQ, v, eR, gY, gZ, aD, aE, eS, eT, g0, eU, g1, eV int64
	var eW, g2, eX, g3, g4, bE, bF, bG, bH, e, bI, eY, eZ, e0, g5, g6 int64
	var e1, e2, g7, g8, g9, ha, hb, hc, e3, e4, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, w, k, f, bJ, e5, e6, e7, e8, hn, ho, e9, fa int64
	var hp, hq, ap, aq, hr, hs, ht, hu, fb, fc, hv, fd, hw, fe, ff, hx int64
	var hy, fg, fh, hz, hA, hB, hC, H, I int64
	var bK, fi, fj, ar float64
	fk = m.G0
	b = fk - 416
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aF == fl {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF + 1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aK = fm
D:
	as = 0
	switch aK + -46 {
	case 0:
		b1 = as
		goto l
	default:
		a7 = aK
		a8 = as
		a9 = as
		bt = 0
	case 2:
		goto E
	}
m:
	aw = 0
	q = a7
	h = as
	B = a8
	at = a9
	ax = bt
	r = 4611404543450677248
	l = aw
	n = aw
	s = aw
	x = 0
	d = aw
n:
	cg = q + -48
	if uint32(cg) < 10 {
		ci = q
		goto o
	}
	ch = q | 32
	if q == 46 {
		goto F
	}
	if 5 < uint32(ch+-97) {
		goto p
	}
F:
	if q != 46 {
		ci = ch
		goto o
	}
	if B != 0 {
		goto p
	}
	bb = h
	bc = 1
	bd = at
	bu = d
	bv = r
	bw = l
	bx = n
	by = s
	be = x
	bz = d
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if bf == fI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	q = fJ
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
C:
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bo = f8 + base.I64_extend_i32_s(bL-bM)
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dG == 0 {
		goto I
	}
	if dG <= bo {
		aH = bL
		bN = bM
		goto J
	}
I:
	aG = Fn1133(m, l1)
	a = m.M
	if -1 < aG {
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aH = fn
	bN = fo
J:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aH
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bo + base.I64_extend_i32_s(bN-aH)
	bP = -1
L:
	aK = bP
	goto D
K:
	dH = bo + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dI == 0 {
		aJ = aI
		goto q
	}
	dJ = dI - dH
	if base.I64_extend_i32_s(aI-J) <= dJ {
		aJ = aI
		goto q
	}
	aJ = J + base.I32_wrap_i64(dJ)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aJ
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dH + base.I64_extend_i32_s(bO-J)
	if uint32(bO) < uint32(J) {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(J+-1))) = uint8(aG)
M:
	bP = aG
	goto L
r:
	a7 = cd
	a8 = ce
	a9 = cf
	bt = 0
	goto m
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aV == fx {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV + 1
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	a0 = fy
O:
	if a0 == 48 {
		goto P
	}
	cd = a0
	ce = 1
	cf = b1
	goto r
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aL == fp {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bV = fq
R:
	L = bV
s:
	if L == 48 {
		goto S
	}
	if L != 46 {
		goto T
	}
	b1 = 1
	goto l
Q:
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bp = f9 + base.I64_extend_i32_s(bQ-bR)
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dK == 0 {
		goto U
	}
	if dK <= bp {
		aN = bQ
		bS = bR
		goto V
	}
U:
	aM = Fn1133(m, l1)
	a = m.M
	if -1 < aM {
		goto W
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aN = fr
	bS = fs
V:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aN
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bp + base.I64_extend_i32_s(bS-aN)
	bU = -1
X:
	bV = bU
	goto R
W:
	dL = bp + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dM == 0 {
		aP = aO
		goto t
	}
	dN = dM - dL
	if base.I64_extend_i32_s(aO-K) <= dN {
		aP = aO
		goto t
	}
	aP = K + base.I32_wrap_i64(dN)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aP
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dL + base.I64_extend_i32_s(bT-K)
	if uint32(bT) < uint32(K) {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(K+-1))) = uint8(aM)
Y:
	bU = aM
	goto X
T:
	cd = L
	ce = 0
	cf = 1
	goto r
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aQ != ft {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ + 1
		fu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
		L = fu
		goto s
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bq = ga + base.I64_extend_i32_s(bW-bX)
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dO == 0 {
		goto Z
	}
	if dO <= bq {
		aS = bW
		bY = bX
		goto aa
	}
Z:
	aR = Fn1133(m, l1)
	a = m.M
	if -1 < aR {
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aS = fv
	bY = fw
aa:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aS
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bq + base.I64_extend_i32_s(bY-aS)
	b0 = -1
ac:
	L = b0
	goto s
ab:
	dP = bq + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dQ == 0 {
		aU = aT
		goto u
	}
	dR = dQ - dP
	if base.I64_extend_i32_s(aT-N) <= dR {
		aU = aT
		goto u
	}
	aU = N + base.I32_wrap_i64(dR)
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aU
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dP + base.I64_extend_i32_s(bZ-N)
	if uint32(bZ) < uint32(N) {
		goto ad
	}
	*(*uint8)(unsafe.Add(a, uint32(N+-1))) = uint8(aR)
ad:
	b0 = aR
	goto ac
N:
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	br = gb + base.I64_extend_i32_s(b2-b3)
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dS == 0 {
		goto ae
	}
	if dS <= br {
		aX = b2
		b4 = b3
		goto af
	}
ae:
	aW = Fn1133(m, l1)
	a = m.M
	if -1 < aW {
		goto ag
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = fz
	b4 = fA
af:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = br + base.I64_extend_i32_s(b4-aX)
	b6 = -1
ah:
	a0 = b6
	goto O
ag:
	dT = br + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dU == 0 {
		aZ = aY
		goto v
	}
	dV = dU - dT
	if base.I64_extend_i32_s(aY-O) <= dV {
		aZ = aY
		goto v
	}
	aZ = O + base.I32_wrap_i64(dV)
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aZ
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dT + base.I64_extend_i32_s(b5-O)
	if uint32(b5) < uint32(O) {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(O+-1))) = uint8(aW)
ai:
	b6 = aW
	goto ah
P:
	dW = 0
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if a1 == fB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1 + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a6 = fC
al:
	d1 = dW + -1
	if a6 == 48 {
		dW = d1
		goto aj
	}
	cc = 1
	a7 = a6
	a8 = cc
	a9 = cc
	bt = d1
	goto m
ak:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bs = gc + base.I64_extend_i32_s(b7-b8)
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dX == 0 {
		goto am
	}
	if dX <= bs {
		a3 = b7
		b9 = b8
		goto an
	}
am:
	a2 = Fn1133(m, l1)
	a = m.M
	if -1 < a2 {
		goto ao
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a3 = fD
	b9 = fE
an:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a3
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bs + base.I64_extend_i32_s(b9-a3)
	cb = -1
ap:
	a6 = cb
	goto al
ao:
	dY = bs + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dZ == 0 {
		a5 = a4
		goto w
	}
	d0 = dZ - dY
	if base.I64_extend_i32_s(a4-P) <= d0 {
		a5 = a4
		goto w
	}
	a5 = P + base.I32_wrap_i64(d0)
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a5
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dY + base.I64_extend_i32_s(ca-P)
	if uint32(ca) < uint32(P) {
		goto aq
	}
	*(*uint8)(unsafe.Add(a, uint32(P+-1))) = uint8(a2)
aq:
	cb = a2
	goto ap
p:
	if at != 0 {
		goto ar
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gv < 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -1
	if l5 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -2
	if B == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -3
h:
	cv = b + 96
	fP = m.G0
	W = fP - 16
	m.G0 = W
	ed = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	t = ed & 9223372036854775807
	if 9214364837600034815 < uint64(t+-4503599627370496) {
		goto at
	}
	ay = int64(uint64(t)>>4) + 4323455642275676160
	az = t << 60
i:
	*(*int64)(unsafe.Add(a, uint32(cv))) = az
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = ay | ed&int64(-9223372036854775807-1)
	m.G0 = W + 16
	gy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	H = gz
	I = gy
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	m.G0 = b + 416
	return
o:
	if 57 < q {
		goto au
	}
	z = cg
av:
	if 7 < d {
		goto aw
	}
	T = z + h<<4
	al = r
	am = l
	an = n
	ao = s
	U = x
e:
	bb = T
	bc = B
	bd = 1
	bu = ax
	bv = al
	bw = am
	bx = an
	by = ao
	be = U
	bz = d + 1
	goto G
au:
	z = ci + -87
	goto av
aw:
	if 29 < uint64(d) {
		goto ax
	}
	cj = b + 48
	fF = m.G0
	Q = fF - 16
	m.G0 = Q
	if z != 0 {
		goto ay
	}
	d2 = 0
	d5 = d2
	d6 = d2
az:
	*(*int64)(unsafe.Add(a, uint32(cj))) = d5
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = d6
	m.G0 = Q + 16
	Fn1908(m, b+32, s, r, 0, 4610278643543834624)
	a = m.M
	ba = 16
	gf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn1908(m, b+ba, gf, gg, d7, d8)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fG = m.G0
	R = fG - ba
	m.G0 = R
	Fn1910(m, R, gh, gi, l, n)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(R)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gj
	m.G0 = R + ba
	gl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gm = *(*int64)(unsafe.Add(a, uint32(b)))
	T = h
	al = d8
	am = gm
	an = gl
	ao = d7
	U = x
	goto e
ax:
	if z == 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	if x != 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	Fn1908(m, b+80, s, r, 0, 4611123068473966592)
	a = m.M
	co = b + 64
	gn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fH = m.G0
	cp = 16
	S = fH - cp
	m.G0 = S
	Fn1910(m, S, gn, gp, l, n)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(S)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(co))) = gr
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = gq
	m.G0 = S + cp
	gs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	T = h
	al = r
	am = gt
	an = gs
	ao = s
	U = 1
	goto e
ay:
	ck = 31
	cl = z >> (uint(ck) % 32)
	cm = z ^ cl - cl
	d3 = 0
	cn = base.I32_clz(cm) ^ ck
	Fn1925(m, Q, base.I64_extend_i32_u(cm), d3, 112-cn)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if z < 0 {
		goto aA
	}
	d4 = d3
aB:
	ge = *(*int64)(unsafe.Add(a, uint32(Q)))
	d5 = ge
	d6 = base.I64_extend_i32_u(cn)<<48 + (gd ^ 281474976710656) + 4611404543450677248 | d4
	goto az
aA:
	d4 = int64(-9223372036854775807 - 1)
	goto aB
H:
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bA = gu + base.I64_extend_i32_s(cq-cr)
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if d9 == 0 {
		goto aC
	}
	if d9 <= bA {
		bh = cq
		cs = cr
		goto aD
	}
aC:
	bg = Fn1133(m, l1)
	a = m.M
	if -1 < bg {
		goto aE
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bh = fK
	cs = fL
aD:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bh
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bA + base.I64_extend_i32_s(cs-bh)
	cu = -1
aF:
	q = cu
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
aE:
	ea = bA + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if eb == 0 {
		bj = bi
		goto y
	}
	ec = eb - ea
	if base.I64_extend_i32_s(bi-V) <= ec {
		bj = bi
		goto y
	}
	bj = V + base.I32_wrap_i64(ec)
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bj
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = ea + base.I64_extend_i32_s(ct-V)
	if uint32(ct) < uint32(V) {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(V+-1))) = uint8(bg)
aG:
	cu = bg
	goto aF
ar:
	if 7 < d {
		C = h
		goto z
	}
	ef = 0
	eg = (ef - d) & 7
	if base.B2i32(eg == ef) == 0 {
		goto aH
	}
	cz = h
	el = d
aI:
	if uint64(d+-1) < 7 {
		C = cz
		goto z
	}
	em = el + -8
aJ:
	en = em + 8
	if en != 0 {
		em = en
		goto aJ
	}
	C = 0
z:
	if q&-33 != 80 {
		goto aK
	}
	eo = Fn1140(m, l1, l5)
	a = m.M
	if eo != int64(-9223372036854775807-1) {
		bB = eo
		goto A
	}
	if l5 == 0 {
		goto aL
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if -1 < gA {
		goto B
	}
aM:
	bB = 0
A:
	if C != 0 {
		goto aN
	}
	cA = b + 112
	fU = m.G0
	X = fU - 16
	m.G0 = X
	er = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	u = er & 9223372036854775807
	if 9214364837600034815 < uint64(u+-4503599627370496) {
		goto aO
	}
	aA = int64(uint64(u)>>4) + 4323455642275676160
	aB = u << 60
j:
	*(*int64)(unsafe.Add(a, uint32(cA))) = aB
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = aA | er&int64(-9223372036854775807-1)
	m.G0 = X + 16
	gE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	H = gF
	I = gE
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fM - fN)
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fO
	goto h
as:
	if l5 != 0 {
		goto h
	}
	goto x
at:
	if !(uint64(t) < 9218868437227405312) {
		ay = int64(uint64(t)>>4) | 9223090561878065152
		az = t << 60
		goto i
	}
	if base.B2i32(t == 0) != 0 {
		ee = 0
		ay = ee
		az = ee
		goto i
	}
	cw = base.I32_wrap_i64(base.I64_clz(t))
	Fn1925(m, W, t, 0, cw+49)
	a = m.M
	gw = *(*int64)(unsafe.Add(a, uint32(W)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(W)))
	ay = base.I64_extend_i32_u(15361-(cw+117)&127)<<48 | (gw ^ 281474976710656)
	az = gx
	goto i
aH:
	cx = h
	eh = d
	ei = eg
aP:
	ej = eh + 1
	cy = cx << 4
	ek = ei + -1
	if ek != 0 {
		cx = cy
		eh = ej
		ei = ek
		goto aP
	}
	cz = cy
	el = ej
	goto aI
B:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fT + -1
	goto aM
aK:
	eq = 0
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gB < eq {
		bB = eq
		goto A
	}
	goto B
aL:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = ep
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fQ - fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fS
	H = ep
	I = 0
	goto a
aN:
	if B != 0 {
		goto aQ
	}
	et = d
aR:
	aC = et<<2 + bB + -32
	if aC <= base.I64_extend_i32_u(0-l3) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 68
	cC = b + 160
	fV = m.G0
	Y = fV - 16
	m.G0 = Y
	if l4 != 0 {
		goto aT
	}
	eu = 0
	ex = eu
	ey = eu
aU:
	*(*int64)(unsafe.Add(a, uint32(cC))) = ex
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = ey
	m.G0 = Y + 16
	gI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ez = -1
	eA = 9223090561878065151
	Fn1908(m, b+144, gI, gJ, ez, eA)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn1908(m, b+128, gK, gL, ez, eA)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	H = gN
	I = gM
	goto a
aO:
	if !(uint64(u) < 9218868437227405312) {
		aA = int64(uint64(u)>>4) | 9223090561878065152
		aB = u << 60
		goto j
	}
	if base.B2i32(u == 0) != 0 {
		es = 0
		aA = es
		aB = es
		goto j
	}
	cB = base.I32_wrap_i64(base.I64_clz(u))
	Fn1925(m, X, u, 0, cB+49)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(X)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(X)))
	aA = base.I64_extend_i32_u(15361-(cB+117)&127)<<48 | (gC ^ 281474976710656)
	aB = gD
	goto j
aS:
	if aC < base.I64_extend_i32_s(l3+-226) {
		goto aV
	}
	if C < 0 {
		bl = C
		y = l
		p = n
		bD = aC
		goto aW
	}
	cH = C
	o = l
	g = n
	eB = aC
aX:
	cI = b + 400
	fW = m.G0
	cJ = 16
	Z = fW - cJ
	m.G0 = Z
	Fn1910(m, Z, o, g, 0, -4611967493404098560)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = gP
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = gO
	m.G0 = Z + cJ
	G = 0
	A = 4611123068473966592
	bC = g & 9223372036854775807
	eC = 9223090561878065152
	if bC == eC {
		goto aY
	}
	cK = base.B2i32(uint64(eC) < uint64(bC))
aZ:
	if cK != 0 {
		D = 33729488
		goto b
	}
	if base.B2i32(G|o|(4611123068473966592|bC) == 0) == 0 {
		goto a0
	}
	D = 33729496
b:
	eD = *(*int64)(unsafe.Add(a, uint32(D)))
	if eD&4294967296 == 0 {
		goto a1
	}
	au = base.I32_wrap_i64(eD)
a2:
	cP = b + 384
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	fX = base.B2i32(-1 < au)
	if -1 < au {
		goto a3
	}
	eE = o
a4:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if -1 < au {
		goto a5
	}
	eF = g
a6:
	fY = m.G0
	cQ = 16
	aa = fY - cQ
	m.G0 = aa
	Fn1910(m, aa, o, g, eE, eF)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	gT = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = gT
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gS
	m.G0 = aa + cQ
	cR = cH << 1
	cS = cR | fX
	eG = eB + -1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if -1 < cR {
		cH = cS
		o = eI
		g = eH
		eB = eG
		goto aX
	}
	bl = cS
	y = eI
	p = eH
	bD = eG
aW:
	eJ = bD + base.I64_extend_i32_u(32-l3)
	cT = base.I32_wrap_i64(eJ)
	cU = 0
	if cU < cT {
		goto a7
	}
	cV = cU
a8:
	if eJ < base.I64_extend_i32_u(l2) {
		goto a9
	}
	av = l2
ba:
	if uint32(av) < 113 {
		goto bb
	}
	cW = b + 368
	fZ = m.G0
	ab = fZ - 16
	m.G0 = ab
	if l4 != 0 {
		goto bc
	}
	eK = 0
	eN = eK
	eO = eK
bd:
	*(*int64)(unsafe.Add(a, uint32(cW))) = eN
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = eO
	m.G0 = ab + 16
	eP = 0
	gW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	gX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	bE = eP
	bF = gW
	bG = gX
	bH = eP
be:
	dc = b + 320
	e = 0
	bI = p & 9223372036854775807
	eY = 9223090561878065152
	if bI == eY {
		goto bf
	}
	dd = base.B2i32(uint64(eY) < uint64(bI))
bg:
	if dd != 0 {
		E = 33729488
		goto c
	}
	if base.B2i32(e|y|(0|bI) == 0) == 0 {
		goto bh
	}
	E = 33729496
c:
	eZ = *(*int64)(unsafe.Add(a, uint32(E)))
	if eZ&4294967296 == 0 {
		goto bi
	}
	di = base.I32_wrap_i64(eZ)
bj:
	bm = base.B2i32(bl&1 == 0) & (base.B2i32(uint32(av) < 32) & base.B2i32(di != 0))
	bn = bl | bm
	f2 = m.G0
	af = f2 - 16
	m.G0 = af
	if bn != 0 {
		goto bk
	}
	e0 = 0
	e1 = e0
	e2 = e0
bl:
	*(*int64)(unsafe.Add(a, uint32(dc))) = e1
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = e2
	m.G0 = af + 16
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	Fn1908(m, b+304, bG, bF, g7, g8)
	a = m.M
	dk = b + 272
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f3 = m.G0
	dl = 16
	ag = f3 - dl
	m.G0 = ag
	Fn1910(m, ag, g9, ha, bE, bH)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = hc
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = hb
	m.G0 = ag + dl
	if bm != 0 {
		goto bm
	}
	e3 = y
bn:
	if bm != 0 {
		goto bo
	}
	e4 = p
bp:
	Fn1908(m, b+288, bG, bF, e3, e4)
	a = m.M
	dm = b + 256
	hd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	he = *(*int64)(unsafe.Add(a, uint32(b)+296))
	hf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	hg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	f4 = m.G0
	dn = 16
	ah = f4 - dn
	m.G0 = ah
	Fn1910(m, ah, hd, he, hf, hg)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	hi = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = hi
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = hh
	m.G0 = ah + dn
	do = b + 240
	hj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f5 = m.G0
	dp = 16
	ai = f5 - dp
	m.G0 = ai
	Fn1910(m, ai, hj, hk, bE, bH^int64(-9223372036854775807-1))
	a = m.M
	hl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	hm = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(do))) = hm
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = hl
	m.G0 = ai + dp
	w = *(*int64)(unsafe.Add(a, uint32(b)+240))
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	f = 0
	bJ = k & 9223372036854775807
	e5 = 9223090561878065152
	if bJ == e5 {
		goto bq
	}
	dq = base.B2i32(uint64(e5) < uint64(bJ))
br:
	if dq != 0 {
		F = 33729488
		goto d
	}
	if base.B2i32(f|w|(0|bJ) == 0) == 0 {
		goto bs
	}
	F = 33729496
d:
	e6 = *(*int64)(unsafe.Add(a, uint32(F)))
	if e6&4294967296 == 0 {
		goto bt
	}
	dv = base.I32_wrap_i64(e6)
bu:
	if dv != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 68
bv:
	dw = b + 224
	j = base.I32_wrap_i64(bD)
	f6 = m.G0
	c = f6 - 80
	m.G0 = c
	if j < 16384 {
		goto bw
	}
	Fn1908(m, c+32, w, k, 0, 9222809086901354496)
	a = m.M
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 32767 <= uint32(j) {
		goto bx
	}
	ap = e8
	aq = e7
	aj = j + -16383
f:
	Fn1908(m, c, ap, aq, 0, base.I64_extend_i32_u(aj+16383)<<48)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = hs
	m.G0 = c + 80
	ht = *(*int64)(unsafe.Add(a, uint32(b)+232))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+224))
	H = hu
	I = ht
	goto a
aQ:
	et = ax
	goto aR
aT:
	cD = 31
	cE = l4 >> (uint(cD) % 32)
	cF = l4 ^ cE - cE
	ev = 0
	cG = base.I32_clz(cF) ^ cD
	Fn1925(m, Y, base.I64_extend_i32_u(cF), ev, 112-cG)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if l4 < 0 {
		goto by
	}
	ew = ev
bz:
	gH = *(*int64)(unsafe.Add(a, uint32(Y)))
	ex = gH
	ey = base.I64_extend_i32_u(cG)<<48 + (gG ^ 281474976710656) + 4611404543450677248 | ew
	goto aU
by:
	ew = int64(-9223372036854775807 - 1)
	goto bz
aV:
	*(*int32)(unsafe.Add(a, _consts[93])) = 68
	dB = b + 208
	f7 = m.G0
	ak = f7 - 16
	m.G0 = ak
	if l4 != 0 {
		goto bA
	}
	fb = 0
	fe = fb
	ff = fb
bB:
	*(*int64)(unsafe.Add(a, uint32(dB))) = fe
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = ff
	m.G0 = ak + 16
	hx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	hy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	fg = 0
	fh = 281474976710656
	Fn1908(m, b+192, hx, hy, fg, fh)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn1908(m, b+176, hz, hA, fg, fh)
	a = m.M
	hB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	H = hC
	I = hB
	goto a
aY:
	cK = base.B2i32(o != G)
	goto aZ
a0:
	if A&g < 0 {
		goto bC
	}
	if g == A {
		goto bD
	}
	cL = base.B2i32(g < A)
bE:
	if cL == 0 {
		goto bF
	}
	D = 33729504
	goto b
bG:
	if o^G|(g^A) == 0 {
		goto bH
	}
	cO = 33729512
bI:
	D = cO
	goto b
bF:
	if o^G|(g^A) == 0 {
		goto bJ
	}
	cN = 33729512
bK:
	D = cN
	goto b
bC:
	if g == A {
		goto bL
	}
	cM = base.B2i32(A < g)
bM:
	if cM == 0 {
		goto bG
	}
	D = 33729504
	goto b
bD:
	cL = base.B2i32(uint64(o) < uint64(G))
	goto bE
bL:
	cM = base.B2i32(uint64(G) < uint64(o))
	goto bM
bJ:
	cN = 33729496
	goto bK
bH:
	cO = 33729496
	goto bI
a1:
	au = -1
	goto a2
a3:
	eE = gQ
	goto a4
a5:
	eF = gR
	goto a6
bb:
	c1 = b + 352
	bK = float64(1)
	i = 144 - av
	if i < 1024 {
		goto bN
	}
	fi = base.F64_mul(bK, float64(8.98846567431158e+307))
	if 2047 <= uint32(i) {
		goto bO
	}
	ar = fi
	ac = i + -1023
g:
	f0 = m.G0
	ad = f0 - 16
	m.G0 = ad
	eQ = base.I64_reinterpret_f64(base.F64_mul(ar, base.F64_reinterpret_i64(base.I64_extend_i32_u(ac+1023)<<52)))
	v = eQ & 9223372036854775807
	if 9214364837600034815 < uint64(v+-4503599627370496) {
		goto bP
	}
	aD = int64(uint64(v)>>4) + 4323455642275676160
	aE = v << 60
k:
	*(*int64)(unsafe.Add(a, uint32(c1))) = aE
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = aD | eQ&int64(-9223372036854775807-1)
	m.G0 = ad + 16
	c7 = b + 336
	f1 = m.G0
	ae = f1 - 16
	m.G0 = ae
	if l4 != 0 {
		goto bQ
	}
	eS = 0
	eV = eS
	eW = eS
bR:
	*(*int64)(unsafe.Add(a, uint32(c7))) = eV
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = eW
	m.G0 = ae + 16
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	bE = g4
	bF = eX
	bG = g3
	bH = g2&9223372036854775807 | eX&int64(-9223372036854775807-1)
	goto be
a7:
	cV = cT
	goto a8
a9:
	av = cV
	goto ba
bc:
	cX = 31
	cY = l4 >> (uint(cX) % 32)
	cZ = l4 ^ cY - cY
	eL = 0
	c0 = base.I32_clz(cZ) ^ cX
	Fn1925(m, ab, base.I64_extend_i32_u(cZ), eL, 112-c0)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if l4 < 0 {
		goto bS
	}
	eM = eL
bT:
	gV = *(*int64)(unsafe.Add(a, uint32(ab)))
	eN = gV
	eO = base.I64_extend_i32_u(c0)<<48 + (gU ^ 281474976710656) + 4611404543450677248 | eM
	goto bd
bS:
	eM = int64(-9223372036854775807 - 1)
	goto bT
bN:
	if -1023 < i {
		ar = bK
		ac = i
		goto g
	}
	fj = base.F64_mul(bK, float64(2.004168360008973e-292))
	if uint32(i) <= 4294965304 {
		goto bU
	}
	ar = fj
	ac = i + 969
	goto g
bO:
	c2 = 3069
	if uint32(i) < uint32(c2) {
		goto bV
	}
	c3 = c2
bW:
	ar = base.F64_mul(fi, float64(8.98846567431158e+307))
	ac = c3 + -2046
	goto g
bV:
	c3 = i
	goto bW
bU:
	c4 = -2960
	if uint32(c4) < uint32(i) {
		goto bX
	}
	c5 = c4
bY:
	ar = base.F64_mul(fj, float64(2.004168360008973e-292))
	ac = c5 + 1938
	goto g
bX:
	c5 = i
	goto bY
bP:
	if !(uint64(v) < 9218868437227405312) {
		aD = int64(uint64(v)>>4) | 9223090561878065152
		aE = v << 60
		goto k
	}
	if base.B2i32(v == 0) != 0 {
		eR = 0
		aD = eR
		aE = eR
		goto k
	}
	c6 = base.I32_wrap_i64(base.I64_clz(v))
	Fn1925(m, ad, v, 0, c6+49)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(ad)))
	aD = base.I64_extend_i32_u(15361-(c6+117)&127)<<48 | (gY ^ 281474976710656)
	aE = gZ
	goto k
bQ:
	c8 = 31
	c9 = l4 >> (uint(c8) % 32)
	da = l4 ^ c9 - c9
	eT = 0
	db = base.I32_clz(da) ^ c8
	Fn1925(m, ae, base.I64_extend_i32_u(da), eT, 112-db)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if l4 < 0 {
		goto bZ
	}
	eU = eT
b0:
	g1 = *(*int64)(unsafe.Add(a, uint32(ae)))
	eV = g1
	eW = base.I64_extend_i32_u(db)<<48 + (g0 ^ 281474976710656) + 4611404543450677248 | eU
	goto bR
bZ:
	eU = int64(-9223372036854775807 - 1)
	goto b0
bf:
	dd = base.B2i32(y != e)
	goto bg
bh:
	if e&p < 0 {
		goto b1
	}
	if p == e {
		goto b2
	}
	de = base.B2i32(p < e)
b3:
	if de == 0 {
		goto b4
	}
	E = 33729504
	goto c
b5:
	if y^e|(p^e) == 0 {
		goto b6
	}
	dh = 33729512
b7:
	E = dh
	goto c
b4:
	if y^e|(p^e) == 0 {
		goto b8
	}
	dg = 33729512
b9:
	E = dg
	goto c
b1:
	if p == e {
		goto ca
	}
	df = base.B2i32(e < p)
cb:
	if df == 0 {
		goto b5
	}
	E = 33729504
	goto c
b2:
	de = base.B2i32(uint64(y) < uint64(e))
	goto b3
ca:
	df = base.B2i32(uint64(e) < uint64(y))
	goto cb
b8:
	dg = 33729496
	goto b9
b6:
	dh = 33729496
	goto b7
bi:
	di = 1
	goto bj
bk:
	dj = base.I32_clz(bn) ^ 31
	Fn1925(m, af, base.I64_extend_i32_u(bn), 0, 112-dj)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(af)))
	e1 = g6
	e2 = base.I64_extend_i32_u(dj)<<48 + (g5 ^ 281474976710656) + 4611404543450677248
	goto bl
bm:
	e3 = 0
	goto bn
bo:
	e4 = 0
	goto bp
bq:
	dq = base.B2i32(w != f)
	goto br
bs:
	if f&k < 0 {
		goto cc
	}
	if k == f {
		goto cd
	}
	dr = base.B2i32(k < f)
ce:
	if dr == 0 {
		goto cf
	}
	F = 33729504
	goto d
cg:
	if w^f|(k^f) == 0 {
		goto ch
	}
	du = 33729512
ci:
	F = du
	goto d
cf:
	if w^f|(k^f) == 0 {
		goto cj
	}
	dt = 33729512
ck:
	F = dt
	goto d
cc:
	if k == f {
		goto cl
	}
	ds = base.B2i32(f < k)
cm:
	if ds == 0 {
		goto cg
	}
	F = 33729504
	goto d
cd:
	dr = base.B2i32(uint64(w) < uint64(f))
	goto ce
cl:
	ds = base.B2i32(uint64(f) < uint64(w))
	goto cm
cj:
	dt = 33729496
	goto ck
ch:
	du = 33729496
	goto ci
bt:
	dv = 1
	goto bu
bw:
	if -16383 < j {
		ap = w
		aq = k
		aj = j
		goto f
	}
	Fn1908(m, c+64, w, k, 0, 32088147345014784)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	fa = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint32(j) <= 4294934644 {
		goto cn
	}
	ap = fa
	aq = e9
	aj = j + 16269
	goto f
bx:
	Fn1908(m, c+16, e8, e7, 0, 9222809086901354496)
	a = m.M
	dx = 49149
	if uint32(j) < uint32(dx) {
		goto co
	}
	dy = dx
cp:
	hn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ap = ho
	aq = hn
	aj = dy + -32766
	goto f
co:
	dy = j
	goto cp
cn:
	Fn1908(m, c+48, fa, e9, 0, 32088147345014784)
	a = m.M
	dz = -48920
	if uint32(dz) < uint32(j) {
		goto cq
	}
	dA = dz
cr:
	hp = *(*int64)(unsafe.Add(a, uint32(c)+56))
	hq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ap = hq
	aq = hp
	aj = dA + 32538
	goto f
cq:
	dA = j
	goto cr
bA:
	dC = 31
	dD = l4 >> (uint(dC) % 32)
	dE = l4 ^ dD - dD
	fc = 0
	dF = base.I32_clz(dE) ^ dC
	Fn1925(m, ak, base.I64_extend_i32_u(dE), fc, 112-dF)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if l4 < 0 {
		goto cs
	}
	fd = fc
ct:
	hw = *(*int64)(unsafe.Add(a, uint32(ak)))
	fe = hw
	ff = base.I64_extend_i32_u(dF)<<48 + (hv ^ 281474976710656) + 4611404543450677248 | fd
	goto bB
cs:
	fd = int64(-9223372036854775807 - 1)
	goto ct
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var y, bQ, b, ad, g, aB, aC, i, B, h, aD, r, l, o, j, k int32
	var ae, aE, aF, bR, aG, P, af, u, bS, bT, bU, aH, aI, aJ, bV, bW int32
	var bX, n, bY, bZ, b0, ag, b1, b2, b3, ah, b4, b5, aK, b6, b7, b8 int32
	var b9, c, Q, ca, v, aL, aM, aN, aO, aP, R, aQ, S, T, ai, aR int32
	var aS, aj, aT, ak, aU, aV, cb, C, cc, cd, aW, al, am, D, aX, ce int32
	var cf, aY, cg, aZ, a0, f, z, E, F, a1, a2, ch, G, ci, a3, cj int32
	var a4, a5, ck, cl, cm, a6, a7, cn, co, cp, cq, H, cr, a8, cs, a9 int32
	var ba, ct, cu, cv, an, ao, bb, bc, cw, bd, be, ap, U, cx, cy, cz int32
	var cA, s, cB, cC, cD, aq, cE, cF, cG, ar, cH, cI, bf, cJ, cK, cL int32
	var cM, V, cN, bg, d, I, bh, w, bi, bj, bk, bl, bm, W, bn, X int32
	var Y, as, bo, bp, at, bq, au, br, bs, av, Z, cO, J, cP, cQ, cR int32
	var K, cS, cT, bt, aw, ax, L, bu, cU, cV, bv, cW, bw, bx, by, e int32
	var t, x, bz, bA, cX, N, cY, bB, cZ, bC, bD, c0, c1, c2, c3, c4 int32
	var c5, c6, bE, A, c7, c8, bF, bG, aa, c9, da, db, O, dc, bH, dd int32
	var bI, bJ, de, df, ay, dg, bK, bL, az, bM, bN, dh, aA, di, dj, dk int32
	var dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, p, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, ab, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, q, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, bO, bP, ac, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	_, _, _, _, _, _, _ = cb, cd, ce, cm, cR, cT, cU
	y = 0
	bQ = m.G0
	b = bQ - 352
	m.G0 = b
	ad = l1 & 7
	if ad == 2 {
		goto u
	}
	g = 39
v:
	aB = l7 << 3
	aC = aB + 168
	i = aC
	B = b
	h = ad
	aD = -1
	r = y
	l = y
	o = y
	j = y
	k = y
	ae = y
w:
	switch aD + -1 {
	case 0:
		f = i
		z = h
		E = j
		F = k
		a1 = ae
		goto i
	case 1:
		by = B
		e = r
		t = l
		x = o
		bz = ae
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 8
	switch ad + -2 {
	case 0, 2:
		goto x
	default:
	}
	if 1024 < uint32(aC) {
		goto y
	}
	an = B - (aB+183)&-16
	m.G0 = an
	bg = an
	d = an
	I = o
	bh = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dY
	w = 0
	bi = b + 152
	bj = b + 136
	bk = b + 120
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = w
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = q
	dZ = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = d4
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = l7
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bh
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = w
	if l7 < 1 {
		goto k
	}
	bl = l7 & 3
	if uint32(l7) < 4 {
		bo = w
		goto A
	}
	bm = 0
	W = bm
	bn = bm
B:
	X = d + w + W
	Y = l8 + W
	d5 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(X+168))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(Y+8)))
	*(*int64)(unsafe.Add(a, uint32(X+176))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(Y+16)))
	*(*int64)(unsafe.Add(a, uint32(X+184))) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(Y+24)))
	*(*int64)(unsafe.Add(a, uint32(X+192))) = d8
	as = bn + 4
	if l7&2147483644 != as {
		W = W + 32
		bn = as
		goto B
	}
	if bl == 0 {
		goto k
	}
	bo = as
A:
	bp = bo << 3
	at = w + bp + d + 168
	bq = bl
	au = l8 + bp
C:
	d9 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(at))) = d9
	br = 8
	bs = bq + -1
	if bs != 0 {
		at = at + br
		bq = bs
		au = au + br
		goto C
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	av = 0
	Z = Fn1738(m, 2, 32)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Z + cO
	*(*uint8)(unsafe.Add(a, uint32(J)+32)) = uint8(av)
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bO
	bP = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(J))) = bP
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bP
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cP)+33)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cQ)+34)) = uint8(av)
	cR = 0
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = K + 1
	cS = *(*int32)(unsafe.Add(a, _consts[31]))
	if K < cS {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	cT = 0
	bt = *(*int32)(unsafe.Add(a, _consts[28]))
	aw = *(*int32)(unsafe.Add(a, _consts[31]))
	if bt <= aw {
		bu = aw
		goto D
	}
	ax = aw
E:
	if ax != 0 {
		goto F
	}
	L = 8
G:
	if L < bt {
		ax = L
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = L
	bu = L
D:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[32]))
	bv = Fn386(m, cV, bu*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = bv
	if bv != 0 {
		goto l
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g = 38
	goto v
H:
	m.G0 = b + 352
	return
e:
	goto H
m:
	dg = int32(m.ExcTag)
	ew = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dg == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
j:
	if bz != 0 {
		goto K
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	bA = b + 72
	cX = *(*int32)(unsafe.Add(a, uint32(e)+136))
	switch cX {
	case 0:
		goto a
	default:
	case 2:
		goto L
	}
	Fn1761(m, 33561643)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	co = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	cp = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, _consts[95])) = cp
	dL = *(*int64)(unsafe.Add(a, _consts[96]))
	dM = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[96])) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = dL
	dN = *(*int64)(unsafe.Add(a, _consts[97]))
	dO = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, _consts[97])) = dO
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = dN
	cq = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, _consts[98])) = cq
	H = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if H == co {
		goto g
	}
	cr = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a8 == cr {
		goto g
	}
	if uint32(H) < uint32(a8) {
		goto N
	}
	cs = *(*int32)(unsafe.Add(a, _consts[26]))
	a9 = int32(uint32(H) >> 5)
	ba = cs + a9&134217472 + a9&224
	dP = *(*int64)(unsafe.Add(a, uint32(ba)))
	dQ = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if dP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&(dQ^-1) == 0 {
		goto g
	}
N:
	ct = *(*int32)(unsafe.Add(a, _consts[27]))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(H)>>9)))) = uint8(cu)
g:
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	dR = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	Fn1756(m, b+184)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		ay = B
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(a7)
	cn = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cn)
	goto e
i:
	if a1 != 0 {
		goto M
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	a2 = b + 168
	ch = *(*int32)(unsafe.Add(a, uint32(f)+136))
	switch ch {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
	Fn1761(m, 33561643)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	aE = l7 << 3
	aF = aE + 168
	if uint32(aF) < 8193 {
		goto P
	}
	bR = Fn1760(m, aF, g)
	a = m.M
	n = bR
f:
	if n < 1 {
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if bZ == bY {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[89]))
	ag = int32(uint32(n) >> 13)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+ag))))
	switch b1 + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
c:
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	c = b9 + n
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	Q = c + 116
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Q
	ca = *(*int32)(unsafe.Add(a, uint32(c)+116))
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dv
	v = 0
	aL = b + 232
	aM = b + 216
	aN = b + 200
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = v
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = p
	dw = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = v
	if l7 < 1 {
		goto o
	}
	aO = l7 & 3
	if uint32(l7) < 4 {
		aR = v
		goto S
	}
	aP = 0
	R = aP
	aQ = aP
T:
	S = c + v + R
	T = l8 + R
	dC = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(S+168))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(T+8)))
	*(*int64)(unsafe.Add(a, uint32(S+176))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(T+16)))
	*(*int64)(unsafe.Add(a, uint32(S+184))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(T+24)))
	*(*int64)(unsafe.Add(a, uint32(S+192))) = dF
	ai = aQ + 4
	if l7&2147483644 != ai {
		R = R + 32
		aQ = ai
		goto T
	}
	if aO == 0 {
		goto o
	}
	aR = ai
S:
	aS = aR << 3
	aj = v + aS + c + 168
	aT = aO
	ak = l8 + aS
U:
	dG = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = dG
	aU = 8
	aV = aT + -1
	if aV != 0 {
		aj = aj + aU
		aT = aV
		ak = ak + aU
		goto U
	}
o:
	if l1&32 != 0 {
		goto V
	}
	a6 = Q
	a7 = g
	goto n
P:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE+175)>>3))+uint32(_consts[46]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[2]))))
	af = aG * 12
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(bS) <= uint32(u) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = u + P
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	if g == 250 {
		goto X
	}
	aH = bT
Y:
	if uint32(g) < 196 {
		goto Z
	}
	aI = aH
aa:
	if g != 0 {
		goto ab
	}
	aJ = -2
ac:
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(u)>>4)))) = uint8(aJ)
	if g != 0 {
		n = u
		goto f
	}
	if P == 0 {
		n = u
		goto f
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bW+u, bV, P)
	n = u
	goto f
W:
	bX = Fn1760(m, P, g)
	a = m.M
	n = bX
	goto f
X:
	aH = g
	goto Y
Z:
	aI = g
	goto aa
ab:
	aJ = aI
	goto ac
p:
	b8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(n)>>4)))) = uint8(g)
	goto c
R:
	if n&8191 != 0 {
		goto c
	}
	goto p
Q:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[90]))
	ah = b3 + ag*12
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	if b4&8 == b2 {
		aK = ag
		goto ad
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aK = b5
ad:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	b7 = base.I32_rem_u_s(n-aK<<13, b6)
	if b7 == 0 {
		goto p
	}
	goto c
V:
	cb = 0
	C = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = C + 1
	cc = *(*int32)(unsafe.Add(a, _consts[31]))
	if C < cc {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	cd = 0
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	al = *(*int32)(unsafe.Add(a, _consts[31]))
	if aW <= al {
		aX = al
		goto ae
	}
	am = al
af:
	if am != 0 {
		goto ag
	}
	D = 8
ah:
	if D < aW {
		am = D
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = D
	aX = D
ae:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[32]))
	aY = Fn386(m, cf, aX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = aY
	if aY != 0 {
		goto q
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cg = *(*int32)(unsafe.Add(a, _consts[32]))
	aZ = cg + C*164
	a0 = b + 252
	if a0 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	f = c
	z = C
	E = Q
	F = g
	a1 = 0
	goto i
ag:
	D = am << 1
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[28])) = z
	a6 = E
	a7 = F
	goto n
b:
	cm = Fn1877(m, f)
	a = m.M
	goto aj
O:
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 0
	dH = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dI
	G = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if G == 0 {
		goto b
	}
	ci = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a3 == ci {
		goto b
	}
	if uint32(G) < uint32(a3) {
		goto ak
	}
	cj = *(*int32)(unsafe.Add(a, _consts[26]))
	a4 = int32(uint32(G) >> 5)
	a5 = cj + a4&134217472 + a4&224
	dJ = *(*int64)(unsafe.Add(a, uint32(a5)))
	dK = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	if dJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(G)>>4)))%64))&(dK^-1) == 0 {
		goto b
	}
ak:
	ck = *(*int32)(unsafe.Add(a, _consts[27]))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(G)>>9)))) = uint8(cl)
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	ao = 247
	bb = l7 << 3
	bc = bb + 168
	if uint32(bc) < 8193 {
		goto al
	}
	cw = Fn1760(m, bc, ao)
	a = m.M
	s = cw
r:
	if s < 1 {
		goto d
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[25]))
	if cC == cB {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, _consts[89]))
	aq = int32(uint32(s) >> 13)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+aq))))
	switch cE + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
d:
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cM + s
	*(*int32)(unsafe.Add(a, uint32(V)+116)) = s
	cN = *(*int32)(unsafe.Add(a, uint32(V)+116))
	bg = B
	d = V
	I = V
	bh = cN
	goto z
al:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb+175)>>3))+uint32(_consts[46]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[2]))))
	ap = bd * 12
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	if !(uint32(cx) <= uint32(U)) {
		*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3]))) = U + be
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[5]))
		*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(U)>>4)))) = uint8(cy)
		s = U
		goto r
	}
	cA = Fn1760(m, be, ao)
	a = m.M
	s = cA
	goto r
s:
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(ao)
	goto d
an:
	if s&8191 != 0 {
		goto d
	}
	goto s
am:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[90]))
	ar = cG + aq*12
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	if cH&8 == cF {
		bf = aq
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bf = cI
ao:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	cK = base.I32_rem_u_s(s-bf<<13, cJ)
	if cK == 0 {
		goto s
	}
	goto d
l:
	cW = *(*int32)(unsafe.Add(a, _consts[32]))
	bw = cW + K*164
	bx = b + 252
	if bx == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	by = bg
	e = d
	t = K
	x = I
	bz = 0
	goto j
F:
	L = ax << 1
	goto G
ap:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	da = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, _consts[95])) = da
	em = *(*int64)(unsafe.Add(a, _consts[96]))
	en = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, _consts[96])) = en
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = em
	eo = *(*int64)(unsafe.Add(a, _consts[97]))
	ep = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, _consts[97])) = ep
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eo
	db = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, _consts[98])) = db
	O = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if O == c9 {
		goto h
	}
	dc = 0
	bH = *(*int32)(unsafe.Add(a, _consts[25]))
	if bH == dc {
		goto h
	}
	if uint32(O) < uint32(bH) {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, _consts[26]))
	bI = int32(uint32(O) >> 5)
	bJ = dd + bI&134217472 + bI&224
	eq = *(*int64)(unsafe.Add(a, uint32(bJ)))
	er = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(O)>>4)))%64))&(er^-1) == 0 {
		goto h
	}
aq:
	de = *(*int32)(unsafe.Add(a, _consts[27]))
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(O)>>9)))) = uint8(df)
h:
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = et
	eu = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	Fn881(m, b+256, b+104, b+88)
	a = m.M
	goto e
ar:
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = t
	if c2 == c3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	ee = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	Fn530(m, b+272, b+56, b+40)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		ay = by
		goto m
	}
	goto e
a:
	c2 = Fn1877(m, e)
	a = m.M
	goto ar
L:
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 0
	ea = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = eb
	N = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if N == 0 {
		goto a
	}
	cY = 0
	bB = *(*int32)(unsafe.Add(a, _consts[25]))
	if bB == cY {
		goto a
	}
	if uint32(N) < uint32(bB) {
		goto at
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[26]))
	bC = int32(uint32(N) >> 5)
	bD = cZ + bC&134217472 + bC&224
	ec = *(*int64)(unsafe.Add(a, uint32(bD)))
	ed = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if ec&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(N)>>4)))%64))&(ed^-1) == 0 {
		goto a
	}
at:
	c0 = *(*int32)(unsafe.Add(a, _consts[27]))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(N)>>9)))) = uint8(c1)
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if c5 == 0 {
		goto au
	}
	aa = e
av:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	ei = *(*int64)(unsafe.Add(a, uint32(aa)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(aa)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	Fn1872(m, b+24, aa, b+8)
	a = m.M
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bE = 0
	A = Fn1874(m, 247, c6, bE)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+116))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bF = c8 + 168
	if bF == bE {
		goto aw
	}
	base.MemoryCopy(m, A, e, bF)
aw:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(A)+132)) = bG
	*(*int32)(unsafe.Add(a, uint32(A)+116)) = c7
	*(*int32)(unsafe.Add(a, uint32(A)+112)) = bG
	aa = A
	goto av
I:
	bK = int32(ew)
	m.G0 = ay
	bL = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	az = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = b + 252
	bN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bN == 0 {
		goto t
	}
	if bM == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(az)))
	if dh == bM {
		goto ax
	}
	aA = 0
ay:
	if aA != 0 {
		di = *(*int32)(unsafe.Add(a, uint32(b)+348))
		dj = *(*int32)(unsafe.Add(a, uint32(b)+344))
		dk = *(*int32)(unsafe.Add(a, uint32(b)+340))
		dl = *(*int32)(unsafe.Add(a, uint32(b)+336))
		dm = *(*int32)(unsafe.Add(a, uint32(b)+332))
		dn = *(*int32)(unsafe.Add(a, uint32(b)+328))
		do = *(*int32)(unsafe.Add(a, uint32(b)+324))
		i = dj
		B = ay
		h = dl
		aD = aA
		r = dn
		l = do
		o = dm
		j = dk
		k = di
		ae = bL
		goto w
	}
	Fn22(m, az, bL)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aA = bN
	goto ay
}
