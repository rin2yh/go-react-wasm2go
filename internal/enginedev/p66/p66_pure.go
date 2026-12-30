package p66

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p65"
	"math"
	"unsafe"
)

func Fn276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, Y, d, Z, aa, ab, ac, ad, ae, af, ag, i, ah int32
	var ai, f, t, aj, g, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var c, u, aH, aI, aJ, v, aK, aL, aM, aN, j, aO, aP, aQ, aR, w int64
	var x, aS, aT, y, aU, aV, aW, aX, aY, aZ, k, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, h, bf, bg, bh, bi, z int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, l, bt, bu, bv, bw, bx int64
	var A, B, C, D, E, by, bz, F, bA, bB, n, bC, bD, bE, bF, G int64
	var bG, bH, H, I int64
	var bI, J, K, o, L, p, bJ, e, N, q, r, s, O, bK, P, Q float64
	var R, S, bL, T, U float64
	V = m.G0
	b = V - 2992
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+912)) < 131073 {
		goto f
	}
	Fn1427(m, b+912)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Y + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	bI = *(*float64)(unsafe.Add(a, uint32(d)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	aH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	Fn2464(m, b+688, b+576, b+560, b+544)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(v+-1) {
		goto l
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+688))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto g
	}
h:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = base.I32_wrap_i64(y)
	if i != 33 {
		goto m
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	Fn1896(m, b+640, b+432)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	ah = Fn3786(m, b+416, 26712, 6)
	a = m.M
	p = base.F64_convert_i32_s(ah)
n:
	if base.F64_eq(p, float64(0)) != 0 {
		e = p
		goto o
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = base.F64_convert_i32_u(base.B2i32(y&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bJ) != 0))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = e
	N = float64(0)
	if base.F64_gt(e, N)|base.F64_lt(e, N) != 1 {
		s = e
		goto p
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	Fn3806(m, b+2976, b+400, 86176, 1106288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	q = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	r = *(*float64)(unsafe.Add(a, uint32(d)+312))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = r
	if k != 1 {
		goto q
	}
	g = base.B2i32(f == 1) & base.F64_eq(q, r)
c:
	s = base.F64_convert_i32_s(g)
p:
	O = float64(0)
	if base.F64_gt(s, O)|base.F64_lt(s, O) != 1 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	Fn3806(m, b+864, b+352, 86584, 1106360)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	Fn3806(m, b+848, b+336, 88696, 1106432)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	am = Fn3786(m, b+320, 88712, 9)
	a = m.M
	if am == 0 {
		goto r
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ba
	bK = *(*float64)(unsafe.Add(a, uint32(d)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bK
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	Fn3806(m, b+816, b+304, 86584, 1106504)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	Fn3806(m, b+800, b+288, 3152, 1106576)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	bf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn2464(m, b+784, b+272, b+256, b+240)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(z+-1) {
		goto s
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto i
	}
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	if 1 < uint64(l+-1) {
		goto t
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+784))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto j
	}
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2992
	return
a:
	return
u:
	Fn3694(m, 42, 85048)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 85048)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	Fn3806(m, b+2976, b+512, 88288, 1106072)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = o
	if 1 < uint64(j+-1) {
		goto w
	}
	L = float64(0)
	if base.F64_gt(o, L)|base.F64_lt(o, L) == 1 {
		goto k
	}
	goto b
l:
	if v == 0 {
		goto h
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aL
	aa = Fn3680(m, b+528)
	a = m.M
	if aa == 0 {
		goto h
	}
	goto g
k:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	Fn3806(m, b+880, b+480, 88288, 1106144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if ae == 0 {
		goto x
	}
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	aS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	Fn1559(m, b+2976, b+464, 88304, b+448, 1106216, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
w:
	if j == 0 {
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	ac = Fn3680(m, b+496)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto k
x:
	Fn3694(m, 42, 85048)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	p = base.F64_convert_i32_u(base.B2i32(2 < uint32(i&-5)) & base.B2i32(i&-129 != 67))
	goto n
q:
	t = base.I32_wrap_i64(k)
	if t&-129 != 67 {
		goto y
	}
	if f&127 == 67 {
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
		a2 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
		a3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
		aj = Fn3787(m, b+384, b+368)
		a = m.M
		g = aj
		goto c
	}
y:
	if t != f {
		g = 0
		goto c
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(r))
	goto c
r:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	Fn3806(m, b+2976, b+64, 88288, 1107152)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bL
	if 1 < uint64(n+-1) {
		goto z
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+832))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto e
	}
	goto b
i:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	Fn3806(m, b+768, b+208, 86584, 1106648)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	Fn3806(m, b+752, b+192, 3152, 1106720)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	Fn3806(m, b+736, b+176, 88288, 1106792)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bs
	goto d
s:
	if z == 0 {
		goto d
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	aq = Fn3680(m, b+224)
	a = m.M
	if aq == 0 {
		goto d
	}
	goto i
j:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn3806(m, b+2976, b+144, 86584, 1106864)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn3806(m, b+2976, b+128, 3152, 1106936)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn3806(m, b+720, b+112, 88288, 1107008)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ay == 0 {
		goto v
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn1559(m, b+704, b+96, 88304, b+80, 1107080, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
t:
	if l == 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	au = Fn3680(m, b+160)
	a = m.M
	if au == 0 {
		goto b
	}
	goto j
e:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	Fn3806(m, b+816, b+32, 88288, 1107224)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if aD == 0 {
		goto u
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1559(m, b+800, b+16, 88304, b, 1107296, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
z:
	if n == 0 {
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	aB = Fn3680(m, b+48)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, ae, af, i, e, ag, c, ah, ai, aj int32
	var j, ak, al, k, am, an, ao, l, ap, aq, ar, as, at, au, av, aw int32
	var ax, g, ay, az, h, aA, aB, n, o, aC, d int32
	var f, aD, aE, p, aF, aG, aH, aI, aJ, aK, q, r, aL, aM, aN, aO int64
	var s, aP, aQ, t, aR, aS, u, aT, aU, v, aV, aW, w, aX, aY, x int64
	var y, z, aZ, a0, a1, a2, A, a3, a4, B, C, a5, a6, D, E, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, F, G, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, H, bt, bu, bv, bw, I, J, bx, by int64
	var bz, bA, bB, bC, K, L, bD, bE, N, O, bF, bG, bH, bI, P, Q int64
	var R int64
	var S, T, U, V, bJ, bK, bL, bM, W, X float64
	Y = m.G0
	b = Y - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+800)) < 131073 {
		goto j
	}
	Fn1427(m, b+800)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	Fn452(m, b+720, l1, b+528)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(p+-1) {
		goto p
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+720))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto k
	}
l:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
d:
	m.G0 = b + 2848
	return
a:
	return
k:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	Fn3806(m, b+768, b+496, 162000, 1648016)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	Fn2464(m, b+704, b+480, b+464, b+448)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(s+-1) {
		goto q
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+704))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto f
	}
r:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	Fn2480(m, b+608, b+416)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	au = Fn3786(m, b+400, 99528, 5)
	a = m.M
	if au == 0 {
		goto s
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	Fn3806(m, b+592, b+384, 99528, 1648088)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
t:
	br = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	g = 0
	ay = Fn3786(m, b+304, g, g)
	a = m.M
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if ay == g {
		goto g
	}
	if H != 2 {
		goto g
	}
	bL = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bL) != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
p:
	if p == 0 {
		goto l
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	ac = Fn3680(m, b+512)
	a = m.M
	if ac == 0 {
		goto l
	}
	goto k
f:
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = base.I32_wrap_i64(t)
	switch i {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 33:
		goto A
	case 67:
		goto m
	default:
	}
	if i == 195 {
		goto m
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4673071752606121984
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if e|128 != 195 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+736))
	c = ag + base.I32_trunc_sat_f64_u(bJ)
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ah + -6 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
b:
	if t&4294967295 != 0 {
		goto n
	}
	bK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bK) != 0 {
		goto n
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
E:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto d
q:
	if s == 0 {
		goto f
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	af = Fn3680(m, b+432)
	a = m.M
	if af != 0 {
		goto r
	}
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4658498825491578880
	goto c
A:
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	Fn1896(m, b+736, b+160)
	a = m.M
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4680518744861048832
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4673067354559610880
	goto c
u:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4647925921678884864
	goto c
w:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4680517645349421056
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4641803840935428096
	goto c
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto d
F:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	D = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	as = Fn3787(m, b+16, b)
	a = m.M
	if as != 0 {
		goto o
	}
	goto b
G:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	B = 4673071752606121984
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	ar = Fn3787(m, b+48, b+32)
	a = m.M
	if ar == 0 {
		goto b
	}
	goto o
C:
	if e != 195 {
		goto H
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = an
I:
	if l != 98 {
		goto b
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	x = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	ap = Fn3787(m, b+144, b+128)
	a = m.M
	if ap == 0 {
		goto b
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	aq = Fn3804(m, b+112, b+96)
	a = m.M
	if aq == 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto d
D:
	if e != 195 {
		goto J
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ak
K:
	if k != 102 {
		goto b
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	aT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	v = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	am = Fn3787(m, b+80, b+64)
	a = m.M
	if am == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto d
B:
	if e != 195 {
		goto L
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = ai
M:
	switch j&65535 + -111 {
	case 0:
		goto G
	default:
		goto b
	case 4:
		goto F
	}
L:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = aj
	goto M
J:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = al
	goto K
H:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ao
	goto I
n:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 0
	goto E
s:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bk
	Fn3806(m, b+752, b+368, 157944, 1648160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	Fn2464(m, b+784, b+352, b+336, b+320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto t
g:
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	Fn449(m, b+592, b, b+288, b+272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = base.I32_wrap_i64(H)
	if h < 6 {
		goto h
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bM) == 0) != 0 {
		goto h
	}
	if h|128 == 195 {
		goto h
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	J = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	Fn1765(m, b+592, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bA
N:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	Fn1710(m, b+560, b+224, b+208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+784))
	N = *(*int64)(unsafe.Add(a, uint32(b)+568))
	X = *(*float64)(unsafe.Add(a, uint32(b)+560))
	O = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if O != 1 {
		goto O
	}
	if N != 1 {
		goto e
	}
	if base.F64_ne(W, X) != 0 {
		goto e
	}
	d = l4
i:
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = P
	goto d
h:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	goto N
e:
	d = b + 784
	goto i
O:
	n = base.I32_wrap_i64(N)
	o = base.I32_wrap_i64(O)
	if o&-129 != 67 {
		goto P
	}
	if n&-129 == 67 {
		goto Q
	}
P:
	if o != n {
		goto e
	}
	if base.I32_trunc_sat_f64_u(W) != base.I32_trunc_sat_f64_u(X) {
		goto e
	}
	d = l4
	goto i
Q:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	aC = Fn3787(m, b+192, b+176)
	a = m.M
	if aC != 0 {
		d = l4
		goto i
	}
	goto e
	goto e
}
func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, ao, ap, aq, c, v, ar, as, w, x, y, at, au, av, aw int32
	var ax, ay, az, aA, z, aB, aC, aD, aE, A, B, C, aF, aG, aH, aI int32
	var aJ, D, aK, aL, aM, E, F, G, aN, aO, aP, aQ, aR, aS, H, aT int32
	var aU, aV int32
	var e, I, aW, aX, aY, aZ, J, a0, a1, a2, a3, K, a4, a5, L, a6 int64
	var N, O, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, l, bm, bn, bo, bp, bq, br, bs, bt, bu, P, bv, f, i, n int64
	var j, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, o, bJ int64
	var bK, bL, bM, bN, bO, p, bP, bQ, bR, bS, bT, Q, R, q, d, S int64
	var T, bU, bV int64
	var U, V, W, X, Y, Z, bW, bX, aa, g, ab, r, ac, ad, ae, af float64
	var ag, s, k, bY, ah, h, ai, t, aj, ak, al, am, u, bZ float64
	an = m.G0
	b = an - 2720
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+640)) < 131073 {
		goto d
	}
	Fn1427(m, b+640)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aq + l1
	U = *(*float64)(unsafe.Add(a, uint32(c)+3224))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3232)))
	V = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = base.I64_extend_i32_u(v) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = U
	if I != 1 {
		goto e
	}
	if v&255 != 1 {
		goto e
	}
	if base.F64_gt(V, U) == 0 {
		goto f
	}
p:
	aS = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3280)) = uint8(aS)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3272)) = q
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3248)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+3240)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+3216)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+3208)) = q
	Fn3723(m, l1)
	a = m.M
	aT = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3264)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(c)+3256)) = 0
	Fn3723(m, l1)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	S = 4684308486564085760
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn1509(m, b+560, b+64, b+48, b+32, b+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	Fn3692(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	W = *(*float64)(unsafe.Add(a, uint32(c)+3288))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3296)))
	X = *(*float64)(unsafe.Add(a, uint32(c)+3240))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = base.I64_extend_i32_u(w) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = W
	if J != 1 {
		goto g
	}
	if w&255 != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 2
	x = base.F64_gt(X, W)
	if x != 0 {
		goto q
	}
	Y = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = Y
	if x != 0 {
		goto h
	}
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	Fn3806(m, b+2704, b+320, 147936, 1165544)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+2712))
	if aA == 7 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	if 1 < uint64(l+-1) {
		goto t
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l0)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto k
	}
b:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn3806(m, b+2704, b+224, 5712, 1165904)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if base.I32_wrap_i64(P) != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		goto v
	}
u:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+584)))
	k = ag
	i = P
	j = bv
	s = k
	f = i
	n = j
l:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	Fn3806(m, b+2704, b+208, 147936, 1165976)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+2712))
	if aJ == 7 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
m:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	if 1 < uint64(o+-1) {
		goto x
	}
	al = *(*float64)(unsafe.Add(a, uint32(l0)))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto n
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	bO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	Fn3806(m, b+2704, b+112, 5712, 1166120)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if base.I32_wrap_i64(p) != 7 {
		k = u
		i = p
		j = f
		s = k
		f = i
		n = j
		goto l
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		k = u
		i = p
		j = f
		s = k
		f = i
		n = j
		goto l
	}
v:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	Fn3806(m, b+2704, b+96, 86328, 1166192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if bR != 1 {
		goto o
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if base.F64_ne(bZ, float64(3)) != 0 {
		goto o
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	Fn3806(m, b+2704, b+80, 147208, 1166264)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
y:
	m.G0 = b + 2720
	return
e:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	ar = Fn3800(m, b+464, b+448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 1 {
		goto p
	}
	goto f
h:
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3264)) = uint8(au)
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3256)) = K
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3248)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(c)+3240)) = K
	Fn3723(m, l1)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	Fn3806(m, b+2704, b+400, 84560, 1165400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bW
	L = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	Fn3806(m, b+592, b+384, 84576, 1165472)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	O = 4684315908267573248
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	Fn2464(m, b+2704, b+368, b+352, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	y = Fn3800(m, b+432, b+416)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 2
	if y == 1 {
		goto z
	}
	Z = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = Z
	if y != 1 {
		goto i
	}
	goto h
q:
	Y = float64(1)
	goto r
z:
	Z = float64(1)
	goto A
s:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = base.I32_trunc_sat_f64_u(bX)
	if z != 0 {
		goto B
	}
	aa = float64(1)
C:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aa
	if z != 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB != 9 {
		goto D
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	Fn1996(m, b+624, b+288)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
E:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bj == 1 {
		A = b + 624
		goto F
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	Fn1523(m, b+2704, b+272)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = b + 2704
F:
	g = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if C&4098 != 0 {
		goto I
	}
	ad = float64(0)
J:
	*(*float64)(unsafe.Add(a, uint32(l0))) = ad
	goto j
B:
	aa = float64(0)
	goto C
D:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	Fn3806(m, b+2704, b+304, 48512, 1165616)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bi
	goto E
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		B = 0
		goto K
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto L
	}
	ac = r
M:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
K:
	C = B
	goto H
L:
	ac = base.F64_add(r, ab)
	goto M
I:
	ad = float64(1)
	goto J
k:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	Fn493(m, b+2704, l1, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
t:
	if l == 0 {
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	aF = Fn3680(m, b+256)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto k
w:
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	D = base.I32_trunc_sat_f64_u(bY)
	if D != 0 {
		goto N
	}
	ah = float64(1)
O:
	*(*float64)(unsafe.Add(a, uint32(l0))) = ah
	if D != 0 {
		goto m
	}
	if base.I32_wrap_i64(n) != 9 {
		goto P
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	Fn1996(m, b+2704, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bB
Q:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bG == 1 {
		E = b + 624
		goto R
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	Fn1523(m, b+2704, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	E = b + 2704
R:
	h = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if G&4098 != 0 {
		goto U
	}
	ak = float64(0)
V:
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	goto m
N:
	ah = float64(0)
	goto O
P:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	Fn3806(m, b+2704, b+192, 48512, 1166048)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bF
	goto Q
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		F = 0
		goto W
	}
	ai = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ai)), h)
	if base.F64_lt(t, float64(0)) != 0 {
		goto X
	}
	aj = t
Y:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
W:
	G = F
	goto T
X:
	aj = base.F64_add(t, ai)
	goto Y
U:
	ak = float64(1)
	goto V
n:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	Fn493(m, b+624, l1, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
x:
	if o == 0 {
		goto c
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	aN = Fn3680(m, b+144)
	a = m.M
	if aN == 0 {
		goto c
	}
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto y
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, b, as, at, i, c, au, av, aw, ax, q, y, ay, r, az, z int32
	var s, k, A, B, t, l, aA, aB, aC, aD, g, aE, C, n, D, aF int32
	var aG, aH, E, aI, u, aJ, aK, aL, F, G, H, aM, aN, aO, aP, I int32
	var aQ, J, aR, aS, aT, aU, aV int32
	var d, K, aW, L, aX, aY, aZ, a0, a1, a2, N, O, P, v, Q, e int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, R, S, w, be, bf int64
	var T, U, V, W, X, bg, Y, bh, bi, bj, bk, bl, Z, o, aa, bm int64
	var bn, bo, bp, bq, br, bs, bt, ab, bu, ac, bv, ad, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, ae, f, bG, bH, bI, af, bJ, bK, ag, ah int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, ai int64
	var j, bT, bU, bV, bW, bX, bY, bZ, b0, aj, ak, b1, b2, b3, b4, al float64
	var p, am, b5, h, an, x, ao, b6, ap, aq float64
	ar = m.G0
	b = ar - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+976)) < 131073 {
		goto c
	}
	Fn1427(m, b+976)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = j
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = K
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	aW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	Fn494(m, b+752, au, b+576)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	bU = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bU
	if L != 9 {
		goto h
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aY
	Fn1998(m, b+928, b+544)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	y = i + q
	N = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	bV = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bV
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	bW = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bW
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bX = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	v = 37
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(q)
	bY = *(*float64)(unsafe.Add(a, uint32(c)+56))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bY
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	Fn488(m, b+752, q, b+528, b+512, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bZ
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = base.I64_extend_i32_u(r)
	if r != 33 {
		goto j
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	Fn1896(m, b+704, b+416)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	az = Fn3786(m, b+400, 26696, 8)
	a = m.M
	z = base.B2i32(az == 0)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(z)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bd
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_eq(b0, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = j
	S = 37
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aj
	k = i + s
	ak = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	if w != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[9]))))
	t = A * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	if uint32(aA) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = l + B
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	aC = 72
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(l)>>4)))) = uint8(aC)
	g = l
m:
	aE = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	n = C + g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	D = g + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, C+D, int32(0), int32(32))
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	Fn3768(m, g, 0, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+g))) = 1
	T = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(g)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = V
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	bg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	Fn2095(m, b+832, b+336, b+320, b+304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))) = b1
	Y = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[7]))) = uint8(Y)
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto n
	}
	Fn3723(m, s)
	a = m.M
n:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bi
d:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	E = i + aH
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	b2 = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	Fn2469(m, b+752, b+288, b+272, b+256, b+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = b4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = base.I64_extend_i32_u(u)
	if u != 33 {
		goto o
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	Fn1896(m, b+640, b+224)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	aJ = Fn3786(m, b+208, 26696, 8)
	a = m.M
	p = base.F64_convert_i32_s(aJ)
p:
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = p
	bu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bu
	am = float64(0)
	if base.F64_gt(p, am)|base.F64_lt(p, am) != 0 {
		goto f
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = b5
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	Fn3806(m, b+752, b+192, 148216, 1357424)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ad
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bw
	if ad == 1 {
		F = b + 880
		goto q
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	Fn1523(m, b+752, b+176)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = b + 752
q:
	h = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
s:
	if H&2 != 0 {
		goto f
	}
	bz = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	Fn3806(m, b+864, b+160, 84560, 1357496)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	Fn3806(m, b+752, b+144, 84576, 1357568)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bE
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b6
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[15]))
	I = Fn3674(m, aO, 6)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	J = I + aQ
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(J))) = aP + 233
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(I)
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	bG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	Fn36(m, b+768, b+128, aR, b+112, b+96, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(af+-1) {
		goto t
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto b
	}
g:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	ah = 4685353022610472960
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn2469(m, b+752, b+48, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto u
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
v:
	m.G0 = b + 3024
	return
a:
	return
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	Fn3806(m, b+752, b+560, 48496, 1357352)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a2
	goto i
j:
	z = base.B2i32(r != 6)
	goto k
e:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	Fn2492(m, b+880, b+384, b+368)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
l:
	aD = Fn3696(m, B, 72)
	a = m.M
	g = aD
	goto m
o:
	if u == 6 {
		goto w
	}
	al = float64(0)
x:
	p = al
	goto p
w:
	al = float64(1)
	goto x
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		G = 0
		goto y
	}
	an = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), an)), h)
	if base.F64_lt(x, float64(0)) != 0 {
		goto z
	}
	ao = x
A:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
y:
	H = G
	goto s
z:
	ao = base.F64_add(x, an)
	goto A
b:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4681024520209825792
	goto g
t:
	if af == 0 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	aT = Fn3680(m, b+64)
	a = m.M
	if aT != 0 {
		goto g
	}
	goto b
u:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto v
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var y, a, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, f, g, h int32
	var c, af, ag, ah, ai, aj, ak, al, am, an, i, j, ao, ap, aq, ar int64
	var k, l, n, o, as, at, au, av, aw, ax, d, p, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, q, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, e, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, r int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, s, t, bT, bU, bV, bW int64
	var bX, bY, u, v, bZ, w, x, b0 float64
	y = m.G0
	a = y - 3056
	m.G0 = a
	if 33030144 <= uint32(a+1008) {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+1008)) < 131073 {
		goto d
	}
	Fn1427(m, a+1008)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	af = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ag
	Fn3806(m, a+864, a+800, 86328, 1436336)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if ah != 1 {
		goto e
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+864))
	if base.F64_ne(bX, float64(6)) != 0 {
		goto e
	}
	ai = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aj
	Fn3806(m, a+992, a+784, 147208, 1436408)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(l4))) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = an
	Fn3806(m, a+864, a+768, 156784, 1436480)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = i
	Fn3806(m, a+960, a+752, 172920, 1436552)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ar
	Fn2475(m, a+976, a+736, a+720)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = k
	Fn3806(m, a+864, a+704, 197472, 1436624)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	as = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = av
	Fn2464(m, a+864, a+688, a+672, a+656)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ax
	Fn3806(m, a+864, a+640, 88560, 1436696)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = d
	p = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = p
	if d == 0 {
		goto f
	}
	if d != 7 {
		goto l
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+960))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto f
	}
l:
	ay = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aB
	Fn3806(m, a+928, a+624, 197448, 1436768)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aF
	Fn2475(m, a+912, a+608, a+592)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.I32_wrap_i64(d) != 6 {
		goto m
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	Fn1927(m, a+848, a+496)
	b = m.M
	q = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(q+-1) {
		goto n
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+848))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto g
	}
h:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bS
	Fn1947(m, a+864, a+384, a+368, a+352)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ae == 0 {
		goto o
	}
	s = 2
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = s
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	bT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bU
	f = a + 16
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if g < 6 {
		goto i
	}
	if g&2147483519 == 67 {
		goto i
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b0) != 0) != 0 {
		h = f
		goto p
	}
i:
	h = a
p:
	bV = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bW
q:
	m.G0 = a + 3056
	return
a:
	return
c:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bM
	Fn1947(m, a+864, a+64, a+48, a+32)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	Fn3694(m, 42, 87936)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 87936)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a5
	Fn533(m, a+864, a+336)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(l4))) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a9
	Fn3806(m, a+992, a+320, 88560, 1436912)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	ba = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ba
	if e == 0 {
		goto j
	}
	if e != 7 {
		goto r
	}
	bZ = *(*float64)(unsafe.Add(b, uint32(a)+960))
	if base.I32_trunc_sat_f64_u(bZ) == 0 {
		goto j
	}
r:
	bb = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = be
	Fn3806(m, a+928, a+304, 197448, 1436984)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bi
	Fn2475(m, a+912, a+288, a+272)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) != 6 {
		goto s
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bk
	Fn1927(m, a+832, a+176)
	b = m.M
	r = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if 1 < uint64(r+-1) {
		goto t
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+832))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto k
	}
	goto c
m:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aV
	Fn3806(m, a+880, a+576, 26592, 1691936)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	a1 = *(*int64)(unsafe.Add(b, uint32(l5)))
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a0
	Fn2469(m, a+864, a+560, a+544, a+528, a+512)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aL
	Fn3806(m, a+896, a+464, 26592, 1436840)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	aR = *(*int64)(unsafe.Add(b, uint32(l5)))
	aS = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aQ
	Fn2469(m, a+864, a+448, a+432, a+416, a+400)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	if q == 0 {
		goto h
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aJ
	L = Fn3680(m, a+480)
	b = m.M
	if L == 0 {
		goto h
	}
	goto g
s:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = by
	Fn3806(m, a+880, a+256, 26592, 1692008)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	bE = *(*int64)(unsafe.Add(b, uint32(l5)))
	bF = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bD
	Fn2469(m, a+864, a+240, a+224, a+208, a+192)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bo
	Fn3806(m, a+896, a+144, 26592, 1437056)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	bu = *(*int64)(unsafe.Add(b, uint32(l5)))
	bv = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bt
	Fn2469(m, a+864, a+128, a+112, a+96, a+80)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
t:
	if r == 0 {
		goto c
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bm
	V = Fn3680(m, a+160)
	b = m.M
	if V == 0 {
		goto c
	}
	goto k
o:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto q
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, aA, aB, aC, d, y, q, aD, aE, aF, z, aG, A, aH, aI int32
	var aJ, aK, B, n, aL, o, r, aM, C, D, E, aN, aO, F, l, aP int32
	var p, s, aQ, G, H, I, aR, aS, aT, e, J, K, aU, L, N, aV int32
	var O, P, aW, Q, R, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var c, a7, a8, S, f, T, U, a9, V, ba, W, bb, bc, bd, be, bf int64
	var bg, bh, X, bi, Y, Z, bj, bk, bl, bm, bn, bo, bp, bq, t, aa int64
	var ab, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ac, ad, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, ae, af, bM, bN, bO, bP, bQ, bR int64
	var ag, ah, ai, aj, j, k, bS, bT, ak, al, am, bU, bV, bW, bX, bY int64
	var an int64
	var bZ, ao, u, b0, b1, b2, b3, b4, ap, aq, ar, as, b5, g, at, v float64
	var au, b6, h, av, w, aw, b7, i, ax, x, ay, b8, b9 float64
	az = m.G0
	b = az - 2864
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+784)) < 131073 {
		goto c
	}
	Fn1427(m, b+784)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	aC = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	y = base.I32_trunc_sat_f64_u(bZ)
	q = d + y
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if aD == aC {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aE != 0 {
		goto g
	}
f:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = S
b:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a9
	if base.I32_wrap_i64(U) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(y)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	Fn2157(m, b+736, b+464, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
	A = base.I32_wrap_i64(W)
	if A != 33 {
		goto i
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	Fn1896(m, b+624, b+448)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	aH = Fn3786(m, b+432, 26696, 8)
	a = m.M
	u = base.F64_convert_i32_s(aH)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = u
	if base.F64_eq(u, float64(0)) != 0 {
		goto k
	}
	bg = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	Fn3806(m, b+2848, b+416, 84560, 1454912)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b0
	X = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	Fn3806(m, b+704, b+400, 84576, 1454984)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	Z = 4686133950744100864
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	Fn2464(m, b+2848, b+384, b+368, b+352)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
k:
	B = 0
	b1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bn == 7 {
		goto l
	}
	n = B
m:
	if n == 0 {
		o = B
		goto n
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aL
n:
	if o == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[16])))
	if int32(uint32(r)>>16) != o {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	C = d + aM
	D = r & 65535
	E = D << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bo
	b2 = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = b2
o:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	if base.I32_wrap_i64(t) != 7 {
		goto p
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto q
	}
p:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ab
	F = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if br == ab {
		goto s
	}
	l = F
t:
	if l == 0 {
		p = F
		goto u
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	p = aP
u:
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[17])))
	if int32(uint32(s)>>16) != p {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	G = d + aQ
	H = s & 65535
	I = H << 3
	*(*int64)(unsafe.Add(a, uint32(G+I+s&65528)+8)) = 0
	aR = 7
	*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))) = uint8(aR)
	Fn3723(m, l)
	a = m.M
v:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	Fn3806(m, b+752, b+288, 96992, 1455200)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	ap = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ap
	e = d + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ac
	aq = *(*float64)(unsafe.Add(a, uint32(e)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4080)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	ar = *(*float64)(unsafe.Add(a, uint32(e)+4072))
	as = *(*float64)(unsafe.Add(a, uint32(e)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ar
	ad = 255
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = base.I64_extend_i32_u(K) & ad
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(J) & ad
	if ac == 1 {
		g = aq
		goto w
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	Fn1523(m, b+2848, b+272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	g = b5
w:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
y:
	if J&255 == 1 {
		h = ar
		goto z
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	Fn1523(m, b+592, b+256)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = b6
z:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
B:
	if K&255 == 1 {
		i = as
		goto C
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	Fn1523(m, b+576, b+240)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	i = b7
C:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
E:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))))
	if aX != 1 {
		goto F
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if base.F64_eq(b8, base.F64_convert_i32_s((R|P)&N)) != 0 {
		goto G
	}
F:
	bI = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	Fn3806(m, b+672, b+224, 84560, 1455272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	Fn3806(m, b+656, b+208, 84576, 1455344)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	af = 4686138623668518912
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	bM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	Fn2464(m, b+2848, b+192, b+176, b+160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
G:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	Fn3806(m, b+2848, b+144, 91560, 1455416)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	ai = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	bS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	Fn319(m, b+2848, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn526(m, b+2848, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ap
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1280)))
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = b9
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	bW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	Fn2466(m, b+2848, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 0 {
		goto H
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
I:
	m.G0 = b + 2864
	return
a:
	return
g:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+aF)))
	if f == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2856)) = T
		*(*int64)(unsafe.Add(a, uint32(b)+2848)) = T
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2848)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		z = b + 2848
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
i:
	if A == 6 {
		goto J
	}
	ao = float64(0)
K:
	u = ao
	goto j
J:
	ao = float64(1)
	goto K
l:
	n = base.I32_trunc_sat_f64_u(b1)
	goto m
d:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	Fn1554(m, b+2848, b+336, 199856, 1455056)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto o
r:
	Fn3694(m, 42, 85048)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	l = base.I32_trunc_sat_f64_u(b4)
	goto t
e:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	Fn1559(m, b+2848, b+320, 199856, b+304, 1455128, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto v
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		L = 0
		goto L
	}
	at = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), at)), g)
	if base.F64_lt(v, float64(0)) != 0 {
		goto M
	}
	au = v
N:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
L:
	N = L
	goto y
M:
	au = base.F64_add(v, at)
	goto N
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		O = 0
		goto O
	}
	av = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), av)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto P
	}
	aw = w
Q:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
O:
	P = O
	goto B
P:
	aw = base.F64_add(w, av)
	goto Q
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		Q = 0
		goto R
	}
	ax = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ax)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto S
	}
	ay = x
T:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
R:
	R = Q
	goto E
S:
	ay = base.F64_add(x, ax)
	goto T
H:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto I
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var W, b, X, Y, g, e, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, n, f, o, ap, aq, ar, as, at, au, av int32
	var p, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, q, aE, aF, aG, r, aH, aI, aJ, aK, s, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, t, u, v, w, x, y, aT, aU, h, i, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, z, a3, A, B, C, D, a4, a5, a6, a7, j int64
	var a8, a9, k, ba, bb, bc, bd, be, bf, bg, bh, d, E, F, bi, bj int64
	var bk, bl, G, H, bm, bn, bo, bp, I, J, bq, K, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, L, bG, bH, bI, bJ int64
	var bK, N, bL, bM, bN, bO, bP, bQ, bR, O int64
	var bS, P, Q, R, S, bT, T, U, l, V, bU, bV float64
	W = m.G0
	b = W - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+880)) < 131073 {
		goto g
	}
	Fn1427(m, b+880)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	bS = *(*float64)(unsafe.Add(a, uint32(e)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bS
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1280)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	Fn2471(m, b+784, b+688, b+672)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(r+-1) {
		goto l
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
b:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	ai = Fn3786(m, b+448, 149728, 4)
	a = m.M
	if ai != 0 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	aj = Fn3786(m, b+432, 148928, 4)
	a = m.M
	if aj != 0 {
		goto d
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a0
	ak = Fn3786(m, b+416, 149896, 4)
	a = m.M
	if ak != 0 {
		goto d
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	Fn3806(m, b+2928, b+400, 84560, 1309760)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bT
	z = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	Fn3806(m, b+2928, b+384, 84576, 1309832)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = B
	C = 4685261763145367552
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	Fn2464(m, b+2928, b+368, b+352, b+336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	Fn3806(m, b+2928, b+320, 162016, 1309904)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j
	T = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = T
	n = base.I32_trunc_sat_f64_u(T)
	f = g + n
	o = base.I32_wrap_i64(j)
m:
	if j&4294967295 != 72 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	l = base.F64_convert_i32_u(ap)
o:
	V = float64(0)
	if base.F64_gt(l, V)|base.F64_lt(l, V) == 1 {
		goto h
	}
i:
	bA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	Fn55(m, b+2928, l1, b+128, b+112, b+96)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(e)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bU
	L = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	bG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	bJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	Fn2466(m, b+2928, b+80, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(e)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bV
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	bL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn2466(m, b+2928, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto p
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
q:
	m.G0 = b + 2944
	return
a:
	return
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	Fn612(m, b+2928, l1, b+640)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(s+-1) {
		goto r
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto j
	}
	goto b
l:
	if r == 0 {
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aI
	aa = Fn3680(m, b+656)
	a = m.M
	if aa != 0 {
		goto b
	}
	goto c
j:
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	Fn3806(m, b+832, b+608, 174872, 1309544)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	Fn2480(m, b+848, b+592)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aS
	Fn3806(m, b+2928, b+576, 84560, 1309616)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	Fn3806(m, b+816, b+560, 84576, 1309688)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 4685249118761648128
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	aT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	h = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	Fn2507(m, b+2928, b+544, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
r:
	if s == 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aM
	ac = Fn3680(m, b+624)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto j
h:
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	Fn3806(m, b+2928, b+272, 162032, 1309976)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bh
	if o != 72 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if au == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+av)))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	if base.I32_wrap_i64(J) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(n)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	Fn2157(m, b+800, b+192, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
u:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bt
k:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l6)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn2464(m, b+2928, b+176, b+160, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto m
v:
	if k == 0 {
		goto i
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	ar = Fn3680(m, b+288)
	a = m.M
	if ar == 0 {
		goto i
	}
	goto h
n:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	Fn2465(m, b+2928, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = U
	if 1 < uint64(k+-1) {
		goto v
	}
	l = U
	goto o
e:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = I
	goto f
s:
	if o&-129 != 67 {
		goto w
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	bi = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	Fn1679(m, b+2928, b+224, b+208)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bl
	goto k
t:
	if d&4398046511104 != 0 {
		p = b + 2928
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
w:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	Fn2471(m, b+2928, b+256, b+240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bp
	goto k
p:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto q
}
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var am, b, an, ao, s, t, ap, aq, ar, u, v, as, at, au, w, x int32
	var av, aw, ax, y, z, ay, az, aA, A, B, aB, aC, aD, aE, C, D int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, E, aQ, aR, g, h int32
	var i int32
	var e, F, G, aS, aT, aU, aV, aW, aX, aY, aZ, H, I, J, K, a0 int64
	var a1, a2, a3, a4, a5, j, a6, a7, L, N, a8, a9, ba, bb, bc, bd int64
	var k, be, bf, l, bg, O, bh, bi, bj, bk, bl, bm, n, bn, bo, o int64
	var bp, P, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, Q, R int64
	var S, T, bC, bD, bE, bF, bG, bH, U, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, f, bR, bS, bT, bU, bV, bW, bX, c, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5 int64
	var V, W, X, Y, Z, aa, p, ab, ac, q, ad, ae, r, af, ag, b6 float64
	var b7, ah, ai, aj, ak, al, b8, b9, ca, cb, d, cc float64
	am = m.G0
	b = am - 2736
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+672)) < 131073 {
		goto j
	}
	Fn1427(m, b+672)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
j:
	e = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	V = *(*float64)(unsafe.Add(a, uint32(l5)))
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	W = *(*float64)(unsafe.Add(a, uint32(l6)))
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if G != 1 {
		goto m
	}
	if F != 1 {
		goto d
	}
	if base.F64_ne(V, W) != 0 {
		goto d
	}
k:
	d = float64(1)
	c = 2
a:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = d
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR == 0 {
		goto n
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto l
	}
	if h&2147483519 == 67 {
		goto l
	}
	cc = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cc) != 0) != 0 {
		i = g
		goto o
	}
l:
	i = b
o:
	b2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
p:
	m.G0 = b + 2736
	return
b:
	return
d:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	Fn3806(m, b+640, b+496, 86328, 1573784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	Fn3806(m, b+624, b+480, 86328, 1573856)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+640))
	H = *(*int64)(unsafe.Add(a, uint32(b)+632))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+624))
	I = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if I != 1 {
		goto q
	}
	J = 2
	Z = float64(0)
	if H != 1 {
		d = Z
		c = J
		goto a
	}
	if base.F64_eq(X, Y) != 0 {
		goto f
	}
	d = Z
	c = J
	goto a
m:
	s = base.I32_wrap_i64(F)
	t = base.I32_wrap_i64(G)
	if t&-129 != 67 {
		goto r
	}
	if s&-129 == 67 {
		goto s
	}
r:
	if t != s {
		goto d
	}
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(W) {
		goto k
	}
	goto d
s:
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	ap = Fn3787(m, b+528, b+512)
	a = m.M
	if ap != 0 {
		goto k
	}
	goto d
c:
	d = float64(0)
	c = 2
	goto a
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	Fn3806(m, b+2720, b+432, 86568, 1573928)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	Fn3806(m, b+608, b+416, 86568, 1574000)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+616))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if j != 1 {
		goto t
	}
	N = 2
	ac = float64(0)
	if L != 1 {
		d = ac
		c = N
		goto a
	}
	if base.F64_eq(p, ab) != 0 {
		goto g
	}
	d = ac
	c = N
	goto a
q:
	u = base.I32_wrap_i64(H)
	v = base.I32_wrap_i64(I)
	if v&-129 != 67 {
		goto u
	}
	if u&-129 == 67 {
		goto v
	}
u:
	K = 2
	aa = float64(0)
	if v != u {
		d = aa
		c = K
		goto a
	}
	if base.I32_trunc_sat_f64_u(X) != base.I32_trunc_sat_f64_u(Y) {
		d = aa
		c = K
		goto a
	}
	goto f
v:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	as = Fn3787(m, b+464, b+448)
	a = m.M
	if as == 0 {
		goto c
	}
	goto f
g:
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	Fn3806(m, b+2720, b+368, 87736, 1574072)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	be = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	Fn3806(m, b+2720, b+352, 87736, 1574144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = q
	ad = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if k != 1 {
		goto w
	}
	O = 2
	ae = float64(0)
	if l != 1 {
		d = ae
		c = O
		goto a
	}
	if base.F64_eq(q, ad) != 0 {
		goto h
	}
	d = ae
	c = O
	goto a
t:
	w = base.I32_wrap_i64(L)
	x = base.I32_wrap_i64(j)
	if x&-129 != 67 {
		goto x
	}
	if w&-129 == 67 {
		goto y
	}
x:
	if x != w {
		goto c
	}
	if base.I32_trunc_sat_f64_u(p) != base.I32_trunc_sat_f64_u(ab) {
		goto c
	}
	goto g
y:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	av = Fn3787(m, b+400, b+384)
	a = m.M
	if av == 0 {
		goto c
	}
	goto g
h:
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	Fn3806(m, b+2720, b+304, 46744, 1574216)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	bn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	Fn3806(m, b+2720, b+288, 46744, 1574288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = r
	af = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if n != 1 {
		goto z
	}
	P = 2
	ag = float64(0)
	if o != 1 {
		d = ag
		c = P
		goto a
	}
	if base.F64_eq(r, af) != 0 {
		goto i
	}
	d = ag
	c = P
	goto a
w:
	y = base.I32_wrap_i64(l)
	z = base.I32_wrap_i64(k)
	if z&-129 != 67 {
		goto A
	}
	if y&-129 == 67 {
		goto B
	}
A:
	if z != y {
		goto c
	}
	if base.I32_trunc_sat_f64_u(q) != base.I32_trunc_sat_f64_u(ad) {
		goto c
	}
	goto h
B:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	ay = Fn3787(m, b+336, b+320)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto h
i:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	Fn3806(m, b+2720, b+240, 86328, 1574360)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if bw != 1 {
		goto e
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.F64_ne(b6, float64(3)) != 0 {
		goto e
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	Fn3806(m, b+2720, b+224, 147208, 1574432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bz
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = b7
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	Fn3806(m, b+592, b+208, 147208, 1574504)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+608))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+600))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+592))
	R = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if R != 1 {
		goto C
	}
	S = 2
	aj = float64(0)
	if Q != 1 {
		d = aj
		c = S
		goto a
	}
	if base.F64_eq(ah, ai) != 0 {
		goto e
	}
	d = aj
	c = S
	goto a
z:
	A = base.I32_wrap_i64(o)
	B = base.I32_wrap_i64(n)
	if B&-129 != 67 {
		goto D
	}
	if A&-129 == 67 {
		goto E
	}
D:
	if B != A {
		goto c
	}
	if base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(af) {
		goto c
	}
	goto i
E:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	aB = Fn3787(m, b+272, b+256)
	a = m.M
	if aB == 0 {
		goto c
	}
	goto i
e:
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	Fn3806(m, b+2720, b+160, 5712, 1574576)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	U = 2
	al = float64(0)
	aH = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if aH != 7 {
		goto F
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		d = al
		c = U
		goto a
	}
F:
	bI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	Fn3806(m, b+2720, b+144, 5712, 1574648)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if aJ != 7 {
		goto G
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.I32_trunc_sat_f64_u(b9) == 0 {
		d = al
		c = U
		goto a
	}
G:
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	Fn3806(m, b+2720, b+128, 5712, 1574720)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ca
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	Fn3806(m, b+2720, b+112, 5712, 1574792)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = Fn3674(m, aM, 6)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aO + aP
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 529
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	bR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	Fn791(m, b+2720, b+96, l2, b+80, b+64, b+48, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	d = cb
	c = bX
	goto a
C:
	C = base.I32_wrap_i64(Q)
	D = base.I32_wrap_i64(R)
	if D&-129 != 67 {
		goto H
	}
	if C&-129 == 67 {
		goto I
	}
H:
	T = 2
	ak = float64(0)
	if D != C {
		d = ak
		c = T
		goto a
	}
	if base.I32_trunc_sat_f64_u(ah) == base.I32_trunc_sat_f64_u(ai) {
		goto e
	}
	d = ak
	c = T
	goto a
I:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	aF = Fn3787(m, b+192, b+176)
	a = m.M
	if aF == 0 {
		goto c
	}
	goto e
n:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	goto p
}
func Fn993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, i, d, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, j, k, aj, ak, l, n, al, o, am, an, ao, ap, aq, ar int32
	var as, at, p, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, q, aE, aF, r, aG, aH, s, t, u, aI, aJ, aK, aL, v, aM int64
	var aN, aO, aP, aQ, aR, w, aS, e, x, aT, aU, aV, aW, y, z, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, a9, ba, A, B int64
	var C, D, g, bb, bc, bd, be, E, F, h, bf, bg, bh, bi, bj, G int64
	var H, bk, bl, bm, bn, bo, bp, bq, br, I, bs, J, bt, K, L, N int64
	var bu, bv, bw, bx, O, by, bz, bA, bB, bC, bD, P int64
	var bE, bF, bG, bH, bI, bJ, Q, bK, bL, R, S, bM, bN, bO, T, bP float64
	var bQ float64
	U = m.G0
	b = U - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+880)) < 131073 {
		goto c
	}
	Fn1427(m, b+880)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	bE = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	Fn3806(m, b+640, b+560, 92240, 1111400)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aF != 1 {
		goto e
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(bF, float64(0)) != 0 {
		goto f
	}
e:
	bG = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bG
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	aG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	Fn3806(m, b+832, b+544, 92240, 1111472)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if aH != 1 {
		goto b
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_ne(bH, float64(-1)) != 0 {
		goto b
	}
f:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = s
	bI = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bI
	if s == 0 {
		goto g
	}
	t = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	aI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	Fn1559(m, b+640, b+528, 92240, b+512, 1111544, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aL
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bJ
	if v == 0 {
		goto h
	}
	Q = base.F64_convert_i32_u(l1)
	aM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	Fn1559(m, b+640, b+496, 92256, b+480, 1111616, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aR
	bK = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bK
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	aS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	Fn3806(m, b+640, b+464, 92304, 1111688)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto i
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(bL) == 0 {
		goto d
	}
i:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	Fn3806(m, b+640, b+448, 92344, 1111760)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	Fn3806(m, b+800, b+432, 92360, 1111832)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	Fn2475(m, b+784, b+416, b+400)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if af == 0 {
		goto j
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	Fn1559(m, b+768, b+384, 92336, b+368, 1111904, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	Fn3806(m, b+752, b+352, 3152, 1111976)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if ai != 32 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = i + j
	f = int64(*(*uint8)(unsafe.Add(a, uint32(k)+448)))
	R = *(*float64)(unsafe.Add(a, uint32(k)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	Fn1899(m, b+640, b+256, b+240, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = j
l:
	E = 37
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = Q
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	Fn2464(m, b+640, b+208, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn3806(m, b+704, b+160, 3152, 1112048)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ao == 0 {
		goto m
	}
	G = 4680833754942406656
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	bk = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn1559(m, b+640, b+144, 88696, b+128, 1112120, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	Fn3806(m, b+688, b+112, 3152, 1112192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ar == 0 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn1559(m, b+672, b+96, 88744, b+80, 1112264, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	bN = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bN
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	bs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	Fn3806(m, b+640, b+64, 88696, 1112336)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bt
	if base.I32_wrap_i64(J) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	bO = *(*float64)(unsafe.Add(a, uint32(b)+832))
	p = base.I32_trunc_sat_f64_u(bO)
	if p != 0 {
		goto o
	}
	T = float64(1)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = T
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = Q
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	bP = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bP
	if K == 0 {
		goto q
	}
	L = 4680833754942406656
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn1559(m, b+640, b+48, 88696, b+32, 1112408, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bx
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	bQ = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bQ
	if O == 0 {
		goto r
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	Fn1559(m, b+640, b+16, 88744, b, 1112480, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto s
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
t:
	m.G0 = b + 2928
	return
a:
	return
r:
	Fn3694(m, 42, 85048)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3694(m, 42, 85048)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 85048)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 85048)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3694(m, 42, 85048)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3694(m, 42, 85048)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3694(m, 42, 85048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	Fn3806(m, b+720, b+336, 47120, 1670624)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = D
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = i + l
	S = *(*float64)(unsafe.Add(a, uint32(n)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = S
	g = int64(*(*uint8)(unsafe.Add(a, uint32(n)+448)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	Fn2469(m, b+640, b+320, b+304, b+288, b+272)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = l
	goto l
o:
	T = float64(0)
	goto p
s:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto t
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bt, b, bu, bv, bw, bx, by, bz, bA, V, W, u, bB, X, Y, Z int32
	var bC, bD, aa, ab, ac, bE, bF, bG, ad, ae, af, bH, bI, ag, ah, bJ int32
	var ai, aj, ak, bK, al, bL, bM, am, an, bN, ao, ap, aq, v, bO, ar int32
	var as, bP, bQ, at, au, bR, av, aw, bS, ax, ay, bT, az, aA, bU, aB int32
	var aC, aD, bV, aE, aF, aG, aH, aI, w int32
	var bW, bX, q, aJ, bY, bZ, aK, b0, b1, x, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, y, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, aL, cp, z, cq, cr, cs, ct, cu, cv, cw, cx, aM, cy, aN int64
	var aO, aP, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, A int64
	var r, aQ, aR, B, cS, cT, c, aS, C, aT, k, aU, D, aV, cU, d float64
	var aW, E, aX, F, aY, l, aZ, G, a0, cV, e, a1, H, a2, n, a3 float64
	var I, a4, J, a5, cW, f, a6, K, a7, o, a8, L, a9, cX, ba, bb float64
	var bc, cY, g, bd, N, be, cZ, h, bf, O, bg, c0, c1, i, bh, P float64
	var bi, bj, s, bk, Q, bl, c2, c3, j, bm, R, bn, bo, t, bp, S float64
	var bq, p, br, T, bs, c4, U float64
	bt = m.G0
	b = bt - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bu-(b+528)) < 131073 {
		goto g
	}
	Fn1427(m, b+528)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
g:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bX
	Fn3806(m, b+2576, b+416, 141608, 1169072)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	r = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = r
	aJ = 1
	aQ = float64(0)
	if q != aJ {
		goto k
	}
	if base.F64_eq(r, float64(0)) != 0 {
		A = aJ
		U = aQ
		goto h
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	Fn3806(m, b+2576, b+400, 148288, 1169144)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aR
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	Fn3806(m, b+2576, b+384, 148312, 1169216)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	B = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = B
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b3
	Fn3806(m, b+2576, b+368, 148328, 1169288)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b4
	*(*float64)(unsafe.Add(a, uint32(l2))) = cS
	if q == 1 {
		c = r
		goto l
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	Fn1523(m, b+2576, b+352)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	c = cT
l:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	u = W & 134217727
	if u == 0 {
		goto o
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	Fn1523(m, b+2576, b+336)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
q:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	Z = u & (Y ^ -1)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(Z)
	if Z == 0 {
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	Fn1093(m, b+496, b+320)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
b:
	aM = 1
	cy = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if cy != aM {
		goto s
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(cX, float64(0)) != 0 {
		A = aM
		U = aQ
		goto h
	}
s:
	ba = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN != 1 {
		goto t
	}
	if base.F64_eq(ba, float64(0)) != 0 {
		goto c
	}
t:
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aP != 1 {
		goto u
	}
	if aO != 1 {
		goto d
	}
	if base.F64_ne(bb, bc) != 0 {
		goto d
	}
c:
	w = b + 496
i:
	cR = *(*int64)(unsafe.Add(a, uint32(w)+8))
	c4 = *(*float64)(unsafe.Add(a, uint32(w)))
	A = cR
	U = c4
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2592
	return
a:
	return
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		V = 0
		goto v
	}
	aS = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aS)), c)
	if base.F64_lt(C, float64(0)) != 0 {
		goto w
	}
	aT = C
x:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
v:
	W = V
	goto n
w:
	aT = base.F64_add(C, aS)
	goto x
o:
	if q == 1 {
		e = r
		goto y
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	Fn1523(m, b+2576, b+224)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	e = cV
y:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
A:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = co
	Fn1523(m, b+448, b+208)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
C:
	ak = ah & (aj ^ -1)
	if ak == 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(ak)
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	cp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	Fn1093(m, b+496, b+192)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		X = 0
		goto E
	}
	aU = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aU)), k)
	if base.F64_lt(D, float64(0)) != 0 {
		goto F
	}
	aV = D
G:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
E:
	Y = X
	goto q
F:
	aV = base.F64_add(D, aU)
	goto G
r:
	if x == 1 {
		d = B
		goto H
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	Fn1523(m, b+2576, b+304)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	d = cU
H:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
J:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	ac = ab & u
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ac)
	if ac == 0 {
		goto K
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	Fn1093(m, b+496, b+288)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		aa = 0
		goto L
	}
	aW = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aW)), d)
	if base.F64_lt(E, float64(0)) != 0 {
		goto M
	}
	aX = E
N:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
L:
	ab = aa
	goto J
M:
	aX = base.F64_add(E, aW)
	goto N
K:
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = F
	if 1 < uint64(y+-1) {
		goto O
	}
	aY = float64(0)
	if base.F64_gt(F, aY)|base.F64_lt(F, aY) == 1 {
		goto b
	}
j:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	Fn1523(m, b+2576, b+256)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
Q:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	af = u & (ae ^ -1)
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(af)
	if af == 0 {
		goto b
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	Fn1093(m, b+496, b+240)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
O:
	if y == 0 {
		goto j
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	bF = Fn3680(m, b+272)
	a = m.M
	if bF != 0 {
		goto b
	}
	goto j
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ad = 0
		goto R
	}
	aZ = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aZ)), l)
	if base.F64_lt(G, float64(0)) != 0 {
		goto S
	}
	a0 = G
T:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
R:
	ae = ad
	goto Q
S:
	a0 = base.F64_add(G, aZ)
	goto T
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ag = 0
		goto U
	}
	a1 = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), a1)), e)
	if base.F64_lt(H, float64(0)) != 0 {
		goto V
	}
	a2 = H
W:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
U:
	ah = ag
	goto A
V:
	a2 = base.F64_add(H, a1)
	goto W
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ai = 0
		goto X
	}
	a3 = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a3)), n)
	if base.F64_lt(I, float64(0)) != 0 {
		goto Y
	}
	a4 = I
Z:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
X:
	aj = ai
	goto C
Y:
	a4 = base.F64_add(I, a3)
	goto Z
D:
	al = b + 464
	if x != 1 {
		v = al
		goto e
	}
	if base.F64_ne(B, float64(0)) != 0 {
		v = al
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = J
	if 1 < uint64(z+-1) {
		goto aa
	}
	a5 = float64(0)
	if base.F64_gt(J, a5)|base.F64_lt(J, a5) != 1 {
		goto f
	}
	goto b
e:
	cw = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	Fn1093(m, b+496, b+128)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
f:
	if q == 1 {
		f = r
		goto ab
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	Fn1523(m, b+2576, b+160)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	f = cW
ab:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
ad:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	Fn1523(m, b+448, b+144)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
af:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	aq = an & (ap ^ -1)
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(aq)
	if aq == 0 {
		goto b
	}
	v = l4
	goto e
aa:
	if z == 0 {
		goto f
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	bL = Fn3680(m, b+176)
	a = m.M
	if bL != 0 {
		goto b
	}
	goto f
ac:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		am = 0
		goto ag
	}
	a6 = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a6)), f)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ah
	}
	a7 = K
ai:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
ag:
	an = am
	goto ad
ah:
	a7 = base.F64_add(K, a6)
	goto ai
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ao = 0
		goto aj
	}
	a8 = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a8)), o)
	if base.F64_lt(L, float64(0)) != 0 {
		goto ak
	}
	a9 = L
al:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
aj:
	ap = ao
	goto af
ak:
	a9 = base.F64_add(L, a8)
	goto al
d:
	if aN == 1 {
		g = ba
		goto am
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	Fn1523(m, b+2576, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	g = cY
am:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ao:
	if aK == 1 {
		h = aR
		goto ap
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	Fn1523(m, b+448, b+64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = cZ
ap:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
ar:
	if aw&au != 0 {
		goto c
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if cH != 1 {
		goto as
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = c0
at:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
av:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	Fn1523(m, b+448, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+448))
	s = base.F64_neg(bj)
	if base.F64_lt(base.F64_abs(bj), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ax:
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cM != 1 {
		goto ay
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = c2
az:
	aB = aA & ay
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aB:
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cQ
	Fn1523(m, b+448, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+448))
	t = base.F64_neg(bo)
	if base.F64_lt(base.F64_abs(bo), float64(9.223372036854776e+18)) == 0 {
		goto aC
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aD:
	aG = aF & aD
	p = base.F64_convert_i32_s(aG)
	if base.F64_ge(base.F64_convert_i32_s(aB), p) != 0 {
		w = l3
		goto i
	}
	if aB != 32 {
		goto c
	}
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) != 0 {
		aI = aG
		goto aE
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aH = 0
		goto aF
	}
	br = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), br)), p)
	if base.F64_lt(T, float64(0)) != 0 {
		goto aG
	}
	bs = T
aH:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bs))
aF:
	aI = aH
aE:
	if aI&4194048 != 0 {
		w = l3
		goto i
	}
	goto c
u:
	ar = base.I32_wrap_i64(aO)
	as = base.I32_wrap_i64(aP)
	if as&-129 != 67 {
		goto aI
	}
	if ar&-129 == 67 {
		goto aJ
	}
aI:
	if as != ar {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bb) != base.I32_trunc_sat_f64_u(bc) {
		goto d
	}
	goto c
aJ:
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	bP = Fn3787(m, b+112, b+96)
	a = m.M
	if bP != 0 {
		goto c
	}
	goto d
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		at = 0
		goto aK
	}
	bd = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bd)), g)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aL
	}
	be = N
aM:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
aK:
	au = at
	goto ao
aL:
	be = base.F64_add(N, bd)
	goto aM
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		av = 0
		goto aN
	}
	bf = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bf)), h)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aO
	}
	bg = O
aP:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
aN:
	aw = av
	goto ar
aO:
	bg = base.F64_add(O, bf)
	goto aP
as:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ
	Fn1523(m, b+2576, b+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	i = c1
	goto at
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ax = 0
		goto aQ
	}
	bh = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bh)), i)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aR
	}
	bi = P
aS:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
aQ:
	ay = ax
	goto av
aR:
	bi = base.F64_add(P, bh)
	goto aS
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		az = 0
		goto aT
	}
	bk = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), bk)), s)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aU
	}
	bl = Q
aV:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
aT:
	aA = az
	goto ax
aU:
	bl = base.F64_add(Q, bk)
	goto aV
ay:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cO
	Fn1523(m, b+2576, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	j = c3
	goto az
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aC = 0
		goto aW
	}
	bm = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bm)), j)
	if base.F64_lt(R, float64(0)) != 0 {
		goto aX
	}
	bn = R
aY:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
aW:
	aD = aC
	goto aB
aX:
	bn = base.F64_add(R, bm)
	goto aY
aC:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aE = 0
		goto aZ
	}
	bp = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), bp)), t)
	if base.F64_lt(S, float64(0)) != 0 {
		goto a0
	}
	bq = S
a1:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
aZ:
	aF = aE
	goto aD
a0:
	bq = base.F64_add(S, bp)
	goto a1
aG:
	bs = base.F64_add(T, br)
	goto aH
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var Z, a, aa, ab, ac, ad, l, f, n, ae, af, ag, ah, ai, aj, ak int32
	var al, g, am, an, h, ao, ap, i, aq, ar, j, as, at, au, av, aw int32
	var ax int32
	var e, ay, az, o, aA, aB, aC, aD, p, q, r, aE, aF, s, t, u int64
	var v, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, w, x, y int64
	var z, A, B, aS, aT, aU, aV, aW, aX, C, D, aY, aZ, E, a0, a1 int64
	var F, a2, a3, G, H, a4, a5, a6, a7, a8, a9, I, J, ba, bb, bc int64
	var bd, be, bf, K, L, bg, bh, N, bi, O, P, bj, bk, bl, bm, bn int64
	var bo, Q, R, bp, bq, S, T, c, br, bs, d, U, V, bt, bu int64
	var k, W, X, Y, bv, bw, bx, by float64
	Z = m.G0
	a = Z - 3120
	m.G0 = a
	if 33030144 <= uint32(a+1056) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aa-(a+1056)) < 131073 {
		goto h
	}
	Fn1427(m, a+1056)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
	ay = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = az
	Fn3806(m, a+1040, a+640, 86176, 1383848)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 37
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	l = ad + l1
	k = *(*float64)(unsafe.Add(b, uint32(l)+uint32(_consts[21])))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = k
	W = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	o = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if o != 1 {
		goto k
	}
	if f != 1 {
		goto b
	}
	if base.F64_eq(W, k) != 0 {
		goto c
	}
b:
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = p
	q = 4679905767128563712
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	Fn1927(m, a+864, a+512)
	b = m.M
	r = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if 1 < uint64(r+-1) {
		goto l
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+864))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto i
	}
j:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aN
	Fn2475(m, a+1024, a+416, a+400)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
m:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aP
	aj = Fn3786(m, a+384, 88832, 15)
	b = m.M
	if aj == 0 {
		goto n
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aR
	Fn2040(m, a+3104, a+368)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = x
	y = 4680844200302870528
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = w
	Fn1660(m, a+1008, a+352, a+336)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+1016))
	if g < 6 {
		goto d
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bv) == 0) != 0 {
		goto d
	}
	if g|128 == 195 {
		goto d
	}
	A = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = B
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = B
	Fn1765(m, a+3104, a+320, a+304)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aV
o:
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = C
	D = 4680842551035428864
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	aY = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aZ
	Fn1710(m, a+976, a+288, a+272)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+984))
	if h < 6 {
		goto e
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+976))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bw) == 0) != 0 {
		goto e
	}
	if h|128 == 195 {
		goto e
	}
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = E
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a1
	F = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	Fn1765(m, a+960, a+256, a+240)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
p:
	G = 4680844750058684416
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = H
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	Fn1710(m, a+3104, a+224, a+208)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a7
q:
	i = *(*int32)(unsafe.Add(b, uint32(a)+1048))
	if i < 6 {
		goto f
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bx) == 0) != 0 {
		goto f
	}
	if i|128 == 195 {
		goto f
	}
	I = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = J
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = J
	Fn1765(m, a+3104, a+192, a+176)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bd
r:
	K = 4680837053477289984
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bh
	Fn1710(m, a+3104, a+160, a+144)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = N
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bi
	j = base.I32_wrap_i64(N)
	if j < 6 {
		goto g
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(by) == 0) != 0 {
		goto g
	}
	if j|128 == 195 {
		goto g
	}
	O = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = P
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Fn1765(m, a+3104, a+128, a+112)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bm
s:
	Q = 4680845299814498304
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = R
	bp = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn1710(m, a+3104, a+96, a+80)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = T
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn1509(m, a+704, a+64, a+48, a+32, a+16)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a))) = bs
	Fn3692(m, a)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = d
	U = 4685605360529047552
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	Fn1509(m, a+944, a+592, a+576, a+560, a+544)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bu
	Fn3692(m, a+528)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = base.I32_wrap_i64(o)
	if n&-129 != 67 {
		goto t
	}
	if f&127 == 67 {
		goto u
	}
t:
	if n != f {
		goto b
	}
	if base.I32_trunc_sat_f64_u(W) != base.I32_trunc_sat_f64_u(k) {
		goto b
	}
	goto c
u:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aD
	ae = Fn3787(m, a+624, a+608)
	b = m.M
	if ae != 0 {
		goto c
	}
	goto b
i:
	s = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	Fn3806(m, a+992, a+480, 84024, 1383920)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = v
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aJ
	Fn2464(m, a+1024, a+464, a+448, a+432)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto m
l:
	if r == 0 {
		goto j
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aF
	af = Fn3680(m, a+496)
	b = m.M
	if af == 0 {
		goto j
	}
	goto i
n:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a9
	goto q
d:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aX
	goto o
e:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a3
	goto p
f:
	be = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bf
	goto r
g:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bo
	goto s
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var an, b, ao, ap, J, K, w, q, aq, ar, as, at, g, au, L, av int32
	var N, aw, x, ax, ay, y, z, A, az, d, h, j, O, P, r, Q int32
	var aA, R, p, aB, k, B, S, s, T, aC, U, t, aD, V, W, u int32
	var X, aE, aF, aG, aH, aI, aJ, aK, aL, Y, aM, aN, l, aO, Z, aP int32
	var aQ, aa, aR, aS, aT, aU, aV, aW, aX, aY, aZ, ab, a0, ac, a1, a2 int32
	var a3, C, D, E int32
	var n, ad, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var e, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, i, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, v, ae, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, F, af, o, ag, ah, bR, bS, bT, bU int64
	var bV, bW, bX, bY, ai, bZ, b0, b1, b2, b3, b4, aj, c, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, f, G, H, I, ci, ak, cj, al, am, ck float64
	an = m.G0
	b = an - 3040
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+960)) < 131073 {
		goto j
	}
	Fn1427(m, b+960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
	J = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[9]))))
	w = J * 12
	q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	if uint32(aq) <= uint32(q) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))) = q + K
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	as = 37
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(q)>>4)))) = uint8(as)
	g = q
q:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(au+g))) = l2
	L = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	N = av + g + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(L)
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aw+g)+4)) = 1
	ad = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	x = base.I32_wrap_i64(ad)
	if x != 33 {
		goto r
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a5
	Fn1896(m, b+896, b+688)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a7
	ax = Fn3786(m, b+672, 26712, 6)
	a = m.M
	if ax != 0 {
		goto k
	}
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		goto s
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	y = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto l
	}
	if z&2147483519 == 67 {
		goto l
	}
	ch = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ch) != 0) != 0 {
		A = y
		goto t
	}
l:
	A = b
t:
	bc = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
e:
	m.G0 = b + 3040
	return
a:
	return
p:
	at = Fn3696(m, K, 37)
	a = m.M
	g = at
	goto q
m:
	bg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	Fn3806(m, b+3024, b+656, 86176, 1385216)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	h = d + g
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(d+j)))
	P = d + O
	G = *(*float64)(unsafe.Add(a, uint32(P)+1672))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1680)))
	e = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = G
	if e != 1 {
		goto u
	}
	if r != 1 {
		p = j
		goto f
	}
	if base.F64_eq(f, G) != 0 {
		l = j
		goto c
	}
	p = j
f:
	aB = *(*int32)(unsafe.Add(a, uint32(d+p)))
	k = p
	B = aB
v:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(k)
	S = d + B
	H = *(*float64)(unsafe.Add(a, uint32(S)+376))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(S)+384)))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	if e != 1 {
		goto w
	}
	if s != 1 {
		t = k
		goto g
	}
	if base.F64_eq(f, H) != 0 {
		l = k
		goto c
	}
	t = k
g:
	aD = *(*int32)(unsafe.Add(a, uint32(d+t)))
	V = aD
x:
	W = d + V
	I = *(*float64)(unsafe.Add(a, uint32(W)+472))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(W)+480)))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	if e != 1 {
		goto y
	}
	if u != 1 {
		goto b
	}
	if base.F64_eq(f, I) != 0 {
		goto h
	}
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 0 {
		goto z
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	C = b + 48
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto n
	}
	if D&2147483519 == 67 {
		goto n
	}
	ck = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ck) != 0) != 0 {
		E = C
		goto A
	}
n:
	E = b + 32
A:
	cc = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto e
k:
	if ad&4294967295 != 7 {
		goto m
	}
	cg = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(cg) != 0 {
		goto m
	}
	goto d
r:
	if uint32(x&-5) < 3 {
		goto d
	}
	if x&-129 == 67 {
		goto d
	}
	goto k
s:
	be = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto e
c:
	aO = *(*int32)(unsafe.Add(a, uint32(d+l)))
	Z = d + aO
	ci = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ci
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	bI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	Fn3633(m, b+3024, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bQ
	Fn3806(m, b+3024, b+496, 87736, 1385288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	F = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ak
	aa = base.I32_wrap_i64(F)
	if uint32(aa) < 3 {
		goto B
	}
	Fn3723(m, g)
	a = m.M
B:
	if aa&-129 != 67 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if aR != 7 {
		goto o
	}
	cj = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(cj) != 0 {
		goto o
	}
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = o
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = o
	ah = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	Fn2095(m, l8, b+288, b+272, b+256)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bU
	Fn2096(m, b+3024, b+240, b+224)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
u:
	Q = base.I32_wrap_i64(e)
	if Q&-129 != 67 {
		goto C
	}
	if r&127 == 67 {
		goto D
	}
C:
	if Q != r {
		k = j
		B = O
		goto v
	}
	if base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(G) {
		p = j
		goto f
	}
	l = j
	goto c
D:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	aA = Fn3787(m, b+640, b+624)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if aA != 0 {
		l = R
		goto c
	}
	p = R
	goto f
w:
	T = base.I32_wrap_i64(e)
	if T&-129 != 67 {
		goto E
	}
	if s&127 == 67 {
		goto F
	}
E:
	if T != s {
		V = B
		goto x
	}
	if base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(H) {
		l = k
		goto c
	}
	t = k
	goto g
F:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	aC = Fn3787(m, b+608, b+592)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC != 0 {
		l = U
		goto c
	}
	t = U
	goto g
h:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+aF)))
	bu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	Fn1286(m, b+3024, aG, b+176)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(l7))) = bx
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	aK = Fn3674(m, aI, 6)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aK + aL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Y))) = aJ + 556
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	by = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	Fn1289(m, b+3024, b+160, aM, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
y:
	X = base.I32_wrap_i64(e)
	if X&-129 != 67 {
		goto G
	}
	if u&127 == 67 {
		goto H
	}
G:
	if X != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(I) {
		goto h
	}
	goto b
H:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	aE = Fn3787(m, b+208, b+192)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto h
o:
	bV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bY
	Fn2483(m, b+816, b+480, b+464)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(ai+-1) {
		goto I
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+816))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto i
	}
J:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = Fn3674(m, aY, 6)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = ab + a0
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ac))) = aZ + 557
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ab)
	a1 = *(*int32)(unsafe.Add(a, uint32(d+aX)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	Fn488(m, b+3024, a1, b+432, b+416, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
i:
	b1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b4
	Fn2492(m, b+3024, b+320, b+304)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
I:
	if ai == 0 {
		goto i
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	aV = Fn3680(m, b+448)
	a = m.M
	if aV != 0 {
		goto J
	}
	goto i
z:
	ce = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto e
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, b, au, av, l, aw, ax, ay, az, aA, w, x, r, n, aB, aC int32
	var aD, aE, i, aF, y, o, z, aG, aH, aI, A, d, aJ, B, aK, C int32
	var D, E, aL, F, G, aM, aN, aO, aP, aQ, aR, H, I, J, s, p int32
	var aS, aT, aU, j, q, K, aV, aW int32
	var c, L, aX, aY, aZ, a0, a1, a2, N, O, a3, a4, g, a5, a6, a7 int64
	var e, P, Q, a8, a9, ba, bb, bc, bd, be, R, bf, bg, bh, bi, S int64
	var T, bj, U, bk, V, bl, bm, bn, bo, bp, W, bq, br, X, bs, bt int64
	var bu, bv, Y, Z, aa, bw, bx, by, bz, bA, bB, bC, bD, bE, ab, ac int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ad, ae int64
	var af, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, ag int64
	var b4, b5, f, ah, b6, ai, b7, t, aj, k, ak, u, al, b8, h, am float64
	var v, an, b9, ca, cb, ao, ap, cc, aq, ar, as float64
	at = m.G0
	b = at - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+864)) < 131073 {
		goto c
	}
	Fn1427(m, b+864)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	c = 0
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
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l = base.I32_wrap_i64(L)
	if l != 33 {
		goto l
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	Fn1896(m, b+720, b+576)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	aw = Fn3786(m, b+560, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	if aw == 0 {
		goto d
	}
e:
	ah = *(*float64)(unsafe.Add(a, uint32(l4)))
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch aA {
	case 0:
		goto m
	default:
	case 7:
		goto n
	}
f:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	r = w * 12
	n = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	if uint32(aB) <= uint32(n) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))) = n + x
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = 72
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(n)>>4)))) = uint8(aD)
	i = n
p:
	aF = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	o = y + i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	z = i + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	base.MemoryFill(m, y+z, int32(0), int32(32))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	aG = 0
	Fn3768(m, i, aG, b+432)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(i)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	Fn2490(m, b+704, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+712))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	S = bi
	ai = b6
q:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(l4))) = ai
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	d = A + l1
	b7 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = b7
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	Fn3806(m, b+704, b+384, 123240, 1395368)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bk
	V = 37
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = t
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3360)))
	aj = *(*float64)(unsafe.Add(a, uint32(d)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = base.I64_extend_i32_u(B) & 255
	if U == 1 {
		C = b + 832
		goto r
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	Fn1523(m, b+704, b+368)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = b + 704
r:
	k = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
t:
	if B&255 == 1 {
		h = aj
		goto u
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	Fn1523(m, b+672, b+352)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	h = b8
u:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
w:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3424)))
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+3416))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	ca = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ca
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	cb = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cb
	if W != 6 {
		goto x
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	Fn1927(m, b+656, b+240)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(X+-1) {
		goto y
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto g
	}
h:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	I = 72
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[9]))))
	s = H * 12
	p = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	if uint32(aS) <= uint32(p) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = p + J
	aT = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(p)>>4)))) = uint8(I)
	j = p
A:
	q = A + j
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	Fn3768(m, j, K, b+112)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	Fn3768(m, j, 1, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(j)
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ae
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	bT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	bV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	Fn1776(m, b+784, b+80, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
B:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bX
C:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	aq = float64(2.72629764e+08)
	if base.F64_ne(b9, base.F64_convert_i32_s(G&E)) != 0 {
		goto D
	}
	ar = float64(4.194308e+06)
E:
	if aM&255 != 1 {
		goto F
	}
	as = ar
G:
	Fn1345(m, b+704, l1, as, b+32, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
		*(*int64)(unsafe.Add(a, uint32(l0))) = ag
		m.G0 = b + 2912
		return
	}
a:
	return
d:
	a1 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a2
	Fn3806(m, b+832, b+544, 84560, 1395224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	Fn3806(m, b+800, b+528, 84576, 1395296)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a4
	if L&4294967295 != 7 {
		goto i
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(b4) != 0 {
		goto i
	}
	e = 195
	f = float64(552)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	P = 4685693871215083520
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	Fn2469(m, b+704, b+496, b+480, b+464, b+448)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	if l == 6 {
		goto e
	}
	goto d
i:
	g = 195
	switch l {
	case 0:
		goto H
	case 1:
		e = g
		f = float64(216)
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
		goto j
	default:
	}
	if l == 195 {
		goto j
	}
J:
	e = g
	f = float64(26712)
	goto b
j:
	e = g
	f = float64(2856)
	goto b
M:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	Fn1896(m, b+704, b+512)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	e = a7
	f = b5
	goto b
K:
	e = g
	f = float64(84144)
	goto b
L:
	e = g
	f = float64(26696)
	goto b
H:
	e = g
	f = float64(536)
	goto b
I:
	e = g
	f = float64(84128)
	goto b
k:
	S = 7
	ai = float64(0)
	goto q
m:
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto k
	}
	goto f
n:
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto f
	}
	goto k
o:
	aE = Fn3696(m, x, 72)
	a = m.M
	i = aE
	goto p
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		D = 0
		goto N
	}
	ak = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ak)), k)
	if base.F64_lt(u, float64(0)) != 0 {
		goto O
	}
	al = u
P:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
N:
	E = D
	goto t
O:
	al = base.F64_add(u, ak)
	goto P
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		F = 0
		goto Q
	}
	am = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), am)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto R
	}
	an = v
S:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
Q:
	G = F
	goto w
R:
	an = base.F64_add(v, am)
	goto S
x:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	Fn3806(m, b+736, b+336, 86128, 1689200)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	bF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	Fn3633(m, b+704, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bO
	goto C
g:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	Fn3806(m, b+704, b+208, 86128, 1395728)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cc
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	bw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	Fn3633(m, b+784, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto B
y:
	if X == 0 {
		goto h
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	aN = Fn3680(m, b+224)
	a = m.M
	if aN == 0 {
		goto h
	}
	goto g
z:
	aU = Fn3696(m, J, I)
	a = m.M
	j = aU
	goto A
D:
	ar = aq
	goto E
F:
	as = aq
	goto G
}
func Fn1429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, v, ag, ah, ai, w, o, aj, x, ak, y, al, am int32
	var an, z, ao, ap, aq, ar, A, as, B, C, D, E, p, h, at, au int32
	var av, g, i, F, aw, ax, ay, G, q, H, az, aA, aB, aC, aD, I int32
	var aE, aF, aG, J, aH, aI, aJ, aK, aL, aM, K, aN, aO, aP, aQ, aR int32
	var aS, aT, L, r, aU, aV, N, aW, O, aX, aY, P int32
	var j, f, Q, aZ, a0, a1, c, a2, a3, a4, a5, a6, R, a7, a8, a9 int64
	var ba, bb, bc, d, S, bd, be, bf, k, bg, bh, bi, bj, T, U, V int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, s, l, bv, bw, bx int64
	var by, bz, n, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, W, bK, bL int64
	var bM, bN, bO, X int64
	var bP, e, bQ, bR, bS, bT, bU, Y, Z, t, bV, bW, bX, bY, bZ, u float64
	var b0, aa, ab, ac, b1 float64
	ad = m.G0
	b = ad - 4800
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ae-(b+704)) < 131073 {
		goto e
	}
	Fn1427(m, b+704)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	f = 195
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(Q)
	switch v {
	case 0:
		goto q
	case 1:
		e = float64(216)
		c = f
		goto b
	case 2:
		goto r
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 33:
		goto v
	case 67:
		goto f
	default:
	}
	if v == 195 {
		goto f
	}
s:
	e = float64(26712)
	c = f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	ag = Fn3786(m, b+496, 2856, 6)
	a = m.M
	if ag == 0 {
		goto w
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+2752) {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+2752)) < 131073 {
		goto g
	}
	Fn1427(m, b+2752)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	w = 4
	o = base.I32_trunc_sat_f64_u(bQ) << (uint(w) % 32)
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aj + base.I32_trunc_sat_f64_u(bR)
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))) = ak
	if Q&4294967295 == 195 {
		goto x
	}
	y = 5
y:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))) = y
	*(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[35]))) = base.F64_convert_i32_u(x + 4)
c:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 4800
	return
a:
	return
f:
	e = float64(2856)
	c = f
	goto b
v:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	Fn1896(m, b+2752, b+512)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	e = bP
	c = a1
	goto b
t:
	e = float64(81256)
	c = f
	goto b
u:
	e = float64(81240)
	c = f
	goto b
q:
	e = float64(536)
	c = f
	goto b
r:
	e = float64(81224)
	c = f
	goto b
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	al = Fn3786(m, b+480, 216, 6)
	a = m.M
	if al == 0 {
		goto z
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+2752) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+2752)) < 131073 {
		goto h
	}
	Fn1427(m, b+2752)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	z = base.I32_trunc_sat_f64_u(bS) << 4
	*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = 3
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[35]))) = bT
	goto c
x:
	y = w
	goto y
z:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	ao = Fn3786(m, b+464, 81224, 7)
	a = m.M
	if ao == 0 {
		goto A
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(R+-1) {
		goto B
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto d
	}
	t = float64(1)
i:
	if 33030144 <= uint32(b+2752) {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+2752)) < 131073 {
		goto j
	}
	Fn1427(m, b+2752)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
j:
	A = base.I32_trunc_sat_f64_u(bU) << 4
	*(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[34]))) = 2
	*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[35]))) = t
	goto c
A:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	as = Fn3786(m, b+432, 81272, 6)
	a = m.M
	if as == 0 {
		goto C
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[9]))))
	p = C * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	if uint32(at) <= uint32(h) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))) = h + E
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(D)
	g = h
E:
	i = B + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	Fn3768(m, g, F, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(g)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	Fn1657(m, b+2752, b+400, b+384, b+368, b+352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if 33030144 <= uint32(b+2752) {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+2752)) < 131073 {
		goto k
	}
	Fn1427(m, b+2752)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	G = 4
	q = base.I32_trunc_sat_f64_u(bV) << (uint(G) % 32)
	H = B + base.I32_trunc_sat_f64_u(bW)
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33]))) = az
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = base.F64_convert_i32_u(H + G)
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34]))) = 11
	goto c
d:
	t = float64(0)
	goto i
B:
	if R == 0 {
		goto d
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	ap = Fn3680(m, b+448)
	a = m.M
	if ap == 0 {
		goto d
	}
	t = float64(1)
	goto i
C:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	aA = Fn3804(m, b+336, b+320)
	a = m.M
	if aA != 0 {
		goto F
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	aB = Fn3786(m, b+304, 81256, 6)
	a = m.M
	if aB == 0 {
		goto G
	}
F:
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+2752)) < 131073 {
		goto l
	}
	Fn1427(m, b+2752)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
	I = base.I32_trunc_sat_f64_u(bX) << 4
	T = 0
	*(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[34]))) = T
	*(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[35]))) = T
	goto c
D:
	av = Fn3696(m, E, D)
	a = m.M
	g = av
	goto E
G:
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	aE = Fn3804(m, b+288, b+272)
	a = m.M
	if aE == 0 {
		goto H
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+2752)) < 131073 {
		goto m
	}
	Fn1427(m, b+2752)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
m:
	J = base.I32_trunc_sat_f64_u(bY) << 4
	*(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[34]))) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[35]))) = 0
	goto c
H:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	aH = 0
	bo = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	aI = Fn3804(m, b+256, b+240)
	a = m.M
	if aI == aH {
		goto I
	}
	u = float64(0)
	s = 1
J:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	bv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	aK = Fn3804(m, b+192, b+176)
	a = m.M
	if aK != 0 {
		goto K
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aL-(b+2752)) < 131073 {
		goto n
	}
	Fn1427(m, b+2752)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	K = base.I32_trunc_sat_f64_u(b0) << 4
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[34]))) = 6
	*(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[35]))) = u
	goto c
I:
	bq = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	Fn2481(m, b+2752, b+224, b+208)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	u = bZ
	s = bu
	goto J
K:
	bw = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn2481(m, b+656, b+160, b+144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	aO = Fn3804(m, b+128, b+112)
	a = m.M
	if aO != 0 {
		goto L
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	Fn1430(m, b+528, b+96)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	aQ = Fn3804(m, b+80, b+64)
	a = m.M
	if aQ != 0 {
		goto M
	}
L:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	aR = Fn3825(m, b+48)
	a = m.M
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	aa = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aa
	bK = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	Fn2484(m, b+2752, b+32, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ac = aa
N:
	b1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aX-(b+2752)) < 131073 {
		goto o
	}
	Fn1427(m, b+2752)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
o:
	P = base.I32_trunc_sat_f64_u(b1) << 4
	*(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[34]))) = 8
	*(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[35]))) = ac
	goto c
M:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aT = *(*int32)(unsafe.Add(a, _consts[42]))
	L = aT + base.I32_trunc_sat_f64_u(ab)<<2
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	if r < 1 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, _consts[43]))
	if r == aU {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, _consts[44]))
	N = aV + r<<2
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	O = -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + O
	*(*int32)(unsafe.Add(a, uint32(L))) = O
p:
	ac = ab
	goto N
}
func Fn1457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, u, X, Y, Z, aa, ab, ac, ad, ae, v, af, ag int32
	var w, j, k, x, y, o, z, i, A, p, ah, ai, B, aj, ak, C int32
	var e, al, am, an, D, ao, ap, aq, ar, as, at, au, E, F, av, aw int32
	var ax, G, ay, az, aA int32
	var c, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, H, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, f, aZ, q, I, a0, a1 int64
	var g, J, a2, a3, a4, a5, a6, a7, h, a8, r, K, a9, ba, s, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, L, l, bQ, bR, bS, bT, bU, n int64
	var bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var N, O, b3, P, b4, b5, Q, b6, d, b7, b8, R, b9, t, ca, S float64
	var T float64
	_, _ = av, aw
	U = m.G0
	b = U - 4944
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+832)) < 131073 {
		goto g
	}
	Fn1427(m, b+832)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	c = 0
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
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u != 5 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn1778(m, b+2896, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4944
	return
a:
	return
p:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	Fn1441(m, b+2896, b+624, b+608)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(H+-1) {
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto h
	}
i:
	Fn1511(m, b+800, 2)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aY
	w = Fn3774(m, 81360)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	P = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = P
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x < 1 {
		goto r
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = base.I32_trunc_sat_f64_u(b4)
	o = j + y
	z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	i = 0
	A = x
	p = j
s:
	if uint32(A) <= uint32(i) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ah) <= uint32(i) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+ai)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	g = 1
	d = base.F64_reinterpret_i64(f)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	Fn1878(m, b+2896, b+480, b+464)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_eq(b7, float64(0)) != 0 {
		goto k
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a7
	if z != 72 {
		goto u
	}
	if g != 1 {
		goto e
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	e = base.I32_trunc_sat_f64_u(d)
v:
	if 2147483646 < uint32(e) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(al) <= uint32(e) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(am) <= uint32(e) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+an+e<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto w
	}
	s = 1
	t = base.F64_reinterpret_i64(h)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = t
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if as != 1 {
		goto x
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bw
	Fn1764(m, b+2896, b+288, b+272, b+256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	E = i + 1
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if E < F {
		i = E
		A = F
		p = p + 8
		goto s
	}
r:
	av = 8
	bD = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bD
	aw = 0
	bE = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	Fn1759(m, b+2896, b+240, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bL
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ca
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G != 33 {
		goto y
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	Fn1896(m, b+672, b+208)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	ay = Fn3786(m, b+192, 81240, 8)
	a = m.M
	T = base.F64_convert_i32_s(ay)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = T
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	bU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	Fn2469(m, b+736, b+176, b+160, b+144, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	Fn3633(m, b+2896, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
h:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	Fn1778(m, b+2896, b+576, b+560, b+544)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if u&-129 != 67 {
		goto d
	}
	if 33030144 <= uint32(b+2896) {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+2896)) < 131073 {
		goto o
	}
	Fn1427(m, b+2896)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	Fn1759(m, b+2880, b+528, b+512)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[51]))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	v = ae + base.I32_trunc_sat_f64_u(b3)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ag = af | 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ag)
	goto d
q:
	if H == 0 {
		goto i
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	Z = Fn3680(m, b+592)
	a = m.M
	if Z == 0 {
		goto i
	}
	goto h
b:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = P
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	Fn2157(m, b+2896, b+496, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	g = a1
	d = b6
	goto j
t:
	if f&4398046511104 == 0 {
		goto A
	}
	B = b + 2896
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	q = aZ
	Q = b5
B:
	if base.I32_wrap_i64(q) != 0 {
		g = q
		d = Q
		goto j
	}
	goto b
A:
	q = int64(uint64(f)>>43) & 255
	Q = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto B
e:
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	Fn2471(m, b+2896, b+416, b+400)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bq
	goto f
u:
	if z&-129 != 67 {
		goto e
	}
	if g != 1 {
		goto e
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	Fn1679(m, b+2896, b+448, b+432)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bk
	goto f
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto C
	}
	C = 0
D:
	e = C
	goto v
C:
	C = -1
	goto D
m:
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	Fn2471(m, b+720, b+384, b+368)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(y)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	Fn2157(m, b+2896, b+352, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	s = ba
	t = b9
	goto n
w:
	if h&4398046511104 == 0 {
		goto E
	}
	D = b + 2896
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	r = a8
	R = b8
F:
	if base.I32_wrap_i64(r) != 0 {
		s = r
		t = R
		goto n
	}
	goto c
E:
	r = int64(uint64(h)>>43) & 255
	R = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto F
x:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bC
	Fn1764(m, b+2896, b+336, b+320, b+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto k
y:
	if G == 6 {
		goto G
	}
	S = float64(0)
H:
	T = S
	goto z
G:
	S = float64(1)
	goto H
}
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, o, p, e, q, L, g, r, N, O, s, P, Q, R, t int32
	var u, S, T, v, h, i, c, w, U, V, x, W, y, X, z, A int32
	var B, Y, Z, C, D, j, E, F, aa, k, ab, ac, ad, ae, af int32
	var ag, ah, l, ai, f float64
	var n, G, H, aj, ak, al, d, am, an, ao, ap, I, J, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA int64
	_, _, _, _, _ = R, T, U, ac, ae
	K = m.G0
	b = K - 256
	m.G0 = b
	o = -1
	p = 0
j:
	if o == 1 {
		B = p
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 6 {
		goto d
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = 0
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == q) == q {
		goto k
	}
d:
	Fn3694(m, 42, 51136)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 256
	return
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = af + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = ad + -1
	goto b
a:
	Z = int32(m.ExcTag)
	aA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if B != 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn1778(m, b+160, b+40, b+24, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
k:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g&-129 == 67 {
		goto e
	}
	if g < 6 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ah) == r) == r {
		goto q
	}
e:
	Fn3694(m, 42, 51168)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
q:
	if e != 33 {
		goto r
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(n) != 7 {
		f = l
		d = n
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		f = l
		d = n
		goto f
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn1765(m, b+208, b+136, b+120)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+208))
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	f = ai
	d = al
f:
	s = base.I32_wrap_i64(d)
	if s != 5 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn1894(m, l0, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
r:
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = u
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	if t < S {
		y = u
		goto h
	}
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[52]))
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	if v <= h {
		w = h
		goto t
	}
	i = h
u:
	if i != 0 {
		goto v
	}
	c = 8
w:
	if c < v {
		i = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = c
	w = c
t:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[54]))
	x = Fn1423(m, V, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[54])) = x
	if x != 0 {
		goto x
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = f
	if s&-129 == 67 {
		am = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn1506(m, b+176, b+104)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	X = *(*int32)(unsafe.Add(a, _consts[54]))
	z = X + y*164 + -164
	A = b + 156
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	B = 0
	goto c
x:
	W = *(*int32)(unsafe.Add(a, _consts[52]))
	y = W
	goto h
v:
	c = i << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = int32(aA)
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	E = b + 156
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F == 0 {
		goto i
	}
	if E == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == E {
		goto z
	}
	k = 0
A:
	if k != 0 {
		goto B
	}
	Fn21(m, j, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o = k
	p = D
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = F
	goto A
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aJ = Fn3801(m, b+432, b+416)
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
	cp = 4679810659372761088
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	cr = 4676700140977782784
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
	Fn1518(m, b+664, b+224, b+208, b+192, b+176)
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
	Fn1630(m, b+568, b+160, b+144)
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
	cR = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = p
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	Fn1759(m, b+520, b+96, b+80)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto s
	}
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = dY + -1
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
	f = Fn1892(m, b+32, b+16, d0)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(d3+f)+16)) = aB
	if f == d2 {
		goto j
	}
	d4 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b3 == d4 {
		goto j
	}
	b4 = int32(uint32(f) >> 4)
	if uint32(f) < uint32(b3) {
		goto aa
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[56]))
	b5 = int32(uint32(f) >> 5)
	b6 = d5 + b5&134217472 + b5&224
	e4 = *(*int64)(unsafe.Add(a, uint32(b6)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b6)+16))
	if e4&(int64(1)<<(uint(base.I64_extend_i32_u(b4))%64))&(e5^-1) == 0 {
		goto ab
	}
aa:
	d6 = *(*int32)(unsafe.Add(a, _consts[57]))
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(f)>>9)))) = uint8(d7)
ab:
	d8 = *(*int32)(unsafe.Add(a, _consts[12]))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+b4))))
	switch d9 + -246 {
	case 0, 2:
		goto j
	default:
	}
	Fn3719(m, f, 248)
	a = m.M
j:
	Fn3677(m, f)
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
	aQ = 47120
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	aR = Z + aQ
	if Z < 4 {
		aa = 374761393
		ab = aQ
		goto ad
	}
	aS = 374761393
	K = 47124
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
	bi = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[55]))
	if bA == dC {
		goto e
	}
	bB = int32(uint32(h) >> 4)
	if uint32(h) < uint32(bA) {
		goto ao
	}
	dD = *(*int32)(unsafe.Add(a, _consts[56]))
	bC = int32(uint32(h) >> 5)
	bD = dD + bC&134217472 + bC&224
	eH = *(*int64)(unsafe.Add(a, uint32(bD)))
	eI = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(bB))%64))&(eI^-1) == 0 {
		goto ap
	}
ao:
	dE = *(*int32)(unsafe.Add(a, _consts[57]))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(h)>>9)))) = uint8(dF)
ap:
	dG = *(*int32)(unsafe.Add(a, _consts[12]))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dG+bB))))
	if bE == 32 {
		goto e
	}
	if bE == 246 {
		goto e
	}
	Fn3719(m, h, 32)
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
	Fn2053(m, n+16, aq, n)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bT = *(*int32)(unsafe.Add(a, _consts[52]))
	bU = bT + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = bU
	dQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if bT < dQ {
		bY = bU
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = as
	dR = 0
	bV = *(*int32)(unsafe.Add(a, _consts[52]))
	at = *(*int32)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[53])) = A
	bW = A
ar:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[54]))
	bX = Fn1423(m, dT, bW*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[54])) = bX
	if bX != 0 {
		goto av
	}
	Fn2089(m)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bM = *(*int32)(unsafe.Add(a, _consts[55]))
	if bM == dK {
		goto f
	}
	bN = int32(uint32(i) >> 4)
	if uint32(i) < uint32(bM) {
		goto az
	}
	dL = *(*int32)(unsafe.Add(a, _consts[56]))
	bO = int32(uint32(i) >> 5)
	bP = dL + bO&134217472 + bO&224
	eQ = *(*int64)(unsafe.Add(a, uint32(bP)))
	eR = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if eQ&(int64(1)<<(uint(base.I64_extend_i32_u(bN))%64))&(eR^-1) == 0 {
		goto aA
	}
az:
	dM = *(*int32)(unsafe.Add(a, _consts[57]))
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(dM+int32(uint32(i)>>9)))) = uint8(dN)
aA:
	dO = *(*int32)(unsafe.Add(a, _consts[12]))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(dO+bN))))
	if bQ == 32 {
		goto f
	}
	if bQ == 246 {
		goto f
	}
	Fn3719(m, i, 32)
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
	Fn2053(m, o+16, ar, o)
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
	if a1 == 47120 {
		x = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cu
	cv = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	ex = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ct
	dg = Fn3787(m, b+320, b+304)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	if bh == 47120 {
		x = ak
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(al)+18)))
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
	cz = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cz
	eA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cx
	ds = Fn3787(m, b+352, b+336)
	a = m.M
	if ds != 0 {
		x = ak
		goto g
	}
aV:
	bf = w + 1
	goto aS
E:
	dj = Fn3683(m, E)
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
	if br == 47120 {
		l = c
		D = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bq+5))))
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cB
	cC = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = base.F64_convert_i32_s(br)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	eB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	dy = Fn3787(m, b+288, b+272)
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
	bn = Fn2050(m, bk, S, s)
	a = m.M
	if bn == 0 {
		e = c
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, _consts[59]))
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
	eG = Fn3797(m, F)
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
	eP = Fn3797(m, G)
	a = m.M
	az = eP
	goto A
ax:
	cN = 9221120237041090560
	goto ay
x:
	dV = *(*int32)(unsafe.Add(a, _consts[54]))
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
	dU = *(*int32)(unsafe.Add(a, _consts[52]))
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
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cb = *(*int32)(unsafe.Add(a, _consts[55]))
	if cb == ef {
		goto h
	}
	cc = int32(uint32(j) >> 4)
	if uint32(j) < uint32(cb) {
		goto a3
	}
	eg = *(*int32)(unsafe.Add(a, _consts[56]))
	cd = int32(uint32(j) >> 5)
	ce = eg + cd&134217472 + cd&224
	ff = *(*int64)(unsafe.Add(a, uint32(ce)))
	fg = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	if ff&(int64(1)<<(uint(base.I64_extend_i32_u(cc))%64))&(fg^-1) == 0 {
		goto a4
	}
a3:
	eh = *(*int32)(unsafe.Add(a, _consts[57]))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(j)>>9)))) = uint8(ei)
a4:
	ej = *(*int32)(unsafe.Add(a, _consts[12]))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ej+cc))))
	if cf == 32 {
		goto h
	}
	if cf == 246 {
		goto h
	}
	Fn3719(m, j, 32)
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
	Fn2053(m, q+16, av, q)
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
	eb = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = eb + -1
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = p
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e7
	e8 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e8
	e9 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e9
	Fn1630(m, b+488, b+128, b+112)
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
	e3 = Fn3797(m, H)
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
	fe = Fn3797(m, I)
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
	Fn21(m, aw, cj)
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
func Fn1694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cr, c, y, a7, z, a8, r, a9, ba, cs, bb, R, ct, S, T, bc int32
	var J, bd, be, K, af, cu, ag, ah, cv, bf, s, ai, cw, bg, bh, g int32
	var aj, t, bi, bj, bk, i, bl, bm, f, bn, bo, U, cx, A, L, cy int32
	var cz, cA, ak, cB, V, al, B, cC, cD, cE, cF, cG, am, cH, cI, cJ int32
	var cK, bp, W, an, C, cL, cM, cN, cO, cP, D, N, cQ, cR, cS, ao int32
	var cT, X, ap, E, cU, cV, cW, cX, cY, aq, cZ, c0, c1, c2, O, bq int32
	var Y, e, c3, P, c4, br, d, h, c5, c6, c7, c8, bs, c9, da, db int32
	var bt, bu, b, u, dc, dd, de, df, bv, dg, dh, di, bw, bx, Z, ar int32
	var by, dj, dk, bz, bA, dl, dm, bB, as, at, au, av, aw, bC, bD, ax int32
	var ay, bE, az, aa, aA, aB, aC, aD, aE, v, bF, bG, bH, j, bI, aF int32
	var dn, do, dp, dq, bJ, dr, aG, bK, bL, ds, dt, bM, bN, du, dv, bO int32
	var aH, aI, aJ, aK, aL, bP, bQ, aM, aN, bR, aO, aP, aQ, aR, aS, aT int32
	var k, o, p, bS, aU, bT, dw int32
	var dx, dy, dz, dA, bU, dB, dC, dD, dE, dF, bV, aV, dG, dH, bW, bX int64
	var aW, bY, aX, bZ, b0, ab, b1, b2, b3, dI, dJ, dK, b4, aY, dL, dM int64
	var b5, b6, aZ, b7, a0, b8, b9, ac, ca, cb, cc, dN, cd, dO, dP, dQ int64
	var ce, dR, dS, dT, cf int64
	var dU, ad, dV, ae, q, cg, F, ch, Q, G, ci, cj, a1, l, ck, a2 float64
	var cl, cm, a3, dW, w, H, cn, a4, n, co, a5, cp, cq, a6, dX, x float64
	var I float64
	_, _, _, _, _, _, _, _, _, _ = cz, cH, cK, cR, cZ, c2, c3, c4, c5, dc
	cr = m.G0
	c = cr - 176
	m.G0 = c
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(dx)
	if y&-129 != 67 {
		goto I
	}
	a7 = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = base.I32_trunc_sat_f64_u(dU)
	r = z + a8
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a9 != -1 {
		s = a9
		goto J
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = dz
	ba = c + 96
	ad = float64(0)
	cs = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*float64)(unsafe.Add(a, uint32(ba)))
	R = bb + base.I32_trunc_sat_f64_u(dV)
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = *(*int32)(unsafe.Add(a, uint32(bb+(ct-S)+-4)))
	if T < cs {
		q = ad
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if -1 < bc {
		ah = bc
		goto q
	}
	dA = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	J = base.I32_wrap_i64(dA)
	if 83 <= J {
		goto K
	}
	K = 1
m:
	af = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if -1 < af {
		goto L
	}
	if T < S {
		q = ad
		goto f
	}
	ae = base.F64_floor(base.F64_div(base.F64_convert_i32_s(T-S), base.F64_convert_i32_u(K)))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ag = base.I32_trunc_sat_f64_s(ae)
M:
	if ag < 0 {
		q = ad
		goto f
	}
	ah = ag
q:
	q = base.F64_convert_i32_u(ah)
f:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto s
	}
	bf = base.I32_trunc_sat_f64_s(q)
N:
	s = bf
J:
	cg = float64(6)
	if y != 67 {
		f = a7
		Q = cg
		goto g
	}
	if s < 1 {
		f = a7
		Q = cg
		goto g
	}
	ai = 0
O:
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = bU
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = base.F64_convert_i32_u(ai)
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dD
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bU
	Fn1654(m, c+160, c+80, c+64)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto d
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+160))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_s(F)
P:
	if g < 256 {
		goto Q
	}
	aj = 1
	ch = float64(12)
	switch g + -36 {
	case 0, 4, 5, 6, 7, 10, 11, 27, 55, 56, 57, 58, 87, 88, 89:
		i = aj
		goto a
	default:
	}
	if 5 <= uint32(g+-9) {
		goto R
	}
	bl = 2
S:
	if g&2147481600 == 55296 {
		f = aj
		Q = ch
		goto g
	}
	if bl == 0 {
		f = aj
		Q = ch
		goto g
	}
Q:
	bm = ai + 1
	if s != bm {
		ai = bm
		goto O
	}
	f = 0
	Q = float64(6)
g:
	G = base.F64_add(base.F64_mul(Q, base.F64_convert_i32_s(s)), float64(8))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto u
	}
	U = base.I32_trunc_sat_f64_s(G)
T:
	if uint32(U) < 8193 {
		goto U
	}
	cx = m.G0
	A = cx - 32
	m.G0 = A
	L = U
v:
	cy = *(*int32)(unsafe.Add(a, _consts[55]))
	if cy != 0 {
		goto V
	}
	Fn3698(m)
	a = m.M
	goto v
I:
	Fn3694(m, 42, 61160)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if !(85 <= uint32(J)) {
		K = 2
		goto m
	}
	if !(87 <= uint32(J)) {
		K = 4
		goto m
	}
	if J == 90 {
		goto W
	}
	bd = 8
X:
	if J == 89 {
		goto Y
	}
	be = bd
Z:
	K = be
	goto m
W:
	bd = 4
	goto X
Y:
	be = 2
	goto Z
r:
	cu = Fn3683(m, ae)
	a = m.M
	ag = cu
	goto M
L:
	if af*K+S <= T {
		ah = af
		goto q
	}
	q = ad
	goto f
s:
	cv = Fn3683(m, q)
	a = m.M
	bf = cv
	goto N
d:
	return
t:
	if base.F64_lt(F, float64(0)) != 0 {
		goto aa
	}
	bg = 2147483647
ab:
	if base.F64_ne(F, F) != 0 {
		goto ac
	}
	bh = bg
ad:
	g = bh
	goto P
aa:
	bg = -2147483648
	goto ab
ac:
	bh = 0
	goto ad
a:
	bl = i
	goto S
R:
	t = 3
	if g&-18 == 44 {
		i = t
		goto a
	}
	if 8231 < g {
		goto ae
	}
	switch g + -32 {
	case 0, 1, 2, 3, 5, 6, 7, 26, 27, 30, 32, 64, 94, 128:
		i = t
		goto a
	case 4, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 28, 29, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127:
		goto h
	default:
	}
	if g == 5760 {
		i = t
		goto a
	}
h:
	if g&-2048 != 55296 {
		goto af
	}
	bj = 3
ag:
	if uint32(g+-8203) < 4294967285 {
		goto ah
	}
	bk = 3
ai:
	i = bk
	goto a
ae:
	if 8286 < g {
		goto aj
	}
	bi = g + -8232
	if 7 < uint32(bi) {
		goto h
	}
	if int32(1)<<(uint(bi)%32)&131 == 0 {
		goto h
	}
	i = t
	goto a
aj:
	if g == 8287 {
		i = t
		goto a
	}
	if g == 12288 {
		i = t
		goto a
	}
	if g == 65279 {
		i = t
		goto a
	}
	goto h
af:
	bj = 0
	goto ag
ah:
	bk = bj
	goto ai
u:
	if base.F64_lt(G, float64(0)) != 0 {
		goto ak
	}
	bn = 2147483647
al:
	if base.F64_ne(G, G) != 0 {
		goto am
	}
	bo = bn
an:
	U = bo
	goto T
ak:
	bn = -2147483648
	goto al
am:
	bo = 0
	goto an
i:
	bq = 2147483647
	if uint32(O) < uint32(bq) {
		goto ao
	}
	Y = bq
ap:
	if 1 <= s {
		goto aq
	}
	bT = 0
ar:
	if f != 0 {
		goto as
	}
	cf = 195
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Y)
	*(*int32)(unsafe.Add(a, uint32(z+Y))) = bT
	m.G0 = c + 176
	return
U:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[62]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[9]))))
	an = bp * 12
	C = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	cL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[11])))
	if uint32(cL) <= uint32(C) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10]))) = C + W
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	cO = 254
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(C)>>4)))) = uint8(cO)
	if W == cM {
		O = C
		goto i
	}
	base.MemoryFill(m, z+C, int32(0), W)
	O = C
	goto i
av:
	O = am
	goto i
aw:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = cI
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	dI = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = int64(uint64(dI) >> 20)
	cJ = *(*int32)(unsafe.Add(a, _consts[65]))
	cK = Fn3668(m, cJ, 33562026, A)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = A + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10]))) = B + V
	cD = *(*int32)(unsafe.Add(a, _consts[12]))
	cE = -2
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(B)>>4)))) = uint8(cE)
	if V == 0 {
		am = B
		goto n
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cG+B, cF, V)
	am = B
	goto n
V:
	cz = 0
	dE = *(*int64)(unsafe.Add(a, _consts[66]))
	dF = *(*int64)(unsafe.Add(a, _consts[67]))
	bV = dE + dF
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	dG = *(*int64)(unsafe.Add(a, _consts[69]))
	if dG < 51 {
		aX = aV
		goto ay
	}
	dH = *(*int64)(unsafe.Add(a, _consts[70]))
	bW = dH << 1
	bX = 134217728
	if bW < bX {
		goto az
	}
	aW = bX
aA:
	if aV < aW {
		goto aB
	}
	bY = aV
aC:
	aX = bY
ay:
	bZ = 134217728
	b0 = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(b0) < uint64(bZ) {
		goto aD
	}
	ab = 0
aE:
	b1 = 1048576
	if uint64(b1) < uint64(ab) {
		goto aF
	}
	b2 = b1
aG:
	if uint64(ab) < uint64(aX) {
		goto aH
	}
	b3 = aX
aI:
	if bV < b3 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, bV)
	a = m.M
aJ:
	if uint32(L) < 8193 {
		goto aK
	}
	cA = Fn3718(m, L, 0)
	a = m.M
	am = cA
	goto n
az:
	aW = bW
	goto aA
aB:
	bY = aW
	goto aC
aD:
	ab = int64(uint64(bZ-b0) >> 2)
	goto aE
aF:
	b2 = ab
	goto aG
aH:
	b3 = b2
	goto aI
aK:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[62]))))
	cB = Fn3716(m, ak)
	a = m.M
	if cB == 0 {
		goto aw
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[9]))))
	al = ak * 12
	B = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10])))
	cC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[11])))
	if uint32(cC) <= uint32(B) {
		L = V
		goto v
	}
	goto ax
au:
	cP = m.G0
	D = cP - 32
	m.G0 = D
	N = W
w:
	cQ = *(*int32)(unsafe.Add(a, _consts[55]))
	if cQ != 0 {
		goto aL
	}
	Fn3698(m)
	a = m.M
	goto w
aM:
	O = aq
	goto i
aN:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = c0
	*(*int32)(unsafe.Add(a, uint32(D))) = N
	dN = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(dN) >> 20)
	c1 = *(*int32)(unsafe.Add(a, _consts[65]))
	c2 = Fn3668(m, c1, 33562026, D)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = D + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10]))) = E + X
	cV = *(*int32)(unsafe.Add(a, _consts[12]))
	cW = -2
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(E)>>4)))) = uint8(cW)
	if X == 0 {
		aq = E
		goto o
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cY+E, cX, X)
	aq = E
	goto o
aL:
	cR = 0
	dJ = *(*int64)(unsafe.Add(a, _consts[66]))
	dK = *(*int64)(unsafe.Add(a, _consts[67]))
	b4 = dJ + dK
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	dL = *(*int64)(unsafe.Add(a, _consts[69]))
	if dL < 51 {
		a0 = aY
		goto aP
	}
	dM = *(*int64)(unsafe.Add(a, _consts[70]))
	b5 = dM << 1
	b6 = 134217728
	if b5 < b6 {
		goto aQ
	}
	aZ = b6
aR:
	if aY < aZ {
		goto aS
	}
	b7 = aY
aT:
	a0 = b7
aP:
	b8 = 134217728
	b9 = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(b9) < uint64(b8) {
		goto aU
	}
	ac = 0
aV:
	ca = 1048576
	if uint64(ca) < uint64(ac) {
		goto aW
	}
	cb = ca
aX:
	if uint64(ac) < uint64(a0) {
		goto aY
	}
	cc = a0
aZ:
	if b4 < cc {
		goto a0
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, b4)
	a = m.M
a0:
	if uint32(N) < 8193 {
		goto a1
	}
	cS = Fn3718(m, N, 0)
	a = m.M
	aq = cS
	goto o
aQ:
	aZ = b5
	goto aR
aS:
	b7 = aZ
	goto aT
aU:
	ac = int64(uint64(b8-b9) >> 2)
	goto aV
aW:
	cb = ac
	goto aX
aY:
	cc = cb
	goto aZ
a1:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[62]))))
	cT = Fn3716(m, ao)
	a = m.M
	if cT == 0 {
		goto aN
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[9]))))
	ap = ao * 12
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
	cU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[11])))
	if uint32(cU) <= uint32(E) {
		N = X
		goto w
	}
	goto aO
ao:
	Y = O
	goto ap
aq:
	e = z + Y
	ci = base.F64_convert_i32_u(a8)
	c3 = base.B2i32(y != 195)
	P = y & 255
	c4 = base.B2i32(P == 67)
	br = 0
	d = br
	h = br
a2:
	c5 = base.B2i32(h < 0)
	if h < 0 {
		goto x
	}
	if y != 195 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	cj = base.F64_convert_i32_s(c6)
	if base.F64_lt(base.F64_convert_i32_u(h), cj) == 0 {
		a1 = cj
		goto y
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+h)+4)))
	w = base.F64_convert_i32_u(c7)
z:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		H = w
		goto j
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		H = w
		goto j
	}
	b = base.I32_trunc_sat_f64_s(w)
a3:
	if b&-1024 != 55296 {
		goto p
	}
	u = h + 1
	if s <= u {
		goto p
	}
	dc = base.B2i32(h < -1)
	if h < -1 {
		goto A
	}
	if y != 195 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	cn = base.F64_convert_i32_s(dd)
	if base.F64_lt(base.F64_convert_i32_u(u), cn) == 0 {
		a4 = cn
		goto B
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r+u)+4)))
	x = base.F64_convert_i32_u(de)
C:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		I = x
		goto k
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		I = x
		goto k
	}
	Z = base.I32_trunc_sat_f64_s(x)
a4:
	if Z&-1024 != 56320 {
		goto p
	}
	if f == 0 {
		goto a5
	}
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(e+d<<(uint(ar)%32))+4)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+(d+ar)<<(uint(ar)%32))+4)) = uint16(Z)
	o = d + 2
	p = u
e:
	bS = p + 1
	if bS < p {
		goto a6
	}
	aU = bS
a7:
	if aU < s {
		d = o
		h = aU
		goto a2
	}
	bT = o
	goto ar
j:
	if base.F64_lt(H, float64(0)) != 0 {
		goto a8
	}
	bt = 2147483647
a9:
	if base.F64_ne(H, H) != 0 {
		goto ba
	}
	bu = bt
bb:
	b = bu
	goto a3
bc:
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = cd
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = base.F64_convert_i32_s(h)
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dQ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dP
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dO
	Fn1654(m, c+160, c+48, c+32)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	dW = *(*float64)(unsafe.Add(a, uint32(c)+160))
	w = dW
	goto z
bd:
	Fn3694(m, 42, 61200)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = base.F64_convert_i32_s(h)
	if h < 0 {
		goto D
	}
	if base.F64_gt(a1, l) == 0 {
		goto D
	}
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) != 0 {
		a3 = l
		goto E
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bs = 0
		goto be
	}
	ck = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), ck)), l)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto bf
	}
	cl = a2
bg:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
be:
	a3 = base.F64_convert_i32_s(bs)
E:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(base.F64_add(a3, ci)))+4)))
	w = base.F64_convert_i32_u(c9)
	goto z
x:
	if P == 67 {
		goto bc
	}
	if P != 195 {
		goto bd
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = base.F64_convert_i32_s(c8)
	goto y
D:
	cm = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < 0 {
		H = cm
		goto j
	}
	if base.F64_le(a1, l) != 0 {
		H = cm
		goto j
	}
	a3 = l
	goto E
bf:
	cl = base.F64_add(a2, ck)
	goto bg
a8:
	bt = -2147483648
	goto a9
ba:
	bu = 0
	goto bb
p:
	if h != 0 {
		goto F
	}
	if 4294967285 < uint32(b+-58) {
		goto bh
	}
	if uint32(b&-33+-91) < 4294967270 {
		goto F
	}
bh:
	if f == 0 {
		goto bi
	}
	by = e + d<<1
	dj = 92
	*(*uint16)(unsafe.Add(a, uint32(by)+4)) = uint16(dj)
	dk = base.B2i32(b < 256)
	if b < 256 {
		goto bj
	}
	bz = 117
bk:
	*(*uint16)(unsafe.Add(a, uint32(by+6))) = uint16(bz)
	as = dk
bl:
	if as != 0 {
		goto bm
	}
	at = 3
bn:
	au = at << 2
	av = b >> (uint(au) % 32) & 15
	if uint32(av) < 10 {
		goto bo
	}
	aw = av + 87
bp:
	bC = d + 2
	if f == 0 {
		goto bq
	}
	*(*uint16)(unsafe.Add(a, uint32(e+bC<<1)+4)) = uint16(aw)
br:
	bD = at + -1
	ax = b >> (uint(bD<<2) % 32) & 15
	if uint32(ax) < 10 {
		goto bs
	}
	ay = ax + 87
bt:
	bE = d + 3
	if f != 0 {
		goto bu
	}
	*(*uint8)(unsafe.Add(a, uint32(e+bE)+4)) = uint8(ay)
bv:
	az = d + 4
	aa = 0
	if bD != 0 {
		goto bw
	}
	o = az
	p = aa
	goto e
k:
	if base.F64_lt(I, float64(0)) != 0 {
		goto bx
	}
	bw = 2147483647
by:
	if base.F64_ne(I, I) != 0 {
		goto bz
	}
	bx = bw
bA:
	Z = bx
	goto a4
bB:
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ce
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_s(u)
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	dT = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = dT
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dR
	Fn1654(m, c+160, c+16, c)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto d
	}
	dX = *(*float64)(unsafe.Add(a, uint32(c)+160))
	x = dX
	goto C
bC:
	Fn3694(m, 42, 61200)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	n = base.F64_convert_i32_s(u)
	if h < -1 {
		goto G
	}
	if base.F64_gt(a4, n) == 0 {
		goto G
	}
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) != 0 {
		a6 = n
		goto H
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bv = 0
		goto bD
	}
	co = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), co)), n)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto bE
	}
	cp = a5
bF:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
bD:
	a6 = base.F64_convert_i32_s(bv)
H:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(base.F64_add(a6, ci)))+4)))
	x = base.F64_convert_i32_u(dg)
	goto C
A:
	if P == 67 {
		goto bB
	}
	if P != 195 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = base.F64_convert_i32_s(df)
	goto B
G:
	cq = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < -1 {
		I = cq
		goto k
	}
	if base.F64_le(a4, n) != 0 {
		I = cq
		goto k
	}
	a6 = n
	goto H
bE:
	cp = base.F64_add(a5, co)
	goto bF
bx:
	bw = -2147483648
	goto by
bz:
	bx = 0
	goto bA
a5:
	*(*uint8)(unsafe.Add(a, uint32(e+d)+4)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(e+(d+1))+4)) = uint8(Z)
	o = d + 2
	p = u
	goto e
F:
	switch b + -36 {
	case 0, 4, 5, 6, 7, 10, 11, 27, 55, 56, 57, 58, 87, 88, 89:
		j = 1
		goto b
	default:
	}
	if 5 <= uint32(b+-9) {
		goto bG
	}
	bI = 2
bH:
	switch bI + -1 {
	case 0:
		goto bI
	case 1:
		goto bJ
	case 2:
		goto bK
	default:
	}
	if f == 0 {
		goto bL
	}
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1)+4)) = uint16(b)
bM:
	k = d + 1
c:
	o = k
	p = h
	goto e
bi:
	bA = e + d
	dl = 92
	*(*uint8)(unsafe.Add(a, uint32(bA)+4)) = uint8(dl)
	dm = base.B2i32(b < 256)
	if b < 256 {
		goto bN
	}
	bB = 117
bO:
	*(*uint8)(unsafe.Add(a, uint32(bA+5))) = uint8(bB)
	as = dm
	goto bl
bj:
	bz = 120
	goto bk
bN:
	bB = 120
	goto bO
bm:
	at = 1
	goto bn
bo:
	aw = av | 48
	goto bp
bq:
	*(*uint8)(unsafe.Add(a, uint32(e+bC)+4)) = uint8(aw)
	goto br
bs:
	ay = ax | 48
	goto bt
bu:
	*(*uint16)(unsafe.Add(a, uint32(e+bE<<1)+4)) = uint16(ay)
	goto bv
bw:
	aA = b >> (uint(au+24) % 32) & 15
	if uint32(aA) < 10 {
		goto bP
	}
	aB = aA + 87
bQ:
	if f != 0 {
		goto bR
	}
	*(*uint8)(unsafe.Add(a, uint32(e+az)+4)) = uint8(aB)
bS:
	aC = d + 5
	if as == 0 {
		goto bT
	}
	o = aC
	p = aa
	goto e
bP:
	aB = aA | 48
	goto bQ
bR:
	*(*uint16)(unsafe.Add(a, uint32(e+az<<1)+4)) = uint16(aB)
	goto bS
bT:
	aD = b >> (uint((au+20)&24) % 32) & 15
	if uint32(aD) < 10 {
		goto bU
	}
	aE = aD + 87
bV:
	if f != 0 {
		goto bW
	}
	*(*uint8)(unsafe.Add(a, uint32(e+aC)+4)) = uint8(aE)
	o = d + 6
	p = aa
	goto e
bU:
	aE = aD | 48
	goto bV
bW:
	*(*uint16)(unsafe.Add(a, uint32(e+aC<<1)+4)) = uint16(aE)
	o = d + 6
	p = aa
	goto e
bK:
	if f == 0 {
		goto bX
	}
	bL = e + d<<1
	ds = 92
	*(*uint16)(unsafe.Add(a, uint32(bL)+4)) = uint16(ds)
	dt = base.B2i32(b < 256)
	if b < 256 {
		goto bY
	}
	bM = 117
bZ:
	*(*uint16)(unsafe.Add(a, uint32(bL+6))) = uint16(bM)
	aH = dt
b0:
	if aH != 0 {
		goto b1
	}
	aI = 3
b2:
	aJ = aI << 2
	aK = b >> (uint(aJ) % 32) & 15
	if uint32(aK) < 10 {
		goto b3
	}
	aL = aK + 87
b4:
	bP = d + 2
	if f == 0 {
		goto b5
	}
	*(*uint16)(unsafe.Add(a, uint32(e+bP<<1)+4)) = uint16(aL)
b6:
	bQ = aI + -1
	aM = b >> (uint(bQ<<2) % 32) & 15
	if uint32(aM) < 10 {
		goto b7
	}
	aN = aM + 87
b8:
	bR = d + 3
	if f != 0 {
		goto b9
	}
	*(*uint8)(unsafe.Add(a, uint32(e+bR)+4)) = uint8(aN)
ca:
	aO = d + 4
	if bQ != 0 {
		goto cb
	}
	k = aO
	goto c
bJ:
	if f == 0 {
		goto cc
	}
	dp = 92
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1)+4)) = uint16(dp)
cd:
	bJ = b + -9
	if 3 < uint32(bJ) {
		aG = 114
		goto ce
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[71])))
	aG = dr
ce:
	bK = d + 1
	if f == 0 {
		goto cf
	}
	*(*uint16)(unsafe.Add(a, uint32(e+bK<<1)+4)) = uint16(aG)
	k = d + 2
	goto c
bI:
	if f == 0 {
		goto cg
	}
	aF = 1
	dn = 92
	*(*uint16)(unsafe.Add(a, uint32(e+d<<(uint(aF)%32))+4)) = uint16(dn)
	*(*uint16)(unsafe.Add(a, uint32(e+(d+aF)<<(uint(aF)%32))+4)) = uint16(b)
	k = d + 2
	goto c
b:
	bI = j
	goto bH
bG:
	v = 3
	if b&-18 == 44 {
		j = v
		goto b
	}
	if 8231 < b {
		goto ch
	}
	switch b + -32 {
	case 0, 1, 2, 3, 5, 6, 7, 26, 27, 30, 32, 64, 94, 128:
		j = v
		goto b
	case 4, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 28, 29, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127:
		goto l
	default:
	}
	if b == 5760 {
		j = v
		goto b
	}
l:
	if b&-2048 != 55296 {
		goto ci
	}
	bG = 3
cj:
	if uint32(b+-8203) < 4294967285 {
		goto ck
	}
	bH = 3
cl:
	j = bH
	goto b
ch:
	if 8286 < b {
		goto cm
	}
	bF = b + -8232
	if 7 < uint32(bF) {
		goto l
	}
	if int32(1)<<(uint(bF)%32)&131 == 0 {
		goto l
	}
	j = v
	goto b
cm:
	if b == 8287 {
		j = v
		goto b
	}
	if b == 12288 {
		j = v
		goto b
	}
	if b == 65279 {
		j = v
		goto b
	}
	goto l
ci:
	bG = 0
	goto cj
ck:
	bH = bG
	goto cl
cg:
	do = 92
	*(*uint8)(unsafe.Add(a, uint32(e+d)+4)) = uint8(do)
	*(*uint8)(unsafe.Add(a, uint32(e+(d+1))+4)) = uint8(b)
	k = d + 2
	goto c
cc:
	dq = 92
	*(*uint8)(unsafe.Add(a, uint32(e+d)+4)) = uint8(dq)
	goto cd
cf:
	*(*uint8)(unsafe.Add(a, uint32(e+bK)+4)) = uint8(aG)
	k = d + 2
	goto c
bX:
	bN = e + d
	du = 92
	*(*uint8)(unsafe.Add(a, uint32(bN)+4)) = uint8(du)
	dv = base.B2i32(b < 256)
	if b < 256 {
		goto cn
	}
	bO = 117
co:
	*(*uint8)(unsafe.Add(a, uint32(bN+5))) = uint8(bO)
	aH = dv
	goto b0
bY:
	bM = 120
	goto bZ
cn:
	bO = 120
	goto co
b1:
	aI = 1
	goto b2
b3:
	aL = aK | 48
	goto b4
b5:
	*(*uint8)(unsafe.Add(a, uint32(e+bP)+4)) = uint8(aL)
	goto b6
b7:
	aN = aM | 48
	goto b8
b9:
	*(*uint16)(unsafe.Add(a, uint32(e+bR<<1)+4)) = uint16(aN)
	goto ca
cb:
	aP = b >> (uint(aJ+24) % 32) & 15
	if uint32(aP) < 10 {
		goto cp
	}
	aQ = aP + 87
cq:
	if f != 0 {
		goto cr
	}
	*(*uint8)(unsafe.Add(a, uint32(e+aO)+4)) = uint8(aQ)
cs:
	aR = d + 5
	if aH == 0 {
		goto ct
	}
	k = aR
	goto c
cp:
	aQ = aP | 48
	goto cq
cr:
	*(*uint16)(unsafe.Add(a, uint32(e+aO<<1)+4)) = uint16(aQ)
	goto cs
ct:
	aS = b >> (uint((aJ+20)&24) % 32) & 15
	if uint32(aS) < 10 {
		goto cu
	}
	aT = aS + 87
cv:
	if f != 0 {
		goto cw
	}
	*(*uint8)(unsafe.Add(a, uint32(e+aR)+4)) = uint8(aT)
	k = d + 6
	goto c
cu:
	aT = aS | 48
	goto cv
cw:
	*(*uint16)(unsafe.Add(a, uint32(e+aR<<1)+4)) = uint16(aT)
	k = d + 6
	goto c
bL:
	*(*uint8)(unsafe.Add(a, uint32(e+d)+4)) = uint8(b)
	goto bM
a6:
	aU = 2147483647
	goto a7
as:
	cf = 67
	goto at
}
func Fn1742(m *base.Module) int32 {
	a := m.M
	var fz, fA, b, aD, fB, fC, by, fD, fE, fF, bz, fG, c, j, fH, bA int32
	var g, bB, fI, fJ, H, bC, fK, I, fL, fM, bD, bE, aE, bF, bG, bH int32
	var aF, aG, bI, fN, fO, fP, fQ, fR, bJ, bK, J, fS, fT, bL, bM, fU int32
	var bN, fV, fW, bO, h, n, fX, o, e, p, fY, bP, K, aH, aI, bQ int32
	var fZ, f0, aJ, aK, L, N, f1, f2, bR, bS, f3, bT, bU, bV, bW, f4 int32
	var bX, bY, q, f5, f6, aL, f7, f8, f9, O, P, ga, bZ, b0, b1, b2 int32
	var gb, gc, aM, gd, b3, b4, ge, gf, gg, b5, b6, b7, gh, b8, b9, gi int32
	var aN, r, ca, gj, cb, gk, gl, aO, gm, Q, gn, gp, aP, R, aQ, gq int32
	var gr, aR, cc, k, gs, aS, gt, gu, gv, S, T, gw, cd, ce, cf, cg int32
	var gx, gy, aT, gz, ch, ci, gA, gB, gC, cj, ck, cl, gD, cm, cn, v int32
	var gE, aU, gF, gG, gH, U, V, gI, co, cp, cq, cr, gJ, gK, aV, gL int32
	var cs, ct, gM, gN, gO, cu, cv, cw, gP, cx, cy, gQ, gR, gS, aW, aX int32
	var gT, cz, aY, gU, gV, cA, w, gW, aZ, gX, gY, gZ, W, X, g0, cB int32
	var cC, cD, cE, g1, g2, a0, g3, cF, cG, g4, g5, g6, cH, cI, cJ, g7 int32
	var cK, cL, g8, Y, x, y, g9, a1, ha, hb, hc, Z, aa, hd, cM, cN int32
	var cO, cP, he, hf, a2, hg, cQ, cR, hh, hi, hj, cS, cT, cU, hk, cV int32
	var cW, z, hl, a3, hm, hn, ho, ab, ac, hp, cX, cY, cZ, c0, hq, hr int32
	var a4, hs, c1, c2, ht, hu, hv, c3, c4, c5, hw, c6, c7, A, hx, a5 int32
	var hy, hz, hA, ad, ae, hB, c8, c9, da, db, hC, hD, a6, hE, dc, dd int32
	var hF, hG, hH, de, df, dg, hI, dh, di, B, hJ, a7, hK, hL, hM, af int32
	var ag, hN, dj, dk, dl, dm, hO, hP, a8, hQ, dn, do, hR, hS, hT, dp int32
	var dq, dr, hU, ds, dt, C, hV, a9, hW, hX, hY, ah, ai, hZ, du, dv int32
	var dw, dx, h0, h1, ba, h2, dy, dz, h3, h4, h5, dA, dB, dC, h6, dD int32
	var dE, s, h7, bb, h8, h9, ia, aj, ak, ib, dF, dG, dH, dI, ic, id int32
	var bc, ie, dJ, dK, ig, ih, ii, dL, dM, dN, ij, dO, dP, D, ik, bd int32
	var il, im, in, al, am, io, dQ, dR, dS, dT, ip, iq, be, ir, dU, dV int32
	var is, it, iu, dW, dX, dY, iv, dZ, d0, t, iw, bf, ix, iy, iz, an int32
	var ao, iA, d1, d2, d3, d4, iB, iC, bg, iD, d5, d6, iE, iF, iG, d7 int32
	var d8, d9, iH, ea, eb, E, iI, bh, iJ, iK, iL, ap, aq, iM, ec, ed int32
	var ee, ef, iN, iO, bi, iP, eg, eh, iQ, iR, iS, ei, ej, ek, iT, el int32
	var em, iU, iV, iW, iX, iY, iZ, i0, i1, en, bj, i2, eo, F, i3, bk int32
	var i4, i5, i6, ar, as, i7, ep, eq, er, es, i8, i9, bl, ja, et, eu int32
	var jb, jc, jd, ev, ew, ex, je, ey, ez, jf, G, jg, bm, jh, ji, jj int32
	var at, au, jk, eA, eB, eC, eD, jl, jm, bn, jn, eE, eF, jo, jp, jq int32
	var eG, eH, eI, jr, eJ, eK, eL, eM, eN, js, u, jt, eO, ju, jv, jw int32
	var jx, jy, jz, l, jA, jB, bo, jC, jD, jE, jF, jG, jH, bp, i, jI int32
	var jJ, jK, jL, bq, jM, jN, jO, av, aw, jP, eP, eQ, eR, eS, jQ, jR int32
	var br, jS, eT, eU, jT, jU, jV, eV, eW, eX, jW, eY, eZ, jX, jY, jZ int32
	var j0, j1, j2, j3, bs, ax, bt, j4, j5, bu, ay, az, j6, j7, bv, e0 int32
	var f, j8, bw, j9, ka, kb, aA, aB, kc, e1, e2, e3, e4, kd, ke, bx int32
	var kf, e5, e6, kg, kh, ki, e7, e8, e9, kj, fa, fb, d int32
	var fc, fd, fe, ff, fg, fh, fi, kk, kl, fj, km, kn, fk, ko, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, aC, ky, kz, kA, kB, kC, kD float64
	var kE, kF, fx, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS float64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 float64
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo float64
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE float64
	var lF, lG, fy, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT float64
	var lU, lV float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fz, fC, fF, fH, fS, fT, fX, fY, f5, f9, gi, gj, gm, gv, gH, gQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gT, gZ, g8, hc, ho, hA, hM, hY, ia, in, iz, iL, iW, iZ, i2, i6
	_, _, _, _, _, _, _, _, _, _ = jf, jj, jt, ju, jx, jC, jF, jI, jO, kb
	fz = 0
	fc = 0
	fA = m.G0
	b = fA - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fc
	aD = *(*int32)(unsafe.Add(a, _consts[72]))
	fB = *(*int32)(unsafe.Add(a, _consts[73]))
	if fB <= aD {
		goto I
	}
	kp = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(kp, float64(0)) != 0 {
		goto J
	}
	fC = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	kq = *(*float64)(unsafe.Add(a, _consts[75]))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(kq)+aD<<1)+4)))
	c = fD
	j = by
K:
	fH = 0
	bA = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, _consts[77])) = 1
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	bB = Fn1989(m, c)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto b
	}
	if bB < 0 {
		goto L
	}
	ff = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ff
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ff
	fJ = 0
	H = Fn1723(m, g, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[76]))
	if bC&2 == fJ {
		I = H
		goto h
	}
	if H < 1 {
		I = H
		goto h
	}
	fK = Fn1722(m, g, H, base.B2i32(bC&144 == 0))
	a = m.M
	I = fK
h:
	ks = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(ks, float64(0)) != 0 {
		goto M
	}
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = I
	aG = fL
N:
	if aF != 1 {
		goto e
	}
	ku = *(*float64)(unsafe.Add(a, _consts[80]))
	bI = aG + base.I32_trunc_sat_f64_u(ku) + g<<3
	fN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fN != 0 {
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if fO < 1114111 {
		goto e
	}
	fP = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = g
	fQ = Fn1607(m, 3, fP)
	a = m.M
	J = fQ
O:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fi
	fS = 0
	kk = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kk
	fT = 8
	kl = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fh
	kw = *(*float64)(unsafe.Add(a, _consts[78]))
	fj = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	bL = Fn3801(m, b+16, b)
	a = m.M
	if bL != 2 {
		bN = bL
		goto P
	}
	if fj == 2 {
		goto i
	}
	if fj&4294967167 != 67 {
		goto i
	}
	bM = base.I32_trunc_sat_f64_u(kw)
	if bM == 0 {
		d = J
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(j+bM)))
	bN = base.B2i32(fU == 0)
P:
	if bN != 0 {
		d = J
		goto a
	}
i:
	fV = Fn1618(m, J)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto b
	}
	d = fV
a:
	m.G0 = b + 368
	return d
J:
	fF = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	kr = *(*float64)(unsafe.Add(a, _consts[75]))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(kr)+aD)+4)))
	c = fG
	j = bz
	goto K
I:
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fd
	fe = 4673161912559599616
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	Fn1718(m, b, b+176)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
L:
	bO = 1
	h = int32(uint32(bA)>>7) & bO
	n = int32(uint32(bA)>>4) & bO
	if 8 < uint32(c+-49) {
		goto Q
	}
	fX = 0
	kx = *(*float64)(unsafe.Add(a, _consts[75]))
	o = j + base.I32_trunc_sat_f64_u(kx)
	aC = *(*float64)(unsafe.Add(a, _consts[74]))
	e = *(*int32)(unsafe.Add(a, _consts[72]))
	p = *(*int32)(unsafe.Add(a, _consts[73]))
	fY = base.B2i32(p <= e)
	if p <= e {
		N = -1
		goto j
	}
	bP = o + 4
	K = 0
	aH = e
	aI = e << 1
	bQ = -1
R:
	if base.F64_eq(aC, float64(0)) != 0 {
		goto S
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(bP+aI))))
	aJ = fZ
T:
	if uint32(aJ+-58) < 4294967286 {
		N = bQ
		goto j
	}
	aK = aH + 1
	*(*int32)(unsafe.Add(a, _consts[72])) = aK
	if K < 214748364 {
		goto U
	}
	L = K
V:
	if p != aK {
		K = L
		aH = aK
		aI = aI + 2
		bQ = L
		goto R
	}
	N = L
j:
	f1 = *(*int32)(unsafe.Add(a, _consts[81]))
	if f1 < N {
		goto W
	}
	f2 = 0
	bR = Fn1607(m, 5, f2)
	a = m.M
	ky = *(*float64)(unsafe.Add(a, _consts[82]))
	bS = j + bR*24 + base.I32_trunc_sat_f64_u(ky)
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = N
	f3 = *(*int32)(unsafe.Add(a, _consts[76]))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = int32(uint32(f3)>>(uint(bT)%32)) & bT
	d = bR
	goto a
M:
	fM = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = Fn1723(m, g, I)
	a = m.M
	aE = Fn1725(m, g, bE, 1114111)
	a = m.M
	bF = aE << 3
	if bF == fM {
		goto X
	}
	kt = *(*float64)(unsafe.Add(a, _consts[80]))
	bG = bD + base.I32_trunc_sat_f64_u(kt)
	bH = 3
	base.MemoryCopy(m, bG+g<<(uint(bH)%32), bG+(bE+g)<<(uint(bH)%32), bF)
X:
	*(*int32)(unsafe.Add(a, _consts[79])) = aE + g
	aF = aE
	aG = bD
	goto N
e:
	fR = 0
	bJ = Fn1607(m, 2, fR)
	a = m.M
	kv = *(*float64)(unsafe.Add(a, _consts[82]))
	bK = aG + bJ*24 + base.I32_trunc_sat_f64_u(kv)
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = g
	J = bJ
	goto O
c:
	j8 = m.G0
	bw = j8 - 16
	m.G0 = bw
	j9 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if j9&2 != 0 {
		goto Y
	}
	ka = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = ka
Z:
	kj = 0
	fa = Fn1607(m, 1, kj)
	a = m.M
	lV = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(e9+fa*24+base.I32_trunc_sat_f64_u(lV))+4)) = f
	fb = fa
aa:
	m.G0 = bw + 16
	d = fb
	goto a
k:
	if uint32(bs+-56) < 4294967288 {
		f = bU
		goto c
	}
	ax = e + 1
	*(*int32)(unsafe.Add(a, _consts[72])) = ax
	bt = bs + -48
	if p <= ax {
		f = bt
		goto c
	}
	if base.F64_ne(aC, float64(0)) != 0 {
		goto ab
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ax)+4)))
	bu = j4
ac:
	if uint32(bu+-56) < 4294967288 {
		f = bt
		goto c
	}
	ay = e + 2
	*(*int32)(unsafe.Add(a, _consts[72])) = ay
	az = bu + bt<<3 + -48
	if p <= ay {
		f = az
		goto c
	}
	if base.F64_ne(aC, float64(0)) != 0 {
		goto ad
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ay)+4)))
	bv = j6
ae:
	if uint32(bv+-56) < 4294967288 {
		f = az
		goto c
	}
	e0 = bv + az<<3 + -48
	if 255 < uint32(e0) {
		f = az
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = e + 3
	f = e0
	goto c
af:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	bs = j3
	goto k
ag:
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fv
	fw = 4676419765512699904
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fv
	Fn1718(m, b, b+64)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ft
	fu = 4676414267954561024
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ft
	Fn1718(m, b, b+112)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fr
	fs = 4676408770396422144
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	Fn1718(m, b, b+96)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fp
	fq = 4676403272838283264
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fp
	Fn1718(m, b, b+80)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fn
	fo = 4676376884559216640
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fn
	Fn1718(m, b, b+128)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fl
	fm = 4676371387001077760
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	Fn1718(m, b, b+48)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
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
	gi = 0
	aN = *(*int32)(unsafe.Add(a, _consts[72]))
	r = aN + 1
	*(*int32)(unsafe.Add(a, _consts[72])) = r
	ca = *(*int32)(unsafe.Add(a, _consts[73]))
	if ca <= r {
		goto f
	}
	gj = 0
	kD = *(*float64)(unsafe.Add(a, _consts[75]))
	cb = j + base.I32_trunc_sat_f64_u(kD)
	kE = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(kE, float64(0)) != 0 {
		goto ao
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(cb+r<<1)+4)))
	aO = gk
ap:
	if 9 < uint32(aO+-48) {
		goto f
	}
	if n|h != 0 {
		goto ak
	}
	if 55 < uint32(aO) {
		goto f
	}
	gm = 0
	kF = *(*float64)(unsafe.Add(a, _consts[75]))
	Q = j + base.I32_trunc_sat_f64_u(kF)
	fx = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(fx, float64(0)) != 0 {
		goto aq
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(Q+r<<1)+4)))
	aP = gn
ar:
	if uint32(aP+-56) < 4294967288 {
		k = 0
		goto g
	}
	R = aN + 2
	*(*int32)(unsafe.Add(a, _consts[72])) = R
	aQ = aP + -48
	if ca <= R {
		k = aQ
		goto g
	}
	if base.F64_ne(fx, float64(0)) != 0 {
		goto as
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R)+4)))
	aR = gq
at:
	if uint32(aR+-56) < 4294967288 {
		k = aQ
		goto g
	}
	cc = 3
	*(*int32)(unsafe.Add(a, _consts[72])) = aN + cc
	k = aR + aQ<<(uint(cc)%32) + -48
g:
	gs = m.G0
	aS = gs - 16
	m.G0 = aS
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if gt&2 != 0 {
		goto au
	}
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = gu
av:
	gD = 0
	cm = Fn1607(m, 1, gD)
	a = m.M
	kJ = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(cl+cm*24+base.I32_trunc_sat_f64_u(kJ))+4)) = k
	cn = cm
aw:
	m.G0 = aS + 16
	d = cn
	goto a
S:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bP+aH))))
	aJ = f0
	goto T
U:
	L = K*10 + aJ + -48
	goto V
W:
	if n|h != 0 {
		goto al
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	if p <= e {
		f = bU
		goto c
	}
	if base.F64_eq(aC, float64(0)) != 0 {
		goto ax
	}
	bV = o + e<<1
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+4)))
	if 56 <= uint32(bW) {
		q = bW
		goto l
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+4)))
	bs = f4
	goto k
l:
	f5 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = e + 1
	f6 = m.G0
	aL = f6 - 16
	m.G0 = aL
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if f7&2 != 0 {
		goto ay
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = f8
az:
	gh = 0
	b8 = Fn1607(m, 1, gh)
	a = m.M
	kC = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b7+b8*24+base.I32_trunc_sat_f64_u(kC))+4)) = q
	b9 = b8
aA:
	m.G0 = aL + 16
	d = b9
	goto a
ax:
	bX = o + e
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	if uint32(bY) < 56 {
		goto af
	}
	q = bY
	goto l
ay:
	f9 = 0
	O = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, aL, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = *(*int32)(unsafe.Add(a, _consts[79]))
	kz = *(*float64)(unsafe.Add(a, _consts[80]))
	bZ = ga<<3 + base.I32_trunc_sat_f64_u(kz)
	b0 = 2147483647
	if uint32(bZ) < uint32(b0) {
		goto aB
	}
	b1 = b0
aC:
	b2 = P + b1
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b2))) = q
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[79]))
	aM = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = gc + aM
	gd = *(*int32)(unsafe.Add(a, _consts[76]))
	b3 = Fn1722(m, O, aM, base.B2i32(gd&144 == gb))
	a = m.M
	if aM < b3 {
		goto m
	}
	kA = *(*float64)(unsafe.Add(a, _consts[80]))
	b4 = P + base.I32_trunc_sat_f64_u(kA) + O<<3
	ge = *(*int32)(unsafe.Add(a, uint32(b4)))
	if ge != q {
		goto m
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if gf == q {
		goto aD
	}
m:
	gg = 0
	b5 = Fn1607(m, 2, gg)
	a = m.M
	kB = *(*float64)(unsafe.Add(a, _consts[82]))
	b6 = P + b5*24 + base.I32_trunc_sat_f64_u(kB)
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = O
	b9 = b5
	goto aA
aB:
	b1 = bZ
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[79])) = O
	b7 = P
	goto az
an:
	g8 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[72]))
	x = Y + 1
	*(*int32)(unsafe.Add(a, _consts[72])) = x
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
		u = Y
		goto aM
	}
	if h != 0 {
		goto aN
	}
	fy = base.F64_convert_i32_u(h)
aO:
	eN = b + 352
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(eN))) = base.F64_convert_i32_u((base.B2i32(uint32(c+-123) < 3) | (base.B2i32(c == 93) | (base.B2i32(c == 91) | (base.B2i32(c&-2 == 40) | (base.B2i32(c == 63) | (base.B2i32(c == 43) | (base.B2i32(c&-5 == 42) | (base.B2i32(c == 36) | base.B2i32(c&-3 == 92))))))))) & 1)
	if c == 47 {
		goto n
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_ne(lH, float64(0)) != 0 {
		goto n
	}
	if base.F64_eq(fy, float64(0)) != 0 {
		goto ag
	}
n:
	js = *(*int32)(unsafe.Add(a, _consts[72]))
	u = js + -1
aM:
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = u
	eO = *(*int32)(unsafe.Add(a, _consts[73]))
	if eO <= u {
		l = -1
		goto o
	}
	lI = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lI, float64(0)) != 0 {
		goto aP
	}
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	lJ = *(*float64)(unsafe.Add(a, _consts[75]))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(jv+base.I32_trunc_sat_f64_u(lJ)+u<<1)+4)))
	l = jw
o:
	*(*int32)(unsafe.Add(a, _consts[83])) = 1
	if l&-1024 != 55296 {
		i = l
		goto d
	}
	jA = 0
	jB = *(*int32)(unsafe.Add(a, _consts[76]))
	if jB&144 == jA {
		i = l
		goto d
	}
	bo = u + 1
	if eO <= bo {
		i = l
		goto d
	}
	lL = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lL, float64(0)) != 0 {
		goto aQ
	}
	jC = 0
	jD = *(*int32)(unsafe.Add(a, _consts[0]))
	lM = *(*float64)(unsafe.Add(a, _consts[75]))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(jD+base.I32_trunc_sat_f64_u(lM)+bo<<1)+4)))
	bp = jE
aR:
	if bp&64512 != 56320 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 2
	i = l<<10 + bp + -56613888
d:
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, _consts[83]))
	jK = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = jJ + jK
	jL = m.G0
	bq = jL - 16
	m.G0 = bq
	jM = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if jM&2 != 0 {
		goto aS
	}
	jN = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = jN
aT:
	jW = 0
	eY = Fn1607(m, 1, jW)
	a = m.M
	lR = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(eX+eY*24+base.I32_trunc_sat_f64_u(lR))+4)) = i
	eZ = eY
aU:
	m.G0 = bq + 16
	d = eZ
	goto a
am:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = gR + 1
	kO = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_ne(kO, float64(0)) != 0 {
		goto p
	}
	if n != 0 {
		goto p
	}
	if h == 0 {
		goto aV
	}
p:
	Fn1743(m, b+320)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto b
	}
	aW = 1
	aX = Fn1607(m, 5, aW)
	a = m.M
	gT = 0
	kP = *(*float64)(unsafe.Add(a, _consts[82]))
	cz = j + aX*24 + base.I32_trunc_sat_f64_u(kP)
	kQ = *(*float64)(unsafe.Add(a, _consts[85]))
	aY = base.I32_trunc_sat_f64_u(kQ)
	gU = *(*int32)(unsafe.Add(a, uint32(j+aY)))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = gU
	gV = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = int32(uint32(gV)>>(uint(aW)%32)) & aW
	km = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kn
	cA = b + 352
	Fn3779(m, cA, aY, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(aX)
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fk
	ko = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ko
	Fn3779(m, cA, aY, b+144)
	a = m.M
	d = aX
	goto a
f:
	v = 0
	gE = m.G0
	aU = gE - 16
	m.G0 = aU
	gF = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if gF&2 != 0 {
		goto aW
	}
	gG = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = gG
aX:
	gP = 0
	cx = Fn1607(m, 1, gP)
	a = m.M
	kN = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(cw+cx*24+base.I32_trunc_sat_f64_u(kN))+4)) = v
	cy = cx
aY:
	m.G0 = aU + 16
	d = cy
	goto a
ao:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cb+r)+4)))
	aO = gl
	goto ap
aq:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+r)+4)))
	aP = gp
	goto ar
as:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(Q+R<<1)+4)))
	aR = gr
	goto at
au:
	gv = 0
	S = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, aS, 1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	gw = *(*int32)(unsafe.Add(a, _consts[79]))
	kG = *(*float64)(unsafe.Add(a, _consts[80]))
	cd = gw<<3 + base.I32_trunc_sat_f64_u(kG)
	ce = 2147483647
	if uint32(cd) < uint32(ce) {
		goto aZ
	}
	cf = ce
a0:
	cg = T + cf
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(cg))) = k
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[79]))
	aT = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = gy + aT
	gz = *(*int32)(unsafe.Add(a, _consts[76]))
	ch = Fn1722(m, S, aT, base.B2i32(gz&144 == gx))
	a = m.M
	if aT < ch {
		goto q
	}
	kH = *(*float64)(unsafe.Add(a, _consts[80]))
	ci = T + base.I32_trunc_sat_f64_u(kH) + S<<3
	gA = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gA != k {
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if gB == k {
		goto a1
	}
q:
	gC = 0
	cj = Fn1607(m, 2, gC)
	a = m.M
	kI = *(*float64)(unsafe.Add(a, _consts[82]))
	ck = T + cj*24 + base.I32_trunc_sat_f64_u(kI)
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = S
	cn = cj
	goto aw
aZ:
	cf = cd
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[79])) = S
	cl = T
	goto av
aW:
	gH = 0
	U = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, aU, 1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	gI = *(*int32)(unsafe.Add(a, _consts[79]))
	kK = *(*float64)(unsafe.Add(a, _consts[80]))
	co = gI<<3 + base.I32_trunc_sat_f64_u(kK)
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto a2
	}
	cq = cp
a3:
	cr = V + cq
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cr))) = v
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[79]))
	aV = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = gK + aV
	gL = *(*int32)(unsafe.Add(a, _consts[76]))
	cs = Fn1722(m, U, aV, base.B2i32(gL&144 == gJ))
	a = m.M
	if aV < cs {
		goto r
	}
	kL = *(*float64)(unsafe.Add(a, _consts[80]))
	ct = V + base.I32_trunc_sat_f64_u(kL) + U<<3
	gM = *(*int32)(unsafe.Add(a, uint32(ct)))
	if gM != v {
		goto r
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if gN == v {
		goto a4
	}
r:
	gO = 0
	cu = Fn1607(m, 2, gO)
	a = m.M
	kM = *(*float64)(unsafe.Add(a, _consts[82]))
	cv = V + cu*24 + base.I32_trunc_sat_f64_u(kM)
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = U
	cy = cu
	goto aY
a2:
	cq = co
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[79])) = U
	cw = V
	goto aX
aV:
	w = 107
	gW = m.G0
	aZ = gW - 16
	m.G0 = aZ
	gX = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if gX&2 != 0 {
		goto a5
	}
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = gY
a6:
	g7 = 0
	cK = Fn1607(m, 1, g7)
	a = m.M
	kU = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(cJ+cK*24+base.I32_trunc_sat_f64_u(kU))+4)) = w
	cL = cK
a7:
	m.G0 = aZ + 16
	d = cL
	goto a
a5:
	gZ = 0
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, aZ, 1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	g0 = *(*int32)(unsafe.Add(a, _consts[79]))
	kR = *(*float64)(unsafe.Add(a, _consts[80]))
	cB = g0<<3 + base.I32_trunc_sat_f64_u(kR)
	cC = 2147483647
	if uint32(cB) < uint32(cC) {
		goto a8
	}
	cD = cC
a9:
	cE = X + cD
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(cE))) = w
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[79]))
	a0 = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = g2 + a0
	g3 = *(*int32)(unsafe.Add(a, _consts[76]))
	cF = Fn1722(m, W, a0, base.B2i32(g3&144 == g1))
	a = m.M
	if a0 < cF {
		goto s
	}
	kS = *(*float64)(unsafe.Add(a, _consts[80]))
	cG = X + base.I32_trunc_sat_f64_u(kS) + W<<3
	g4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if g4 != w {
		goto s
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if g5 == w {
		goto ba
	}
s:
	g6 = 0
	cH = Fn1607(m, 2, g6)
	a = m.M
	kT = *(*float64)(unsafe.Add(a, _consts[82]))
	cI = X + cH*24 + base.I32_trunc_sat_f64_u(kT)
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = W
	cL = cH
	goto a7
a8:
	cD = cB
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[79])) = W
	cJ = X
	goto a6
aE:
	iU = *(*int32)(unsafe.Add(a, _consts[73]))
	if iU <= x {
		goto t
	}
	iV = *(*int32)(unsafe.Add(a, _consts[73]))
	if iV <= x {
		en = -1
		goto u
	}
	lv = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lv, float64(0)) != 0 {
		goto bb
	}
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[0]))
	lw = *(*float64)(unsafe.Add(a, _consts[75]))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(iX+base.I32_trunc_sat_f64_u(lw)+x<<1)+4)))
	bj = iY
bc:
	if uint32(bj&-33+-91) < 4294967270 {
		goto t
	}
	i2 = 0
	eo = 2
	*(*int32)(unsafe.Add(a, _consts[72])) = Y + eo
	F = bj & 31
	i3 = m.G0
	bk = i3 - 16
	m.G0 = bk
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if i4&eo != 0 {
		goto bd
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ex = i5
be:
	je = 0
	ey = Fn1607(m, 1, je)
	a = m.M
	lB = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(ex+ey*24+base.I32_trunc_sat_f64_u(lB))+4)) = F
	ez = ey
bf:
	m.G0 = bk + 16
	d = ez
	goto a
aJ:
	t = Fn2059(m, 117)
	a = m.M
	if t < 0 {
		goto bg
	}
	iw = m.G0
	bf = iw - 16
	m.G0 = bf
	ix = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if ix&2 != 0 {
		goto bh
	}
	iy = *(*int32)(unsafe.Add(a, _consts[0]))
	d9 = iy
bi:
	iH = 0
	ea = Fn1607(m, 1, iH)
	a = m.M
	lq = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(d9+ea*24+base.I32_trunc_sat_f64_u(lq))+4)) = t
	eb = ea
bj:
	m.G0 = bf + 16
	d = eb
	goto a
aL:
	s = Fn2059(m, 120)
	a = m.M
	if s < 0 {
		goto bk
	}
	h7 = m.G0
	bb = h7 - 16
	m.G0 = bb
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if h8&2 != 0 {
		goto bl
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = h9
bm:
	ij = 0
	dO = Fn1607(m, 1, ij)
	a = m.M
	li = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(dN+dO*24+base.I32_trunc_sat_f64_u(li))+4)) = s
	dP = dO
bn:
	m.G0 = bb + 16
	d = dP
	goto a
aF:
	C = 12
	hV = m.G0
	a9 = hV - 16
	m.G0 = a9
	hW = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if hW&2 != 0 {
		goto bo
	}
	hX = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = hX
bp:
	h6 = 0
	dD = Fn1607(m, 1, h6)
	a = m.M
	le = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(dC+dD*24+base.I32_trunc_sat_f64_u(le))+4)) = C
	dE = dD
bq:
	m.G0 = a9 + 16
	d = dE
	goto a
aK:
	B = 11
	hJ = m.G0
	a7 = hJ - 16
	m.G0 = a7
	hK = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if hK&2 != 0 {
		goto br
	}
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = hL
bs:
	hU = 0
	ds = Fn1607(m, 1, hU)
	a = m.M
	la = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(dr+ds*24+base.I32_trunc_sat_f64_u(la))+4)) = B
	dt = ds
bt:
	m.G0 = a7 + 16
	d = dt
	goto a
aI:
	A = 9
	hx = m.G0
	a5 = hx - 16
	m.G0 = a5
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if hy&2 != 0 {
		goto bu
	}
	hz = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = hz
bv:
	hI = 0
	dh = Fn1607(m, 1, hI)
	a = m.M
	k6 = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(dg+dh*24+base.I32_trunc_sat_f64_u(k6))+4)) = A
	di = dh
bw:
	m.G0 = a5 + 16
	d = di
	goto a
aH:
	z = 13
	hl = m.G0
	a3 = hl - 16
	m.G0 = a3
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if hm&2 != 0 {
		goto bx
	}
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = hn
by:
	hw = 0
	c6 = Fn1607(m, 1, hw)
	a = m.M
	k2 = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c5+c6*24+base.I32_trunc_sat_f64_u(k2))+4)) = z
	c7 = c6
bz:
	m.G0 = a3 + 16
	d = c7
	goto a
aG:
	y = 10
	g9 = m.G0
	a1 = g9 - 16
	m.G0 = a1
	ha = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if ha&2 != 0 {
		goto bA
	}
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = hb
bB:
	hk = 0
	cV = Fn1607(m, 1, hk)
	a = m.M
	kY = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(cU+cV*24+base.I32_trunc_sat_f64_u(kY))+4)) = y
	cW = cV
bC:
	m.G0 = a1 + 16
	d = cW
	goto a
bA:
	hc = 0
	Z = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, a1, 1)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	hd = *(*int32)(unsafe.Add(a, _consts[79]))
	kV = *(*float64)(unsafe.Add(a, _consts[80]))
	cM = hd<<3 + base.I32_trunc_sat_f64_u(kV)
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto bD
	}
	cO = cN
bE:
	cP = aa + cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(cP))) = y
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[79]))
	a2 = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = hf + a2
	hg = *(*int32)(unsafe.Add(a, _consts[76]))
	cQ = Fn1722(m, Z, a2, base.B2i32(hg&144 == he))
	a = m.M
	if a2 < cQ {
		goto v
	}
	kW = *(*float64)(unsafe.Add(a, _consts[80]))
	cR = aa + base.I32_trunc_sat_f64_u(kW) + Z<<3
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if hh != y {
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if hi == y {
		goto bF
	}
v:
	hj = 0
	cS = Fn1607(m, 2, hj)
	a = m.M
	kX = *(*float64)(unsafe.Add(a, _consts[82]))
	cT = aa + cS*24 + base.I32_trunc_sat_f64_u(kX)
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = Z
	cW = cS
	goto bC
bD:
	cO = cM
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[79])) = Z
	cU = aa
	goto bB
bx:
	ho = 0
	ab = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, a3, 1)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	hp = *(*int32)(unsafe.Add(a, _consts[79]))
	kZ = *(*float64)(unsafe.Add(a, _consts[80]))
	cX = hp<<3 + base.I32_trunc_sat_f64_u(kZ)
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto bG
	}
	cZ = cY
bH:
	c0 = ac + cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c0))) = z
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[79]))
	a4 = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = hr + a4
	hs = *(*int32)(unsafe.Add(a, _consts[76]))
	c1 = Fn1722(m, ab, a4, base.B2i32(hs&144 == hq))
	a = m.M
	if a4 < c1 {
		goto w
	}
	k0 = *(*float64)(unsafe.Add(a, _consts[80]))
	c2 = ac + base.I32_trunc_sat_f64_u(k0) + ab<<3
	ht = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ht != z {
		goto w
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if hu == z {
		goto bI
	}
w:
	hv = 0
	c3 = Fn1607(m, 2, hv)
	a = m.M
	k1 = *(*float64)(unsafe.Add(a, _consts[82]))
	c4 = ac + c3*24 + base.I32_trunc_sat_f64_u(k1)
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = ab
	c7 = c3
	goto bz
bG:
	cZ = cX
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[79])) = ab
	c5 = ac
	goto by
bu:
	hA = 0
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, a5, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	hB = *(*int32)(unsafe.Add(a, _consts[79]))
	k3 = *(*float64)(unsafe.Add(a, _consts[80]))
	c8 = hB<<3 + base.I32_trunc_sat_f64_u(k3)
	c9 = 2147483647
	if uint32(c8) < uint32(c9) {
		goto bJ
	}
	da = c9
bK:
	db = ae + da
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(db))) = A
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[79]))
	a6 = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = hD + a6
	hE = *(*int32)(unsafe.Add(a, _consts[76]))
	dc = Fn1722(m, ad, a6, base.B2i32(hE&144 == hC))
	a = m.M
	if a6 < dc {
		goto x
	}
	k4 = *(*float64)(unsafe.Add(a, _consts[80]))
	dd = ae + base.I32_trunc_sat_f64_u(k4) + ad<<3
	hF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hF != A {
		goto x
	}
	hG = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if hG == A {
		goto bL
	}
x:
	hH = 0
	de = Fn1607(m, 2, hH)
	a = m.M
	k5 = *(*float64)(unsafe.Add(a, _consts[82]))
	df = ae + de*24 + base.I32_trunc_sat_f64_u(k5)
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = ad
	di = de
	goto bw
bJ:
	da = c8
	goto bK
bL:
	*(*int32)(unsafe.Add(a, _consts[79])) = ad
	dg = ae
	goto bv
br:
	hM = 0
	af = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, a7, 1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	hN = *(*int32)(unsafe.Add(a, _consts[79]))
	k7 = *(*float64)(unsafe.Add(a, _consts[80]))
	dj = hN<<3 + base.I32_trunc_sat_f64_u(k7)
	dk = 2147483647
	if uint32(dj) < uint32(dk) {
		goto bM
	}
	dl = dk
bN:
	dm = ag + dl
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(dm))) = B
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[79]))
	a8 = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = hP + a8
	hQ = *(*int32)(unsafe.Add(a, _consts[76]))
	dn = Fn1722(m, af, a8, base.B2i32(hQ&144 == hO))
	a = m.M
	if a8 < dn {
		goto y
	}
	k8 = *(*float64)(unsafe.Add(a, _consts[80]))
	do = ag + base.I32_trunc_sat_f64_u(k8) + af<<3
	hR = *(*int32)(unsafe.Add(a, uint32(do)))
	if hR != B {
		goto y
	}
	hS = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if hS == B {
		goto bO
	}
y:
	hT = 0
	dp = Fn1607(m, 2, hT)
	a = m.M
	k9 = *(*float64)(unsafe.Add(a, _consts[82]))
	dq = ag + dp*24 + base.I32_trunc_sat_f64_u(k9)
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = af
	dt = dp
	goto bt
bM:
	dl = dj
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[79])) = af
	dr = ag
	goto bs
bo:
	hY = 0
	ah = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, a9, 1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = *(*int32)(unsafe.Add(a, _consts[79]))
	lb = *(*float64)(unsafe.Add(a, _consts[80]))
	du = hZ<<3 + base.I32_trunc_sat_f64_u(lb)
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto bP
	}
	dw = dv
bQ:
	dx = ai + dw
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(dx))) = C
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[79]))
	ba = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = h1 + ba
	h2 = *(*int32)(unsafe.Add(a, _consts[76]))
	dy = Fn1722(m, ah, ba, base.B2i32(h2&144 == h0))
	a = m.M
	if ba < dy {
		goto z
	}
	lc = *(*float64)(unsafe.Add(a, _consts[80]))
	dz = ai + base.I32_trunc_sat_f64_u(lc) + ah<<3
	h3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if h3 != C {
		goto z
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if h4 == C {
		goto bR
	}
z:
	h5 = 0
	dA = Fn1607(m, 2, h5)
	a = m.M
	ld = *(*float64)(unsafe.Add(a, _consts[82]))
	dB = ai + dA*24 + base.I32_trunc_sat_f64_u(ld)
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = ah
	dE = dA
	goto bq
bP:
	dw = du
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[79])) = ah
	dC = ai
	goto bp
bk:
	if n|h != 0 {
		goto aj
	}
	D = 120
	ik = m.G0
	bd = ik - 16
	m.G0 = bd
	il = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if il&2 != 0 {
		goto bS
	}
	im = *(*int32)(unsafe.Add(a, _consts[0]))
	dY = im
bT:
	iv = 0
	dZ = Fn1607(m, 1, iv)
	a = m.M
	lm = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(dY+dZ*24+base.I32_trunc_sat_f64_u(lm))+4)) = D
	d0 = dZ
bU:
	m.G0 = bd + 16
	d = d0
	goto a
bl:
	ia = 0
	aj = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, bb, 1)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	ib = *(*int32)(unsafe.Add(a, _consts[79]))
	lf = *(*float64)(unsafe.Add(a, _consts[80]))
	dF = ib<<3 + base.I32_trunc_sat_f64_u(lf)
	dG = 2147483647
	if uint32(dF) < uint32(dG) {
		goto bV
	}
	dH = dG
bW:
	dI = ak + dH
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(dI))) = s
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[79]))
	bc = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = id + bc
	ie = *(*int32)(unsafe.Add(a, _consts[76]))
	dJ = Fn1722(m, aj, bc, base.B2i32(ie&144 == ic))
	a = m.M
	if bc < dJ {
		goto A
	}
	lg = *(*float64)(unsafe.Add(a, _consts[80]))
	dK = ak + base.I32_trunc_sat_f64_u(lg) + aj<<3
	ig = *(*int32)(unsafe.Add(a, uint32(dK)))
	if ig != s {
		goto A
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if ih == s {
		goto bX
	}
A:
	ii = 0
	dL = Fn1607(m, 2, ii)
	a = m.M
	lh = *(*float64)(unsafe.Add(a, _consts[82]))
	dM = ak + dL*24 + base.I32_trunc_sat_f64_u(lh)
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = aj
	dP = dL
	goto bn
bV:
	dH = dF
	goto bW
bX:
	*(*int32)(unsafe.Add(a, _consts[79])) = aj
	dN = ak
	goto bm
bS:
	in = 0
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, bd, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	io = *(*int32)(unsafe.Add(a, _consts[79]))
	lj = *(*float64)(unsafe.Add(a, _consts[80]))
	dQ = io<<3 + base.I32_trunc_sat_f64_u(lj)
	dR = 2147483647
	if uint32(dQ) < uint32(dR) {
		goto bY
	}
	dS = dR
bZ:
	dT = am + dS
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(dT))) = D
	ip = 0
	iq = *(*int32)(unsafe.Add(a, _consts[79]))
	be = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = iq + be
	ir = *(*int32)(unsafe.Add(a, _consts[76]))
	dU = Fn1722(m, al, be, base.B2i32(ir&144 == ip))
	a = m.M
	if be < dU {
		goto B
	}
	lk = *(*float64)(unsafe.Add(a, _consts[80]))
	dV = am + base.I32_trunc_sat_f64_u(lk) + al<<3
	is = *(*int32)(unsafe.Add(a, uint32(dV)))
	if is != D {
		goto B
	}
	it = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if it == D {
		goto b0
	}
B:
	iu = 0
	dW = Fn1607(m, 2, iu)
	a = m.M
	ll = *(*float64)(unsafe.Add(a, _consts[82]))
	dX = am + dW*24 + base.I32_trunc_sat_f64_u(ll)
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = al
	d0 = dW
	goto bU
bY:
	dS = dQ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, _consts[79])) = al
	dY = am
	goto bT
bg:
	if n|h != 0 {
		goto ai
	}
	E = 117
	iI = m.G0
	bh = iI - 16
	m.G0 = bh
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if iJ&2 != 0 {
		goto b1
	}
	iK = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = iK
b2:
	iT = 0
	el = Fn1607(m, 1, iT)
	a = m.M
	lu = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(ek+el*24+base.I32_trunc_sat_f64_u(lu))+4)) = E
	em = el
b3:
	m.G0 = bh + 16
	d = em
	goto a
bh:
	iz = 0
	an = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, bf, 1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	iA = *(*int32)(unsafe.Add(a, _consts[79]))
	ln = *(*float64)(unsafe.Add(a, _consts[80]))
	d1 = iA<<3 + base.I32_trunc_sat_f64_u(ln)
	d2 = 2147483647
	if uint32(d1) < uint32(d2) {
		goto b4
	}
	d3 = d2
b5:
	d4 = ao + d3
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d4))) = t
	iB = 0
	iC = *(*int32)(unsafe.Add(a, _consts[79]))
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = iC + bg
	iD = *(*int32)(unsafe.Add(a, _consts[76]))
	d5 = Fn1722(m, an, bg, base.B2i32(iD&144 == iB))
	a = m.M
	if bg < d5 {
		goto C
	}
	lo = *(*float64)(unsafe.Add(a, _consts[80]))
	d6 = ao + base.I32_trunc_sat_f64_u(lo) + an<<3
	iE = *(*int32)(unsafe.Add(a, uint32(d6)))
	if iE != t {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if iF == t {
		goto b6
	}
C:
	iG = 0
	d7 = Fn1607(m, 2, iG)
	a = m.M
	lp = *(*float64)(unsafe.Add(a, _consts[82]))
	d8 = ao + d7*24 + base.I32_trunc_sat_f64_u(lp)
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = an
	eb = d7
	goto bj
b4:
	d3 = d1
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[79])) = an
	d9 = ao
	goto bi
b1:
	iL = 0
	ap = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, bh, 1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	iM = *(*int32)(unsafe.Add(a, _consts[79]))
	lr = *(*float64)(unsafe.Add(a, _consts[80]))
	ec = iM<<3 + base.I32_trunc_sat_f64_u(lr)
	ed = 2147483647
	if uint32(ec) < uint32(ed) {
		goto b7
	}
	ee = ed
b8:
	ef = aq + ee
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ef))) = E
	iN = 0
	iO = *(*int32)(unsafe.Add(a, _consts[79]))
	bi = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = iO + bi
	iP = *(*int32)(unsafe.Add(a, _consts[76]))
	eg = Fn1722(m, ap, bi, base.B2i32(iP&144 == iN))
	a = m.M
	if bi < eg {
		goto D
	}
	ls = *(*float64)(unsafe.Add(a, _consts[80]))
	eh = aq + base.I32_trunc_sat_f64_u(ls) + ap<<3
	iQ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if iQ != E {
		goto D
	}
	iR = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if iR == E {
		goto b9
	}
D:
	iS = 0
	ei = Fn1607(m, 2, iS)
	a = m.M
	lt = *(*float64)(unsafe.Add(a, _consts[82]))
	ej = aq + ei*24 + base.I32_trunc_sat_f64_u(lt)
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ap
	em = ei
	goto b3
b7:
	ee = ec
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[79])) = ap
	ek = aq
	goto b2
t:
	if n|h != 0 {
		goto ah
	}
	jf = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = Y
	G = 92
	jg = m.G0
	bm = jg - 16
	m.G0 = bm
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if jh&2 != 0 {
		goto ca
	}
	ji = *(*int32)(unsafe.Add(a, _consts[0]))
	eI = ji
cb:
	jr = 0
	eJ = Fn1607(m, 1, jr)
	a = m.M
	lF = *(*float64)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(eI+eJ*24+base.I32_trunc_sat_f64_u(lF))+4)) = G
	eK = eJ
cc:
	m.G0 = bm + 16
	d = eK
	goto a
u:
	bj = en
	goto bc
bb:
	iZ = 0
	i0 = *(*int32)(unsafe.Add(a, _consts[0]))
	lx = *(*float64)(unsafe.Add(a, _consts[75]))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(i0+base.I32_trunc_sat_f64_u(lx)+x)+4)))
	en = i1
	goto u
bd:
	i6 = 0
	ar = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, bk, 1)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	i7 = *(*int32)(unsafe.Add(a, _consts[79]))
	ly = *(*float64)(unsafe.Add(a, _consts[80]))
	ep = i7<<3 + base.I32_trunc_sat_f64_u(ly)
	eq = 2147483647
	if uint32(ep) < uint32(eq) {
		goto cd
	}
	er = eq
ce:
	es = as + er
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(es))) = F
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[79]))
	bl = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = i9 + bl
	ja = *(*int32)(unsafe.Add(a, _consts[76]))
	et = Fn1722(m, ar, bl, base.B2i32(ja&144 == i8))
	a = m.M
	if bl < et {
		goto E
	}
	lz = *(*float64)(unsafe.Add(a, _consts[80]))
	eu = as + base.I32_trunc_sat_f64_u(lz) + ar<<3
	jb = *(*int32)(unsafe.Add(a, uint32(eu)))
	if jb != F {
		goto E
	}
	jc = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if jc == F {
		goto cf
	}
E:
	jd = 0
	ev = Fn1607(m, 2, jd)
	a = m.M
	lA = *(*float64)(unsafe.Add(a, _consts[82]))
	ew = as + ev*24 + base.I32_trunc_sat_f64_u(lA)
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = ar
	ez = ev
	goto bf
cd:
	er = ep
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[79])) = ar
	ex = as
	goto be
ca:
	jj = 0
	at = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, bm, 1)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	jk = *(*int32)(unsafe.Add(a, _consts[79]))
	lC = *(*float64)(unsafe.Add(a, _consts[80]))
	eA = jk<<3 + base.I32_trunc_sat_f64_u(lC)
	eB = 2147483647
	if uint32(eA) < uint32(eB) {
		goto cg
	}
	eC = eB
ch:
	eD = au + eC
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(eD))) = G
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[79]))
	bn = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = jm + bn
	jn = *(*int32)(unsafe.Add(a, _consts[76]))
	eE = Fn1722(m, at, bn, base.B2i32(jn&144 == jl))
	a = m.M
	if bn < eE {
		goto F
	}
	lD = *(*float64)(unsafe.Add(a, _consts[80]))
	eF = au + base.I32_trunc_sat_f64_u(lD) + at<<3
	jo = *(*int32)(unsafe.Add(a, uint32(eF)))
	if jo != G {
		goto F
	}
	jp = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if jp == G {
		goto ci
	}
F:
	jq = 0
	eG = Fn1607(m, 2, jq)
	a = m.M
	lE = *(*float64)(unsafe.Add(a, _consts[82]))
	eH = au + eG*24 + base.I32_trunc_sat_f64_u(lE)
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = at
	eK = eG
	goto cc
cg:
	eC = eA
	goto ch
ci:
	*(*int32)(unsafe.Add(a, _consts[79])) = at
	eI = au
	goto cb
aN:
	eL = b + 352
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = 2
	eM = 3
	*(*float64)(unsafe.Add(a, uint32(eL))) = base.F64_convert_i32_u((base.B2i32(c == 126) | (base.B2i32(c == 96) | (base.B2i32(c == 94) | (base.B2i32(uint32(c+-58) < 7) | (base.B2i32(c == 46) | (base.B2i32(uint32(c+-36) < uint32(eM)) | base.B2i32(uint32(c+-42) < uint32(eM)) | base.B2i32(c&-3 == 33))))))) & 1)
	lG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	fy = lG
	goto aO
aP:
	jx = 0
	jy = *(*int32)(unsafe.Add(a, _consts[0]))
	lK = *(*float64)(unsafe.Add(a, _consts[75]))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(jy+base.I32_trunc_sat_f64_u(lK)+u)+4)))
	l = jz
	goto o
aQ:
	jF = 0
	jG = *(*int32)(unsafe.Add(a, _consts[0]))
	lN = *(*float64)(unsafe.Add(a, _consts[75]))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG+base.I32_trunc_sat_f64_u(lN)+bo)+4)))
	bp = jH
	goto aR
aS:
	jO = 0
	av = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, bq, 1)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	jP = *(*int32)(unsafe.Add(a, _consts[79]))
	lO = *(*float64)(unsafe.Add(a, _consts[80]))
	eP = jP<<3 + base.I32_trunc_sat_f64_u(lO)
	eQ = 2147483647
	if uint32(eP) < uint32(eQ) {
		goto cj
	}
	eR = eQ
ck:
	eS = aw + eR
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(eS))) = i
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[79]))
	br = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = jR + br
	jS = *(*int32)(unsafe.Add(a, _consts[76]))
	eT = Fn1722(m, av, br, base.B2i32(jS&144 == jQ))
	a = m.M
	if br < eT {
		goto G
	}
	lP = *(*float64)(unsafe.Add(a, _consts[80]))
	eU = aw + base.I32_trunc_sat_f64_u(lP) + av<<3
	jT = *(*int32)(unsafe.Add(a, uint32(eU)))
	if jT != i {
		goto G
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if jU == i {
		goto cl
	}
G:
	jV = 0
	eV = Fn1607(m, 2, jV)
	a = m.M
	lQ = *(*float64)(unsafe.Add(a, _consts[82]))
	eW = aw + eV*24 + base.I32_trunc_sat_f64_u(lQ)
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = av
	eZ = eV
	goto aU
cj:
	eR = eP
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[79])) = av
	eX = aw
	goto aT
ab:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(o+ax<<1)+4)))
	bu = j5
	goto ac
ad:
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(o+ay<<1)+4)))
	bv = j7
	goto ae
Y:
	kb = 0
	aA = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn1609(m, bw, 1)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	kc = *(*int32)(unsafe.Add(a, _consts[79]))
	lS = *(*float64)(unsafe.Add(a, _consts[80]))
	e1 = kc<<3 + base.I32_trunc_sat_f64_u(lS)
	e2 = 2147483647
	if uint32(e1) < uint32(e2) {
		goto cm
	}
	e3 = e2
cn:
	e4 = aB + e3
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e4))) = f
	kd = 0
	ke = *(*int32)(unsafe.Add(a, _consts[79]))
	bx = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = ke + bx
	kf = *(*int32)(unsafe.Add(a, _consts[76]))
	e5 = Fn1722(m, aA, bx, base.B2i32(kf&144 == kd))
	a = m.M
	if bx < e5 {
		goto H
	}
	lT = *(*float64)(unsafe.Add(a, _consts[80]))
	e6 = aB + base.I32_trunc_sat_f64_u(lT) + aA<<3
	kg = *(*int32)(unsafe.Add(a, uint32(e6)))
	if kg != f {
		goto H
	}
	kh = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if kh == f {
		goto co
	}
H:
	ki = 0
	e7 = Fn1607(m, 2, ki)
	a = m.M
	lU = *(*float64)(unsafe.Add(a, _consts[82]))
	e8 = aB + e7*24 + base.I32_trunc_sat_f64_u(lU)
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = aA
	fb = e7
	goto aa
cm:
	e3 = e1
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[79])) = aA
	e9 = aB
	goto Z
}
func Fn1825(m *base.Module) int32 {
	b := m.M
	var aC, a, h, aD, i, j, k, f, d, aE, aF, aG, c, g, l, n int32
	var o, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, p int32
	var q, r, s, t, u, e, a2, v, w, x, y, a3, a4, z, A, B int64
	var C, a5, a6, D, E, F, G, a7, a8, H, I, J, K, a9, ba, L int64
	var N, O, P, bb, bc, Q, R, S, T, bd, be, U, V, W, X, bf int64
	var bg, Y, Z, aa, ab, bh, bi, ac, ad, ae, af, bj, bk, ag, ah, ai int64
	var aj, bl, bm, ak, al, am, an, bn, bo, ao, ap, aq, ar, bp, bq, as int64
	var at, au, av, br, bs, aw, ax, bt, bu, bv, bw, ay, az, bx, by, bz int64
	var bA, aA, aB, bB, bC, bD, bE int64
	_ = aX
	aC = m.G0
	a = aC - 1392
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[86]))
	if h != 0 {
		p = h
		goto b
	}
	aD = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[9]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[10])))
	aE = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[11])))
	if uint32(aE) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[10]))) = d + k
	aF = *(*int32)(unsafe.Add(b, _consts[12]))
	*(*uint8)(unsafe.Add(b, uint32(aF+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = aD + c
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
	*(*int32)(unsafe.Add(b, _consts[86])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(c)
	q = 4678154794861330432
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = q
	r = 4679867284221591552
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = u
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = e
	Fn1814(m, a+1312, a+816, a+800, a+784, a+768, 3)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	v = 4677274086047481856
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = w
	x = 4679865634954149888
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = y
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a4
	Fn1811(m, a+1312, a+752, a+736, a+720, 10)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = A
	B = 4679863985686708224
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = C
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a6
	Fn1811(m, a+1312, a+704, a+688, a+672, 10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = E
	F = 4679866734465777664
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = G
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a8
	Fn1811(m, a+1312, a+656, a+640, a+624, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	H = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = I
	J = 4679862336419266560
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = K
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ba
	Fn1811(m, a+1312, a+608, a+592, a+576, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	L = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = N
	O = 4679861786663452672
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = P
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bc
	Fn1811(m, a+1312, a+560, a+544, a+528, 10)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = R
	S = 4679863435930894336
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = T
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = be
	Fn1811(m, a+1312, a+512, a+496, a+480, 10)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = 4678170188024119296
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = V
	W = 4679866184709963776
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = X
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bg
	Fn1811(m, a+1312, a+464, a+448, a+432, 10)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = 4678178984117141504
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Z
	aa = 4679868933489033216
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ab
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bi
	Fn1811(m, a+1312, a+416, a+400, a+384, 10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ac = 4678181183140397056
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ad
	ae = 4679862886175080448
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = af
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bk
	Fn1811(m, a+1312, a+368, a+352, a+336, 10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ag = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ah
	ai = 4679868383733219328
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aj
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bm
	Fn1811(m, a+1312, a+320, a+304, a+288, 10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ak = 4677890912070664192
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = al
	am = 4679867833977405440
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = an
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bo
	Fn1811(m, a+1312, a+272, a+256, a+240, 10)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ao = 4678199874838069248
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ap
	aq = 4679864535442522112
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ar
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bq
	Fn1811(m, a+1312, a+224, a+208, a+192, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	as = 4678215268000858112
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = at
	au = 4679865085198336000
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = av
	br = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bs
	Fn1811(m, a+1312, a+176, a+160, a+144, 10)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aw = 4679861236907638784
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aw
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ax
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bu
	bv = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bv
	bw = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bw
	Fn1811(m, a+1312, a+128, a+112, a+96, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 4635329916471083008
	aW = *(*int32)(unsafe.Add(b, _consts[90]))
	if aW != 0 {
		goto g
	}
	aX = Fn1824(m)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ay
	az = 4679804062302994432
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = az
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ay
	Fn1811(m, a+1312, a+80, a+64, a+48, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aA = 4676832082373115904
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aB
	*(*int64)(unsafe.Add(b, uint32(a))) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aB
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bC
	bD = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bD
	bE = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bE
	Fn1811(m, a+1312, a+32, a+16, a, 2)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[86]))
	p = a1
b:
	m.G0 = a + 1392
	return p
c:
	aG = Fn3696(m, k, j)
	b = m.M
	c = aG
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1829(m *base.Module) int32 {
	b := m.M
	var au, a, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP int32
	var c, d, e, f, g, h, i, aQ, aR, j, k, l, n, aS, aT, o int64
	var p, q, r, aU, aV, s, t, u, v, aW, aX, w, x, y, z, aY int64
	var aZ, A, B, C, D, a0, a1, E, F, G, H, a2, a3, I, J, K int64
	var L, a4, a5, N, O, P, Q, a6, a7, R, S, T, U, a8, a9, V int64
	var W, X, Y, ba, bb, Z, aa, ab, ac, bc, bd, ad, ae, af, ag, be int64
	var bf, ah, ai, aj, ak, bg, bh, al, am, an, ao, bi, bj, ap, aq, ar int64
	var as, bk, bl, at, bm, bn, bo, bp, bq int64
	au = m.G0
	a = au - 1424
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	av = *(*int32)(unsafe.Add(b, _consts[93]))
	if av != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[93])) = 1
	d = 4679805161814622208
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e
	Fn1767(m, a+1408, a+816)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = f
	g = 4678170188024119296
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = g
	h = 4679899170058797056
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = i
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aR
	Fn1531(m, a+1344, a+800, a+784, a+768, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = 4678181183140397056
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = k
	l = 4679894772012285952
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = n
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aT
	Fn1531(m, a+1344, a+752, a+736, a+720, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = 4678530827838029824
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = p
	q = 4679897520791355392
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = q
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aV
	Fn1531(m, a+1344, a+704, a+688, a+672, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = 4678533026861285376
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = t
	u = 4679892572989030400
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = v
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aX
	Fn1531(m, a+1344, a+656, a+640, a+624, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 4678535225884540928
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = x
	y = 4679898070547169280
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = z
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aZ
	Fn1531(m, a+1344, a+608, a+592, a+576, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = 4677301573838176256
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = B
	C = 4679899719814610944
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = D
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a1
	Fn1531(m, a+1344, a+560, a+544, a+528, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	E = 4677294976768409600
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = F
	G = 4679898620302983168
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = H
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a3
	Fn1531(m, a+1344, a+512, a+496, a+480, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	I = 4678536325396168704
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = J
	K = 4679895321768099840
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = L
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a5
	Fn1531(m, a+1344, a+464, a+448, a+432, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	N = 4678538524419424256
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = O
	P = 4679906866640191488
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = Q
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a7
	Fn1531(m, a+1344, a+416, a+400, a+384, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = 4677286180675387392
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	T = 4679895871523913728
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = U
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a9
	Fn1531(m, a+1344, a+368, a+352, a+336, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	V = 4678539623931052032
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = W
	X = 4679896421279727616
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Y
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bb
	Fn1531(m, a+1344, a+320, a+304, a+288, 10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = 4677275185559109632
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aa
	ab = 4679894222256472064
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ac
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bd
	Fn1531(m, a+1344, a+272, a+256, a+240, 10)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ad = 4678542922465935360
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ae
	af = 4679893672500658176
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	be = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bf
	Fn1531(m, a+1344, a+224, a+208, a+192, 10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ah = 4678546221000818688
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ai
	aj = 4679893122744844288
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ak
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bh
	Fn1531(m, a+1344, a+176, a+160, a+144, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	al = 4677309270419570688
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = am
	an = 4679896971035541504
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ao
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bj
	Fn1531(m, a+1344, a+128, a+112, a+96, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ap = 4677323564070731776
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aq
	ar = 4679907416396005376
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = as
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bl
	Fn1531(m, a+1344, a+80, a+64, a+48, 10)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = 4645322278144311296
	aN = Fn1830(m)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(aN)
	at = 7
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = at
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = bq
	Fn1531(m, a+1344, a+32, a+16, a, 0)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = a + 1424
	return 73760
a:
	return 0
}
func Fn1872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bQ, b, bR, bS, x, O, aq, i, y, P, ar, as, at, au, n, Q int32
	var av, R, aw, ax, ay, az, z, S, o, aA, aB, aC, T, U, aD, aE int32
	var aF, aG, aH, V, aI, A, aJ, bT, aK, W, B, bU, aL, X, aM, aN int32
	var p, aO, aP, g, d, c, e, C, bV, Y, q, aQ, aR, aS, aT, D int32
	var aU, bW, bX, aV, aW, r, Z, bY, aX, bZ, aY, aZ, b0, a0, E, b1 int32
	var aa, ab, F, a1, a2, b2, G, ac, H, b3, a3, s, a4, a5, b4, a6 int32
	var a7, b5, a8, ad, b6, b7, a9, ae, ba, bb, t, bc, b8, b9, af, ag int32
	var ah, ca, bd, cb, j, cc, be, cd, ce, cf, I, ai, cg, ch, bf, bg int32
	var bh, bi, bj, J, ci, aj, ak, cj, bk, bl, ck, K, bm, cl, bn, bo int32
	var cm, bp, bq, al, br, cn, co, cp, cq, cr, cs, ct, cu, cv, L, u int32
	var bs, cw, cx, cy, cz, cA, bt, cB, cC, cD, cE, cF, v, k, bu, bv int32
	var cG, bw, bx, by, cH, bz, bA, cI, bB, bC, cJ, cK, cL, bD, cM, cN int32
	var am, cO, cP, cQ, an, cR, cS, bE, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, h, bF, bG, c2, c3, c4, c5, bH, bI, c6, c7, bJ int64
	var c8, c9, bK, da, db, dc, bL, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, ao, dn, do, bM int64
	var f, ap, dp, w, l, bN, bO, dq, N, bP float64
	_ = cC
	bQ = m.G0
	b = bQ - 272
	m.G0 = b
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bR == 7 {
		goto t
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	Fn1767(m, b+256, b+208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c1
t:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(h)
	if x == 5 {
		g = 0
		goto h
	}
	O = base.I32_trunc_sat_f64_u(f)
	aq = 2147483647
	if uint32(O) < uint32(aq) {
		goto u
	}
	i = aq
v:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(y+O)))
	if x != 67 {
		goto w
	}
	ar = 1
	as = P << (uint(ar) % 32)
	if ar <= as {
		goto x
	}
	p = 374761393
f:
	aO = (int32(uint32(p)>>15) ^ p) * -2048144777
	aP = (int32(uint32(aO)>>13) ^ aO) * -1028477379
	g = int32(uint32(aP)>>16) ^ aP
h:
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(ap)
	if d == 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + d
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if C != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ap
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = bV * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = Y + q
	if x != 5 {
		goto z
	}
	if Y < 1 {
		goto a
	}
	aR = base.I32_trunc_sat_f64_u(f)
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto A
	}
	aT = aS
B:
	D = q
C:
	aU = c + D
	bW = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if bW != aT {
		goto D
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aU+18))))
	if bX&255 == 5 {
		j = D
		goto d
	}
D:
	aV = D + 20
	if aV < aQ {
		D = aV
		goto C
	}
a:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = da
	br = base.I32_wrap_i64(bK)
	if br == 7 {
		goto i
	}
	if br != 33 {
		goto E
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	Fn1817(m, b+256, b+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(bL+-1) {
		goto F
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+256))
	bO = float64(0)
	N = base.F64_convert_i32_u(base.F64_gt(bN, bO) | base.F64_lt(bN, bO) ^ 1)
g:
	if base.F64_ne(N, float64(0)) != 0 {
		goto G
	}
H:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = Fn1532(m, b+16, b, g, 10)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	v = ct
	k = cu
j:
	bu = v + d
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(l3)))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+6)))
	if cG != 0 {
		goto I
	}
	bw = v + bv + k*20
	*(*uint8)(unsafe.Add(a, uint32(bw)+17)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(bw)+8)) = bP
J:
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cH = 0
	bz = *(*int32)(unsafe.Add(a, _consts[55]))
	if bz == cH {
		goto b
	}
	bA = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bz) {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, _consts[56]))
	bB = int32(uint32(d) >> 5)
	bC = cI + bB&134217472 + bB&224
	dn = *(*int64)(unsafe.Add(a, uint32(bC)))
	do = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if dn&(int64(1)<<(uint(base.I64_extend_i32_u(bA))%64))&(do^-1) == 0 {
		goto L
	}
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[57]))
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(d)>>9)))) = uint8(cK)
L:
	cL = *(*int32)(unsafe.Add(a, _consts[12]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cL+bA))))
	if bD == 7 {
		goto b
	}
	if bD == 246 {
		goto b
	}
	cM = 7
	cN = *(*int32)(unsafe.Add(a, _consts[94]))
	am = int32(uint32(d) >> 13)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+am))))
	switch cO + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
b:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	m.G0 = b + 272
	return
c:
	return
u:
	i = O
	goto v
w:
	V = P + i
	if P < 4 {
		W = 374761393
		B = i
		goto O
	}
	aI = 374761393
	A = i
P:
	aJ = A + 4
	bT = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	aK = base.I32_rotl(bT*-1028477379+aI, int32(17)) * 668265263
	if A+8 <= V {
		aI = aK
		A = aJ
		goto P
	}
	W = aK
	B = aJ
O:
	if V == B {
		X = W
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	aL = -1
	X = base.I32_rotl(bU&int32(int64(aL<<(uint((V-B)<<3)%32))^int64(aL))*-1028477379+W, int32(17)) * 668265263
Q:
	aM = (int32(uint32(X)>>15) ^ X) * -2048144777
	aN = (int32(uint32(aM)>>13) ^ aM) * -1028477379
	g = int32(uint32(aN)>>16) ^ aN
	goto h
x:
	at = as + i
	au = 0
	n = i + 2
	Q = au
	av = au
	R = 374761393
R:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(y+n+2))))
	ax = int32(int64(aw&255<<(uint(Q)%32)) | int64(av))
	ay = Q + 8
	if ay != 32 {
		z = ay
		S = ax
		o = R
		goto S
	}
	az = 0
	z = az
	S = az
	o = base.I32_rotl(ax*-1028477379+R, int32(17)) * 668265263
S:
	aA = int32(uint32(aw) >> 8)
	if aA == 0 {
		T = z
		U = S
		goto T
	}
	aB = int32(int64(aA<<(uint(z)%32)) | int64(S))
	aC = z + 8
	if aC == 32 {
		goto U
	}
	T = aC
	U = aB
T:
	if at <= n {
		goto V
	}
	aF = T
	aG = U
	aH = o
W:
	n = n + 2
	Q = aF
	av = aG
	R = aH
	goto R
V:
	if T == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(U*-1028477379+o, int32(17)) * 668265263
	goto f
U:
	aD = base.I32_rotl(aB*-1028477379+o, int32(17)) * 668265263
	aE = 0
	if n < at {
		aF = aE
		aG = aE
		aH = aD
		goto W
	}
	p = aD
	goto f
k:
	Fn3694(m, 42, 26664)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3694(m, 42, 26608)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = L + -1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bs != 0 {
		goto X
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+cw+u*20+16))))
	if cx&2 != 0 {
		goto l
	}
	goto k
Y:
	L = ai + 1
	goto e
m:
	if al != 0 {
		L = al
		goto e
	}
	goto a
n:
	if base.F64_lt(l, float64(0)) != 0 {
		goto Z
	}
	bp = 2147483647
aa:
	if base.F64_ne(l, l) != 0 {
		goto ab
	}
	bq = bp
ac:
	al = bq
	goto m
y:
	if x != 5 {
		goto ad
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if be == 0 {
		goto a
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[59]))
	cf = *(*int32)(unsafe.Add(a, uint32(c+ce+C*24)+8))
	I = cf + c + 17
	ai = cd
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(I+-5)))
	if cg != base.I32_trunc_sat_f64_u(f) {
		goto af
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ch&255 == 5 {
		goto Y
	}
af:
	bf = ai + 1
	if be != bf {
		I = I + 12
		ai = bf
		goto ae
	}
	goto a
d:
	if j == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-cc), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto n
	}
	al = base.I32_trunc_sat_f64_s(l)
	goto m
z:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aW&8 != 0 {
		goto ag
	}
	if Y < 1 {
		goto a
	}
	r = q
ah:
	Z = c + r
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bY != g {
		goto ai
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aX == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto d
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(Z+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(aX)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	bZ = Fn3787(m, b+112, b+96)
	a = m.M
	if bZ != 0 {
		j = r
		goto d
	}
ai:
	aY = r + 20
	if aY < aQ {
		r = aY
		goto ah
	}
	goto a
A:
	aT = aR
	goto B
ag:
	if aW&32 == 0 {
		goto aj
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c5
	aZ = b + 256
	b0 = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*float64)(unsafe.Add(a, uint32(b+160)))
	E = a0 + base.I32_trunc_sat_f64_u(dp)
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aa = a0 + b1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	F = ab & 31
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	a2 = int32(1) << (uint(ab) % 32)
	if a2 < 16 {
		G = b0
		goto o
	}
	if 15 < uint32(F) {
		goto ak
	}
	w = base.F64_convert_i32_u(int32(5) << (uint(F) % 32))
al:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto p
	}
	G = base.I32_trunc_sat_f64_s(w)
o:
	ac = int32(int64(aa) + int64(int32(20)<<(uint(ab)%32)))
	if G == 0 {
		goto am
	}
	base.MemoryFill(m, ac, int32(0), G)
am:
	if a1 < 1 {
		goto an
	}
	H = 0
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(aa+H*20)))
	a3 = b3
ap:
	s = a3 & int32(int64(int32(2)<<(uint(F)%32))+int64(int32(-1)))
	if a2 < 32769 {
		goto aq
	}
	a4 = 2
	a5 = ac + int32(uint32(s)>>(uint(a4)%32))*20 + s<<(uint(a4)%32)&12
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b4 != 0 {
		goto q
	}
	a6 = H + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	ad = a6
ar:
	if ad != a1 {
		H = ad
		goto ao
	}
an:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(aZ))) = bH
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = bH
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	b7 = b6 & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(b7)
aj:
	a9 = c + q
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+19)))
	ba = int32(int64(a9) + int64(int32(20)<<(uint(ae)%32)))
	bb = g
as:
	t = bb & int32(int64(int32(2)<<(uint(ae)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ae)%32) < 32769 {
		goto at
	}
	bc = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(ba+int32(uint32(t)>>(uint(bc)%32))*20+t<<(uint(bc)%32)&12)))
	af = b8
au:
	if af == 0 {
		goto a
	}
	ag = q + -20 + af*20
	ah = c + ag
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca != g {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bd == base.I32_trunc_sat_f64_u(f) {
		j = ag
		goto d
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	cb = Fn3787(m, b+144, b+128)
	a = m.M
	if cb != 0 {
		j = ag
		goto d
	}
av:
	bb = t + 1
	goto as
p:
	b2 = Fn3683(m, w)
	a = m.M
	G = b2
	goto o
ak:
	w = base.F64_convert_i32_s(int32(10) << (uint(F) % 32))
	goto al
aw:
	a8 = H + 1
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(a8)
	ad = a8
	goto ar
q:
	a3 = s + 1
	goto ap
aq:
	a7 = ac + s>>3*20 + s<<1&14
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if b5 == 0 {
		goto aw
	}
	goto q
at:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(ba+t>>3*20+t<<1&14))))
	af = b9
	goto au
ad:
	if C == 1 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	bh = C * 24
	bi = bg + bh
	bj = c + bi
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+6)))
	if 11 < uint32(J) {
		goto ax
	}
	if J == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	aj = c + ci + 8
	ak = 0
ay:
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cj == g {
		goto az
	}
	bk = ak + 1
	if J != bk {
		aj = aj + 12
		ak = bk
		goto ay
	}
	goto a
r:
	cl = *(*int32)(unsafe.Add(a, uint32(c+bm+bh)+8))
	bn = c + cl + K*12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == base.I32_trunc_sat_f64_u(f) {
		L = K
		goto e
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(bn+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bo)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	cm = Fn3787(m, b+192, b+176)
	a = m.M
	if cm == 0 {
		goto a
	}
	L = K
	goto e
az:
	K = ak + 1
	bm = bg
	goto r
ax:
	bl = Fn2050(m, bi, J, g)
	a = m.M
	if bl == 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[59]))
	K = bl
	bm = ck
	goto r
Z:
	bp = -2147483648
	goto aa
ab:
	bq = 0
	goto ac
i:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(dq))+4)))
	N = base.F64_convert_i32_u(cs & 1)
	goto g
E:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	Fn1767(m, b+240, b+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cq != 7 {
		goto H
	}
	goto i
F:
	if base.B2i32(bL == 0) != 0 {
		N = base.F64_convert_i32_u(int32(1))
		goto g
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = de
	co = Fn3680(m, b+48)
	a = m.M
	N = base.F64_convert_i32_u(base.B2i32(co == 0))
	goto g
l:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cB&16 == 0 {
		goto aA
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cD + 1
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = 10
	*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20)+16)) = uint8(cF)
	v = c
	k = u
	goto j
X:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[59]))
	cA = *(*int32)(unsafe.Add(a, uint32(c+cz+bs*24)+8))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+cA+u*12+16))))
	if bt&2 == cy {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ap
	if bt == 10 {
		v = c
		k = u
		goto j
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	Fn1533(m, b+256, b+80)
	a = m.M
	goto l
I:
	bx = v + bv
	by = k << 3
	*(*float64)(unsafe.Add(a, uint32(bx+by+k&-8+8))) = bP
	*(*uint8)(unsafe.Add(a, uint32(bx+k+by&-64))) = uint8(ao)
	goto J
s:
	cV = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(d)>>4)))) = uint8(cM)
	goto b
N:
	if d&8191 != 0 {
		goto b
	}
	goto s
M:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[96]))
	an = cQ + am*12
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if cR&8 == cP {
		bE = am
		goto aB
	}
	cS = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bE = cS
aB:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	cU = base.I32_rem_u_s(d-bE<<13, cT)
	if cU == 0 {
		goto s
	}
	goto b
	goto b
}
func Fn1874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bQ, b, bR, bS, x, O, aq, i, y, P, ar, as, at, au, n, Q int32
	var av, R, aw, ax, ay, az, z, S, o, aA, aB, aC, T, U, aD, aE int32
	var aF, aG, aH, V, aI, A, aJ, bT, aK, W, B, bU, aL, X, aM, aN int32
	var p, aO, aP, g, d, c, e, C, bV, Y, q, aQ, aR, aS, aT, D int32
	var aU, bW, bX, aV, aW, r, Z, bY, aX, bZ, aY, aZ, b0, a0, E, b1 int32
	var aa, ab, F, a1, a2, b2, G, ac, H, b3, a3, s, a4, a5, b4, a6 int32
	var a7, b5, a8, ad, b6, b7, a9, ae, ba, bb, t, bc, b8, b9, af, ag int32
	var ah, ca, bd, cb, j, cc, be, cd, ce, cf, I, ai, cg, ch, bf, bg int32
	var bh, bi, bj, J, ci, aj, ak, cj, bk, bl, ck, K, bm, cl, bn, bo int32
	var cm, bp, bq, al, br, cn, co, cp, cq, cr, cs, ct, cu, cv, L, u int32
	var bs, cw, cx, cy, cz, cA, bt, cB, cC, cD, cE, cF, v, k, bu, bv int32
	var cG, bw, bx, by, cH, bz, bA, cI, bB, bC, cJ, cK, cL, bD, cM, cN int32
	var am, cO, cP, cQ, an, cR, cS, bE, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, h, bF, bG, c2, c3, c4, c5, bH, bI, c6, c7, bJ int64
	var c8, c9, bK, da, db, dc, bL, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, ao, dn, do, bM int64
	var f, ap, dp, w, l, bN, bO, dq, N, bP float64
	_ = cC
	bQ = m.G0
	b = bQ - 272
	m.G0 = b
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bR == 7 {
		goto t
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	Fn1767(m, b+256, b+208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c1
t:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(h)
	if x == 5 {
		g = 0
		goto h
	}
	O = base.I32_trunc_sat_f64_u(f)
	aq = 2147483647
	if uint32(O) < uint32(aq) {
		goto u
	}
	i = aq
v:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(y+O)))
	if x != 67 {
		goto w
	}
	ar = 1
	as = P << (uint(ar) % 32)
	if ar <= as {
		goto x
	}
	p = 374761393
f:
	aO = (int32(uint32(p)>>15) ^ p) * -2048144777
	aP = (int32(uint32(aO)>>13) ^ aO) * -1028477379
	g = int32(uint32(aP)>>16) ^ aP
h:
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(ap)
	if d == 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + d
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if C != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ap
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = bV * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = Y + q
	if x != 5 {
		goto z
	}
	if Y < 1 {
		goto a
	}
	aR = base.I32_trunc_sat_f64_u(f)
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto A
	}
	aT = aS
B:
	D = q
C:
	aU = c + D
	bW = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if bW != aT {
		goto D
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aU+18))))
	if bX&255 == 5 {
		j = D
		goto d
	}
D:
	aV = D + 20
	if aV < aQ {
		D = aV
		goto C
	}
a:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = da
	br = base.I32_wrap_i64(bK)
	if br == 7 {
		goto i
	}
	if br != 33 {
		goto E
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	Fn1817(m, b+256, b+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(bL+-1) {
		goto F
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+256))
	bO = float64(0)
	N = base.F64_convert_i32_u(base.F64_gt(bN, bO) | base.F64_lt(bN, bO) ^ 1)
g:
	if base.F64_ne(N, float64(0)) != 0 {
		goto G
	}
H:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = Fn1532(m, b+16, b, g, 14)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	v = ct
	k = cu
j:
	bu = v + d
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(l3)))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+6)))
	if cG != 0 {
		goto I
	}
	bw = v + bv + k*20
	*(*uint8)(unsafe.Add(a, uint32(bw)+17)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(bw)+8)) = bP
J:
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cH = 0
	bz = *(*int32)(unsafe.Add(a, _consts[55]))
	if bz == cH {
		goto b
	}
	bA = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bz) {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, _consts[56]))
	bB = int32(uint32(d) >> 5)
	bC = cI + bB&134217472 + bB&224
	dn = *(*int64)(unsafe.Add(a, uint32(bC)))
	do = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if dn&(int64(1)<<(uint(base.I64_extend_i32_u(bA))%64))&(do^-1) == 0 {
		goto L
	}
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[57]))
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(d)>>9)))) = uint8(cK)
L:
	cL = *(*int32)(unsafe.Add(a, _consts[12]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cL+bA))))
	if bD == 7 {
		goto b
	}
	if bD == 246 {
		goto b
	}
	cM = 7
	cN = *(*int32)(unsafe.Add(a, _consts[94]))
	am = int32(uint32(d) >> 13)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+am))))
	switch cO + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
b:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	m.G0 = b + 272
	return
c:
	return
u:
	i = O
	goto v
w:
	V = P + i
	if P < 4 {
		W = 374761393
		B = i
		goto O
	}
	aI = 374761393
	A = i
P:
	aJ = A + 4
	bT = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	aK = base.I32_rotl(bT*-1028477379+aI, int32(17)) * 668265263
	if A+8 <= V {
		aI = aK
		A = aJ
		goto P
	}
	W = aK
	B = aJ
O:
	if V == B {
		X = W
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	aL = -1
	X = base.I32_rotl(bU&int32(int64(aL<<(uint((V-B)<<3)%32))^int64(aL))*-1028477379+W, int32(17)) * 668265263
Q:
	aM = (int32(uint32(X)>>15) ^ X) * -2048144777
	aN = (int32(uint32(aM)>>13) ^ aM) * -1028477379
	g = int32(uint32(aN)>>16) ^ aN
	goto h
x:
	at = as + i
	au = 0
	n = i + 2
	Q = au
	av = au
	R = 374761393
R:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(y+n+2))))
	ax = int32(int64(aw&255<<(uint(Q)%32)) | int64(av))
	ay = Q + 8
	if ay != 32 {
		z = ay
		S = ax
		o = R
		goto S
	}
	az = 0
	z = az
	S = az
	o = base.I32_rotl(ax*-1028477379+R, int32(17)) * 668265263
S:
	aA = int32(uint32(aw) >> 8)
	if aA == 0 {
		T = z
		U = S
		goto T
	}
	aB = int32(int64(aA<<(uint(z)%32)) | int64(S))
	aC = z + 8
	if aC == 32 {
		goto U
	}
	T = aC
	U = aB
T:
	if at <= n {
		goto V
	}
	aF = T
	aG = U
	aH = o
W:
	n = n + 2
	Q = aF
	av = aG
	R = aH
	goto R
V:
	if T == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(U*-1028477379+o, int32(17)) * 668265263
	goto f
U:
	aD = base.I32_rotl(aB*-1028477379+o, int32(17)) * 668265263
	aE = 0
	if n < at {
		aF = aE
		aG = aE
		aH = aD
		goto W
	}
	p = aD
	goto f
k:
	Fn3694(m, 42, 53104)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3694(m, 42, 53048)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = L + -1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bs != 0 {
		goto X
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+cw+u*20+16))))
	if cx&2 != 0 {
		goto l
	}
	goto k
Y:
	L = ai + 1
	goto e
m:
	if al != 0 {
		L = al
		goto e
	}
	goto a
n:
	if base.F64_lt(l, float64(0)) != 0 {
		goto Z
	}
	bp = 2147483647
aa:
	if base.F64_ne(l, l) != 0 {
		goto ab
	}
	bq = bp
ac:
	al = bq
	goto m
y:
	if x != 5 {
		goto ad
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if be == 0 {
		goto a
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[59]))
	cf = *(*int32)(unsafe.Add(a, uint32(c+ce+C*24)+8))
	I = cf + c + 17
	ai = cd
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(I+-5)))
	if cg != base.I32_trunc_sat_f64_u(f) {
		goto af
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ch&255 == 5 {
		goto Y
	}
af:
	bf = ai + 1
	if be != bf {
		I = I + 12
		ai = bf
		goto ae
	}
	goto a
d:
	if j == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-cc), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto n
	}
	al = base.I32_trunc_sat_f64_s(l)
	goto m
z:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aW&8 != 0 {
		goto ag
	}
	if Y < 1 {
		goto a
	}
	r = q
ah:
	Z = c + r
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bY != g {
		goto ai
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aX == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto d
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(Z+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(aX)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	bZ = Fn3787(m, b+112, b+96)
	a = m.M
	if bZ != 0 {
		j = r
		goto d
	}
ai:
	aY = r + 20
	if aY < aQ {
		r = aY
		goto ah
	}
	goto a
A:
	aT = aR
	goto B
ag:
	if aW&32 == 0 {
		goto aj
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c5
	aZ = b + 256
	b0 = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*float64)(unsafe.Add(a, uint32(b+160)))
	E = a0 + base.I32_trunc_sat_f64_u(dp)
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aa = a0 + b1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	F = ab & 31
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	a2 = int32(1) << (uint(ab) % 32)
	if a2 < 16 {
		G = b0
		goto o
	}
	if 15 < uint32(F) {
		goto ak
	}
	w = base.F64_convert_i32_u(int32(5) << (uint(F) % 32))
al:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto p
	}
	G = base.I32_trunc_sat_f64_s(w)
o:
	ac = int32(int64(aa) + int64(int32(20)<<(uint(ab)%32)))
	if G == 0 {
		goto am
	}
	base.MemoryFill(m, ac, int32(0), G)
am:
	if a1 < 1 {
		goto an
	}
	H = 0
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(aa+H*20)))
	a3 = b3
ap:
	s = a3 & int32(int64(int32(2)<<(uint(F)%32))+int64(int32(-1)))
	if a2 < 32769 {
		goto aq
	}
	a4 = 2
	a5 = ac + int32(uint32(s)>>(uint(a4)%32))*20 + s<<(uint(a4)%32)&12
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b4 != 0 {
		goto q
	}
	a6 = H + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	ad = a6
ar:
	if ad != a1 {
		H = ad
		goto ao
	}
an:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(aZ))) = bH
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = bH
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	b7 = b6 & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(b7)
aj:
	a9 = c + q
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+19)))
	ba = int32(int64(a9) + int64(int32(20)<<(uint(ae)%32)))
	bb = g
as:
	t = bb & int32(int64(int32(2)<<(uint(ae)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ae)%32) < 32769 {
		goto at
	}
	bc = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(ba+int32(uint32(t)>>(uint(bc)%32))*20+t<<(uint(bc)%32)&12)))
	af = b8
au:
	if af == 0 {
		goto a
	}
	ag = q + -20 + af*20
	ah = c + ag
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca != g {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bd == base.I32_trunc_sat_f64_u(f) {
		j = ag
		goto d
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	cb = Fn3787(m, b+144, b+128)
	a = m.M
	if cb != 0 {
		j = ag
		goto d
	}
av:
	bb = t + 1
	goto as
p:
	b2 = Fn3683(m, w)
	a = m.M
	G = b2
	goto o
ak:
	w = base.F64_convert_i32_s(int32(10) << (uint(F) % 32))
	goto al
aw:
	a8 = H + 1
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(a8)
	ad = a8
	goto ar
q:
	a3 = s + 1
	goto ap
aq:
	a7 = ac + s>>3*20 + s<<1&14
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if b5 == 0 {
		goto aw
	}
	goto q
at:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(ba+t>>3*20+t<<1&14))))
	af = b9
	goto au
ad:
	if C == 1 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	bh = C * 24
	bi = bg + bh
	bj = c + bi
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+6)))
	if 11 < uint32(J) {
		goto ax
	}
	if J == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	aj = c + ci + 8
	ak = 0
ay:
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cj == g {
		goto az
	}
	bk = ak + 1
	if J != bk {
		aj = aj + 12
		ak = bk
		goto ay
	}
	goto a
r:
	cl = *(*int32)(unsafe.Add(a, uint32(c+bm+bh)+8))
	bn = c + cl + K*12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == base.I32_trunc_sat_f64_u(f) {
		L = K
		goto e
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(bn+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bo)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	cm = Fn3787(m, b+192, b+176)
	a = m.M
	if cm == 0 {
		goto a
	}
	L = K
	goto e
az:
	K = ak + 1
	bm = bg
	goto r
ax:
	bl = Fn2050(m, bi, J, g)
	a = m.M
	if bl == 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[59]))
	K = bl
	bm = ck
	goto r
Z:
	bp = -2147483648
	goto aa
ab:
	bq = 0
	goto ac
i:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(dq))+4)))
	N = base.F64_convert_i32_u(cs & 1)
	goto g
E:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	Fn1767(m, b+240, b+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cq != 7 {
		goto H
	}
	goto i
F:
	if base.B2i32(bL == 0) != 0 {
		N = base.F64_convert_i32_u(int32(1))
		goto g
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = de
	co = Fn3680(m, b+48)
	a = m.M
	N = base.F64_convert_i32_u(base.B2i32(co == 0))
	goto g
l:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cB&16 == 0 {
		goto aA
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cD + 1
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20)+16)) = uint8(cF)
	v = c
	k = u
	goto j
X:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[59]))
	cA = *(*int32)(unsafe.Add(a, uint32(c+cz+bs*24)+8))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+cA+u*12+16))))
	if bt&2 == cy {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ap
	if bt == 14 {
		v = c
		k = u
		goto j
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	Fn1533(m, b+256, b+80)
	a = m.M
	goto l
I:
	bx = v + bv
	by = k << 3
	*(*float64)(unsafe.Add(a, uint32(bx+by+k&-8+8))) = bP
	*(*uint8)(unsafe.Add(a, uint32(bx+k+by&-64))) = uint8(ao)
	goto J
s:
	cV = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(d)>>4)))) = uint8(cM)
	goto b
N:
	if d&8191 != 0 {
		goto b
	}
	goto s
M:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[96]))
	an = cQ + am*12
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if cR&8 == cP {
		bE = am
		goto aB
	}
	cS = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bE = cS
aB:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	cU = base.I32_rem_u_s(d-bE<<13, cT)
	if cU == 0 {
		goto s
	}
	goto b
	goto b
}
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, p, I, J, K, L, N, q, r, O, P, Q, R int32
	var S, T, U, s, t, V, W, X, Y, Z, aa, u, v, ab, ac, ad int32
	var h, ae, af, ag, i, ah, ai, aj, j, ak, al, am, w, an, ao, ap int32
	var aq, x, y, ar, as, at, au, k, av, aw, ax, ay int32
	var g, az, aA, z, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, c, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, A, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, d, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, e, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var f, bv, bw, bx, by, bz, bA, l, bB, bC, bD, bE, bF, bG, n, bH int64
	var bI, bJ, bK, bL, bM, o, bN, bO, bP, bQ, bR, bS int64
	var B, C, bT, D, E, bU, bV, bW, bX float64
	_, _, _, _ = af, ai, al, aw
	F = m.G0
	b = F - 3024
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+928)) < 131073 {
		goto e
	}
	Fn1427(m, b+928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch p + -11 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if p == 72 {
		goto l
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	Fn3806(m, b+880, b+128, 497256, 1724560)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if Y == 6 {
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	Fn2463(m, b+848, b+112, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
b:
	m.G0 = b + 3024
	return
a:
	return
f:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto b
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = o
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	Fn2206(m, b+912, b+176, b+160, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
g:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto b
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	Fn2122(m, b+912, b+400, b+384, b+368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
l:
	am = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(bW))+12))
	if an == am {
		goto o
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bo
	Fn3806(m, b+896, b+768, 497256, 1721968)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if ap == 6 {
		goto p
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	Fn2463(m, b+848, b+752, b+736, b+720)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
h:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bA
q:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto b
r:
	aj = m.G0
	j = aj - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561850
	ak = *(*int32)(unsafe.Add(a, _consts[65]))
	al = Fn3668(m, ak, 33561868, j)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = m.G0
	i = ag - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561850
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	ai = Fn3668(m, ah, 33561868, i)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561850
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	af = Fn3668(m, ae, 33561868, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	Fn1927(m, b+816, b+576)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(A+-1) {
		goto u
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+816))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto i
	}
	goto d
j:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	Fn1927(m, b+864, b+352)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(z+-1) {
		goto v
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+864))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto c
	}
w:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	Fn3806(m, b+896, b+320, 497256, 1721824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if K == 6 {
		goto x
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	Fn2463(m, b+848, b+304, b+288, b+272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
y:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aQ
	goto f
v:
	if z == 0 {
		goto c
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	I = Fn3680(m, b+336)
	a = m.M
	if I == 0 {
		goto c
	}
	goto w
x:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+896))
	q = base.I32_trunc_sat_f64_u(bT)
	r = *(*int32)(unsafe.Add(a, uint32(N+q)))
	if 2646 <= uint32(r) {
		goto t
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	O = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[97])))
	m.T0[O].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(q)|4294967296, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto y
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	Fn3806(m, b+896, b+544, 497256, 1721896)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if S == 6 {
		goto z
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	Fn2463(m, b+848, b+528, b+512, b+496)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a8
	goto g
u:
	if A == 0 {
		goto d
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	Q = Fn3680(m, b+560)
	a = m.M
	if Q == 0 {
		goto d
	}
	goto i
z:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = base.I32_trunc_sat_f64_u(bU)
	t = *(*int32)(unsafe.Add(a, uint32(U+s)))
	if 2646 <= uint32(t) {
		goto s
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	V = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[97])))
	m.T0[V].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(s)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto A
m:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+880))
	u = base.I32_trunc_sat_f64_u(bV)
	v = *(*int32)(unsafe.Add(a, uint32(aa+u)))
	if 2646 <= uint32(v) {
		goto r
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	ab = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[97])))
	m.T0[ab].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(u)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
B:
	au = m.G0
	k = au - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561850
	av = *(*int32)(unsafe.Add(a, _consts[65]))
	aw = Fn3668(m, av, 33561868, k)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	Fn1919(m, b+912, b+624, b+608, b+592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
p:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+896))
	x = base.I32_trunc_sat_f64_u(bX)
	y = *(*int32)(unsafe.Add(a, uint32(w+x)))
	if 2646 <= uint32(y) {
		goto B
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[97])))
	m.T0[ar].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(x)|4294967296, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
	goto h
}
