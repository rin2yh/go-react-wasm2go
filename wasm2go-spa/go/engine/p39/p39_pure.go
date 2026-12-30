package p39

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p38"
	"unsafe"
)

func Fn127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, ar, as, t, at, au, D, E, av, aw, ax, ay, az, F, aA, aB int64
	var aC, aD, aE, G, g, H, I, aF, aG, aH, aI, aJ, aK, aL, J, h int64
	var K, L, aM, aN, aO, aP, aQ, aR, aS, u, aT, aU, aV, aW, N, O int64
	var aX, aY, aZ, a0, a1, P, a2, a3, a4, Q, R, S, f, T, U, V int64
	var a5, e, a6, a7, a8, a9 int64
	var ba, b, bb, W, i, bc, bd, be, bf, bg, bh, X, Y, Z, bi, j int32
	var bj, bk, c, aa, v, bl, bm, bn, ab, bo, k, bp, bq, d, ac, w int32
	var br, bs, bt, ad, bu, x, bv, bw, ae, bx, by, bz, bA, af, ag, ah int32
	var bB, bC, bD, ai, aj, ak, y, q, bE, bF, bG, o, r, al, bH, bI int32
	var bJ, bK, bL int32
	var z, bM, bN, s, am, l, an, A, ao, bO, bP, bQ, bR, bS, B, n float64
	var ap, C, aq float64
	p = 0
	ba = m.G0
	b = ba - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	Fn2612(m, b+768, b+448, 68440, 1439216)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	z = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = z
	W = base.I32_trunc_sat_f64_u(z)
	i = base.I32_wrap_i64(t)
	if i != 7 {
		goto f
	}
	if W != 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc != 7 {
		goto g
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bM) != 0 {
		goto g
	}
	s = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = s
	am = float64(0)
	if base.F64_gt(s, am)|base.F64_lt(s, am) != 1 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf == 0 {
		goto l
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	E = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = E
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn1139(m, b+720, b+64, b+48, -1554927784)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if ax == 1 {
		X = b + 720
		goto m
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	Fn1001(m, b+672, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	X = b + 672
m:
	l = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
o:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(Z | 4194816)
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn1531(m, b+768, b+16, 32800, b, 1439360, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 784
	return
a:
	return
p:
	Fn2501(m, 42, 67560)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = 72
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	y = aj * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(bE) <= uint32(q) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = q + ak
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(q)>>4)))) = uint8(ai)
	o = q
s:
	r = bD + o
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o + 16
	al = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	R = 4643703797028225024
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	Fn2574(m, o, al, b+240)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	T = 4643703797028225024
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(o)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	Fn776(m, b+736, b+224, b+208, b+192, b+176)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	Fn984(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	Fn2499(m, b+96)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i == 6 {
		goto h
	}
	if i != 33 {
		goto t
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	j = b + 656
	bj = 0
	bk = m.G0
	c = bk - 48
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(b+432)))
	v = aa + base.I32_trunc_sat_f64_u(bO)
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if bl == bj {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bm != 0 {
		goto v
	}
u:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
d:
	I = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF
	ab = base.I32_wrap_i64(I)
	if ab == 33 {
		goto w
	}
	if ab != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
i:
	m.G0 = c + 48
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	bo = Fn2593(m, b+416, 7560, 8)
	a = m.M
	if bo != 0 {
		goto h
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	k = b + 640
	bp = 0
	bq = m.G0
	d = bq - 48
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(b+400)))
	w = ac + base.I32_trunc_sat_f64_u(bQ)
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if br == bp {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bs != 0 {
		goto z
	}
y:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = J
e:
	L = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aM
	ad = base.I32_wrap_i64(L)
	if ad == 33 {
		goto A
	}
	if ad != 6 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
j:
	m.G0 = d + 48
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	bu = Fn2593(m, b+384, 7576, 6)
	a = m.M
	x = base.B2i32(bu == 0)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(x)
	if x != 0 {
		goto q
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bv != 7 {
		goto D
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto b
	}
D:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	Fn2612(m, b+768, b+368, 68440, 1439432)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+768))
	u = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = B
	if u != 1 {
		goto E
	}
	if t != 1 {
		goto b
	}
	if base.F64_ne(B, z) != 0 {
		goto b
	}
	goto c
g:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn2612(m, b+736, b+80, 68440, 1439288)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+744))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+736))
	s = base.F64_convert_i32_u(base.B2i32(be != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bN) != 0))
	goto k
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		Y = 0
		goto F
	}
	an = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), an)), l)
	if base.F64_lt(A, float64(0)) != 0 {
		goto G
	}
	ao = A
H:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
F:
	Z = Y
	goto o
G:
	ao = base.F64_add(A, an)
	goto H
t:
	x = base.B2i32(uint32(i&-5) < 3) | base.B2i32(i&-129 == 67)
	goto C
v:
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(aa+bn)))
	if g == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2482(m, c+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto i
w:
	aG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aH
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bP = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bP))
	goto i
z:
	bt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(ac+bt)))
	if h == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = K
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
B:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto j
A:
	aN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	bR = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bR))
	goto j
b:
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by == 0 {
		goto p
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	O = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	Fn1139(m, b+720, b+320, b+304, -1554927784)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if aZ == 1 {
		af = b + 720
		goto I
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	Fn1001(m, b+672, b+288)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	af = b + 672
I:
	n = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
K:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(ah | 4194816)
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Fn1531(m, b+768, b+272, 32800, b+256, 1439504, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
E:
	ae = base.I32_wrap_i64(u)
	if ae&-129 != 67 {
		goto L
	}
	if i&-129 == 67 {
		goto M
	}
L:
	if ae != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(B) != W {
		goto b
	}
	goto c
M:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	bx = Fn2594(m, b+352, b+336)
	a = m.M
	if bx != 0 {
		goto c
	}
	goto b
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ag = 0
		goto N
	}
	ap = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ap)), n)
	if base.F64_lt(C, float64(0)) != 0 {
		goto O
	}
	aq = C
P:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
N:
	ah = ag
	goto K
O:
	aq = base.F64_add(C, ap)
	goto P
r:
	bG = Fn2503(m, ak, ai)
	a = m.M
	o = bG
	goto s
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, ab, ac, e, ad, ae, B, C, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, f, av, aw, ax, ay, D, E int64
	var az, F, aA, aB, aC, G, g, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, H, I, aV, J, aW, aX, aY int64
	var s, aZ, a0, a1, a2, K, L, a3, a4, a5, a6, N, O, a7, a8, P int64
	var a9, ba, bb, bc, bd, be, t, o, bf, bg, bh, u int64
	var bi, b, v, k, Q, p, w, x, q, R, S, bj, bk, bl, bm, bn int32
	var bo, T, h, bp, bq, br, U, bs, bt, V, i, bu, bv, bw, W, bx int32
	var by, bz, bA, X, bB, y, bC, bD, bE, bF int32
	var bG, Y, Z, c, j, aa, l, bH, bI, bJ, z, r, bK, A float64
	d = 0
	bi = m.G0
	b = bi - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == d {
		goto l
	}
	if n&4294967167 == 67 {
		goto l
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = base.I32_trunc_sat_f64_u(bG)
	if base.B2i32(n != 7)|base.B2i32(v != 0) != 0 {
		goto w
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
m:
	m.G0 = b + 576
	return
w:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = k + l1
	Y = *(*float64)(unsafe.Add(a, uint32(Q)+1656))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = Y
	p = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1664)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(p)
	w = base.I32_trunc_sat_f64_u(Y)
	if p != 7 {
		goto n
	}
	if w != 0 {
		goto n
	}
	o = 7
	r = float64(0)
x:
	if o != 7 {
		u = o
		A = r
		goto o
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		u = o
		A = r
		goto o
	}
y:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn2612(m, b+560, b, 30496, 1224800)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+560))
	u = bh
	A = bK
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	goto m
n:
	x = k + v
	q = k + w
	Z = float64(0)
	R = base.I32_wrap_i64(n)
	S = 67
	c = Z
	e = 7
	j = Z
z:
	if p == 72 {
		goto A
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	Fn1690(m, b+560, b+384)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+560))
	B = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aa
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	if B != C {
		goto B
	}
	if base.F64_lt(c, aa) != 0 {
		goto p
	}
q:
	if e == 0 {
		goto y
	}
	o = e
	r = j
	goto x
b:
	G = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if R != 72 {
		goto C
	}
	if G != 1 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(l)
D:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(l, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bu) <= uint32(i) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bv) <= uint32(i) {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+bw+i<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	if base.I32_wrap_i64(I) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(v)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	Fn1583(m, b+464, b+128, i)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
F:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
f:
	s = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if s == 0 {
		t = e
		z = j
		goto g
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	X = base.I32_trunc_sat_f64_u(bH)
	if s != 7 {
		goto G
	}
	if X == 0 {
		t = e
		z = j
		goto g
	}
G:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	bB = Fn2593(m, b+112, 98440, 4)
	a = m.M
	if bB == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681501158500466688
	goto m
I:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	h = base.I32_trunc_sat_f64_u(c)
J:
	if 2147483646 < uint32(h) {
		goto u
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bp) <= uint32(h) {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bq) <= uint32(h) {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+br+h<<3)))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	az = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	if base.I32_wrap_i64(E) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(w)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	Fn1583(m, b+480, b+240, h)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
L:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	goto b
A:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(c, base.F64_convert_i32_u(bo)) != 0 {
		goto I
	}
	goto q
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = c
	if p&127 != S {
		goto M
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn1086(m, b+560, b+304, b+288)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	goto b
B:
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	bk = Fn2606(m, b+368, b+352)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		goto q
	}
	goto p
M:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	Fn1683(m, b+560, b+336, b+320)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	goto b
t:
	if base.F64_gt(c, float64(0)) != 0 {
		goto N
	}
	T = 0
O:
	h = T
	goto J
N:
	T = -1
	goto O
h:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	goto i
u:
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	Fn1683(m, b+496, b+272, b+256)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
K:
	if f&4398046511104 != 0 {
		U = b + 560
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
d:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	goto e
c:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	Fn1683(m, b+560, b+192, b+176)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	goto f
C:
	if R&-129 != S {
		goto c
	}
	if G != 1 {
		goto c
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	Fn1086(m, b+560, b+224, b+208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	goto f
r:
	if base.F64_gt(l, float64(0)) != 0 {
		goto P
	}
	V = 0
Q:
	i = V
	goto D
P:
	V = -1
	goto Q
s:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn1683(m, b+560, b+160, b+144)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	goto f
E:
	if g&4398046511104 != 0 {
		W = b + 560
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	c = base.F64_add(c, float64(1))
	e = t
	j = z
	goto z
H:
	if e == 0 {
		goto R
	}
	if e != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto v
	}
R:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
j:
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	t = be
	z = bJ
	goto g
v:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = j
	y = base.I32_wrap_i64(s)
	if y < 6 {
		goto k
	}
	if base.B2i32(X == 0)&base.B2i32(y == 7) != 0 {
		goto k
	}
	if y|128 == 195 {
		goto k
	}
	K = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn1127(m, b+560, b+96, b+80)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a6
k:
	N = 4679929406628560896
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	Fn1168(m, b+560, b+64, b+48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	if e != 1 {
		goto S
	}
	if P == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
		bI = *(*float64)(unsafe.Add(a, uint32(b)+464))
		*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(j, bI)
		goto j
	}
S:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	Fn1501(m, b+512, b+32, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, z, aY, aZ, a0, a1, a2, a3, A, a4, a5, a6, n, a7, a8, B int64
	var C, a9, ba, bb, bc, bd, be, bf, D, bg, bh, bi, E, F, bj, bk int64
	var G, bl, bm, bn, bo, bp, H, bq, br, bs, bt, bu, I, bv, bw, J int64
	var bx, by, bz, K, L, bA, bB, N, bC, bD, bE, O, bF, bG, bH, P int64
	var Q, R, S, bI, bJ, bK, bL, bM, bN, T, U, V int64
	var bO, b, bP, bQ, bR, W, X, Y, bS, bT, Z, aa, ab, bU, bV, ac int32
	var ad, ae, bW, af, ag, bX, ah, bY, bZ, ai, aj, ak, b0, al, am, b1 int32
	var b2, b3, an, ao, ap, aq, ar, b4, b5, as, at, au, av, aw, b6, ax int32
	var ay, b7, b8, b9, ca, cb int32
	var cc, g, az, p, aA, h, aB, q, aC, c, i, aD, r, aE, cd, e float64
	var aF, s, aG, ce, aH, j, aI, t, aJ, cf, f, aK, u, aL, cg, k float64
	var aM, v, aN, aO, w, aP, aQ, o, aR, l, aS, x, aT, aU, y, aV float64
	var aW, aX float64
	_ = bS
	d = 0
	bO = m.G0
	b = bO - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
g:
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if z != 7 {
		goto h
	}
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cc) == 0 {
		goto c
	}
h:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	Fn2612(m, b+608, b+400, 87824, 1361816)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	Fn2612(m, b+544, b+384, 88024, 1361888)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	if A == 1 {
		W = b + 608
		goto i
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	Fn1001(m, b+544, b+368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	W = b + 544
i:
	g = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bS = base.B2i32(n == 1)
	if n == 1 {
		Z = l2
		goto l
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	Fn1001(m, b+528, b+352)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Z = b + 528
l:
	h = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
n:
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if n != 1 {
		goto o
	}
	if base.F64_eq(c, base.F64_convert_i32_s(ab&Y)) != 0 {
		goto p
	}
o:
	if z == 0 {
		goto q
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	C = 4680785376430784512
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn1139(m, b+592, b+224, b+208, 652843861)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bb == 1 {
		ac = b + 592
		goto r
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn1001(m, b+528, b+192)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ac = b + 528
r:
	i = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
t:
	if n == 1 {
		e = c
		goto u
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	Fn1001(m, b+480, b+176)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = cd
u:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
w:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(ag | ae)
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn1531(m, b+544, b+160, 88024, b+144, 1361960, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	if E != 7 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	ce = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ah = base.I32_trunc_sat_f64_u(ce)
	if ah != 0 {
		goto y
	}
	aH = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aH
	if ah != 0 {
		goto e
	}
d:
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S != 1 {
		goto A
	}
	if R != 1 {
		goto b
	}
	if base.F64_eq(aW, aX) != 0 {
		goto c
	}
b:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	Fn2612(m, b+544, b, 4488, 1362248)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	goto g
c:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 640
	return
B:
	Fn2501(m, 42, 67560)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2501(m, 42, 67560)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 67560)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		X = 0
		goto D
	}
	az = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), az)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto E
	}
	aA = p
F:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
D:
	Y = X
	goto k
E:
	aA = base.F64_add(p, az)
	goto F
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aa = 0
		goto G
	}
	aB = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aB)), h)
	if base.F64_lt(q, float64(0)) != 0 {
		goto H
	}
	aC = q
I:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
G:
	ab = aa
	goto n
H:
	aC = base.F64_add(q, aB)
	goto I
p:
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	if I != 7 {
		goto f
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cg) != 0 {
		goto f
	}
	o = float64(0)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = o
	aR = float64(0)
	if base.F64_gt(o, aR)|base.F64_lt(o, aR) != 1 {
		goto d
	}
	if I == 0 {
		goto B
	}
	K = 4680785376430784512
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Fn1139(m, b+544, b+304, b+288, 652843861)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	if N == 1 {
		as = b + 560
		goto K
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	Fn1001(m, b+528, b+272)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	as = b + 528
K:
	l = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
M:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
O:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(aw | au)
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	bF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	bH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	Fn1531(m, b+544, b+256, 88024, b+240, 1362176, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	goto d
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ad = 0
		goto P
	}
	aD = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aD)), i)
	if base.F64_lt(r, float64(0)) != 0 {
		goto Q
	}
	aE = r
R:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
P:
	ae = ad
	goto t
Q:
	aE = base.F64_add(r, aD)
	goto R
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		af = 0
		goto S
	}
	aF = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aF)), e)
	if base.F64_lt(s, float64(0)) != 0 {
		goto T
	}
	aG = s
U:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
S:
	ag = af
	goto w
T:
	aG = base.F64_add(s, aF)
	goto U
e:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	G = 4680785376430784512
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn1139(m, b+560, b+128, b+112, 652843861)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if bl == 1 {
		ai = b + 560
		goto V
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	Fn1001(m, b+544, b+96)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ai = b + 544
V:
	j = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
X:
	if n == 1 {
		f = c
		goto Y
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn1001(m, b+528, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+528))
	f = cf
Y:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(am | ak)
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	Fn1531(m, b+576, b+64, 88024, b+48, 1362032, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4607182418800017408
	if E == 0 {
		goto C
	}
	goto e
y:
	aH = float64(1)
	goto z
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aj = 0
		goto ab
	}
	aI = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aI)), j)
	if base.F64_lt(t, float64(0)) != 0 {
		goto ac
	}
	aJ = t
ad:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
ab:
	ak = aj
	goto X
ac:
	aJ = base.F64_add(t, aI)
	goto ad
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		al = 0
		goto ae
	}
	aK = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aK)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto af
	}
	aL = u
ag:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
ae:
	am = al
	goto aa
af:
	aL = base.F64_add(u, aK)
	goto ag
f:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	Fn2612(m, b+544, b+336, 88024, 1362104)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	if J == 1 {
		an = b + 592
		goto ah
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	Fn1001(m, b+544, b+320)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	an = b + 544
ah:
	k = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aj:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
al:
	if base.F64_ne(c, base.F64_convert_i32_s(ar&ap)) != 0 {
		goto am
	}
	aQ = float64(0)
an:
	o = aQ
	goto J
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ao = 0
		goto ao
	}
	aM = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aM)), k)
	if base.F64_lt(v, float64(0)) != 0 {
		goto ap
	}
	aN = v
aq:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
ao:
	ap = ao
	goto aj
ap:
	aN = base.F64_add(v, aM)
	goto aq
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		aq = 0
		goto ar
	}
	aO = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aO)), c)
	if base.F64_lt(w, float64(0)) != 0 {
		goto as
	}
	aP = w
at:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
ar:
	ar = aq
	goto al
as:
	aP = base.F64_add(w, aO)
	goto at
am:
	aQ = float64(1)
	goto an
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		at = 0
		goto au
	}
	aS = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aS)), l)
	if base.F64_lt(x, float64(0)) != 0 {
		goto av
	}
	aT = x
aw:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
au:
	au = at
	goto M
av:
	aT = base.F64_add(x, aS)
	goto aw
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		av = 0
		goto ax
	}
	aU = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aU)), c)
	if base.F64_lt(y, float64(0)) != 0 {
		goto ay
	}
	aV = y
az:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ax:
	aw = av
	goto O
ay:
	aV = base.F64_add(y, aU)
	goto az
A:
	ax = base.I32_wrap_i64(R)
	ay = base.I32_wrap_i64(S)
	if ay&-129 != 67 {
		goto aA
	}
	if ax&-129 == 67 {
		goto aB
	}
aA:
	if ay != ax {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aW) != base.I32_trunc_sat_f64_u(aX) {
		goto b
	}
	goto c
aB:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	b7 = Fn2594(m, b+32, b+16)
	a = m.M
	if b7 != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, av, aw, f, ax, ay, E, az, aA, s, aB, aC, aD, aE, F, aF int64
	var aG, G, t, u, aH, aI, aJ, aK, aL, aM, aN, aO, aP, H, I, aQ int64
	var aR, aS, aT, v, aU, aV, aW, aX, J, g, h, aY, aZ, K, a0, L int64
	var a1, a2, a3, a4, a5, a6, N, w, O, P, a7, a8, a9, ba, bb, bc int64
	var bd, be, Q, bf, R, bg, bh, bi, bj, bk, bl, bm, bn, bo, S, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, T int64
	var bB, b, bC, bD, bE, U, V, bF, bG, i, bH, bI, bJ, W, bK, X int32
	var Y, x, j, bL, bM, bN, bO, k, bP, bQ, l, Z, aa, ab, d, bR int32
	var bS, ac, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ad, y, b2, b3, b4 int32
	var ae, b5, af, ag, z, n, b6, b7, b8, b9, o, ca, cb, p, ah, ai int32
	var aj, c, cc, ak, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp int32
	var A, al, B, am, an, C, D, cq, cr, cs, ct, ao, ap, q, r, aq float64
	var cu, ar, as, at, cv, cw, cx, cy, au float64
	e = 0
	bB = m.G0
	b = bB - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	Fn2612(m, b+576, b+464, 87960, 1366496)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	A = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	Fn2612(m, b+512, b+448, 87824, 1366568)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	al = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = al
	if base.I32_wrap_i64(E) != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto b
	}
g:
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	Fn2612(m, b+512, b+432, 87960, 1366640)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	B = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = B
	if f != 1 {
		goto h
	}
	if s != 1 {
		goto b
	}
	if base.F64_ne(A, B) != 0 {
		goto b
	}
c:
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	Fn2612(m, b+512, b+384, 105784, 1366712)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	am = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = am
	if base.I32_wrap_i64(G) != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(am) == 0 {
		goto j
	}
i:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = float64(0)
	t = F
	C = an
	u = 7
	D = an
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn2612(m, b+512, b+368, 90368, 1366784)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	cq = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn2612(m, b+512, b+352, 87784, 1366856)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	cr = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn2612(m, b+512, b+336, 91392, 1366928)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	W = b + 544
	bK = 5
	X = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[2]))))
	x = X * 12
	j = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(bL) <= uint32(j) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = j + Y
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	bN = 7
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(j)>>4)))) = uint8(bN)
	k = j
l:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(k)
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	l = bQ + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bK)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bP)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	Z = k + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto m
	}
	ab = aa
n:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	ct = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = i + base.I32_trunc_sat_f64_u(ct)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aP)
	bR = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+19)) = uint16(bR)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cr
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cq
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cs
	H = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = H
	bS = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bS)
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if ac != 0 {
		goto o
	}
	bT = Fn2581(m, 109280)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(bT)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	Fn1456(m, b+512, b+320, 1071152, b+304)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
p:
	switch base.I32_wrap_i64(t) {
	case 0:
		goto q
	default:
	case 7:
		goto r
	}
s:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	Fn1531(m, b+512, b+288, 4208, b+272, 1367000, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	ap = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ap
	g = J
	q = ap
	h = u
	r = D
t:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	Fn2612(m, b+512, b+256, 4208, 1367072)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	aq = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aq
	if base.I32_wrap_i64(K) != 7 {
		t = g
		C = q
		u = h
		D = r
		goto d
	}
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		t = g
		C = q
		u = h
		D = r
		goto d
	}
	switch base.I32_wrap_i64(g) {
	case 0:
		goto u
	default:
	case 7:
		goto v
	}
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	Fn1531(m, b+512, b+240, 4208, b+224, 1367144, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+512))
	O = a5
	as = cu
	y = i
	P = h
	at = r
x:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	Fn2612(m, b+512, b+208, 88784, 1367216)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	cv = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn2612(m, b+512, b+192, 91576, 1367288)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	cw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn2612(m, b+512, b+176, 97344, 1367360)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	cx = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ae = b + 528
	b5 = 5
	af = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[2]))))
	z = af * 12
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(b6) <= uint32(n) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = n + ag
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	b8 = 7
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(n)>>4)))) = uint8(b8)
	o = n
z:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(o)
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	p = cb + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(b5)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ca)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	ah = o + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto A
	}
	aj = ai
B:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	cy = *(*float64)(unsafe.Add(a, uint32(b)+528))
	c = y + base.I32_trunc_sat_f64_u(cy)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = at
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cv
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = as
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = cw
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cx
	cc = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cc)
	ak = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	if ak != 0 {
		goto C
	}
	cd = Fn2581(m, 109336)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(cd)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	Fn1456(m, b+512, b+160, 1071224, b+144)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
D:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cg == 0 {
		goto E
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	Fn1531(m, b+512, b+128, 87960, b+112, 1367432, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
F:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 608
	return
a:
	return
G:
	Fn2501(m, 42, 67560)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2501(m, 42, 67560)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	Fn2612(m, b+512, b+96, 105808, 1367504)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+512))
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(l1))) = au
	switch base.I32_wrap_i64(S) {
	case 0:
		goto I
	default:
	case 7:
		goto J
	}
K:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	Fn1531(m, b+512, b+48, 4208, b+32, 1367648, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if base.I32_wrap_i64(f) == 0 {
		goto G
	}
e:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn1531(m, b+512, b+16, 105808, b, 1367720, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto F
h:
	U = base.I32_wrap_i64(s)
	V = base.I32_wrap_i64(f)
	if V&-129 != 67 {
		goto L
	}
	if U&-129 == 67 {
		goto M
	}
L:
	if V != U {
		goto b
	}
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	goto b
M:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	bF = Fn2594(m, b+416, b+400)
	a = m.M
	if bF == 0 {
		goto b
	}
	goto c
f:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+560))
	O = w
	as = ar
	y = ad
	P = w
	at = ar
	goto x
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	w = N
	ad = b1
	goto f
k:
	bO = Fn2503(m, Y, 7)
	a = m.M
	k = bO
	goto l
m:
	ab = Z
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ac)
	goto p
q:
	Fn2501(m, 42, 67560)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto s
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	v = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	ao = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = v
	q = ao
	h = v
	r = ao
	goto t
u:
	Fn2501(m, 42, 67560)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if base.I32_trunc_sat_f64_u(q) != 0 {
		goto w
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	w = L
	ad = i
	goto f
y:
	b9 = Fn2503(m, ag, 7)
	a = m.M
	o = b9
	goto z
A:
	aj = ah
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ak)
	goto D
E:
	Fn2501(m, 42, 67560)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2501(m, 42, 67560)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto K
	}
	if base.I32_wrap_i64(f) == 0 {
		goto H
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	Fn1531(m, b+512, b+80, 105784, b+64, 1367576, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, ag, z, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, o int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, A, aF, aG, aH int64
	var B, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, C, D, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, E, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, p, F, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, G int64
	var bs, b, bt, bu, bv, bw, bx, H, I, f, by, J, bz, bA, q, bB int32
	var bC, r, bD, s, K, bE, bF, bG, bH, L, bI, N, O, t, g, bJ int32
	var bK, bL, bM, h, bN, bO, i, P, Q, R, e, bP, S, bQ, bR, bS int32
	var bT, bU, u, T, bV, bW, bX, bY, U, bZ, V, W, v, j, b0, b1 int32
	var b2, b3, k, b4, b5, l, X, Y, Z, d, b6, aa, b7, b8, b9, ca int32
	var cb int32
	var ab, ac, cc, ad, ae, n, cd, w, ce, x, cf, cg, af, ch, ci, cj float64
	var y, ck float64
	c = 0
	bs = m.G0
	b = bs - 736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ag&4294967167 != 67 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(z+-1) {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto c
	}
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cb == 0 {
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
g:
	m.G0 = b + 736
	return
c:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	Fn2612(m, b+720, b+496, 72896, 1096136)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if al&4294967167 != 67 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	Fn2612(m, b+720, b+480, 72896, 1096208)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	cc = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cc
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	Fn2612(m, b+720, b+464, 72824, 1096280)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	ad = *(*float64)(unsafe.Add(a, uint32(b)+720))
	o = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ad
	bx = Fn2593(m, b+448, 72904, 4)
	a = m.M
	if bx == 0 {
		goto h
	}
	f = 195
	n = float64(0)
d:
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	Fn2612(m, b+720, b+416, 72912, 1096352)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	J = 0
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if ax&4294967167 != 67 {
		w = float64(0)
		q = J
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	Fn2612(m, b+688, b+400, 72912, 1096424)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+696)))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+688))
	w = cd
	q = bA
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	Fn2612(m, b+720, b+384, 72928, 1096496)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if aC&4294967167 != 67 {
		x = float64(0)
		r = J
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	Fn2612(m, b+720, b+368, 72928, 1096568)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	ce = *(*float64)(unsafe.Add(a, uint32(b)+688))
	x = ce
	r = base.I32_wrap_i64(A)
j:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	bD = Fn2593(m, b+352, 72952, 5)
	a = m.M
	if bD == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	K = s + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(K)+112)))
	cf = *(*float64)(unsafe.Add(a, uint32(K)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	aI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	Fn2612(m, b+672, b+336, 72408, 1096640)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	Fn2612(m, b+640, b+320, 67856, 1096712)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	Fn2612(m, b+608, b+304, 72968, 1096784)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aN&4294967167 == 67 {
		goto l
	}
	C = 0
	af = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = af
	L = b + 576
	bI = 3
	N = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[2]))))
	t = N * 12
	g = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(bJ) <= uint32(g) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = g + O
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	bL = 7
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(g)>>4)))) = uint8(bL)
	h = g
o:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_convert_i32_u(h)
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	i = bO + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bI)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bN)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	P = h + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto p
	}
	R = Q
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	ch = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = s + base.I32_trunc_sat_f64_u(ch)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = x
	bP = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bP)
	S = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	if S != 0 {
		goto r
	}
	bQ = Fn2581(m, 72984)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(bQ)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	Fn1456(m, b+720, b+272, 1055096, b+256)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
s:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	Fn2439(m, b+720, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
e:
	if z == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	bt = Fn2487(m, b+512)
	a = m.M
	if bt == 0 {
		goto b
	}
	goto c
a:
	return
h:
	if o&4294967167 != 67 {
		f = 0
		n = float64(0)
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	H = Fn2593(m, b+432, 72840, 15)
	a = m.M
	if H != 0 {
		goto t
	}
	I = -61
u:
	if H != 0 {
		goto v
	}
	ae = float64(0)
w:
	f = I
	n = ae
	goto d
t:
	I = base.I32_wrap_i64(o)
	goto u
v:
	ae = ad
	goto w
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	bU = Fn2593(m, b+160, 73024, 6)
	a = m.M
	if bU == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	T = u + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(T)+112)))
	ci = *(*float64)(unsafe.Add(a, uint32(T)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn2612(m, b+656, b+144, 72408, 1096928)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn2612(m, b+624, b+128, 72304, 1097000)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	Fn2612(m, b+720, b+112, 73040, 1097072)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bb&4294967167 == 67 {
		goto x
	}
	p = 0
	y = float64(0)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = y
	U = b + 560
	bZ = 4
	V = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[2]))))
	v = V * 12
	j = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(b0) <= uint32(j) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = j + W
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(j)>>4)))) = uint8(b2)
	k = j
A:
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_convert_i32_u(k)
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = b5 + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bZ)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	X = k + 16
	Y = 2147483647
	if uint32(X) < uint32(Y) {
		goto B
	}
	Z = Y
C:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Z
	ck = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = u + base.I32_trunc_sat_f64_u(ck)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = y
	b6 = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(b6)
	aa = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	if aa != 0 {
		goto D
	}
	b7 = Fn2581(m, 73056)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(b7)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn1456(m, b+720, b+80, 1055168, b+64)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
E:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	Fn1689(m, b+720, b+48, b+32, b+16, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
l:
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	Fn2612(m, b+592, b+288, 72968, 1096856)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+592))
	C = aQ
	af = cg
	goto m
n:
	bM = Fn2503(m, O, 7)
	a = m.M
	h = bM
	goto o
p:
	R = P
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(S)
	goto s
x:
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn2612(m, b+576, b+96, 73040, 1097144)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+576))
	p = be
	y = cj
	goto y
z:
	b3 = Fn2503(m, W, 7)
	a = m.M
	k = b3
	goto A
B:
	Z = X
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aa)
	goto E
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto g
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, an, s, ao, ap, t, f, u, v, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, k, aF, aG, w, aH, x, y, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, z, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, A int64
	var bF, b, l, g, bG, bH, c, B, n, bI, bJ, bK, C, bL, bM, bN int32
	var bO, bP, D, E, o, bQ, p, F, bR, bS, bT, bU, bV, G, bW, bX int32
	var bY, H, bZ, I, b0, b1, J, b2, b3, b4, K, b5, L, b6, b7, N int32
	var b8, b9, ca, O, cb, P, cc, cd, Q, ce, cf, cg, R, S, ch, T int32
	var U, q, h, ci, cj, ck, cl, i, cm, cn, j, V, W, X, d, co int32
	var Y, cp, cq, cr, cs, ct int32
	var cu, cv, Z, cw, cx, aa, ab, r, cy, cz, ac, ad, cA, ae, cB, af float64
	var ag, cC, ah, cD, ai, aj, cE, ak, cF, al, cG, am, cH float64
	e = 0
	bF = m.G0
	b = bF - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if an&4294967167 != 67 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	l = base.I32_wrap_i64(s)
	if l != 33 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	g = b + 544
	bG = 0
	bH = m.G0
	c = bH - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*float64)(unsafe.Add(a, uint32(b+496)))
	n = B + base.I32_trunc_sat_f64_u(cu)
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if bI == bG {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bJ != 0 {
		goto h
	}
g:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
c:
	v = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	C = base.I32_wrap_i64(v)
	if C == 33 {
		goto i
	}
	if C != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
d:
	m.G0 = c + 48
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	bL = Fn2593(m, b+480, 7576, 6)
	a = m.M
	Z = base.F64_convert_i32_s(bL)
k:
	if base.F64_eq(Z, float64(0)) != 0 {
		goto b
	}
	if s&4294967295 != 7 {
		goto l
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		goto b
	}
l:
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	Fn2612(m, b+672, b+464, 72896, 1098368)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if ax&4294967167 != 67 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	Fn2612(m, b+672, b+448, 72896, 1098440)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	cx = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cx
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	Fn2612(m, b+672, b+432, 72824, 1098512)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aa = *(*float64)(unsafe.Add(a, uint32(b)+672))
	k = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aa
	bP = Fn2593(m, b+416, 72904, 4)
	a = m.M
	if bP == 0 {
		goto m
	}
	o = 195
	r = float64(0)
e:
	bQ = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	F = p + l1
	cy = *(*float64)(unsafe.Add(a, uint32(F)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cy
	w = int64(*(*uint8)(unsafe.Add(a, uint32(F)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	Fn2612(m, b+624, b+384, 72408, 1098584)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	Fn2612(m, b+608, b+368, 72288, 1098656)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	Fn2612(m, b+528, b+352, 72912, 1098728)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aO&4294967167 != 67 {
		G = 0
		ac = float64(0)
		goto n
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	Fn2612(m, b+528, b+336, 72912, 1098800)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+528))
	G = bV
	ac = cz
n:
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	Fn2612(m, b+528, b+320, 73040, 1098872)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ad = float64(0)
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aT&4294967167 != 67 {
		H = bQ
		ae = ad
		goto o
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Fn2612(m, b+528, b+304, 73040, 1098944)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+528))
	H = bY
	ae = cA
o:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	Fn2612(m, b+528, b+288, 68448, 1099016)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	I = 0
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aY&4294967167 != 67 {
		af = ad
		J = I
		goto p
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	Fn2612(m, b+528, b+272, 68448, 1099088)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+528))
	af = cB
	J = b1
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	Fn2612(m, b+528, b+256, 72928, 1099160)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ag = float64(0)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if a3&4294967167 != 67 {
		K = I
		ah = ag
		goto q
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	Fn2612(m, b+528, b+240, 72928, 1099232)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+528))
	K = b4
	ah = cC
q:
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	Fn2612(m, b+528, b+224, 73192, 1099304)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	L = 0
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if a8&4294967167 != 67 {
		ai = ag
		N = L
		goto r
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	Fn2612(m, b+528, b+208, 73192, 1099376)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ai = cD
	N = b7
r:
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	Fn2612(m, b+528, b+192, 73216, 1099448)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aj = float64(0)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bd&4294967167 != 67 {
		O = L
		ak = aj
		goto s
	}
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	Fn2612(m, b+528, b+176, 73216, 1099520)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+528))
	O = ca
	ak = cE
s:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	Fn2612(m, b+528, b+160, 73232, 1099592)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	P = 0
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bi&4294967167 != 67 {
		al = aj
		Q = P
		goto t
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	Fn2612(m, b+528, b+144, 73232, 1099664)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+528))
	al = cF
	Q = cd
t:
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	Fn2612(m, b+528, b+128, 73248, 1099736)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bn&4294967167 != 67 {
		R = P
		am = float64(0)
		goto u
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn2612(m, b+528, b+112, 73248, 1099808)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	R = cg
	am = cG
u:
	S = b + 560
	ch = 16
	T = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[2]))))
	q = T * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	if uint32(ci) <= uint32(h) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3]))) = h + U
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	ck = 7
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(h)>>4)))) = uint8(ck)
	i = h
w:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(i)
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	j = cn + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ch)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	V = i + 16
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto x
	}
	X = W
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	cH = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = p + base.I32_trunc_sat_f64_u(cH)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ae
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = af
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = ah
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ak
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = al
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = am
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(R)
	co = 9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(co)
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if Y != 0 {
		goto z
	}
	cp = Fn2581(m, 73264)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(cp)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	Fn1456(m, b+528, b+96, 1055312, b+80)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
A:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	Fn2439(m, b+528, b+64, b+48, b+32, b+16, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
b:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ct == 0 {
		goto B
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
C:
	m.G0 = b + 688
	return
f:
	Z = base.F64_convert_i32_u(base.B2i32(2 < uint32(l&-5)) & base.B2i32(l&-129 != 67))
	goto k
h:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(B+bK)))
	if f == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto d
i:
	ar = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	cv = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cv))
	goto d
a:
	return
m:
	if k&4294967167 != 67 {
		o = 0
		r = float64(0)
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	D = Fn2593(m, b+400, 72840, 15)
	a = m.M
	if D != 0 {
		goto D
	}
	E = -61
E:
	if D != 0 {
		goto F
	}
	ab = float64(0)
G:
	o = E
	r = ab
	goto e
D:
	E = base.I32_wrap_i64(k)
	goto E
F:
	ab = aa
	goto G
v:
	cl = Fn2503(m, U, 7)
	a = m.M
	i = cl
	goto w
x:
	X = V
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(Y)
	goto A
B:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto C
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bc, bd, b, h, N, O, C, q, be, bf, bg, bh, c, bi, r, P int32
	var Q, bj, R, bk, S, D, bl, bm, T, bn, f, bo, U, bp, V, W int32
	var bq, br, bs, X, bt, Y, Z, bu, bv, bw, aa, bx, ab, ac, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, ad, bH, ae, n, bI, bJ, d, af, E int32
	var bK, bL, bM, ag, bN, bO, ah, o, bP, bQ, e, ai, F, bR, bS, bT int32
	var aj, bU, bV, bW, ak, bX, al, am, bY, bZ, b0, b1, an, b2, ao, ap int32
	var b3, b4, p, b5, b6, b7, b8, aq, b9, ar, as, G, s, ca, cb, cc int32
	var cd, t, ce, cf, u, at, au, av, i, cg, ch, ci, aw, cj, ck, cl int32
	var cm, cn, ax, co, ay, az, H, v, cp, cq, cr, cs, w, ct, cu, x int32
	var aA, aB, aC, y, cv, aD, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var aE, cG, aF, aG, I, z, cH, cI, cJ, cK, A, cL, cM, B, aH, aI int32
	var aJ, j, cN, cO, cP, aK, cQ, cR, cS int32
	var g, aL, aM, cT, cU, aN, cV, cW, aO, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, aP, c9, da, db, dc, dd, J, de, df, dg, dh int64
	var di, dj, aQ, dk, dl, dm, aR, k, aS, aT, dn, do, dp, dq, dr, ds int64
	var dt, aU, du, dv, dw, aV, l, aW, aX, dx, dy, dz, dA, dB, dC, dD int64
	var K, dE, dF, dG, dH, dI, L, dJ, dK, dL, dM, dN, aY, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aZ, d1, d2, a0, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, a1, ec, ed, ee, ef, eg, a2 int64
	var eh, ei, ej, ek, a3, a4, el, em, a5, a6, en, eo, a7, a8, ep, eq float64
	var a9, er, ba, es, bb, et float64
	bc = 0
	g = 0
	bd = m.G0
	b = bd - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[2]))))
	C = N * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(be) <= uint32(q) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = q + O
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = 37
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(q)>>4)))) = uint8(bg)
	c = q
m:
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bi+c))) = bc
	r = c + 32
	P = 0
n:
	Q = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bj + r
	*(*uint8)(unsafe.Add(a, uint32(R+-16))) = uint8(Q)
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(R+-24))) = aL
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	S = bk + r
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(S+-8))) = aL
	D = P + 2
	if 4 != D {
		r = r + 32
		P = D
		goto n
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bm + c + D<<4
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(bl)
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bn+c)+4)) = 5
	f = h + c
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = eh
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aM)
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto e
	}
	bo = 0
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	if U == bo {
		goto e
	}
	if uint32(c) < uint32(U) {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, _consts[18]))
	V = int32(uint32(c) >> 5)
	W = bp + V&134217472 + V&224
	cT = *(*int64)(unsafe.Add(a, uint32(W)))
	cU = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if cT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cU^-1) == 0 {
		goto e
	}
o:
	bq = *(*int32)(unsafe.Add(a, _consts[17]))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(c)>>9)))) = uint8(br)
e:
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = ei
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto f
	}
	bs = 0
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	if X == bs {
		goto f
	}
	if uint32(c) < uint32(X) {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, _consts[18]))
	Y = int32(uint32(c) >> 5)
	Z = bt + Y&134217472 + Y&224
	cV = *(*int64)(unsafe.Add(a, uint32(Z)))
	cW = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if cV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cW^-1) == 0 {
		goto f
	}
p:
	bu = *(*int32)(unsafe.Add(a, _consts[17]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(c)>>9)))) = uint8(bv)
f:
	ej = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ej
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < 3 {
		goto g
	}
	bw = 0
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	if aa == bw {
		goto g
	}
	if uint32(c) < uint32(aa) {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, _consts[18]))
	ab = int32(uint32(c) >> 5)
	ac = bx + ab&134217472 + ab&224
	cX = *(*int64)(unsafe.Add(a, uint32(ac)))
	cY = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cY^-1) == 0 {
		goto g
	}
q:
	by = *(*int32)(unsafe.Add(a, _consts[17]))
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(c)>>9)))) = uint8(bz)
g:
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c0
	Fn2612(m, b+624, b+464, 16, 1201112)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c2
	Fn2612(m, b+608, b+448, 328, 1201184)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c6
	Fn1141(m, b+640, b+432, b+416)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c8
	Fn2612(m, b+560, b+400, 67016, 1471616)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ek
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dd
	Fn1682(m, b+560, b+384, b+368, b+352)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	de = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = de
	if 1 < uint64(J+-1) {
		goto r
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	a4 = float64(0)
	ad = base.F64_gt(a3, a4) | base.F64_lt(a3, a4) ^ 1
s:
	if ad == 0 {
		goto b
	}
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+648)))
	if dh == 0 {
		goto b
	}
t:
	di = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dj
	Fn2612(m, b+560, b+320, 6280, 1201256)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aQ
	dk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dk
	ae = base.I32_wrap_i64(aQ)
	if ae != 33 {
		goto u
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dm
	n = b + 544
	bI = 0
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*float64)(unsafe.Add(a, uint32(b+304)))
	E = af + base.I32_trunc_sat_f64_u(el)
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if bK == bI {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bL != 0 {
		goto w
	}
v:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aR
c:
	aT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aT
	dn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dn
	ag = base.I32_wrap_i64(aT)
	if ag == 33 {
		goto x
	}
	if ag != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
j:
	m.G0 = d + 48
	dq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dr
	bN = Fn2593(m, b+288, 7560, 8)
	a = m.M
	a6 = base.F64_convert_i32_s(bN)
z:
	if base.F64_eq(a6, float64(0)) != 0 {
		goto b
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dt
	Fn2612(m, b+560, b+272, 6288, 1201328)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	du = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = du
	ah = base.I32_wrap_i64(aU)
	if ah != 33 {
		goto A
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dw
	o = b + 528
	bP = 0
	bQ = m.G0
	e = bQ - 48
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	en = *(*float64)(unsafe.Add(a, uint32(b+256)))
	F = ai + base.I32_trunc_sat_f64_u(en)
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if bR == bP {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bS != 0 {
		goto C
	}
B:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aV
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aV
d:
	aX = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aX
	dx = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dx
	aj = base.I32_wrap_i64(aX)
	if aj == 33 {
		goto D
	}
	if aj != 6 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665034322607079424
k:
	m.G0 = e + 48
	dA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dB
	bU = Fn2593(m, b+240, 7560, 8)
	a = m.M
	a8 = base.F64_convert_i32_s(bU)
F:
	if base.F64_eq(a8, float64(0)) != 0 {
		goto b
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	Fn2612(m, b+560, b+224, 6280, 1201400)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	dE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dE
	ep = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ep
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto h
	}
	bW = 0
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	if ak == bW {
		goto h
	}
	if uint32(c) < uint32(ak) {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, _consts[18]))
	al = int32(uint32(c) >> 5)
	am = bX + al&134217472 + al&224
	dF = *(*int64)(unsafe.Add(a, uint32(am)))
	dG = *(*int64)(unsafe.Add(a, uint32(am)+16))
	if dF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dG^-1) == 0 {
		goto h
	}
G:
	bY = *(*int32)(unsafe.Add(a, _consts[17]))
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(c)>>9)))) = uint8(bZ)
h:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dI
	Fn2612(m, b+560, b+208, 6288, 1201472)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dJ
	eq = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = eq
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto i
	}
	b1 = 0
	an = *(*int32)(unsafe.Add(a, _consts[16]))
	if an == b1 {
		goto i
	}
	if uint32(c) < uint32(an) {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[18]))
	ao = int32(uint32(c) >> 5)
	ap = b2 + ao&134217472 + ao&224
	dK = *(*int64)(unsafe.Add(a, uint32(ap)))
	dL = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	if dK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dL^-1) == 0 {
		goto i
	}
H:
	b3 = *(*int32)(unsafe.Add(a, _consts[17]))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(c)>>9)))) = uint8(b4)
i:
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dN
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	b5 = Fn2579(m, p+199, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn2579(m, p+200, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	a9 = base.F64_convert_i32_u(b7)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a9
	aq = b + 576
	b9 = 3
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[2]))))
	G = ar * 12
	s = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	if uint32(ca) <= uint32(s) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))) = s + as
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = 7
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(s)>>4)))) = uint8(cc)
	t = s
J:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(t)
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	u = cf + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(b9)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ce)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	at = t + 16
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto K
	}
	av = au
L:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = av
	er = *(*float64)(unsafe.Add(a, uint32(b)+576))
	i = h + base.I32_trunc_sat_f64_u(er)
	cg = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cg)
	ch = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(b5)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = a9
	ci = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ci)
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if aw != 0 {
		goto M
	}
	cj = Fn2581(m, 97680)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(cj)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	dO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dQ
	Fn1456(m, b+560, b+192, 1062944, b+176)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
N:
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dW
	Fn1140(m, b+560, b+160, b+144, b+128)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d0
	Fn2612(m, b+560, b+112, 6248, 1201688)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	ba = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ba
	ax = b + 560
	co = 2
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[2]))))
	H = ay * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(cp) <= uint32(v) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = v + az
	cq = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = 7
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(v)>>4)))) = uint8(cr)
	w = v
P:
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_convert_i32_u(w)
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	x = cu + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(co)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ct)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aA = w + 16
	aB = 2147483647
	if uint32(aA) < uint32(aB) {
		goto Q
	}
	aC = aB
R:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aC
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d2
	es = *(*float64)(unsafe.Add(a, uint32(b)+576))
	y = h + base.I32_trunc_sat_f64_u(es)
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = ba
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cv)
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	if aD != 0 {
		goto S
	}
	cw = Fn2581(m, 97720)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(cw)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d5
	Fn1456(m, b+560, b+96, 1063016, b+80)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
T:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	Fn1140(m, b+560, b+64, b+48, b+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn2579(m, p+201, c)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	bb = base.F64_convert_i32_u(cA)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bb
	cC = Fn2579(m, p+202, c)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn2579(m, p+203, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aE = b + 592
	cG = 3
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[2]))))
	I = aF * 12
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	cH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	if uint32(cH) <= uint32(z) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3]))) = z + aG
	cI = *(*int32)(unsafe.Add(a, _consts[5]))
	cJ = 7
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(z)>>4)))) = uint8(cJ)
	A = z
V:
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_convert_i32_u(A)
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	B = cM + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(cG)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cL)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	aH = A + 16
	aI = 2147483647
	if uint32(aH) < uint32(aI) {
		goto W
	}
	aJ = aI
X:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aJ
	et = *(*float64)(unsafe.Add(a, uint32(b)+592))
	j = h + base.I32_trunc_sat_f64_u(et)
	cN = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cN)
	cO = 1542
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(cO)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bb
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = base.F64_convert_i32_u(cE)
	cP = 3
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cP)
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	if aK != 0 {
		goto Y
	}
	cQ = Fn2581(m, 97760)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(cQ)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	ec = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = ee
	Fn1456(m, b+560, b+16, 1063088, b)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
Z:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
aa:
	m.G0 = b + 656
	return
l:
	bh = Fn2503(m, O, 37)
	a = m.M
	c = bh
	goto m
a:
	return
b:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto aa
r:
	if J != 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if bF != 0 {
		goto t
	}
	goto b
ab:
	df = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dg
	bG = Fn2487(m, b+336)
	a = m.M
	ad = base.B2i32(bG == 0)
	goto s
u:
	if ae == 6 {
		goto ac
	}
	a5 = float64(0)
ad:
	a6 = a5
	goto z
w:
	bM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(af+bM)))
	if k == 0 {
		aS = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aS
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aS
		goto c
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		Fn2482(m, d+32, k)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto j
x:
	do = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = do
	dp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dp
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	em = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(em))
	goto j
ac:
	a5 = float64(1)
	goto ad
A:
	if ah == 6 {
		goto ae
	}
	a7 = float64(0)
af:
	a8 = a7
	goto F
C:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(ai+bT)))
	if l == 0 {
		aW = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aW
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aW
		goto d
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
		goto d
	}
	if l&4398046511104 != 0 {
		Fn2482(m, e+32, l)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
E:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665051914793123840
	goto k
D:
	dy = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dz
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	eo = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eo))
	goto k
ae:
	a7 = float64(1)
	goto af
I:
	cd = Fn2503(m, as, 7)
	a = m.M
	t = cd
	goto J
K:
	av = at
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aw)
	goto N
O:
	cs = Fn2503(m, az, 7)
	a = m.M
	w = cs
	goto P
Q:
	aC = aA
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(aD)
	goto T
U:
	cK = Fn2503(m, aG, 7)
	a = m.M
	A = cK
	goto V
W:
	aJ = aH
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aK)
	goto Z
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, B, ai, aj, k, ak, C, al, am, an, ao, ap, D, aq, ar, E int64
	var as, at, au, av, aw, g, ax, v, F, ay, az, w, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, G, aS int64
	var aT, aU, aV, H, aW, aX, aY, aZ, a0, a1, I, o, J, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, p, K, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, L int64
	var bp, b, bq, br, N, bs, O, P, x, q, bt, bu, bv, bw, r, bx int32
	var by, s, Q, R, S, e, f, bz, bA, T, bB, bC, bD, U, i, bE int32
	var bF, bG, bH, y, V, h, W, z, bI, bJ, bK, X, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, t, bT, u, Y, bU, bV, l, bW, j, Z, bX, aa int32
	var bY, bZ, b0, b1, b2, b3 int32
	var ab, ac, n, b4, b5, ad, d, ae, b6, af, b7, ag, b8, A, ah, b9 float64
	c = 0
	bp = m.G0
	b = bp - 752
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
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
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l4)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto f
	}
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 0 {
		goto m
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
n:
	m.G0 = b + 752
	return
f:
	Fn680(m, b+736, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	n = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = n
	b4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	N = b + 688
	bs = 3
	O = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	x = O * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(bt) <= uint32(q) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = q + P
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = 7
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(q)>>4)))) = uint8(bv)
	r = q
p:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(r)
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	s = by + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	Q = r + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto q
	}
	S = R
r:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = S
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	f = e + base.I32_trunc_sat_f64_u(b5)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ak)
	bz = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = b4
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = n
	bA = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bA)
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if T != 0 {
		goto s
	}
	bB = Fn2581(m, 105360)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(bB)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	Fn1456(m, b+736, b+464, 1068344, b+448)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
t:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ap
	ad = float64(0)
	U = base.B2i32(k == 1) & base.F64_eq(n, ad)
	i = e + l1
	d = ad
u:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	ae = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ae
	if D != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	bE = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ae))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(bE)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if as != E {
		goto x
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if (base.F64_lt(d, b6)^-1|U)&1 == 0 {
		goto g
	}
d:
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	b9 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b9
	if H != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	t = Fn2481(m, bS, 72)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	u = e + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn2575(m, t, Y, b+128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	l = Fn2481(m, bV, 72)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	j = e + l
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	Fn2575(m, l, Z, b+112)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aa = 2
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = -2243003720663040
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	Fn2575(m, l, aa, b+96)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(t)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	Fn1234(m, b+736, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a9
z:
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn754(m, b+736, l1, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
l:
	if B == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	bq = Fn2487(m, b+480)
	a = m.M
	if bq == 0 {
		goto b
	}
	goto f
a:
	return
o:
	bw = Fn2503(m, P, 7)
	a = m.M
	r = bw
	goto p
q:
	S = Q
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(T)
	goto t
v:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	Fn1690(m, b+672, b+432)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	af = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = af
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(y)
	if y != 72 {
		goto A
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	h = base.I32_trunc_sat_f64_u(d)
B:
	if 2147483646 < uint32(h) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto i
	}
	W = base.I32_trunc_sat_f64_u(af)
	z = e + W
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bI) <= uint32(h) {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bJ) <= uint32(h) {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+bK+h<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto C
	}
	w = 1
	A = base.F64_reinterpret_i64(g)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = A
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	Fn2612(m, b+736, b+272, 97024, 1307312)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+736))
	G = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	if k != 1 {
		goto k
	}
	if G != 1 {
		goto k
	}
	if base.F64_lt(n, ah) == 0 {
		goto d
	}
D:
	d = base.F64_add(d, float64(1))
	goto u
x:
	at = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	bG = Fn2606(m, b+416, b+400)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if (base.B2i32(bG != -1)|U)&1 != 0 {
		goto d
	}
	goto g
A:
	if y&127 != 67 {
		goto E
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	Fn1086(m, b+736, b+352, b+336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	goto e
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto F
	}
	V = 0
G:
	h = V
	goto B
F:
	V = -1
	goto G
i:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	Fn1683(m, b+624, b+320, b+304)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(W)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn1583(m, b+736, b+288, h)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	w = az
	A = b8
	goto j
C:
	if g&4398046511104 == 0 {
		goto H
	}
	X = b + 736
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+744))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	v = ax
	ag = b7
I:
	if base.I32_wrap_i64(v) != 0 {
		w = v
		A = ag
		goto j
	}
	goto c
H:
	v = int64(uint64(g)>>43) & 255
	ag = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto I
E:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	Fn1683(m, b+736, b+384, b+368)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	goto e
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	bQ = Fn2606(m, b+256, b+240)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != -1 {
		goto d
	}
	goto D
y:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	Fn2612(m, b+608, b+224, 112200, 1477880)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	Fn2439(m, b+736, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bk
	goto z
m:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto n
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, S, T, aP, aQ, aR, aS, U, aT, aU, V, W, i, aV, aW, aX int64
	var aY, X, aZ, a0, a1, C, Y, D, a2, a3, a4, a5, E, Z, a6, a7 int64
	var a8, a9, ba, bb, bc, aa, bd, be, bf, bg, bh, bi, bj, j, bk, ab int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ac int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, ad, bJ, bK, bL, bM, bN, F int64
	var ae, G int64
	var bO, b, H, bP, bQ, bR, d, af, ag, I, k, bS, bT, bU, bV, g int32
	var bW, ah, l, ai, aj, ak, bX, bY, J, al, bZ, am, b0, an, ao, K int32
	var n, b1, b2, b3, b4, o, b5, b6, p, ap, aq, ar, e, b7, as, b8 int32
	var b9, ca, q, cb, r, at, cc, cd, ce, au, av, cf, aw, ax, L, s int32
	var cg, ch, ci, cj, t, ck, cl, u, ay, az, aA, f, cm, aB, cn, co int32
	var cp, cq, cr, cs, v, ct, w, aC, cu, cv, cw, cx, aD, aE, N, x int32
	var cy, cz, cA, cB, h, cC, aF, y, aG int32
	var cD, aH, z, O, P, aI, aJ, A, aK, B, aL, Q, aM, aN, cE, aO float64
	var cF, cG, R float64
	c = 0
	bO = m.G0
	b = bO - 656
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 6 {
		goto b
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cD) == 0) != 0 {
		goto b
	}
	if H|128 == 195 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	T = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	Fn1127(m, b+592, b+400, b+384)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
h:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	V = 4681227380105150464
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	Fn1168(m, b+608, b+368, b+352)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[2]))))
	I = af * 12
	k = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	if uint32(bS) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3]))) = k + ag
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = 72
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(k)>>4)))) = uint8(bU)
	g = k
j:
	bW = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ah + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	ai = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	base.MemoryFill(m, ah+ai, int32(0), int32(32))
	aj = d + g
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(g)
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if W != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto d
	}
k:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	z = aH
	i = W
e:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	Fn2612(m, b+640, b+336, 87856, 1172744)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aZ
	O = *(*float64)(unsafe.Add(a, uint32(b)+592))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	Fn2612(m, b+640, b+320, 87784, 1172816)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	Y = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	J = base.B2i32(C != 1)
	P = *(*float64)(unsafe.Add(a, uint32(b)+560))
	al = J | base.F64_ne(P, float64(5))
	aI = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aI
	if al != 1 {
		A = aI
		goto l
	}
	aJ = base.F64_convert_i32_u(J | base.F64_ne(P, float64(26)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aJ
	A = aJ
l:
	D = X & 4294967295
	aK = float64(0)
	if base.F64_gt(A, aK)|base.F64_lt(A, aK) != 0 {
		goto m
	}
	B = A
n:
	aL = float64(0)
	if base.F64_gt(B, aL)|base.F64_lt(B, aL) != 0 {
		Q = B
		goto o
	}
	Q = base.F64_convert_i32_u(base.B2i32(D == 7) & base.B2i32(base.I32_trunc_sat_f64_u(O) == 0))
o:
	aM = float64(0)
	if base.F64_gt(Q, aM)|base.F64_lt(Q, aM) != 0 {
		goto c
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	Fn447(m, b+560, l1, b+304, b+288)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if E == 0 {
		goto f
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if E != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto f
	}
p:
	am = b + 448
	b0 = 3
	an = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[2]))))
	K = an * 12
	n = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(b1) <= uint32(n) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = n + ao
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	b3 = 7
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(n)>>4)))) = uint8(b3)
	o = n
r:
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_convert_i32_u(o)
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	p = b6 + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(b0)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(b5)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	ap = o + 16
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto s
	}
	ar = aq
t:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ar
	cE = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = d + base.I32_trunc_sat_f64_u(cE)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aN
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	b7 = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b7)
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if as != 0 {
		goto u
	}
	b8 = Fn2581(m, 94696)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(b8)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	Fn1456(m, b+624, b+272, 1060568, b+256)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
v:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	q = Fn2481(m, ak, 72)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	Fn2575(m, q, at, b+240)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(q)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	Fn1236(m, b+528, b+224, b+208)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
f:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	Fn447(m, b+640, l1, b+192, b+176)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	if j != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 0
c:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	Fn2612(m, b+640, b+16, 87784, 1172960)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	if ad != 1 {
		goto g
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(cG, float64(3)) != 0 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
x:
	m.G0 = b + 656
	return
b:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aS
	goto h
a:
	return
i:
	bV = Fn2503(m, ag, 72)
	a = m.M
	g = bV
	goto j
d:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[2]))))
	N = aD * 12
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if uint32(cy) <= uint32(x) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))) = x + aE
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	cA = 72
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(x)>>4)))) = uint8(cA)
	h = x
z:
	cC = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aF + h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	aG = h + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, aF+aG, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(d+h))) = 0
	goto x
m:
	B = base.F64_convert_i32_u(J | base.F64_ne(P, float64(27)))
	goto n
q:
	b4 = Fn2503(m, ao, 7)
	a = m.M
	o = b4
	goto r
s:
	ar = ap
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(as)
	goto v
w:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	au = base.B2i32(j != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aO) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(au)
	if au != 1 {
		goto c
	}
	av = b + 448
	cf = 3
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[2]))))
	L = aw * 12
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	cg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(cg) <= uint32(s) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = s + ax
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	ci = 7
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(s)>>4)))) = uint8(ci)
	t = s
B:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_u(t)
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	u = cl + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(cf)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	ay = t + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto C
	}
	aA = az
D:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aA
	cF = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = d + base.I32_trunc_sat_f64_u(cF)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aO
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = O
	cm = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cm)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if aB != 0 {
		goto E
	}
	cn = Fn2581(m, 94696)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(cn)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	Fn1456(m, b+624, b+160, 1060568, b+144)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
F:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	cq = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cq == 0 {
		goto G
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	Fn2612(m, b+496, b+128, 68512, 1172888)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	Fn1682(m, b+512, b+112, b+96, b+80)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
H:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bG
	goto c
A:
	cj = Fn2503(m, ax, 7)
	a = m.M
	t = cj
	goto B
C:
	aA = ay
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aB)
	goto F
G:
	v = Fn2481(m, ak, 72)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	w = d + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	Fn2575(m, v, aC, b+64)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(v)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	Fn1136(m, b+640, b+48, b+32)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	goto H
g:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	Fn2612(m, b+640, b, 4488, 1173032)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	ae = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	*(*int64)(unsafe.Add(a, uint32(l2))) = ae
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = F
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = F & 4294967295
	if G != 7 {
		z = R
		i = G
		goto e
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		z = R
		i = G
		goto e
	}
	goto d
y:
	cB = Fn2503(m, aE, 72)
	a = m.M
	h = cB
	goto z
}
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, b, Q, R, S, c, T, q, U, j, V, W, X, k, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, r, s, t, u, ah, ai, aj, ak, al int32
	var am, an, ao, ap int32
	var aq, ar, g, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, v, aW, aX, aY, aZ, w, x, a0, a1, y, h, z, a2, a3, A int64
	var B, a4, a5, a6, a7, a8, C, a9, ba, bb, bc, d, e, D, E, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, i, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, F, G int64
	var bD, bE, l, n, H, o, bF, I, J, K, L, bG, f, N, p, O float64
	var bH, bI, bJ float64
	P = m.G0
	b = P - 864
	m.G0 = b
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	Fn103(m, b+848, l1, b+672)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	aA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	Fn115(m, b+848, l1, b+656, b+640, b+624, b+608, b+592, b+576)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aD
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	c = S + l1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2960)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2960)) = uint8(q)
	bD = *(*float64)(unsafe.Add(a, uint32(c)+2952))
	*(*int64)(unsafe.Add(a, uint32(c)+2952)) = 0
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(base.B2i32(T != q) | base.F64_ne(bD, float64(0)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U != 7 {
		goto d
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bE) != 0 {
		goto d
	}
	o = base.F64_convert_i32_u(l1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = o
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	bF = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto k
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+736))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto f
	}
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(v+-1) {
		goto l
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+736))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto m
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	B = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	Fn1139(m, b+736, b+320, b+304, -1554927784)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if a6 == 1 {
		r = b + 736
		goto n
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	Fn1001(m, b+848, b+288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = b + 848
n:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
p:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	u = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(t | u)
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	Fn1531(m, b+752, b+272, 32800, b+256, 1440800, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	if ai != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(bH) != 0 {
		goto h
	}
	bI = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bI
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	Fn2440(m, b+848, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
i:
	if bc == 0 {
		goto q
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn1531(m, b+768, b+32, 87840, b+16, 1404224, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn2612(m, b+848, b, 87840, 1440872)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
r:
	m.G0 = b + 864
	return
a:
	return
q:
	Fn2501(m, 42, 67560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2501(m, 42, 67560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = l
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto s
	}
	H = float64(0)
	if base.F64_gt(n, H)|base.F64_lt(n, H) == 1 {
		o = l
		goto e
	}
j:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	Fn318(m, b+848, b+544, b+528, b+512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	Fn124(m, l0, l1, b+496, b+480, b+464)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto r
s:
	if j&255 == 0 {
		goto j
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	V = Fn2487(m, b+560)
	a = m.M
	if V != 0 {
		o = l
		goto e
	}
	goto j
f:
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	goto c
k:
	if k&255 == 0 {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	Y = Fn2487(m, b+448)
	a = m.M
	if Y == 0 {
		goto c
	}
	goto f
g:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	Fn2612(m, b+848, b+416, 4488, 1404008)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if ab != 7 {
		goto t
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto b
	}
t:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = x
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	Fn494(m, b+832, l1, b+400, b+384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = y
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	Fn268(m, b+832, l1, b+368, b+352, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
l:
	if v == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	Z = Fn2487(m, b+432)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto u
	}
	N = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), N)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto v
	}
	O = p
w:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
u:
	t = s
	goto p
v:
	O = base.F64_add(p, N)
	goto w
h:
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bk
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bJ
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	Fn2612(m, b+816, b+240, 87840, 1404152)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	bn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	Fn2440(m, b+848, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var n, N, O, o, p, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, q, av, aw, ax, ay, r, s, az, aA, t, g int64
	var u, aB, aC, v, w, aD, aE, aF, aG, aH, x, aI, aJ, aK, aL, d int64
	var e, y, z, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, b, be, bf, bg, bh, bi, bj, c, bk, A, bl, i, bm, bn, bo int32
	var bp, j, bq, br, bs, bt, bu, bv, bw, bx, B, C, D, E, by, bz int32
	var bA, bB, bC, bD, bE, bF int32
	var bG, bH, k, F, bI, G, H, I, J, bJ, f, K, l, L, bK, bL float64
	var bM, bN float64
	n = 0
	bd = m.G0
	b = bd - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	Fn103(m, b+848, l1, b+688)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf == 0 {
		goto j
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	Fn1531(m, b+848, b+672, 87960, b+656, 1401056, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Fn116(m, b+848, l1, b+640, b+624, b+608, b+592)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	Fn117(m, b+848, l1, b+576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	c = bj + l1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2960)))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2960)) = uint8(A)
	bG = *(*float64)(unsafe.Add(a, uint32(c)+2952))
	*(*int64)(unsafe.Add(a, uint32(c)+2952)) = 0
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(base.B2i32(bk != A) | base.F64_ne(bG, float64(0)))
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bl != 7 {
		goto k
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto e
	}
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	k = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto l
	}
	F = float64(0)
	if base.F64_gt(k, F)|base.F64_lt(k, F) != 1 {
		goto c
	}
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	bI = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto m
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+752))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto f
	}
d:
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(q+-1) {
		goto n
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+752))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto g
	}
b:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	w = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	Fn1139(m, b+752, b+320, b+304, -1554927784)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if aF == 1 {
		B = b + 752
		goto o
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	Fn1001(m, b+832, b+288)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	B = b + 832
o:
	f = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
q:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	E = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(D | E)
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	Fn1531(m, b+848, b+272, 32800, b+256, 1404080, E)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	if bz != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(bK) != 0 {
		goto h
	}
	bL = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bL
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	aM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn2440(m, b+848, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
i:
	if aL == 0 {
		goto r
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	Fn1531(m, b+768, b+32, 87840, b+16, 1404224, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn2612(m, b+848, b, 87840, 1404296)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*float64)(unsafe.Add(a, uint32(l0))) = bN
s:
	m.G0 = b + 864
	return
a:
	return
r:
	Fn2501(m, 42, 67560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 67560)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	Fn318(m, b+848, b+544, b+528, b+512)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	Fn124(m, l0, l1, b+496, b+480, b+464)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto s
l:
	if i&255 == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	bm = Fn2487(m, b+560)
	a = m.M
	if bm != 0 {
		goto e
	}
	goto c
f:
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	goto d
m:
	if j&255 == 0 {
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	bq = Fn2487(m, b+448)
	a = m.M
	if bq == 0 {
		goto d
	}
	goto f
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	Fn2612(m, b+848, b+416, 4488, 1404008)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bt != 7 {
		goto t
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto b
	}
t:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = s
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	Fn494(m, b+832, l1, b+400, b+384)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = t
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	Fn268(m, b+832, l1, b+368, b+352, b+336)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
n:
	if q == 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	br = Fn2487(m, b+432)
	a = m.M
	if br == 0 {
		goto b
	}
	goto g
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		C = 0
		goto u
	}
	K = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), K)), f)
	if base.F64_lt(l, float64(0)) != 0 {
		goto v
	}
	L = l
w:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
u:
	D = C
	goto q
v:
	L = base.F64_add(l, K)
	goto w
h:
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aT
	bM = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bM
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn2612(m, b+816, b+240, 87840, 1404152)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	aW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	Fn2440(m, b+848, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, N, O, P, Q, R, S, T, U, k, V, W, X, Y, f, g int64
	var Z, aa, l, n, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, o, ao, p, ap, aq, ar, q, as, at, au, r, av, aw, ax, s int64
	var ay, az, aA, t, u, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, v, aO, aP, aQ, w, aR, aS, aT, x, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, y int64
	var z int64
	var be, b, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, h, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, A, B, C, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, D, E, F, bN, bO, bP int32
	var bQ, bR, G, H, bS, bT, bU, bV, d, I, i, J, bW, bX, e, K float64
	var j, L float64
	c = 0
	be = m.G0
	b = be - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
b:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	Fn2612(m, b+544, b+480, 87808, 1193264)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bg != 7 {
		goto e
	}
i:
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bQ) != 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	Fn2612(m, b+528, b+464, 4488, 1193336)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if bi != 7 {
		goto j
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto c
	}
j:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	Fn2612(m, b+512, b+448, 4488, 1193408)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	Fn769(m, b+560, b, b+432)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(k+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+560))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto c
	}
f:
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Fn2612(m, b+560, b+400, 4488, 1193480)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l2))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	Fn2612(m, b+544, b+384, 87808, 1193264)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bo == 7 {
		goto i
	}
e:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	Fn2612(m, b+560, b+368, 87808, 1193552)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn2612(m, b+560, b+352, 4488, 1193624)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ae
	br = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if br == 0 {
		goto l
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn1531(m, b+560, b+336, 4488, b+320, 1193696, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	Fn2612(m, b+560, b+304, 87808, 1193768)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	h = b + 544
m:
	an = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	o = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	Fn2612(m, b+560, b+288, 87784, 1193840)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ap
	if p != 1 {
		goto n
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bS, float64(5)) != 0 {
		goto d
	}
n:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn2612(m, b+560, b+272, 87784, 1193912)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	if q != 1 {
		goto o
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_eq(bT, float64(6)) != 0 {
		goto d
	}
o:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	Fn2612(m, b+560, b+256, 87784, 1193984)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	if r != 1 {
		goto p
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_eq(bU, float64(18)) != 0 {
		goto d
	}
p:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn2612(m, b+560, b+240, 87784, 1194056)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	if s != 1 {
		goto g
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_ne(bV, float64(27)) != 0 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	Fn2612(m, b+560, b+224, 68448, 1194128)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	bz = Fn2593(m, b+208, 88264, 4)
	a = m.M
	if bz != 0 {
		goto b
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA != 9 {
		goto q
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	Fn1099(m, b+560, b+176)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aJ == 1 {
		A = b + 528
		goto s
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	Fn1001(m, b+560, b+160)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	A = b + 560
s:
	d = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
u:
	if C&2 != 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn2612(m, b+560, b+144, 87840, 1194272)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	if base.I32_wrap_i64(v) != 7 {
		goto v
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(bW) == 0 {
		goto b
	}
v:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	Fn2612(m, b+560, b+128, 87784, 1194344)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	if w != 1 {
		goto w
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(bX, float64(4)) != 0 {
		goto b
	}
w:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	Fn2612(m, b+560, b+112, 87840, 1194416)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	if base.I32_wrap_i64(x) == 0 {
		goto x
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn1531(m, b+560, b+96, 4488, b+80, 1194488, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn2612(m, b+496, b+64, 87840, 1194560)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = b + 496
	goto m
x:
	Fn2501(m, 42, 67560)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 576
	return
y:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn2612(m, b+560, b, 87856, 1194704)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = z
		goto h
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
k:
	if k == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	bl = Fn2487(m, b+416)
	a = m.M
	if bl == 0 {
		goto f
	}
	goto c
d:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ != 9 {
		goto z
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	Fn1099(m, b+560, b+32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
A:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if a9 == 1 {
		D = b + 544
		goto B
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	Fn1001(m, b+560, b+16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	D = b + 560
B:
	e = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
D:
	if F&2 != 0 {
		goto b
	}
	goto y
q:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	Fn2612(m, b+560, b+192, 32800, 1194200)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	goto r
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		B = 0
		goto E
	}
	I = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), I)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto F
	}
	J = i
G:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
E:
	C = B
	goto u
F:
	J = base.F64_add(i, I)
	goto G
z:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn2612(m, b+560, b+48, 32800, 1194632)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	goto A
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		E = 0
		goto H
	}
	K = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), K)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto I
	}
	L = j
J:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
H:
	F = E
	goto D
I:
	L = base.F64_add(j, K)
	goto J
}
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, o, ah, ai, t, aj, u, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, v, aE, aF, aG, aH int64
	var aI, aJ, p, q, w, x, aK, aL, aM, aN, aO, aP, aQ, aR, y, z int64
	var A, B, aS, aT, aU, aV, aW, aX, aY, aZ, C, D, E, a0, a1, a2 int64
	var a3, a4, F, G, H, I, a5, a6, a7, a8, a9, ba, J, bb, bc, bd int64
	var K, L, be, bf, bg, bh, bi, bj, N int64
	var bk, b, bl, bm, bn, bo, bp, bq, br, e, d, O, P, Q, r, g int32
	var bs, bt, bu, bv, f, bw, R, h, S, T, bx, U, by, V, W, bz int32
	var bA, bB, i, s, X, bC, bD, bE, bF, bG, bH, bI, bJ, j, bK, k int32
	var Y, bL, bM, bN, bO, bP, bQ, l, bR, n, Z, bS, bT, bU, bV int32
	var bW, bX, aa, bY, ab, ac, ad, ae, af, ag float64
	c = 0
	bk = m.G0
	b = bk - 832
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if o == c {
		goto b
	}
	if o != 7 {
		goto i
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bW) == 0 {
		goto b
	}
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	Fn2612(m, b+656, b+544, 87856, 1338920)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bX
	t = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	Fn2612(m, b+656, b+528, 68440, 1338992)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	aa = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aa
	if base.I32_wrap_i64(u) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	Fn2612(m, b+768, b+512, 87976, 1339064)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	Fn785(m, b+752, l1, b+496, b+480)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	Fn790(m, b+736, l1, b+464)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if bq == 0 {
		goto j
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	Fn1531(m, b+720, b+448, 68440, b+432, 1339136, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = az
c:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	if O != 7 {
		i = O
		goto d
	}
	bY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	ab = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ab
	s = 7
	ae = ab
l:
	X = base.I32_trunc_sat_f64_u(ae)
	if s&255 != 7 {
		goto m
	}
	if X == 0 {
		goto e
	}
m:
	if base.I32_wrap_i64(o) != 6 {
		goto n
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	Fn1507(m, b+640, b+336)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(v+-1) {
		goto o
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto f
	}
g:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	j = Fn2481(m, bJ, 72)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	aY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	Fn2575(m, j, Y, b+224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(j)
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	Fn1138(m, b+752, b+208, b+192, b+176)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
p:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
q:
	if s&255 != 72 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e+X)+12))
	if bN == 0 {
		goto s
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2612(m, b+704, b+96, 68512, 1339280)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	Fn1682(m, b+736, b+80, b+64, b+48)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 832
	return
a:
	return
e:
	Fn2501(m, 42, 68376)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 67560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(i) & 255
	if i&255 == 0 {
		goto e
	}
	s = i
	ae = ad
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	P = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[2]))))
	r = P * 12
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if uint32(bs) <= uint32(g) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = g + Q
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = 72
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(g)>>4)))) = uint8(bu)
	f = g
u:
	bw = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	h = R + f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	S = f + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e+f))) = T
	ac = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ac
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	bx = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = uint8(bx)
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	if U == T {
		goto h
	}
	if uint32(l1) < uint32(U) {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, _consts[18]))
	V = int32(uint32(l1) >> 5)
	W = by + V&134217472 + V&224
	aA = *(*int64)(unsafe.Add(a, uint32(W)))
	aB = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aB^-1) == 0 {
		goto h
	}
v:
	bz = *(*int32)(unsafe.Add(a, _consts[17]))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(l1)>>9)))) = uint8(bA)
h:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	i = bB
	goto d
t:
	bv = Fn2503(m, Q, 72)
	a = m.M
	f = bv
	goto u
n:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	Fn2612(m, b+688, b+416, 69336, 1478960)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = z
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	aU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	Fn1689(m, b+656, b+400, b+384, b+368, b+352)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aX
	goto q
f:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	Fn2612(m, b+656, b+304, 69336, 1339208)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	Fn1689(m, b+752, b+288, b+272, b+256, b+240)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto p
o:
	if v == 0 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	bC = Fn2487(m, b+320)
	a = m.M
	if bC == 0 {
		goto g
	}
	goto f
r:
	K = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn2612(m, b+672, b+160, 68512, 1479032)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn1682(m, b+656, b+144, b+128, b+112)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
s:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	l = Fn2481(m, bQ, 72)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	n = e + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	Fn2575(m, l, Z, b+32)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	bb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	Fn1136(m, b+736, b+16, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, ao, ap, p, A, q, r, f, aq, ar, as, at, au, av, aw, ax int64
	var ay, B, C, az, aA, aB, aC, s, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, t, aN, aO, aP, D, aQ, aR, E, F, G, H, aS, aT, aU int64
	var aV, aW, I, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var J, ba, bb, K, d, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, L, bp, bq, br, e, bs, bt, bu, bv, i, bw, bx, k, u int64
	var by, bz, N int64
	var bA, b, bB, bC, O, P, Q, bD, bE, bF, bG, bH, bI, bJ, bK, R int32
	var S, bL, bM, T, U, V, bN, W, X, Y, v, l, bO, bP, bQ, bR int32
	var j, bS, Z, n, aa, ab, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ac int32
	var ad, ae, b2, b3, b4, b5, b6, b7, b8 int32
	var w, x, b9, ca, af, cb, ag, ah, ai, g, aj, y, ak, al, h, am float64
	var z, an, o float64
	_, _ = bC, b2
	c = 0
	bA = m.G0
	b = bA - 864
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	Fn2612(m, b+848, b+560, 87840, 1344248)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+848))
	p = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l5))) = w
	A = p & 4294967295
	if A != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto g
	}
f:
	bC = 0
	O = *(*int32)(unsafe.Add(a, _consts[19]))
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = P + l2
	x = w
	q = p
	r = A
	f = 0
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	Fn2612(m, b+848, b+544, 87784, 1344320)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if as != 1 {
		goto d
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ne(b9, float64(30)) != 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	Fn2612(m, b+736, b+528, 87976, 1344392)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	Fn2612(m, b+848, b+512, 87856, 1344464)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	Fn785(m, b+720, l2, b+496, b+480)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	Fn2612(m, b+848, b+464, 30496, 1344536)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	ca = *(*float64)(unsafe.Add(a, uint32(b)+736))
	Fn2612(m, b+704, b+448, 98528, 1344608)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	aG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	aI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	Fn414(m, b+848, l2, b+432)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	Fn414(m, b+832, l2, b+416)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if t == 0 {
		goto h
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if t != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto e
	}
h:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	R = Fn2593(m, b+384, 98520, 4)
	a = m.M
	cb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if R != 0 {
		goto i
	}
	ag = cb
j:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if R != 0 {
		goto k
	}
	D = aP
l:
	F = D
	ai = ag
m:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ai
	if r == 0 {
		goto n
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	H = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	Fn1139(m, b+688, b+368, b+352, -1554927784)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aU == 1 {
		T = b + 688
		goto o
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	Fn1001(m, b+832, b+336)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	T = b + 832
o:
	g = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
q:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(V & -5)
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn1531(m, b+848, b+320, 32800, b+304, 1344680, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	W = Fn2593(m, b+288, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	if W != 0 {
		goto r
	}
	al = float64(1)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = al
	if W != 0 {
		i = f
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	X = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[2]))))
	v = X * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(bO) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = l + Y
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = 72
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(l)>>4)))) = uint8(bQ)
	j = l
u:
	bS = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Z + j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	aa = j + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, Z+aa, int32(0), int32(32))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(P+j))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(j)
	bT = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bT == ab {
		goto v
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	Fn1531(m, b+672, b+272, 87936, b+256, 1344752, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l2)
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+3664)) = uint8(bV)
	*(*int64)(unsafe.Add(a, uint32(Q)+3656)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	Fn2612(m, b+848, b+240, 87840, 1338632)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn2579(m, O+579, l2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bX)
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	bc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	Fn460(m, b+608, b+224, l2, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	i = f
b:
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn2612(m, b+848, b, 87808, 1344896)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+848))
	k = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l5))) = o
	u = k & 4294967295
	if u != 7 {
		x = o
		q = k
		r = u
		f = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		x = o
		q = k
		r = u
		f = i
		goto c
	}
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b6 == 0 {
		goto w
	}
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
x:
	m.G0 = b + 864
	return
a:
	return
v:
	Fn2501(m, 42, 67560)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2501(m, 42, 67560)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	Fn2612(m, b+848, b+96, 88008, 1344824)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	bp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bp
	if L == 1 {
		ac = b + 736
		goto y
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	Fn1001(m, b+848, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ac = b + 848
y:
	h = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
A:
	if ae&33554432 == 0 {
		i = f
		goto b
	}
	if f == 6 {
		goto B
	}
	b2 = Fn2579(m, O+585, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
B:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	Fn856(m, b+848, b+64, l2, b+48, b+32, b+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	i = 6
	goto b
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	S = Fn2593(m, b+400, 98520, 4)
	a = m.M
	if S != 0 {
		goto C
	}
	ah = af
D:
	if S != 0 {
		goto E
	}
	E = t
F:
	F = E
	ai = ah
	goto m
i:
	ag = float64(0)
	goto j
k:
	D = 7
	goto l
C:
	ah = float64(0)
	goto D
E:
	E = 7
	goto F
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		U = 0
		goto G
	}
	aj = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aj)), g)
	if base.F64_lt(y, float64(0)) != 0 {
		goto H
	}
	ak = y
I:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
G:
	V = U
	goto q
H:
	ak = base.F64_add(y, aj)
	goto I
r:
	al = float64(0)
	goto s
t:
	bR = Fn2503(m, Y, 72)
	a = m.M
	j = bR
	goto u
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ad = 0
		goto J
	}
	am = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), am)), h)
	if base.F64_lt(z, float64(0)) != 0 {
		goto K
	}
	an = z
L:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
J:
	ae = ad
	goto A
K:
	an = base.F64_add(z, am)
	goto L
w:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto x
}
func Fn959(m *base.Module) {
	a := m.M
	var aN, b, H, I, x, j, aO, aP, aQ, aR, k, aS, J, aT, K, aU int32
	var L, aV, N, O, y, l, aW, aX, aY, aZ, n, a0, a1, o, P, Q int32
	var R, S, a2, T, U, z, p, a3, a4, a5, a6, q, a7, a8, r, V int32
	var W, X, A, B, a9, ba, bb, bc, bd, be, Y, Z, C, s, bf, bg int32
	var bh, bi, g, bj, aa, t, ab, bk, bl, bm, d, ac, ad, D, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, ae, bH, af, ag, E, u, bI, bJ, bK, bL, v, bM, bN, w int32
	var ah, ai, aj, i, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, ak, bY, bZ, b0, al, am, an, ao, b1, b2, ap, b3, aq int64
	var h, ar, as, b4, at, b5, b6, b7, au, av, aw, ax, ay, az, aA, b8 int64
	var c, F, b9, ca, cb, cc, cd, ce, cf, cg, e, aB, aC, ch, ci, aD int64
	var aE, aF, aG, aH, aI, cj, ck, cl, cm, cn, co, G, aJ, cp, cq, cr int64
	var cs, ct, f, aK, aL, cu, cv int64
	var cw, cx, aM, cy, cz, cA float64
	_, _, _, _, _, _ = bt, bu, bw, bx, bC, bD
	aN = m.G0
	b = aN - 640
	m.G0 = b
	H = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[2]))))
	x = H * 12
	j = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(aO) <= uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = j + I
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = 37
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(j)>>4)))) = uint8(aQ)
	k = j
d:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aS+k))) = 0
	J = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aT + k + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(J)
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aU+k)+4)) = 1
	L = b + 624
	aV = 2
	N = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[2]))))
	y = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(aW) <= uint32(l) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = l + O
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = 7
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(l)>>4)))) = uint8(aY)
	n = l
f:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_convert_i32_u(n)
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	o = a1 + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aV)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a0)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	P = n + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto g
	}
	R = Q
h:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bW
	S = b + 592
	a2 = 2
	T = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[2]))))
	z = T * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(a3) <= uint32(p) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = p + U
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = 7
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(p)>>4)))) = uint8(a5)
	q = p
j:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(q)
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = a8 + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(a2)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	V = q + 16
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto k
	}
	X = W
l:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+592))
	B = A + base.I32_trunc_sat_f64_u(cw)
	cx = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = cx
	bX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(a9)
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(bX)
	ba = Fn2581(m, 63768)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ba)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	bY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	Fn1456(m, b+560, b+336, 1049752, b+320)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[31])) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[32])) = am
	an = 4678994821744951296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn1139(m, b+560, b+304, b+288, -1057653075)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[33])) = b1
	be = 0
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[34])) = b2
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[2]))))
	C = Y * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bf) <= uint32(s) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = s + Z
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	bh = 72
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(s)>>4)))) = uint8(bh)
	g = s
n:
	bj = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aa + g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	ab = g + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	base.MemoryFill(m, aa+ab, int32(0), int32(32))
	bk = Fn1360(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bk)
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn2578(m, g, 0, b+272)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A+g))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	aM = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aM
	d = b + 560
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ad + g
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bn) <= uint32(ac) {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(ac) < uint32(bo) {
		goto p
	}
o:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(d))) = aq
b:
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b4
	if base.I32_wrap_i64(as) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	Fn1583(m, b+560, b+256, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
q:
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[35])) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[36])) = av
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	br = Fn1360(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 0
	aw = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[37])) = aw
	bu = 8
	ax = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, _consts[38])) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(br)
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	az = 4679000319303090176
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	Fn1126(m, b+560, b+240, b+224, b+208)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 8
	c = 1
	*(*int64)(unsafe.Add(a, _consts[39])) = c
	bx = 0
	*(*int64)(unsafe.Add(a, _consts[40])) = 4607182418800017408
	*(*int64)(unsafe.Add(a, _consts[41])) = c
	*(*int64)(unsafe.Add(a, _consts[42])) = 4611686018427387904
	*(*int64)(unsafe.Add(a, _consts[43])) = c
	*(*int64)(unsafe.Add(a, _consts[44])) = 4613937818241073152
	*(*int64)(unsafe.Add(a, _consts[45])) = c
	*(*int64)(unsafe.Add(a, _consts[46])) = 4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[47])) = c
	*(*int64)(unsafe.Add(a, _consts[48])) = 4617315517961601024
	*(*int64)(unsafe.Add(a, _consts[49])) = c
	*(*int64)(unsafe.Add(a, _consts[50])) = 4618441417868443648
	*(*int64)(unsafe.Add(a, _consts[51])) = c
	*(*int64)(unsafe.Add(a, _consts[52])) = 4620693217682128896
	*(*int64)(unsafe.Add(a, _consts[53])) = c
	*(*int64)(unsafe.Add(a, _consts[54])) = 4621256167635550208
	*(*int64)(unsafe.Add(a, _consts[55])) = c
	*(*int64)(unsafe.Add(a, _consts[56])) = 4621819117588971520
	*(*int64)(unsafe.Add(a, _consts[57])) = c
	*(*int64)(unsafe.Add(a, _consts[58])) = 4622382067542392832
	*(*int64)(unsafe.Add(a, _consts[59])) = c
	*(*int64)(unsafe.Add(a, _consts[60])) = 4625196817309499392
	*(*int64)(unsafe.Add(a, _consts[61])) = c
	*(*int64)(unsafe.Add(a, _consts[62])) = 4625759767262920704
	F = 6
	*(*int64)(unsafe.Add(a, _consts[63])) = F
	*(*int64)(unsafe.Add(a, _consts[64])) = 4678928851047284736
	*(*int64)(unsafe.Add(a, _consts[65])) = F
	*(*int64)(unsafe.Add(a, _consts[66])) = 4678926652024029184
	*(*int64)(unsafe.Add(a, _consts[67])) = F
	*(*int64)(unsafe.Add(a, _consts[68])) = 4678927751535656960
	Fn909(m, b+560)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[69])) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[70])) = ca
	Fn909(m, b+560)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[71])) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[72])) = cc
	Fn909(m, b+560)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[73])) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[74])) = ce
	Fn909(m, b+560)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 8
	*(*int64)(unsafe.Add(a, _consts[75])) = 1
	bD = 0
	*(*int64)(unsafe.Add(a, _consts[76])) = 4611686018427387904
	cf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[77])) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[78])) = cg
	cy = *(*float64)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[79])) = base.I32_trunc_sat_f64_u(cy)
	cz = *(*float64)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[80])) = base.I32_trunc_sat_f64_u(cz)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	aB = 4679004717349601280
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn1371(m, b+560, b+192, b+176, b+160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[81])) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[82])) = ci
	aD = 4682994845046800384
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	aE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	aF = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	Fn1139(m, b+608, b+144, b+128, 132808088)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	cj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	Fn1516(m, b+560, b+112, b+96, b+80, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 7
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	ae = b + 560
	bH = 3
	af = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[2]))))
	E = af * 12
	u = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(bI) <= uint32(u) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = u + ag
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = 7
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(u)>>4)))) = uint8(bK)
	v = u
s:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(v)
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	w = bN + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(bH)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bM)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	ah = v + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto t
	}
	aj = ai
u:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aj
	cn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = co
	cA = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = A + base.I32_trunc_sat_f64_u(cA)
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = G
	bO = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = G
	bP = 514
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(bP)
	bQ = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bQ)
	bR = Fn2581(m, 63888)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(bR)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	cp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	Fn1456(m, b+560, b+64, 1049752, b+48)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, _consts[85])) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, _consts[86])) = ct
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	aK = 4679019011000762368
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1371(m, b+560, b+32, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[87])) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[88])) = cv
	m.G0 = b + 640
	return
c:
	aR = Fn2503(m, I, 37)
	a = m.M
	k = aR
	goto d
e:
	aZ = Fn2503(m, O, 7)
	a = m.M
	n = aZ
	goto f
g:
	R = P
	goto h
i:
	a6 = Fn2503(m, U, 7)
	a = m.M
	q = a6
	goto j
k:
	X = V
	goto l
a:
	return
m:
	bi = Fn2503(m, Z, 72)
	a = m.M
	g = bi
	goto n
p:
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = *(*int64)(unsafe.Add(a, uint32(ad+bp+0)))
	if h == 0 {
		ar = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = ar
		*(*int64)(unsafe.Add(a, uint32(d))) = ar
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
r:
	bL = Fn2503(m, ag, 7)
	a = m.M
	v = bL
	goto s
t:
	aj = ah
	goto u
}
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, av, aw, ax, ay, az, B, C, D, E, aA, o, F, G, aB, aC int64
	var aD, aE, H, I, aF, aG, J, K, aH, aI, aJ, aK, L, aL, N, O int64
	var P, aM, aN, Q, R, f, aO, aP, g, S, T, aQ, aR, aS, U, h int64
	var V, aT, aU, aV, aW, aX, aY, aZ, a0, W, X, a1, a2, a3, a4, Y int64
	var a5, a6, Z, aa, a7, a8, a9, ba, bb, bc, ab, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo int64
	var bp, b, bq, ac, br, bs, bt, bu, bv, j, s, ad, bw, bx, by, bz int32
	var ae, af, t, p, bA, bB, bC, bD, k, bE, ag, q, ah, bF, bG, u int32
	var v, w, ai, i, e, aj, bH, bI, ak, bJ, bK, bL, bM, al, bN, bO int32
	var bP, c, am, x, bQ, bR, bS, bT, bU, bV, bW, bX, bY, y, an, bZ int32
	var l, ao, ap, r, z, b0, b1 int32
	var aq, b2, n, b3, b4, b5, b6, ar, as, b7, at, au, b8, b9, A float64
	_, _ = bO, bT
	d = 0
	bp = m.G0
	b = bp - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	ac = Fn2481(m, bq, 41)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 41
	aq = base.F64_convert_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aq
	bs = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bs != 0 {
		goto m
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(b2) != 0 {
		goto m
	}
	o = -2251799813685248
e:
	bv = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(j+ac))) = o
	s = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if s&-129 == 67 {
		goto c
	}
	if s < 6 {
		goto c
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	ad = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b3) != ad) == ad {
		goto c
	}
	F = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	Fn1090(m, b+640, b+400, b+384)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(b4, float64(0)) != 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	Fn1129(m, l0, b+368)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	I = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	Fn1139(m, b+576, b+352, b+336, 1689480292)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	K = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn1312(m, b+640, b+320, b+304, b+288, 10)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[2]))))
	t = ae * 12
	p = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(bA) <= uint32(p) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = p + af
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = 72
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(p)>>4)))) = uint8(bC)
	k = p
r:
	bE = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	q = ag + k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	ah = k + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	base.MemoryFill(m, ag+ah, int32(0), int32(32))
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(k)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = L & 4294967295
	if P == O {
		u = bv
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn1512(m, b+640, b+272)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	Fn2582(m, b+256)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	u = base.I32_trunc_sat_f64_u(b5)
s:
	v = j + u
	b6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = j + base.I32_trunc_sat_f64_u(b6)
	ai = 0
	i = ai
	e = ai
n:
	if P != 72 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj <= e {
		goto f
	}
	if uint32(aj) <= uint32(e) {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bH) <= uint32(e) {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+bI+e<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
h:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	l = e + 1
i:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	A = base.F64_convert_i32_s(i)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = A
	ao = i + 1
	if -1 < i {
		r = i
		goto v
	}
	if base.F64_gt(A, float64(0)) != 0 {
		goto w
	}
	ap = 0
x:
	r = ap
v:
	if ao < i {
		goto y
	}
	z = ao
z:
	if 2147483646 < uint32(r) {
		goto o
	}
	if base.F64_ne(A, base.F64_convert_i32_u(r)) != 0 {
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	Fn2578(m, k, r, b)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		i = z
		e = l
		goto n
	}
a:
	return
m:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if av&4294967167 != 67 {
		goto A
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
B:
	n = *(*float64)(unsafe.Add(a, uint32(b)+512))
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	C = B + -1
	if 3 < uint64(C) {
		goto j
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto C
	}
	D = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(D) {
		goto D
	}
	E = D
E:
	o = E
	goto e
A:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	Fn982(m, b+512, b+416)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto B
j:
	o = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto e
C:
	if base.F64_ge(n, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
F:
	aA = Fn2603(m, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	o = aA
	goto e
D:
	E = 9221120237041090560
	goto E
q:
	bD = Fn2503(m, af, 72)
	a = m.M
	k = bD
	goto r
g:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ab
	goto h
f:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aS != 0 {
		goto G
	}
	if u == 0 {
		goto H
	}
G:
	bO = 0
	bP = m.G0
	c = bP - 16
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = *(*float64)(unsafe.Add(a, _consts[90]))
	x = am + base.I32_trunc_sat_f64_u(b7)
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bQ) < 5 {
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 4 < uint32(bR) {
		goto J
	}
I:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(c))) = U
d:
	bT = 0
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[91])) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[90])) = aU
	m.G0 = c + 16
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Fn983(m, b+640, b+208)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
H:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	Fn1129(m, b+640, b+192)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	W = 4674162468140875776
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	Fn1312(m, b+640, b+176, b+160, b+144, 10)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 41
	*(*float64)(unsafe.Add(a, uint32(l0))) = aq
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Y+-1) {
		goto K
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto p
	}
b:
	m.G0 = b + 656
	return
t:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	Fn1088(m, b+528, b+240)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bK) < 3 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bL) <= 2 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+bM)+16))
	if g == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(g) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
l:
	T = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(T+-1) {
		goto M
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+448))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		l = e
		goto i
	}
	goto f
u:
	if f&4398046511104 != 0 {
		ak = b + 640
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
k:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	goto l
L:
	if g&4398046511104 != 0 {
		al = b + 448
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
M:
	if T == 0 {
		l = e
		goto i
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	bN = Fn2487(m, b+224)
	a = m.M
	if bN == 0 {
		l = e
		goto i
	}
	goto f
J:
	bS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(am+bS)+32))
	if h == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
		*(*int64)(unsafe.Add(a, uint32(c))) = V
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2482(m, c, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
p:
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b8) == 57544 {
		goto b
	}
	Z = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn1139(m, b+640, b+112, b+96, 132808088)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if y&-129 == 67 {
		goto b
	}
	if y < 6 {
		goto b
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	an = 0
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b9) != an) == an {
		goto b
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	Fn1148(m, b+608, b+80, b+64)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
K:
	if Y == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	bX = Fn2487(m, b+128)
	a = m.M
	if bX == 0 {
		goto b
	}
	goto p
w:
	ap = -1
	goto x
y:
	z = 2147483647
	goto z
o:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn1126(m, b+640, b+48, b+32, b+16)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	i = z
	e = l
	goto n
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bK, bL, b, q, bM, bN, aq, bO, bP, J, ar, bQ, bR, as, at, au int32
	var av, bS, aw, r, bT, s, t, ax, l, ay, az, n, K, bU, L, N int32
	var bV, aA, aB, bW, bX, O, aC, bY, u, aD, d, e, aE, aF, bZ, aG int32
	var aH, P, v, b0, b1, b2, b3, f, aI, aJ, Q, R, w, x, y, b4 int32
	var aK, b5, aL, b6, b7, S, T, aM, U, V, aN, b8, aO, b9, ca, W int32
	var aP, cb, aQ, aR, g, aS, cc, h, o, cd, ce, cf, X, cg, aT, Y int32
	var z, ch, ci, aU, cj, ck, cl, cm, aV, aW, Z, A, cn, co, cp, aX int32
	var cq, i, p, cr, cs, ct, aa, cu, aY, ab, B, cv, cw, aZ, cx, cy int32
	var cz, cA, C, cB, cC, ac, a0, cD int32
	var ad, D, cE, ae, af, a1, j, a2, cF, E, a3, cG, cH, a4, cI, cJ int64
	var cK, ag, a5, cL, cM, a6, a7, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, ah, cZ, c0, c1, a8, c2, c3, a9, ba, c4, c5, c6, c7 int64
	var c8, c9, da, db, bb, dc, dd, bc, bd, de, df, dg, dh, di, dj, dk int64
	var dl, be, ai, dm, dn, bf, bg, aj, bh, ak, bi, bj, F, bk, bl, bm int64
	var do, dp, dq, bn, al, dr, ds, bo, bp, am, bq, an, br, bs, G, bt int64
	var bu, bv, dt, bw, du, dv, bx, by, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, ao, bz, bA, dG, dH, dI, dJ, ap, H, dK, I, c float64
	var bB, k, bC, bD, dL, dM, dN, bE, bF, bG, dO, dP, bH, bI, bJ, dQ float64
	var dR float64
	_, _, _, _, _, _ = ce, cj, cm, cs, cx, cA
	bK = 0
	ad = 0
	bL = m.G0
	b = bL - 576
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*float64)(unsafe.Add(a, uint32(l4)))
	bM = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(dC))))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(bM)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	cE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cE
	bN = Fn2605(m, b+432, b+416)
	a = m.M
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if bN != 1 {
		goto D
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ae != 0 {
		goto k
	}
	if af&4294967295 != 5 {
		goto k
	}
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	j = *(*int64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(dD))))
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	cF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	if base.I32_wrap_i64(a2) != 0 {
		goto m
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(dE) != 0 {
		goto m
	}
	ag = 195
	ao = float64(5088)
F:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(a5+-1) {
		goto G
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto n
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*float64)(unsafe.Add(a, uint32(l0))) = ao
g:
	m.G0 = b + 576
	return
o:
	if uint32(g) < 8193 {
		goto H
	}
	aS = 67
	cc = m.G0
	h = cc - 32
	m.G0 = h
	o = g
p:
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	if cd != 0 {
		goto I
	}
	Fn2505(m)
	a = m.M
	goto p
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto J
	}
	aQ = 2147483647
K:
	if base.F64_ne(k, k) != 0 {
		goto L
	}
	aR = aQ
M:
	g = aR
	goto o
r:
	aD = b + 560
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+u)))
	aE = e << 1
	aF = aE + 6
	if uint32(aF) < 8193 {
		goto N
	}
	bZ = Fn2503(m, aF, 67)
	a = m.M
	f = bZ
s:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto t
	}
	aI = e & 3
	if uint32(e) < 4 {
		T = 0
		goto O
	}
	aJ = 0
	Q = f
	R = u
P:
	w = d + Q
	x = 4
	y = d + R
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+x))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(b4)
	aK = 6
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*uint16)(unsafe.Add(a, uint32(w+aK))) = uint16(b5)
	aL = 8
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+aK))))
	*(*uint16)(unsafe.Add(a, uint32(w+aL))) = uint16(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	*(*uint16)(unsafe.Add(a, uint32(w+10))) = uint16(b7)
	S = aJ + x
	if e&-4 != S {
		aJ = S
		Q = Q + aL
		R = R + x
		goto P
	}
	if aI == 0 {
		goto t
	}
	T = S
O:
	aM = 4
	U = T + u + d + aM
	V = f + T<<1 + d + aM
	aN = aI
Q:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(b8)
	aO = aN + -1
	if aO != 0 {
		U = U + 1
		V = V + 2
		aN = aO
		goto Q
	}
t:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(f)
	dN = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bE = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dN))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bb+-1) {
		goto R
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto u
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = bE
	goto g
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(a8+-1) {
		goto S
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto w
	}
d:
	da = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto g
D:
	if ae != 0 {
		u = bK
		goto r
	}
	goto v
k:
	if af&4294967167 != 67 {
		goto T
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = af
	ap = dI
U:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ap
	if ae == 0 {
		goto v
	}
	as = base.I32_trunc_sat_f64_u(ap)
	if base.I32_wrap_i64(ah) == 195 {
		u = as
		goto r
	}
	at = q + as
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != -1 {
		aB = au
		goto V
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	av = b + 384
	H = float64(0)
	bS = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(av)))
	r = aw + base.I32_trunc_sat_f64_u(dK)
	bT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(aw+(bT-s)+-4)))
	if t < bS {
		c = H
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < ax {
		N = ax
		goto x
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(av)+8))
	l = base.I32_wrap_i64(c1)
	if 83 <= l {
		goto W
	}
	n = 1
h:
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < K {
		goto X
	}
	if t < s {
		c = H
		goto f
	}
	I = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(n)))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto y
	}
	L = base.I32_trunc_sat_f64_s(I)
Y:
	if L < 0 {
		c = H
		goto f
	}
	N = L
x:
	c = base.F64_convert_i32_u(N)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aA = base.I32_trunc_sat_f64_s(c)
Z:
	aB = aA
V:
	bB = base.F64_convert_i32_s(aB)
	k = base.F64_add(base.F64_add(bB, bB), float64(4))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_s(k)
	goto o
E:
	if j&4398046511104 != 0 {
		aq = b + 528
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
m:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	a3 = 4662333922049261568
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	cG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	Fn1167(m, b+544, b+128, b+112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	a4 = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	cI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	Fn1167(m, b+448, b+96, b+80)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ag = cK
	ao = dF
	goto F
n:
	dG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dG) == 57672 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ao
	a6 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn1139(m, b+560, b+48, b+32, 132808088)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if J&-129 == 67 {
		goto b
	}
	if J < 6 {
		goto b
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ar = 0
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dH) != ar) == ar {
		goto b
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	Fn1148(m, b+528, b+16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
G:
	if a5 == 0 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	bO = Fn2487(m, b+64)
	a = m.M
	if bO == 0 {
		goto b
	}
	goto n
a:
	return
T:
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT&4294967167 != 67 {
		goto aa
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cV
ab:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ah = cY
	ap = dJ
	goto U
aa:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	Fn982(m, b+560, b+400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ab
W:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto ac
	}
	ay = 8
ad:
	if l == 89 {
		goto ae
	}
	az = ay
af:
	n = az
	goto h
ac:
	ay = 4
	goto ad
ae:
	az = 2
	goto af
y:
	bU = Fn2490(m, I)
	a = m.M
	L = bU
	goto Y
X:
	if K*n+s <= t {
		N = K
		goto x
	}
	c = H
	goto f
z:
	bV = Fn2490(m, c)
	a = m.M
	aA = bV
	goto Z
w:
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dL) == 57672 {
		goto d
	}
	a9 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn1139(m, b+560, b+192, b+176, 132808088)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if O&-129 == 67 {
		goto d
	}
	if O < 6 {
		goto d
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aC = 0
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dM) != aC) == aC {
		goto d
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	Fn1148(m, b+528, b+160, b+144)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
S:
	if a8 == 0 {
		goto d
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	bW = Fn2487(m, b+208)
	a = m.M
	if bW == 0 {
		goto d
	}
	goto w
N:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE+13)>>3))+uint32(_consts[92]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[2]))))
	P = aG * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if !(uint32(b0) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = v + aH
		b1 = *(*int32)(unsafe.Add(a, _consts[5]))
		b2 = 67
		*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(v)>>4)))) = uint8(b2)
		f = v
		goto s
	}
	b3 = Fn2503(m, aH, 67)
	a = m.M
	f = b3
	goto s
u:
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dO) == 57672 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bE
	bc = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn1139(m, b+560, b+272, b+256, 132808088)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if W&-129 == 67 {
		goto c
	}
	if W < 6 {
		goto c
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aP = 0
	if base.B2i32(W != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dP) != aP) == aP {
		goto c
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dj
	Fn1148(m, b+528, b+240, b+224)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
R:
	if bb == 0 {
		goto c
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dd
	b9 = Fn2487(m, b+288)
	a = m.M
	if b9 == 0 {
		goto c
	}
	goto u
J:
	aQ = -2147483648
	goto K
L:
	aR = 0
	goto M
i:
	if g == 0 {
		goto ag
	}
	base.MemoryCopy(m, q+C, at, g)
ag:
	bH = base.F64_convert_i32_u(C)
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bw+-1) {
		goto ah
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto j
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = bH
	goto g
H:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[92]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[2]))))
	Z = aV * 12
	A = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	if uint32(cn) <= uint32(A) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3]))) = A + aW
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	cp = 67
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(A)>>4)))) = uint8(cp)
	C = A
	goto i
aj:
	C = aU
	goto i
ak:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = ck
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	do = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(do) >> 20)
	cl = *(*int32)(unsafe.Add(a, _consts[95]))
	cm = Fn2475(m, cl, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = h + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))) = z + aT
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(z)>>4)))) = uint8(aS)
	aU = z
	goto A
I:
	ce = 0
	dk = *(*int64)(unsafe.Add(a, _consts[96]))
	dl = *(*int64)(unsafe.Add(a, _consts[97]))
	be = dk + dl
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	dm = *(*int64)(unsafe.Add(a, _consts[99]))
	if dm < 51 {
		ak = ai
		goto am
	}
	dn = *(*int64)(unsafe.Add(a, _consts[100]))
	bf = dn << 1
	bg = 134217728
	if bf < bg {
		goto an
	}
	aj = bg
ao:
	if ai < aj {
		goto ap
	}
	bh = ai
aq:
	ak = bh
am:
	bi = 134217728
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	F = 0
as:
	bk = 1048576
	if uint64(bk) < uint64(F) {
		goto at
	}
	bl = bk
au:
	if uint64(F) < uint64(ak) {
		goto av
	}
	bm = ak
aw:
	if be < bm {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2524(m, be)
	a = m.M
ax:
	if uint32(o) < 8193 {
		goto ay
	}
	cf = Fn2525(m, o, aS)
	a = m.M
	aU = cf
	goto A
an:
	aj = bf
	goto ao
ap:
	bh = aj
	goto aq
ar:
	F = int64(uint64(bi-bj) >> 2)
	goto as
at:
	bl = F
	goto au
av:
	bm = bl
	goto aw
ay:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[92]))))
	cg = Fn2523(m, X)
	a = m.M
	if cg == 0 {
		goto ak
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[2]))))
	Y = X * 12
	z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	if uint32(ch) <= uint32(z) {
		o = aT
		goto p
	}
	goto al
ai:
	aX = 67
	cq = m.G0
	i = cq - 32
	m.G0 = i
	p = aW
B:
	cr = *(*int32)(unsafe.Add(a, _consts[16]))
	if cr != 0 {
		goto az
	}
	Fn2505(m)
	a = m.M
	goto B
aA:
	C = aZ
	goto i
aB:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dt = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dt) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[95]))
	cA = Fn2475(m, cz, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = i + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = B + aY
	cw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(B)>>4)))) = uint8(aX)
	aZ = B
	goto C
az:
	cs = 0
	dp = *(*int64)(unsafe.Add(a, _consts[96]))
	dq = *(*int64)(unsafe.Add(a, _consts[97]))
	bn = dp + dq
	al = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	dr = *(*int64)(unsafe.Add(a, _consts[99]))
	if dr < 51 {
		an = al
		goto aD
	}
	ds = *(*int64)(unsafe.Add(a, _consts[100]))
	bo = ds << 1
	bp = 134217728
	if bo < bp {
		goto aE
	}
	am = bp
aF:
	if al < am {
		goto aG
	}
	bq = al
aH:
	an = bq
aD:
	br = 134217728
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bs) < uint64(br) {
		goto aI
	}
	G = 0
aJ:
	bt = 1048576
	if uint64(bt) < uint64(G) {
		goto aK
	}
	bu = bt
aL:
	if uint64(G) < uint64(an) {
		goto aM
	}
	bv = an
aN:
	if bn < bv {
		goto aO
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2524(m, bn)
	a = m.M
aO:
	if uint32(p) < 8193 {
		goto aP
	}
	ct = Fn2525(m, p, aX)
	a = m.M
	aZ = ct
	goto C
aE:
	am = bo
	goto aF
aG:
	bq = am
	goto aH
aI:
	G = int64(uint64(br-bs) >> 2)
	goto aJ
aK:
	bu = G
	goto aL
aM:
	bv = bu
	goto aN
aP:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[92]))))
	cu = Fn2523(m, aa)
	a = m.M
	if cu == 0 {
		goto aB
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[2]))))
	ab = aa * 12
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(cv) <= uint32(B) {
		p = aY
		goto B
	}
	goto aC
j:
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dQ) == 57672 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bH
	bx = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	Fn1139(m, b+560, b+352, b+336, 132808088)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ac&-129 == 67 {
		goto e
	}
	if ac < 6 {
		goto e
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a0 = 0
	if base.B2i32(ac != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dR) != a0) == a0 {
		goto e
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dB
	Fn1148(m, b+528, b+320, b+304)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto e
ah:
	if bw == 0 {
		goto e
	}
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dv
	cB = Fn2487(m, b+368)
	a = m.M
	if cB == 0 {
		goto e
	}
	goto j
	goto j
}
func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, bE, bF, f, bG, bH, bI, bJ, bK, am, bL, bM, bN, bO, an, ao int64
	var bP, bQ, ap, bR, bS, bT, bU, bV, bW, l, aq, bX, bY, ar, as, bZ int64
	var b0, b1, b2, b3 int64
	var b4, b, b5, b6, v, K, at, i, w, L, au, av, aw, ax, N, ay int32
	var O, n, az, aA, aB, aC, x, P, o, aD, aE, aF, Q, R, aG, aH int32
	var aI, aJ, aK, b7, S, y, aL, aM, b8, aN, z, T, b9, aO, U, aP int32
	var aQ, p, aR, aS, g, aT, c, d, A, ca, V, q, aU, aV, aW, aX int32
	var B, aY, cb, cc, aZ, a0, r, W, cd, a1, ce, a2, a3, cf, a4, C int32
	var cg, X, Y, D, a5, a6, ch, E, Z, F, ci, a7, s, a8, a9, cj int32
	var ba, bb, ck, bc, aa, cl, cm, bd, ab, be, bf, t, bg, cn, co, ac int32
	var ad, ae, cp, bh, cq, j, cr, bi, cs, ct, cu, G, af, cv, cw, bj int32
	var bk, bl, bm, bn, H, cx, ag, ah, cy, bo, bp, cz, I, bq, cA, br int32
	var bs, cB, bt, bu, ai, cC, J, h, bv, bw, bx, aj, cD, cE, cF, cG int32
	var cH, cI, by, bz, ak, cJ, cK, bA, bB int32
	var cL, e, bC, cM, u, k, bD, cN float64
	al = 0
	b4 = m.G0
	b = b4 - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 != 9 {
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn1507(m, b+288, b+224)
	a = m.M
	cL = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(cL) != 0 {
		goto g
	}
	Fn1412(m, b+240, 9)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(f)
	if v == 5 {
		g = 0
		goto h
	}
	K = base.I32_trunc_sat_f64_u(e)
	at = 2147483647
	if uint32(K) < uint32(at) {
		goto p
	}
	i = at
q:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(w+K)))
	if v != 67 {
		goto r
	}
	au = 1
	av = L << (uint(au) % 32)
	if au <= av {
		goto s
	}
	p = 374761393
f:
	aR = (int32(uint32(p)>>15) ^ p) * -2048144777
	aS = (int32(uint32(aR)>>13) ^ aR) * -1028477379
	g = int32(uint32(aS)>>16) ^ aS
h:
	aT = base.I32_trunc_sat_f64_u(bC)
	if aT == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + aT
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if A != 0 {
		goto t
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bC
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	V = ca * 20
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = V + q
	if v != 5 {
		goto u
	}
	if V < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(e)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto v
	}
	aX = aW
w:
	B = q
x:
	aY = c + B
	cb = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if cb != aX {
		goto y
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if cc&255 == 5 {
		j = B
		goto c
	}
y:
	aZ = B + 20
	if aZ < aU {
		B = aZ
		goto x
	}
a:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn1121(m, l0, b+16, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
b:
	m.G0 = b + 304
	return
r:
	S = L + i
	if L < 4 {
		z = i
		T = 374761393
		goto z
	}
	y = i
	aL = 374761393
A:
	aM = y + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(w+4+y)))
	aN = base.I32_rotl(b8*-1028477379+aL, int32(17)) * 668265263
	if y+8 <= S {
		y = aM
		aL = aN
		goto A
	}
	z = aM
	T = aN
z:
	if S == z {
		U = T
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w+z)+4))
	aO = -1
	U = base.I32_rotl(b9&int32(int64(aO<<(uint((S-z)<<3)%32))^int64(aO))*-1028477379+T, int32(17)) * 668265263
B:
	aP = (int32(uint32(U)>>15) ^ U) * -2048144777
	aQ = (int32(uint32(aP)>>13) ^ aP) * -1028477379
	g = int32(uint32(aQ)>>16) ^ aQ
	goto h
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn1121(m, l0, b+208, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto b
	}
e:
	return
p:
	i = K
	goto q
s:
	aw = av + i
	ax = 0
	N = ax
	ay = ax
	O = 374761393
	n = i + 2
C:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(w+n+2))))
	aA = int32(int64(az&255<<(uint(N)%32)) | int64(ay))
	aB = N + 8
	if aB != 32 {
		x = aB
		P = aA
		o = O
		goto D
	}
	aC = 0
	x = aC
	P = aC
	o = base.I32_rotl(aA*-1028477379+O, int32(17)) * 668265263
D:
	aD = int32(uint32(az) >> 8)
	if aD == 0 {
		Q = x
		R = P
		goto E
	}
	aE = int32(int64(aD<<(uint(x)%32)) | int64(P))
	aF = x + 8
	if aF == 32 {
		goto F
	}
	Q = aF
	R = aE
E:
	if aw <= n {
		goto G
	}
	aI = Q
	aJ = R
	aK = o
H:
	N = aI
	ay = aJ
	O = aK
	n = n + 2
	goto C
G:
	if Q == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(R*-1028477379+o, int32(17)) * 668265263
	goto f
F:
	aG = base.I32_rotl(aE*-1028477379+o, int32(17)) * 668265263
	aH = 0
	if n < aw {
		aI = aH
		aJ = aH
		aK = aG
		goto H
	}
	p = aG
	goto f
d:
	h = J + -1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if bv != 0 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = h * 20
	aj = c + bw + bx
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if cD&1 != 0 {
		goto J
	}
	bD = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if l != 58 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn2591(m, b+288, b+32)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto b
L:
	J = af + 1
	goto d
i:
	if ai != 0 {
		J = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(k, float64(0)) != 0 {
		goto M
	}
	bt = 2147483647
N:
	if base.F64_ne(k, k) != 0 {
		goto O
	}
	bu = bt
P:
	ai = bu
	goto i
t:
	if v != 5 {
		goto Q
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bi == 0 {
		goto a
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[101]))
	cu = *(*int32)(unsafe.Add(a, uint32(c+ct+A*24)+8))
	G = cu + c + 17
	af = cs
R:
	cv = *(*int32)(unsafe.Add(a, uint32(G+-5)))
	if cv != base.I32_trunc_sat_f64_u(e) {
		goto S
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cw&255 == 5 {
		goto L
	}
S:
	bj = af + 1
	if bi != bj {
		G = G + 12
		af = bj
		goto R
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-cr), float64(20)), float64(1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(k)
	goto i
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&8 != 0 {
		goto T
	}
	if V < 1 {
		goto a
	}
	r = q
U:
	W = c + r
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if cd != g {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if a1 == base.I32_trunc_sat_f64_u(e) {
		j = r
		goto c
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	bL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	ce = Fn2594(m, b+96, b+80)
	a = m.M
	if ce != 0 {
		j = r
		goto c
	}
V:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto U
	}
	goto a
v:
	aX = aV
	goto w
T:
	if a0&32 == 0 {
		goto W
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	a3 = b + 288
	cf = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(b+144)))
	C = a4 + base.I32_trunc_sat_f64_u(cM)
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = a4 + cg
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	D = Y & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	a6 = int32(1) << (uint(Y) % 32)
	if a6 < 16 {
		E = cf
		goto k
	}
	if 15 < uint32(D) {
		goto X
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
Y:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	E = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if E == 0 {
		goto Z
	}
	base.MemoryFill(m, Z, int32(0), E)
Z:
	if a5 < 1 {
		goto aa
	}
	F = 0
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(X+F*20)))
	a7 = ci
ac:
	s = a7 & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ad
	}
	a8 = 2
	a9 = Z + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cj != 0 {
		goto m
	}
	ba = F + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	aa = ba
ae:
	if aa != a5 {
		F = aa
		goto ab
	}
aa:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = an
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = an
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	cm = cl & 223
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(cm)
W:
	bd = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(ab)%32)))
	bf = g
af:
	t = bf & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto ag
	}
	bg = 2
	cn = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ac = cn
ah:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cp != g {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bh == base.I32_trunc_sat_f64_u(e) {
		j = ad
		goto c
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	bP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	cq = Fn2594(m, b+128, b+112)
	a = m.M
	if cq != 0 {
		j = ad
		goto c
	}
ai:
	bf = t + 1
	goto af
l:
	ch = Fn2490(m, u)
	a = m.M
	E = ch
	goto k
X:
	u = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto Y
aj:
	bc = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	aa = bc
	goto ae
m:
	a7 = s + 1
	goto ac
ad:
	bb = Z + s>>3*20 + s<<1&14
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if ck == 0 {
		goto aj
	}
	goto m
ag:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ac = co
	goto ah
Q:
	if A == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[101]))
	bl = A * 24
	bm = bk + bl
	bn = c + bm
	H = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(H) {
		goto ak
	}
	if H == 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ag = c + cx + 8
	ah = 0
al:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cy == g {
		goto am
	}
	bo = ah + 1
	if H != bo {
		ag = ag + 12
		ah = bo
		goto al
	}
	goto a
n:
	cA = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cA + I*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(e) {
		J = I
		goto d
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	cB = Fn2594(m, b+176, b+160)
	a = m.M
	if cB == 0 {
		goto a
	}
	J = I
	goto d
am:
	I = ah + 1
	bq = bk
	goto n
ak:
	bp = Fn1585(m, bm, H, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[101]))
	I = bp
	bq = cz
	goto n
M:
	bt = -2147483648
	goto N
O:
	bu = 0
	goto P
an:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = c + cK
	bB = h << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+h+bB&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	cN = *(*float64)(unsafe.Add(a, uint32(bA+bB+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cN
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c+by+bz)))
	if ak != 0 {
		goto ao
	}
	ar = 0
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(ak)
	if ak != 0 {
		goto aq
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
I:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[101]))
	cG = *(*int32)(unsafe.Add(a, uint32(c+cF+bv*24)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c+cG+h*12+16))))
	if cH&1 == cE {
		goto an
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = h<<3 + h&-8 + 8
	bz = cI
	goto o
J:
	by = bx + 8
	bz = bw
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
ao:
	ar = 6
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn1693(m, l0, b+64, b+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn1182(m *base.Module, l0 int32) int32 {
	a := m.M
	var jF, b, c, c2, c3, jG, jH, c4, bp, jI, c5, h, jJ, c6, aM, bq int32
	var C, jK, jL, jM, jN, jO, jP, jQ, Z, c7, br, jR, jS, c8, c9, jT int32
	var jU, aN, jV, bs, da, db, dc, jW, jX, bt, dd, de, df, dg, aO, bu int32
	var jY, aP, jZ, dh, aQ, bv, bw, di, dj, dk, j0, j1, dl, dm, dn, do int32
	var dp, j2, j3, dq, bx, dr, ds, by, j4, j5, j6, dt, du, dv, dw, j7 int32
	var j8, dx, dy, bz, dz, dA, dB, j9, ka, dC, bA, kb, dD, i, kc, dE int32
	var aR, bB, D, kd, ke, kf, kg, kh, ki, kj, aa, dF, bC, kk, kl, dG int32
	var dH, km, kn, j, ko, dI, dJ, dK, kp, dL, dM, dN, bD, kq, dO, k int32
	var kr, dP, aS, bE, E, ks, kt, ku, kv, kw, kx, ky, ab, dQ, bF, kz int32
	var kA, dR, dS, kB, kC, kD, dT, dU, dV, kE, dW, dX, dY, bG, kF, dZ int32
	var l, kG, d0, aT, bH, F, kH, kI, kJ, kK, kL, kM, kN, ac, d1, bI int32
	var kO, kP, d2, d3, kQ, kR, kS, d4, d5, d6, kT, d7, d8, d9, bJ, kU int32
	var ea, n, kV, eb, aU, bK, G, kW, kX, kY, kZ, k0, k1, k2, ad, ec int32
	var bL, k3, k4, ed, ee, k5, k6, k7, ef, eg, eh, k8, k9, ei, ej, ek int32
	var la, lb, el, bM, lc, em, o, ld, en, aV, bN, H, le, lf, lg, lh int32
	var li, lj, lk, ae, eo, bO, ll, lm, ep, eq, ln, lo, lp, er, es, et int32
	var lq, eu, ev, ew, bP, lr, ex, p, ls, ey, aW, bQ, I, lt, lu, lv int32
	var lw, lx, ly, lz, af, ez, bR, lA, lB, eA, eB, lC, lD, lE, eC, eD int32
	var eE, lF, lG, J, eF, lH, bS, bT, eG, K, bU, eH, lI, eI, ag, eJ int32
	var eK, eL, eM, eN, eO, eP, lJ, eQ, eR, bV, eS, eT, eU, eV, eW, bW int32
	var lK, aX, aY, eX, aZ, L, eY, bX, bY, eZ, e0, e1, lL, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, a0, fa, bZ, b0, b1, lM, lN, a1, b2, lO, fb int32
	var a2, b3, b4, fc, fd, fe, lP, lQ, ff, fg, fh, fi, fj, lR, lS, fk int32
	var a3, fl, fm, b5, a4, b6, lT, lU, lV, fn, fo, fp, fq, lW, lX, fr int32
	var fs, b7, ft, fu, fv, fw, lY, lZ, fx, b8, l1, fy, q, l2, fz, a5 int32
	var b9, N, l3, l4, l5, l6, l7, l8, l9, ah, fA, ca, ma, mb, fB, fC int32
	var mc, md, d, me, fD, fE, fF, mf, fG, fH, fI, cb, mg, fJ, r, mh int32
	var fK, a6, cc, O, mi, mj, mk, ml, mm, mn, mo, ai, fL, cd, mp, mq int32
	var fM, fN, mr, ms, mt, fO, fP, fQ, mu, fR, fS, fT, ce, mv, fU, s int32
	var mw, fV, a7, cf, P, mx, my, mz, mA, mB, mC, mD, aj, fW, cg, mE int32
	var mF, fX, fY, mG, mH, mI, fZ, f0, f1, mJ, f2, f3, f4, ch, mK, f5 int32
	var t, mL, f6, a8, ci, Q, mM, mN, mO, mP, mQ, mR, mS, ak, f7, cj int32
	var mT, mU, f8, f9, mV, mW, mX, ga, gb, gc, mY, gd, ge, gf, ck, mZ int32
	var gg, u, m0, gh, a9, cl, R, m1, m2, m3, m4, m5, m6, m7, al, gi int32
	var cm, m8, m9, gj, gk, na, nb, nc, gl, gm, gn, nd, gp, gq, gr, cn int32
	var ne, gs, v, nf, gt, ba, co, S, ng, nh, ni, nj, nk, nl, nm, am int32
	var gu, cp, nn, no, gv, gw, np, nq, nr, gx, gy, gz, ns, gA, gB, gC int32
	var cq, nt, gD, w, nu, gE, bb, cr, T, nv, nw, nx, ny, nz, nA, nB int32
	var an, gF, cs, nC, nD, gG, gH, nE, nF, nG, gI, gJ, gK, nH, gL, gM int32
	var gN, ct, nI, gO, x, nJ, gP, bc, cu, U, nK, nL, nM, nN, nO, nP int32
	var nQ, ao, gQ, cv, nR, nS, gR, gS, nT, nU, nV, gT, gU, gV, nW, gW int32
	var gX, gY, cw, nX, gZ, y, nY, g0, bd, cx, V, nZ, n0, n1, n2, n3 int32
	var n4, n5, ap, g1, cy, n6, n7, g2, g3, n8, n9, oa, g4, g5, g6, ob int32
	var g7, g8, g9, cz, oc, ha, z, od, hb, be, cA, W, oe, of, og, oh int32
	var oi, oj, ok, aq, hc, cB, ol, om, hd, he, on, oo, op, hf, hg, hh int32
	var oq, or, hi, os, cC, cD, hj, X, cE, hk, ot, hl, ar, hm, hn, ho int32
	var hp, hq, hr, hs, ou, ht, hu, cF, hv, hw, hx, hy, hz, cG, ov, bf int32
	var bg, hA, bh, Y, hB, cH, cI, hC, hD, hE, ow, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, as, hN, cJ, cK, ox, oy, bi, cL, oz, hO, bj, cM, cN int32
	var hP, hQ, hR, oA, oB, hS, hT, hU, hV, hW, oC, oD, hX, bk, hY, hZ int32
	var cO, bl, cP, oE, oF, oG, h0, h1, h2, h3, oH, oI, h4, h5, cQ, h6 int32
	var h7, h8, h9, oJ, oK, oL, at, oM, oN, oO, oP, oQ, oR, oS, oT, ia int32
	var ib, ic, oU, oV, au, oW, oX, oY, oZ, o0, o1, o2, o3, id, ie, ig int32
	var A, ih, B, o4, f, ii, ij, ik, il, cR, im, in, o5, o6, o7, g int32
	var o8, o9, bm, io, ip, bn, iq, pa, bo, cS, cT, ir, is, it, pb, pc int32
	var iu, iv, iw, ix, iy, pd, pe, iz, cU, iA, cV, iB, iC, pf, pg, iD int32
	var iE, iF, iG, iH, ph, pi, iI, iJ, iK, cW, iL, iM, iN, e, pj, pk int32
	var pl int32
	var av, iO, pm, pn, cX, iP, iQ, po, pp, aw, iR, pq, ax, iS, pr, ay float64
	var iT, ps, az, iU, pt, aA, iV, pu, aB, iW, pv, pw, px, py, cY, iX float64
	var iY, pz, pA, aC, iZ, pB, aD, i0, pC, aE, i1, pD, aF, i2, pE, aG float64
	var i3, pF, aH, i4, pG, aI, i5, pH, aJ, i6, pI, aK, i7, pJ, aL, i8 float64
	var pK, pL, pM, pN, cZ, i9, ja, pO, pP, pQ, pR, pS, pT, pU, pV, pW float64
	var pX, pY, pZ, p0, p1, p2, c0, jb, c1, p3 float64
	var jc, p4, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, ju, p5, p6, p7, p8, p9, qa, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jG, jT, jU, jW, j0, j2, j4, j7, j9, km, kn, kp, kB, kC, kE, kQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kR, kT, k5, k6, la, ln, lo, lq, lC, lD, lF, lH, lK, lP, lR, lT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lW, lY, mc, md, mf, mr, ms, mu, mG, mH, mJ, mV, mW, mY, na, nb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nd, np, nq, ns, nE, nF, nH, nT, nU, nW, n8, n9, ob, on, oo, oq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ov, oA, oC, oE, oH, oL, oO, oR, oV, oY, o1, pb, pd, pf, ph
	jF = m.G0
	b = jF - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	if l0|32 != 100 {
		goto as
	}
	c2 = 1
	c3 = b + 144
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[102]))
	c4 = (jH + c2) << 3
	bp = *(*int32)(unsafe.Add(a, _consts[103]))
	if c4 <= bp {
		goto at
	}
	if bp != 0 {
		goto au
	}
	av = float64(4096)
av:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto u
	}
	c5 = base.I32_trunc_sat_f64_s(av)
aw:
	h = c5
ax:
	if h < c4 {
		h = h << 1
		goto ax
	}
	if uint32(h) < 8193 {
		goto ay
	}
	jJ = Fn2503(m, h, 0)
	a = m.M
	Z = jJ
d:
	c7 = 2147483647
	if uint32(Z) < uint32(c7) {
		goto az
	}
	br = c7
aA:
	iO = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto v
	}
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[102]))
	c8 = jS << 3
	if c8 == jR {
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c9+br, c9+base.I32_trunc_sat_f64_u(iO), c8)
v:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	jT = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(br)
	*(*int32)(unsafe.Add(a, _consts[103])) = h
at:
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(c3))) = jc
	jU = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	jV = *(*int32)(unsafe.Add(a, _consts[102]))
	pm = *(*float64)(unsafe.Add(a, _consts[104]))
	bs = base.I32_trunc_sat_f64_u(pm)
	da = jV<<3 + bs
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aB
	}
	dc = db
aC:
	*(*int64)(unsafe.Add(a, uint32(aN+dc))) = 244813135920
	jW = 0
	jX = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = jX + 1
	if l0 != 68 {
		e = c2
		goto a
	}
	bt = c << 3
	dd = bt + bs
	de = 2147483647
	if uint32(dd) < uint32(de) {
		goto aD
	}
	df = de
aE:
	p4 = *(*int64)(unsafe.Add(a, uint32(aN+bs+bt)))
	*(*int64)(unsafe.Add(a, uint32(aN+df))) = p4
	dg = 1
	aO = c + dg
	*(*int32)(unsafe.Add(a, _consts[102])) = aO
	bu = 1114111
	jY = m.G0
	aP = jY - 16
	m.G0 = aP
	jZ = 0
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	pn = *(*float64)(unsafe.Add(a, _consts[104]))
	aQ = dh + c<<3
	bv = c + 1
	bw = jZ
	di = aO
	cX = pn
aF:
	dj = base.I32_trunc_sat_f64_u(cX)
	dk = *(*int32)(unsafe.Add(a, uint32(aQ+dj)))
	if dk <= bw {
		bx = di
		iQ = cX
		dr = dj
		goto aG
	}
	Fn1020(m, aP, 1)
	a = m.M
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[102]))
	iP = *(*float64)(unsafe.Add(a, _consts[104]))
	dl = base.I32_trunc_sat_f64_u(iP)
	dm = j1<<3 + dl
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto aH
	}
	do = dn
aI:
	dp = dh + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bw
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[102]))
	dq = j3 + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = dq
	bx = dq
	iQ = iP
	dr = dl
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(aQ+dr+4)))
	by = ds + 1
	if bu <= ds {
		goto aJ
	}
	if bv < dg+c {
		aQ = aQ + 8
		bv = bv + 1
		bw = by
		di = bx
		cX = iQ
		goto aF
	}
aJ:
	if bu < by {
		dy = bx
		goto aK
	}
	Fn1020(m, aP, 1)
	a = m.M
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[0]))
	j6 = *(*int32)(unsafe.Add(a, _consts[102]))
	po = *(*float64)(unsafe.Add(a, _consts[104]))
	dt = j6<<3 + base.I32_trunc_sat_f64_u(po)
	du = 2147483647
	if uint32(dt) < uint32(du) {
		goto aL
	}
	dv = du
aM:
	dw = j5 + dv
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(dw))) = by
	j7 = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[102]))
	dx = j8 + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = dx
	dy = dx
aK:
	m.G0 = aP + 16
	bz = dy - aO
	dz = bz << 3
	if dz == 0 {
		goto aN
	}
	pp = *(*float64)(unsafe.Add(a, _consts[104]))
	dA = aN + base.I32_trunc_sat_f64_u(pp)
	base.MemoryCopy(m, dA+bt, dA+aO<<3, dz)
aN:
	*(*int32)(unsafe.Add(a, _consts[102])) = bz + c
	e = bz
a:
	m.G0 = b + 160
	return e
aO:
	jD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jD
	jE = 4672733103024766976
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jE
	*(*int64)(unsafe.Add(a, uint32(b))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jD
	Fn1174(m, b, b)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jB
	jC = 4672722107908489216
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jB
	Fn1174(m, b, b+48)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jz
	jA = 4665456535072145408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jz
	Fn1174(m, b, b+64)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	switch base.I32_rotl(l0+-83, int32(30)) {
	case 0, 8:
		goto aP
	case 1, 9:
		goto aQ
	default:
	}
	h9 = -1
	if l0|32 != 112 {
		e = h9
		goto a
	}
	oJ = 0
	oK = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if oK&144 == oJ {
		e = h9
		goto a
	}
	oL = 0
	at = *(*int32)(unsafe.Add(a, _consts[107]))
	oM = *(*int32)(unsafe.Add(a, _consts[108]))
	if oM <= at {
		goto x
	}
	oN = *(*int32)(unsafe.Add(a, _consts[108]))
	if oN <= at {
		ia = -1
		goto y
	}
	pQ = *(*float64)(unsafe.Add(a, _consts[109]))
	if base.F64_eq(pQ, float64(0)) != 0 {
		goto aR
	}
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[0]))
	pR = *(*float64)(unsafe.Add(a, _consts[110]))
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(oP+base.I32_trunc_sat_f64_u(pR)+at<<1)+4)))
	ib = oQ
aS:
	if ib != 123 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = at + 1
	ic = Fn1184(m)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto c
	}
	oV = 0
	au = *(*int32)(unsafe.Add(a, _consts[107]))
	oW = *(*int32)(unsafe.Add(a, _consts[108]))
	if oW <= au {
		goto w
	}
	oX = *(*int32)(unsafe.Add(a, _consts[108]))
	if oX <= au {
		id = -1
		goto z
	}
	pT = *(*float64)(unsafe.Add(a, _consts[109]))
	if base.F64_eq(pT, float64(0)) != 0 {
		goto aT
	}
	oY = 0
	oZ = *(*int32)(unsafe.Add(a, _consts[0]))
	pU = *(*float64)(unsafe.Add(a, _consts[110]))
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(oZ+base.I32_trunc_sat_f64_u(pU)+au<<1)+4)))
	ie = o0
aU:
	if ie != 125 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = au + 1
	if l0 != 80 {
		e = ic
		goto a
	}
	jt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jt
	p5 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p5
	p6 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p6
	ig = 32
	A = b + ig
	ih = 16
	B = b + ih
	o4 = m.G0
	f = o4 - ig
	m.G0 = f
	p7 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = qa
	ii = Fn2607(m, f+ih, f)
	a = m.M
	if ii != 2 {
		g = ii
		goto b
	}
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	if jv != 2 {
		jw = jv
		goto aV
	}
	pW = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pW))
	jw = 1
aV:
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(B)+8)))
	if jx != 2 {
		jy = jx
		goto aW
	}
	pX = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pX))
	jy = 1
aW:
	ij = base.I32_wrap_i64(jy)
	ik = base.I32_wrap_i64(jw)
	if ik&-129 != 67 {
		goto A
	}
	if ij != 1 {
		goto A
	}
	pY = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_eq(pY, float64(0)) != 0 {
		goto aX
	}
	g = 0
b:
	m.G0 = f + 32
	if g == 0 {
		goto aO
	}
	o8 = 0
	o9 = m.G0
	bm = o9 - 16
	m.G0 = bm
	io = Fn1179(m, c, ic)
	a = m.M
	ip = io + c
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	iq = *(*int32)(unsafe.Add(a, _consts[102]))
	if io < 1 {
		iC = o8
		goto B
	}
	pa = 0
	p2 = *(*float64)(unsafe.Add(a, _consts[104]))
	bo = bn + c<<3
	cS = pa
	cT = c + 1
	c0 = p2
	ir = iq
aY:
	is = base.I32_trunc_sat_f64_u(c0)
	it = *(*int32)(unsafe.Add(a, uint32(bo+is)))
	if it <= cS {
		c1 = c0
		cU = ir
		iA = is
		goto aZ
	}
	Fn1020(m, bm, 1)
	a = m.M
	pb = 0
	pc = *(*int32)(unsafe.Add(a, _consts[102]))
	jb = *(*float64)(unsafe.Add(a, _consts[104]))
	iu = base.I32_trunc_sat_f64_u(jb)
	iv = pc<<3 + iu
	iw = 2147483647
	if uint32(iv) < uint32(iw) {
		goto a0
	}
	ix = iw
a1:
	iy = bn + ix
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = it + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = cS
	pd = 0
	pe = *(*int32)(unsafe.Add(a, _consts[102]))
	iz = pe + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = iz
	c1 = jb
	cU = iz
	iA = iu
aZ:
	cV = *(*int32)(unsafe.Add(a, uint32(bo+iA+4)))
	iB = cV + 1
	if 1114110 < cV {
		goto a2
	}
	if cT < ip {
		bo = bo + 8
		cS = iB
		cT = cT + 1
		c0 = c1
		ir = cU
		goto aY
	}
a2:
	if cV < 1114111 {
		iC = iB
		goto B
	}
	iJ = base.I32_trunc_sat_f64_u(c1)
	iK = cU
a3:
	cW = iK - iq
	iL = cW << 3
	if iL == 0 {
		goto a4
	}
	iM = bn + iJ
	iN = 3
	base.MemoryCopy(m, iM+c<<(uint(iN)%32), iM+ip<<(uint(iN)%32), iL)
a4:
	*(*int32)(unsafe.Add(a, _consts[102])) = cW + c
	m.G0 = bm + 16
	e = cW
	goto a
u:
	jI = Fn2490(m, av)
	a = m.M
	c5 = jI
	goto aw
au:
	av = base.F64_convert_i32_s(bp)
	goto av
ay:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[92]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[2]))))
	bq = c6 * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	jK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	if uint32(jK) <= uint32(C) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3]))) = C + aM
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[5]))
	jN = 254
	*(*uint8)(unsafe.Add(a, uint32(jM+int32(uint32(C)>>4)))) = uint8(jN)
	if aM == jL {
		Z = C
		goto d
	}
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, jP+C, jO, aM)
	Z = C
	goto d
a5:
	jQ = Fn2503(m, aM, 0)
	a = m.M
	Z = jQ
	goto d
az:
	br = Z
	goto aA
aB:
	dc = da
	goto aC
aD:
	df = dd
	goto aE
aH:
	do = dm
	goto aI
aL:
	dv = dt
	goto aM
aP:
	fw = b + 144
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[102]))
	fx = (lZ + 1) << 3
	b8 = *(*int32)(unsafe.Add(a, _consts[103]))
	if fx <= b8 {
		goto a6
	}
	if b8 != 0 {
		goto a7
	}
	aC = float64(4096)
a8:
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto C
	}
	fy = base.I32_trunc_sat_f64_s(aC)
a9:
	q = fy
ba:
	if q < fx {
		q = q << 1
		goto ba
	}
	if uint32(q) < 8193 {
		goto bb
	}
	l2 = Fn2503(m, q, 0)
	a = m.M
	ah = l2
e:
	fA = 2147483647
	if uint32(ah) < uint32(fA) {
		goto bc
	}
	ca = fA
bd:
	iZ = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(iZ, float64(0)) != 0 {
		goto D
	}
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[102]))
	fB = mb << 3
	if fB == ma {
		goto D
	}
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fC+ca, fC+base.I32_trunc_sat_f64_u(iZ), fB)
D:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	mc = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(ca)
	*(*int32)(unsafe.Add(a, _consts[103])) = q
a6:
	jj = 0
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = jj
	*(*int64)(unsafe.Add(a, uint32(fw))) = jj
	md = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	me = *(*int32)(unsafe.Add(a, _consts[102]))
	pB = *(*float64)(unsafe.Add(a, _consts[104]))
	fD = me<<3 + base.I32_trunc_sat_f64_u(pB)
	fE = 2147483647
	if uint32(fD) < uint32(fE) {
		goto be
	}
	fF = fE
bf:
	*(*int64)(unsafe.Add(a, uint32(d+fF))) = 55834574857
	mf = 0
	fG = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = fG + 1
	fH = b + 144
	fI = (fG + 2) << 3
	cb = *(*int32)(unsafe.Add(a, _consts[103]))
	if fI <= cb {
		goto bg
	}
	if cb != 0 {
		goto bh
	}
	aD = float64(4096)
bi:
	if base.F64_gt(aD, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(aD, float64(2.147483648e+09)) == 0 {
		goto E
	}
	fJ = base.I32_trunc_sat_f64_s(aD)
bj:
	r = fJ
bk:
	if r < fI {
		r = r << 1
		goto bk
	}
	if uint32(r) < 8193 {
		goto bl
	}
	mh = Fn2503(m, r, 0)
	a = m.M
	ai = mh
f:
	fL = 2147483647
	if uint32(ai) < uint32(fL) {
		goto bm
	}
	cd = fL
bn:
	i0 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i0, float64(0)) != 0 {
		goto F
	}
	mp = 0
	mq = *(*int32)(unsafe.Add(a, _consts[102]))
	fM = mq << 3
	if fM == mp {
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fN+cd, fN+base.I32_trunc_sat_f64_u(i0), fM)
F:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	mr = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cd)
	*(*int32)(unsafe.Add(a, _consts[103])) = r
bg:
	jk = 0
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = jk
	*(*int64)(unsafe.Add(a, uint32(fH))) = jk
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[102]))
	pC = *(*float64)(unsafe.Add(a, _consts[104]))
	fO = mt<<3 + base.I32_trunc_sat_f64_u(pC)
	fP = 2147483647
	if uint32(fO) < uint32(fP) {
		goto bo
	}
	fQ = fP
bp:
	*(*int64)(unsafe.Add(a, uint32(d+fQ))) = 137438953504
	mu = 0
	fR = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = fR + 1
	fS = b + 144
	fT = (fR + 2) << 3
	ce = *(*int32)(unsafe.Add(a, _consts[103]))
	if fT <= ce {
		goto bq
	}
	if ce != 0 {
		goto br
	}
	aE = float64(4096)
bs:
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto G
	}
	fU = base.I32_trunc_sat_f64_s(aE)
bt:
	s = fU
bu:
	if s < fT {
		s = s << 1
		goto bu
	}
	if uint32(s) < 8193 {
		goto bv
	}
	mw = Fn2503(m, s, 0)
	a = m.M
	aj = mw
g:
	fW = 2147483647
	if uint32(aj) < uint32(fW) {
		goto bw
	}
	cg = fW
bx:
	i1 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto H
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[102]))
	fX = mF << 3
	if fX == mE {
		goto H
	}
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fY+cg, fY+base.I32_trunc_sat_f64_u(i1), fX)
H:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	mG = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cg)
	*(*int32)(unsafe.Add(a, _consts[103])) = s
bq:
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = jl
	*(*int64)(unsafe.Add(a, uint32(fS))) = jl
	mH = 0
	mI = *(*int32)(unsafe.Add(a, _consts[102]))
	pD = *(*float64)(unsafe.Add(a, _consts[104]))
	fZ = mI<<3 + base.I32_trunc_sat_f64_u(pD)
	f0 = 2147483647
	if uint32(fZ) < uint32(f0) {
		goto by
	}
	f1 = f0
bz:
	*(*int64)(unsafe.Add(a, uint32(d+f1))) = 687194767520
	mJ = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = f2 + 1
	f3 = b + 144
	f4 = (f2 + 2) << 3
	ch = *(*int32)(unsafe.Add(a, _consts[103]))
	if f4 <= ch {
		goto bA
	}
	if ch != 0 {
		goto bB
	}
	aF = float64(4096)
bC:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto I
	}
	f5 = base.I32_trunc_sat_f64_s(aF)
bD:
	t = f5
bE:
	if t < f4 {
		t = t << 1
		goto bE
	}
	if uint32(t) < 8193 {
		goto bF
	}
	mL = Fn2503(m, t, 0)
	a = m.M
	ak = mL
h:
	f7 = 2147483647
	if uint32(ak) < uint32(f7) {
		goto bG
	}
	cj = f7
bH:
	i2 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i2, float64(0)) != 0 {
		goto J
	}
	mT = 0
	mU = *(*int32)(unsafe.Add(a, _consts[102]))
	f8 = mU << 3
	if f8 == mT {
		goto J
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, f9+cj, f9+base.I32_trunc_sat_f64_u(i2), f8)
J:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	mV = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cj)
	*(*int32)(unsafe.Add(a, _consts[103])) = t
bA:
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = jm
	*(*int64)(unsafe.Add(a, uint32(f3))) = jm
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[102]))
	pE = *(*float64)(unsafe.Add(a, _consts[104]))
	ga = mX<<3 + base.I32_trunc_sat_f64_u(pE)
	gb = 2147483647
	if uint32(ga) < uint32(gb) {
		goto bI
	}
	gc = gb
bJ:
	*(*int64)(unsafe.Add(a, uint32(d+gc))) = 24739011630720
	mY = 0
	gd = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = gd + 1
	ge = b + 144
	gf = (gd + 2) << 3
	ck = *(*int32)(unsafe.Add(a, _consts[103]))
	if gf <= ck {
		goto bK
	}
	if ck != 0 {
		goto bL
	}
	aG = float64(4096)
bM:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto K
	}
	gg = base.I32_trunc_sat_f64_s(aG)
bN:
	u = gg
bO:
	if u < gf {
		u = u << 1
		goto bO
	}
	if uint32(u) < 8193 {
		goto bP
	}
	m0 = Fn2503(m, u, 0)
	a = m.M
	al = m0
i:
	gi = 2147483647
	if uint32(al) < uint32(gi) {
		goto bQ
	}
	cm = gi
bR:
	i3 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i3, float64(0)) != 0 {
		goto L
	}
	m8 = 0
	m9 = *(*int32)(unsafe.Add(a, _consts[102]))
	gj = m9 << 3
	if gj == m8 {
		goto L
	}
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gk+cm, gk+base.I32_trunc_sat_f64_u(i3), gj)
L:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	na = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cm)
	*(*int32)(unsafe.Add(a, _consts[103])) = u
bK:
	jn = 0
	*(*int64)(unsafe.Add(a, uint32(ge)+8)) = jn
	*(*int64)(unsafe.Add(a, uint32(ge))) = jn
	nb = 0
	nc = *(*int32)(unsafe.Add(a, _consts[102]))
	pF = *(*float64)(unsafe.Add(a, _consts[104]))
	gl = nc<<3 + base.I32_trunc_sat_f64_u(pF)
	gm = 2147483647
	if uint32(gl) < uint32(gm) {
		goto bS
	}
	gn = gm
bT:
	*(*int64)(unsafe.Add(a, uint32(d+gn))) = 35227321769984
	nd = 0
	gp = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = gp + 1
	gq = b + 144
	gr = (gp + 2) << 3
	cn = *(*int32)(unsafe.Add(a, _consts[103]))
	if gr <= cn {
		goto bU
	}
	if cn != 0 {
		goto bV
	}
	aH = float64(4096)
bW:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto M
	}
	gs = base.I32_trunc_sat_f64_s(aH)
bX:
	v = gs
bY:
	if v < gr {
		v = v << 1
		goto bY
	}
	if uint32(v) < 8193 {
		goto bZ
	}
	nf = Fn2503(m, v, 0)
	a = m.M
	am = nf
j:
	gu = 2147483647
	if uint32(am) < uint32(gu) {
		goto b0
	}
	cp = gu
b1:
	i4 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i4, float64(0)) != 0 {
		goto N
	}
	nn = 0
	no = *(*int32)(unsafe.Add(a, _consts[102]))
	gv = no << 3
	if gv == nn {
		goto N
	}
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gw+cp, gw+base.I32_trunc_sat_f64_u(i4), gv)
N:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	np = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cp)
	*(*int32)(unsafe.Add(a, _consts[103])) = v
bU:
	jo = 0
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = jo
	*(*int64)(unsafe.Add(a, uint32(gq))) = jo
	nq = 0
	nr = *(*int32)(unsafe.Add(a, _consts[102]))
	pG = *(*float64)(unsafe.Add(a, _consts[104]))
	gx = nr<<3 + base.I32_trunc_sat_f64_u(pG)
	gy = 2147483647
	if uint32(gx) < uint32(gy) {
		goto b2
	}
	gz = gy
b3:
	*(*int64)(unsafe.Add(a, uint32(d+gz))) = 35360465756200
	ns = 0
	gA = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = gA + 1
	gB = b + 144
	gC = (gA + 2) << 3
	cq = *(*int32)(unsafe.Add(a, _consts[103]))
	if gC <= cq {
		goto b4
	}
	if cq != 0 {
		goto b5
	}
	aI = float64(4096)
b6:
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto O
	}
	gD = base.I32_trunc_sat_f64_s(aI)
b7:
	w = gD
b8:
	if w < gC {
		w = w << 1
		goto b8
	}
	if uint32(w) < 8193 {
		goto b9
	}
	nu = Fn2503(m, w, 0)
	a = m.M
	an = nu
k:
	gF = 2147483647
	if uint32(an) < uint32(gF) {
		goto ca
	}
	cs = gF
cb:
	i5 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i5, float64(0)) != 0 {
		goto P
	}
	nC = 0
	nD = *(*int32)(unsafe.Add(a, _consts[102]))
	gG = nD << 3
	if gG == nC {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gH+cs, gH+base.I32_trunc_sat_f64_u(i5), gG)
P:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	nE = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cs)
	*(*int32)(unsafe.Add(a, _consts[103])) = w
b4:
	jp = 0
	*(*int64)(unsafe.Add(a, uint32(gB)+8)) = jp
	*(*int64)(unsafe.Add(a, uint32(gB))) = jp
	nF = 0
	nG = *(*int32)(unsafe.Add(a, _consts[102]))
	pH = *(*float64)(unsafe.Add(a, _consts[104]))
	gI = nG<<3 + base.I32_trunc_sat_f64_u(pH)
	gJ = 2147483647
	if uint32(gI) < uint32(gJ) {
		goto cc
	}
	gK = gJ
cd:
	*(*int64)(unsafe.Add(a, uint32(d+gK))) = 35386235559983
	nH = 0
	gL = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = gL + 1
	gM = b + 144
	gN = (gL + 2) << 3
	ct = *(*int32)(unsafe.Add(a, _consts[103]))
	if gN <= ct {
		goto ce
	}
	if ct != 0 {
		goto cf
	}
	aJ = float64(4096)
cg:
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	gO = base.I32_trunc_sat_f64_s(aJ)
ch:
	x = gO
ci:
	if x < gN {
		x = x << 1
		goto ci
	}
	if uint32(x) < 8193 {
		goto cj
	}
	nJ = Fn2503(m, x, 0)
	a = m.M
	ao = nJ
l:
	gQ = 2147483647
	if uint32(ao) < uint32(gQ) {
		goto ck
	}
	cv = gQ
cl:
	i6 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i6, float64(0)) != 0 {
		goto R
	}
	nR = 0
	nS = *(*int32)(unsafe.Add(a, _consts[102]))
	gR = nS << 3
	if gR == nR {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gS+cv, gS+base.I32_trunc_sat_f64_u(i6), gR)
R:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	nT = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cv)
	*(*int32)(unsafe.Add(a, _consts[103])) = x
ce:
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(gM)+8)) = jq
	*(*int64)(unsafe.Add(a, uint32(gM))) = jq
	nU = 0
	nV = *(*int32)(unsafe.Add(a, _consts[102]))
	pI = *(*float64)(unsafe.Add(a, _consts[104]))
	gT = nV<<3 + base.I32_trunc_sat_f64_u(pI)
	gU = 2147483647
	if uint32(gT) < uint32(gU) {
		goto cm
	}
	gV = gU
cn:
	*(*int64)(unsafe.Add(a, uint32(d+gV))) = 35592393990239
	nW = 0
	gW = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = gW + 1
	gX = b + 144
	gY = (gW + 2) << 3
	cw = *(*int32)(unsafe.Add(a, _consts[103]))
	if gY <= cw {
		goto co
	}
	if cw != 0 {
		goto cp
	}
	aK = float64(4096)
cq:
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto S
	}
	gZ = base.I32_trunc_sat_f64_s(aK)
cr:
	y = gZ
cs:
	if y < gY {
		y = y << 1
		goto cs
	}
	if uint32(y) < 8193 {
		goto ct
	}
	nY = Fn2503(m, y, 0)
	a = m.M
	ap = nY
m:
	g1 = 2147483647
	if uint32(ap) < uint32(g1) {
		goto cu
	}
	cy = g1
cv:
	i7 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i7, float64(0)) != 0 {
		goto T
	}
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[102]))
	g2 = n7 << 3
	if g2 == n6 {
		goto T
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, g3+cy, g3+base.I32_trunc_sat_f64_u(i7), g2)
T:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	n8 = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cy)
	*(*int32)(unsafe.Add(a, _consts[103])) = y
co:
	jr = 0
	*(*int64)(unsafe.Add(a, uint32(gX)+8)) = jr
	*(*int64)(unsafe.Add(a, uint32(gX))) = jr
	n9 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[102]))
	pJ = *(*float64)(unsafe.Add(a, _consts[104]))
	g4 = oa<<3 + base.I32_trunc_sat_f64_u(pJ)
	g5 = 2147483647
	if uint32(g4) < uint32(g5) {
		goto cw
	}
	g6 = g5
cx:
	*(*int64)(unsafe.Add(a, uint32(d+g6))) = 52776558145536
	ob = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = g7 + 1
	g8 = b + 144
	g9 = (g7 + 2) << 3
	cz = *(*int32)(unsafe.Add(a, _consts[103]))
	if g9 <= cz {
		goto cy
	}
	if cz != 0 {
		goto cz
	}
	aL = float64(4096)
cA:
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto U
	}
	ha = base.I32_trunc_sat_f64_s(aL)
cB:
	z = ha
cC:
	if z < g9 {
		z = z << 1
		goto cC
	}
	if uint32(z) < 8193 {
		goto cD
	}
	od = Fn2503(m, z, 0)
	a = m.M
	aq = od
n:
	hc = 2147483647
	if uint32(aq) < uint32(hc) {
		goto cE
	}
	cB = hc
cF:
	i8 = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(i8, float64(0)) != 0 {
		goto V
	}
	ol = 0
	om = *(*int32)(unsafe.Add(a, _consts[102]))
	hd = om << 3
	if hd == ol {
		goto V
	}
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, he+cB, he+base.I32_trunc_sat_f64_u(i8), hd)
V:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	on = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(cB)
	*(*int32)(unsafe.Add(a, _consts[103])) = z
cy:
	js = 0
	*(*int64)(unsafe.Add(a, uint32(g8)+8)) = js
	*(*int64)(unsafe.Add(a, uint32(g8))) = js
	oo = 0
	op = *(*int32)(unsafe.Add(a, _consts[102]))
	pK = *(*float64)(unsafe.Add(a, _consts[104]))
	hf = op<<3 + base.I32_trunc_sat_f64_u(pK)
	hg = 2147483647
	if uint32(hf) < uint32(hg) {
		goto cG
	}
	hh = hg
cH:
	*(*int64)(unsafe.Add(a, uint32(d+hh))) = 280371170180863
	oq = 0
	or = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = or + 1
	if l0 != 83 {
		e = 10
		goto a
	}
	hi = 10 + c
	os = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	pL = *(*float64)(unsafe.Add(a, _consts[104]))
	cD = base.I32_trunc_sat_f64_u(pL)
	hj = cC + cD
	X = c + 1
cI:
	cE = X << 3
	hk = hj + cE
	ot = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if X <= c {
		cF = cE
		goto W
	}
	ar = cE
	hm = X + -1
cJ:
	hn = hj + ar
	ho = *(*int32)(unsafe.Add(a, uint32(hn+-8)))
	if ho <= hl {
		cF = ar
		goto W
	}
	hp = cD + ar
	hq = 2147483647
	if uint32(hp) < uint32(hq) {
		goto cK
	}
	hr = hq
cL:
	hs = cC + hr
	ou = *(*int32)(unsafe.Add(a, uint32(hn+-4)))
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = ou
	*(*int32)(unsafe.Add(a, uint32(hs))) = ho
	ht = ar + -8
	hu = hm + -1
	if c <= hu {
		ar = ht
		hm = hu
		goto cJ
	}
	cF = ht
W:
	hv = cF + cD
	hw = 2147483647
	if uint32(hv) < uint32(hw) {
		goto cM
	}
	hx = hw
cN:
	hy = cC + hx
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = ot
	*(*int32)(unsafe.Add(a, uint32(hy))) = hl
	hz = X + 1
	if hz < X {
		goto cO
	}
	cG = hz
cP:
	if cG < hi {
		X = cG
		goto cI
	}
	ov = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	pM = *(*float64)(unsafe.Add(a, _consts[104]))
	bg = base.I32_trunc_sat_f64_u(pM)
	hA = bf + bg
	bh = bf + (bg + c<<3)
	Y = c
	hB = c
cQ:
	cH = Y << 3
	cI = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if Y <= c {
		goto X
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hA+cH+-4)))
	if hD+1 < hC {
		goto X
	}
	if cI <= hD {
		as = Y
		goto Y
	}
	hE = cH + -8
	ow = *(*int32)(unsafe.Add(a, uint32(hA+hE)))
	hF = hE + bg
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto cR
	}
	hH = hG
cS:
	hI = bf + hH
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hI))) = ow
	as = Y
Y:
	hN = hB + 1
	if hN < hi {
		bh = bh + 8
		Y = as
		hB = hN
		goto cQ
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = as
	cJ = as - c
	cK = 1114111
	ox = 0
	oy = m.G0
	bi = oy - 16
	m.G0 = bi
	cL = *(*int32)(unsafe.Add(a, _consts[102]))
	if cJ < 1 {
		bl = ox
		cP = cL
		goto Z
	}
	oz = 0
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	pN = *(*float64)(unsafe.Add(a, _consts[104]))
	bj = hO + c<<3
	cM = c + 1
	cN = oz
	hP = cL
	cZ = pN
cT:
	hQ = base.I32_trunc_sat_f64_u(cZ)
	hR = *(*int32)(unsafe.Add(a, uint32(bj+hQ)))
	if hR <= cN {
		bk = hP
		ja = cZ
		hY = hQ
		goto cU
	}
	Fn1020(m, bi, 1)
	a = m.M
	oA = 0
	oB = *(*int32)(unsafe.Add(a, _consts[102]))
	i9 = *(*float64)(unsafe.Add(a, _consts[104]))
	hS = base.I32_trunc_sat_f64_u(i9)
	hT = oB<<3 + hS
	hU = 2147483647
	if uint32(hT) < uint32(hU) {
		goto cV
	}
	hV = hU
cW:
	hW = hO + hV
	*(*int32)(unsafe.Add(a, uint32(hW)+4)) = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = cN
	oC = 0
	oD = *(*int32)(unsafe.Add(a, _consts[102]))
	hX = oD + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = hX
	bk = hX
	ja = i9
	hY = hS
cU:
	hZ = *(*int32)(unsafe.Add(a, uint32(bj+hY+4)))
	cO = hZ + 1
	if cK <= hZ {
		bl = cO
		cP = bk
		goto Z
	}
	if cM < cJ+c {
		bj = bj + 8
		cM = cM + 1
		cN = cO
		hP = bk
		cZ = ja
		goto cT
	}
	bl = cO
	cP = bk
Z:
	if cK < bl {
		h5 = cP
		goto cX
	}
	Fn1020(m, bi, 1)
	a = m.M
	oE = 0
	oF = *(*int32)(unsafe.Add(a, _consts[0]))
	oG = *(*int32)(unsafe.Add(a, _consts[102]))
	pO = *(*float64)(unsafe.Add(a, _consts[104]))
	h0 = oG<<3 + base.I32_trunc_sat_f64_u(pO)
	h1 = 2147483647
	if uint32(h0) < uint32(h1) {
		goto cY
	}
	h2 = h1
cZ:
	h3 = oF + h2
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(h3))) = bl
	oH = 0
	oI = *(*int32)(unsafe.Add(a, _consts[102]))
	h4 = oI + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = h4
	h5 = h4
cX:
	m.G0 = bi + 16
	cQ = h5 - cL
	h6 = cQ << 3
	if h6 == 0 {
		goto c0
	}
	pP = *(*float64)(unsafe.Add(a, _consts[104]))
	h7 = d + base.I32_trunc_sat_f64_u(pP)
	h8 = 3
	base.MemoryCopy(m, h7+c<<(uint(h8)%32), h7+(cJ+c)<<(uint(h8)%32), h6)
c0:
	*(*int32)(unsafe.Add(a, _consts[102])) = cQ + c
	e = cQ
	goto a
aQ:
	dB = b + 144
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[102]))
	dC = (ka + 1) << 3
	bA = *(*int32)(unsafe.Add(a, _consts[103]))
	if dC <= bA {
		goto c1
	}
	if bA != 0 {
		goto c2
	}
	aw = float64(4096)
c3:
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	dD = base.I32_trunc_sat_f64_s(aw)
c4:
	i = dD
c5:
	if i < dC {
		i = i << 1
		goto c5
	}
	if uint32(i) < 8193 {
		goto c6
	}
	kc = Fn2503(m, i, 0)
	a = m.M
	aa = kc
o:
	dF = 2147483647
	if uint32(aa) < uint32(dF) {
		goto c7
	}
	bC = dF
c8:
	iR = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[102]))
	dG = kl << 3
	if dG == kk {
		goto ab
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dH+bC, dH+base.I32_trunc_sat_f64_u(iR), dG)
ab:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	km = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(bC)
	*(*int32)(unsafe.Add(a, _consts[103])) = i
c1:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = jd
	*(*int64)(unsafe.Add(a, uint32(dB))) = jd
	kn = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ko = *(*int32)(unsafe.Add(a, _consts[102]))
	pq = *(*float64)(unsafe.Add(a, _consts[104]))
	dI = ko<<3 + base.I32_trunc_sat_f64_u(pq)
	dJ = 2147483647
	if uint32(dI) < uint32(dJ) {
		goto c9
	}
	dK = dJ
da:
	*(*int64)(unsafe.Add(a, uint32(j+dK))) = 244813135920
	kp = 0
	dL = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = dL + 1
	dM = b + 144
	dN = (dL + 2) << 3
	bD = *(*int32)(unsafe.Add(a, _consts[103]))
	if dN <= bD {
		goto db
	}
	if bD != 0 {
		goto dc
	}
	ax = float64(4096)
dd:
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	dO = base.I32_trunc_sat_f64_s(ax)
de:
	k = dO
df:
	if k < dN {
		k = k << 1
		goto df
	}
	if uint32(k) < 8193 {
		goto dg
	}
	kr = Fn2503(m, k, 0)
	a = m.M
	ab = kr
p:
	dQ = 2147483647
	if uint32(ab) < uint32(dQ) {
		goto dh
	}
	bF = dQ
di:
	iS = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(iS, float64(0)) != 0 {
		goto ad
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[102]))
	dR = kA << 3
	if dR == kz {
		goto ad
	}
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dS+bF, dS+base.I32_trunc_sat_f64_u(iS), dR)
ad:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	kB = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(bF)
	*(*int32)(unsafe.Add(a, _consts[103])) = k
db:
	je = 0
	*(*int64)(unsafe.Add(a, uint32(dM)+8)) = je
	*(*int64)(unsafe.Add(a, uint32(dM))) = je
	kC = 0
	kD = *(*int32)(unsafe.Add(a, _consts[102]))
	pr = *(*float64)(unsafe.Add(a, _consts[104]))
	dT = kD<<3 + base.I32_trunc_sat_f64_u(pr)
	dU = 2147483647
	if uint32(dT) < uint32(dU) {
		goto dj
	}
	dV = dU
dk:
	*(*int64)(unsafe.Add(a, uint32(j+dV))) = 386547056705
	kE = 0
	dW = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = dW + 1
	dX = b + 144
	dY = (dW + 2) << 3
	bG = *(*int32)(unsafe.Add(a, _consts[103]))
	if dY <= bG {
		goto dl
	}
	if bG != 0 {
		goto dm
	}
	ay = float64(4096)
dn:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	dZ = base.I32_trunc_sat_f64_s(ay)
do:
	l = dZ
dp:
	if l < dY {
		l = l << 1
		goto dp
	}
	if uint32(l) < 8193 {
		goto dq
	}
	kG = Fn2503(m, l, 0)
	a = m.M
	ac = kG
q:
	d1 = 2147483647
	if uint32(ac) < uint32(d1) {
		goto dr
	}
	bI = d1
ds:
	iT = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(iT, float64(0)) != 0 {
		goto af
	}
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[102]))
	d2 = kP << 3
	if d2 == kO {
		goto af
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, d3+bI, d3+base.I32_trunc_sat_f64_u(iT), d2)
af:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	kQ = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(bI)
	*(*int32)(unsafe.Add(a, _consts[103])) = l
dl:
	jf = 0
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = jf
	*(*int64)(unsafe.Add(a, uint32(dX))) = jf
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[102]))
	ps = *(*float64)(unsafe.Add(a, _consts[104]))
	d4 = kS<<3 + base.I32_trunc_sat_f64_u(ps)
	d5 = 2147483647
	if uint32(d4) < uint32(d5) {
		goto dt
	}
	d6 = d5
du:
	*(*int64)(unsafe.Add(a, uint32(j+d6))) = 408021893215
	kT = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = d7 + 1
	d8 = b + 144
	d9 = (d7 + 2) << 3
	bJ = *(*int32)(unsafe.Add(a, _consts[103]))
	if d9 <= bJ {
		goto dv
	}
	if bJ != 0 {
		goto dw
	}
	az = float64(4096)
dx:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	ea = base.I32_trunc_sat_f64_s(az)
dy:
	n = ea
dz:
	if n < d9 {
		n = n << 1
		goto dz
	}
	if uint32(n) < 8193 {
		goto dA
	}
	kV = Fn2503(m, n, 0)
	a = m.M
	ad = kV
r:
	ec = 2147483647
	if uint32(ad) < uint32(ec) {
		goto dB
	}
	bL = ec
dC:
	iU = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(iU, float64(0)) != 0 {
		goto ah
	}
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[102]))
	ed = k4 << 3
	if ed == k3 {
		goto ah
	}
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ee+bL, ee+base.I32_trunc_sat_f64_u(iU), ed)
ah:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	k5 = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(bL)
	*(*int32)(unsafe.Add(a, _consts[103])) = n
dv:
	jg = 0
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = jg
	*(*int64)(unsafe.Add(a, uint32(d8))) = jg
	k6 = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[102]))
	pt = *(*float64)(unsafe.Add(a, _consts[104]))
	ef = k7<<3 + base.I32_trunc_sat_f64_u(pt)
	eg = 2147483647
	if uint32(ef) < uint32(eg) {
		goto dD
	}
	eh = eg
dE:
	*(*int64)(unsafe.Add(a, uint32(j+eh))) = 523986010209
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = k9 + 1
	ei = 4
	ej = *(*int32)(unsafe.Add(a, _consts[106]))
	if ej&144 == k8 {
		J = ei
		goto ai
	}
	if ej&2 == 0 {
		J = ei
		goto ai
	}
	ek = b + 144
	la = 0
	lb = *(*int32)(unsafe.Add(a, _consts[102]))
	el = (lb + 1) << 3
	bM = *(*int32)(unsafe.Add(a, _consts[103]))
	if el <= bM {
		goto dF
	}
	if bM != 0 {
		goto dG
	}
	aA = float64(4096)
dH:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	em = base.I32_trunc_sat_f64_s(aA)
dI:
	o = em
dJ:
	if o < el {
		o = o << 1
		goto dJ
	}
	if uint32(o) < 8193 {
		goto dK
	}
	ld = Fn2503(m, o, 0)
	a = m.M
	ae = ld
s:
	eo = 2147483647
	if uint32(ae) < uint32(eo) {
		goto dL
	}
	bO = eo
dM:
	iV = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(iV, float64(0)) != 0 {
		goto ak
	}
	ll = 0
	lm = *(*int32)(unsafe.Add(a, _consts[102]))
	ep = lm << 3
	if ep == ll {
		goto ak
	}
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eq+bO, eq+base.I32_trunc_sat_f64_u(iV), ep)
ak:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	ln = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(bO)
	*(*int32)(unsafe.Add(a, _consts[103])) = o
dF:
	jh = 0
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = jh
	*(*int64)(unsafe.Add(a, uint32(ek))) = jh
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[102]))
	pu = *(*float64)(unsafe.Add(a, _consts[104]))
	er = lp<<3 + base.I32_trunc_sat_f64_u(pu)
	es = 2147483647
	if uint32(er) < uint32(es) {
		goto dN
	}
	et = es
dO:
	*(*int64)(unsafe.Add(a, uint32(j+et))) = 1644972474751
	lq = 0
	eu = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = eu + 1
	ev = b + 144
	ew = (eu + 2) << 3
	bP = *(*int32)(unsafe.Add(a, _consts[103]))
	if ew <= bP {
		goto dP
	}
	if bP != 0 {
		goto dQ
	}
	aB = float64(4096)
dR:
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ex = base.I32_trunc_sat_f64_s(aB)
dS:
	p = ex
dT:
	if p < ew {
		p = p << 1
		goto dT
	}
	if uint32(p) < 8193 {
		goto dU
	}
	ls = Fn2503(m, p, 0)
	a = m.M
	af = ls
t:
	ez = 2147483647
	if uint32(af) < uint32(ez) {
		goto dV
	}
	bR = ez
dW:
	iW = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(iW, float64(0)) != 0 {
		goto am
	}
	lA = 0
	lB = *(*int32)(unsafe.Add(a, _consts[102]))
	eA = lB << 3
	if eA == lA {
		goto am
	}
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eB+bR, eB+base.I32_trunc_sat_f64_u(iW), eA)
am:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	lC = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(bR)
	*(*int32)(unsafe.Add(a, _consts[103])) = p
dP:
	ji = 0
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = ji
	*(*int64)(unsafe.Add(a, uint32(ev))) = ji
	lD = 0
	lE = *(*int32)(unsafe.Add(a, _consts[102]))
	pv = *(*float64)(unsafe.Add(a, _consts[104]))
	eC = lE<<3 + base.I32_trunc_sat_f64_u(pv)
	eD = 2147483647
	if uint32(eC) < uint32(eD) {
		goto dX
	}
	eE = eD
dY:
	*(*int64)(unsafe.Add(a, uint32(j+eE))) = 36464272351530
	lF = 0
	lG = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = lG + 1
	J = 6
ai:
	if l0 != 87 {
		e = J
		goto a
	}
	eF = J + c
	if J < 2 {
		goto dZ
	}
	lH = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	pw = *(*float64)(unsafe.Add(a, _consts[104]))
	bT = base.I32_trunc_sat_f64_u(pw)
	eG = bS + bT
	K = c + 1
d0:
	bU = K << 3
	eH = eG + bU
	lI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if K <= c {
		bV = bU
		goto an
	}
	ag = bU
	eJ = K + -1
d1:
	eK = eG + ag
	eL = *(*int32)(unsafe.Add(a, uint32(eK+-8)))
	if eL <= eI {
		bV = ag
		goto an
	}
	eM = bT + ag
	eN = 2147483647
	if uint32(eM) < uint32(eN) {
		goto d2
	}
	eO = eN
d3:
	eP = bS + eO
	lJ = *(*int32)(unsafe.Add(a, uint32(eK+-4)))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = lJ
	*(*int32)(unsafe.Add(a, uint32(eP))) = eL
	eQ = ag + -8
	eR = eJ + -1
	if c <= eR {
		ag = eQ
		eJ = eR
		goto d1
	}
	bV = eQ
an:
	eS = bV + bT
	eT = 2147483647
	if uint32(eS) < uint32(eT) {
		goto d4
	}
	eU = eT
d5:
	eV = bS + eU
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = lI
	*(*int32)(unsafe.Add(a, uint32(eV))) = eI
	eW = K + 1
	if eW < K {
		goto d6
	}
	bW = eW
d7:
	if bW < eF {
		K = bW
		goto d0
	}
dZ:
	if J < 1 {
		bZ = c
		goto d8
	}
	lK = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	px = *(*float64)(unsafe.Add(a, _consts[104]))
	aY = base.I32_trunc_sat_f64_u(px)
	eX = aX + aY
	aZ = aX + (aY + c<<3)
	L = c
	eY = c
d9:
	bX = L << 3
	bY = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if L <= c {
		goto ao
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(eX+bX+-4)))
	if e0+1 < eZ {
		goto ao
	}
	if bY <= e0 {
		a0 = L
		goto ap
	}
	e1 = bX + -8
	lL = *(*int32)(unsafe.Add(a, uint32(eX+e1)))
	e2 = e1 + aY
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto ea
	}
	e4 = e3
eb:
	e5 = aX + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e5))) = lL
	a0 = L
ap:
	fa = eY + 1
	if fa < eF {
		aZ = aZ + 8
		L = a0
		eY = fa
		goto d9
	}
	bZ = a0
d8:
	*(*int32)(unsafe.Add(a, _consts[102])) = bZ
	b0 = bZ - c
	b1 = 1114111
	lM = 0
	lN = m.G0
	a1 = lN - 16
	m.G0 = a1
	b2 = *(*int32)(unsafe.Add(a, _consts[102]))
	if b0 < 1 {
		a4 = lM
		b6 = b2
		goto aq
	}
	lO = 0
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	py = *(*float64)(unsafe.Add(a, _consts[104]))
	a2 = fb + c<<3
	b3 = c + 1
	b4 = lO
	fc = b2
	cY = py
ec:
	fd = base.I32_trunc_sat_f64_u(cY)
	fe = *(*int32)(unsafe.Add(a, uint32(a2+fd)))
	if fe <= b4 {
		a3 = fc
		iY = cY
		fl = fd
		goto ed
	}
	Fn1020(m, a1, 1)
	a = m.M
	lP = 0
	lQ = *(*int32)(unsafe.Add(a, _consts[102]))
	iX = *(*float64)(unsafe.Add(a, _consts[104]))
	ff = base.I32_trunc_sat_f64_u(iX)
	fg = lQ<<3 + ff
	fh = 2147483647
	if uint32(fg) < uint32(fh) {
		goto ee
	}
	fi = fh
ef:
	fj = fb + fi
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fe + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = b4
	lR = 0
	lS = *(*int32)(unsafe.Add(a, _consts[102]))
	fk = lS + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = fk
	a3 = fk
	iY = iX
	fl = ff
ed:
	fm = *(*int32)(unsafe.Add(a, uint32(a2+fl+4)))
	b5 = fm + 1
	if b1 <= fm {
		a4 = b5
		b6 = a3
		goto aq
	}
	if b3 < b0+c {
		a2 = a2 + 8
		b3 = b3 + 1
		b4 = b5
		fc = a3
		cY = iY
		goto ec
	}
	a4 = b5
	b6 = a3
aq:
	if b1 < a4 {
		fs = b6
		goto eg
	}
	Fn1020(m, a1, 1)
	a = m.M
	lT = 0
	lU = *(*int32)(unsafe.Add(a, _consts[0]))
	lV = *(*int32)(unsafe.Add(a, _consts[102]))
	pz = *(*float64)(unsafe.Add(a, _consts[104]))
	fn = lV<<3 + base.I32_trunc_sat_f64_u(pz)
	fo = 2147483647
	if uint32(fn) < uint32(fo) {
		goto eh
	}
	fp = fo
ei:
	fq = lU + fp
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(fq))) = a4
	lW = 0
	lX = *(*int32)(unsafe.Add(a, _consts[102]))
	fr = lX + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = fr
	fs = fr
eg:
	m.G0 = a1 + 16
	b7 = fs - b2
	ft = b7 << 3
	if ft == 0 {
		goto ej
	}
	pA = *(*float64)(unsafe.Add(a, _consts[104]))
	fu = j + base.I32_trunc_sat_f64_u(pA)
	fv = 3
	base.MemoryCopy(m, fu+c<<(uint(fv)%32), fu+(b0+c)<<(uint(fv)%32), ft)
ej:
	*(*int32)(unsafe.Add(a, _consts[102])) = b7 + c
	e = b7
	goto a
aa:
	kb = Fn2490(m, aw)
	a = m.M
	dD = kb
	goto c4
c2:
	aw = base.F64_convert_i32_s(bA)
	goto c3
c6:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[92]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[2]))))
	bB = dE * 12
	D = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	kd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	if uint32(kd) <= uint32(D) {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3]))) = D + aR
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[5]))
	kg = 254
	*(*uint8)(unsafe.Add(a, uint32(kf+int32(uint32(D)>>4)))) = uint8(kg)
	if aR == ke {
		aa = D
		goto o
	}
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ki+D, kh, aR)
	aa = D
	goto o
ek:
	kj = Fn2503(m, aR, 0)
	a = m.M
	aa = kj
	goto o
c7:
	bC = aa
	goto c8
c9:
	dK = dI
	goto da
ac:
	kq = Fn2490(m, ax)
	a = m.M
	dO = kq
	goto de
dc:
	ax = base.F64_convert_i32_s(bD)
	goto dd
dg:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[92]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[2]))))
	bE = dP * 12
	E = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3])))
	ks = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	if uint32(ks) <= uint32(E) {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3]))) = E + aS
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[5]))
	kv = 254
	*(*uint8)(unsafe.Add(a, uint32(ku+int32(uint32(E)>>4)))) = uint8(kv)
	if aS == kt {
		ab = E
		goto p
	}
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kx+E, kw, aS)
	ab = E
	goto p
el:
	ky = Fn2503(m, aS, 0)
	a = m.M
	ab = ky
	goto p
dh:
	bF = ab
	goto di
dj:
	dV = dT
	goto dk
ae:
	kF = Fn2490(m, ay)
	a = m.M
	dZ = kF
	goto do
dm:
	ay = base.F64_convert_i32_s(bG)
	goto dn
dq:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[92]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1)+uint32(_consts[2]))))
	bH = d0 * 12
	F = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3])))
	kH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	if uint32(kH) <= uint32(F) {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3]))) = F + aT
	kI = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[5]))
	kK = 254
	*(*uint8)(unsafe.Add(a, uint32(kJ+int32(uint32(F)>>4)))) = uint8(kK)
	if aT == kI {
		ac = F
		goto q
	}
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kM+F, kL, aT)
	ac = F
	goto q
em:
	kN = Fn2503(m, aT, 0)
	a = m.M
	ac = kN
	goto q
dr:
	bI = ac
	goto ds
dt:
	d6 = d4
	goto du
ag:
	kU = Fn2490(m, az)
	a = m.M
	ea = kU
	goto dy
dw:
	az = base.F64_convert_i32_s(bJ)
	goto dx
dA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[92]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1)+uint32(_consts[2]))))
	bK = eb * 12
	G = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	kW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	if uint32(kW) <= uint32(G) {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3]))) = G + aU
	kX = 0
	kY = *(*int32)(unsafe.Add(a, _consts[5]))
	kZ = 254
	*(*uint8)(unsafe.Add(a, uint32(kY+int32(uint32(G)>>4)))) = uint8(kZ)
	if aU == kX {
		ad = G
		goto r
	}
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, k1+G, k0, aU)
	ad = G
	goto r
en:
	k2 = Fn2503(m, aU, 0)
	a = m.M
	ad = k2
	goto r
dB:
	bL = ad
	goto dC
dD:
	eh = ef
	goto dE
aj:
	lc = Fn2490(m, aA)
	a = m.M
	em = lc
	goto dI
dG:
	aA = base.F64_convert_i32_s(bM)
	goto dH
dK:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[92]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(en<<1)+uint32(_consts[2]))))
	bN = en * 12
	H = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3])))
	le = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4])))
	if uint32(le) <= uint32(H) {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3]))) = H + aV
	lf = 0
	lg = *(*int32)(unsafe.Add(a, _consts[5]))
	lh = 254
	*(*uint8)(unsafe.Add(a, uint32(lg+int32(uint32(H)>>4)))) = uint8(lh)
	if aV == lf {
		ae = H
		goto s
	}
	li = 0
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, lj+H, li, aV)
	ae = H
	goto s
eo:
	lk = Fn2503(m, aV, 0)
	a = m.M
	ae = lk
	goto s
dL:
	bO = ae
	goto dM
dN:
	et = er
	goto dO
al:
	lr = Fn2490(m, aB)
	a = m.M
	ex = lr
	goto dS
dQ:
	aB = base.F64_convert_i32_s(bP)
	goto dR
dU:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[92]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[2]))))
	bQ = ey * 12
	I = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	lt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	if uint32(lt) <= uint32(I) {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3]))) = I + aW
	lu = 0
	lv = *(*int32)(unsafe.Add(a, _consts[5]))
	lw = 254
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(I)>>4)))) = uint8(lw)
	if aW == lu {
		af = I
		goto t
	}
	lx = 0
	ly = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ly+I, lx, aW)
	af = I
	goto t
ep:
	lz = Fn2503(m, aW, 0)
	a = m.M
	af = lz
	goto t
dV:
	bR = af
	goto dW
dX:
	eE = eC
	goto dY
d2:
	eO = eM
	goto d3
d4:
	eU = eS
	goto d5
d6:
	bW = 2147483647
	goto d7
ao:
	e6 = bX + aY
	e7 = 2147483647
	if uint32(e6) < uint32(e7) {
		goto eq
	}
	e8 = e7
er:
	e9 = aX + e8
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e9))) = eZ
	a0 = L + 1
	goto ap
ea:
	e4 = e2
	goto eb
eq:
	e8 = e6
	goto er
ee:
	fi = fg
	goto ef
eh:
	fp = fn
	goto ei
C:
	l1 = Fn2490(m, aC)
	a = m.M
	fy = l1
	goto a9
a7:
	aC = base.F64_convert_i32_s(b8)
	goto a8
bb:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[92]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(fz<<1)+uint32(_consts[2]))))
	b9 = fz * 12
	N = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[3])))
	l3 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[4])))
	if uint32(l3) <= uint32(N) {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[3]))) = N + a5
	l4 = 0
	l5 = *(*int32)(unsafe.Add(a, _consts[5]))
	l6 = 254
	*(*uint8)(unsafe.Add(a, uint32(l5+int32(uint32(N)>>4)))) = uint8(l6)
	if a5 == l4 {
		ah = N
		goto e
	}
	l7 = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, l8+N, l7, a5)
	ah = N
	goto e
es:
	l9 = Fn2503(m, a5, 0)
	a = m.M
	ah = l9
	goto e
bc:
	ca = ah
	goto bd
be:
	fF = fD
	goto bf
E:
	mg = Fn2490(m, aD)
	a = m.M
	fJ = mg
	goto bj
bh:
	aD = base.F64_convert_i32_s(cb)
	goto bi
bl:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[92]))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(fK<<1)+uint32(_consts[2]))))
	cc = fK * 12
	O = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	mi = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[4])))
	if uint32(mi) <= uint32(O) {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3]))) = O + a6
	mj = 0
	mk = *(*int32)(unsafe.Add(a, _consts[5]))
	ml = 254
	*(*uint8)(unsafe.Add(a, uint32(mk+int32(uint32(O)>>4)))) = uint8(ml)
	if a6 == mj {
		ai = O
		goto f
	}
	mm = 0
	mn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mn+O, mm, a6)
	ai = O
	goto f
et:
	mo = Fn2503(m, a6, 0)
	a = m.M
	ai = mo
	goto f
bm:
	cd = ai
	goto bn
bo:
	fQ = fO
	goto bp
G:
	mv = Fn2490(m, aE)
	a = m.M
	fU = mv
	goto bt
br:
	aE = base.F64_convert_i32_s(ce)
	goto bs
bv:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[92]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fV<<1)+uint32(_consts[2]))))
	cf = fV * 12
	P = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3])))
	mx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[4])))
	if uint32(mx) <= uint32(P) {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3]))) = P + a7
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[5]))
	mA = 254
	*(*uint8)(unsafe.Add(a, uint32(mz+int32(uint32(P)>>4)))) = uint8(mA)
	if a7 == my {
		aj = P
		goto g
	}
	mB = 0
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mC+P, mB, a7)
	aj = P
	goto g
eu:
	mD = Fn2503(m, a7, 0)
	a = m.M
	aj = mD
	goto g
bw:
	cg = aj
	goto bx
by:
	f1 = fZ
	goto bz
I:
	mK = Fn2490(m, aF)
	a = m.M
	f5 = mK
	goto bD
bB:
	aF = base.F64_convert_i32_s(ch)
	goto bC
bF:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[92]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[2]))))
	ci = f6 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3])))
	mM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[4])))
	if uint32(mM) <= uint32(Q) {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3]))) = Q + a8
	mN = 0
	mO = *(*int32)(unsafe.Add(a, _consts[5]))
	mP = 254
	*(*uint8)(unsafe.Add(a, uint32(mO+int32(uint32(Q)>>4)))) = uint8(mP)
	if a8 == mN {
		ak = Q
		goto h
	}
	mQ = 0
	mR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mR+Q, mQ, a8)
	ak = Q
	goto h
ev:
	mS = Fn2503(m, a8, 0)
	a = m.M
	ak = mS
	goto h
bG:
	cj = ak
	goto bH
bI:
	gc = ga
	goto bJ
K:
	mZ = Fn2490(m, aG)
	a = m.M
	gg = mZ
	goto bN
bL:
	aG = base.F64_convert_i32_s(ck)
	goto bM
bP:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[92]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(gh<<1)+uint32(_consts[2]))))
	cl = gh * 12
	R = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[4])))
	if uint32(m1) <= uint32(R) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3]))) = R + a9
	m2 = 0
	m3 = *(*int32)(unsafe.Add(a, _consts[5]))
	m4 = 254
	*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(R)>>4)))) = uint8(m4)
	if a9 == m2 {
		al = R
		goto i
	}
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, m6+R, m5, a9)
	al = R
	goto i
ew:
	m7 = Fn2503(m, a9, 0)
	a = m.M
	al = m7
	goto i
bQ:
	cm = al
	goto bR
bS:
	gn = gl
	goto bT
M:
	ne = Fn2490(m, aH)
	a = m.M
	gs = ne
	goto bX
bV:
	aH = base.F64_convert_i32_s(cn)
	goto bW
bZ:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[92]))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(gt<<1)+uint32(_consts[2]))))
	co = gt * 12
	S = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3])))
	ng = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4])))
	if uint32(ng) <= uint32(S) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3]))) = S + ba
	nh = 0
	ni = *(*int32)(unsafe.Add(a, _consts[5]))
	nj = 254
	*(*uint8)(unsafe.Add(a, uint32(ni+int32(uint32(S)>>4)))) = uint8(nj)
	if ba == nh {
		am = S
		goto j
	}
	nk = 0
	nl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nl+S, nk, ba)
	am = S
	goto j
ex:
	nm = Fn2503(m, ba, 0)
	a = m.M
	am = nm
	goto j
b0:
	cp = am
	goto b1
b2:
	gz = gx
	goto b3
O:
	nt = Fn2490(m, aI)
	a = m.M
	gD = nt
	goto b7
b5:
	aI = base.F64_convert_i32_s(cq)
	goto b6
b9:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[92]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<1)+uint32(_consts[2]))))
	cr = gE * 12
	T = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3])))
	nv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	if uint32(nv) <= uint32(T) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3]))) = T + bb
	nw = 0
	nx = *(*int32)(unsafe.Add(a, _consts[5]))
	ny = 254
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(T)>>4)))) = uint8(ny)
	if bb == nw {
		an = T
		goto k
	}
	nz = 0
	nA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nA+T, nz, bb)
	an = T
	goto k
ey:
	nB = Fn2503(m, bb, 0)
	a = m.M
	an = nB
	goto k
ca:
	cs = an
	goto cb
cc:
	gK = gI
	goto cd
Q:
	nI = Fn2490(m, aJ)
	a = m.M
	gO = nI
	goto ch
cf:
	aJ = base.F64_convert_i32_s(ct)
	goto cg
cj:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[92]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(gP<<1)+uint32(_consts[2]))))
	cu = gP * 12
	U = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3])))
	nK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[4])))
	if uint32(nK) <= uint32(U) {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3]))) = U + bc
	nL = 0
	nM = *(*int32)(unsafe.Add(a, _consts[5]))
	nN = 254
	*(*uint8)(unsafe.Add(a, uint32(nM+int32(uint32(U)>>4)))) = uint8(nN)
	if bc == nL {
		ao = U
		goto l
	}
	nO = 0
	nP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nP+U, nO, bc)
	ao = U
	goto l
ez:
	nQ = Fn2503(m, bc, 0)
	a = m.M
	ao = nQ
	goto l
ck:
	cv = ao
	goto cl
cm:
	gV = gT
	goto cn
S:
	nX = Fn2490(m, aK)
	a = m.M
	gZ = nX
	goto cr
cp:
	aK = base.F64_convert_i32_s(cw)
	goto cq
ct:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[92]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<1)+uint32(_consts[2]))))
	cx = g0 * 12
	V = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	nZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4])))
	if uint32(nZ) <= uint32(V) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3]))) = V + bd
	n0 = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[5]))
	n2 = 254
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(V)>>4)))) = uint8(n2)
	if bd == n0 {
		ap = V
		goto m
	}
	n3 = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, n4+V, n3, bd)
	ap = V
	goto m
eA:
	n5 = Fn2503(m, bd, 0)
	a = m.M
	ap = n5
	goto m
cu:
	cy = ap
	goto cv
cw:
	g6 = g4
	goto cx
U:
	oc = Fn2490(m, aL)
	a = m.M
	ha = oc
	goto cB
cz:
	aL = base.F64_convert_i32_s(cz)
	goto cA
cD:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[92]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(hb<<1)+uint32(_consts[2]))))
	cA = hb * 12
	W = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	oe = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4])))
	if uint32(oe) <= uint32(W) {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3]))) = W + be
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[5]))
	oh = 254
	*(*uint8)(unsafe.Add(a, uint32(og+int32(uint32(W)>>4)))) = uint8(oh)
	if be == of {
		aq = W
		goto n
	}
	oi = 0
	oj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, oj+W, oi, be)
	aq = W
	goto n
eB:
	ok = Fn2503(m, be, 0)
	a = m.M
	aq = ok
	goto n
cE:
	cB = aq
	goto cF
cG:
	hh = hf
	goto cH
cK:
	hr = hp
	goto cL
cM:
	hx = hv
	goto cN
cO:
	cG = 2147483647
	goto cP
X:
	hJ = cH + bg
	hK = 2147483647
	if uint32(hJ) < uint32(hK) {
		goto eC
	}
	hL = hK
eD:
	hM = bf + hL
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hM))) = hC
	as = Y + 1
	goto Y
cR:
	hH = hF
	goto cS
eC:
	hL = hJ
	goto eD
cV:
	hV = hT
	goto cW
cY:
	h2 = h0
	goto cZ
y:
	ib = ia
	goto aS
aR:
	oR = 0
	oS = *(*int32)(unsafe.Add(a, _consts[0]))
	pS = *(*float64)(unsafe.Add(a, _consts[110]))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(oS+base.I32_trunc_sat_f64_u(pS)+at)+4)))
	ia = oT
	goto y
c:
	return 0
z:
	ie = id
	goto aU
aT:
	o1 = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[0]))
	pV = *(*float64)(unsafe.Add(a, _consts[110]))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o2+base.I32_trunc_sat_f64_u(pV)+au)+4)))
	id = o3
	goto z
ar:
	o5 = 0
	o6 = *(*int32)(unsafe.Add(a, _consts[0]))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6+in)))
	g = base.B2i32(o7 == o5)
	goto b
A:
	cR = 0
	if ik != 1 {
		g = cR
		goto b
	}
	if ij&-129 != 67 {
		g = cR
		goto b
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_ne(p0, float64(0)) != 0 {
		g = cR
		goto b
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(B)))
	im = base.I32_trunc_sat_f64_u(p1)
	if im != 0 {
		in = im
		goto ar
	}
	g = 1
	goto b
aX:
	pZ = *(*float64)(unsafe.Add(a, uint32(A)))
	il = base.I32_trunc_sat_f64_u(pZ)
	if il != 0 {
		in = il
		goto ar
	}
	g = 1
	goto b
B:
	Fn1020(m, bm, 1)
	a = m.M
	pf = 0
	pg = *(*int32)(unsafe.Add(a, _consts[102]))
	p3 = *(*float64)(unsafe.Add(a, _consts[104]))
	iD = base.I32_trunc_sat_f64_u(p3)
	iE = pg<<3 + iD
	iF = 2147483647
	if uint32(iE) < uint32(iF) {
		goto eE
	}
	iG = iF
eF:
	iH = bn + iG
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(iH))) = iC
	ph = 0
	pi = *(*int32)(unsafe.Add(a, _consts[102]))
	iI = pi + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = iI
	iJ = iD
	iK = iI
	goto a3
a0:
	ix = iv
	goto a1
eE:
	iG = iE
	goto eF
}
func Fn1197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, ah, bn, bo, f, bp, bq, S, T, br, q, U, bs, c, V, W float64
	var bt, r, ai, bu, X, bv, d, bw, bx, by, aj float64
	var w, ak, x, al, am, bz, bA, an, Y, i, ao, bB, bC, bD, bE, j int64
	var s, ap, bF, bG, bH, Z, k, aq, bI, bJ, bK, bL, l, bM, bN, n int64
	var ar, bO, bP, bQ, as, bR, bS, bT, bU, at, au, t, av, bV, aw, ax int64
	var bW, b, y, bX, ay, az, aA, aB, bY, bZ, b0, aC, b1, b2, aD, aE int32
	var aF, u, aG, aH, aa, z, b3, b4, b5, b6, A, b7, aI, B, aJ, b8 int32
	var b9, aK, aL, ab, C, ca, cb, cc, cd, D, ce, aM, E, aN, cf, aO int32
	var aP, ac, F, cg, ch, ci, cj, G, ck, aQ, H, aR, cl, aS, aT, ad int32
	var I, cm, cn, co, cp, J, cq, aU, K, aV, cr, cs, ct, cu, cv, cw int32
	var cx, aW, aX, e, o, aY, p, aZ, g, cy, cz, a0, cA, L, cB, cC int32
	var cD, a1, cE, a2, a3, ae, a4, a5, af, N, cF, cG, cH, cI, v, cJ int32
	var a6, O, a7, a8, h, P, a9, cK, cL, ba, cM, cN, ag, cO, cP, cQ int32
	var bb, cR, cS, bc, bd, Q, cT, cU, be, bf, cV, cW, cX, bg, bh, bi int32
	var bj, cY, bk, cZ, c0, bl, bm, c1 int32
	_, _, _ = bX, cu, cY
	R = float64(0)
	w = 0
	bW = m.G0
	b = bW - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[113])) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = base.B2i32(y == 67)
	if y == 67 {
		goto q
	}
	ah = R
r:
	*(*float64)(unsafe.Add(a, _consts[109])) = ah
	if y == 67 {
		goto s
	}
	ay = 195
t:
	*(*int32)(unsafe.Add(a, _consts[114])) = ay
	if y == 67 {
		goto u
	}
	ak = 195
v:
	*(*int64)(unsafe.Add(a, _consts[115])) = ak
	bn = *(*float64)(unsafe.Add(a, uint32(l0)))
	az = base.I32_trunc_sat_f64_u(bn)
	*(*float64)(unsafe.Add(a, _consts[110])) = base.F64_convert_i32_u(az)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	bo = *(*float64)(unsafe.Add(a, uint32(l0)))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	aA = Fn2607(m, b+240, b+224)
	a = m.M
	if aA != 2 {
		aC = aA
		goto w
	}
	if am == 2 {
		goto h
	}
	if am&4294967167 != 67 {
		goto h
	}
	aB = base.I32_trunc_sat_f64_u(bo)
	if aB == 0 {
		f = R
		goto i
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+aB)))
	aC = base.B2i32(b0 == bY)
w:
	if aC != 0 {
		f = R
		goto i
	}
h:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+az)))
	f = base.F64_convert_i32_s(b2)
i:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aF = base.I32_trunc_sat_f64_s(f)
x:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = aF
	*(*int32)(unsafe.Add(a, _consts[106])) = l1
	*(*int32)(unsafe.Add(a, _consts[107])) = u
	*(*int32)(unsafe.Add(a, _consts[116])) = u
	*(*int32)(unsafe.Add(a, _consts[117])) = u
	*(*int32)(unsafe.Add(a, _consts[118])) = u
	*(*int32)(unsafe.Add(a, _consts[102])) = u
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[2]))))
	aa = aG * 12
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(b3) <= uint32(z) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = z + aH
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	b5 = 72
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(z)>>4)))) = uint8(b5)
	A = z
z:
	b7 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aI + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 8
	aJ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	base.MemoryFill(m, aI+aJ, int32(0), int32(64))
	b8 = 8
	*(*int64)(unsafe.Add(a, _consts[120])) = 72
	b9 = 0
	*(*float64)(unsafe.Add(a, _consts[121])) = base.F64_convert_i32_u(A)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[2]))))
	ab = aK * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(ca) <= uint32(C) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = C + aL
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = 72
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(C)>>4)))) = uint8(cc)
	D = C
B:
	ce = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aM + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b8
	aN = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	base.MemoryFill(m, aM+aN, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, _consts[122])) = 72
	cf = 0
	*(*float64)(unsafe.Add(a, _consts[123])) = base.F64_convert_i32_u(D)
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	ac = aO * 12
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if uint32(cg) <= uint32(F) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = F + aP
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	ci = 72
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(F)>>4)))) = uint8(ci)
	G = F
D:
	ck = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aQ + G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aR = G + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[124])) = 72
	cl = 0
	*(*float64)(unsafe.Add(a, _consts[125])) = base.F64_convert_i32_u(G)
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[2]))))
	ad = aS * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	if uint32(cm) <= uint32(I) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3]))) = I + aT
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(I)>>4)))) = uint8(co)
	J = I
F:
	cq = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aU + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	aV = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[126])) = 72
	*(*float64)(unsafe.Add(a, _consts[127])) = base.F64_convert_i32_u(J)
	Fn1198(m, b+416)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn1019(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[107]))
	cw = *(*int32)(unsafe.Add(a, _consts[108]))
	if cv < cw {
		goto G
	}
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	cx = 0
	bp = *(*float64)(unsafe.Add(a, _consts[125]))
	aW = base.I32_trunc_sat_f64_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aW)
	bq = *(*float64)(unsafe.Add(a, _consts[121]))
	aX = base.I32_trunc_sat_f64_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aX)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = e + aW
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aY == cx {
		goto H
	}
	p = e + aX
	aZ = aY
	S = float64(0)
	g = 0
I:
	if base.F64_ne(S, base.F64_convert_i32_u(g)) != 0 {
		goto J
	}
	T = float64(0)
	Y = 0
	if uint32(aZ) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cy) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+cz+g<<3)))
	if i == 0 {
		q = T
		j = Y
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	q = base.F64_reinterpret_i64(i)
	j = 1
b:
	L = g | 1
	if g == 2147483646 {
		goto L
	}
	U = float64(0)
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cB) <= uint32(L) {
		c = U
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cC) <= uint32(L) {
		c = U
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+cD+L<<3)))
	if s == 0 {
		c = U
		goto c
	}
	if 18444492273895866367 < uint64(s) {
		goto M
	}
	c = base.F64_reinterpret_i64(s)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ae = base.I32_trunc_sat_f64_s(c)
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[2]))))
	af = a4 * 12
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	cF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(cF) <= uint32(N) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = N + a5
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	cH = 72
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(N)>>4)))) = uint8(cH)
	v = N
P:
	cJ = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a6 + v
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	a7 = v + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, a6+a7, int32(0), int32(32))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a8 == 0 {
		goto Q
	}
	h = 0
	V = float64(0)
	P = e
	a9 = a8
R:
	if h == 2147483647 {
		goto l
	}
	if base.F64_ne(V, base.F64_convert_i32_u(h)) != 0 {
		goto l
	}
	W = float64(0)
	Z = 0
	if uint32(a9) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cK) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(P+cL)))
	if k == 0 {
		r = W
		l = Z
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	r = base.F64_reinterpret_i64(k)
	l = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	cN = Fn2594(m, b+112, b+96)
	a = m.M
	if cN == 0 {
		goto T
	}
	ag = h + 1
	if h == 2147483646 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cO) <= uint32(ag) {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cP) <= uint32(ag) {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(P+cQ+8)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
W:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn2586(m, b+416, v, b+48)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
T:
	bc = h + 3
	ai = base.F64_convert_i32_u(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(ai, base.F64_convert_i32_u(bd)) != 0 {
		h = bc
		V = ai
		P = P + 24
		a9 = bd
		goto R
	}
Q:
	Q = e + v
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch cT {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	cY = 0
	bx = *(*float64)(unsafe.Add(a, _consts[128]))
	by = *(*float64)(unsafe.Add(a, _consts[127]))
	bk = base.I32_trunc_sat_f64_u(by)
	cZ = *(*int32)(unsafe.Add(a, uint32(e+bk)))
	*(*int32)(unsafe.Add(a, uint32(e+ae*24+base.I32_trunc_sat_f64_u(bx))+4)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(v)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	bV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	Fn2586(m, b+416, bk, b+16)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
Z:
	bl = g + 2
	aj = base.F64_convert_i32_u(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(aj, base.F64_convert_i32_u(bm)) != 0 {
		aZ = bm
		S = aj
		g = bl
		goto I
	}
H:
	m.G0 = b + 432
	return cs
q:
	ah = float64(1)
	goto r
s:
	ay = 67
	goto t
u:
	ak = 67
	goto v
j:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aa
	}
	aD = 2147483647
ab:
	if base.F64_ne(f, f) != 0 {
		goto ac
	}
	aE = aD
ad:
	aF = aE
	goto x
aa:
	aD = -2147483648
	goto ab
ac:
	aE = 0
	goto ad
y:
	b6 = Fn2503(m, aH, 72)
	a = m.M
	A = b6
	goto z
A:
	cd = Fn2503(m, aL, 72)
	a = m.M
	D = cd
	goto B
C:
	cj = Fn2503(m, aP, 72)
	a = m.M
	G = cj
	goto D
E:
	cp = Fn2503(m, aT, 72)
	a = m.M
	J = cp
	goto F
a:
	return 0
G:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = 4673874396094398464
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1174(m, b, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	br = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = br
	j = bE
	goto b
J:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	bD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn1121(m, b+416, b+208, b+192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto m
K:
	if i&4398046511104 != 0 {
		a0 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	q = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	j = int64(uint64(i)>>43) & 255
	goto b
n:
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = bs
	goto c
L:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	bH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	Fn1121(m, b+416, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto n
M:
	if s&4398046511104 != 0 {
		a1 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	c = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto c
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ae
	}
	a2 = 2147483647
af:
	if base.F64_ne(c, c) != 0 {
		goto ag
	}
	a3 = a2
ah:
	ae = a3
	goto N
ae:
	a2 = -2147483648
	goto af
ag:
	a3 = 0
	goto ah
O:
	cI = Fn2503(m, a5, 72)
	a = m.M
	v = cI
	goto P
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+416))
	r = bt
	l = bL
	goto d
l:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	bK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	Fn1121(m, b+416, b+144, b+128)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto o
S:
	if k&4398046511104 != 0 {
		ba = b + 416
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	l = int64(uint64(k)>>43) & 255
	goto d
f:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	goto g
U:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ag)
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	bO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	Fn1121(m, b+352, b+80, b+64)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto W
V:
	if n&4398046511104 != 0 {
		bb = b + 416
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
Y:
	be = e + ae*24
	bf = 0
	bu = *(*float64)(unsafe.Add(a, _consts[128]))
	*(*uint8)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bu))+1)) = uint8(bf)
	X = float64(0)
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cV == bf {
		d = X
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cW == 0 {
		d = X
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+cX)))
	if t == 0 {
		d = X
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto ai
	}
	d = base.F64_reinterpret_i64(t)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bj = base.I32_trunc_sat_f64_s(d)
aj:
	bw = *(*float64)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bw))+4)) = bj + 1
	goto Z
X:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = 4673883192187420672
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1174(m, b, b+32)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if t&4398046511104 != 0 {
		bg = b + 416
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bv = *(*float64)(unsafe.Add(a, uint32(b)+416))
		d = bv
		goto e
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ak
	}
	bh = 2147483647
al:
	if base.F64_ne(d, d) != 0 {
		goto am
	}
	bi = bh
an:
	bj = bi
	goto aj
ak:
	bh = -2147483648
	goto al
am:
	bi = 0
	goto an
}
func Fn1240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, am, b, d, A, B, g, c, C, an, i, D, ao, ap, E, aq int32
	var ar, as, h, F, G, at, o, H, au, I, J, av, aw, ax, K, L int32
	var ay, az, N, s, t, j, O, aA, aB, P, aC, Q, aD, R, S, e int32
	var f, T, aE, U, aF, u, p, v, aG, aH, aI, aJ, aK, aL, V, W int32
	var w, X, Y, aM, x, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var q, aV, aW, y, Z, aa, aX, aY, aZ, k, a0, a1, a2, a3, ab, ac int64
	var a4, a5, a6, a7, a8, a9, ad, ae, ba, bb, bc, bd, be, bf, bg, bh int64
	var af, ag, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, ah, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, z, bU, r, ai, aj, bV, ak, al, bW, l float64
	_, _, _, _, _ = ax, az, aA, aR, aT
	n = 0
	am = m.G0
	b = am - 576
	m.G0 = b
	d = l1 + 8
	A = -1
	B = n
	g = n
	c = n
	C = n
q:
	if A == 1 {
		e = B
		f = g
		T = C
		goto g
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	an = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if an != 0 {
		goto r
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aW
r:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&-129 == 67 {
		goto h
	}
	if i < 6 {
		goto h
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = 0
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bT) == D) == D {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	Fn2501(m, 42, 37480)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 576
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = aU + -1
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = aS + -1
	goto b
a:
	aL = int32(m.ExcTag)
	bS = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	if T != 0 {
		goto t
	}
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE != 1 {
		goto w
	}
	U = base.I32_wrap_i64(ah)
	if U == 72 {
		goto x
	}
	if U != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	Fn2501(m, 42, 42896)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
s:
	if i != 33 {
		goto z
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(y) != 7 {
		r = z
		k = y
		goto j
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		r = z
		k = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	aa = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	Fn1127(m, b+512, b+264, b+248)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	r = bU
	k = aZ
j:
	E = base.I32_wrap_i64(k)
	if E != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	Fn1132(m, l0, b+216, b+200, b+184, b+168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = l2 + 8
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ae != 1 {
		goto B
	}
	o = base.B2i32(ad != 1) | base.F64_ne(ai, aj)
e:
	H = 1
	if base.B2i32(uint32(i+-80) < 12)&base.B2i32(as == H)&o != H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	Fn1091(m, b+448, b+392, b+376)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bV, float64(0)) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = r
	if E&-129 == 67 {
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	Fn982(m, b+464, b+232)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto k
B:
	F = base.I32_wrap_i64(ad)
	G = base.I32_wrap_i64(ae)
	if G&-129 != 67 {
		goto C
	}
	if F&-129 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
		ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
		bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
		at = Fn2594(m, b+424, b+408)
		a = m.M
		o = base.B2i32(at == 0)
		goto e
	}
C:
	if G != F {
		o = 1
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ai) != base.I32_trunc_sat_f64_u(aj))
	goto e
l:
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ag != 1 {
		goto D
	}
	if af != 1 {
		goto c
	}
	if base.F64_eq(ak, al) != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	Fn1244(m, l0, b+328, b+312, b+296, b+280)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
f:
	ax = 0
	K = *(*int32)(unsafe.Add(a, _consts[129]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[129])) = L
	ay = *(*int32)(unsafe.Add(a, _consts[130]))
	if K < ay {
		Q = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	az = 0
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	if N <= s {
		O = s
		goto E
	}
	t = s
F:
	if t != 0 {
		goto G
	}
	j = 8
H:
	if j < N {
		t = j
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = j
	O = j
E:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[131]))
	P = Fn906(m, aB, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[131])) = P
	if P != 0 {
		goto I
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	I = base.I32_wrap_i64(af)
	J = base.I32_wrap_i64(ag)
	if J&-129 != 67 {
		goto J
	}
	if I&-129 == 67 {
		goto K
	}
J:
	if J != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ak) != base.I32_trunc_sat_f64_u(al) {
		goto c
	}
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	av = Fn2594(m, b+360, b+344)
	a = m.M
	if av != 0 {
		goto f
	}
	goto c
m:
	aD = *(*int32)(unsafe.Add(a, _consts[131]))
	R = aD + Q*164 + -164
	S = b + 444
	if S == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	e = d
	f = h
	T = 0
	goto g
I:
	aC = *(*int32)(unsafe.Add(a, _consts[129]))
	Q = aC
	goto m
G:
	j = t << 1
	goto H
L:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if ah != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	Fn2501(m, 42, 42896)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	Fn1126(m, b+496, b+40, b+24, b+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
x:
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto n
	}
	p = base.I32_trunc_sat_f64_u(l)
	v = c
N:
	if 2147483646 < uint32(p) {
		goto o
	}
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	Fn2578(m, base.I32_trunc_sat_f64_u(bW), p, b+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
O:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bF
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	if base.F64_gt(l, float64(0)) != 0 {
		goto P
	}
	u = 0
Q:
	p = u
	v = u
	goto N
P:
	u = -1
	goto Q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	Fn1126(m, b+480, b+104, b+88, b+72)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto O
M:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	Fn1126(m, b+496, b+152, b+136, b+120)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
u:
	V = int32(bS)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 444
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 0 {
		goto p
	}
	if X == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM == X {
		goto R
	}
	x = 0
S:
	if x != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+572))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+568))
		aP = *(*int32)(unsafe.Add(a, uint32(b)+564))
		A = x
		B = aN
		g = aO
		c = aP
		C = W
		goto q
	}
	Fn20(m, w, W)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	x = Y
	goto S
}
func Fn1342(m *base.Module) int32 {
	b := m.M
	var S, a, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE int32
	var c, d, e, f, g, aF, aG, aH, aI, h, i, aJ, aK, aL, aM, j int64
	var k, aN, aO, aP, aQ, l, n, aR, aS, aT, aU, o, p, aV, aW, aX int64
	var aY, q, r, aZ, a0, a1, a2, s, t, a3, a4, a5, a6, u, v, a7 int64
	var a8, a9, ba, w, x, bb, bc, bd, be, y, z, bf, bg, bh, bi, A int64
	var B, bj, bk, bl, bm, C, D, bn, bo, bp, bq, E, F, br, bs, bt int64
	var bu, G, H, bv, bw, bx, by, I, J, bz, bA, bB, bC, K, L, bD int64
	var bE, bF, bG, N, O, P, Q, bH, bI, R, bJ, bK, bL, bM, bN int64
	S = m.G0
	a = S - 1248
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	T = *(*int32)(unsafe.Add(b, _consts[132]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[132])) = 1
	d = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	Fn1129(m, a+1232, a+864)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f
	g = 4676387879675494400
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aG
	V = 0
	aH = *(*int64)(unsafe.Add(b, _consts[133]))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aH
	aI = *(*int64)(unsafe.Add(b, _consts[134]))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aI
	Fn1516(m, a+1184, a+848, a+832, a+816, V)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 4676391178210377728
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = i
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aK
	X = 0
	aL = *(*int64)(unsafe.Add(b, _consts[135]))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aL
	aM = *(*int64)(unsafe.Add(b, _consts[136]))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	Fn1516(m, a+1184, a+800, a+784, a+768, X)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 4676393377233633280
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	Z = 0
	aP = *(*int64)(unsafe.Add(b, _consts[137]))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[138]))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	Fn1516(m, a+1184, a+752, a+736, a+720, Z)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 4676396675768516608
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aS
	ab = 0
	aT = *(*int64)(unsafe.Add(b, _consts[139]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aT
	aU = *(*int64)(unsafe.Add(b, _consts[140]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	Fn1516(m, a+1184, a+704, a+688, a+672, ab)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = 4676228450489466880
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = p
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	ad = 0
	aX = *(*int64)(unsafe.Add(b, _consts[141]))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[142]))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	Fn1516(m, a+1184, a+656, a+640, a+624, ad)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 4676402173326655488
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	af = 0
	a1 = *(*int64)(unsafe.Add(b, _consts[143]))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, _consts[144]))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn1516(m, a+1184, a+608, a+592, a+576, af)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 4676242744140627968
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a4
	ah = 0
	a5 = *(*int64)(unsafe.Add(b, _consts[145]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, _consts[146]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	Fn1516(m, a+1184, a+560, a+544, a+528, ah)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 4676407670884794368
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	aj = 0
	a9 = *(*int64)(unsafe.Add(b, _consts[147]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a9
	ba = *(*int64)(unsafe.Add(b, _consts[148]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ba
	Fn1516(m, a+1184, a+512, a+496, a+480, aj)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 4676409869908049920
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bc
	al = 0
	bd = *(*int64)(unsafe.Add(b, _consts[149]))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[150]))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = be
	Fn1516(m, a+1184, a+464, a+448, a+432, al)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 4676244943163883520
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bg
	an = 0
	bh = *(*int64)(unsafe.Add(b, _consts[151]))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bh
	bi = *(*int64)(unsafe.Add(b, _consts[152]))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bi
	Fn1516(m, a+1184, a+416, a+400, a+384, an)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 4676412068931305472
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = B
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bk
	ap = 0
	bl = *(*int64)(unsafe.Add(b, _consts[153]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bl
	bm = *(*int64)(unsafe.Add(b, _consts[154]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bm
	Fn1516(m, a+1184, a+368, a+352, a+336, ap)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 4676414267954561024
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bo
	ar = 0
	bp = *(*int64)(unsafe.Add(b, _consts[155]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bp
	bq = *(*int64)(unsafe.Add(b, _consts[156]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bq
	Fn1516(m, a+1184, a+320, a+304, a+288, ar)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 4676416466977816576
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	br = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bs
	at = 0
	bt = *(*int64)(unsafe.Add(b, _consts[157]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bt
	bu = *(*int64)(unsafe.Add(b, _consts[158]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bu
	Fn1516(m, a+1184, a+272, a+256, a+240, at)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 4676421964535955456
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bw
	av = 0
	bx = *(*int64)(unsafe.Add(b, _consts[159]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, _consts[160]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	Fn1516(m, a+1184, a+224, a+208, a+192, av)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 4676427462094094336
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	ax = 0
	bB = *(*int64)(unsafe.Add(b, _consts[161]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bB
	bC = *(*int64)(unsafe.Add(b, _consts[162]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bC
	Fn1516(m, a+1184, a+176, a+160, a+144, ax)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = 4676432959652233216
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	az = 0
	bF = *(*int64)(unsafe.Add(b, _consts[163]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bF
	bG = *(*int64)(unsafe.Add(b, _consts[164]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bG
	Fn1516(m, a+1184, a+128, a+112, a+96, az)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4676435158675488768
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	P = 4678920054954262528
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	Fn1516(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4644477853214179328
	aC = Fn1343(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aC)
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn1516(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = a + 1248
	return 57680
a:
	return 0
}
func Fn1368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, am, g, z, A, d, h, an, ao, B, C, ap, aq, D, ar, as float64
	var at, au, av, E, F, G, aw float64
	var i, ax, ay, az, aA, j, aB, aC, u, H, I, aD, aE, J, aF, aG int64
	var K, L, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, N int64
	var O, P, aU, aV, Q, R, aW, aX, S, aY, aZ, a0, a1, a2, a3, a4 int64
	var T, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, U, bg, bh, V int64
	var W, bi, bj, bk, bl, bm, bn int64
	var bo, b, k, bp, bq, X, l, br, bs, bt, bu, bv, v, Y, bw, f int32
	var bx, Z, w, aa, by, bz, ab, bA, c, ac, e, ad, bB, n, ae, bC int32
	var o, af, bD, p, ag, bE, q, ah, bF, r, ai, bG, s, aj, bH, x int32
	var bI, bJ, bK, bL, bM, bN, bO, ak, bP, bQ, bR, bS, y, al, bT int32
	t = float64(0)
	i = 0
	bo = m.G0
	b = bo - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k&-129 == 67 {
		d = t
		goto c
	}
	if k < 6 {
		d = t
		goto c
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(am) == 0) != 0 {
		d = t
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	Fn1164(m, b+512, b+352, b+336)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	j = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(j) != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	if 1 < uint64(j+-1) {
		goto q
	}
	z = float64(0)
	d = base.F64_convert_i32_s(base.F64_gt(g, z) | base.F64_lt(g, z))
c:
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if u == 0 {
		goto r
	}
	f = base.F64_ne(d, float64(0))
d:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx != 9 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	w = Z + base.I32_trunc_sat_f64_u(aq)
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa != 0 {
		goto t
	}
	D = float64(0)
	N = 195
u:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = D
	by = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if by != 0 {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ar) != 0 {
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	ab = Fn2481(m, bz, 195)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = Z + ab
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	e = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if e&64 == ac {
		n = 0
		goto v
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	bB = 100
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bB)
	n = ad
v:
	if e&1 != 0 {
		goto w
	}
	o = n
x:
	if e&2 != 0 {
		goto y
	}
	p = o
z:
	if e&4 != 0 {
		goto A
	}
	q = p
B:
	if e&8 != 0 {
		goto C
	}
	r = q
D:
	if e&16 != 0 {
		goto E
	}
	s = r
F:
	if e&128 != 0 {
		goto G
	}
	x = s
H:
	if e&32 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	bI = 121
	*(*uint8)(unsafe.Add(a, uint32(c+x)+4)) = uint8(bI)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ab)
e:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if S != 0 {
		goto i
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(at) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
j:
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if T != 0 {
		goto k
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
l:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	Fn1163(m, b+512, b+176, b+160)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ak = base.I32_trunc_sat_f64_u(av)
	if u != 0 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto g
	}
m:
	E = base.F64_convert_i32_u(ak)
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(U+-1) {
		goto K
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
L:
	m.G0 = b + 528
	return
a:
	return
p:
	if k == 9 {
		goto M
	}
	A = float64(0)
N:
	d = A
	goto c
q:
	if base.B2i32(j == 0) != 0 {
		d = base.F64_convert_i32_s(int32(0))
		goto c
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	bq = Fn2487(m, b+320)
	a = m.M
	d = base.F64_convert_i32_s(bq)
	goto c
M:
	A = float64(1)
	goto N
r:
	X = base.F64_ne(d, float64(0))
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = X
		goto d
	}
	if base.F64_eq(d, float64(0)) != 0 {
		f = X
		goto d
	}
	l = 1
	br = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if br != 0 {
		f = l
		goto d
	}
	an = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		f = l
		goto d
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	I = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	Fn1164(m, b+416, b+304, b+288)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bt != 6 {
		f = l
		goto d
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(ao) != 57656 {
		f = l
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(J+-1) {
		goto O
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto n
	}
f:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto L
n:
	K = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn1139(m, b+512, b+48, b+32, 132808088)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if v&-129 == 67 {
		goto f
	}
	if v < 6 {
		goto f
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Y = 0
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != Y) == Y {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn1148(m, b+480, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto f
O:
	if J == 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	bu = Fn2487(m, b+64)
	a = m.M
	if bu == 0 {
		goto f
	}
	goto n
s:
	if f == 0 {
		goto e
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	P = 4674738612233830400
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	Fn1164(m, b+448, b+272, b+256)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bK != 0 {
		goto e
	}
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto e
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	R = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn1164(m, b+432, b+240, b+224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto e
t:
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(w)+22)))
	D = base.F64_convert_i32_s(aa)
	N = aT
	goto u
w:
	ae = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	bC = 103
	*(*uint8)(unsafe.Add(a, uint32(c+n)+4)) = uint8(bC)
	o = ae
	goto x
y:
	af = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	bD = 105
	*(*uint8)(unsafe.Add(a, uint32(c+o)+4)) = uint8(bD)
	p = af
	goto z
A:
	ag = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	bE = 109
	*(*uint8)(unsafe.Add(a, uint32(c+p)+4)) = uint8(bE)
	q = ag
	goto B
C:
	ah = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	bF = 115
	*(*uint8)(unsafe.Add(a, uint32(c+q)+4)) = uint8(bF)
	r = ah
	goto D
E:
	ai = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	bG = 117
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(bG)
	s = ai
	goto F
G:
	aj = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	bH = 118
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(bH)
	x = aj
	goto H
i:
	if S&4294967167 == 67 {
		goto j
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aY&4294967167 != 67 {
		goto P
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
Q:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	goto j
P:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	Fn982(m, b+512, b+208)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto Q
k:
	if T&4294967167 == 67 {
		goto l
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if a5&4294967167 != 67 {
		goto R
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
S:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	goto l
R:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	Fn982(m, b+512, b+192)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto S
g:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP+ak)+23)) = uint8(bQ)
	goto m
J:
	if u != 6 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(h) == 57656 {
		goto m
	}
	goto g
h:
	if base.I32_trunc_sat_f64_u(h) == 57656 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 9
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = E
	V = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn1139(m, b+512, b+128, b+112, 132808088)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if y&-129 == 67 {
		goto b
	}
	if y < 6 {
		goto b
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	al = 0
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aw) != al) == al {
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn1148(m, b+480, b+96, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
K:
	if U == 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bR = Fn2487(m, b+144)
	a = m.M
	if bR == 0 {
		goto b
	}
	goto h
	goto h
}
func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, ak, al, am, an, F, ao, ap, aq, ar, as, G, at, au, av, H int64
	var aw, ax, ay, az, aA, aB, aC, I, aD, aE, aF, aG, aH, aI, aJ, J int64
	var aK, aL, K, aM, aN, aO, aP, aQ, aR, L, aS, aT, aU, aV, aW, N int64
	var aX, aY, aZ, a0, a1, O, a2, a3, a4, P, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, Q, be, bf, bg, f, R, S, bh, bi, bj, bk int64
	var bl, b, bm, g, e, A, bn, h, bo, i, T, bp, bq, br, bs, j int32
	var bt, k, U, bu, bv, l, d, n, V, bw, W, bx, X, Y, B, o int32
	var by, bz, bA, bB, p, bC, bD, q, Z, aa, ab, r, ac, bE, bF, bG int32
	var C, bH, s, bI, t, ad, bJ, bK, bL, bM, u, bN, v, ae, bO, bP int32
	var bQ, w, bR, x, af, bS, bT, bU, bV, y, bW, z, ag, bX, bY, bZ int32
	var b0, b1, D, ah, ai, b2, E, aj, b3, b4, b5, b6, b7 float64
	c = 0
	bl = m.G0
	b = bl - 848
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
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = al
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm != 0 {
		goto f
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	b1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(A)
	switch A + -67 {
	case 0:
		goto j
	case 1, 2, 3, 4:
		goto k
	case 5:
		goto l
	default:
	}
	if A == 195 {
		goto m
	}
k:
	Fn2501(m, 42, 33384)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 848
	return
e:
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b6
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b7
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto g
m:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	y = Fn2481(m, bV, 72)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	z = g + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = ag
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn2575(m, y, ag, b+192)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(y)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	be = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	Fn1166(m, b+768, b+176, b+160)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto e
f:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	D = *(*float64)(unsafe.Add(a, uint32(d)+56))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = D
	ah = base.F64_convert_i32_u(l1)
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H != 1 {
		goto n
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(ai, D) != 0 {
		goto b
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ah
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	b2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b2
o:
	W = b + 784
	bx = 4
	X = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[2]))))
	B = X * 12
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(by) <= uint32(o) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = o + Y
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = 7
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(o)>>4)))) = uint8(bA)
	p = o
q:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(p)
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	q = bD + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bx)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	Z = p + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto r
	}
	ab = aa
s:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	E = *(*float64)(unsafe.Add(a, uint32(d)+56))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = E
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if I != 1 {
		goto t
	}
	if r != 1 {
		goto c
	}
	if base.F64_ne(aj, E) != 0 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ah
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	b3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = b3
u:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	aK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	K = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	Fn1139(m, b+752, b+464, b+448, 132808088)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	Fn1148(m, b+832, b+432, b+416)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = b4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(C)
	switch C + -67 {
	case 0:
		goto v
	case 1, 2, 3, 4:
		goto w
	case 5:
		goto x
	default:
	}
	if C == 195 {
		goto y
	}
w:
	Fn2501(m, 42, 33384)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	j = Fn2481(m, bs, 72)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	k = g + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	U = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	Fn2575(m, j, U, b+96)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(j)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	at = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	Fn1103(m, b+768, b+80, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
l:
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	h = Fn2481(m, bn, 72)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn2575(m, h, T, b+144)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(h)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	ao = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn1120(m, b+768, b+128, b+112)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		goto e
	}
a:
	return
b:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	goto o
n:
	V = base.I32_wrap_i64(H)
	if V&-129 != 67 {
		goto z
	}
	if n&127 == 67 {
		goto A
	}
z:
	if V != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ai) == base.I32_trunc_sat_f64_u(D) {
		goto h
	}
	goto b
A:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	bw = Fn2594(m, b+528, b+512)
	a = m.M
	if bw == 0 {
		goto b
	}
	goto h
p:
	bB = Fn2503(m, Y, 7)
	a = m.M
	p = bB
	goto q
r:
	ab = Z
	goto s
c:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
	goto u
t:
	ac = base.I32_wrap_i64(I)
	if ac&-129 != 67 {
		goto B
	}
	if r&127 == 67 {
		goto C
	}
B:
	if ac != r {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(E) {
		goto i
	}
	goto c
C:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	bE = Fn2594(m, b+496, b+480)
	a = m.M
	if bE == 0 {
		goto c
	}
	goto i
d:
	b5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b5
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	Fn2446(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto g
y:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	w = Fn2481(m, bQ, 72)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	x = l + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	Fn2575(m, w, af, b+400)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(w)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	Fn1166(m, b+720, b+384, b+368)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto d
v:
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	u = Fn2481(m, bM, 72)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	v = l + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	aV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	Fn2575(m, u, ae, b+304)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(u)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn1103(m, b+720, b+288, b+272)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
x:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	s = Fn2481(m, bH, 72)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	t = l + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	Fn2575(m, s, ad, b+352)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(s)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	Fn1120(m, b+720, b+336, b+320)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, f, L, av, aw, ax, B, w, N, O, ay, az, aA, aB, C int64
	var i, P, Q, aC, aD, R, S, aE, aF, aG, g, aH, aI, aJ, aK, y int64
	var r, T, U, V, W, aL, D, j, X, aM, aN, aO, aP, k, l, Y int64
	var aQ, aR, aS, Z, aT, aU, aV, aW, aX, aY, aa, ab, ac, aZ, a0, ad int64
	var a1, a2, a3, a4, ae, a5 int64
	var a6, b, d, x, e, a7, a8, a9, af, ag, n, ba, bb, bc, bd, ah int32
	var be, ai, E, bf, bg, bh, aj, bi, bj, bk, bl, bm, bn, bo, ak, al int32
	var am, o, bp, bq, br, an, s, bs, bt, bu, ao, bv, ap, aq, t, bw int32
	var bx, by, ar, bz, bA, bB, F, bC, bD, bE, bF int32
	var bG, bH, u, bI, z, G, as, H, bJ, h, at, I, bK, c, A, J float64
	var bL, v, K, au, bM float64
	p = 0
	a6 = m.G0
	b = a6 - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = base.I32_trunc_sat_f64_u(bG)
	e = d + x
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(a7) < 4 {
		u = float64(0)
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(a8) < 4 {
		u = float64(0)
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+a9)+24))
	if q == 0 {
		u = float64(0)
		goto b
	}
	if 18444492273895866367 < uint64(q) {
		goto u
	}
	u = base.F64_reinterpret_i64(q)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 72
	ag = base.I32_trunc_sat_f64_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ag)
	n = d + ag
v:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ba) < 6 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bb) < 6 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+bc)+40))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto w
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	Fn1088(m, b+576, b+320)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
k:
	P = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	Fn1121(m, b+576, b+256, b+240)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
l:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = aG
	h = bJ
c:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	if 1 < uint64(g+-1) {
		goto x
	}
	at = float64(0)
	if base.F64_gt(h, at)|base.F64_lt(h, at) != 1 {
		goto g
	}
y:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	Fn2578(m, x, 5, b+208)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
z:
	I = float64(0)
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bm) < 5 {
		c = I
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bn) < 5 {
		c = I
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+bo)+32))
	if r == 0 {
		c = I
		goto d
	}
	if 18444492273895866367 < uint64(r) {
		goto A
	}
	c = base.F64_reinterpret_i64(r)
d:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	o = base.I32_trunc_sat_f64_s(c)
B:
	A = base.F64_convert_i32_s(o)
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_ge(A, base.F64_convert_i32_u(bp)) == 0 {
		goto C
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn2578(m, x, 0, b+192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
D:
	m.G0 = b + 592
	return
u:
	if q&4398046511104 != 0 {
		af = b + 576
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		bH = *(*float64)(unsafe.Add(a, uint32(b)+576))
		u = bH
		goto b
	}
	u = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto b
E:
	Fn2501(m, 42, 41048)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	R = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	Fn1086(m, b+576, b+288, b+272)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto l
o:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	Fn1088(m, b+576, b+304)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	ai = base.I32_wrap_i64(O)
	switch ai + -67 {
	case 0:
		goto n
	case 1, 2, 3, 4:
		goto k
	case 5:
		goto F
	default:
	}
	if ai == 195 {
		goto n
	}
	goto k
p:
	if base.I32_trunc_sat_f64_u(G) == 0 {
		goto z
	}
	as = G
	O = N
	goto o
q:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	if base.I32_wrap_i64(w) != 0 {
		as = z
		O = w
		goto o
	}
	G = z
	N = w
	goto p
G:
	z = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	w = int64(uint64(f)>>43) & 255
	goto q
f:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	G = float64(0)
	N = B
	goto p
w:
	if f&4398046511104 == 0 {
		goto G
	}
	ah = b + 576
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+576))
	z = bI
	w = ax
	goto q
a:
	return
F:
	H = float64(0)
	C = 0
	E = d + base.I32_trunc_sat_f64_u(as)
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bf) < 3 {
		g = C
		h = H
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bg) < 3 {
		g = C
		h = H
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bh)+16))
	if i == 0 {
		g = C
		h = H
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		g = 1
		h = base.F64_reinterpret_i64(i)
		goto c
	}
	if i&4398046511104 != 0 {
		aj = b + 576
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	g = int64(uint64(i)>>43) & 255
	h = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto D
x:
	if g == 0 {
		goto g
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	bk = Fn2487(m, b+224)
	a = m.M
	if bk != 0 {
		goto y
	}
	goto g
A:
	if r&4398046511104 != 0 {
		ak = b + 576
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		bK = *(*float64)(unsafe.Add(a, uint32(b)+576))
		c = bK
		goto d
	}
	c = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto d
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto H
	}
	al = 2147483647
I:
	if base.F64_ne(c, c) != 0 {
		goto J
	}
	am = al
K:
	o = am
	goto B
H:
	al = -2147483648
	goto I
J:
	am = 0
	goto K
C:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(o + 2)
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn2578(m, x, 4, b+176)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if -1 < o {
		s = o
		goto L
	}
	if base.F64_gt(A, float64(0)) != 0 {
		goto M
	}
	an = 0
N:
	s = an
L:
	if 2147483646 < uint32(s) {
		goto r
	}
	if base.F64_ne(A, base.F64_convert_i32_u(s)) != 0 {
		goto r
	}
	J = float64(0)
	D = 0
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bs) <= uint32(s) {
		v = J
		k = D
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bt) <= uint32(s) {
		v = J
		k = D
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bu+s<<3)))
	if j == 0 {
		v = J
		k = D
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto O
	}
	v = base.F64_reinterpret_i64(j)
	k = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	if base.I32_wrap_i64(k) != 6 {
		goto P
	}
	ap = o + 1
	K = base.F64_convert_i32_s(ap)
	if -2 < o {
		t = ap
		goto Q
	}
	if base.F64_gt(K, float64(0)) != 0 {
		goto R
	}
	aq = 0
S:
	t = aq
Q:
	if 2147483646 < uint32(t) {
		goto s
	}
	if base.F64_ne(K, base.F64_convert_i32_u(t)) != 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bw) <= uint32(t) {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bx) <= uint32(t) {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+by+t<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
i:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
U:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn1693(m, b+576, b+96, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = au
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	F = base.I32_wrap_i64(aa)
	if F&-129 == 67 {
		goto j
	}
	if F < 6 {
		goto j
	}
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(au) == 0) != 0 {
		goto j
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	ad = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn1139(m, b+576, b+64, b+48, 1083501751)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	Fn1465(m, b+544, b+32, b+16, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bM))
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn2578(m, x, 5, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto v
M:
	an = -1
	goto N
t:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+576))
	v = bL
	k = aP
	goto e
r:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = A
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	Fn1121(m, b+576, b+160, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto t
O:
	if j&4398046511104 != 0 {
		ao = b + 576
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto t
	}
	v = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	k = int64(uint64(j)>>43) & 255
	goto e
h:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	goto i
P:
	Fn2501(m, 42, 45384)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aq = -1
	goto S
s:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = K
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Fn1121(m, b+448, b+128, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto U
T:
	if l&4398046511104 != 0 {
		ar = b + 576
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
j:
	goto E
}
func Fn2626(m *base.Module) int32 {
	return 17068976
}
func Fn2641(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bx, c, aq, d, A, B, C, D, ar, as, at, E, F, G, H, au int32
	var I, av, b int32
	var e int64
	var f, aw, ax, ay, J, K, az, aA, aB, aC, aD, aE, aF, aG, aH, g float64
	var aI, aJ, aK, L, h, aL, aM, aN, N, aO, aP, aQ, aR, aS, aT, O float64
	var aU, aV, aW, aX, aY, aZ, P, a0, a1, a2, a3, a4, a5, by, a6, bz float64
	var bA, i, a7, a8, a9, Q, R, j, k, w, S, ba, s, bb, T, bc float64
	var U, bd, be, V, W, X, l, n, x, Y, bf, t, bg, Z, bh, aa float64
	var bi, bj, ab, ac, ad, o, p, y, ae, bk, u, bl, af, bm, ag, bn float64
	var bo, ah, ai, aj, bp, bq, br, q, r, z, ak, bs, v, bt, al, bu float64
	var am, bv, bw, an, ao, ap float64
	bx = m.G0
	c = bx - 48
	m.G0 = c
	e = base.I64_reinterpret_f64(l0)
	aq = base.I32_wrap_i64(int64(uint64(e) >> 32))
	d = aq & 2147483647
	if 1074752122 < uint32(d) {
		if uint32(d) < 1075594812 {
			if uint32(d) < 1075183037 {
				if d == 1074977148 {
					i = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					E = base.I32_trunc_sat_f64_s(i)
					a7 = base.F64_add(l0, base.F64_mul(i, float64(-1.5707963267341256)))
					a8 = base.F64_mul(i, float64(6.077100506506192e-11))
					a9 = base.F64_sub(a7, a8)
					if base.F64_lt(a9, float64(-0.7853981633974483)) != 0 {
						R = base.F64_add(i, float64(-1))
						F = E + -1
						j = R
						k = base.F64_add(l0, base.F64_mul(R, float64(-1.5707963267341256)))
						w = base.F64_mul(R, float64(6.077100506506192e-11))
					} else {
						if base.F64_gt(a9, float64(0.7853981633974483)) == 0 {
							F = E
							j = i
							k = a7
							w = a8
						} else {
							Q = base.F64_add(i, float64(1))
							F = E + 1
							j = Q
							k = base.F64_add(l0, base.F64_mul(Q, float64(-1.5707963267341256)))
							w = base.F64_mul(Q, float64(6.077100506506192e-11))
						}
					}
					S = base.F64_sub(k, w)
					*(*float64)(unsafe.Add(a, uint32(l1))) = S
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(S)&9218868437227405312) {
						V = S
						W = k
						X = w
					} else {
						ba = base.F64_mul(j, float64(6.077100506303966e-11))
						s = base.F64_sub(k, ba)
						bb = base.F64_sub(base.F64_mul(j, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(k, s), ba))
						T = base.F64_sub(s, bb)
						*(*float64)(unsafe.Add(a, uint32(l1))) = T
						if uint64(base.I64_reinterpret_f64(T)&9151314442816847872) <= 4395513236313604095 {
							bc = base.F64_mul(j, float64(2.0222662487111665e-21))
							U = base.F64_sub(s, bc)
							bd = base.F64_sub(base.F64_mul(j, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(s, U), bc))
							be = base.F64_sub(U, bd)
							*(*float64)(unsafe.Add(a, uint32(l1))) = be
							V = be
							W = U
							X = bd
						} else {
							V = T
							W = s
							X = bb
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(W, V), X)
					b = F
				} else {
					if e < 0 {
						aR = base.F64_add(l0, float64(4.712388980202377))
						aS = float64(1.8231301519518578e-10)
						aT = base.F64_add(aR, aS)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aT
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aR, aT), aS)
						b = -3
					} else {
						aO = base.F64_add(l0, float64(-4.712388980202377))
						aP = float64(-1.8231301519518578e-10)
						aQ = base.F64_add(aO, aP)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aQ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aO, aQ), aP)
						b = 3
					}
				}
			} else {
				if d != 1075388923 {
					if e < 0 {
						aX = base.F64_add(l0, float64(6.2831853069365025))
						aY = float64(2.430840202602477e-10)
						aZ = base.F64_add(aX, aY)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aZ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aX, aZ), aY)
						b = -4
					} else {
						aU = base.F64_add(l0, float64(-6.2831853069365025))
						aV = float64(-2.430840202602477e-10)
						aW = base.F64_add(aU, aV)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aW
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aU, aW), aV)
						b = 4
					}
				} else {
					h = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					C = base.I32_trunc_sat_f64_s(h)
					aL = base.F64_add(l0, base.F64_mul(h, float64(-1.5707963267341256)))
					aM = base.F64_mul(h, float64(6.077100506506192e-11))
					aN = base.F64_sub(aL, aM)
					if base.F64_lt(aN, float64(-0.7853981633974483)) == 0 {
						if base.F64_gt(aN, float64(0.7853981633974483)) == 0 {
							G = C
							l = h
							n = aL
							x = aM
						} else {
							O = base.F64_add(h, float64(1))
							G = C + 1
							l = O
							n = base.F64_add(l0, base.F64_mul(O, float64(-1.5707963267341256)))
							x = base.F64_mul(O, float64(6.077100506506192e-11))
						}
					} else {
						N = base.F64_add(h, float64(-1))
						G = C + -1
						l = N
						n = base.F64_add(l0, base.F64_mul(N, float64(-1.5707963267341256)))
						x = base.F64_mul(N, float64(6.077100506506192e-11))
					}
					Y = base.F64_sub(n, x)
					*(*float64)(unsafe.Add(a, uint32(l1))) = Y
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(Y)&9218868437227405312) {
						ab = Y
						ac = n
						ad = x
					} else {
						bf = base.F64_mul(l, float64(6.077100506303966e-11))
						t = base.F64_sub(n, bf)
						bg = base.F64_sub(base.F64_mul(l, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(n, t), bf))
						Z = base.F64_sub(t, bg)
						*(*float64)(unsafe.Add(a, uint32(l1))) = Z
						if uint64(base.I64_reinterpret_f64(Z)&9151314442816847872) <= 4395513236313604095 {
							bh = base.F64_mul(l, float64(2.0222662487111665e-21))
							aa = base.F64_sub(t, bh)
							bi = base.F64_sub(base.F64_mul(l, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(t, aa), bh))
							bj = base.F64_sub(aa, bi)
							*(*float64)(unsafe.Add(a, uint32(l1))) = bj
							ab = bj
							ac = aa
							ad = bi
						} else {
							ab = Z
							ac = t
							ad = bg
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ac, ab), ad)
					b = G
				}
			}
		} else {
			if 1094263291 <= uint32(d) {
				if uint32(d) < 2146435072 {
					a1 = base.F64_reinterpret_i64(e&4503599627370495 | 4710765210229538816)
					a2 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a1))
					*(*float64)(unsafe.Add(a, uint32(c)+8)) = a2
					a3 = float64(1.6777216e+07)
					a4 = base.F64_mul(base.F64_sub(a1, a2), a3)
					a5 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a4))
					*(*float64)(unsafe.Add(a, uint32(c)+16)) = a5
					*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(base.F64_sub(a4, a5), a3)
					D = c + 24
					ar = 4
					for {
						as = ar + -1
						by = *(*float64)(unsafe.Add(a, uint32(D)))
						if base.F64_eq(by, float64(0)) != 0 {
							D = D + -8
							ar = as
							continue
						}
						break
						break
					}
					at = Fn2638(m, c+8, c+32, int32(uint32(d)>>20)+-1046, as, 1)
					a = m.M
					a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
					if -1 < e {
						*(*float64)(unsafe.Add(a, uint32(l1))) = a6
						bA = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = bA
						b = at
					} else {
						*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(a6)
						bz = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(bz)
						b = 0 - at
					}
				} else {
					a0 = base.F64_sub(l0, l0)
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = a0
					*(*float64)(unsafe.Add(a, uint32(l1))) = a0
					b = 0
				}
			} else {
				g = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
				B = base.I32_trunc_sat_f64_s(g)
				aI = base.F64_add(l0, base.F64_mul(g, float64(-1.5707963267341256)))
				aJ = base.F64_mul(g, float64(6.077100506506192e-11))
				aK = base.F64_sub(aI, aJ)
				if base.F64_lt(aK, float64(-0.7853981633974483)) == 0 {
					if base.F64_gt(aK, float64(0.7853981633974483)) == 0 {
						H = B
						o = g
						p = aI
						y = aJ
					} else {
						P = base.F64_add(g, float64(1))
						H = B + 1
						o = P
						p = base.F64_add(l0, base.F64_mul(P, float64(-1.5707963267341256)))
						y = base.F64_mul(P, float64(6.077100506506192e-11))
					}
				} else {
					L = base.F64_add(g, float64(-1))
					H = B + -1
					o = L
					p = base.F64_add(l0, base.F64_mul(L, float64(-1.5707963267341256)))
					y = base.F64_mul(L, float64(6.077100506506192e-11))
				}
				ae = base.F64_sub(p, y)
				*(*float64)(unsafe.Add(a, uint32(l1))) = ae
				au = int32(uint32(d) >> 20)
				if au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ae))>>52))&2047 <= 16 {
					ah = ae
					ai = p
					aj = y
				} else {
					bk = base.F64_mul(o, float64(6.077100506303966e-11))
					u = base.F64_sub(p, bk)
					bl = base.F64_sub(base.F64_mul(o, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(p, u), bk))
					af = base.F64_sub(u, bl)
					*(*float64)(unsafe.Add(a, uint32(l1))) = af
					if 50 <= au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(af))>>52))&2047 {
						bm = base.F64_mul(o, float64(2.0222662487111665e-21))
						ag = base.F64_sub(u, bm)
						bn = base.F64_sub(base.F64_mul(o, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(u, ag), bm))
						bo = base.F64_sub(ag, bn)
						*(*float64)(unsafe.Add(a, uint32(l1))) = bo
						ah = bo
						ai = ag
						aj = bn
					} else {
						ah = af
						ai = u
						aj = bl
					}
				}
				*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ai, ah), aj)
				b = H
			}
		}
	} else {
		if aq&1048575 != 598523 {
			if 1073928572 < uint32(d) {
				if -1 < e {
					bp = base.F64_add(l0, float64(-3.1415926534682512))
					bq = float64(-1.2154201013012384e-10)
					br = base.F64_add(bp, bq)
					*(*float64)(unsafe.Add(a, uint32(l1))) = br
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(bp, br), bq)
					b = 2
				} else {
					aF = base.F64_add(l0, float64(3.1415926534682512))
					aG = float64(1.2154201013012384e-10)
					aH = base.F64_add(aF, aG)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aH
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aF, aH), aG)
					b = -2
				}
			} else {
				if e <= -1 {
					aC = base.F64_add(l0, float64(1.5707963267341256))
					aD = float64(6.077100506506192e-11)
					aE = base.F64_add(aC, aD)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aE
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aC, aE), aD)
					b = -1
				} else {
					az = base.F64_add(l0, float64(-1.5707963267341256))
					aA = float64(-6.077100506506192e-11)
					aB = base.F64_add(az, aA)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aB
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(az, aB), aA)
					b = 1
				}
			}
		} else {
			f = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
			A = base.I32_trunc_sat_f64_s(f)
			aw = base.F64_add(l0, base.F64_mul(f, float64(-1.5707963267341256)))
			ax = base.F64_mul(f, float64(6.077100506506192e-11))
			ay = base.F64_sub(aw, ax)
			if base.F64_lt(ay, float64(-0.7853981633974483)) == 0 {
				if base.F64_gt(ay, float64(0.7853981633974483)) == 0 {
					I = A
					q = f
					r = aw
					z = ax
				} else {
					K = base.F64_add(f, float64(1))
					I = A + 1
					q = K
					r = base.F64_add(l0, base.F64_mul(K, float64(-1.5707963267341256)))
					z = base.F64_mul(K, float64(6.077100506506192e-11))
				}
			} else {
				J = base.F64_add(f, float64(-1))
				I = A + -1
				q = J
				r = base.F64_add(l0, base.F64_mul(J, float64(-1.5707963267341256)))
				z = base.F64_mul(J, float64(6.077100506506192e-11))
			}
			ak = base.F64_sub(r, z)
			*(*float64)(unsafe.Add(a, uint32(l1))) = ak
			av = int32(uint32(d) >> 20)
			if av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ak))>>52))&2047 <= 16 {
				an = ak
				ao = r
				ap = z
			} else {
				bs = base.F64_mul(q, float64(6.077100506303966e-11))
				v = base.F64_sub(r, bs)
				bt = base.F64_sub(base.F64_mul(q, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(r, v), bs))
				al = base.F64_sub(v, bt)
				*(*float64)(unsafe.Add(a, uint32(l1))) = al
				if 50 <= av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(al))>>52))&2047 {
					bu = base.F64_mul(q, float64(2.0222662487111665e-21))
					am = base.F64_sub(v, bu)
					bv = base.F64_sub(base.F64_mul(q, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(v, am), bu))
					bw = base.F64_sub(am, bv)
					*(*float64)(unsafe.Add(a, uint32(l1))) = bw
					an = bw
					ao = am
					ap = bv
				} else {
					an = al
					ao = v
					ap = bt
				}
			}
			*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ao, an), ap)
			b = I
		}
	}
	m.G0 = c + 48
	return b
}
