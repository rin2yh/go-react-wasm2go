package p28

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p27"
	"math"
	"unsafe"
)

func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+496)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	Fn465(m, b+496)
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
	aE = Fn1000(m)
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
	Fn2092(m, b+464, b+264, 77568, 1054800)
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
	ao = 4680066845582032896
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn608(m, b+432, b+216, 1159059753)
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
	Fn2092(m, b+416, b+200, 77608, 1086984)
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
	P = *(*int32)(unsafe.Add(a, _consts[1]))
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
	av = 4680066845582032896
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn608(m, b+480, b+72, 1159059753)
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
	Fn2092(m, b+336, b+56, 77608, 1087056)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1291(m, b+320, b+40, b+24, b+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = bc + -1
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
	I = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679768328175091712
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
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679767228663463936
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
		Fn1964(m, c+32, h)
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
	Fn1036(m, c+32, c)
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
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = s + r
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN != N {
		goto P
	}
	if am == 195 {
		goto Q
	}
	aO = Fn2073(m, L, r, N)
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
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[2])) = V
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if U < a1 {
		Z = V
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = p
	a2 = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	X = o
R:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = Fn461(m, a4, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = Y
	if Y != 0 {
		goto V
	}
	Fn1119(m)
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
		Fn1964(m, d+32, i)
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
	Fn1036(m, d+32, d)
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
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = w + v
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if aX != T {
		goto W
	}
	if as == 195 {
		goto X
	}
	aY = Fn2073(m, S, v, T)
	a = m.M
	n = aY
	goto e
W:
	n = aW
	goto e
X:
	bJ = *(*int64)(unsafe.Add(a, uint32(x+4)))
	bK = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	bL = *(*int64)(unsafe.Add(a, uint32(x+4)))
	bM = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	n = base.B2i32(bJ == bK) & base.B2i32(bL == bM)
	goto e
F:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto g
p:
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = be + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bY = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bf = 8
	bZ = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	Fn2092(m, b+480, b+152, 73456, 1087128)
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
	Fn2092(m, b+304, b+136, 73256, 1087200)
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
	Fn1291(m, b+288, b+120, b+104, b+88)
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
	Fn23(m, A, af)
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
func Fn245(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+832)) < 131073 {
		goto g
	}
	Fn465(m, b+832)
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
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	o = L + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2240)))
	p = *(*float64)(unsafe.Add(a, uint32(o)+2232))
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
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn1963(m, O, 6)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Q + R
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 192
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
	Fn242(m, b+736, b+48, l1, b+32, b+16, b)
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
	*(*uint8)(unsafe.Add(a, uint32(o)+2240)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(o)+2232)) = n
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	au = 0
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	if y == au {
		goto i
	}
	if uint32(l1) < uint32(y) {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	z = int32(uint32(l1) >> 5)
	A = av + z&134217472 + z&224
	bl = *(*int64)(unsafe.Add(a, uint32(A)))
	bm = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bm^-1) == 0 {
		goto i
	}
n:
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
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
	N = Fn2075(m, b+512, b+496)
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
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = Fn1963(m, T, 6)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	s = V + W
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 191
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
	Fn241(m, b+736, b+112, l1, b+96, b+80, b+64)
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
	Fn2092(m, b+768, b+480, 101232, 1145736)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	Fn2092(m, b+752, b+464, 101232, 1145808)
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
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = Fn1963(m, ab, 6)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	v = ad + ae
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 190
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
	Fn240(m, b+624, b+416, l1, b+400, b+384, b+368, b+352)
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
	Fn2092(m, b+720, b+336, 101232, 1146456)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn2092(m, b+704, b+320, 101232, 1146528)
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
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = Fn1963(m, ap, 6)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ar + as
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 194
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
	Fn244(m, b+624, b+272, l1, b+256, b+240, b+224, b+208)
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
	aa = Fn2075(m, b+448, b+432)
	a = m.M
	if aa == 0 {
		goto c
	}
	goto k
f:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	am = Fn1963(m, ak, 6)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	w = am + an
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(w))) = al + 193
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
	Fn243(m, b+624, b+192, l1, b+176, b+160, b+144, b+128)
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
	ai = Fn2087(m, b+304, b+288)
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
func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+480)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = j
	Fn465(m, b+480)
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[15]))))
	r = A * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	if uint32(av) <= uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))) = k + B
	aw = *(*int32)(unsafe.Add(a, _consts[18]))
	ax = 37
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(k)>>4)))) = uint8(ax)
	e = k
o:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az+e))) = l1
	l = e + 32
	C = 0
p:
	D = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aA + l
	*(*uint8)(unsafe.Add(a, uint32(E+-16))) = uint8(D)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(E+-24))) = ak
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aB + l
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(F+-8))) = ak
	G = C + 2
	if 2 != G {
		l = l + 32
		C = G
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aC+e)+4)) = 2
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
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
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	if H == aE {
		goto b
	}
	if uint32(e) < uint32(H) {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	I = int32(uint32(e) >> 5)
	J = aF + I&134217472 + I&224
	bu = *(*int64)(unsafe.Add(a, uint32(J)))
	bv = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if bu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bv^-1) == 0 {
		goto b
	}
q:
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(e)>>9)))) = uint8(aH)
b:
	aI = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if K < aJ {
		Q = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = g
	aK = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	O = h
r:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	P = Fn461(m, aM, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = P
	if P != 0 {
		goto v
	}
	Fn1119(m)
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
	Fn2092(m, b+464, b+168, 86712, 1234728)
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
	Fn2092(m, b+352, b+56, 87968, 1234872)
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
	Fn2092(m, b+416, b+40, 87968, 1234944)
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
	Fn333(m, b+336, a8, b+24, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
F:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = bb + -1
	goto g
n:
	ay = Fn1985(m, B, 37)
	a = m.M
	e = ay
	goto o
f:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	b0 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	aa = b + 448
	be = 2
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[15]))))
	u = ab * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	if uint32(bf) <= uint32(n) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))) = n + ac
	bg = *(*int32)(unsafe.Add(a, _consts[18]))
	bh = 7
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(n)>>4)))) = uint8(bh)
	o = n
I:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(o)
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn272(m, b+320, bl, b+280, b+264, b+248)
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
	Fn296(m, b+304, bn, b+232, b+216)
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
	Fn1219(m, b+464, b+200)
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
	Fn1012(m, b+464, b+184)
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
	Fn2092(m, b+448, b+120, 100760, 1234800)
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
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	if U == aW {
		goto c
	}
	if uint32(c) < uint32(U) {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	V = int32(uint32(c) >> 5)
	W = aX + V&134217472 + V&224
	bJ = *(*int64)(unsafe.Add(a, uint32(W)))
	bK = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if bJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bK^-1) == 0 {
		goto c
	}
L:
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn1983(m, 42, 73624)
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
	aT = Fn2087(m, b+152, b+136)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	X = Fn1963(m, a1, 6)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = X + a3
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 328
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
	Fn1315(m, b+384, b+104, b+88)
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
	Fn1313(m, b+368, b+72)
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
	bi = Fn1985(m, ac, 7)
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
	Fn23(m, v, ah)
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
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, k, l, g, n, L, N, o, O, P, p, d int32
	var Q, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int32
	var ae, af, ag, ah int32
	var f, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, e, az, h, t, aA, aB, i, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, u, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, v, a7, w, x, a8, a9 int64
	var y, z, A, B, C, ba, bb, bc, bd, be int64
	var D, c, bf, E, bg, F, bh, j, bi, G, bj, bk float64
	H = m.G0
	b = H - 4624
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+512)) < 131073 {
		goto d
	}
	Fn465(m, b+512)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	Fn2092(m, b+2576, b+368, 89920, 1114560)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l3))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = base.I32_trunc_sat_f64_u(D)
	g = k + l
	n = base.I32_wrap_i64(s)
	c = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	if n == 72 {
		goto n
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	Fn1299(m, b+480, b+352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if am == 1 {
		o = b + 480
		goto o
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	Fn773(m, b+2576, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = b + 2576
o:
	bf = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(c, base.F64_add(bf, float64(-1))) == 0 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	if base.B2i32(n&-129 == 67) == 0 {
		goto q
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	Fn688(m, b+2576, b+288, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
c:
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	Fn143(m, b+2576, l1, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
		aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
		bi = *(*float64)(unsafe.Add(a, uint32(l0)))
		G = base.F64_add(bi, float64(1))
		*(*float64)(unsafe.Add(a, uint32(b)+496)) = G
		c = G
		goto m
	}
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = c
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = u
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aW != u {
		goto r
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_lt(c, bj) != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4624
	return
p:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Fn1299(m, b+2576, b+256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(X)
	goto e
q:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	Fn1292(m, b+2576, b+320, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	E = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = E
	if base.F64_lt(c, base.F64_add(E, float64(-1))) == 0 {
		goto s
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(c)
t:
	if 2147483646 < uint32(d) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Q) <= uint32(d) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(R) <= uint32(d) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+S+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	j = base.F64_reinterpret_i64(e)
	i = 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
	goto c
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto v
	}
	p = 0
w:
	d = p
	goto t
v:
	p = -1
	goto w
i:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	Fn1292(m, b+464, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	Fn1086(m, b+2576, b+208, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	j = bh
	i = aB
	goto j
u:
	if e&4398046511104 == 0 {
		goto x
	}
	q = b + 2576
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	az = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	F = bg
	h = az
y:
	if base.I32_wrap_i64(h) != 0 {
		j = F
		i = h
		goto j
	}
	goto b
x:
	F = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	h = int64(uint64(e)>>43) & 255
	goto y
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn1292(m, b+2576, b+128, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	r = base.I32_wrap_i64(v)
	if r == 72 {
		goto z
	}
	if r == 0 {
		goto A
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	Fn718(m, b+2576, b+48, 304, b+32, 1114632, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	if 33030144 <= uint32(b+2576) {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+2576)) < 131073 {
		goto l
	}
	Fn465(m, b+2576)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn143(m, b+2560, l1, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	Z = Fn2087(m, b+160, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != -1 {
		goto g
	}
	goto f
A:
	Fn1983(m, 42, 72808)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bk = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bk))
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	Fn700(m, b+2576, b+96, b+80, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+688)) < 131073 {
		goto h
	}
	Fn465(m, b+688)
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[15]))))
	p = E * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if uint32(aw) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = i + F
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(i)>>4)))) = uint8(ay)
	d = i
l:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aA+d))) = l1
	G = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aB + d + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(G)
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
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
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	if I == aD {
		goto f
	}
	if uint32(d) < uint32(I) {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	J = int32(uint32(d) >> 5)
	K = aE + J&134217472 + J&224
	bg = *(*int64)(unsafe.Add(a, uint32(K)))
	bh = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bh^-1) == 0 {
		goto f
	}
m:
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>9)))) = uint8(aG)
f:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	Fn2092(m, b+672, b+496, 73776, 1068840)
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
	N = 73792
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
	Q = 73808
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
	Fn2092(m, b+656, b+400, 73776, 1069056)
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
	Fn1038(m, b+640, b+144, b+128, b+112)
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
	Fn2092(m, b+512, b+96, 73776, 1069632)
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
	ac = 73792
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
	af = 73808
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
	Fn1981(m, b)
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
	az = Fn1985(m, F, 37)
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
	Fn2092(m, b+624, b+32, 73824, 1069776)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	Fn1981(m, b+16)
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
	Fn2092(m, b+624, b+64, 4392, 1069704)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	D = b + 624
	goto i
j:
	Fn1983(m, 42, 73624)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1983(m, 42, 72808)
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
	Fn2092(m, b+656, b+432, 73824, 1068984)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	Fn1981(m, b+416)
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
	Fn2092(m, b+656, b+464, 4392, 1068912)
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
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = s + r
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aJ != O {
		goto y
	}
	if ai == 195 {
		goto z
	}
	aK = Fn2073(m, N, r, O)
	a = m.M
	e = aK
	goto b
y:
	e = aI
	goto b
z:
	bm = *(*int64)(unsafe.Add(a, uint32(t+4)))
	bn = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	bo = *(*int64)(unsafe.Add(a, uint32(t+5)))
	bp = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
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
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + u
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM != R {
		goto A
	}
	if aj == 195 {
		goto B
	}
	aN = Fn2073(m, Q, u, R)
	a = m.M
	f = aN
	goto c
A:
	f = aL
	goto c
B:
	bs = *(*int64)(unsafe.Add(a, uint32(w+4)))
	bt = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	bu = *(*int64)(unsafe.Add(a, uint32(w+4)))
	bv = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	f = base.B2i32(bs == bt) & base.B2i32(bu == bv)
	goto c
r:
	if q == 0 {
		goto x
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	al = 4679810659372761088
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	Fn718(m, b+640, b+384, 73776, b+368, 1069128, 1)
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
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = Fn1963(m, aT, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = X + aU
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y))) = W + 26
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(X)
	aV = 0
	Z = Fn1963(m, aV, 6)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1038(m, b+576, b+272, b+256, b+240)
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
	Fn2092(m, b+608, b+224, 31320, 1250064)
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
	Fn1298(m, b+640, b+208, b+192, b+176, b+160)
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
	Fn2092(m, b+560, b+352, 31320, 1250136)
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
	Fn1298(m, b+576, b+336, b+320, b+304, b+288)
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
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + x
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a2 != ad {
		goto E
	}
	if ap == 195 {
		goto F
	}
	a3 = Fn2073(m, ac, x, ad)
	a = m.M
	g = a3
	goto d
E:
	g = a1
	goto d
F:
	b7 = *(*int64)(unsafe.Add(a, uint32(z+4)))
	b8 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	b9 = *(*int64)(unsafe.Add(a, uint32(z+5)))
	ca = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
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
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = B + A
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a5 != ag {
		goto G
	}
	if aq == 195 {
		goto H
	}
	a6 = Fn2073(m, af, A, ag)
	a = m.M
	h = a6
	goto e
G:
	h = a4
	goto e
H:
	cd = *(*int64)(unsafe.Add(a, uint32(C+4)))
	ce = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	cf = *(*int64)(unsafe.Add(a, uint32(C+4)))
	cg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	h = base.B2i32(cd == ce) & base.B2i32(cf == cg)
	goto e
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aR, b, aS, aT, k, g, aU, aV, aW, G, H, x, l, aX, aY, aZ int32
	var a0, h, a1, I, n, J, K, a2, L, a3, y, N, O, a4, a5, P int32
	var a6, a7, a8, Q, R, S, z, o, a9, ba, bb, i, p, T, bc, U int32
	var bd, A, V, W, be, bf, X, bg, bh, bi, B, bj, bk, bl, q, bm int32
	var bn, bo, bp, bq, Y, Z, aa, C, r, br, bs, bt, j, s, ab, bu int32
	var ac, bv, D, ad, ae, bw, bx, af, by, bz, bA int32
	var c, ag, bB, bC, bD, ah, ai, bE, bF, bG, bH, aj, ak, al, am, an int64
	var t, ao, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ap, aq, ar int64
	var as, at, u, au, av, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, aw, b5, b6, ax, b7, b8, E, b9, ca, ay, az, cb, cc, cd, ce int64
	var cf, cg, ch, ci, aA, aB, cj, ck, cl, cm, cn, co, cp, cq, aC, aD int64
	var aE, aF, aG, v, aH, aI, aJ, aK, cr, cs, ct, cu, cv, w, cw, cx int64
	var cy, cz, cA, cB, aL int64
	var cC, cD, aM, d, cE, e, cF, cG, aN, aO, aP, aQ, F, f float64
	aR = m.G0
	b = aR - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+800)) < 131073 {
		goto h
	}
	Fn465(m, b+800)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	g = k + l2
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(g)+192)))
	cC = *(*float64)(unsafe.Add(a, uint32(g)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	bB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	Fn2092(m, b+768, b+512, 73096, 1070928)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aV != 7 {
		goto s
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(cD) == 0 {
		goto t
	}
s:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	Fn2092(m, b+656, b+496, 74560, 1071000)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ah
	aM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aM
	ai = ah & 4294967295
	if ai != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto i
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bF
	G = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[15]))))
	x = G * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	if uint32(aX) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = l + H
	aY = *(*int32)(unsafe.Add(a, _consts[18]))
	aZ = 72
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>4)))) = uint8(aZ)
	h = l
v:
	a1 = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	n = I + h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	J = h + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, I+J, int32(0), int32(32))
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bH
	K = b + 336
	d = *(*float64)(unsafe.Add(a, uint32(K)))
	aj = *(*int64)(unsafe.Add(a, uint32(K)+8))
	ak = aj + -1
	if 3 < uint64(ak) {
		goto c
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	al = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(al) {
		goto x
	}
	am = al
y:
	t = am
j:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	P = a5 + h
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	if t == 0 {
		goto z
	}
	ao = t
A:
	*(*int64)(unsafe.Add(a, uint32(P+a4)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(k+h))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(h)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if a6 == 0 {
		goto B
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	Fn718(m, b+736, b+320, 74560, b+304, 1071072, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA == 0 {
		goto C
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
D:
	m.G0 = b + 2848
	return
a:
	return
k:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	cw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	cy = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	Fn1291(m, b+656, b+32, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
l:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cv
	goto k
d:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	Z = 72
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[15]))))
	C = Y * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	if uint32(br) <= uint32(r) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))) = r + aa
	bs = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(r)>>4)))) = uint8(Z)
	j = r
F:
	s = k + j
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cq
	ab = b + 96
	f = *(*float64)(unsafe.Add(a, uint32(ab)))
	aC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto e
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	aE = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aE) {
		goto H
	}
	aF = aE
I:
	v = aF
m:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	af = bx + j
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	if v == 0 {
		goto J
	}
	aH = v
K:
	*(*int64)(unsafe.Add(a, uint32(af+bw)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(j)
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	cr = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	ct = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	Fn661(m, b+704, b+80, b+64, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto l
B:
	Fn1983(m, 42, 72808)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	cF = *(*float64)(unsafe.Add(a, uint32(g)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cF
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	cG = *(*float64)(unsafe.Add(a, uint32(g)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aw
	if aw != 6 {
		goto L
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	Fn572(m, b+608, b+208)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(ax+-1) {
		goto M
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto n
	}
	goto d
i:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	Fn1305(m, b+640, b+480, b+464)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bQ != 1 {
		goto b
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_ne(cE, float64(-1)) != 0 {
		goto b
	}
	if ai != 72 {
		goto N
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	R = 72
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[15]))))
	z = Q * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	if uint32(a9) <= uint32(o) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = o + S
	ba = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(o)>>4)))) = uint8(R)
	i = o
P:
	p = k + i
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	T = b + 384
	e = *(*float64)(unsafe.Add(a, uint32(T)))
	ap = *(*int64)(unsafe.Add(a, uint32(T)+8))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto f
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Q
	}
	ar = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ar) {
		goto R
	}
	as = ar
S:
	u = as
o:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	X = bf + i
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	if u == 0 {
		goto T
	}
	au = u
U:
	*(*int64)(unsafe.Add(a, uint32(X+be)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(i)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	bT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	Fn660(m, b+656, b+368, b+352)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
u:
	a0 = Fn1985(m, H, 72)
	a = m.M
	h = a0
	goto v
c:
	t = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
w:
	if base.F64_ge(d, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
V:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
W:
	t = base.I64_extend_i32_u(O) | -2212217395085312
	goto j
x:
	am = 9221120237041090560
	goto y
p:
	a2 = 0
	L = Fn1963(m, a2, 4)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	y = L + a3
	an = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(d, float64(0))
	if uint64(an) < 4294967296 {
		goto X
	}
	N = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	O = L
	goto W
X:
	N = 1
	goto Y
z:
	ao = -2243003720663040
	goto A
N:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bX
	Fn2092(m, b+704, b+448, 108416, 1250352)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	Fn1291(m, b+656, b+432, b+416, b+400)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
O:
	bb = Fn1985(m, S, R)
	a = m.M
	i = bb
	goto P
f:
	u = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto o
Q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
Z:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aa:
	u = base.I64_extend_i32_u(W) | -2212217395085312
	goto o
R:
	as = 9221120237041090560
	goto S
q:
	bc = 0
	U = Fn1963(m, bc, 4)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	A = U + bd
	at = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(e, float64(0))
	if uint64(at) < 4294967296 {
		goto ab
	}
	V = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	W = U
	goto aa
ab:
	V = 1
	goto ac
T:
	au = -2243003720663040
	goto U
L:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	Fn2092(m, b+672, b+288, 74576, 1250496)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	cj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	Fn1298(m, b+720, b+272, b+256, b+240, b+224)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto k
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	Fn2092(m, b+688, b+176, 74576, 1071648)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	Fn1298(m, b+704, b+160, b+144, b+128, b+112)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto l
M:
	if ax == 0 {
		goto d
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	B = b + 192
	E = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if E != 1 {
		goto ad
	}
	aP = *(*float64)(unsafe.Add(a, uint32(B)))
	aQ = float64(0)
	q = base.F64_gt(aP, aQ) | base.F64_lt(aP, aQ)
g:
	if q == 0 {
		goto d
	}
	goto n
ad:
	F = *(*float64)(unsafe.Add(a, uint32(B)))
	if E&-129 == 67 {
		bj = 0
		bk = *(*int32)(unsafe.Add(a, _consts[1]))
		bl = *(*int32)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(F))))
		q = base.B2i32(bl != bj)
		goto g
	}
	if E == 4 {
		q = base.F64_ne(F, float64(0))
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(F) != 0)
	goto g
E:
	bt = Fn1985(m, aa, Z)
	a = m.M
	j = bt
	goto F
e:
	v = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
G:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ae:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	ae = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
af:
	v = base.I64_extend_i32_u(ae) | -2212217395085312
	goto m
H:
	aF = 9221120237041090560
	goto I
r:
	bu = 0
	ac = Fn1963(m, bu, 4)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	D = ac + bv
	aG = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(f, float64(0))
	if uint64(aG) < 4294967296 {
		goto ag
	}
	ad = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ad
	ae = ac
	goto af
ag:
	ad = 1
	goto ah
J:
	aH = -2243003720663040
	goto K
C:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto D
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bd-(b+720)) < 131073 {
		goto j
	}
	Fn465(m, b+720)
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
	p = *(*int32)(unsafe.Add(a, _consts[1]))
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
	an = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[15]))))
	J = an * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	if uint32(bI) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16]))) = t + ao
	bJ = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn356(m, b+672, b+128, b+112, b+96, b+80)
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
	Fn742(m, b+544, b+64, b+48, b+32, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	Fn1981(m, b)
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
	Fn1086(m, b+672, b+416, 2)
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
	Fn1086(m, b+672, b+400, 2)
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
	Fn2092(m, b+688, b+368, 76600, 1079784)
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
	Fn2092(m, b+672, b+352, 76600, 1079856)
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
	Fn2092(m, b+672, b+336, 76600, 1079928)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	V = 72
	W = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[15]))))
	C = U * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	if uint32(bt) <= uint32(s) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))) = s + W
	bu = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn358(m, b+672, l1, b+272, b+256, b+240, b+224, b+208, b+192)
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
		bo = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bv = Fn1985(m, W, V)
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
	Y = Fn1963(m, bw, 4)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ad = Fn1963(m, bA, 4)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ai = Fn1963(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bK = Fn1985(m, ao, am)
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
	aq = Fn1963(m, bL, 4)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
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
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+656)) < 131073 {
		goto g
	}
	Fn465(m, b+656)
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
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	if P != d {
		goto k
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = Q
k:
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	if R != d {
		goto l
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = S
l:
	T = *(*int32)(unsafe.Add(a, _consts[29]))
	if T != d {
		goto m
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = U
m:
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if V != d {
		goto n
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = W
n:
	X = *(*int32)(unsafe.Add(a, _consts[33]))
	if X != d {
		goto o
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = Y
o:
	Z = *(*int32)(unsafe.Add(a, _consts[35]))
	if Z != d {
		goto p
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aa
p:
	ab = *(*int32)(unsafe.Add(a, _consts[37]))
	if ab != d {
		goto q
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = ac
q:
	ad = *(*int32)(unsafe.Add(a, _consts[39]))
	if ad != d {
		goto h
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = ae
h:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	Fn2092(m, b+624, b+384, 89896, 1138608)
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
	Fn651(m, b+608, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
r:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = 4680913469535420416
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	Fn888(m, b+592, b+336, b+320)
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
	Fn651(m, b+576, b+304, b+288)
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
	y = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	Fn888(m, b+560, b+272, b+256)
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
	ap = *(*int32)(unsafe.Add(a, _consts[25]))
	if ap != e {
		goto w
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = aq
w:
	ar = *(*int32)(unsafe.Add(a, _consts[27]))
	if ar != e {
		goto x
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = as
x:
	at = *(*int32)(unsafe.Add(a, _consts[29]))
	if at != e {
		goto y
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = au
y:
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	if av != e {
		goto z
	}
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = aw
z:
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	if ax != e {
		goto A
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ay
A:
	az = *(*int32)(unsafe.Add(a, _consts[35]))
	if az != e {
		goto B
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aA
B:
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	if aB != e {
		goto C
	}
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = aC
C:
	aD = *(*int32)(unsafe.Add(a, _consts[39]))
	if aD != e {
		goto j
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = aE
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
	Fn651(m, b+480, b+48, b+32)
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
	J = 4680913469535420416
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn888(m, l0, b+16, b)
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
	Fn602(m, l1, b+240, b+224)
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
	Fn1023(m, b+480, b+208, b+192)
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
	Fn651(m, b+480, b+176, b+160)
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
	D = 4679758432570441728
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	Fn888(m, b+480, b+144, b+128)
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
	Fn2068(m, b+480, b+80, b+64)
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
	Fn847(m, b+480, b+112, b+96)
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
func Fn579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, aj, ak, al, am, an, A, g, B, ao, ap, aq, ar, as, at, r int64
	var e, au, av, aw, ax, C, D, E, F, ay, az, G, H, aA, aB, I int64
	var J, aC, aD, aE, aF, aG, K, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, L, aU, aV, aW, N, aX, aY, aZ, a0, a1 int64
	var a2, b, a3, n, d, f, k, a4, a5, O, P, Q, a6, h, a7, a8 int32
	var R, S, s, o, a9, ba, bb, T, U, i, V, W, X, Y, bc, Z int32
	var aa, bd, ab, ac, be, bf, bg, ad, bh, bi, t, bj, bk, bl, u, bm int32
	var bn, ae, bo, bp, bq, p, v, w, x, af, ag, br, bs, y, z, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, j, bG, q, l, bH, ah, ai float64
	c = 0
	a2 = m.G0
	b = a2 - 560
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 != 72 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bE)
	f = n + d
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(d)
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a4 < k {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn658(m, b+544, b+352)
	a = m.M
	bF = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(bF, float64(0)) != 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn679(m, b+544, b+336)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto f
	}
	Q = base.I32_trunc_sat_f64_s(j)
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	h = 0
o:
	if uint32(h) < uint32(a6) {
		goto p
	}
	o = 0
e:
	if o&Q == 0 {
		goto c
	}
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 == 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ba != 0 {
		goto r
	}
q:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	U = Fn2058(m, d, k)
	a = m.M
	i = k + -1
	V = i << 3
	if V == 0 {
		goto s
	}
	W = 2147483647
	if uint32(U) < uint32(W) {
		goto t
	}
	X = W
u:
	Y = n + X
	base.MemoryCopy(m, Y, Y+8, V)
s:
	if d == 0 {
		goto b
	}
	bc = 0
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	if Z == bc {
		goto b
	}
	aa = int32(uint32(d) >> 4)
	if uint32(d) < uint32(Z) {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = int32(uint32(d) >> 5)
	ac = bd + ab&134217472 + ab&224
	aq = *(*int64)(unsafe.Add(a, uint32(ac)))
	ar = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(aa))%64))&(ar^-1) == 0 {
		goto w
	}
v:
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(d)>>9)))) = uint8(bf)
w:
	bg = *(*int32)(unsafe.Add(a, _consts[18]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bg+aa))))
	if ad == 72 {
		goto b
	}
	if ad == 246 {
		goto b
	}
	bh = 72
	bi = *(*int32)(unsafe.Add(a, _consts[41]))
	t = int32(uint32(d) >> 13)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+t))))
	switch bj + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	v = p + d
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(i) {
		y = p
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(i) {
		y = p
		goto g
	}
	if uint32(w) < uint32(x) {
		goto z
	}
	af = x
A:
	ag = (af - i) << 3
	if ag == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, p+br+i<<3, int32(0), ag)
B:
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	y = bs
g:
	*(*int32)(unsafe.Add(a, uint32(y+d))) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
h:
	m.G0 = b + 560
	return
i:
	Fn1983(m, 42, 5024)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto i
	}
	if r != 7 {
		goto C
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto i
	}
C:
	z = base.I32_wrap_i64(r)
	if uint32(z+-1) < 2 {
		goto j
	}
	if z == 195 {
		goto j
	}
	if z != 67 {
		goto D
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn1124(m, b+400, b+320, b+304, b+288)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
E:
	C = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	Fn695(m, b+544, b+272)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(q, float64(0)) != 0 {
		goto F
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn578(m, b+544, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
		*(*int64)(unsafe.Add(a, uint32(l0))) = G
		goto h
	}
a:
	return
f:
	if base.F64_lt(j, float64(0)) != 0 {
		goto G
	}
	O = 2147483647
H:
	if base.F64_ne(j, j) != 0 {
		goto I
	}
	P = O
J:
	Q = P
	goto n
G:
	O = -2147483648
	goto H
I:
	P = 0
	goto J
K:
	o = R
	goto e
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(uint32(h) < uint32(a7)) {
		o = 0
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int64)(unsafe.Add(a, uint32(n+a8+h<<3)))
	if base.B2i32(an == 0) != 0 {
		o = 0
		goto e
	}
	R = 1
	S = h + R
	if S < h {
		goto L
	}
	s = S
M:
	if s < k {
		h = s
		goto o
	}
	goto K
L:
	s = 2147483647
	goto M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+bb)))
	if g == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		T = b + 544
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
t:
	X = U
	goto u
k:
	bq = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(d)>>4)))) = uint8(bh)
	goto b
y:
	if d&8191 != 0 {
		goto b
	}
	goto k
x:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[42]))
	u = bl + t*12
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if bm&8 == bk {
		ae = t
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ae = bn
N:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bp = base.I32_rem_u_s(d-ae<<13, bo)
	if bp == 0 {
		goto k
	}
	goto b
z:
	af = w
	goto A
D:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	goto E
F:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	Fn648(m, b+480, b+256, b+240)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if base.F64_gt(q, float64(1)) == 0 {
		goto O
	}
	l = float64(1)
P:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	Fn698(m, b+544, b+224, b+208)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_add(l, float64(-1))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	bH = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bH, float64(0)) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = l
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn648(m, b+416, b+160, b+144)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn699(m, b+544, b+128, b+112, b+96)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
l:
	ah = base.F64_add(l, float64(1))
	if base.F64_lt(ah, q) != 0 {
		l = ah
		goto P
	}
O:
	ai = base.F64_add(q, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ai
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn791(m, b+544, b+80, b+64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ai
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	Fn578(m, b+544, b+48, b+32)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto h
Q:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn791(m, b+544, b+192, b+176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn658(m, b+448, b+304)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bI, float64(0)) != 0 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	Fn679(m, b+448, b+288)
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
	Y = Fn2058(m, c, h)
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
	ba = Fn2058(m, S, ad)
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
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	if ae == bb {
		goto b
	}
	af = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ae) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = int32(uint32(c) >> 5)
	ah = bc + ag&134217472 + ag&224
	aA = *(*int64)(unsafe.Add(a, uint32(ah)))
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(af))%64))&(aB^-1) == 0 {
		goto t
	}
s:
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(c)>>9)))) = uint8(be)
t:
	bf = *(*int32)(unsafe.Add(a, _consts[18]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bf+af))))
	if ai == 72 {
		goto b
	}
	if ai == 246 {
		goto b
	}
	bg = 72
	bh = *(*int32)(unsafe.Add(a, _consts[41]))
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
	q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	br = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1983(m, 42, 5024)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1983(m, 42, 39768)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1983(m, 45, 39816)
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
	Fn1124(m, b+336, b+272, b+256, b+240)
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
	Fn695(m, b+448, b+224)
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
	Fn698(m, b+448, b+208, b+192)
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
	Fn648(m, b+352, b+144, b+128)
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
	Fn699(m, b+448, b+112, b+96, b+80)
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
	Fn699(m, b+448, b+64, b+48, b+32)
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
	Fn578(m, b+448, b+16, b)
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
	bp = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(c)>>4)))) = uint8(bg)
	goto b
v:
	if c&8191 != 0 {
		goto b
	}
	goto k
u:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn791(m, b+448, b+176, b+160)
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
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, D, q, E, F, al, am, an, d, ao, ap, aq, ar, G, H, as int64
	var at, r, I, J, au, av, aw, e, ax, ay, az, aA, K, aB, L, aC int64
	var aD, N, aE, aF, aG, aH, aI, aJ, aK, aL, aM, O, aN, aO, s, h int64
	var P, aP, aQ, aR, aS, aT, aU, aV, t, c, aW, u, Q, R, aX, aY int64
	var aZ, f, a0, a1, a2, a3, S, T, a4, a5, a6, a7, a8, a9, U, ba int64
	var bb, v int64
	var bc, b, V, bd, W, be, bf, bg, X, bh, bi, bj, bk, w, bl, bm int32
	var bn, i, bo, Y, bp, bq, br, Z, bs, bt, bu, aa, bv, bw, ab, bx int32
	var x, by, bz, bA, j int32
	var y, bB, k, z, bC, l, ac, ad, ae, af, A, bD, n, bE, bF, ag float64
	var B, bG, o, p, ah, ai, aj, ak, C float64
	g = 0
	bc = m.G0
	b = bc - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = base.I32_wrap_i64(D)
	if V != 33 {
		goto r
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(q) != 7 {
		d = q
		k = y
		goto g
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		d = q
		k = y
		goto g
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	F = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn651(m, b+464, b+64, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+464))
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	d = an
	k = bB
g:
	W = base.I32_wrap_i64(d)
	if W != 5 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = k
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn810(m, l0, b+16, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	m.G0 = b + 496
	return
r:
	if 11 < uint32(V+-80) {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(r) != 7 {
		l = z
		e = r
		goto j
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		l = z
		e = r
		goto j
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	J = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	Fn651(m, b+464, b+368, b+352)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	l = bC
	e = aw
j:
	X = base.I32_wrap_i64(e)
	if X != 5 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = l
k:
	K = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	if K&4294967167 == 67 {
		goto u
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
v:
	N = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	if base.I32_wrap_i64(N) != 1 {
		goto i
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn607(m, l0, b+96, b+80)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		goto b
	}
a:
	return
s:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = k
	if W&-129 == 67 {
		ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
		goto h
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn566(m, b+464, b+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto h
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	Fn677(m, b+400, b+304, b+288)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(O+-1) {
		goto w
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto l
	}
m:
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	h = D
	n = bD
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
	Y = base.I32_wrap_i64(P)
	if Y == 7 {
		goto n
	}
	if Y != 33 {
		goto x
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	Fn655(m, b+464, b+256)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+464))
	t = aS
	ag = bE
y:
	if base.I32_wrap_i64(t) == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ag
z:
	c = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aW
	if base.I32_wrap_i64(c) != 33 {
		goto A
	}
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(u) != 7 {
		f = u
		o = B
		goto p
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		f = u
		o = B
		goto p
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	R = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	Fn651(m, b+464, b+176, b+160)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	f = aZ
	o = bG
p:
	aa = base.I32_wrap_i64(f)
	if aa != 5 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = o
q:
	S = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn810(m, l0, b+128, b+112)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = l
	if X&-129 == 67 {
		ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = ay
		goto k
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	Fn566(m, b+464, b+336)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto k
u:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	Fn606(m, b+480, b+320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto v
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
w:
	if O == 0 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	w = b + 272
	s = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if s != 1 {
		goto C
	}
	ae = *(*float64)(unsafe.Add(a, uint32(w)))
	af = float64(0)
	i = base.F64_gt(ae, af) | base.F64_lt(ae, af)
d:
	if i == 0 {
		goto m
	}
	goto l
C:
	A = *(*float64)(unsafe.Add(a, uint32(w)))
	if s&-129 == 67 {
		bl = 0
		bm = *(*int32)(unsafe.Add(a, _consts[1]))
		bn = *(*int32)(unsafe.Add(a, uint32(bm+base.I32_trunc_sat_f64_u(A))))
		i = base.B2i32(bn != bl)
		goto d
	}
	if s == 4 {
		i = base.F64_ne(A, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
o:
	Fn1030(m, b+480, base.I32_wrap_i64(h))
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto z
n:
	bF = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Z = bo + base.I32_trunc_sat_f64_u(bF)
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	t = aV
	ag = base.F64_convert_i32_s(bs)
	goto y
x:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	Fn653(m, b+480, b+240)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if br != 7 {
		goto o
	}
	goto n
A:
	if c == 0 {
		goto e
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = base.I32_trunc_sat_f64_u(p)
	if ab == base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	if base.B2i32(c == 7)&base.B2i32(ab == 0) != 0 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	Fn677(m, b+384, b+224, b+208)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(U+-1) {
		goto E
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		h = c
		n = p
		goto c
	}
F:
	goto D
B:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = o
	if aa&-129 == 67 {
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
		goto q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	Fn566(m, b+464, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto q
E:
	if U == 0 {
		h = c
		n = p
		goto c
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	x = b + 192
	v = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if v != 1 {
		goto G
	}
	aj = *(*float64)(unsafe.Add(a, uint32(x)))
	ak = float64(0)
	j = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
f:
	if j == 0 {
		h = c
		n = p
		goto c
	}
	goto F
G:
	C = *(*float64)(unsafe.Add(a, uint32(x)))
	if v&-129 == 67 {
		by = 0
		bz = *(*int32)(unsafe.Add(a, _consts[1]))
		bA = *(*int32)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(C))))
		j = base.B2i32(bA != by)
		goto f
	}
	if v == 4 {
		j = base.F64_ne(C, float64(0))
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(C) != 0)
	goto f
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bw = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn712(m, b+272, b)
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
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	if aM == bA {
		goto b
	}
	aN = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aM) {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = int32(uint32(e) >> 5)
	aP = bB + aO&134217472 + aO&224
	b1 = *(*int64)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(aN))%64))&(b2^-1) == 0 {
		goto y
	}
x:
	bC = *(*int32)(unsafe.Add(a, _consts[13]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(e)>>9)))) = uint8(bD)
y:
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aN))))
	if aQ == 7 {
		goto b
	}
	if aQ == 246 {
		goto b
	}
	bF = 7
	bG = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn2072(m, b+272, b+112)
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
	Fn665(m, l0, b+96, b+80, b+64, l3)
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
	a8 = Fn2075(m, b+144, b+128)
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
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bk = Fn2075(m, b+176, b+160)
	a = m.M
	if bk != 0 {
		i = J
		goto c
	}
W:
	ao = o + 1
	goto T
h:
	bb = Fn1972(m, r)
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
	bn = *(*int32)(unsafe.Add(a, _consts[43]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[43]))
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
	aB = Fn1179(m, ay, z, l3)
	a = m.M
	if aB == 0 {
		d = av
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[43]))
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
	bv = Fn2075(m, b+224, b+208)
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
	bO = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(e)>>4)))) = uint8(bF)
	goto b
A:
	if e&8191 != 0 {
		goto b
	}
	goto k
z:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn805(m, l0, b+48, b+32, b+16, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		goto f
	}
D:
	return
}
func Fn634(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, T, aE, aF, aG, aH, aI, aJ, s, U, z, V, v, A, aK, aL int32
	var aM, aN, aO, aP, t, W, B, X, w, Y, aQ, e, aR, Z, aS, aT int32
	var aU, aV, aW, aX, aa, ab, ac, ad, x, C, D, E, aY, aZ, i, ae int32
	var F, af, ag, ah, a0, h, a1, a2, c, a3, a4, j, ai, G, aj, H int32
	var ak, a5, a6, k, al, I, am, a7, a8, l, an, J, ao, a9, ba, n int32
	var ap, K, bb, L, u, f, bc, bd, aq, y, be, bf, bg, bh, bi, bj int32
	var bk, ar, as, N, at, bl, bm, o, au, O, P, av, bn, bo, p, aw int32
	var Q, ax, bp, bq, q, ay, R, az, br, bs, r, aA, S, aB, aC, aD int32
	var d int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, g, bF, bG, bH float64
	_, _, _, _, _, _, _, _, _ = aE, aH, aK, aN, aS, aV, a1, bf, bi
	b = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 != 120 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, _consts[45]))
	if T <= b {
		z = -1
		goto d
	}
	bt = *(*float64)(unsafe.Add(a, _consts[46]))
	if base.F64_eq(bt, float64(0)) != 0 {
		goto s
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*float64)(unsafe.Add(a, _consts[47]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(bu)+b<<1)+4)))
	s = aG
t:
	U = s + -48
	if uint32(U) < 10 {
		v = U
		goto e
	}
	if 5 < uint32(s+-97) {
		z = s
		goto d
	}
	v = s + -87
e:
	A = b + 1
	if T <= A {
		B = -1
		goto f
	}
	bw = *(*float64)(unsafe.Add(a, _consts[46]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto u
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, _consts[47]))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL+base.I32_trunc_sat_f64_u(bx)+A<<1)+4)))
	t = aM
v:
	W = t + -48
	if uint32(W) < 10 {
		w = W
		goto g
	}
	if 5 < uint32(t+-97) {
		B = t
		goto f
	}
	w = t + -87
g:
	Y = -1
	if v < 0 {
		d = Y
		goto a
	}
	if w < 0 {
		d = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = b + 2
	return w + v<<4
a:
	return d
r:
	aQ = 0
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	aR = *(*int32)(unsafe.Add(a, _consts[48]))
	Z = aR & 144
	if Z == aQ {
		goto c
	}
	if e <= b {
		goto c
	}
	bz = *(*float64)(unsafe.Add(a, _consts[46]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto w
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*float64)(unsafe.Add(a, _consts[47]))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT+base.I32_trunc_sat_f64_u(bA)+b<<1)+4)))
	aa = aU
x:
	if aa != 123 {
		goto c
	}
	if b+1 < e {
		goto y
	}
	return -1
d:
	if uint32(z+-65) < 6 {
		goto z
	}
	V = -1
A:
	v = V
	goto e
s:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, _consts[47]))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(bv)+b)+4)))
	s = aJ
	goto t
z:
	V = z + -55
	goto A
f:
	if uint32(B+-65) < 6 {
		goto B
	}
	X = -1
C:
	w = X
	goto g
u:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	by = *(*float64)(unsafe.Add(a, _consts[47]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(by)+A)+4)))
	t = aP
	goto v
B:
	X = B + -55
	goto C
c:
	h = -1
	if e <= b {
		d = h
		goto a
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*float64)(unsafe.Add(a, _consts[47]))
	c = a2 + base.I32_trunc_sat_f64_u(bE)
	g = *(*float64)(unsafe.Add(a, _consts[46]))
	if base.F64_eq(g, float64(0)) != 0 {
		goto D
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+b<<1)+4)))
	j = a3
E:
	ai = j + -48
	if uint32(ai) < 10 {
		G = ai
		goto h
	}
	if 5 < uint32(j+-97) {
		goto F
	}
	G = j + -87
h:
	if e < b {
		goto G
	}
	aj = e
H:
	H = aj - b
	if H == 1 {
		d = h
		goto a
	}
	ak = b + 1
	if base.F64_ne(g, float64(0)) != 0 {
		goto I
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ak)+4)))
	k = a5
J:
	al = k + -48
	if uint32(al) < 10 {
		I = al
		goto i
	}
	if uint32(k+-97) < 6 {
		goto K
	}
	if uint32(k+-71) < 4294967290 {
		d = h
		goto a
	}
	I = k + -55
i:
	if H == 2 {
		d = h
		goto a
	}
	am = b + 2
	if base.F64_ne(g, float64(0)) != 0 {
		goto L
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+am)+4)))
	l = a7
M:
	an = l + -48
	if uint32(an) < 10 {
		J = an
		goto j
	}
	if uint32(l+-97) < 6 {
		goto N
	}
	if uint32(l+-71) < 4294967290 {
		d = h
		goto a
	}
	J = l + -55
j:
	if H == 3 {
		d = h
		goto a
	}
	ao = b + 3
	if base.F64_ne(g, float64(0)) != 0 {
		goto O
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ao)+4)))
	n = a9
P:
	ap = n + -48
	if uint32(ap) < 10 {
		K = ap
		goto k
	}
	if uint32(n+-97) < 6 {
		goto Q
	}
	if uint32(n+-71) < 4294967290 {
		d = h
		goto a
	}
	K = n + -55
k:
	bb = 0
	L = 4
	u = b + L
	*(*int32)(unsafe.Add(a, _consts[44])) = u
	f = K + (J+(G<<8+I<<(uint(L)%32)))<<(uint(L)%32)
	if Z == bb {
		d = f
		goto a
	}
	if f&-1024 != 55296 {
		d = f
		goto a
	}
	if e <= u {
		d = f
		goto a
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto R
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+u<<1)+4)))
	aq = bc
S:
	if aq != 92 {
		d = f
		goto a
	}
	y = b + 5
	if e <= y {
		d = f
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[45]))
	if be <= y {
		ar = -1
		goto l
	}
	bF = *(*float64)(unsafe.Add(a, _consts[46]))
	if base.F64_eq(bF, float64(0)) != 0 {
		goto T
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*float64)(unsafe.Add(a, _consts[47]))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+base.I32_trunc_sat_f64_u(bG)+y<<1)+4)))
	as = bh
U:
	if as != 117 {
		d = f
		goto a
	}
	N = b + 6
	*(*int32)(unsafe.Add(a, _consts[44])) = N
	at = e + -6
	if at == b {
		goto b
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto V
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<1)+4)))
	o = bl
W:
	au = o + -48
	if uint32(au) < 10 {
		O = au
		goto m
	}
	if 5 < uint32(o+-97) {
		goto X
	}
	O = o + -87
m:
	P = at - b
	if P == 1 {
		goto b
	}
	av = b + 7
	if base.F64_ne(g, float64(0)) != 0 {
		goto Y
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+av)+4)))
	p = bn
Z:
	aw = p + -48
	if uint32(aw) < 10 {
		Q = aw
		goto n
	}
	if uint32(p+-97) < 6 {
		goto aa
	}
	if uint32(p+-71) < 4294967290 {
		goto b
	}
	Q = p + -55
n:
	if P == 2 {
		goto b
	}
	ax = b + 8
	if base.F64_ne(g, float64(0)) != 0 {
		goto ab
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax)+4)))
	q = bp
ac:
	ay = q + -48
	if uint32(ay) < 10 {
		R = ay
		goto o
	}
	if uint32(q+-97) < 6 {
		goto ad
	}
	if uint32(q+-71) < 4294967290 {
		goto b
	}
	R = q + -55
o:
	if P == 3 {
		goto b
	}
	az = b + 9
	if base.F64_ne(g, float64(0)) != 0 {
		goto ae
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+az)+4)))
	r = br
af:
	aA = r + -48
	if uint32(aA) < 10 {
		S = aA
		goto p
	}
	if uint32(r+-97) < 6 {
		goto ag
	}
	if uint32(r+-71) < 4294967290 {
		goto b
	}
	S = r + -55
p:
	aB = 4
	aC = S + (R+(O<<8+Q<<(uint(aB)%32)))<<(uint(aB)%32)
	if uint32(aC+-57344) < 4294966272 {
		goto b
	}
	aD = 10
	*(*int32)(unsafe.Add(a, _consts[44])) = b + aD
	return f<<(uint(aD)%32) + aC + -56613888
w:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, _consts[47]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(bB)+b)+4)))
	aa = aX
	goto x
y:
	ab = 0
	bC = *(*float64)(unsafe.Add(a, _consts[47]))
	ac = base.I32_trunc_sat_f64_u(bC)
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*float64)(unsafe.Add(a, _consts[46]))
	x = ab
	C = ac + b<<1 + ad + 6
	D = ab
	E = -2 - b
ah:
	if base.F64_eq(bD, float64(0)) != 0 {
		goto ai
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	i = aY
aj:
	if i == 125 {
		goto ak
	}
	ae = i + -48
	if uint32(ae) < 10 {
		F = ae
		goto q
	}
	if 5 < uint32(i+-97) {
		goto al
	}
	F = i + -87
q:
	af = F + D<<4
	if af <= 1114111 {
		goto am
	}
	return -1
an:
	return -1
ak:
	if x != 0 {
		goto ao
	}
	return -1
ai:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac+b+ad+5+x))))
	i = aZ
	goto aj
al:
	if uint32(i+-71) < 4294967290 {
		goto an
	}
	F = i + -55
	goto q
am:
	ag = -1
	ah = x + 1
	if e+(b^-1) != ah {
		x = ah
		C = C + 2
		D = af
		E = E + ag
		goto ah
	}
	d = ag
	goto a
ao:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = a0 - E
	return D
D:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+b)+4)))
	j = a4
	goto E
F:
	if uint32(j+-71) < 4294967290 {
		d = h
		goto a
	}
	G = j + -55
	goto h
G:
	aj = b
	goto H
I:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak<<1)+4)))
	k = a6
	goto J
K:
	I = k + -87
	goto i
L:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+am<<1)+4)))
	l = a8
	goto M
N:
	J = l + -87
	goto j
O:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao<<1)+4)))
	n = ba
	goto P
Q:
	K = n + -87
	goto k
R:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+u)+4)))
	aq = bd
	goto S
l:
	as = ar
	goto U
T:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, _consts[47]))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(bH)+y)+4)))
	ar = bk
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[44])) = u
	d = f
	goto a
V:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+N)+4)))
	o = bm
	goto W
X:
	if uint32(o+-71) < 4294967290 {
		goto b
	}
	O = o + -55
	goto m
Y:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+av<<1)+4)))
	p = bo
	goto Z
aa:
	Q = p + -87
	goto n
ab:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+ax<<1)+4)))
	q = bq
	goto ac
ad:
	R = q + -87
	goto o
ae:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+az<<1)+4)))
	r = bs
	goto af
ag:
	S = r + -87
	goto p
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	V = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	Fn647(m, b+512, b+416, b+400)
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
	Fn1291(m, b+528, b+384, b+368, b+352)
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
	K = Fn2088(m, b+144, b+128)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn662(m, b+528, b+112, b+96, -1308455042)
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
	Fn1302(m, b+528, b+80, b+64)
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
	Fn1983(m, 42, 192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1983(m, 42, 152)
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
	H = Fn2088(m, b+304, b+288)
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
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn662(m, b+496, b+272, b+256, 1769632442)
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
	Fn1302(m, b+528, b+240, b+224)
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
	Fn771(m, l0, b+336, b+320)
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
	Fn662(m, b+496, b+208, b+192, -1308455042)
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
	Fn1302(m, b+528, b+176, b+160)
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
	Fn1983(m, 42, 192)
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
	Fn662(m, b+528, b+48, b+32, 1769632442)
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
	Fn1302(m, b+528, b+16, b)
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
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1182(m, b+624, b+400, b+384)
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
	Fn670(m, l0, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	m.G0 = b + 640
	return
f:
	Fn1983(m, 42, 50392)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1983(m, 42, 50232)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1983(m, 42, 7248)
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
	Fn1921(m, b+624, b+368, b+352, b+336, b+320, b+304)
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
	Fn664(m, b+512, b+288, b+272)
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
	Fn662(m, b+624, b+256, b+240, 378559351)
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
	Fn604(m, b+624, b+224, b+208)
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
	Fn604(m, b+592, b+192, b+176)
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
	Fn662(m, b+624, b+160, b+144, 1217607948)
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
	Fn662(m, b+496, b+128, b+112, 344506837)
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
	Fn597(m, b+624, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(a9, float64(0)) != 0 {
		goto b
	}
	Fn1983(m, 42, 50304)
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
	Fn662(m, b+624, b+64, b+48, -1892672149)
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
func Fn655(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	D = 4675791944373239808
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn1182(m, b+336, b+208, b+192)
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
	Fn655(m, b+304, b+16)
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
	Fn1983(m, 42, 50616)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1983(m, 42, 5720)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1983(m, 42, 50552)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1983(m, 42, 50480)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1983(m, 42, 5720)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1983(m, 42, 7248)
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
	Fn1291(m, b+336, b+176, b+160, b+144)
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
	Fn782(m, b+336, b+128)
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
	Fn1030(m, l0, w)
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
	Fn653(m, b+336, b)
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
	Fn655(m, b+304, b+80)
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
	Fn597(m, b+320, b+48, b+32)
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
	Fn653(m, b+320, b+96)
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
		a1 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1030(m, b+224, c)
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
	Fn653(m, b+336, b+64)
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
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, G, am, h, an, ao, H, ap, aq, r, ar, as, I, at, J, au int64
	var av, aw, ax, ay, e, K, az, aA, aB, aC, aD, aE, L, aF, aG, aH int64
	var aI, aJ, s, d, aK, aL, aM, aN, N, O, aO, aP, f, P, Q, R int64
	var aQ, aR, aS, aT, S, aU, aV, aW int64
	var aX, b, j, g, i, aY, T, l, aZ, a0, U, V, t, W, a1, u int32
	var a2, a3, a4, n, v, w, a5, X, Y, a6, Z, aa, a7, x, k, a8 int32
	var a9, ba, ab, y, ac, o, bb, ad, z, bc, bd, p, A, be, bf, bg int32
	var ae, bh, af, bi, bj, bk int32
	var bl, bm, q, ag, ah, ai, aj, B, bn, C, bo, bp, D, E, ak, F float64
	var al float64
	c = 0
	aX = m.G0
	b = aX - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = j + base.I32_trunc_sat_f64_u(bl)
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY != 72 {
		goto b
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(T)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	l = *(*int32)(unsafe.Add(a, uint32(j+T)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	Fn572(m, b+448, b+288)
	a = m.M
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	U = base.B2i32(-1 < l) & base.B2i32(a0 == aZ)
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
	Fn653(m, b+432, b+240)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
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
	bn = *(*float64)(unsafe.Add(a, uint32(b)+416))
	X = w
	Y = base.I32_trunc_sat_f64_u(bn)
p:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j+Y)+4)))
	Z = X
	aa = (a6 ^ -1) & 1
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
	Fn578(m, b+448, b+80, b+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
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
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a8) <= uint32(k) {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a9) <= uint32(k) {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(x+ba)))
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
	bo = *(*float64)(unsafe.Add(a, uint32(b)+384))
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
	Fn2059(m, base.I32_trunc_sat_f64_u(bo), o, b)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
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
	Fn1983(m, 42, 5024)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1983(m, 42, 5248)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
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
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bp) == 0 {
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
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	Fn1124(m, b+416, b+224, b+208, b+192)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
D:
	N = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Fn695(m, b+448, b+176)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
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
	aO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = E
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(be) <= uint32(p) {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bf) <= uint32(p) {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(A+bg)))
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
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	ak = base.F64_add(E, float64(1))
	Fn699(m, b+448, b+160, b+144, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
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
	aU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	Fn578(m, b+448, b+112, b+96)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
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
	Fn782(m, b+448, b+272)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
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
		a2 = 0
		a3 = *(*int32)(unsafe.Add(a, _consts[1]))
		a4 = *(*int32)(unsafe.Add(a, uint32(a3+base.I32_trunc_sat_f64_u(B))))
		n = base.B2i32(a4 != a2)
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
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn650(m, b+352, b+48, b+32, b+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto y
C:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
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
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, i, u, A, B, ax, ay, C, az, D, E, v, j, aA, aB int32
	var aC, aD, k, aE, aF, l, F, G, H, aG, aH, aI, aJ, aK, aL, I int32
	var n, aM, aN, aO, J, o, K, L, N, O, aP, P, p, aQ, q, Q int32
	var aR, r, R, e, S, T, f, w, aS, x, y, aT, U, V, W, aU int32
	var X, Y, aV, aW, aX, aY, aZ int32
	var a0, Z, aa, a1, a2, a3, g, a4, a5, d, h, a6, s, t, c, ab float64
	var z, ac float64
	var ad, ae, a7, a8, a9, ba, af, bb, bc, bd, be, ag, ah, ai, bf, bg int64
	var bh, aj, ak, al, am, bi, bj, an, ao, ap, aq, bk, bl, ar, as, at int64
	var au, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, av int64
	aw = m.G0
	b = aw - 640
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&-129 == 67 {
		goto e
	}
	if i < 6 {
		goto e
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(a0)
	if base.B2i32(i == 7)&base.B2i32(u == 0) != 0 {
		goto e
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae != 1 {
		goto p
	}
	if ad != 1 {
		goto c
	}
	if base.F64_eq(Z, aa) != 0 {
		goto f
	}
c:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if af == 0 {
		goto h
	}
	if af != 7 {
		goto q
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto h
	}
q:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	Fn677(m, b+624, b+448, b+432)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(a2, float64(0)) != 0 {
		goto r
	}
	C = b + 608
	az = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[15]))))
	v = D * 12
	j = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	if uint32(aA) <= uint32(j) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = j + E
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(j)>>4)))) = uint8(aC)
	k = j
t:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(k)
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	l = aF + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(az)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	F = k + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto u
	}
	H = G
v:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a3))
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	ah = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	Fn665(m, b+608, b+224, b+208, b+192, 344506837)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aj = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	Fn665(m, b+608, b+176, b+160, b+144, 1217607948)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	an = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	Fn665(m, b+608, b+128, b+112, b+96, -2091850227)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ar = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn665(m, b+608, b+80, b+64, b+48, 378559351)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn663(m, b+608, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 640
	return
f:
	Fn1983(m, 42, 48896)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1983(m, 42, 39504)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1983(m, 42, 48864)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	A = base.I32_wrap_i64(ad)
	B = base.I32_wrap_i64(ae)
	if B&-129 != 67 {
		goto w
	}
	if A&-129 == 67 {
		goto x
	}
w:
	if B != A {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Z) != base.I32_trunc_sat_f64_u(aa) {
		goto c
	}
	goto f
x:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	ax = Fn2075(m, b+480, b+464)
	a = m.M
	if ax != 0 {
		goto f
	}
	goto c
a:
	return
r:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL != 1 {
		goto y
	}
	switch i + -72 {
	case 0:
		goto z
	default:
	case 9:
		goto A
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn650(m, b+624, b+272, b+256, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
s:
	aD = Fn1985(m, E, 7)
	a = m.M
	k = aD
	goto t
u:
	H = F
	goto v
y:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	Fn650(m, b+624, b+416, b+400, b+384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
A:
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bC != 1 {
		goto B
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	d = a4
C:
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto i
	}
	o = base.I32_trunc_sat_f64_u(h)
D:
	if base.F64_ne(h, base.F64_convert_i32_u(o)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = K + u
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != -1 {
		W = N
		goto E
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	O = b + 352
	aP = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(O)))
	p = P + base.I32_trunc_sat_f64_u(a6)
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Q = aQ - q + P
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aR&2147483647 == 2147483646 {
		U = aP
		goto j
	}
	s = float64(0)
	r = *(*int32)(unsafe.Add(a, uint32(Q+-4)))
	if r < 0 {
		c = s
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < R {
		y = R
		goto k
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(O)+8))
	e = base.I32_wrap_i64(bJ)
	if 83 <= e {
		goto F
	}
	f = 1
g:
	w = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < w {
		goto G
	}
	if r < q {
		c = s
		goto d
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(r-q), base.F64_convert_i32_u(f)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto l
	}
	x = base.I32_trunc_sat_f64_s(t)
H:
	if x < 0 {
		c = s
		goto d
	}
	y = x
k:
	c = base.F64_convert_i32_u(y)
d:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	V = base.I32_trunc_sat_f64_s(c)
I:
	W = V
E:
	if uint32(W) <= uint32(o) {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
K:
	*(*uint8)(unsafe.Add(a, uint32(K+aU+o)+4)) = uint8(Y)
	goto b
z:
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto n
	}
	n = base.I32_trunc_sat_f64_u(g)
L:
	if 2147483646 < uint32(n) {
		goto o
	}
	if base.F64_ne(g, base.F64_convert_i32_u(n)) != 0 {
		goto o
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	Fn2059(m, u, n, b+288)
	a = m.M
	goto b
n:
	if base.F64_gt(g, float64(0)) != 0 {
		goto M
	}
	I = 0
N:
	n = I
	goto L
M:
	I = -1
	goto N
o:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	Fn650(m, b+624, b+336, b+320, b+304)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aN != 1 {
		goto O
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
P:
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	d = a5
	goto C
O:
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	Fn740(m, b+624, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto P
i:
	if base.F64_gt(h, float64(0)) != 0 {
		goto Q
	}
	J = 0
R:
	o = J
	goto D
Q:
	J = -1
	goto R
j:
	V = U
	goto I
F:
	if !(85 <= uint32(e)) {
		f = 2
		goto g
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto g
	}
	if e == 90 {
		goto S
	}
	S = 8
T:
	if e == 89 {
		goto U
	}
	T = S
V:
	f = T
	goto g
S:
	S = 4
	goto T
U:
	T = 2
	goto V
l:
	aS = Fn1972(m, t)
	a = m.M
	x = aS
	goto H
G:
	if w*f+q <= r {
		y = w
		goto k
	}
	c = s
	goto d
m:
	aT = Fn1972(m, c)
	a = m.M
	U = aT
	goto j
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		X = 0
		goto W
	}
	ab = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(z, float64(0)) != 0 {
		goto X
	}
	ac = z
Y:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
W:
	Y = X
	goto K
X:
	ac = base.F64_add(z, ab)
	goto Y
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, q, ax, ay, az, F, G, H, I, J, k, aA, p, f int32
	var aB, aC, aD, K, L, g, N, l, aE, aF, aG, O, aH, P, r, Q int32
	var aI, s, t, x, R, S, T, U, y, aJ, aK, aL, aM, z, V, aN int32
	var W, X, Y, Z, aO, aP, aQ, aa, aR int32
	var ab, aS, aT, aU, aV, ac, A, j, ad, aW, aX, aY, ae, af, aZ, a0 int64
	var a1, ag, a2, a3, a4, a5, c, ah, a6, a7, a8, a9, ba, bb, u, ai int64
	var bc, B, bd, be, bf, bg, C, aj, ak, al, am int64
	var bh, bi, n, v, an, ao, e, ap, o, bj, aq, ar, D, E, as, at float64
	var w, h, bk, d, bl, bm, bn, au, i float64
	av = m.G0
	b = av - 336
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw != 0 {
		goto t
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3))) = ab
t:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	q = Fn721(m, b+240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if q != 0 {
		goto u
	}
	i = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 336
	return
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay != 1 {
		goto v
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = bh
w:
	v = float64(0)
	if base.F64_gt(n, v)|base.F64_lt(n, v) != 1 {
		e = v
		goto h
	}
	if base.F64_ne(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	e = n
h:
	ap = base.F64_convert_i32_u(q)
	if base.F64_ge(e, ap) != 0 {
		i = v
		goto a
	}
	if base.F64_ge(e, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto z
	}
	k = base.I32_trunc_sat_f64_s(e)
d:
	aA = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = p + base.I32_trunc_sat_f64_u(bj)
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(aB-aC+p+-4)))
	if aD < aA {
		goto A
	}
	aq = float64(0)
	if q <= k {
		i = aq
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = base.I32_wrap_i64(ac)
	g = k
B:
	switch K + -67 {
	case 0:
		goto l
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto C
	case 5:
		goto D
	case 14:
		goto E
	default:
	}
	if K == 195 {
		goto l
	}
C:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(g)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn647(m, b+320, b+144, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
i:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = bk
	c = a5
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	if c != 1 {
		goto F
	}
	if ac != 1 {
		goto m
	}
	if base.F64_ne(d, ar) != 0 {
		goto m
	}
	i = float64(1)
	goto a
c:
	return
v:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	Fn740(m, b+320, b+224)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = bi
	goto w
x:
	an = float64(0)
	ao = base.F64_trunc(n)
	if base.F64_eq(ao, an) != 0 {
		e = an
		goto h
	}
	e = ao
	goto h
y:
	H = 0
	o = base.F64_add(e, ap)
	if base.F64_gt(o, float64(0)) == H {
		k = H
		goto d
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto G
	}
	k = base.I32_trunc_sat_f64_s(o)
	goto d
z:
	if base.F64_lt(e, float64(0)) != 0 {
		goto H
	}
	F = 2147483647
I:
	if base.F64_ne(e, e) != 0 {
		goto J
	}
	G = F
K:
	k = G
	goto d
H:
	F = -2147483648
	goto I
J:
	G = 0
	goto K
G:
	if base.F64_lt(o, float64(0)) != 0 {
		goto L
	}
	I = 2147483647
M:
	if base.F64_ne(o, o) != 0 {
		goto N
	}
	J = I
O:
	k = J
	goto d
L:
	I = -2147483648
	goto M
N:
	J = 0
	goto O
A:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aR|base.I32_trunc_sat_f64_u(bn) != 0 {
		goto P
	}
	au = float64(1)
Q:
	i = au
	goto a
l:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(g)
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	Fn688(m, b+320, b+208, b+192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	goto i
E:
	as = base.F64_convert_i32_s(g)
	if -1 < g {
		r = g
		goto R
	}
	if base.F64_gt(as, float64(0)) != 0 {
		goto S
	}
	P = 0
T:
	r = P
R:
	at = float64(0)
	ae = 0
	if base.F64_ne(as, base.F64_convert_i32_u(r)) != 0 {
		d = at
		c = ae
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q != -1 {
		y = Q
		goto n
	}
	w = float64(0)
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(p+(aI-s)+-4)))
	if t < 0 {
		h = w
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < x {
		goto U
	}
	if t < s {
		h = w
		goto e
	}
	R = t - s
	if 0 <= R {
		S = R
		goto o
	}
	h = w
e:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(h)
n:
	if uint32(y) <= uint32(r) {
		d = at
		c = ae
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p+aJ+r)+4)))
	d = base.F64_convert_i32_u(aK)
	c = 1
	goto b
D:
	D = base.F64_convert_i32_s(g)
	if -1 < g {
		l = g
		goto V
	}
	if base.F64_gt(D, float64(0)) != 0 {
		goto W
	}
	N = 0
X:
	l = N
V:
	if 2147483646 < uint32(l) {
		goto q
	}
	if base.F64_ne(D, base.F64_convert_i32_u(l)) != 0 {
		goto q
	}
	E = float64(0)
	A = 0
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aE) <= uint32(l) {
		d = E
		c = A
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aF) <= uint32(l) {
		d = E
		c = A
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int64)(unsafe.Add(a, uint32(p+aG+l<<3)))
	if j == 0 {
		d = E
		c = A
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto Y
	}
	d = base.F64_reinterpret_i64(j)
	c = 1
	goto b
W:
	N = -1
	goto X
q:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	Fn647(m, b+320, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	goto i
Y:
	if j&4398046511104 != 0 {
		O = b + 320
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	c = int64(uint64(j)>>43) & 255
	goto b
S:
	P = -1
	goto T
o:
	h = base.F64_convert_i32_u(S)
	goto e
U:
	if t < x+s {
		h = w
		goto e
	}
	S = x
	goto o
p:
	if base.F64_lt(h, float64(0)) != 0 {
		goto Z
	}
	T = 2147483647
aa:
	if base.F64_ne(h, h) != 0 {
		goto ab
	}
	U = T
ac:
	y = U
	goto n
Z:
	T = -2147483648
	goto aa
ab:
	U = 0
	goto ac
f:
	aa = g + 1
	if q != aa {
		g = aa
		goto B
	}
	i = aq
	goto a
g:
	i = float64(1)
	goto a
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	aP = Fn2088(m, b+48, b+32)
	a = m.M
	if aP&-3 != 0 {
		goto f
	}
	if C&4294967295 != 1 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	aQ = Fn2088(m, b+16, b)
	a = m.M
	if aQ&-3 != 0 {
		goto f
	}
	goto g
r:
	Z = base.I32_wrap_i64(B)
	bm = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if Y != 67 {
		goto ad
	}
	if Z&-129 == 67 {
		goto ae
	}
ad:
	if X != Z {
		goto k
	}
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(bm) {
		goto k
	}
	goto g
s:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	W = base.I32_wrap_i64(c)
	X = W
	B = ai & 4294967295
	Y = W & -129
	goto r
m:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	if u != 1 {
		C = u
		goto j
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_ne(d, bl) != 0 {
		C = u
		goto j
	}
	goto g
F:
	z = base.I32_wrap_i64(c)
	V = z & -129
	if V != 67 {
		goto af
	}
	if L&-129 == 67 {
		goto ag
	}
af:
	if z == L {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	X = z
	B = ah & 4294967295
	Y = V
	goto r
ag:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	aN = Fn2075(m, b+112, b+96)
	a = m.M
	if aN == 0 {
		goto s
	}
	i = float64(1)
	goto a
ah:
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(ar) {
		goto s
	}
	i = float64(1)
	goto a
k:
	if base.I32_wrap_i64(c) != 1 {
		goto f
	}
	C = B
	goto j
ae:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	aO = Fn2075(m, b+80, b+64)
	a = m.M
	if aO != 0 {
		goto g
	}
	goto k
P:
	au = float64(0)
	goto Q
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, ao, b, q, i, k, ap, aq, F, ar, l, as, at, G, n, au int32
	var av, c, H, v, aw, ax, ay, I, az, o, w, aA, d, J, aB, K int32
	var x, aC, aD, aE, aF, aG, aH, aI, L, N, O, y, r, aJ, aK, aL int32
	var s, z, P, Q, R, aM, aN, aO, aP, A, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY int32
	var j, aZ, a0, S, e, T, a1, a2, f, a3, p, B, a4, a5, U, g int64
	var V, W, a6, a7, a8, a9, ba, X, h, Y, Z, aa, ab, ac, bb, bc int64
	var C, ad, ae, af, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ag, ah, ai, bA, bB int64
	var D, aj, bC, t, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS int64
	var bT, bU, u, E, bV, bW, bX, bY, bZ, ak, al, am float64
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
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = q + base.I32_trunc_sat_f64_u(bT)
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
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	if uint32(l) < 2 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(as) < 2 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+at)+8))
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
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	n = b + 592
	au = 0
	av = m.G0
	c = av - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*float64)(unsafe.Add(a, uint32(b+432)))
	v = H + base.I32_trunc_sat_f64_u(bV)
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if aw == au {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)+8))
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
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a6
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
	bW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bW, float64(0)) != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto u
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	o = b + 592
	w = b + 416
	aA = m.G0
	d = aA - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if J == 6 {
		goto v
	}
	if J != 33 {
		goto w
	}
	aB = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*float64)(unsafe.Add(a, uint32(w)))
	x = K + base.I32_trunc_sat_f64_u(bX)
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == aB {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+8))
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
	Fn1031(m, o, d)
	a = m.M
j:
	m.G0 = d + 48
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bZ, float64(0)) != 0 {
		goto z
	}
	ab = 4664867196839657472
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	Fn1182(m, b+592, b+400, b+384)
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
	L = 7
	N = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[15]))))
	y = N * 12
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	if uint32(aJ) <= uint32(r) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16]))) = r + O
	aK = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(r)>>4)))) = uint8(L)
	s = r
B:
	z = q + s
	*(*int64)(unsafe.Add(a, uint32(z))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	P = s + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto C
	}
	R = Q
D:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = R
	ae = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(s)
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	Fn662(m, b+512, b+288, b+272, 132808088)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn672(m, b+592, b+256, b+240)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	Fn1928(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	m.G0 = b + 608
	return
n:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+aq)))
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
	Fn1983(m, 42, 7424)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1983(m, 42, 7496)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1983(m, 42, 7424)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1983(m, 42, 7336)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1983(m, 42, 7296)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1983(m, 42, 7248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+592))
	u = bU
	p = a3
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
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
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
		Fn1964(m, c+32, g)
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
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	Fn1035(m, n, c)
	a = m.M
	goto i
u:
	ah = 4665016730421035008
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	bA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn1182(m, b+592, b+160, b+144)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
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
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	Fn1928(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = *(*float64)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(bY))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[53]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(aH)>>4) & 1)
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto j
y:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+4))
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
		Fn1964(m, d+32, h)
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
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	Fn1921(m, b+528, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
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
	aL = Fn1985(m, O, L)
	a = m.M
	s = aL
	goto B
C:
	R = P
	goto D
l:
	if aj != 6 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = am
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	bK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	Fn1921(m, b+528, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto f
}
func Fn902(m *base.Module) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	Z = *(*int32)(unsafe.Add(a, _consts[45]))
	if Z <= f {
		p = f
		i = -1
		goto e
	}
	bd = 0
	bY = *(*float64)(unsafe.Add(a, _consts[46]))
	bZ = *(*float64)(unsafe.Add(a, _consts[47]))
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
	G = Fn633(m, f, i, b+192)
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
	aQ = 4677613835140464640
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	ad = Fn633(m, ac, p, b+176)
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
	bg = Fn1099(m, ad, b+160)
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
	*(*int32)(unsafe.Add(a, _consts[44])) = v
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
	Fn893(m, b, b+128)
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
	Fn893(m, b, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if bm <= af {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+j)+uint32(_consts[55]))))
	J = bn
L:
	switch J + -59 {
	case 0, 2:
		goto c
	default:
	}
	bo = *(*int32)(unsafe.Add(a, _consts[45]))
	if bo <= q+j {
		K = -1
		goto i
	}
	bp = 0
	b0 = *(*float64)(unsafe.Add(a, _consts[47]))
	ai = base.I32_trunc_sat_f64_u(b0)
	b1 = *(*float64)(unsafe.Add(a, _consts[46]))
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
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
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
	bu = Fn2088(m, b+64, b+48)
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
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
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
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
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
	b2 = *(*float64)(unsafe.Add(a, _consts[56]))
	if base.F64_ne(b2, float64(0)) != 0 {
		goto U
	}
	Fn869(m, s)
	a = m.M
U:
	bA = 0
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	if P < 1 {
		R = O
		goto p
	}
	bB = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, _consts[56]))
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
	Fn863(m, s, 1)
	a = m.M
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*int32)(unsafe.Add(a, _consts[57]))
	b5 = *(*float64)(unsafe.Add(a, _consts[59]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[57]))
	aJ = bN + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = aJ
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
	bi = Fn633(m, f, p, b+112)
	a = m.M
	if bi == -1 {
		q = f
		goto f
	}
	bj = 0
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bk&128 == bj {
		goto H
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = 4665711621769789440
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	Fn893(m, b, b+96)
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
	Fn893(m, b, b+144)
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
	Fn893(m, b, b)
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
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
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
	bR = Fn2088(m, b+32, b+16)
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
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+uint32(_consts[60]))))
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
	bO = Fn1098(m, y)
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
	Fn863(m, s, 1)
	a = m.M
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[57]))
	b4 = *(*float64)(unsafe.Add(a, _consts[59]))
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
	bI = *(*int32)(unsafe.Add(a, _consts[57]))
	aD = bI + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = aD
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
func Fn961(m *base.Module) int32 {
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
	h = *(*int32)(unsafe.Add(b, _consts[61]))
	if h != 0 {
		p = h
		goto b
	}
	aj = *(*int32)(unsafe.Add(b, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[15]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[16])))
	ak = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[17])))
	if uint32(ak) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[16]))) = d + k
	al = *(*int32)(unsafe.Add(b, _consts[18]))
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
	*(*int32)(unsafe.Add(b, _consts[61])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(c)
	q = 4676905749652176896
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = q
	r = 4678922253977518080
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
	Fn949(m, a+912, a+576, a+560, a+544, a+528, 3)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = 4675756760001150976
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = w
	x = 4678920054954262528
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
	Fn946(m, a+912, a+512, a+496, a+480, 10)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = A
	B = 4678918955442634752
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
	Fn946(m, a+912, a+464, a+448, a+432, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = E
	F = 4678921154465890304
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
	Fn946(m, a+912, a+416, a+400, a+384, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = 4676906849163804672
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = I
	J = 4678916756419379200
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
	Fn946(m, a+912, a+368, a+352, a+336, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = 4676909048187060224
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = N
	O = 4678915656907751424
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
	Fn946(m, a+912, a+320, a+304, a+288, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = 4676838679442882560
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = R
	S = 4678917855931006976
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
	Fn946(m, a+912, a+272, a+256, a+240, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	U = 4676847475535904768
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = V
	W = 4678924453000773632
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
	Fn946(m, a+912, a+224, a+208, a+192, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Y = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Z
	aa = 4678923353489145856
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
	Fn946(m, a+912, a+176, a+160, a+144, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ac = 4678914557396123648
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	aU = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aV
	aW = *(*int64)(unsafe.Add(b, _consts[63]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aW
	aX = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aX
	Fn946(m, a+912, a+128, a+112, a+96, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = 4625196817309499392
	ax = *(*int32)(unsafe.Add(b, _consts[65]))
	if ax != 0 {
		goto g
	}
	ay = Fn960(m)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ae
	af = 4678802407210090496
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
	Fn946(m, a+912, a+80, a+64, a+48, 10)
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
	a4 = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a4
	a5 = *(*int64)(unsafe.Add(b, _consts[67]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a5
	Fn946(m, a+912, a+32, a+16, a, 2)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, _consts[61]))
	p = aC
b:
	m.G0 = a + 992
	return p
c:
	am = Fn1985(m, k, j)
	b = m.M
	c = am
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn963(m *base.Module) int32 {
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
	aa = *(*int32)(unsafe.Add(b, _consts[68]))
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[68])) = 1
	e = 4678803506721718272
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = f
	Fn653(m, a+1008, a+576)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g
	h = 4676479139140599808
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
	Fn715(m, a+944, a+560, a+544, a+528, 0)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 4676984914489376768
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
	Fn715(m, a+944, a+512, a+496, a+480, 0)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = 4676988213024260096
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
	Fn715(m, a+944, a+464, a+448, a+432, 0)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 4676991511559143424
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
	Fn715(m, a+944, a+416, a+400, a+384, 0)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 4676993710582398976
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
	Fn715(m, a+944, a+368, a+352, a+336, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 4676995909605654528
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
	Fn715(m, a+944, a+320, a+304, a+288, 0)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 4676999208140537856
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
	Fn715(m, a+944, a+272, a+256, a+240, 0)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = 4677002506675421184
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
	Fn715(m, a+944, a+224, a+208, a+192, 0)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = 4676486835721994240
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = N
	O = 4678968433465884672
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
	Fn715(m, a+944, a+176, a+160, a+144, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = 4677004705698676736
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = R
	S = 4678966234442629120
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
	Fn715(m, a+944, a+128, a+112, a+96, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	U = 4677006904721932288
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = V
	W = 4678967333954256896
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
	Fn715(m, a+944, a+80, a+64, a+48, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = 4644477853214179328
	an = Fn964(m)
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
	Fn715(m, a+944, a+32, a+16, a, 0)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = a + 1024
	return 62360
a:
	return 0
}
func Fn977(m *base.Module) int32 {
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
	h = *(*int32)(unsafe.Add(b, _consts[69]))
	if h != 0 {
		p = h
		goto b
	}
	af = *(*int32)(unsafe.Add(b, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[15]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[16])))
	ag = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[17])))
	if uint32(ag) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[16]))) = d + k
	ah = *(*int32)(unsafe.Add(b, _consts[18]))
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
	*(*int32)(unsafe.Add(b, _consts[69])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(c)
	q = 4676905749652176896
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = q
	r = 4679418133721645056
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
	Fn949(m, a+832, a+528, a+512, a+496, a+480, 3)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 4676847475535904768
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = w
	x = 4679419233233272832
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
	Fn946(m, a+832, a+464, a+448, a+432, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = 4675756760001150976
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = A
	B = 4679417583965831168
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
	Fn946(m, a+832, a+416, a+400, a+384, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 4674871653140791296
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = E
	F = 4679415384942575616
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
	Fn946(m, a+832, a+368, a+352, a+336, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = 4676906849163804672
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = I
	J = 4679416484454203392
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
	Fn946(m, a+832, a+320, a+304, a+288, 10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = 4676909048187060224
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = N
	O = 4679415934698389504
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
	Fn946(m, a+832, a+272, a+256, a+240, 10)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = 4676838679442882560
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = R
	S = 4679417034210017280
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
	Fn946(m, a+832, a+224, a+208, a+192, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = V
	W = 4679418683477458944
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
	Fn946(m, a+832, a+176, a+160, a+144, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Y = 4679414835186761728
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Y
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	aN = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aO
	aP = *(*int64)(unsafe.Add(b, _consts[63]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aQ
	Fn946(m, a+832, a+128, a+112, a+96, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 4625196817309499392
	as = *(*int32)(unsafe.Add(b, _consts[70]))
	if as != 0 {
		goto g
	}
	at = Fn976(m)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aa
	ab = 4678811203303112704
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
	Fn946(m, a+832, a+80, a+64, a+48, 10)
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
	aX = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[67]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aY
	Fn946(m, a+832, a+32, a+16, a, 2)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, _consts[69]))
	p = ax
b:
	m.G0 = a + 912
	return p
c:
	ai = Fn1985(m, k, j)
	b = m.M
	c = ai
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1983(m, 42, 31176)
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
	Fn1298(m, b+272, b+136, b+120, b+104, b+88)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = be + -1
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
	Fn1983(m, 42, 31216)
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
	T = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	U = 32
	V = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[15]))))
	D = T * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	if uint32(aN) <= uint32(t) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16]))) = t + V
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(t)>>4)))) = uint8(U)
	k = t
A:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	E = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn2061(m, E, 2)
	a = m.M
	w = aR + v
	bS = *(*float64)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = bS
	av = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+32)) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto B
	}
	Fn2012(m, v)
	a = m.M
B:
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	Y = 0
	G = Fn2053(m, Y, F)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[71]))
	aS = Fn2060(m, Z+F, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aS)
	A = 6
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	br = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = br
	Fn2059(m, G, Y, c+16)
	a = m.M
	aT = Fn2060(m, Z+3, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aT)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	bs = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bs
	Fn2059(m, G, 1, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(G)
	m.G0 = c + 48
	aU = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = aa + 1
	*(*int32)(unsafe.Add(a, _consts[2])) = ab
	bT = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ac = base.I32_trunc_sat_f64_u(bT)
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa < aV {
		ag = ab
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	aW = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	ae = r
C:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	af = Fn461(m, aY, ae*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = af
	if af != 0 {
		goto G
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aP = Fn1985(m, V, U)
	a = m.M
	k = aP
	goto A
l:
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = a5 + -1
	bv = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[7]))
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
	Fn1291(m, b+224, b+184, b+168, b+152)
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
	if base.I32_trunc_sat_f64_u(bU) == 62376 {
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
	Fn662(m, b+448, b+56, b+40, 132808088)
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
	Fn672(m, b+416, b+24, b+8)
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
		bg = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn23(m, N, ap)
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
func Fn1037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, a8, a9, ba, T, U, V, bb, bc, bd, W, X, Y, Z, be, aa int64
	var ab, ac, bf, ad, p, bg, ae, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var af, bq, ag, br, bs, bt, ah, ai int64
	var bu, b, c, z, bv, aj, A, ak, q, al, bw, am, an, B, C, bx int32
	var ao, D, e, ap, aq, ar, g, h, as, r, at, by, au, i, E, bz int32
	var av, bA, aw, ax, bB, ay, s, bC, F, G, t, az, aA, bD, u, H int32
	var v, bE, aB, j, aC, aD, bF, aE, aF, bG, aG, I, bH, bI, aH, J int32
	var aI, aJ, k, aK, bJ, bK, K, L, N, bL, aL, bM, l, bN, aM, aN int32
	var aO, aP, aQ, aR, aS, w, bO, O, P, bP, aT, aU, bQ, aV, aW, bR int32
	var aX, aY, bS, d, aZ, bT, bU, bV, a0, bW, x, Q, bX, bY, R, bZ int32
	var b0, S, b1, b2, a1, a2, a3, a4, a5, b3, a6 int32
	var b4, a7, b5, n, f, y, b6 float64
	o = 0
	bu = m.G0
	b = bu - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b4))))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	Fn653(m, b+336, b+240)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	aj = 2752
	A = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	ak = A + aj
	if A < 4 {
		B = aj
		C = 374761393
		goto j
	}
	q = 2756
	al = 374761393
k:
	bw = *(*int32)(unsafe.Add(a, uint32(c+q)))
	am = base.I32_rotl(bw*-1028477379+al, int32(17)) * 668265263
	an = q + 4
	if an <= ak {
		q = an
		al = am
		goto k
	}
	B = q + 0
	C = am
j:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if B == ak {
		D = C
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+B)+4))
	ao = -1
	D = base.I32_rotl(bx&int32(int64(ao<<(uint(A<<3)%32))^int64(ao))*-1028477379+C, int32(17)) * 668265263
l:
	e = 0
	ap = base.I32_trunc_sat_f64_u(a7)
	if ap == e {
		d = e
		goto a
	}
	aq = (int32(uint32(D)>>15) ^ D) * -2048144777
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
	aP = *(*int32)(unsafe.Add(a, _consts[43]))
	aQ = as * 24
	aR = aP + aQ
	aS = c + aR
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if 11 < uint32(w) {
		goto n
	}
	if w == 0 {
		d = aO
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	O = c + bO + 8
	P = 0
o:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if bP == g {
		goto p
	}
	aT = P + 1
	if w != aT {
		O = O + 12
		P = aT
		goto o
	}
	d = 0
a:
	if z == 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	if z < 1 {
		goto q
	}
	aZ = z
	y = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = y
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn1023(m, b+320, b+112, b+96)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = y
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn688(m, b+304, b+80, b+64)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn946(m, b+384, b+48, b+32, b+16, 4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		y = base.F64_add(y, float64(1))
		goto r
	}
q:
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	bq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	ag = af & 4294967295
	if ag == 7 {
		ah = ag
		goto s
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn653(m, b+384, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+392)))
	ah = bt
s:
	if base.I32_wrap_i64(ah) != 7 {
		goto b
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = c + base.I32_trunc_sat_f64_u(b6)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if Q != 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bX
u:
	if R < 1 {
		goto b
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[43]))
	S = bZ
v:
	if Q != 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a1 = 20
	a2 = c + b1
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+a1*S)))
	a4 = int32(uint32(a3)>>3) & 252
	a5 = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[72]))) = int32(int64(a5<<(uint(a3)%32)) | int64(b3))
	a6 = S + a5
	if R != a6 {
		S = a6
		goto v
	}
b:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 400
	return
c:
	return
m:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a7
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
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
	i = r
z:
	E = c + i
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if bz != g {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if av == 2752 {
		l = i
		goto d
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(E+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(av)
	U = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bA = Fn2075(m, b+176, b+160)
	a = m.M
	if bA != 0 {
		l = i
		goto d
	}
A:
	aw = i + 20
	if aw < au+r {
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
	bc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	ax = b + 384
	bB = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	s = ay + base.I32_trunc_sat_f64_u(b5)
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = ay + bC
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	t = G & 31
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = int32(1) << (uint(G) % 32)
	if aA < 16 {
		u = bB
		goto f
	}
	if 15 < uint32(t) {
		goto C
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(t) % 32))
D:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
	u = base.I32_trunc_sat_f64_s(n)
f:
	H = int32(int64(F) + int64(int32(20)<<(uint(G)%32)))
	if u == 0 {
		goto E
	}
	base.MemoryFill(m, H, int32(0), u)
E:
	if az < 1 {
		goto F
	}
	v = 0
G:
	bE = *(*int32)(unsafe.Add(a, uint32(F+v*20)))
	aB = bE
H:
	j = aB & int32(int64(int32(2)<<(uint(t)%32))+int64(int32(-1)))
	if aA < 32769 {
		goto I
	}
	aC = 2
	aD = H + int32(uint32(j)>>(uint(aC)%32))*20 + j<<(uint(aC)%32)&12
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bF != 0 {
		goto h
	}
	aE = v + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	I = aE
J:
	if I != az {
		v = I
		goto G
	}
F:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(ax))) = W
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = W
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bI = bH & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(bI)
B:
	aH = c + r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+19)))
	aI = int32(int64(aH) + int64(int32(20)<<(uint(J)%32)))
	aJ = g
K:
	k = aJ & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if int32(1)<<(uint(J)%32) < 32769 {
		goto L
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+int32(uint32(k)>>(uint(aK)%32))*20+k<<(uint(aK)%32)&12)))
	K = bJ
M:
	if K == 0 {
		d = e
		goto a
	}
	L = r + -20 + K*20
	N = c + L
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if bL != g {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aL == 2752 {
		l = L
		goto d
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(N)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aL)
	Y = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bM = Fn2075(m, b+208, b+192)
	a = m.M
	if bM != 0 {
		l = L
		goto d
	}
N:
	aJ = k + 1
	goto K
g:
	bD = Fn1972(m, n)
	a = m.M
	u = bD
	goto f
C:
	n = base.F64_convert_i32_s(int32(10) << (uint(t) % 32))
	goto D
O:
	aG = v + 1
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(aG)
	I = aG
	goto J
h:
	aB = j + 1
	goto H
I:
	aF = H + j>>3*20 + j<<1&14
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bG == 0 {
		goto O
	}
	goto h
L:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aI+k>>3*20+k<<1&14))))
	K = bK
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
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aY)
	ab = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bS = Fn2075(m, b+144, b+128)
	a = m.M
	if bS != 0 {
		goto b
	}
	d = 0
	goto a
p:
	aV = P + 1
	aW = aP
	goto i
n:
	aU = Fn1179(m, aR, w, g)
	a = m.M
	if aU == 0 {
		d = aO
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[43]))
	aV = aU
	aW = bQ
	goto i
t:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	R = bY
	goto u
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+b0+Q*24)+8))
	a1 = 12
	a2 = c + b2 + 8
	goto x
}
func Fn1098(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[73])) = bQ
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int32)(unsafe.Add(a, _consts[73])) = aB
	aC = aB
F:
	A = aC + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(aA+aC))))
	if fn < 0 {
		aC = A
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = A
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
	*(*int32)(unsafe.Add(a, _consts[73])) = aE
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
	*(*int32)(unsafe.Add(a, _consts[73])) = aI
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
	*(*int32)(unsafe.Add(a, _consts[73])) = aL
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
	*(*int32)(unsafe.Add(a, _consts[73])) = b4
	c = *(*int32)(unsafe.Add(a, _consts[57]))
	if e < 1 {
		C = c
		goto K
	}
	b5 = 0
	b6 = b5
	b7 = b5
L:
	b8 = 0
	fq = *(*int32)(unsafe.Add(a, _consts[73]))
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
	*(*int32)(unsafe.Add(a, _consts[73])) = aR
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
	*(*int32)(unsafe.Add(a, _consts[73])) = cg
	fs = *(*int32)(unsafe.Add(a, _consts[57]))
	ch = (fs + 1) << 3
	aU = *(*int32)(unsafe.Add(a, _consts[74]))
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
	fu = Fn1985(m, f, 0)
	a = m.M
	B = fu
a:
	ck = 2147483647
	if uint32(B) < uint32(ck) {
		goto U
	}
	aW = ck
V:
	e0 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(e0, float64(0)) != 0 {
		goto n
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[57]))
	cl = fD << 3
	if cl == fC {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cm+aW, cm+base.I32_trunc_sat_f64_u(e0), cl)
n:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	fE = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, _consts[74])) = f
O:
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[57]))
	hS = *(*float64)(unsafe.Add(a, _consts[59]))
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
	fI = *(*int32)(unsafe.Add(a, _consts[57]))
	aX = 1
	ct = fI + aX
	*(*int32)(unsafe.Add(a, _consts[57])) = ct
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
	hT = *(*float64)(unsafe.Add(a, _consts[56]))
	if base.F64_ne(hT, float64(0)) != 0 {
		goto Z
	}
	Fn869(m, D)
	a = m.M
Z:
	fK = 0
	aY = *(*int32)(unsafe.Add(a, _consts[57]))
	aZ = *(*int32)(unsafe.Add(a, _consts[58]))
	if aZ < 1 {
		a1 = aY
		goto o
	}
	fL = 0
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	hU = *(*float64)(unsafe.Add(a, _consts[56]))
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
	Fn863(m, D, 1)
	a = m.M
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	fV = *(*int32)(unsafe.Add(a, _consts[57]))
	hW = *(*float64)(unsafe.Add(a, _consts[59]))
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
	fX = *(*int32)(unsafe.Add(a, _consts[57]))
	cM = fX + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = cM
	a1 = cM
o:
	m.G0 = D + 16
	ab = a1 - aY
	fY = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[57]))
	if e < 1 {
		c4 = fY
		goto ah
	}
	fZ = 0
	hX = *(*float64)(unsafe.Add(a, _consts[59]))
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
	f1 = *(*int32)(unsafe.Add(a, _consts[57]))
	cQ = (f1 + 1) << 3
	a5 = *(*int32)(unsafe.Add(a, _consts[74]))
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
	f3 = Fn1985(m, g, 0)
	a = m.M
	G = f3
c:
	cT = 2147483647
	if uint32(G) < uint32(cT) {
		goto aq
	}
	a7 = cT
ar:
	e1 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(e1, float64(0)) != 0 {
		goto q
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[57]))
	cU = gc << 3
	if cU == gb {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cV+a7, cV+base.I32_trunc_sat_f64_u(e1), cU)
q:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	gd = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(a7)
	*(*int32)(unsafe.Add(a, _consts[74])) = g
ak:
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[57]))
	e2 = *(*float64)(unsafe.Add(a, _consts[59]))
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
	gh = *(*int32)(unsafe.Add(a, _consts[57]))
	c1 = gh + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = c1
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
	gj = *(*int32)(unsafe.Add(a, _consts[57]))
	c5 = (gj + 1) << 3
	ba = *(*int32)(unsafe.Add(a, _consts[74]))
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
	gl = Fn1985(m, h, 0)
	a = m.M
	H = gl
d:
	c8 = 2147483647
	if uint32(H) < uint32(c8) {
		goto aC
	}
	bc = c8
aD:
	e3 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(e3, float64(0)) != 0 {
		goto s
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[57]))
	c9 = gv << 3
	if c9 == gu {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, da+bc, da+base.I32_trunc_sat_f64_u(e3), c9)
s:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	gw = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(bc)
	*(*int32)(unsafe.Add(a, _consts[74])) = h
aw:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[57]))
	e4 = *(*float64)(unsafe.Add(a, _consts[59]))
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
	gA = *(*int32)(unsafe.Add(a, _consts[57]))
	df = gA + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = df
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
	gC = *(*int32)(unsafe.Add(a, _consts[57]))
	dj = (gC + 1) << 3
	bf = *(*int32)(unsafe.Add(a, _consts[74]))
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
	gE = Fn1985(m, i, 0)
	a = m.M
	J = gE
e:
	dm = 2147483647
	if uint32(J) < uint32(dm) {
		goto aP
	}
	bh = dm
aQ:
	e6 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(e6, float64(0)) != 0 {
		goto u
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[57]))
	dn = gN << 3
	if dn == gM {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, do+bh, do+base.I32_trunc_sat_f64_u(e6), dn)
u:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	gO = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(bh)
	*(*int32)(unsafe.Add(a, _consts[74])) = i
aJ:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[57]))
	e7 = *(*float64)(unsafe.Add(a, _consts[59]))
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
	gS = *(*int32)(unsafe.Add(a, _consts[57]))
	du = gS + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = du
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
	gU = *(*int32)(unsafe.Add(a, _consts[57]))
	dy = (gU + 1) << 3
	bk = *(*int32)(unsafe.Add(a, _consts[74]))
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
	gW = Fn1985(m, j, 0)
	a = m.M
	K = gW
f:
	dB = 2147483647
	if uint32(K) < uint32(dB) {
		goto a1
	}
	bm = dB
a2:
	e8 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto w
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[57]))
	dC = g5 << 3
	if dC == g4 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dD+bm, dD+base.I32_trunc_sat_f64_u(e8), dC)
w:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	g6 = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(bm)
	*(*int32)(unsafe.Add(a, _consts[74])) = j
aV:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[57]))
	e9 = *(*float64)(unsafe.Add(a, _consts[59]))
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
	ha = *(*int32)(unsafe.Add(a, _consts[57]))
	dI = ha + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = dI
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
	hw = *(*int32)(unsafe.Add(a, _consts[57]))
	ee = (hw + 1) << 3
	by = *(*int32)(unsafe.Add(a, _consts[74]))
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
	hy = Fn1985(m, n, 0)
	a = m.M
	N = hy
i:
	eh = 2147483647
	if uint32(N) < uint32(eh) {
		goto bi
	}
	bA = eh
bj:
	fc = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto y
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[57]))
	ei = hH << 3
	if ei == hG {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ej+bA, ej+base.I32_trunc_sat_f64_u(fc), ei)
y:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	hI = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(bA)
	*(*int32)(unsafe.Add(a, _consts[74])) = n
bc:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[57]))
	fd = *(*float64)(unsafe.Add(a, _consts[59]))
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
	hM = *(*int32)(unsafe.Add(a, _consts[57]))
	eo = hM + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = eo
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
	*(*int32)(unsafe.Add(a, _consts[57])) = bB
	if ar < 2 {
		goto bn
	}
	hN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	hY = *(*float64)(unsafe.Add(a, _consts[59]))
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
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	hZ = *(*float64)(unsafe.Add(a, _consts[59]))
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
	*(*int32)(unsafe.Add(a, _consts[57])) = bJ
	eZ = bJ - c
Y:
	m.G0 = b + 16
	return eZ
m:
	ft = Fn1972(m, P)
	a = m.M
	ci = ft
	goto R
P:
	P = base.F64_convert_i32_s(aU)
	goto Q
T:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[76]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[15]))))
	aV = cj * 12
	o = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[16])))
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[17])))
	if uint32(fv) <= uint32(o) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[16]))) = o + Y
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[18]))
	fy = 254
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(o)>>4)))) = uint8(fy)
	if Y == fw {
		B = o
		goto a
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fA+o, fz, Y)
	B = o
	goto a
bA:
	fB = Fn1985(m, Y, 0)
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
	Fn863(m, D, 1)
	a = m.M
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[57]))
	hV = *(*float64)(unsafe.Add(a, _consts[59]))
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
	fS = *(*int32)(unsafe.Add(a, _consts[57]))
	cG = fS + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = cG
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
	f2 = Fn1972(m, Q)
	a = m.M
	cR = f2
	goto an
al:
	Q = base.F64_convert_i32_s(a5)
	goto am
ap:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[76]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[15]))))
	a6 = cS * 12
	q = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[16])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17])))
	if uint32(f4) <= uint32(q) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[16]))) = q + ad
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[18]))
	f7 = 254
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(q)>>4)))) = uint8(f7)
	if ad == f5 {
		G = q
		goto c
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, f9+q, f8, ad)
	G = q
	goto c
bD:
	ga = Fn1985(m, ad, 0)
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
	gk = Fn1972(m, R)
	a = m.M
	c6 = gk
	goto az
ax:
	R = base.F64_convert_i32_s(ba)
	goto ay
aB:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[76]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[15]))))
	bb = c7 * 12
	r = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	gm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[17])))
	if uint32(gm) <= uint32(r) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16]))) = r + ae
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[18]))
	gq = 254
	*(*uint8)(unsafe.Add(a, uint32(gp+int32(uint32(r)>>4)))) = uint8(gq)
	if ae == gn {
		H = r
		goto d
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gs+r, gr, ae)
	H = r
	goto d
bE:
	gt = Fn1985(m, ae, 0)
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
	gD = Fn1972(m, S)
	a = m.M
	dk = gD
	goto aM
aK:
	S = base.F64_convert_i32_s(bf)
	goto aL
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[76]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[15]))))
	bg = dl * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	gF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[17])))
	if uint32(gF) <= uint32(s) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16]))) = s + ag
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[18]))
	gI = 254
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(s)>>4)))) = uint8(gI)
	if ag == gG {
		J = s
		goto e
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gK+s, gJ, ag)
	J = s
	goto e
bF:
	gL = Fn1985(m, ag, 0)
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
	gV = Fn1972(m, T)
	a = m.M
	dz = gV
	goto aY
aW:
	T = base.F64_convert_i32_s(bk)
	goto aX
a0:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[76]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[15]))))
	bl = dA * 12
	t = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[16])))
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[17])))
	if uint32(gX) <= uint32(t) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[16]))) = t + ah
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[18]))
	g0 = 254
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(t)>>4)))) = uint8(g0)
	if ah == gY {
		K = t
		goto f
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g2+t, g1, ah)
	K = t
	goto f
bG:
	g3 = Fn1985(m, ah, 0)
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
	hd = *(*int32)(unsafe.Add(a, _consts[57]))
	dS = (hd + 1) << 3
	br = *(*int32)(unsafe.Add(a, _consts[74]))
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
	hf = Fn1985(m, l, 0)
	a = m.M
	L = hf
j:
	dV = 2147483647
	if uint32(L) < uint32(dV) {
		goto bT
	}
	bt = dV
bU:
	fa = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto D
	}
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[57]))
	dW = ho << 3
	if dW == hn {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dX+bt, dX+base.I32_trunc_sat_f64_u(fa), dW)
D:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	hp = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(bt)
	*(*int32)(unsafe.Add(a, _consts[74])) = l
bN:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(b))) = fj
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[57]))
	fb = *(*float64)(unsafe.Add(a, _consts[59]))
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
	ht = *(*int32)(unsafe.Add(a, _consts[57]))
	d2 = ht + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = d2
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
	he = Fn1972(m, U)
	a = m.M
	dT = he
	goto bQ
bO:
	U = base.F64_convert_i32_s(br)
	goto bP
bS:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[76]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[15]))))
	bs = dU * 12
	u = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[16])))
	hg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[17])))
	if uint32(hg) <= uint32(u) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[16]))) = u + ak
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[18]))
	hj = 254
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(u)>>4)))) = uint8(hj)
	if ak == hh {
		L = u
		goto j
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hl+u, hk, ak)
	L = u
	goto j
bX:
	hm = Fn1985(m, ak, 0)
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
	hx = Fn1972(m, V)
	a = m.M
	ef = hx
	goto bf
bd:
	V = base.F64_convert_i32_s(by)
	goto be
bh:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[76]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<1)+uint32(_consts[15]))))
	bz = eg * 12
	w = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[16])))
	hz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[17])))
	if uint32(hz) <= uint32(w) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[16]))) = w + ao
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[18]))
	hC = 254
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(w)>>4)))) = uint8(hC)
	if ao == hA {
		N = w
		goto i
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hE+w, hD, ao)
	N = w
	goto i
bY:
	hF = Fn1985(m, ao, 0)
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
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gp, w, c, aQ, ai, cq, gq, aj, ak, N, cr, cs, O, aR, ct, cu int32
	var aS, cv, cw, cx, o, al, cy, cz, gr, C, P, gs, gt, gu, aT, gv int32
	var cA, aU, am, gw, gx, cB, gy, gz, gA, gB, cC, cD, aV, an, gC, gD int32
	var gE, cE, gF, D, Q, gG, gH, gI, aW, gJ, cF, aX, ao, gK, gL, cG int32
	var gM, gN, gO, gP, s, t, gQ, f, cH, cI, cJ, cK, gR, gS, gT, cL int32
	var cM, gU, gV, gW, cN, cO, aY, i, ap, cP, cQ, cR, cS, cT, aq, aZ int32
	var cU, gX, cV, cW, cX, a0, cY, a1, a2, a3, cZ, c0, c1, c2, a4, a5 int32
	var a6, c3, c4, c5, c6, c7, c8, gY, g, c9, da, db, dc, gZ, g0, g1 int32
	var dd, de, g2, g3, g4, df, dg, a7, j, ar, dh, di, dj, dk, dl, as int32
	var a8, x, dm, dn, do, dp, a9, dq, R, dr, l, ds, ba, bb, h, b int32
	var y, g5, g6, d, dt, du, dv, dw, dx, dy, bc, dz, dA, at, bd, be int32
	var E, dB, dC, au, S, av, T, dD, U, z, aw, bf, bg, dE, bh, dF int32
	var bi, dG, dH, dI, dJ, dK, bj, bk, dL, bl, dM, dN, dO, bm, bn, dP int32
	var bo, dQ, dR, dS, dT, dU, dV, ax, F, bp, bq, dW, br, dX, bs, dY int32
	var dZ, d0, d1, d2, bt, bu, d3, bv, d4, d5, d6, bw, bx, d7, by, d8 int32
	var d9, ea, eb, ec, ed, ee, ay, ef, V, W, eg, X, A, az, bz, bA int32
	var eh, bB, ei, bC, ej, ek, el, em, en, bD, bE, eo, bF, ep, eq, er int32
	var bG, bH, es, bI, et, eu, ev, ew, ex, ey, aA, bJ, bK, ez, bL, eA int32
	var bM, eB, eC, eD, eE, eF, bN, eG, bO, bP, eH, eI, eJ, bQ, bR, eK int32
	var bS, eL, eM, eN, eO, eP, eQ, bT, eR, eS, eT, eU, bU, eV, e, Y int32
	var g7, bV, g8, eW, g9, eX, eY, eZ, e0, e1, e2, e3, e4, ha, e5, bW int32
	var bX, e6, bY, bZ, hb, aB, b0, hc, hd, e7, e8, aC, e9, b1, he, b2 int32
	var hf, hg, Z, fa, u, G, fb, fc, fd, fe, ff, fg, hh, H, aa, hi int32
	var hj, hk, b3, hl, fh, b4, aD, hm, hn, fi, ho, hp, hq, hr, fj, fk int32
	var b5, aE, hs, ht, hu, fl, hv, I, ab, hw, hx, hy, b6, hz, fm, b7 int32
	var aF, hA, hB, fn, hC, hD, hE, hF, aG, b8, fo, ac, fp, hG, b9, ca int32
	var fq, ad, hH, fr, cb, fs, ft, fu, fv, fw, fx, fy, fz, fA, hI, hJ int32
	var p, q, v, fB, cc, fC, fD int32
	var hK, aH, J, n, cd, ae, aI, af, ag, aJ, ah, k, K, hL, B, hM float64
	var hN, fE, fF, hO, fG, L, r, fH, fI float64
	var fJ, hP, hQ, fK, ce, hR, hS, fL, fM, cf, fN, cg, fO, fP, aK, fQ int64
	var fR, fS, hT, hU, hV, fT, ch, hW, hX, fU, fV, ci, fW, cj, fX, fY int64
	var aL, fZ, f0, f1, hY, aM, f2, f3, hZ, aN, f4, f5, h0, h1, h2, h3 int64
	var h4, f6, ck, h5, h6, f7, f8, cl, f9, cm, ga, gb, aO, gc, gd, ge int64
	var h7, h8, h9, gf, cn, ia, ib, gg, gh, co, gi, cp, gj, gk, aP, gl int64
	var gm, gn, ic int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gt, gy, gB, gH, gM, gP, g8, g9, hb, hj, ho, hr, hx, hC, hF
	gp = m.G0
	w = gp - 32
	m.G0 = w
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	hK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = base.I32_trunc_sat_f64_u(hK)
	ai = c + aQ
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cq != -1 {
		o = cq
		goto o
	}
	aH = float64(0)
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c+(gq-aj)+-4)))
	if ak < 0 {
		n = aH
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= N {
		goto I
	}
	O = 1
h:
	aR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < aR {
		goto J
	}
	if ak < aj {
		n = aH
		goto e
	}
	J = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(O)))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aS = base.I32_trunc_sat_f64_s(J)
K:
	if aS < 0 {
		n = aH
		goto e
	}
	cv = aS
L:
	n = base.F64_convert_i32_u(cv)
e:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(n)
o:
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	al = o << 1
	cy = al + 6
	if uint32(cy) < 8193 {
		goto M
	}
	cz = 67
	gr = m.G0
	C = gr - 32
	m.G0 = C
	P = cy
r:
	gs = *(*int32)(unsafe.Add(a, _consts[11]))
	if gs != 0 {
		goto N
	}
	Fn1987(m)
	a = m.M
	goto r
I:
	if !(85 <= uint32(N)) {
		O = 2
		goto h
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto h
	}
	if N == 90 {
		goto O
	}
	cr = 8
P:
	if N == 89 {
		goto Q
	}
	cs = cr
R:
	O = cs
	goto h
O:
	cr = 4
	goto P
Q:
	cs = 2
	goto R
p:
	if base.F64_lt(J, float64(0)) != 0 {
		goto S
	}
	ct = 2147483647
T:
	if base.F64_ne(J, J) != 0 {
		goto U
	}
	cu = ct
V:
	aS = cu
	goto K
J:
	if aR*O+aj <= ak {
		cv = aR
		goto L
	}
	n = aH
	goto e
S:
	ct = -2147483648
	goto T
U:
	cu = 0
	goto V
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto W
	}
	cw = 2147483647
X:
	if base.F64_ne(n, n) != 0 {
		goto Y
	}
	cx = cw
Z:
	o = cx
	goto o
W:
	cw = -2147483648
	goto X
Y:
	cx = 0
	goto Z
i:
	if uint32(aQ) < 2147483647 {
		goto aa
	}
	t = 2147483647
ab:
	cd = base.F64_convert_i32_u(s)
	if fJ == 67 {
		goto ac
	}
	gQ = m.G0
	f = gQ - 64
	m.G0 = f
	if l2 != 0 {
		goto ad
	}
	cH = 33741456
ae:
	aM = *(*int64)(unsafe.Add(a, uint32(cH)))
	if l2 != 0 {
		goto af
	}
	cI = 33741448
ag:
	ae = *(*float64)(unsafe.Add(a, uint32(cI)))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ae
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = f2
	f3 = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = f2
	hZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hZ
	cJ = Fn2088(m, f+16, f)
	a = m.M
	if cJ != 2 {
		cL = cJ
		goto ah
	}
	if base.I32_wrap_i64(aM) == 2 {
		af = ae
		goto c
	}
	if aM&4294967167 != 67 {
		af = ae
		goto c
	}
	cK = base.I32_trunc_sat_f64_u(ae)
	if cK == 0 {
		goto ai
	}
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[1]))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+cK)))
	cL = base.B2i32(gT == gR)
ah:
	if cL == 0 {
		af = ae
		goto c
	}
ai:
	if l2 != 0 {
		goto aj
	}
	cM = 3
ak:
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	cN = Fn1963(m, gW, gU)
	a = m.M
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto al
	}
	aY = cO
am:
	i = 0
	ap = gV + aY
an:
	if 127 < uint32(i) {
		goto ao
	}
	if l2 != 0 {
		goto ap
	}
	if uint32(i+-65) < 26 {
		goto aq
	}
	cP = i
ar:
	cT = cP
as:
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(cT)
at:
	i = i + 1
	ap = ap + 2
	goto an
M:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+13)>>3))+uint32(_consts[76]))))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[15]))))
	aV = cC * 12
	an = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[16])))
	gC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[17])))
	if uint32(gC) <= uint32(an) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[16]))) = an + cD
	gD = *(*int32)(unsafe.Add(a, _consts[18]))
	gE = 67
	*(*uint8)(unsafe.Add(a, uint32(gD+int32(uint32(an)>>4)))) = uint8(gE)
	s = an
	goto i
av:
	s = cB
	goto i
aw:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = gz
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	hT = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(hT) >> 20)
	gA = *(*int32)(unsafe.Add(a, _consts[80]))
	gB = Fn1957(m, gA, 33561946, C)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = C + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[16]))) = am + cA
	gx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(gx+int32(uint32(am)>>4)))) = uint8(cz)
	cB = am
	goto s
N:
	gt = 0
	hP = *(*int64)(unsafe.Add(a, _consts[81]))
	hQ = *(*int64)(unsafe.Add(a, _consts[82]))
	fK = hP + hQ
	ce = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	hR = *(*int64)(unsafe.Add(a, _consts[84]))
	if hR < 51 {
		cg = ce
		goto ay
	}
	hS = *(*int64)(unsafe.Add(a, _consts[85]))
	fL = hS << 1
	fM = 134217728
	if fL < fM {
		goto az
	}
	cf = fM
aA:
	if ce < cf {
		goto aB
	}
	fN = ce
aC:
	cg = fN
ay:
	fO = 134217728
	fP = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(fP) < uint64(fO) {
		goto aD
	}
	aK = 0
aE:
	fQ = 1048576
	if uint64(fQ) < uint64(aK) {
		goto aF
	}
	fR = fQ
aG:
	if uint64(aK) < uint64(cg) {
		goto aH
	}
	fS = cg
aI:
	if fK < fS {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, fK)
	a = m.M
aJ:
	if uint32(P) < 8193 {
		goto aK
	}
	gu = Fn2007(m, P, cz)
	a = m.M
	cB = gu
	goto s
az:
	cf = fL
	goto aA
aB:
	fN = cf
	goto aC
aD:
	aK = int64(uint64(fO-fP) >> 2)
	goto aE
aF:
	fR = aK
	goto aG
aH:
	fS = fR
	goto aI
aK:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[76]))))
	gv = Fn2005(m, aT)
	a = m.M
	if gv == 0 {
		goto aw
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[15]))))
	aU = aT * 12
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[16])))
	gw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[17])))
	if uint32(gw) <= uint32(am) {
		P = cA
		goto r
	}
	goto ax
au:
	cE = 67
	gF = m.G0
	D = gF - 32
	m.G0 = D
	Q = cD
t:
	gG = *(*int32)(unsafe.Add(a, _consts[11]))
	if gG != 0 {
		goto aL
	}
	Fn1987(m)
	a = m.M
	goto t
aM:
	s = cG
	goto i
aN:
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = gN
	*(*int32)(unsafe.Add(a, uint32(D))) = Q
	hY = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(hY) >> 20)
	gO = *(*int32)(unsafe.Add(a, _consts[80]))
	gP = Fn1957(m, gO, 33561946, D)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = D + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[16]))) = ao + cF
	gL = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(gL+int32(uint32(ao)>>4)))) = uint8(cE)
	cG = ao
	goto u
aL:
	gH = 0
	hU = *(*int64)(unsafe.Add(a, _consts[81]))
	hV = *(*int64)(unsafe.Add(a, _consts[82]))
	fT = hU + hV
	ch = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	hW = *(*int64)(unsafe.Add(a, _consts[84]))
	if hW < 51 {
		cj = ch
		goto aP
	}
	hX = *(*int64)(unsafe.Add(a, _consts[85]))
	fU = hX << 1
	fV = 134217728
	if fU < fV {
		goto aQ
	}
	ci = fV
aR:
	if ch < ci {
		goto aS
	}
	fW = ch
aT:
	cj = fW
aP:
	fX = 134217728
	fY = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(fY) < uint64(fX) {
		goto aU
	}
	aL = 0
aV:
	fZ = 1048576
	if uint64(fZ) < uint64(aL) {
		goto aW
	}
	f0 = fZ
aX:
	if uint64(aL) < uint64(cj) {
		goto aY
	}
	f1 = cj
aZ:
	if fT < f1 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, fT)
	a = m.M
a0:
	if uint32(Q) < 8193 {
		goto a1
	}
	gI = Fn2007(m, Q, cE)
	a = m.M
	cG = gI
	goto u
aQ:
	ci = fU
	goto aR
aS:
	fW = ci
	goto aT
aU:
	aL = int64(uint64(fX-fY) >> 2)
	goto aV
aW:
	f0 = aL
	goto aX
aY:
	f1 = f0
	goto aZ
a1:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[76]))))
	gJ = Fn2005(m, aW)
	a = m.M
	if gJ == 0 {
		goto aN
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[15]))))
	aX = aW * 12
	ao = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[16])))
	gK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[17])))
	if uint32(gK) <= uint32(ao) {
		Q = cF
		goto t
	}
	goto aO
aa:
	t = aQ
	goto ab
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = fI
	m.G0 = w + 32
	return
w:
	if o <= R {
		fH = cd
		fC = R
		goto a2
	}
	if l2 != 0 {
		goto a3
	}
	l = 3
a4:
	if l2 != 0 {
		goto a5
	}
	ds = 36392
a6:
	ba = c + ds
	bb = c + t
	h = R
	k = cd
	b = R
	y = o
a7:
	if fJ != 67 {
		goto a8
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(bb+h<<1)+4)))
	d = g5
a9:
	if 127 < uint32(d) {
		goto ba
	}
	if l2 == 0 {
		goto bb
	}
	if uint32(d+-97) < 26 {
		goto bc
	}
	dt = d
bd:
	dv = dt
be:
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(dw)%32))+4)) = uint16(dv)
	dx = b + dw
	if dx < b {
		goto bf
	}
	dy = dx
bg:
	p = h
	r = k
	q = dy
	v = y
a:
	fB = p + 1
	if fB < p {
		goto bh
	}
	cc = fB
bi:
	if cc < o {
		h = cc
		k = r
		b = q
		y = v
		goto a7
	}
	fH = r
	fC = q
a2:
	fD = base.I32_trunc_sat_f64_u(fH)
	*(*int32)(unsafe.Add(a, uint32(c+fD))) = fC
	fI = base.F64_convert_i32_u(fD)
	goto v
ac:
	if al < 1 {
		goto x
	}
	aq = al + t
	aZ = t
	cU = 0
bj:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c+4+aZ))))
	cV = cU | gX
	cW = aZ + 2
	if cW < aq {
		aZ = cW
		cU = cV
		goto bj
	}
	if 127 < cV {
		goto bk
	}
	cX = 2147483647
	if uint32(s) < uint32(cX) {
		goto bl
	}
	a0 = cX
bm:
	if l2 == 0 {
		goto bn
	}
	cY = c + 4
	a1 = cY + a0
	a2 = t
bo:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+a2))))
	if uint32((a3+-97)&65535) < 26 {
		goto bp
	}
	cZ = a3
bq:
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(cZ)
	c0 = 2
	c1 = a2 + c0
	if c1 < aq {
		a1 = a1 + c0
		a2 = c1
		goto bo
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+s))) = o
	fI = cd
	goto v
br:
	R = 0
	dr = base.I32_trunc_sat_f64_u(af)
	goto w
ad:
	cH = 33741440
	goto ae
af:
	cI = 33741432
	goto ag
c:
	m.G0 = f + 64
	goto br
aj:
	cM = 2
	goto ak
al:
	aY = cN
	goto am
ao:
	cR = Fn1095(m, cM, i)
	a = m.M
	if 1114111 < cR {
		goto bs
	}
	cS = cR
bt:
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(cS)
	if i != 1535 {
		goto at
	}
	aI = base.F64_convert_i32_u(aY)
	if l2 == 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, _consts[86])) = 195
	*(*float64)(unsafe.Add(a, _consts[87])) = aI
	af = aI
	goto c
ap:
	if uint32(i+-97) < 26 {
		goto bv
	}
	cQ = i
bw:
	cT = cQ
	goto as
aq:
	cP = i + 32
	goto ar
bv:
	cQ = i + -32
	goto bw
bs:
	cS = 0
	goto bt
bu:
	*(*int64)(unsafe.Add(a, _consts[88])) = 195
	*(*float64)(unsafe.Add(a, _consts[89])) = aI
	af = aI
	goto c
bk:
	c6 = c + 4
	c7 = 2147483647
	if uint32(s) < uint32(c7) {
		goto bx
	}
	c8 = c7
by:
	gY = m.G0
	g = gY - 64
	m.G0 = g
	if l2 != 0 {
		goto bz
	}
	c9 = 33741456
bA:
	aN = *(*int64)(unsafe.Add(a, uint32(c9)))
	if l2 != 0 {
		goto bB
	}
	da = 33741448
bC:
	ag = *(*float64)(unsafe.Add(a, uint32(da)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ag
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = f4
	f5 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = f4
	h0 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h0
	db = Fn2088(m, g+16, g)
	a = m.M
	if db != 2 {
		dd = db
		goto bD
	}
	if base.I32_wrap_i64(aN) == 2 {
		ah = ag
		goto d
	}
	if aN&4294967167 != 67 {
		ah = ag
		goto d
	}
	dc = base.I32_trunc_sat_f64_u(ag)
	if dc == 0 {
		goto bE
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[1]))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+dc)))
	dd = base.B2i32(g1 == gZ)
bD:
	if dd == 0 {
		ah = ag
		goto d
	}
bE:
	if l2 != 0 {
		goto bF
	}
	de = 3
bG:
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	g4 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	df = Fn1963(m, g4, g2)
	a = m.M
	dg = 2147483647
	if uint32(df) < uint32(dg) {
		goto bH
	}
	a7 = dg
bI:
	j = 0
	ar = g3 + a7
bJ:
	if 127 < uint32(j) {
		goto bK
	}
	if l2 != 0 {
		goto bL
	}
	if uint32(j+-65) < 26 {
		goto bM
	}
	dh = j
bN:
	dl = dh
bO:
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dl)
bP:
	j = j + 1
	ar = ar + 2
	goto bJ
bl:
	a0 = s
	goto bm
bn:
	c2 = c + 4
	a4 = c2 + a0
	a5 = t
bQ:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c2+a5))))
	if uint32((a6+-65)&65535) < 26 {
		goto bR
	}
	c3 = a6
bS:
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(c3)
	c4 = 2
	c5 = a5 + c4
	if c5 < aq {
		a4 = a4 + c4
		a5 = c5
		goto bQ
	}
	goto x
bp:
	cZ = a3 + -32
	goto bq
bR:
	c3 = a6 | 32
	goto bS
bx:
	c8 = s
	goto by
bT:
	as = t
	a8 = c6 + c8
bU:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c6+as))))
	if 127 < uint32(x) {
		dq = as
		goto bV
	}
	if l2 == 0 {
		goto bW
	}
	if uint32((x+-97)&65535) < 26 {
		goto bX
	}
	dm = x
bY:
	do = dm
bZ:
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(do)
	dp = 2
	a9 = as + dp
	if a9 < aq {
		as = a9
		a8 = a8 + dp
		goto bU
	}
	dq = a9
bV:
	R = (dq - t) >> 1
	dr = base.I32_trunc_sat_f64_u(ah)
	goto w
bz:
	c9 = 33741440
	goto bA
bB:
	da = 33741432
	goto bC
d:
	m.G0 = g + 64
	goto bT
bF:
	de = 2
	goto bG
bH:
	a7 = df
	goto bI
bK:
	dj = Fn1095(m, de, j)
	a = m.M
	if 1114111 < dj {
		goto b0
	}
	dk = dj
b1:
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dk)
	if j != 1535 {
		goto bP
	}
	aJ = base.F64_convert_i32_u(a7)
	if l2 == 0 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, _consts[86])) = 195
	*(*float64)(unsafe.Add(a, _consts[87])) = aJ
	ah = aJ
	goto d
bL:
	if uint32(j+-97) < 26 {
		goto b3
	}
	di = j
b4:
	dl = di
	goto bO
bM:
	dh = j + 32
	goto bN
b3:
	di = j + -32
	goto b4
b0:
	dk = 0
	goto b1
b2:
	*(*int64)(unsafe.Add(a, _consts[88])) = 195
	*(*float64)(unsafe.Add(a, _consts[89])) = aJ
	ah = aJ
	goto d
bW:
	if uint32((x+-65)&65535) < 26 {
		goto b5
	}
	dn = x
b6:
	do = dn
	goto bZ
bX:
	dm = x + -32
	goto bY
b5:
	dn = x | 32
	goto b6
a3:
	l = 2
	goto a4
a5:
	ds = 35568
	goto a6
a8:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+h)+4)))
	d = g6
	goto a9
ba:
	if 1535 < uint32(d) {
		goto b7
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+dr+d<<1))))
	if l2 != 0 {
		goto y
	}
	if d != 931 {
		goto y
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(w))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = h2
	dz = w + 16
	K = float64(0)
	dA = h + -1
	if dA < 0 {
		B = K
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	hL = *(*float64)(unsafe.Add(a, uint32(w)))
	bd = base.I32_trunc_sat_f64_u(hL)
	be = *(*int32)(unsafe.Add(a, uint32(at+bd)))
	E = at + 34572
	dB = 2147483647
	if uint32(bd) < uint32(dB) {
		goto b8
	}
	dC = dB
b9:
	au = at + dC
	S = dA
ca:
	av = S + -1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(au+S<<1)+4)))
	if S != 0 {
		goto cb
	}
	U = av
	z = T
j:
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = aw
	bf = aw
	bg = aw
	dE = aw
cc:
	bh = bf + 1
	dF = int32(*(*int8)(unsafe.Add(a, uint32(E+bf))))
	bi = int32(int64(dF&127<<(uint(bg)%32)) | int64(dE))
	if dF < 0 {
		bf = bh
		bg = bg + 7
		dE = bi
		goto cc
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = bh
	if bi < 1 {
		goto z
	}
	dG = 0
	dH = bh
	dI = dG
	dJ = dG
cd:
	dK = 0
	bj = dH
	bk = dK
	dL = dK
ce:
	bl = bj + 1
	dM = int32(*(*int8)(unsafe.Add(a, uint32(E+bj))))
	dN = int32(int64(dM&127<<(uint(bk)%32)) | int64(dL))
	if dM < 0 {
		bj = bl
		bk = bk + 7
		dL = dN
		goto ce
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = bl
	bm = bl
	bn = dO
	dP = dO
cf:
	bo = bm + 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(E+bm))))
	dR = int32(int64(dQ&127<<(uint(bn)%32)) | int64(dP))
	if dQ < 0 {
		bm = bo
		bn = bn + 7
		dP = dR
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = bo
	dS = dN + dJ
	if z < dS {
		goto z
	}
	dT = dR + dS
	if z <= dT {
		goto cg
	}
	dU = 1
	dV = dI + dU
	if dV != bi {
		dH = bo
		dI = dV
		dJ = dT + dU
		goto cd
	}
z:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = ax
	F = at + 34212
	bp = ax
	bq = ax
	dW = ax
ch:
	br = bp + 1
	dX = int32(*(*int8)(unsafe.Add(a, uint32(F+bp))))
	bs = int32(int64(dX&127<<(uint(bq)%32)) | int64(dW))
	if dX < 0 {
		bp = br
		bq = bq + 7
		dW = bs
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = br
	if bs < 1 {
		B = K
		goto b
	}
	dY = 0
	dZ = br
	d0 = dY
	d1 = dY
ci:
	d2 = 0
	bt = dZ
	bu = d2
	d3 = d2
cj:
	bv = bt + 1
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(F+bt))))
	d5 = int32(int64(d4&127<<(uint(bu)%32)) | int64(d3))
	if d4 < 0 {
		bt = bv
		bu = bu + 7
		d3 = d5
		goto cj
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = bv
	bw = bv
	bx = d6
	d7 = d6
ck:
	by = bw + 1
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(F+bw))))
	d9 = int32(int64(d8&127<<(uint(bx)%32)) | int64(d7))
	if d8 < 0 {
		bw = by
		bx = bx + 7
		d7 = d9
		goto ck
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = by
	ea = d5 + d1
	if z < ea {
		B = K
		goto b
	}
	eb = d9 + ea
	if z <= eb {
		goto cl
	}
	ec = 1
	ed = d0 + ec
	if ed != bs {
		dZ = by
		d0 = ed
		d1 = eb + ec
		goto ci
	}
	B = K
b:
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(dz))) = B
	hM = *(*float64)(unsafe.Add(a, uint32(w)+16))
	if base.F64_ne(hM, float64(0)) != 0 {
		eR = 962
		goto cm
	}
y:
	if bc != 0 {
		goto cn
	}
	bT = 1114112
co:
	if 1535 < uint32(bT) {
		fa = d
		u = h
		G = bT
		goto A
	}
	eR = bc
cm:
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(eS)%32))+4)) = uint16(eR)
	eT = b + eS
	if eT < b {
		goto cp
	}
	eU = eT
cq:
	p = h
	r = k
	q = eU
	v = y
	goto a
bb:
	if uint32(d+-65) < 26 {
		goto cr
	}
	du = d
cs:
	dv = du
	goto be
bc:
	dt = d + -32
	goto bd
cr:
	du = d | 32
	goto cs
bf:
	dy = 2147483647
	goto bg
ct:
	fA = c + base.I32_trunc_sat_f64_u(k) + b<<1
	hI = G&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(fA)+6)) = uint16(hI)
	hJ = int32(uint32(G+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(fA)+4)) = uint16(hJ)
	p = u
	r = k
	q = b + 2
	v = y
	goto a
B:
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(fx)%32))+4)) = uint16(fv)
	fy = b + fx
	if fy < b {
		goto cu
	}
	fz = fy
cv:
	p = fw
	r = k
	q = fz
	v = y
	goto a
A:
	if G < 1114112 {
		goto cw
	}
	fb = o + (u ^ -1)
	fc = b + 3
	if y < fb+fc {
		goto cx
	}
	L = k
	ac = y
	fp = b << 1
cy:
	hG = *(*int32)(unsafe.Add(a, uint32(ba)))
	b9 = hG >> 2
	if b9 < 1 {
		goto k
	}
	ca = ba + 4
	fq = b9
	ad = ba + 8 + b9<<1
cz:
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if fa != hH {
		goto cA
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(ad+-4))))
	if fr == 0 {
		goto k
	}
	cb = c + base.I32_trunc_sat_f64_u(L) + fp + 4
	*(*uint16)(unsafe.Add(a, uint32(cb))) = uint16(fr)
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(ad+-2))))
	if fs != 0 {
		goto cB
	}
	p = u
	r = L
	q = 1 + b
	v = ac
	goto a
b7:
	bU = h + 1
	if bU < o {
		goto cC
	}
	e = d
	Y = h
l:
	if e&-2048 != 55296 {
		goto cD
	}
	fv = e
	fw = Y
	goto B
b8:
	dC = bd
	goto b9
cE:
	B = K
	goto b
cb:
	if T&64512 != 56320 {
		U = av
		z = T
		goto j
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(au+av<<1)+4)))
	if dD&64512 != 55296 {
		U = av
		z = T
		goto j
	}
	U = S + -2
	z = T + dD<<10 + -56613888
	goto j
cg:
	if 0 <= U {
		S = U
		goto ca
	}
	goto cE
cl:
	ee = h + 1
	if be <= ee {
		goto f
	}
	ay = ee
cF:
	ef = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(au+ay<<(uint(ef)%32))+4)))
	W = ay + ef
	if W < be {
		goto cG
	}
	X = W
	A = V
m:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = az
	bz = az
	bA = az
	eh = az
cH:
	bB = bz + 1
	ei = int32(*(*int8)(unsafe.Add(a, uint32(E+bz))))
	bC = int32(int64(ei&127<<(uint(bA)%32)) | int64(eh))
	if ei < 0 {
		bz = bB
		bA = bA + 7
		eh = bC
		goto cH
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = bB
	if bC < 1 {
		goto C
	}
	ej = 0
	ek = bB
	el = ej
	em = ej
cI:
	en = 0
	bD = ek
	bE = en
	eo = en
cJ:
	bF = bD + 1
	ep = int32(*(*int8)(unsafe.Add(a, uint32(E+bD))))
	eq = int32(int64(ep&127<<(uint(bE)%32)) | int64(eo))
	if ep < 0 {
		bD = bF
		bE = bE + 7
		eo = eq
		goto cJ
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = bF
	bG = bF
	bH = er
	es = er
cK:
	bI = bG + 1
	et = int32(*(*int8)(unsafe.Add(a, uint32(E+bG))))
	eu = int32(int64(et&127<<(uint(bH)%32)) | int64(es))
	if et < 0 {
		bG = bI
		bH = bH + 7
		es = eu
		goto cK
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = bI
	ev = eq + em
	if A < ev {
		goto C
	}
	ew = eu + ev
	if A <= ew {
		goto cL
	}
	ex = 1
	ey = el + ex
	if ey != bC {
		ek = bI
		el = ey
		em = ew + ex
		goto cI
	}
C:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = aA
	bJ = aA
	bK = aA
	ez = aA
cM:
	bL = bJ + 1
	eA = int32(*(*int8)(unsafe.Add(a, uint32(F+bJ))))
	bM = int32(int64(eA&127<<(uint(bK)%32)) | int64(ez))
	if eA < 0 {
		bJ = bL
		bK = bK + 7
		ez = bM
		goto cM
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = bL
	if bM < 1 {
		goto f
	}
	eB = 0
	eC = bL
	eD = eB
	eE = eB
cN:
	eF = 0
	bN = eC
	eG = eF
	bO = eF
cO:
	bP = bN + 1
	eH = int32(*(*int8)(unsafe.Add(a, uint32(F+bN))))
	eI = int32(int64(eH&127<<(uint(bO)%32)) | int64(eG))
	if eH < 0 {
		bN = bP
		eG = eI
		bO = bO + 7
		goto cO
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = bP
	bQ = bP
	bR = eJ
	eK = eJ
cP:
	bS = bQ + 1
	eL = int32(*(*int8)(unsafe.Add(a, uint32(F+bQ))))
	eM = int32(int64(eL&127<<(uint(bR)%32)) | int64(eK))
	if eL < 0 {
		bQ = bS
		bR = bR + 7
		eK = eM
		goto cP
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = bS
	eN = eI + eE
	if A < eN {
		goto f
	}
	eO = eM + eN
	if A <= eO {
		B = K
		goto b
	}
	eP = 1
	eQ = eD + eP
	if eQ != bM {
		eC = bS
		eD = eQ
		eE = eO + eP
		goto cN
	}
f:
	B = float64(1)
	goto b
cG:
	if V&64512 != 55296 {
		X = W
		A = V
		goto m
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(au+W<<1)+4)))
	if eg&64512 != 56320 {
		X = W
		A = V
		goto m
	}
	X = ay + 2
	A = V<<10 + eg + -56613888
	goto m
cL:
	if X < be {
		ay = X
		goto cF
	}
	goto f
cn:
	bT = bc
	goto co
cp:
	eU = 2147483647
	goto cq
cC:
	if d&64512 != 55296 {
		e = d
		Y = h
		goto l
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bb+bU<<1)+4)))
	if eV&64512 != 56320 {
		e = d
		Y = h
		goto l
	}
	e = d<<10 + eV + -56613888
	Y = bU
	goto l
cD:
	g7 = m.G0
	bV = g7 - 16
	m.G0 = bV
	Fn870(m, bV, l)
	a = m.M
	g8 = base.B2i32(l == 2)
	if l == 2 {
		goto cQ
	}
	eW = 33741144
cR:
	g9 = base.B2i32(l == 1)
	if l == 1 {
		goto cS
	}
	eX = eW
cT:
	if l != 0 {
		goto cU
	}
	eY = 33741096
cV:
	hN = *(*float64)(unsafe.Add(a, uint32(eY)))
	eZ = base.I32_trunc_sat_f64_u(hN)
	if l == 2 {
		goto cW
	}
	e0 = 33742024
cX:
	if l == 1 {
		goto cY
	}
	e1 = e0
cZ:
	if l != 0 {
		goto c0
	}
	e2 = 33742012
c1:
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = e3 + -1
	if e4 < 1 {
		goto c2
	}
	ha = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = ha
	bX = e4
c3:
	e6 = 1
	bY = int32(uint32(bX+bW+e6) >> (uint(e6) % 32))
	bZ = *(*int32)(unsafe.Add(a, uint32(e5+eZ+bY<<4)))
	hb = base.B2i32(e < bZ)
	if e < bZ {
		goto c4
	}
	aB = bY
c5:
	if e < bZ {
		goto c6
	}
	b0 = bX
c7:
	if aB < b0 {
		bW = aB
		bX = b0
		goto c3
	}
	e7 = aB << 4
	e8 = e5
c8:
	aC = e8 + eZ + e7
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if e < e9 {
		Z = e
		goto g
	}
	b1 = e - e9
	fE = base.F64_convert_i32_s(b1)
	he = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fF = base.F64_convert_i32_s(b2)
	if b1 < 1 {
		goto D
	}
	if b2 < 1 {
		goto D
	}
	hf = base.I32_rem_u_s(b1, b2)
	fG = base.F64_convert_i32_u(hf)
c9:
	if base.F64_ne(fG, float64(0)) != 0 {
		Z = e
		goto g
	}
	if base.F64_ge(base.F64_div(fE, fF), base.F64_convert_i32_s(he)) != 0 {
		Z = e
		goto g
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Z = hg + e
g:
	m.G0 = bV + 16
	fa = e
	u = Y
	G = Z
	goto A
cQ:
	eW = 33741128
	goto cR
cS:
	eX = 33741112
	goto cT
cU:
	eY = eX
	goto cV
c2:
	if e3 == 0 {
		Z = e
		goto g
	}
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = hc
	e8 = hd
	goto c8
cW:
	e0 = 33742020
	goto cX
cY:
	e1 = 33742016
	goto cZ
c0:
	e2 = e1
	goto c1
c4:
	aB = bW
	goto c5
c6:
	b0 = bY + -1
	goto c7
D:
	hO = Fn2128(m, fE, fF)
	a = m.M
	fG = hO
	goto c9
cw:
	if 65536 <= G {
		goto ct
	}
	fv = G
	fw = u
	goto B
cx:
	fd = fb*3 + fc
	fe = fd << 1
	ff = fe + 6
	if uint32(ff) < 8193 {
		goto da
	}
	fg = 67
	hh = m.G0
	H = hh - 32
	m.G0 = H
	aa = ff
E:
	hi = *(*int32)(unsafe.Add(a, _consts[11]))
	if hi != 0 {
		goto db
	}
	Fn1987(m)
	a = m.M
	goto E
n:
	b8 = b << 1
	if b8 == 0 {
		goto dc
	}
	fo = 4
	base.MemoryCopy(m, c+aG+fo, c+base.I32_trunc_sat_f64_u(k)+fo, b8)
dc:
	L = base.F64_convert_i32_u(aG)
	ac = fd
	fp = b8
	goto cy
da:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fe+13)>>3))+uint32(_consts[76]))))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj<<1)+uint32(_consts[15]))))
	b5 = fj * 12
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[16])))
	hs = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[17])))
	if uint32(hs) <= uint32(aE) {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[16]))) = aE + fk
	ht = *(*int32)(unsafe.Add(a, _consts[18]))
	hu = 67
	*(*uint8)(unsafe.Add(a, uint32(ht+int32(uint32(aE)>>4)))) = uint8(hu)
	aG = aE
	goto n
de:
	aG = fi
	goto n
df:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	h7 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(h7) >> 20)
	hq = *(*int32)(unsafe.Add(a, _consts[80]))
	hr = Fn1957(m, hq, 33561946, H)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = H + 32
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[16]))) = aD + fh
	hn = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(aD)>>4)))) = uint8(fg)
	fi = aD
	goto F
db:
	hj = 0
	h3 = *(*int64)(unsafe.Add(a, _consts[81]))
	h4 = *(*int64)(unsafe.Add(a, _consts[82]))
	f6 = h3 + h4
	ck = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	h5 = *(*int64)(unsafe.Add(a, _consts[84]))
	if h5 < 51 {
		cm = ck
		goto dh
	}
	h6 = *(*int64)(unsafe.Add(a, _consts[85]))
	f7 = h6 << 1
	f8 = 134217728
	if f7 < f8 {
		goto di
	}
	cl = f8
dj:
	if ck < cl {
		goto dk
	}
	f9 = ck
dl:
	cm = f9
dh:
	ga = 134217728
	gb = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(gb) < uint64(ga) {
		goto dm
	}
	aO = 0
dn:
	gc = 1048576
	if uint64(gc) < uint64(aO) {
		goto do
	}
	gd = gc
dp:
	if uint64(aO) < uint64(cm) {
		goto dq
	}
	ge = cm
dr:
	if f6 < ge {
		goto ds
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, f6)
	a = m.M
ds:
	if uint32(aa) < 8193 {
		goto dt
	}
	hk = Fn2007(m, aa, fg)
	a = m.M
	fi = hk
	goto F
di:
	cl = f7
	goto dj
dk:
	f9 = cl
	goto dl
dm:
	aO = int64(uint64(ga-gb) >> 2)
	goto dn
do:
	gd = aO
	goto dp
dq:
	ge = gd
	goto dr
dt:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[76]))))
	hl = Fn2005(m, b3)
	a = m.M
	if hl == 0 {
		goto df
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<1)+uint32(_consts[15]))))
	b4 = b3 * 12
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[16])))
	hm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	if uint32(hm) <= uint32(aD) {
		aa = fh
		goto E
	}
	goto dg
dd:
	fl = 67
	hv = m.G0
	I = hv - 32
	m.G0 = I
	ab = fk
G:
	hw = *(*int32)(unsafe.Add(a, _consts[11]))
	if hw != 0 {
		goto du
	}
	Fn1987(m)
	a = m.M
	goto G
dv:
	aG = fn
	goto n
dw:
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(I+16))) = hD
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	ic = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = int64(uint64(ic) >> 20)
	hE = *(*int32)(unsafe.Add(a, _consts[80]))
	hF = Fn1957(m, hE, 33561946, I)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = I + 32
	goto dv
dx:
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[16]))) = aF + fm
	hB = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(aF)>>4)))) = uint8(fl)
	fn = aF
	goto H
du:
	hx = 0
	h8 = *(*int64)(unsafe.Add(a, _consts[81]))
	h9 = *(*int64)(unsafe.Add(a, _consts[82]))
	gf = h8 + h9
	cn = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	ia = *(*int64)(unsafe.Add(a, _consts[84]))
	if ia < 51 {
		cp = cn
		goto dy
	}
	ib = *(*int64)(unsafe.Add(a, _consts[85]))
	gg = ib << 1
	gh = 134217728
	if gg < gh {
		goto dz
	}
	co = gh
dA:
	if cn < co {
		goto dB
	}
	gi = cn
dC:
	cp = gi
dy:
	gj = 134217728
	gk = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(gk) < uint64(gj) {
		goto dD
	}
	aP = 0
dE:
	gl = 1048576
	if uint64(gl) < uint64(aP) {
		goto dF
	}
	gm = gl
dG:
	if uint64(aP) < uint64(cp) {
		goto dH
	}
	gn = cp
dI:
	if gf < gn {
		goto dJ
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, gf)
	a = m.M
dJ:
	if uint32(ab) < 8193 {
		goto dK
	}
	hy = Fn2007(m, ab, fl)
	a = m.M
	fn = hy
	goto H
dz:
	co = gg
	goto dA
dB:
	gi = co
	goto dC
dD:
	aP = int64(uint64(gj-gk) >> 2)
	goto dE
dF:
	gm = aP
	goto dG
dH:
	gn = gm
	goto dI
dK:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[76]))))
	hz = Fn2005(m, b6)
	a = m.M
	if hz == 0 {
		goto dw
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[15]))))
	b7 = b6 * 12
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[16])))
	hA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[17])))
	if uint32(hA) <= uint32(aF) {
		ab = fm
		goto G
	}
	goto dx
k:
	p = u
	r = L
	q = 0 + b
	v = ac
	goto a
cA:
	fu = fq + -1
	if fu != 0 {
		ca = ca + 2
		fq = fu
		ad = ad + 6
		goto cz
	}
	goto k
cB:
	*(*uint16)(unsafe.Add(a, uint32(cb)+2)) = uint16(fs)
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ft == 0 {
		p = u
		r = L
		q = 2 + b
		v = ac
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(cb)+4)) = uint16(ft)
	p = u
	r = L
	q = 3 + b
	v = ac
	goto a
cu:
	fz = 2147483647
	goto cv
bh:
	cc = 2147483647
	goto bi
}
func Fn1225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cr, b, aQ, cs, ct, cu, cv, h, X, i, aR, aS, aT, cw, j, u int32
	var cx, cy, cz, Y, cA, aU, Z, A, cB, cC, aV, cD, cE, cF, cG, aW int32
	var aX, aa, B, cH, cI, cJ, aY, cK, k, v, cL, cM, cN, ab, cO, aZ int32
	var ac, C, cP, cQ, a0, cR, cS, cT, cU, l, a1, a2, ad, ae, D, E int32
	var F, cV, a3, cW, a4, cX, cY, af, ag, a5, ah, ai, a6, cZ, a7, c0 int32
	var c1, c2, c3, c, aj, n, a8, a9, ba, c4, o, w, c5, c6, c7, ak int32
	var c8, bb, al, G, c9, da, bc, db, dc, dd, de, bd, be, am, H, df int32
	var dg, dh, bf, di, p, x, dj, dk, dl, an, dm, bg, ao, I, dn, do int32
	var bh, dp, dq, dr, ds, q, bi, ap, bj, aq, J, K, L, dt, bk, du int32
	var bl, dv, dw, ar, as, bm, at, au, bn, dx, bo, av, bp, aw, N, bq int32
	var dy, O, P, y, br, bs, z, ax, bt, bu, ay, bv, bw, bx, r, by int32
	var bz, bA, s, bB, bC, bD, bE, az, Q, aA, aB, bF, dz, dA, bG, bH int32
	var bI int32
	var dB, dC, e, aC, bJ, bK, f, bL, bM, dD, R, t, d, aD, bN, g float64
	var S float64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, bO, aE, dN, dO, bP, bQ, aF int64
	var bR, aG, bS, bT, T, bU, bV, bW, dP, dQ, dR, bX, aH, dS, dT, bY int64
	var bZ, aI, b0, aJ, b1, b2, U, b3, b4, b5, dU, b6, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, b7, d6, d7, b8, aK, d8, d9, b9, ca int64
	var aL, cb, aM, cc, cd, V, ce, cf, cg, ea, eb, ec, ch, aN, ed, ee int64
	var ci, cj, aO, ck, aP, cl, cm, W, cn, co, cp, ef, cq int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cy, cD, cG, cM, cR, cU, c6, db, de, dk, dp, ds
	cr = m.G0
	b = cr - 64
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aQ {
	case 0:
		goto A
	case 1, 2, 3, 4, 5, 6:
		goto i
	case 7:
		goto B
	default:
	}
	if aQ == 67 {
		goto d
	}
i:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dE&4294967167 != 67 {
		goto C
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
D:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dK
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cv != 195 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = base.I32_trunc_sat_f64_u(dC)
	i = *(*int32)(unsafe.Add(a, uint32(h+X)))
	aR = i << 1
	aS = aR + 6
	if uint32(aS) < 8193 {
		goto E
	}
	aT = 67
	cw = m.G0
	j = cw - 32
	m.G0 = j
	u = aS
j:
	cx = *(*int32)(unsafe.Add(a, _consts[11]))
	if cx != 0 {
		goto F
	}
	Fn1987(m)
	a = m.M
	goto j
d:
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c0 != 0 {
		goto G
	}
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l3))) = b6
G:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV&4294967167 != 67 {
		goto H
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dX
I:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d1
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c2 != 1 {
		goto J
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d3
K:
	e = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(e, e) != 0 {
		goto L
	}
	f = math.Float64frombits(uint64(0x7ff0000000000000))
b:
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if b7 != 195 {
		bM = bL
		cq = b7
		goto k
	}
	aj = base.I32_trunc_sat_f64_u(bL)
	n = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	a8 = n << 1
	a9 = a8 + 6
	if uint32(a9) < 8193 {
		goto M
	}
	ba = 67
	c4 = m.G0
	o = c4 - 32
	m.G0 = o
	w = a9
l:
	c5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if c5 != 0 {
		goto N
	}
	Fn1987(m)
	a = m.M
	goto l
B:
	dB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dB) != 0 {
		goto i
	}
	Fn1983(m, 42, 41552)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1983(m, 42, 41552)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
C:
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	Fn566(m, b+48, b+32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(h+l))) = i
	if i == 0 {
		goto m
	}
	a1 = i & 3
	if uint32(i) < 4 {
		ag = 0
		goto O
	}
	a2 = 0
	ad = l
	ae = X
P:
	D = h + ad
	E = 4
	F = h + ae
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cV)
	a3 = 6
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a3))) = uint16(cW)
	a4 = 8
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F+a3))))
	*(*uint16)(unsafe.Add(a, uint32(D+a4))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cY)
	af = a2 + E
	if i&-4 != af {
		a2 = af
		ad = ad + a4
		ae = ae + E
		goto P
	}
	if a1 == 0 {
		goto m
	}
	ag = af
O:
	a5 = 4
	ah = ag + X + h + a5
	ai = l + ag<<1 + h + a5
	a6 = a1
Q:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(cZ)
	a7 = a6 + -1
	if a7 != 0 {
		ah = ah + 1
		ai = ai + 2
		a6 = a7
		goto Q
	}
m:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(l)
	goto d
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR+13)>>3))+uint32(_consts[76]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[15]))))
	aa = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	cH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	if uint32(cH) <= uint32(B) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16]))) = B + aX
	cI = *(*int32)(unsafe.Add(a, _consts[18]))
	cJ = 67
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(B)>>4)))) = uint8(cJ)
	l = B
	goto e
S:
	l = aV
	goto e
T:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cE
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	dP = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dP) >> 20)
	cF = *(*int32)(unsafe.Add(a, _consts[80]))
	cG = Fn1957(m, cF, 33561946, j)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = j + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16]))) = A + aU
	cC = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(A)>>4)))) = uint8(aT)
	aV = A
	goto n
F:
	cy = 0
	dL = *(*int64)(unsafe.Add(a, _consts[81]))
	dM = *(*int64)(unsafe.Add(a, _consts[82]))
	bO = dL + dM
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	dN = *(*int64)(unsafe.Add(a, _consts[84]))
	if dN < 51 {
		aG = aE
		goto V
	}
	dO = *(*int64)(unsafe.Add(a, _consts[85]))
	bP = dO << 1
	bQ = 134217728
	if bP < bQ {
		goto W
	}
	aF = bQ
X:
	if aE < aF {
		goto Y
	}
	bR = aE
Z:
	aG = bR
V:
	bS = 134217728
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(bT) < uint64(bS) {
		goto aa
	}
	T = 0
ab:
	bU = 1048576
	if uint64(bU) < uint64(T) {
		goto ac
	}
	bV = bU
ad:
	if uint64(T) < uint64(aG) {
		goto ae
	}
	bW = aG
af:
	if bO < bW {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, bO)
	a = m.M
ag:
	if uint32(u) < 8193 {
		goto ah
	}
	cz = Fn2007(m, u, aT)
	a = m.M
	aV = cz
	goto n
W:
	aF = bP
	goto X
Y:
	bR = aF
	goto Z
aa:
	T = int64(uint64(bS-bT) >> 2)
	goto ab
ac:
	bV = T
	goto ad
ae:
	bW = bV
	goto af
ah:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[76]))))
	cA = Fn2005(m, Y)
	a = m.M
	if cA == 0 {
		goto T
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[15]))))
	Z = Y * 12
	A = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	cB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[17])))
	if uint32(cB) <= uint32(A) {
		u = aU
		goto j
	}
	goto U
R:
	aY = 67
	cK = m.G0
	k = cK - 32
	m.G0 = k
	v = aX
o:
	cL = *(*int32)(unsafe.Add(a, _consts[11]))
	if cL != 0 {
		goto ai
	}
	Fn1987(m)
	a = m.M
	goto o
aj:
	l = a0
	goto e
ak:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cS
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	dU = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dU) >> 20)
	cT = *(*int32)(unsafe.Add(a, _consts[80]))
	cU = Fn1957(m, cT, 33561946, k)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = k + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16]))) = C + aZ
	cQ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(C)>>4)))) = uint8(aY)
	a0 = C
	goto p
ai:
	cM = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[81]))
	dR = *(*int64)(unsafe.Add(a, _consts[82]))
	bX = dQ + dR
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	dS = *(*int64)(unsafe.Add(a, _consts[84]))
	if dS < 51 {
		aJ = aH
		goto am
	}
	dT = *(*int64)(unsafe.Add(a, _consts[85]))
	bY = dT << 1
	bZ = 134217728
	if bY < bZ {
		goto an
	}
	aI = bZ
ao:
	if aH < aI {
		goto ap
	}
	b0 = aH
aq:
	aJ = b0
am:
	b1 = 134217728
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(b2) < uint64(b1) {
		goto ar
	}
	U = 0
as:
	b3 = 1048576
	if uint64(b3) < uint64(U) {
		goto at
	}
	b4 = b3
au:
	if uint64(U) < uint64(aJ) {
		goto av
	}
	b5 = aJ
aw:
	if bX < b5 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, bX)
	a = m.M
ax:
	if uint32(v) < 8193 {
		goto ay
	}
	cN = Fn2007(m, v, aY)
	a = m.M
	a0 = cN
	goto p
an:
	aI = bY
	goto ao
ap:
	b0 = aI
	goto aq
ar:
	U = int64(uint64(b1-b2) >> 2)
	goto as
at:
	b4 = U
	goto au
av:
	b5 = b4
	goto aw
ay:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[76]))))
	cO = Fn2005(m, ab)
	a = m.M
	if cO == 0 {
		goto ak
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[15]))))
	ac = ab * 12
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16])))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[17])))
	if uint32(cP) <= uint32(C) {
		v = aZ
		goto o
	}
	goto al
H:
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	Fn566(m, b+48, b+16)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto I
J:
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d5
	Fn740(m, b+48, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto K
L:
	aC = float64(0)
	if base.F64_gt(e, aC)|base.F64_lt(e, aC) != 1 {
		f = aC
		goto b
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		f = e
		goto b
	}
	bJ = float64(0)
	bK = base.F64_trunc(e)
	if base.F64_eq(bK, bJ) != 0 {
		f = bJ
		goto b
	}
	f = bK
	goto b
k:
	dD = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = base.I32_trunc_sat_f64_u(dD)
	bp = *(*int32)(unsafe.Add(a, uint32(c+av)))
	aw = base.I32_trunc_sat_f64_u(bM)
	N = c + aw
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq != -1 {
		r = bq
		goto q
	}
	R = float64(0)
	dy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c+(dy-O)+-4)))
	if P < 0 {
		d = R
		goto c
	}
	y = base.I32_wrap_i64(cq)
	if 83 <= y {
		goto az
	}
	z = 1
f:
	ax = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if -1 < ax {
		goto aA
	}
	if P < O {
		d = R
		goto c
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(P-O), base.F64_convert_i32_u(z)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ay = base.I32_trunc_sat_f64_s(t)
aB:
	if ay < 0 {
		d = R
		goto c
	}
	bv = ay
aC:
	d = base.F64_convert_i32_u(bv)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto s
	}
	r = base.I32_trunc_sat_f64_s(d)
q:
	aD = float64(-1)
	if bp < r {
		S = aD
		goto g
	}
	by = bp - r
	if base.F64_lt(f, base.F64_convert_i32_s(by)) == 0 {
		s = by
		goto t
	}
	bN = float64(0)
	if base.F64_lt(f, bN) != 0 {
		goto aD
	}
	g = f
aE:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto u
	}
	s = base.I32_trunc_sat_f64_s(g)
t:
	if s < 0 {
		S = aD
		goto g
	}
	bB = 2147483647
	if uint32(av) < uint32(bB) {
		goto aF
	}
	bC = bB
aG:
	bD = 2147483647
	if uint32(aw) < uint32(bD) {
		goto aH
	}
	bE = bD
aI:
	az = bC + s<<1 + c + 4
	Q = s
aJ:
	if r < 1 {
		bI = s
		goto aK
	}
	aA = bE + c + 4
	aB = az
	bF = r
aL:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if dz != dA {
		goto aM
	}
	bG = 2
	bH = bF + -1
	if bH != 0 {
		aA = aA + bG
		aB = aB + bG
		bF = bH
		goto aL
	}
	bI = Q
aK:
	S = base.F64_convert_i32_u(bI)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 64
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c+q))) = n
	if n == 0 {
		goto v
	}
	bi = n & 3
	if uint32(n) < 4 {
		as = 0
		goto aN
	}
	ap = aj
	bj = 0
	aq = q
aO:
	J = c + aq
	K = 4
	L = c + ap
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	*(*uint16)(unsafe.Add(a, uint32(J+K))) = uint16(dt)
	bk = 6
	du = int32(*(*uint8)(unsafe.Add(a, uint32(L+5))))
	*(*uint16)(unsafe.Add(a, uint32(J+bk))) = uint16(du)
	bl = 8
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(L+bk))))
	*(*uint16)(unsafe.Add(a, uint32(J+bl))) = uint16(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(L+7))))
	*(*uint16)(unsafe.Add(a, uint32(J+10))) = uint16(dw)
	ar = bj + K
	if n&-4 != ar {
		ap = ap + K
		bj = ar
		aq = aq + bl
		goto aO
	}
	if bi == 0 {
		goto v
	}
	as = ar
aN:
	bm = 4
	at = as + aj + c + bm
	au = q + as<<1 + c + bm
	bn = bi
aP:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(dx)
	bo = bn + -1
	if bo != 0 {
		at = at + 1
		au = au + 2
		bn = bo
		goto aP
	}
v:
	bM = base.F64_convert_i32_u(q)
	cq = 67
	goto k
M:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8+13)>>3))+uint32(_consts[76]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[15]))))
	am = bd * 12
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[16])))
	df = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[17])))
	if uint32(df) <= uint32(H) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[16]))) = H + be
	dg = *(*int32)(unsafe.Add(a, _consts[18]))
	dh = 67
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(H)>>4)))) = uint8(dh)
	q = H
	goto h
aR:
	q = bc
	goto h
aS:
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = dc
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	ea = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(ea) >> 20)
	dd = *(*int32)(unsafe.Add(a, _consts[80]))
	de = Fn1957(m, dd, 33561946, o)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = o + 32
	goto aR
aT:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[16]))) = G + bb
	da = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(G)>>4)))) = uint8(ba)
	bc = G
	goto w
N:
	c6 = 0
	d6 = *(*int64)(unsafe.Add(a, _consts[81]))
	d7 = *(*int64)(unsafe.Add(a, _consts[82]))
	b8 = d6 + d7
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	d8 = *(*int64)(unsafe.Add(a, _consts[84]))
	if d8 < 51 {
		aM = aK
		goto aU
	}
	d9 = *(*int64)(unsafe.Add(a, _consts[85]))
	b9 = d9 << 1
	ca = 134217728
	if b9 < ca {
		goto aV
	}
	aL = ca
aW:
	if aK < aL {
		goto aX
	}
	cb = aK
aY:
	aM = cb
aU:
	cc = 134217728
	cd = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(cd) < uint64(cc) {
		goto aZ
	}
	V = 0
a0:
	ce = 1048576
	if uint64(ce) < uint64(V) {
		goto a1
	}
	cf = ce
a2:
	if uint64(V) < uint64(aM) {
		goto a3
	}
	cg = aM
a4:
	if b8 < cg {
		goto a5
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, b8)
	a = m.M
a5:
	if uint32(w) < 8193 {
		goto a6
	}
	c7 = Fn2007(m, w, ba)
	a = m.M
	bc = c7
	goto w
aV:
	aL = b9
	goto aW
aX:
	cb = aL
	goto aY
aZ:
	V = int64(uint64(cc-cd) >> 2)
	goto a0
a1:
	cf = V
	goto a2
a3:
	cg = cf
	goto a4
a6:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[76]))))
	c8 = Fn2005(m, ak)
	a = m.M
	if c8 == 0 {
		goto aS
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[15]))))
	al = ak * 12
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[16])))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[17])))
	if uint32(c9) <= uint32(G) {
		w = bb
		goto l
	}
	goto aT
aQ:
	bf = 67
	di = m.G0
	p = di - 32
	m.G0 = p
	x = be
x:
	dj = *(*int32)(unsafe.Add(a, _consts[11]))
	if dj != 0 {
		goto a7
	}
	Fn1987(m)
	a = m.M
	goto x
a8:
	q = bh
	goto h
a9:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = dq
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	ef = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(ef) >> 20)
	dr = *(*int32)(unsafe.Add(a, _consts[80]))
	ds = Fn1957(m, dr, 33561946, p)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = p + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[16]))) = I + bg
	do = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(I)>>4)))) = uint8(bf)
	bh = I
	goto y
a7:
	dk = 0
	eb = *(*int64)(unsafe.Add(a, _consts[81]))
	ec = *(*int64)(unsafe.Add(a, _consts[82]))
	ch = eb + ec
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	ed = *(*int64)(unsafe.Add(a, _consts[84]))
	if ed < 51 {
		aP = aN
		goto bb
	}
	ee = *(*int64)(unsafe.Add(a, _consts[85]))
	ci = ee << 1
	cj = 134217728
	if ci < cj {
		goto bc
	}
	aO = cj
bd:
	if aN < aO {
		goto be
	}
	ck = aN
bf:
	aP = ck
bb:
	cl = 134217728
	cm = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(cm) < uint64(cl) {
		goto bg
	}
	W = 0
bh:
	cn = 1048576
	if uint64(cn) < uint64(W) {
		goto bi
	}
	co = cn
bj:
	if uint64(W) < uint64(aP) {
		goto bk
	}
	cp = aP
bl:
	if ch < cp {
		goto bm
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, ch)
	a = m.M
bm:
	if uint32(x) < 8193 {
		goto bn
	}
	dl = Fn2007(m, x, bf)
	a = m.M
	bh = dl
	goto y
bc:
	aO = ci
	goto bd
be:
	ck = aO
	goto bf
bg:
	W = int64(uint64(cl-cm) >> 2)
	goto bh
bi:
	co = W
	goto bj
bk:
	cp = co
	goto bl
bn:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[76]))))
	dm = Fn2005(m, an)
	a = m.M
	if dm == 0 {
		goto a9
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[15]))))
	ao = an * 12
	I = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[16])))
	dn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[17])))
	if uint32(dn) <= uint32(I) {
		x = bg
		goto x
	}
	goto ba
az:
	if !(85 <= uint32(y)) {
		z = 2
		goto f
	}
	if !(87 <= uint32(y)) {
		z = 4
		goto f
	}
	if y == 90 {
		goto bo
	}
	br = 8
bp:
	if y == 89 {
		goto bq
	}
	bs = br
br:
	z = bs
	goto f
bo:
	br = 4
	goto bp
bq:
	bs = 2
	goto br
r:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bs
	}
	bt = 2147483647
bt:
	if base.F64_ne(t, t) != 0 {
		goto bu
	}
	bu = bt
bv:
	ay = bu
	goto aB
aA:
	if ax*z+O <= P {
		bv = ax
		goto aC
	}
	d = R
	goto c
bs:
	bt = -2147483648
	goto bt
bu:
	bu = 0
	goto bv
s:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bw
	}
	bw = 2147483647
bx:
	if base.F64_ne(d, d) != 0 {
		goto by
	}
	bx = bw
bz:
	r = bx
	goto q
bw:
	bw = -2147483648
	goto bx
by:
	bx = 0
	goto bz
u:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bA
	}
	bz = 2147483647
bB:
	if base.F64_ne(g, g) != 0 {
		goto bC
	}
	bA = bz
bD:
	s = bA
	goto t
aD:
	g = bN
	goto aE
bA:
	bz = -2147483648
	goto bB
bC:
	bA = 0
	goto bD
aF:
	bC = av
	goto aG
aH:
	bE = aw
	goto aI
z:
	S = aD
	goto g
aM:
	if 0 < Q {
		az = az + -2
		Q = Q + -1
		goto aJ
	}
	goto z
	goto z
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aH, b, aI, e, aJ, k, c, aK, w, x, X, Y, Z, s, H, aa int32
	var ab, I, t, aL, ac, aM, aN, aO, ad, ae, af, ag, o, aP, y, z int32
	var ah, ai, aj, u, J, ak, al, K, L, am, an, N, A, ao, ap, O int32
	var f, aQ, aR, aS, aq, aT, ar, aU, B, C, P, as, at, au, av, Q int32
	var aV, aW, aX, aY, R, S, aZ, a0, a1 int32
	var aw, a2, D, ax, a3, a4, a5, ay, T, l, az, a6, a7, a8, aA, a9 int64
	var ba, bb, aB, bc, bd, be, bf, j, bg, bh, bi, bj int64
	var bk, p, E, bl, aC, bm, bn, q, U, aD, aE, d, n, F, r, g float64
	var aF, V, G, h, bo, i, aG, W, v float64
	aH = m.G0
	b = aH - 272
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI != 0 {
		goto z
	}
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l3))) = aw
z:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(a2)
	if uint32(e+-92) <= 4294967283 {
		goto A
	}
	aJ = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = k + base.I32_trunc_sat_f64_u(bk)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(k+(aK-w)+-4)))
	if x < aJ {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < X {
		t = X
		goto j
	}
	if 83 <= uint32(e) {
		goto B
	}
	s = 1
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < H {
		goto C
	}
	if x < w {
		goto i
	}
	p = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(s)))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto o
	}
	I = base.I32_trunc_sat_f64_s(p)
D:
	if -1 < I {
		t = I
		goto j
	}
i:
	Fn1983(m, 42, 36816)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1983(m, 42, 36784)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	E = float64(-1)
	if t == 0 {
		v = E
		goto d
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l4)))
	aL = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bl))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aL)
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	ac = t + -1
	aC = base.F64_convert_i32_u(ac)
	aM = Fn2086(m, b+160, b+144)
	a = m.M
	if aM != 1 {
		d = aC
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN != 1 {
		goto E
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = bm
F:
	U = float64(0)
	if base.F64_gt(q, U)|base.F64_lt(q, U) != 1 {
		d = U
		goto e
	}
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto G
	}
	d = q
e:
	n = base.F64_add(d, base.F64_convert_i32_u(t))
	if base.F64_lt(n, float64(0)) != 0 {
		v = E
		goto d
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto H
	}
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto p
	}
	o = base.I32_trunc_sat_f64_s(n)
f:
	F = float64(0)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(k+(aP-y)+-4)))
	if z < 0 {
		g = F
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ah {
		L = ah
		goto q
	}
	if 83 <= uint32(e) {
		goto I
	}
	u = 1
l:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < J {
		goto J
	}
	if z < y {
		g = F
		goto g
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(z-y), base.F64_convert_i32_u(u)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto r
	}
	K = base.I32_trunc_sat_f64_s(r)
K:
	if K < 0 {
		g = F
		goto g
	}
	L = K
q:
	g = base.F64_convert_i32_u(L)
g:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto s
	}
	N = base.I32_trunc_sat_f64_s(g)
L:
	if o < N {
		goto M
	}
	A = N + -1
N:
	if A < 0 {
		v = E
		goto d
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = e & 255
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = base.I32_wrap_i64(ay)
	O = A << 3
	f = A
O:
	switch ao + -67 {
	case 0:
		goto t
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto P
	case 5:
		goto Q
	case 14:
		goto R
	default:
	}
	if ao == 195 {
		goto t
	}
P:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(f)
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn647(m, b+256, b+48, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
m:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+256))
	i = bo
	j = bf
b:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	if j != 1 {
		goto S
	}
	aG = i
T:
	if ay != 1 {
		goto c
	}
	if base.F64_ne(aG, aF) != 0 {
		goto c
	}
u:
	v = base.F64_convert_i32_u(f)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 272
	return
B:
	if !(85 <= uint32(e)) {
		s = 2
		goto k
	}
	if !(87 <= uint32(e)) {
		s = 4
		goto k
	}
	if e == 90 {
		goto U
	}
	Y = 8
V:
	if e == 89 {
		goto W
	}
	Z = Y
X:
	s = Z
	goto k
U:
	Y = 4
	goto V
W:
	Z = 2
	goto X
C:
	if x < H*s+w {
		goto i
	}
	t = H
	goto j
o:
	if base.F64_lt(p, float64(0)) != 0 {
		goto Y
	}
	aa = 2147483647
Z:
	if base.F64_ne(p, p) != 0 {
		goto aa
	}
	ab = aa
ab:
	I = ab
	goto D
Y:
	aa = -2147483648
	goto Z
aa:
	ab = 0
	goto ab
E:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	Fn740(m, b+256, b+128)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		bn = *(*float64)(unsafe.Add(a, uint32(b)+256))
		q = bn
		goto F
	}
a:
	return
G:
	aD = float64(0)
	aE = base.F64_trunc(q)
	if base.F64_eq(aE, aD) != 0 {
		d = aD
		goto e
	}
	d = aE
	goto e
H:
	if base.F64_lt(d, aC) == 0 {
		o = ac
		goto f
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto v
	}
	o = base.I32_trunc_sat_f64_s(d)
	goto f
p:
	if base.F64_lt(n, float64(0)) != 0 {
		goto ac
	}
	ad = 2147483647
ad:
	if base.F64_ne(n, n) != 0 {
		goto ae
	}
	ae = ad
af:
	o = ae
	goto f
ac:
	ad = -2147483648
	goto ad
ae:
	ae = 0
	goto af
v:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ag
	}
	af = 2147483647
ah:
	if base.F64_ne(d, d) != 0 {
		goto ai
	}
	ag = af
aj:
	o = ag
	goto f
ag:
	af = -2147483648
	goto ah
ai:
	ag = 0
	goto aj
I:
	if !(85 <= uint32(e)) {
		u = 2
		goto l
	}
	if !(87 <= uint32(e)) {
		u = 4
		goto l
	}
	if e == 90 {
		goto ak
	}
	ai = 8
al:
	if e == 89 {
		goto am
	}
	aj = ai
an:
	u = aj
	goto l
ak:
	ai = 4
	goto al
am:
	aj = 2
	goto an
r:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ao
	}
	ak = 2147483647
ap:
	if base.F64_ne(r, r) != 0 {
		goto aq
	}
	al = ak
ar:
	K = al
	goto K
J:
	if J*u+y <= z {
		L = J
		goto q
	}
	g = F
	goto g
ao:
	ak = -2147483648
	goto ap
aq:
	al = 0
	goto ar
s:
	if base.F64_lt(g, float64(0)) != 0 {
		goto as
	}
	am = 2147483647
at:
	if base.F64_ne(g, g) != 0 {
		goto au
	}
	an = am
av:
	N = an
	goto L
as:
	am = -2147483648
	goto at
au:
	an = 0
	goto av
M:
	A = o
	goto N
aw:
	v = E
	goto d
c:
	if 0 < f {
		O = O + -8
		f = f + -1
		goto O
	}
	goto aw
ax:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	aZ = Fn2075(m, b+16, b)
	a = m.M
	if aZ == 0 {
		goto c
	}
	goto u
n:
	if S != ap {
		goto c
	}
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(aF) {
		goto u
	}
	goto c
S:
	R = base.I32_wrap_i64(j)
	if R&-129 != 67 {
		S = R
		W = i
		goto n
	}
	if ap&-129 == 67 {
		goto ax
	}
	S = R
	W = i
	goto n
t:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(f)
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn688(m, b+256, b+112, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto m
R:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != -1 {
		Q = ar
		goto w
	}
	G = float64(0)
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(k+(aU-B)+-4)))
	if C < 0 {
		h = G
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < P {
		goto ay
	}
	if C < B {
		h = G
		goto h
	}
	as = C - B
	if 0 <= as {
		at = as
		goto x
	}
	h = G
h:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto y
	}
	Q = base.I32_trunc_sat_f64_s(h)
w:
	if uint32(Q) <= uint32(f) {
		goto az
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k+(f+aV)+4))))
	aG = base.F64_convert_i32_u(aW)
	goto T
Q:
	if f == 2147483647 {
		goto aA
	}
	V = float64(0)
	T = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aQ) <= uint32(f) {
		i = V
		j = T
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aR) <= uint32(f) {
		i = V
		j = T
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+(O+aS))))
	if l == 0 {
		i = V
		j = T
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto aB
	}
	i = base.F64_reinterpret_i64(l)
	j = 1
	goto b
aA:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(f)
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn647(m, b+256, b+80, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto m
aB:
	if l&4398046511104 != 0 {
		aq = b + 256
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	i = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	j = int64(uint64(l)>>43) & 255
	goto b
x:
	h = base.F64_convert_i32_u(at)
	goto h
ay:
	if C < P+B {
		h = G
		goto h
	}
	at = P
	goto x
y:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aC
	}
	au = 2147483647
aD:
	if base.F64_ne(h, h) != 0 {
		goto aE
	}
	av = au
aF:
	Q = av
	goto w
aC:
	au = -2147483648
	goto aD
aE:
	av = 0
	goto aF
az:
	S = 0
	W = float64(0)
	goto n
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, S, aA, aB, aC, r, T, aD, U, V, W, aE, aF, aG, aH, aI int64
	var aJ, E, i, X, aK, aL, aM, aN, k, Y, F, Z, aO, aP, aQ, aR int64
	var aS, aa, aT, aU, aV, s, ab, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6 int64
	var a7, b, a8, g, a9, h, c, ba, t, u, ac, ad, ae, p, G, af int32
	var ag, H, q, bb, bc, bd, ah, be, v, w, I, ai, aj, ak, al, J int32
	var bf, bg, bh, K, am, d, an, l, bi, bj, bk, ao, bl, ap, x, aq int32
	var bm, y, z, L, ar, as, at, au, N, bn, bo, bp, bq, br, av, O int32
	var bs, bt, bu, bv int32
	var bw, n, bx, A, e, aw, B, P, by, o, Q, ax, C, f, R, ay float64
	var az, D float64
	j = 0
	a7 = m.G0
	b = a7 - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 != 0 {
		goto t
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l3))) = S
t:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(aA)
	if uint32(g+-92) <= 4294967283 {
		goto u
	}
	a9 = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = h + base.I32_trunc_sat_f64_u(bw)
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(h+(ba-t)+-4)))
	if u < a9 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ac {
		q = ac
		goto f
	}
	if 83 <= uint32(g) {
		goto v
	}
	p = 1
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < G {
		goto w
	}
	if u < t {
		goto e
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(p)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto i
	}
	H = base.I32_trunc_sat_f64_s(n)
x:
	if -1 < H {
		q = H
		goto f
	}
e:
	Fn1983(m, 42, 36816)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1983(m, 42, 36784)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb != 6 {
		goto y
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	bx = *(*float64)(unsafe.Add(a, uint32(l4)))
	bc = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bx))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(bc)
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	T = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	bd = Fn2086(m, b+240, b+224)
	a = m.M
	if bd != -1 {
		K = 0
		goto z
	}
	if q == 0 {
		goto A
	}
	if g != 81 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != -1 {
		J = ah
		goto j
	}
	A = float64(0)
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(h+(be-v)+-4)))
	if w < 0 {
		e = A
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < I {
		goto C
	}
	if w < v {
		e = A
		goto c
	}
	ai = w - v
	if 0 <= ai {
		aj = ai
		goto k
	}
	e = A
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto l
	}
	J = base.I32_trunc_sat_f64_s(e)
j:
	if J != 0 {
		goto D
	}
	aw = float64(0)
	U = 0
E:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aw
F:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	K = 1
z:
	if uint32(q) <= uint32(K) {
		goto G
	}
	am = g & 255
	d = K
H:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	switch am + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto I
	case 5:
		goto J
	case 14:
		goto K
	default:
	}
	if am == 195 {
		goto m
	}
I:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	ay = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ay
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	Fn647(m, b+336, b+112, b+96)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	D = ay
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1922(m, b+336, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	av = d + 1
	if av < d {
		goto L
	}
	O = av
M:
	if O < q {
		d = O
		goto H
	}
G:
	m.G0 = b + 432
	return
v:
	if !(85 <= uint32(g)) {
		p = 2
		goto g
	}
	if !(87 <= uint32(g)) {
		p = 4
		goto g
	}
	if g == 90 {
		goto N
	}
	ad = 8
O:
	if g == 89 {
		goto P
	}
	ae = ad
Q:
	p = ae
	goto g
N:
	ad = 4
	goto O
P:
	ae = 2
	goto Q
w:
	if u < G*p+t {
		goto e
	}
	q = G
	goto f
i:
	if base.F64_lt(n, float64(0)) != 0 {
		goto R
	}
	af = 2147483647
S:
	if base.F64_ne(n, n) != 0 {
		goto T
	}
	ag = af
U:
	H = ag
	goto x
R:
	af = -2147483648
	goto S
T:
	ag = 0
	goto U
y:
	Fn1983(m, 42, 41888)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1983(m, 42, 41920)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn647(m, b+416, b+208, b+192)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto F
k:
	e = base.F64_convert_i32_u(aj)
	goto c
C:
	if w < I+v {
		e = A
		goto c
	}
	aj = I
	goto k
l:
	if base.F64_lt(e, float64(0)) != 0 {
		goto V
	}
	ak = 2147483647
W:
	if base.F64_ne(e, e) != 0 {
		goto X
	}
	al = ak
Y:
	J = al
	goto j
V:
	ak = -2147483648
	goto W
X:
	al = 0
	goto Y
D:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h+bf)+4)))
	aw = base.F64_convert_i32_u(bg)
	U = 1
	goto E
a:
	return
m:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	az = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = az
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	Fn688(m, b+400, b+176, b+160)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	D = az
	goto h
K:
	Q = base.F64_convert_i32_s(d)
	if -1 < d {
		x = d
		goto Z
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto aa
	}
	ap = 0
ab:
	x = ap
Z:
	ax = float64(0)
	Y = 0
	if base.F64_ne(Q, base.F64_convert_i32_u(x)) != 0 {
		F = Y
		R = ax
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq != -1 {
		N = aq
		goto o
	}
	C = float64(0)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h+(bm-y)+-4)))
	if z < 0 {
		f = C
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < L {
		goto ac
	}
	if z < y {
		f = C
		goto d
	}
	ar = z - y
	if 0 <= ar {
		as = ar
		goto p
	}
	f = C
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto q
	}
	N = base.I32_trunc_sat_f64_s(f)
o:
	if uint32(N) <= uint32(x) {
		F = Y
		R = ax
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h+bn+x)+4)))
	F = 1
	R = base.F64_convert_i32_u(bo)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = R
	D = Q
	goto h
J:
	B = base.F64_convert_i32_s(d)
	if -1 < d {
		l = d
		goto ad
	}
	if base.F64_gt(B, float64(0)) != 0 {
		goto ae
	}
	an = 0
af:
	l = an
ad:
	if 2147483646 < uint32(l) {
		goto r
	}
	if base.F64_ne(B, base.F64_convert_i32_u(l)) != 0 {
		goto r
	}
	P = float64(0)
	E = 0
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bi) <= uint32(l) {
		k = E
		o = P
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bj) <= uint32(l) {
		k = E
		o = P
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int64)(unsafe.Add(a, uint32(h+bk+l<<3)))
	if i == 0 {
		k = E
		o = P
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto ag
	}
	k = 1
	o = base.F64_reinterpret_i64(i)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = o
	D = B
	goto h
ae:
	an = -1
	goto af
s:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	by = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = aN
	o = by
	goto b
r:
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = B
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn647(m, b+336, b+144, b+128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto s
ag:
	if i&4398046511104 != 0 {
		ao = b + 336
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto s
	}
	k = int64(uint64(i)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
aa:
	ap = -1
	goto ab
p:
	f = base.F64_convert_i32_u(as)
	goto d
ac:
	if z < L+y {
		f = C
		goto d
	}
	as = L
	goto p
q:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ah
	}
	at = 2147483647
ai:
	if base.F64_ne(f, f) != 0 {
		goto aj
	}
	au = at
ak:
	N = au
	goto o
ah:
	at = -2147483648
	goto ai
aj:
	au = 0
	goto ak
L:
	O = 2147483647
	goto M
}
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[90])) = 8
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
	Z = Fn1963(m, 2, 32)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Z + cO
	*(*uint8)(unsafe.Add(a, uint32(J)+32)) = uint8(av)
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bO
	bP = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(J))) = bP
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bP
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cP)+33)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cQ)+34)) = uint8(av)
	cR = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = K + 1
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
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
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, _consts[3])) = L
	bu = L
D:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[4]))
	bv = Fn461(m, cV, bu*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = bv
	if bv != 0 {
		goto l
	}
	Fn1119(m)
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
	Fn1986(m, 33561643)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	co = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	cp = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, _consts[91])) = cp
	dL = *(*int64)(unsafe.Add(a, _consts[92]))
	dM = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[92])) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = dL
	dN = *(*int64)(unsafe.Add(a, _consts[93]))
	dO = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, _consts[93])) = dO
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = dN
	cq = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, _consts[94])) = cq
	H = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if H == co {
		goto g
	}
	cr = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a8 == cr {
		goto g
	}
	if uint32(H) < uint32(a8) {
		goto N
	}
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	a9 = int32(uint32(H) >> 5)
	ba = cs + a9&134217472 + a9&224
	dP = *(*int64)(unsafe.Add(a, uint32(ba)))
	dQ = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if dP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&(dQ^-1) == 0 {
		goto g
	}
N:
	ct = *(*int32)(unsafe.Add(a, _consts[13]))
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
	dR = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	Fn1981(m, b+184)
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
	Fn1986(m, 33561643)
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
	bR = Fn1985(m, aF, g)
	a = m.M
	n = bR
f:
	if n < 1 {
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if bZ == bY {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE+175)>>3))+uint32(_consts[76]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[15]))))
	af = aG * 12
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	if uint32(bS) <= uint32(u) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16]))) = u + P
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bW+u, bV, P)
	n = u
	goto f
W:
	bX = Fn1985(m, P, g)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(n)>>4)))) = uint8(g)
	goto c
R:
	if n&8191 != 0 {
		goto c
	}
	goto p
Q:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = C + 1
	cc = *(*int32)(unsafe.Add(a, _consts[3]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, _consts[3])) = D
	aX = D
ae:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = Fn461(m, cf, aX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = aY
	if aY != 0 {
		goto q
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	a6 = E
	a7 = F
	goto n
b:
	cm = Fn2102(m, f)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a3 == ci {
		goto b
	}
	if uint32(G) < uint32(a3) {
		goto ak
	}
	cj = *(*int32)(unsafe.Add(a, _consts[12]))
	a4 = int32(uint32(G) >> 5)
	a5 = cj + a4&134217472 + a4&224
	dJ = *(*int64)(unsafe.Add(a, uint32(a5)))
	dK = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	if dJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(G)>>4)))%64))&(dK^-1) == 0 {
		goto b
	}
ak:
	ck = *(*int32)(unsafe.Add(a, _consts[13]))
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
	cw = Fn1985(m, bc, ao)
	a = m.M
	s = cw
r:
	if s < 1 {
		goto d
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	if cC == cB {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, _consts[41]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	V = cM + s
	*(*int32)(unsafe.Add(a, uint32(V)+116)) = s
	cN = *(*int32)(unsafe.Add(a, uint32(V)+116))
	bg = B
	d = V
	I = V
	bh = cN
	goto z
al:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb+175)>>3))+uint32(_consts[76]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[15]))))
	ap = bd * 12
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[16])))
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	if !(uint32(cx) <= uint32(U)) {
		*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[16]))) = U + be
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[18]))
		*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(U)>>4)))) = uint8(cy)
		s = U
		goto r
	}
	cA = Fn1985(m, be, ao)
	a = m.M
	s = cA
	goto r
s:
	cL = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(ao)
	goto d
an:
	if s&8191 != 0 {
		goto d
	}
	goto s
am:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[42]))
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
	cW = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	da = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, _consts[91])) = da
	em = *(*int64)(unsafe.Add(a, _consts[92]))
	en = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, _consts[92])) = en
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = em
	eo = *(*int64)(unsafe.Add(a, _consts[93]))
	ep = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, _consts[93])) = ep
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eo
	db = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, _consts[94])) = db
	O = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if O == c9 {
		goto h
	}
	dc = 0
	bH = *(*int32)(unsafe.Add(a, _consts[11]))
	if bH == dc {
		goto h
	}
	if uint32(O) < uint32(bH) {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, _consts[12]))
	bI = int32(uint32(O) >> 5)
	bJ = dd + bI&134217472 + bI&224
	eq = *(*int64)(unsafe.Add(a, uint32(bJ)))
	er = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(O)>>4)))%64))&(er^-1) == 0 {
		goto h
	}
aq:
	de = *(*int32)(unsafe.Add(a, _consts[13]))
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
	eu = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	Fn883(m, b+256, b+104, b+88)
	a = m.M
	goto e
ar:
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = t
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
	Fn806(m, b+272, b+56, b+40)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		ay = by
		goto m
	}
	goto e
a:
	c2 = Fn2102(m, e)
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
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	if bB == cY {
		goto a
	}
	if uint32(N) < uint32(bB) {
		goto at
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[12]))
	bC = int32(uint32(N) >> 5)
	bD = cZ + bC&134217472 + bC&224
	ec = *(*int64)(unsafe.Add(a, uint32(bD)))
	ed = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if ec&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(N)>>4)))%64))&(ed^-1) == 0 {
		goto a
	}
at:
	c0 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2097(m, b+24, aa, b+8)
	a = m.M
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bE = 0
	A = Fn2099(m, 247, c6, bE)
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
	Fn23(m, az, bL)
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
func Fn1991(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, ak, al, g, am, D, E, h, q, an, F, G, H, I, J int32
	var ao, ap, K, L, r, aq, d, N, ar, s, e, O, b, i, j, P int32
	var t, Q, u, v, w, R, k, S, l, c, x, T, y, U, V, W int32
	var X, Y, Z, z, aa, n, f, ab, ac, ad, ae, af, ag, A, ah, ai int32
	var o int32
	var p, as, at, au, av, aw, aj, ax, ay int64
	_, _ = ak, an
	if l0 != 1 {
		goto j
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[95]))
	if C == B {
		o = B
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[96]))
	g = int32(uint32(al) >> 6)
	am = *(*int32)(unsafe.Add(a, _consts[78]))
	D = int32(uint32(am) >> 19)
	if uint32(D) < uint32(g) {
		goto b
	}
	E = D - g + 1
	h = g<<3 + 33742512
	q = 0 - g<<6
k:
	p = *(*int64)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto l
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = C + -1
	*(*int64)(unsafe.Add(a, uint32(h))) = (p + -1) & p
	F = base.I32_wrap_i64(base.I64_ctz(p)) - q
	*(*int32)(unsafe.Add(a, _consts[96])) = F + 1
	return F
a:
	return o
j:
	if 16 < uint32(l0) {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))))
	if I == 0 {
		goto c
	}
	J = I + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = uint8(J)
	ao = *(*int32)(unsafe.Add(a, uint32(l0<<5+J&255<<2)+uint32(_consts[98])))
	o = ao
	goto a
b:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = H
	return H
l:
	G = E + -1
	if G != 0 {
		E = G
		h = h + 8
		q = q + -64
		goto k
	}
	goto b
c:
	ap = 0
	K = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(K) < uint32(l0) {
		o = ap
		goto a
	}
	L = 0
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	d = int32(uint32(aq) >> 13)
	if uint32(d) < uint32(r) {
		goto m
	}
	N = d
n:
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	s = int32(uint32(ar) >> 13)
	if uint32(r) < uint32(s) {
		goto o
	}
	e = d
p:
	if uint32(s) <= uint32(e) {
		k = L
		goto d
	}
	O = 0
	b = e
	i = O
	j = O
q:
	P = b & 63
	if P|i != 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[100])))
	if as != 0 {
		goto e
	}
	u = b | 63
	v = 0
	w = j
f:
	R = u + 1
	if uint32(R) < uint32(s) {
		b = R
		i = v
		j = w
		goto q
	}
	k = 0
d:
	if k != 0 {
		aa = L
		n = k
		goto r
	}
	if uint32(e) <= uint32(d) {
		goto g
	}
	S = 0
	l = S
	c = d
	x = S
s:
	T = c & 63
	if T|l != 0 {
		goto t
	}
	au = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[100])))
	if au == 0 {
		goto u
	}
t:
	av = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[100])))
	if int64(uint64(av)>>(uint(base.I64_extend_i32_u(T))%64))&1 == 0 {
		V = c
		goto h
	}
	if l != 0 {
		goto v
	}
	y = c
w:
	U = l + 1
	if U != l0 {
		W = U
		X = c
		Y = y
		goto i
	}
	z = y
x:
	aa = base.B2i32(z == 0)
	n = z
r:
	if aa != 0 {
		o = 0
		goto a
	}
	if l0 == 0 {
		goto y
	}
	f = n
	ab = l0 & -2
z:
	ac = 3
	ad = 536870904
	ae = int32(uint32(f)>>(uint(ac)%32)) & ad
	aw = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[100])))
	aj = -2
	*(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[100]))) = aw & base.I64_rotl(aj, base.I64_extend_i32_u(f))
	af = f + 1
	ag = int32(uint32(af)>>(uint(ac)%32)) & ad
	ax = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[100]))) = ax & base.I64_rotl(aj, base.I64_extend_i32_u(af))
	A = f + 2
	ah = ab + -2
	if ah != 0 {
		f = A
		ab = ah
		goto z
	}
	if l0&1 == 0 {
		goto A
	}
	ai = int32(uint32(A)>>3) & 536870904
	ay = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[100]))) = ay & base.I64_rotl(int64(-2), base.I64_extend_i32_u(A))
A:
	*(*int32)(unsafe.Add(a, _consts[95])) = K - l0
y:
	*(*int32)(unsafe.Add(a, _consts[99])) = n + l0
	return n
m:
	N = r
	goto n
o:
	e = N
	goto p
e:
	at = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[100])))
	if base.B2i32(int64(uint64(at)>>(uint(base.I64_extend_i32_u(P))%64))&1 == 0) != 0 {
		u = b
		v = 0
		w = j
		goto f
	}
	if i != 0 {
		goto B
	}
	t = b
C:
	Q = i + 1
	if Q == l0 {
		k = t
		goto d
	}
	u = b
	v = Q
	w = t
	goto f
B:
	t = j
	goto C
g:
	z = 0
	goto x
i:
	Z = X + 1
	if uint32(Z) < uint32(e) {
		l = W
		c = Z
		x = Y
		goto s
	}
	goto g
h:
	W = 0
	X = V
	Y = x
	goto i
u:
	V = c | 63
	goto h
v:
	y = x
	goto w
}
