package p41

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p40"
	"unsafe"
)

func Fn116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, s, ah, ai, aj, ak, al, am, t, u, an, ao, ap, aq, ar, as int64
	var v, at, au, w, av, x, y, aw, ax, ay, az, z, A, aA, aB, aC int64
	var aD, B, C, aE, aF, aG, aH, aI, aJ, n, aK, aL, aM, D, E, aN int64
	var aO, F, aP, aQ, aR, aS, aT, h, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, G, H, e, I, J, K, a4, d, a5, a6, a7, a8 int64
	var a9, b, L, c, ba, N, bb, O, P, bc, bd, o, be, bf, bg, Q int32
	var bh, R, S, bi, bj, bk, bl, bm, bn, T, bo, U, V, bp, bq, br int32
	var bs, W, bt, X, Y, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, p, bH, Z, aa, ab, q, i, bI, bJ, bK, f, j, ac, bL int32
	var bM, bN, bO, bP, bQ, bR int32
	var bS, k, l, bT, ad, ae, bU, bV, bW, bX, af, r, ag float64
	g = 0
	a9 = m.G0
	b = a9 - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	c = L + l1
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2728)) = bS
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto c
	}
	ba = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if N == ba {
		goto c
	}
	if uint32(l1) < uint32(N) {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	O = int32(uint32(l1) >> 5)
	P = bb + O&134217472 + O&224
	ah = *(*int64)(unsafe.Add(a, uint32(P)))
	ai = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if ah&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ai^-1) == 0 {
		goto c
	}
k:
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(l1)>>9)))) = uint8(bd)
c:
	k = base.F64_convert_i32_u(l1)
	l = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = k
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto l
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto f
	}
d:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(bk)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2888)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = k
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2816)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(c)+2808)) = t
	if base.F64_ge(l, float64(25)) != 0 {
		goto m
	}
	u = 37
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	bm = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(c)+2840)) = 0
	bn = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if T == bn {
		goto g
	}
	if uint32(l1) < uint32(T) {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	U = int32(uint32(l1) >> 5)
	V = bo + U&134217472 + U&224
	an = *(*int64)(unsafe.Add(a, uint32(V)))
	ao = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ao^-1) == 0 {
		goto g
	}
n:
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(l1)>>9)))) = uint8(bq)
g:
	br = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(c)+2856)) = 0
	bs = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if W == bs {
		goto h
	}
	if uint32(l1) < uint32(W) {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	X = int32(uint32(l1) >> 5)
	Y = bt + X&134217472 + X&224
	ap = *(*int64)(unsafe.Add(a, uint32(Y)))
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aq^-1) == 0 {
		goto h
	}
o:
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(l1)>>9)))) = uint8(bv)
h:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	Fn2612(m, b+736, b+288, 87960, 1401128)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if v == 0 {
		goto b
	}
	if v != 7 {
		goto p
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto b
	}
p:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	Fn2612(m, b+720, b+272, 87960, 1401200)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	if base.I32_wrap_i64(w) == 0 {
		goto q
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	Fn1531(m, b+752, b+256, 88976, b+240, 1401272, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	Fn1531(m, b+752, b+224, 88992, b+208, 1401344, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn1531(m, b+752, b+192, 89008, b+176, 1401416, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn2612(m, b+752, b+160, 89024, 1401488)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	aK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aK
	if n == 0 {
		goto b
	}
	if n != 7 {
		goto r
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		goto b
	}
r:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	Fn2612(m, b+704, b+144, 89024, 1401560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bD == 0 {
		goto s
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn1531(m, b+752, b+128, 30856, b+112, 1401632, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = k
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	bW = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bW
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	bX = *(*float64)(unsafe.Add(a, uint32(c)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bX
	if F == 0 {
		goto t
	}
	af = base.F64_add(l, float64(1))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	Fn1531(m, b+752, b+96, 67832, b+80, 1401704, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	Fn1689(m, l0, b+64, b+48, b+32, b+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	r = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto u
	}
	ag = float64(0)
	if base.F64_gt(r, ag)|base.F64_lt(r, ag) == 1 {
		l = af
		goto e
	}
i:
	m.G0 = b + 768
	return
t:
	Fn2501(m, 42, 67560)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 67560)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 67560)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Z = 72
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[5]))))
	q = aa * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(bI) <= uint32(i) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = i + ab
	bJ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(i)>>4)))) = uint8(Z)
	f = i
w:
	j = L + f
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	G = 4644002864190980096
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	Fn2574(m, f, ac, b+448)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	I = 4644002864190980096
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(f)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	Fn776(m, b+736, b+432, b+416, b+400, b+384)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	Fn984(m, b+608, b+368, b+352, b+336, b+320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	Fn2499(m, b+304)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(c)+2904)) = 0
	bg = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == bg {
		goto j
	}
	if uint32(l1) < uint32(Q) {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	R = int32(uint32(l1) >> 5)
	S = bh + R&134217472 + R&224
	al = *(*int64)(unsafe.Add(a, uint32(S)))
	am = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if al&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(am^-1) == 0 {
		goto j
	}
x:
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(l1)>>9)))) = uint8(bj)
j:
	goto d
l:
	if o&255 == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	be = Fn2487(m, b+464)
	a = m.M
	if be == 0 {
		goto d
	}
	goto f
a:
	return
u:
	if p&255 == 0 {
		goto i
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	bH = Fn2487(m, b)
	a = m.M
	if bH != 0 {
		l = af
		goto e
	}
	goto i
v:
	bK = Fn2503(m, ab, Z)
	a = m.M
	f = bK
	goto w
}
func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, q, r, X, Y, s, t, Z, aa, u, v, ab, ac, ad, ae, w int64
	var af, ag, ah, ai, aj, x, ak, al, am, an, ao, ap, aq, ar, as, f int64
	var at, au, av, aw, ax, ay, az, y, z, aA, aB, aC, aD, aE, aF, A int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, B, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, C, d, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, b, ba, bb, D, E, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, F, G, H, bu, i, j, k int32
	var l, I, J, n, K, L, N, O, P, Q, bv, R, S, bw, bx, by float64
	var bz, bA, o, T, U, g, V, p, W, h, e, bB float64
	_ = bj
	c = 0
	a9 = m.G0
	b = a9 - 640
	m.G0 = b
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
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(q+-1) {
		goto n
	}
	l = float64(0)
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_gt(I, l)|base.F64_lt(I, l) == 1 {
		goto g
	}
	e = l
	d = 2
b:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = e
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu == 0 {
		goto o
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto h
	}
	if j&2147483519 == 67 {
		goto h
	}
	bB = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bB) != 0) != 0 {
		k = i
		goto p
	}
h:
	k = b
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
q:
	m.G0 = b + 640
	return
g:
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(s+-1) {
		goto r
	}
	n = float64(0)
	K = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_gt(K, n)|base.F64_lt(K, n) == 1 {
		goto i
	}
	e = n
	d = 2
	goto b
n:
	r = 2
	J = float64(0)
	if q == 0 {
		e = J
		d = r
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	ba = Fn2487(m, b+448)
	a = m.M
	if ba == 0 {
		e = J
		d = r
		goto b
	}
	goto g
i:
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	O = *(*float64)(unsafe.Add(a, uint32(l6)))
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if v != 1 {
		goto s
	}
	if u != 1 {
		goto c
	}
	if base.F64_ne(N, O) != 0 {
		goto c
	}
j:
	e = float64(1)
	d = 2
	goto b
r:
	t = 2
	L = float64(0)
	if s == 0 {
		e = L
		d = t
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	bb = Fn2487(m, b+432)
	a = m.M
	if bb == 0 {
		e = L
		d = t
		goto b
	}
	goto i
c:
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(w+-1) {
		goto t
	}
	P = *(*float64)(unsafe.Add(a, uint32(l5)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto k
	}
d:
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(x+-1) {
		goto u
	}
	R = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto l
	}
e:
	y = 4681516001907441664
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	Fn1090(m, b+512, b+224, b+208)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(by, float64(0)) != 0 {
		goto v
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	Fn2612(m, b+512, b+80, 98656, 1226744)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn1682(m, b+608, b+64, b+48, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+608))
	e = bA
	d = aL
	goto b
s:
	D = base.I32_wrap_i64(u)
	E = base.I32_wrap_i64(v)
	if E&-129 != 67 {
		goto w
	}
	if D&-129 == 67 {
		goto x
	}
w:
	if E != D {
		goto c
	}
	if base.I32_trunc_sat_f64_u(N) == base.I32_trunc_sat_f64_u(O) {
		goto j
	}
	goto c
x:
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	bc = Fn2594(m, b+416, b+400)
	a = m.M
	if bc != 0 {
		goto j
	}
	goto c
k:
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn2612(m, b+512, b+368, 72672, 1226528)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aj != 1 {
		goto d
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bv, float64(3)) != 0 {
		goto d
	}
	e = float64(0)
	d = 2
	goto b
t:
	if w == 0 {
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	bd = Fn2487(m, b+384)
	a = m.M
	if bd == 0 {
		goto d
	}
	goto k
a:
	return
l:
	am = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	Fn2612(m, b+512, b+336, 72672, 1226600)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if ao != 1 {
		goto e
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bw, float64(3)) != 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	Fn2612(m, b+592, b+320, 91752, 1226672)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	bj = Fn2579(m, bi+267, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	Fn135(m, b+512, b+304, l2, b+288, b+272, b+256, b+240)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+512))
	e = bx
	d = az
	goto b
u:
	if x == 0 {
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	bf = Fn2487(m, b+352)
	a = m.M
	if bf == 0 {
		goto e
	}
	goto l
v:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	Fn2612(m, b+592, b+192, 98672, 1226816)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(B+-1) {
		goto y
	}
	o = float64(0)
	T = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(T, o)|base.F64_lt(T, o) == 1 {
		goto m
	}
	h = o
f:
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	e = h
	d = C
	goto b
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn2612(m, b+544, b+160, 98672, 1226888)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn1682(m, b+528, b+144, b+128, b+112)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aY == 1 {
		F = b + 528
		goto z
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn1001(m, b+512, b+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	F = b + 512
z:
	g = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
B:
	h = base.F64_convert_i32_u(int32(uint32(H)>>4) & 1)
	goto f
y:
	U = float64(0)
	if B == 0 {
		h = U
		goto f
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	bq = Fn2487(m, b+176)
	a = m.M
	if bq == 0 {
		h = U
		goto f
	}
	goto m
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		G = 0
		goto C
	}
	V = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), V)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto D
	}
	W = p
E:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
C:
	H = G
	goto B
D:
	W = base.F64_add(p, V)
	goto E
o:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto q
}
func Fn136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, ah, b, u, f, g, v, ai, aj, ak, al, am, an, ao, ap, w int32
	var d, e, n, x, aq, ar, as, y, z, at, au, A, o, p, h, B int32
	var av, aw, C, ax, D, ay, E, F, az, aA, aB, aC, aD, G, aE, aF int32
	var aG, aH, aI, H, I, q, J, K, aJ, r, aK, aL, aM int32
	var c, L, aN, aO, N, aP, aQ, O, P, Q, aR, aS, R, S, aT, aU int64
	var T, U, aV, aW, aX, aY, aZ, a0, V, W, a1, a2, a3, a4, X, Y int64
	var a5, a6, a7, a8, Z, aa, a9, ba, bb, s, t, i, bc, bd, be, bf int64
	var ab, ac, bg, bh, ad, ae, bi int64
	var bj, bk, bl, bm, j, af, k, ag float64
	_, _, _ = as, au, av
	l = 0
	ah = m.G0
	b = ah - 592
	m.G0 = b
	u = -1
	f = l
	g = l
	v = l
h:
	if u == 1 {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == c {
		goto b
	}
	if L != 7 {
		goto j
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Fn2612(m, b+552, b+272, 94816, 1225376)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+560))
	if N == 0 {
		goto b
	}
	if N != 7 {
		goto k
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+552))
	if base.I32_trunc_sat_f64_u(bk) == 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn2612(m, b+472, b+256, 94816, 1225448)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Fn2612(m, b+536, b+240, 94840, 1225520)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	if Q == 0 {
		goto b
	}
	if Q != 7 {
		goto l
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	Fn2612(m, b+456, b+224, 94816, 1225592)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn2612(m, b+520, b+208, 94840, 1225664)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
m:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	Fn2612(m, b+408, b+176, 82056, 1225736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	Fn132(m, l0, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = 0
	d = b + 352
	e = b + 576
n:
	n = w
	x = v
d:
	switch n {
	case 0:
		goto o
	default:
	}
	if x != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	Fn2612(m, b+360, b+144, 98592, 1225880)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn2612(m, b+488, b+128, 84832, 1225952)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn2612(m, b+344, b+112, 88152, 1226024)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(d)))
	if bb&4294967167 == 67 {
		goto q
	}
	j = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = j
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	G = aC
	i = s
	k = j
s:
	*(*int32)(unsafe.Add(a, _consts[10])) = G + -1
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	if 1 < uint64(i+-1) {
		goto t
	}
	ag = float64(0)
	if base.F64_gt(k, ag)|base.F64_lt(k, ag) == 1 {
		goto e
	}
c:
	m.G0 = b + 592
	return
a:
	aI = int32(m.ExcTag)
	bi = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aI == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
i:
	w = 1
	d = f
	e = g
	goto n
b:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	U = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	Fn1510(m, b+440, b+192, -199021106)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	goto m
o:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	Fn2612(m, b+392, b+32, 98568, 1225808)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn1270(m, b+376, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+376))
	if base.F64_eq(bm, float64(0)) != 0 {
		goto c
	}
	as = 0
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = z
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	if y < at {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	au = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	if A <= o {
		B = o
		goto w
	}
	p = o
x:
	if p != 0 {
		goto y
	}
	h = 8
z:
	if h < A {
		p = h
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = h
	B = h
w:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	C = Fn906(m, aw, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = C
	if C != 0 {
		goto A
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	E = ay + D*164 + -164
	F = b + 292
	if F == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	n = 1
	x = 0
	goto d
A:
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	D = ax
	goto f
y:
	h = p << 1
	goto z
B:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 0
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	af = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	G = aD
	i = t
	k = af
	goto s
q:
	j = float64(1)
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	Fn2612(m, b+312, b+80, 98592, 1226096)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn2612(m, b+296, b+64, 82056, 1226168)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn132(m, l0, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	n = 0
	goto d
t:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	aE = Fn2487(m, b+96)
	a = m.M
	if aE == 0 {
		goto c
	}
	goto e
u:
	H = int32(bi)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 292
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if K == 0 {
		goto g
	}
	if J == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ == J {
		goto C
	}
	r = 0
D:
	if r != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(b)+588))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+584))
		u = r
		f = aK
		g = aL
		v = I
		goto h
	}
	Fn20(m, q, I)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	r = K
	goto D
}
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var j, ah, b, A, o, p, B, C, D, E, F, ai, c, n, k, l int32
	var aj, ak, al, t, u, am, an, G, H, ao, ap, I, v, w, q, J int32
	var aq, ar, K, as, L, at, N, O, d, e, f, g, h, i, x, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, P, Q, y, R int32
	var S, aH, z, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var r, T, aQ, aR, aS, U, V, W, aT, aU, aV, aW, X, aX, Y, Z int64
	var aa, ab, ac, aY, aZ, a0, a1, s, ad, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, ae, bd, be, bf, bg, bh, bi, af, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, ag int64
	var bs, bt, bu, bv, bw, bx, by float64
	_, _, _, _, _ = an, ap, aq, ax, az
	j = 0
	ah = m.G0
	b = ah - 544
	m.G0 = b
	A = -1
	o = j
	p = j
	B = j
	C = j
	D = j
	E = j
	F = j
g:
	if A == 1 {
		d = o
		e = p
		f = B
		g = C
		h = D
		i = E
		x = F
		goto c
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ai + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	bs = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	n = b + 496
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	k = c + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	l = c + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn2612(m, b+472, b+256, 67848, 1181024)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	U = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	bt = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	if U != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	Fn2501(m, 42, 67560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP == 0 {
		goto j
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
k:
	m.G0 = b + 544
	return
a:
	aG = int32(m.ExcTag)
	bp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aG == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
c:
	if x != 0 {
		goto n
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	bv = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bv
	if aa != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	Fn2501(m, 42, 67560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	Fn1531(m, b+408, b+240, 67848, b+224, 1181096, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	bu = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	t = c + 672
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = t
	u = c + 664
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	Fn2612(m, b+376, b+208, 72416, 1181168)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = H
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	if G < ao {
		L = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	ap = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	if I <= v {
		J = v
		goto p
	}
	w = v
q:
	if w != 0 {
		goto r
	}
	q = 8
s:
	if q < I {
		w = q
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = q
	J = q
p:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	K = Fn906(m, ar, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = K
	if K != 0 {
		goto t
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	N = at + L*164 + -164
	O = b + 276
	if O == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	d = t
	e = u
	f = c
	g = n
	h = k
	i = l
	x = 0
	goto c
t:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	L = as
	goto d
r:
	q = w << 1
	goto s
u:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	bx = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bx
	if ae != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	Fn2501(m, 42, 67560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
n:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aA + -1
	bb = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	goto e
o:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn1531(m, b+360, b+192, 72416, b+176, 1181240, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	bw = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	Fn2440(m, b+312, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ay + -1
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn1531(m, b+296, b+64, 72416, b+48, 1181312, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	af = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	by = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = by
	if af != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	Fn2501(m, 42, 67560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	bj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	Fn1531(m, b+280, b+32, 67848, b+16, 1181384, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	bn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn2499(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	P = int32(bp)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 276
	S = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if S == 0 {
		goto f
	}
	if R == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if aH == R {
		goto x
	}
	z = 0
y:
	if z != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(b)+540))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+536))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+532))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+528))
		aM = *(*int32)(unsafe.Add(a, uint32(b)+524))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+520))
		A = z
		o = aN
		p = aM
		B = aI
		C = aL
		D = aK
		E = aJ
		F = Q
		goto g
	}
	Fn20(m, y, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	z = S
	goto y
j:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto k
}
func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, a9, ba, af, W, bb, bc, ag, ah, bd, be, bf, bg, bh, X, bi int64
	var bj, ai, aj, bk, bl, bm, bn, bo, Y, bp, bq, ak, al, br, bs, bt int64
	var bu, bv, Z, bw, bx, am, an, by, bz, bA, bB, bC, aa, bD, bE, ao int64
	var ap, bF, bG, bH, bI, bJ, ab, bK, bL, aq, ar, bM, bN, bO, bP, bQ int64
	var ac, bR, bS, as, at, bT, bU, bV, bW, bX, ad, bY, bZ, au, av, b0 int64
	var b1, b2, b3, b4, aw, ax, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var ay, cf, cg, ch, ci, cj, az, aA, ck, cl, aB, cm, cn, co, cp, cq int64
	var aC, cr, cs, ct, aD, aE, cu, cv, aF, aG, cw, cx, cy, cz, cA, cB int64
	var aH, aI, cC, cD, cE, cF, aJ, aK, cG, cH, aL, aM, aN, aO int64
	var cI, b, cJ, K, n, cK, cL, y, o, cM, c, aP, aQ, cN, L, z int32
	var p, cO, d, aR, aS, cP, N, A, q, cQ, e, aT, aU, cR, O, B int32
	var r, cS, f, aV, aW, cT, P, C, s, cU, g, aX, aY, cV, Q, D int32
	var t, cW, h, aZ, a0, cX, R, E, u, cY, i, a1, a2, cZ, S, F int32
	var v, c0, j, a3, a4, c1, T, c2, c3, c4, c5, G, w, c6, k, a5 int32
	var a6, c7, U, H, x, c8, l, a7, a8, c9, V, ae, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk int32
	var I, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz float64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP float64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY float64
	_, _ = cK, cL
	J = 0
	cI = m.G0
	b = cI - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	Fn2612(m, b+944, b+608, 87784, 1145960)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+944))
	af = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if af != 1 {
		goto q
	}
	if base.F64_eq(I, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(I, float64(27)) != 0 {
		goto c
	}
	if base.F64_eq(I, float64(5)) != 0 {
		goto c
	}
	if base.F64_ne(I, float64(16)) != 0 {
		goto d
	}
r:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aN
	aO = 4680987686570295296
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn219(m, l0, l1, b+32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
b:
	m.G0 = b + 960
	return
a:
	return
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
t:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aL
	aM = 4679479156616986624
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	Fn219(m, l0, l1, b+96)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
u:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cF
	Fn2612(m, b+928, b+176, 68448, 1147688)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	cG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	Fn220(m, l0, l1, b+160, b+144)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
v:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cz
	Fn2612(m, b+928, b+272, 68448, 1147544)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cB
	Fn2612(m, b+912, b+256, 69848, 1147616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	cC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cD
	Fn220(m, l0, l1, b+240, b+224)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
o:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cv
	Fn2612(m, b+928, b+352, 68448, 1147472)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	cw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cx
	Fn220(m, l0, l1, b+336, b+320)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
w:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	aE = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	Fn219(m, l0, l1, b+432)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
x:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ca
	Fn2612(m, b+928, b+560, 87840, 1146320)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ce
	G = b + 544
	w = b + 528
	c6 = m.G0
	k = c6 - 32
	m.G0 = k
	ay = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if ay != 1 {
		goto y
	}
	cf = *(*int64)(unsafe.Add(a, uint32(w)+8))
	dR = *(*float64)(unsafe.Add(a, uint32(G)))
	dS = *(*float64)(unsafe.Add(a, uint32(w)))
	U = base.B2i32(cf == 1) & base.F64_eq(dR, dS)
e:
	m.G0 = k + 32
	if U != 0 {
		goto p
	}
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	H = b + 512
	x = b + 496
	c8 = m.G0
	l = c8 - 32
	m.G0 = l
	aB = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if aB != 1 {
		goto z
	}
	cm = *(*int64)(unsafe.Add(a, uint32(x)+8))
	dV = *(*float64)(unsafe.Add(a, uint32(H)))
	dW = *(*float64)(unsafe.Add(a, uint32(x)))
	V = base.B2i32(cm == 1) & base.F64_eq(dV, dW)
f:
	m.G0 = l + 32
	if V != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4680988236326109184
	ae = b + 736
A:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	cr = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cr
	Fn219(m, b+912, l1, b+480)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	goto b
c:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	Fn2612(m, b+928, b+16, 68448, 1146248)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	Fn219(m, l0, l1, b)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
d:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	bb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	ag = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	y = b + 592
	o = b + 576
	cM = m.G0
	c = cM - 32
	m.G0 = c
	ah = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if ah != W {
		goto B
	}
	bd = *(*int64)(unsafe.Add(a, uint32(o)+8))
	dl = *(*float64)(unsafe.Add(a, uint32(y)))
	dm = *(*float64)(unsafe.Add(a, uint32(o)))
	L = base.B2i32(bd == 1) & base.F64_eq(dl, dm)
g:
	m.G0 = c + 32
	if L != 0 {
		goto x
	}
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	bi = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	ai = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	z = b + 464
	p = b + 448
	cO = m.G0
	d = cO - 32
	m.G0 = d
	aj = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if aj != X {
		goto C
	}
	bk = *(*int64)(unsafe.Add(a, uint32(p)+8))
	dp = *(*float64)(unsafe.Add(a, uint32(z)))
	dq = *(*float64)(unsafe.Add(a, uint32(p)))
	N = base.B2i32(bk == 1) & base.F64_eq(dp, dq)
h:
	m.G0 = d + 32
	if N != 0 {
		goto w
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	bp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	A = b + 416
	q = b + 400
	cQ = m.G0
	e = cQ - 32
	m.G0 = e
	al = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if al != Y {
		goto D
	}
	br = *(*int64)(unsafe.Add(a, uint32(q)+8))
	dt = *(*float64)(unsafe.Add(a, uint32(A)))
	du = *(*float64)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(br == 1) & base.F64_eq(dt, du)
i:
	m.G0 = e + 32
	if O != 0 {
		goto o
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	bw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bx
	am = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	B = b + 384
	r = b + 368
	cS = m.G0
	f = cS - 32
	m.G0 = f
	an = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if an != Z {
		goto E
	}
	by = *(*int64)(unsafe.Add(a, uint32(r)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(B)))
	dy = *(*float64)(unsafe.Add(a, uint32(r)))
	P = base.B2i32(by == 1) & base.F64_eq(dx, dy)
j:
	m.G0 = f + 32
	if P != 0 {
		goto o
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	bD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	ao = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	C = b + 304
	s = b + 288
	cU = m.G0
	g = cU - 32
	m.G0 = g
	ap = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if ap != aa {
		goto F
	}
	bF = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dB = *(*float64)(unsafe.Add(a, uint32(C)))
	dC = *(*float64)(unsafe.Add(a, uint32(s)))
	Q = base.B2i32(bF == 1) & base.F64_eq(dB, dC)
k:
	m.G0 = g + 32
	if Q != 0 {
		goto v
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bL
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	D = b + 208
	t = b + 192
	cW = m.G0
	h = cW - 32
	m.G0 = h
	ar = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if ar != ab {
		goto G
	}
	bM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dF = *(*float64)(unsafe.Add(a, uint32(D)))
	dG = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(bM == 1) & base.F64_eq(dF, dG)
l:
	m.G0 = h + 32
	if R != 0 {
		goto u
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	bR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	as = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	E = b + 128
	u = b + 112
	cY = m.G0
	i = cY - 32
	m.G0 = i
	at = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if at != ac {
		goto H
	}
	bT = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dJ = *(*float64)(unsafe.Add(a, uint32(E)))
	dK = *(*float64)(unsafe.Add(a, uint32(u)))
	S = base.B2i32(bT == 1) & base.F64_eq(dJ, dK)
m:
	m.G0 = i + 32
	if S != 0 {
		goto t
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	bY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	au = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	F = b + 80
	v = b + 64
	c0 = m.G0
	j = c0 - 32
	m.G0 = j
	av = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if av != ad {
		goto I
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	dN = *(*float64)(unsafe.Add(a, uint32(F)))
	dO = *(*float64)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(b0 == 1) & base.F64_eq(dN, dO)
n:
	m.G0 = j + 32
	if T == 0 {
		goto s
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	ax = 4679488502465822720
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn219(m, l0, l1, b+48)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
q:
	K = base.I32_trunc_sat_f64_u(I)
	n = base.I32_wrap_i64(af)
	cK = base.B2i32(n != 1)
	if n != 1 {
		goto J
	}
	if K == 26 {
		goto c
	}
J:
	if n != 1 {
		goto K
	}
	if K == 27 {
		goto c
	}
K:
	cL = base.B2i32(n != 1)
	if n != 1 {
		goto L
	}
	if K == 5 {
		goto c
	}
L:
	if n != 1 {
		goto d
	}
	if K == 16 {
		goto r
	}
	goto d
B:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = base.I32_wrap_i64(ah)
	if aQ&-129 != 67 {
		goto M
	}
	if aP&-129 == 67 {
		be = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = be
		bf = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf
		bg = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(c))) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bh
		cN = Fn2594(m, c+16, c)
		a = m.M
		L = cN
		goto g
	}
M:
	if aQ != aP {
		L = 0
		goto g
	}
	dn = *(*float64)(unsafe.Add(a, uint32(y)))
	do = *(*float64)(unsafe.Add(a, uint32(o)))
	L = base.B2i32(base.I32_trunc_sat_f64_u(dn) == base.I32_trunc_sat_f64_u(do))
	goto g
C:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = base.I32_wrap_i64(aj)
	if aS&-129 != 67 {
		goto N
	}
	if aR&-129 == 67 {
		bl = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(d))) = bn
		bo = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
		cP = Fn2594(m, d+16, d)
		a = m.M
		N = cP
		goto h
	}
N:
	if aS != aR {
		N = 0
		goto h
	}
	dr = *(*float64)(unsafe.Add(a, uint32(z)))
	ds = *(*float64)(unsafe.Add(a, uint32(p)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(dr) == base.I32_trunc_sat_f64_u(ds))
	goto h
D:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = base.I32_wrap_i64(al)
	if aU&-129 != 67 {
		goto O
	}
	if aT&-129 == 67 {
		bs = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bv
		cR = Fn2594(m, e+16, e)
		a = m.M
		O = cR
		goto i
	}
O:
	if aU != aT {
		O = 0
		goto i
	}
	dv = *(*float64)(unsafe.Add(a, uint32(A)))
	dw = *(*float64)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(dv) == base.I32_trunc_sat_f64_u(dw))
	goto i
E:
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aW = base.I32_wrap_i64(an)
	if aW&-129 != 67 {
		goto P
	}
	if aV&-129 == 67 {
		bz = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = bz
		bA = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = bA
		bB = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bB
		bC = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = bC
		cT = Fn2594(m, f+16, f)
		a = m.M
		P = cT
		goto j
	}
P:
	if aW != aV {
		P = 0
		goto j
	}
	dz = *(*float64)(unsafe.Add(a, uint32(B)))
	dA = *(*float64)(unsafe.Add(a, uint32(r)))
	P = base.B2i32(base.I32_trunc_sat_f64_u(dz) == base.I32_trunc_sat_f64_u(dA))
	goto j
F:
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = base.I32_wrap_i64(ap)
	if aY&-129 != 67 {
		goto Q
	}
	if aX&-129 == 67 {
		bG = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bG
		bH = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bH
		bI = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g))) = bI
		bJ = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bJ
		cV = Fn2594(m, g+16, g)
		a = m.M
		Q = cV
		goto k
	}
Q:
	if aY != aX {
		Q = 0
		goto k
	}
	dD = *(*float64)(unsafe.Add(a, uint32(C)))
	dE = *(*float64)(unsafe.Add(a, uint32(s)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(dD) == base.I32_trunc_sat_f64_u(dE))
	goto k
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a0 = base.I32_wrap_i64(ar)
	if a0&-129 != 67 {
		goto R
	}
	if aZ&-129 == 67 {
		bN = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = bO
		bP = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = bP
		bQ = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = bQ
		cX = Fn2594(m, h+16, h)
		a = m.M
		R = cX
		goto l
	}
R:
	if a0 != aZ {
		R = 0
		goto l
	}
	dH = *(*float64)(unsafe.Add(a, uint32(D)))
	dI = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(dH) == base.I32_trunc_sat_f64_u(dI))
	goto l
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a2 = base.I32_wrap_i64(at)
	if a2&-129 != 67 {
		goto S
	}
	if a1&-129 == 67 {
		bU = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = bV
		bW = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i))) = bW
		bX = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = bX
		cZ = Fn2594(m, i+16, i)
		a = m.M
		S = cZ
		goto m
	}
S:
	if a2 != a1 {
		S = 0
		goto m
	}
	dL = *(*float64)(unsafe.Add(a, uint32(E)))
	dM = *(*float64)(unsafe.Add(a, uint32(u)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(dL) == base.I32_trunc_sat_f64_u(dM))
	goto m
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a4 = base.I32_wrap_i64(av)
	if a4&-129 != 67 {
		goto T
	}
	if a3&-129 == 67 {
		b1 = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = b2
		b3 = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j))) = b3
		b4 = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = b4
		c1 = Fn2594(m, j+16, j)
		a = m.M
		T = c1
		goto n
	}
T:
	if a4 != a3 {
		T = 0
		goto n
	}
	dP = *(*float64)(unsafe.Add(a, uint32(F)))
	dQ = *(*float64)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(dP) == base.I32_trunc_sat_f64_u(dQ))
	goto n
p:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4679487402954194944
	ae = b + 720
	goto A
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a6 = base.I32_wrap_i64(ay)
	if a6&-129 != 67 {
		goto U
	}
	if a5&-129 == 67 {
		cg = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(k))) = ci
		cj = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = cj
		c7 = Fn2594(m, k+16, k)
		a = m.M
		U = c7
		goto e
	}
U:
	if a6 != a5 {
		U = 0
		goto e
	}
	dT = *(*float64)(unsafe.Add(a, uint32(G)))
	dU = *(*float64)(unsafe.Add(a, uint32(w)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(dT) == base.I32_trunc_sat_f64_u(dU))
	goto e
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a8 = base.I32_wrap_i64(aB)
	if a8&-129 != 67 {
		goto V
	}
	if a7&-129 == 67 {
		cn = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = cn
		co = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = co
		cp = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(l))) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = cq
		c9 = Fn2594(m, l+16, l)
		a = m.M
		V = c9
		goto f
	}
V:
	if a8 != a7 {
		V = 0
		goto f
	}
	dX = *(*float64)(unsafe.Add(a, uint32(H)))
	dY = *(*float64)(unsafe.Add(a, uint32(x)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(dX) == base.I32_trunc_sat_f64_u(dY))
	goto f
}
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, Z, aa, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak, al, z int64
	var s, am, an, A, ao, ap, aq, ar, as, e, at, t, B, au, av, u int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var C, D, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, E int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, F int64
	var bc, b, bd, be, G, H, I, bf, bg, bh, J, K, v, j, bi, bj int32
	var bk, bl, h, bm, L, k, N, O, bn, bo, l, P, n, bp, o, bq int32
	var br, bs, bt, bu, Q, f, bv, bw, bx, R, by, bz, bA, bB, bC, S int32
	var bD, bE, bF, p, bG, q, T, bH, bI, bJ, bK, bL int32
	var g, U, w, V, r, W, x, bM, d, bN, bO, X, bP, y, bQ, bR float64
	var Y float64
	_ = bq
	c = 0
	bc = m.G0
	b = bc - 624
	m.G0 = b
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
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	Fn2612(m, b+592, b+432, 87720, 1111328)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if ab == 1 {
		G = b + 592
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	Fn1001(m, b+608, b+416)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	G = b + 608
k:
	g = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
m:
	if I&4194048 == 0 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	Fn2612(m, b+608, b+400, 87736, 1111400)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	r = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = r
	if base.I32_wrap_i64(i) != 7 {
		x = r
		s = i
		goto f
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		x = r
		s = i
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	v = J * 12
	j = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(bi) <= uint32(j) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = j + K
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	bk = 72
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(j)>>4)))) = uint8(bk)
	h = j
o:
	bm = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	k = L + h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	N = h + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	base.MemoryFill(m, L+N, int32(0), int32(32))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(bh+h))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(h)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if bn == O {
		goto p
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	Fn1531(m, b+608, b+384, 87736, b+368, 1111472, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	W = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = W
	x = W
	s = z
f:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = base.I32_trunc_sat_f64_u(bM)
	n = l + P
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bq = base.B2i32(o != 72)
	d = float64(0)
q:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	if o != 72 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(br)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if ao != A {
		goto t
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_lt(d, bN) != 0 {
		goto g
	}
e:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 624
	return
a:
	return
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		H = 0
		goto u
	}
	U = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto v
	}
	V = w
w:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
u:
	I = H
	goto m
v:
	V = base.F64_add(w, U)
	goto w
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
n:
	bl = Fn2503(m, K, 72)
	a = m.M
	h = bl
	goto o
r:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	Fn1690(m, b+560, b+352)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto s
g:
	if o != 72 {
		goto x
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	f = base.I32_trunc_sat_f64_u(d)
y:
	if 2147483646 < uint32(f) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bv) <= uint32(f) {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bw) <= uint32(f) {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+bx+f<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto z
	}
	y = base.F64_reinterpret_i64(e)
	u = 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = y
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn1696(m, b+464, b+192, b+176)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	S = base.B2i32(aO == 1) & base.F64_eq(bQ, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(S)
	if S != 1 {
		goto c
	}
	if s&4294967295 != 72 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(x))+12))
	if bD == 0 {
		goto B
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn2612(m, b+512, b+96, 68512, 1111544)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn1682(m, b+608, b+80, b+64, b+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
c:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	bR = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Y = base.F64_add(bR, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l1))) = Y
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bb
	d = Y
	goto q
t:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	bt = Fn2606(m, b+336, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != -1 {
		goto e
	}
	goto g
x:
	if o&-129 != 67 {
		goto C
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	Fn1086(m, b+608, b+272, b+256)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	goto d
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto D
	}
	Q = 0
E:
	f = Q
	goto y
D:
	Q = -1
	goto E
i:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	Fn1683(m, b+544, b+240, b+224)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(P)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	Fn1583(m, b+608, b+208, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	y = bP
	u = av
	goto j
z:
	if e&4398046511104 == 0 {
		goto F
	}
	R = b + 608
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	at = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+608))
	X = bO
	t = at
G:
	if base.I32_wrap_i64(t) != 0 {
		y = X
		u = t
		goto j
	}
	goto b
F:
	X = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	t = int64(uint64(e)>>43) & 255
	goto G
C:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	Fn1683(m, b+608, b+304, b+288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	goto d
A:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn2612(m, b+496, b+160, 68512, 1468232)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	Fn1682(m, b+608, b+144, b+128, b+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
B:
	p = Fn2481(m, bp, 72)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	q = l + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	Fn2575(m, p, T, b+32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(p)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	Fn1136(m, b+608, b+16, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var az, aA, b, i, v, w, n, j, aB, aC, aD, aE, c, aF, k, x int32
	var y, aG, z, aH, A, o, aI, aJ, B, aK, aL, aM, aN, aO, e, aP int32
	var C, aQ, D, E, aR, aS, aT, aU, aV, aW, F, aX, G, H, aY, aZ int32
	var a0, a1, a2, a3, I, a4, J, K, a5, a6, a7, a8, a9, L, h, ba int32
	var bb, d, N, p, bc, bd, be, O, bf, bg, bh, bi, P, bj, Q, R int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var q, r, s, bA int32
	var f, S, bB, bC, bD, bE, bF, bG, T, bH, bI, bJ, U, g, V, W int64
	var bK, bL, bM, bN, bO, X, bP, bQ, Y, Z, bR, bS, aa, ab, ac, bT int64
	var bU, bV, bW, bX, ad, ae, af, ag, ah, ai, aj, ak, al, bY, bZ, b0 int64
	var am, an, ao, ap, aq, ar, as, at, au, b1, b2, b3, b4, b5, t, u int64
	var l, av, aw, ax, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ay int64
	var ch, ci, cj, ck, cl, cm, cn float64
	az = 0
	f = 0
	aA = m.G0
	b = aA - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[5]))))
	n = v * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(aB) <= uint32(j) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = j + w
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	aD = 37
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(j)>>4)))) = uint8(aD)
	c = j
m:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF+c))) = az
	k = c + 32
	x = 0
n:
	y = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aG + k
	*(*uint8)(unsafe.Add(a, uint32(z+-16))) = uint8(y)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(z+-24))) = S
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aH + k
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(A+-8))) = S
	o = x + 2
	if 4 != o {
		k = k + 32
		x = o
		goto n
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aJ + c + o<<4
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(aI)
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aK+c)+4)) = 5
	aL = Fn2579(m, i+868, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + aO
	aP = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(aL)
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C == aN {
		goto e
	}
	if uint32(c) < uint32(C) {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	D = int32(uint32(c) >> 5)
	E = aQ + D&134217472 + D&224
	bB = *(*int64)(unsafe.Add(a, uint32(E)))
	bC = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bC^-1) == 0 {
		goto e
	}
o:
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(c)>>9)))) = uint8(aS)
e:
	aT = Fn2579(m, i+872, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(aT)
	aW = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F == aW {
		goto f
	}
	if uint32(c) < uint32(F) {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	G = int32(uint32(c) >> 5)
	H = aX + G&134217472 + G&224
	bD = *(*int64)(unsafe.Add(a, uint32(H)))
	bE = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bE^-1) == 0 {
		goto f
	}
p:
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(c)>>9)))) = uint8(aZ)
f:
	a0 = Fn2579(m, i+871, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(a0)
	a3 = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if I == a3 {
		goto g
	}
	if uint32(c) < uint32(I) {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	J = int32(uint32(c) >> 5)
	K = a4 + J&134217472 + J&224
	bF = *(*int64)(unsafe.Add(a, uint32(K)))
	bG = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if bF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bG^-1) == 0 {
		goto g
	}
q:
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(c)>>9)))) = uint8(a6)
g:
	a7 = Fn1360(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(a7)
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	Fn2612(m, b+672, b+432, 105888, 1068776)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+680))
	switch L {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 33:
		goto x
	case 67:
		goto h
	default:
	}
	if L == 195 {
		goto h
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4665051914793123840
b:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bO
	bf = Fn2593(m, b+400, 7576, 6)
	a = m.M
	if bf == 0 {
		goto y
	}
	bg = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bg)
	X = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = X
	bh = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = X
	bi = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if P == bi {
		goto i
	}
	if uint32(c) < uint32(P) {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = int32(uint32(c) >> 5)
	R = bj + Q&134217472 + Q&224
	bP = *(*int64)(unsafe.Add(a, uint32(R)))
	bQ = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if bP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bQ^-1) == 0 {
		goto i
	}
z:
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>9)))) = uint8(bl)
i:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	Z = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Fn1510(m, b+640, b+384, -731454806)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bS
	Fn2612(m, b+624, b+368, 82112, 1313720)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cj
	aa = 4682014080674824192
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	bT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	Fn1689(m, b+544, b+352, b+336, b+320, b+304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ad = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn1510(m, b+544, b+288, -731454806)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn2612(m, b+544, b+272, 82112, 1314008)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ai
	ck = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ck
	aj = 4682025625546915840
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	bY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	Fn1689(m, b+544, b+256, b+240, b+224, b+208)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	am = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	Fn1510(m, b+544, b+192, -731454806)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn2612(m, b+544, b+176, 82112, 1314584)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	cl = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cl
	as = 4682034421639938048
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	Fn1689(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	Fn2612(m, b+544, b+96, 70976, 1314656)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	cm = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cm
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	av = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn1689(m, b+544, b+80, b+64, b+48, b+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn2579(m, i+873, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(bx)
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bz == 0 {
		goto A
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto j
	}
	if r&2147483519 == 67 {
		goto j
	}
	cn = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cn) != 0) != 0 {
		s = q
		goto B
	}
j:
	s = b
B:
	cb = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
d:
	m.G0 = b + 704
	return
l:
	aE = Fn2503(m, w, 37)
	a = m.M
	c = aE
	goto m
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4642648265865560064
	goto b
x:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	h = b + 656
	ba = 0
	bb = m.G0
	d = bb - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(b+416)))
	p = N + base.I32_trunc_sat_f64_u(ch)
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if bc == ba {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bd != 0 {
		goto D
	}
C:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = U
c:
	W = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bK
	O = base.I32_wrap_i64(W)
	if O == 33 {
		goto E
	}
	if O != 6 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
k:
	m.G0 = d + 48
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4679407688361181184
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4665034322607079424
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4657900691166068736
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4679406588849553408
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4658340495817179136
	goto b
D:
	be = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(N+be)))
	if g == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = V
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = V
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto k
E:
	bL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bM
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	ci = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ci))
	goto k
y:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bA == 0 {
		goto G
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto d
A:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto d
G:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto d
}
func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, at, au, av, aw, ax, ay, B, C, az, aA, aB, aC, D, aD, E int64
	var F, aE, aF, aG, p, aH, aI, G, aJ, H, I, aK, aL, aM, q, aN int64
	var aO, aP, aQ, J, aR, aS, K, L, e, N, O, P, Q, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, R, S, T, a1, r, U, V, W, a2, s, X int64
	var Y, Z, a3, t, aa, ab, ac, a4, u, ad, ae, a5, a6, a7, a8, af int64
	var ag, ah, ai, k, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo int64
	var bp, b, bq, br, bs, bt, bu, bv, bw, bx, by, h, v, bz, c, aj int32
	var bA, ak, w, bB, bC, bD, bE, bF, bG, bH, al, bI, am, an, x, l int32
	var bJ, bK, bL, bM, n, bN, bO, o, ao, ap, aq, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, y, z, A, b0 int32
	var b1, b2, f, b3, b4, g, i, j, b5, b6, ar, as, b7 float64
	d = 0
	bp = m.G0
	b = bp - 720
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	Fn2612(m, b+688, b+448, 103904, 1353104)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	Fn1693(m, b+704, b+432, b+416)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	B = 4682196599605035008
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	Fn1510(m, b+672, b+400, 1417983854)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	Fn2612(m, b+672, b+384, 108576, 1353176)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	D = 1
	aD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if aD != D {
		goto o
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	p = D
	f = base.F64_add(b1, float64(20000))
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	Fn2612(m, b+656, b+336, 108584, 1353248)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	G = 1
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if aJ != G {
		goto q
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	q = G
	g = base.F64_add(b3, float64(20000))
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	Fn2612(m, b+576, b+288, 85032, 1353320)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	J = *(*int64)(unsafe.Add(a, uint32(b)+584))
	i = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Fn2612(m, b+576, b+272, 85048, 1353392)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	K = *(*int64)(unsafe.Add(a, uint32(b)+584))
	j = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = b + 528
	v = b + 256
	bz = m.G0
	c = bz - 48
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aj == 6 {
		goto s
	}
	if aj != 33 {
		goto t
	}
	bA = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = *(*float64)(unsafe.Add(a, uint32(v)))
	w = ak + base.I32_trunc_sat_f64_u(b5)
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if bB == bA {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bC != 0 {
		goto v
	}
u:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
b:
	O = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	Fn1221(m, h, c)
	a = m.M
g:
	m.G0 = c + 48
	Q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(Q+-1) {
		goto w
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+528))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto h
	}
i:
	Fn2501(m, 42, 68104)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	E = 4671226772094713856
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	Fn1501(m, b+576, b+368, b+352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	p = aG
	f = b2
	goto p
q:
	H = 4671226772094713856
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn1501(m, b+576, b+320, b+304)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	q = aM
	g = b4
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, uint32(v)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+base.I32_trunc_sat_f64_u(b6))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(bG)>>4) & 1)
	goto g
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
v:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = *(*int64)(unsafe.Add(a, uint32(ak+bD)))
	if e == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
h:
	al = b + 640
	bI = 4
	am = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[5]))))
	x = am * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(bJ) <= uint32(l) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = l + an
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
	bL = 7
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(l)>>4)))) = uint8(bL)
	n = l
y:
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(n)
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bO + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(bI)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bN)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	ao = n + 16
	ap = 2147483647
	if uint32(ao) < uint32(ap) {
		goto z
	}
	aq = ap
A:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aq
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	Fn2612(m, b+624, b+224, 328, 1353464)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	Fn1148(m, b+576, b+208, b+192)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	R = p + -1
	if 3 < uint64(R) {
		goto c
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	S = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(S) {
		goto C
	}
	T = S
D:
	r = T
j:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	U = q + -1
	if 3 < uint64(U) {
		goto d
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	V = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(V) {
		goto F
	}
	W = V
G:
	s = W
k:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	X = J + -1
	if 3 < uint64(X) {
		goto e
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	Y = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Y) {
		goto I
	}
	Z = Y
J:
	t = Z
l:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	aa = K + -1
	if 3 < uint64(aa) {
		goto f
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	ab = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ab) {
		goto L
	}
	ac = ab
M:
	u = ac
m:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Fn1718(m, b+576, b+176, b+160, b+144, 4, b+496)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	af = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn1510(m, b+576, b+128, -1907177079)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn1682(m, b+608, b+112, b+96, b+80)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn461(m, b+688, b+64, b+48, b+32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 0 {
		goto N
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	y = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto n
	}
	if z&2147483519 == 67 {
		goto n
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b7) != 0) != 0 {
		A = y
		goto O
	}
n:
	A = b
O:
	bl = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
P:
	m.G0 = b + 720
	return
w:
	if Q == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	bH = Fn2487(m, b+240)
	a = m.M
	if bH == 0 {
		goto i
	}
	goto h
x:
	bM = Fn2503(m, an, 7)
	a = m.M
	n = bM
	goto y
z:
	aq = ao
	goto A
c:
	r = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
B:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
Q:
	a1 = Fn2603(m, f)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	r = a1
	goto j
C:
	T = 9221120237041090560
	goto D
d:
	s = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
E:
	if base.F64_ge(g, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
R:
	a2 = Fn2603(m, g)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	s = a2
	goto k
F:
	W = 9221120237041090560
	goto G
e:
	t = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
S:
	a3 = Fn2603(m, i)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	t = a3
	goto l
I:
	Z = 9221120237041090560
	goto J
f:
	u = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto m
K:
	if base.F64_ge(j, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
T:
	a4 = Fn2603(m, j)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	u = a4
	goto m
L:
	ac = 9221120237041090560
	goto M
N:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto P
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, s, aq, ar, as, at, t, u, v, au, av, h, aw, ax, ay, az int64
	var aA, aB, w, aC, aD, x, aE, y, aF, aG, aH, aI, aJ, z, aK, aL int64
	var aM, aN, aO, A, B, C, aP, D, aQ, aR, aS, aT, aU, E, F, aV int64
	var aW, aX, aY, i, aZ, a0, a1, a2, a3, a4, G, a5, a6, H, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, b, I, J, n, j, bm, bn, bo, bp, c, bq, k, K, L, br int32
	var N, bs, O, P, bt, bu, o, bv, bw, d, e, bx, Q, by, bz, bA int32
	var R, bB, S, T, bC, bD, U, V, bE, bF, bG, W, X, Y, bH, Z int32
	var bI, bJ, bK, aa, ab, bL, bM, bN, bO, bP, ac, bQ, bR, bS, ad, ae int32
	var bT, bU, bV, af, bW, bX, bY, ag, bZ, ah, ai, b0, b1, aj, ak, b2 int32
	var b3, b4, b5, p, q, r, b6 int32
	var al, b7, b8, am, b9, ca, g, an, cb, cc, ao, cd, l, ap, ce, cf float64
	var cg float64
	f = 0
	bl = m.G0
	b = bl - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	I = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[5]))))
	n = I * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(bm) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = j + J
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	bo = 37
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(j)>>4)))) = uint8(bo)
	c = j
k:
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bq+c))) = l1
	k = c + 32
	K = 0
l:
	L = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	N = br + k
	*(*uint8)(unsafe.Add(a, uint32(N+-16))) = uint8(L)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(N+-24))) = s
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	O = bs + k
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(O+-8))) = s
	P = K + 2
	if 2 != P {
		k = k + 32
		K = P
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bt+c)+4)) = 2
	aq = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	Fn2612(m, b+560, b+384, 70976, 1328408)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	bv = Fn2579(m, o+831, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bv)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + c
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = d + bx
	t = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	al = *(*float64)(unsafe.Add(a, uint32(Q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = al
	if t != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(al, float64(60000))
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	Fn1689(m, b+576, b+336, b+320, b+304, b+288)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = b7
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto b
	}
	bA = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == bA {
		goto b
	}
	if uint32(c) < uint32(R) {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	S = int32(uint32(c) >> 5)
	T = bB + S&134217472 + S&224
	aC = *(*int64)(unsafe.Add(a, uint32(T)))
	aD = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if aC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aD^-1) == 0 {
		goto b
	}
o:
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(c)>>9)))) = uint8(bD)
b:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(U)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	V = d + U
	b8 = *(*float64)(unsafe.Add(a, uint32(V)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b8
	x = int64(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn2612(m, b+528, b+272, 106920, 1328840)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 0
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aF != y {
		goto p
	}
	am = float64(0)
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(b9, am) != 0 {
		goto d
	}
	g = am
e:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	an = float64(0)
	if base.F64_gt(g, an)|base.F64_lt(g, an) != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(Z)
	bI = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	Fn515(m, b+480, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aK == 1 {
		aa = b + 480
		goto r
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn1001(m, b+576, b+224)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aa = b + 576
r:
	cb = *(*float64)(unsafe.Add(a, uint32(aa)))
	ab = d + bI
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[24]))) = uint8(bL)
	*(*float64)(unsafe.Add(a, uint32(ab)+uint32(_consts[25]))) = base.F64_mul(cb, float64(62500))
q:
	aN = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn2612(m, b+576, b+208, 70976, 1330208)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	bN = Fn2579(m, o+832, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bN)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = d + bP
	cc = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cc
	C = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	Fn2612(m, b+576, b+192, 106920, 1330784)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+bR)))
	ad = d + bS
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[24]))))
	ao = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(ae) & 255
	if D != 1 {
		goto f
	}
	if ae&255 != 1 {
		goto f
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(cd, ao) == 0 {
		goto g
	}
	l = float64(50)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = l
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	af = d + bV
	E = int64(*(*uint8)(unsafe.Add(a, uint32(af)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	ap = *(*float64)(unsafe.Add(a, uint32(af)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ap
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	if E != F {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_add(ap, l)
t:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	Fn1689(m, b+576, b+112, b+96, b+80, b+64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+576))
	G = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ce
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto c
	}
	bY = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag == bY {
		goto c
	}
	if uint32(c) < uint32(ag) {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = int32(uint32(c) >> 5)
	ai = bZ + ah&134217472 + ah&224
	a5 = *(*int64)(unsafe.Add(a, uint32(ai)))
	a6 = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if a5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a6^-1) == 0 {
		goto c
	}
u:
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(c)>>9)))) = uint8(b1)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aj)
	ak = d + aj
	H = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	cf = *(*float64)(unsafe.Add(a, uint32(ak)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cf
	if H == 0 {
		goto v
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn1531(m, b+576, b+48, 107016, b+32, 1330856, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	b3 = Fn2579(m, o+833, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(b3)
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 0 {
		goto w
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto i
	}
	if q&2147483519 == 67 {
		goto i
	}
	cg = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cg) != 0) != 0 {
		r = p
		goto x
	}
i:
	r = b
x:
	bh = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
y:
	m.G0 = b + 592
	return
j:
	bp = Fn2503(m, J, 37)
	a = m.M
	c = bp
	goto k
a:
	return
m:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	v = 4678479150791524352
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	Fn1501(m, b+496, b+368, b+352)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto n
d:
	z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(d+W)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(X)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(W)
	Y = d + X
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[24]))))
	ca = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	g = base.F64_convert_i32_u(base.B2i32(bH == 1) & base.F64_eq(ca, float64(0)))
	goto e
p:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	bF = Fn2606(m, b+256, b+240)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != -1 {
		g = float64(0)
		goto e
	}
	goto d
g:
	l = float64(800)
	goto h
f:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	bT = Fn2606(m, b+176, b+160)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 1 {
		goto g
	}
	l = float64(50)
	goto h
s:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	Fn1501(m, b+448, b+144, b+128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto t
v:
	Fn2501(m, 42, 67560)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto y
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var j, ah, b, A, o, p, B, C, D, E, F, ai, c, n, k, l int32
	var aj, ak, al, t, u, am, an, G, H, ao, ap, I, v, w, q, J int32
	var aq, ar, K, as, L, at, N, O, d, e, f, g, h, i, x, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, P, Q, y, R int32
	var S, aH, z, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var r, T, aQ, aR, aS, U, V, W, aT, aU, aV, aW, X, aX, Y, Z int64
	var aa, ab, ac, aY, aZ, a0, a1, s, ad, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, ae, bd, be, bf, bg, bh, bi, af, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, ag int64
	var bs, bt, bu, bv, bw, bx, by float64
	_, _, _, _, _ = an, ap, aq, ax, az
	j = 0
	ah = m.G0
	b = ah - 544
	m.G0 = b
	A = -1
	o = j
	p = j
	B = j
	C = j
	D = j
	E = j
	F = j
g:
	if A == 1 {
		d = o
		e = p
		f = B
		g = C
		h = D
		i = E
		x = F
		goto c
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ai + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	bs = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	n = b + 496
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	k = c + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	l = c + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn2612(m, b+472, b+256, 67848, 1156400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	U = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	bt = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	if U != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	Fn2501(m, 42, 67560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP == 0 {
		goto j
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
k:
	m.G0 = b + 544
	return
a:
	aG = int32(m.ExcTag)
	bp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aG == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
c:
	if x != 0 {
		goto n
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	bv = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bv
	if aa != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	Fn2501(m, 42, 67560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	Fn1531(m, b+408, b+240, 67848, b+224, 1156472, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	bu = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	t = c + 672
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = t
	u = c + 664
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	Fn2612(m, b+376, b+208, 72416, 1156544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = H
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	if G < ao {
		L = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = c
	ap = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	if I <= v {
		J = v
		goto p
	}
	w = v
q:
	if w != 0 {
		goto r
	}
	q = 8
s:
	if q < I {
		w = q
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = q
	J = q
p:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	K = Fn906(m, ar, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = K
	if K != 0 {
		goto t
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	N = at + L*164 + -164
	O = b + 276
	if O == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	d = t
	e = u
	f = c
	g = n
	h = k
	i = l
	x = 0
	goto c
t:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	L = as
	goto d
r:
	q = w << 1
	goto s
u:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	bx = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = bx
	if ae != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	Fn2501(m, 42, 67560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
n:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aA + -1
	bb = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	goto e
o:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn1531(m, b+360, b+192, 72416, b+176, 1156616, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	bw = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	Fn2440(m, b+312, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ay + -1
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn1531(m, b+296, b+64, 72416, b+48, 1180880, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	af = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	by = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = by
	if af != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	Fn2501(m, 42, 67560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	bj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	Fn1531(m, b+280, b+32, 67848, b+16, 1180952, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	bn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn2499(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	P = int32(bp)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 276
	S = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if S == 0 {
		goto f
	}
	if R == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if aH == R {
		goto x
	}
	z = 0
y:
	if z != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(b)+540))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+536))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+532))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+528))
		aM = *(*int32)(unsafe.Add(a, uint32(b)+524))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+520))
		A = z
		o = aN
		p = aM
		B = aI
		C = aL
		D = aK
		E = aJ
		F = Q
		goto g
	}
	Fn20(m, y, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	z = S
	goto y
j:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto k
}
func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, p, O, P, Q, q, r, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, s, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, t, aA, aB, u, aC int64
	var aD, aE, aF, v, w, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, z, A, B, aW, aX, aY, aZ, a0, g int64
	var a1, a2, a3, a4, a5, a6, C int64
	var a7, b, f, d, a8, a9, ba, D, E, F, o, h, bb, bc, bd, be int32
	var e, bf, G, i, H, bg, bh, bi, bj, bk, bl, bm, bn, j, bo, k int32
	var I, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, l, bA, n, J int32
	var bB, bC, bD, bE int32
	var bF, bG, K, bH, bI, bJ, L, N float64
	c = 0
	a7 = m.G0
	b = a7 - 864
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l2
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	bF = *(*float64)(unsafe.Add(a, uint32(d)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	O = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	Fn2612(m, b+832, b+576, 67848, 1080512)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if a9 != 7 {
		goto h
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto i
	}
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	Fn2612(m, b+720, b+560, 69320, 1080584)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	K = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = K
	D = base.I32_trunc_sat_f64_u(K)
	r = q & 4294967295
	if r != 7 {
		goto d
	}
	if D != 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = S
	E = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[5]))))
	o = E * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(bb) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = h + F
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(h)>>4)))) = uint8(bd)
	e = h
k:
	bf = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	i = G + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	H = e + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, G+H, int32(0), int32(32))
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	Fn2575(m, e, 0, b+336)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+e))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(e)
	bh = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bh == 0 {
		goto l
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Fn1531(m, b+800, b+320, 69320, b+304, 1080656, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE == 0 {
		goto m
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
n:
	m.G0 = b + 864
	return
a:
	return
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1682(m, b+720, b+32, b+16, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a0
	goto e
c:
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	l = Fn2481(m, bz, 72)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	n = f + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	Fn2575(m, l, J, b+96)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	Fn1138(m, b+768, b+80, b+64, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto f
l:
	Fn2501(m, 42, 67560)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	bI = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bI
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	if t != 6 {
		goto o
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn1507(m, b+672, b+208)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(u+-1) {
		goto p
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+672))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto g
	}
	goto c
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	Fn1696(m, b+704, b+544, b+528)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if ad != 1 {
		goto b
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(bH, float64(-1)) != 0 {
		goto b
	}
	if r != 72 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+D)+12))
	if bk == 0 {
		goto r
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	Fn2612(m, b+768, b+448, 68512, 1080728)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	Fn1682(m, b+800, b+432, b+416, b+400)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
j:
	be = Fn2503(m, F, 72)
	a = m.M
	e = be
	goto k
q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	Fn2612(m, b+752, b+512, 68512, 1467080)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	Fn1682(m, b+720, b+496, b+480, b+464)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
r:
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	j = Fn2481(m, bn, 72)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = f + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	Fn2575(m, j, I, b+384)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(j)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	ao = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	Fn1136(m, b+800, b+368, b+352)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
o:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	Fn2612(m, b+736, b+288, 69336, 1467224)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	aO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn1689(m, b+784, b+272, b+256, b+240, b+224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
g:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn2612(m, b+752, b+176, 69336, 1081304)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	aG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn1689(m, b+768, b+160, b+144, b+128, b+112)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto f
p:
	if u == 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	bt = Fn2487(m, b+192)
	a = m.M
	if bt == 0 {
		goto c
	}
	goto g
m:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto n
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, ak, b, C, c, D, al, am, an, ao, ap, aq, ar, as, at, au int32
	var o, p, q, av, aw, E, r, e, ax, ay, az, F, G, aA, aB, H int32
	var s, t, h, I, aC, aD, J, aE, K, aF, L, N, f, O, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, d, aO, P, Q, u, i, aP, aQ, aR, aS int32
	var g, R, aT, j, aU, aV, aW, aX, aY, aZ, v, w, x, a0, S, T int32
	var y, U, V, a1, z, a2, a3 int32
	var k, a4, a5, a6, a7, a8, a9, ba, bb, W, X, bc, bd, be, bf, bg int64
	var bh, bi, bj, Y, bk, bl, Z, aa, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, l, by, bz, bA, bB, ab, ac, n, bC, bD, ad, ae int64
	var af, ag, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, ah, ai, b4, A, aj, b5 float64
	_, _, _, _, _ = az, aB, aC, aH, aK
	B = 0
	ak = m.G0
	b = ak - 704
	m.G0 = b
	C = -1
	c = B
	D = B
n:
	if C == 1 {
		f = c
		O = D
		goto e
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	Fn319(m, b+664, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if am != 0 {
		goto f
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(b1) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 0
o:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l5))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	Fn2612(m, b+648, b+384, 87936, 1273688)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	ao = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ao != 7 {
		goto p
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto c
	}
p:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	Fn1683(m, b+616, b+368, b+352)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+624))
	if aq != 7 {
		goto g
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+616))
	if base.I32_trunc_sat_f64_u(b3) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 0
q:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+576))
	if 1 < uint64(Y+-1) {
		goto r
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+568))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto h
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	Fn1693(m, b+632, b+224, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+648)) = base.F64_convert_i32_u(l1)
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aw + l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2800)))
	A = *(*float64)(unsafe.Add(a, uint32(E)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = base.I64_extend_i32_u(r) & 255
	e = b + 656
	if 1 < uint32((r+-1)&255) {
		goto s
	}
	aj = float64(0)
	if base.F64_gt(A, aj)|base.F64_lt(A, aj) == 1 {
		goto i
	}
	d = e
d:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = d
	aO = 2
	P = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[5]))))
	u = P * 12
	i = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(aP) <= uint32(i) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = i + Q
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = 72
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(i)>>4)))) = uint8(aR)
	g = i
u:
	R = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aT + g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = d
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	Fn2575(m, g, 0, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = d
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	Fn2575(m, g, 1, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = base.F64_convert_i32_u(g)
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 704
	return
x:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	goto b
a:
	a0 = int32(m.ExcTag)
	bY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a0 == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = d
	bO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	Fn1531(m, b+408, b+48, 87936, b+32, 1273760, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = d
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w < 6 {
		goto j
	}
	if w&2147483519 == 67 {
		goto j
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b5) != 0) != 0 {
		x = v
		goto A
	}
j:
	x = b
A:
	bW = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto b
e:
	if O != 0 {
		goto B
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = f
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn1693(m, b+456, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aI + -1
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn629(m, b+424, l1, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = f
	goto d
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	Fn630(m, b+568, l1, b+336, b+320)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto q
h:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn1683(m, b+552, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c
	bq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	o = b + 256
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto k
	}
	if p&2147483519 == 67 {
		goto k
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b4) != 0) != 0 {
		q = o
		goto D
	}
k:
	q = b + 240
D:
	bu = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto b
r:
	if Y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	as = Fn2487(m, b+304)
	a = m.M
	if as == 0 {
		goto c
	}
	goto h
C:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto b
i:
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn629(m, b+488, l1, b+176)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = F + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = G
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	if F < aA {
		K = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = e
	aB = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	if H <= s {
		I = s
		goto E
	}
	t = s
F:
	if t != 0 {
		goto G
	}
	h = 8
H:
	if h < H {
		t = h
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = h
	I = h
E:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	J = Fn906(m, aD, I*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = J
	if J != 0 {
		goto I
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if r&255 == 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = e
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	ax = Fn2487(m, b+192)
	a = m.M
	if ax == 0 {
		d = e
		goto d
	}
	goto i
l:
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	L = aF + K*164 + -164
	N = b + 404
	if N == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	f = e
	O = 0
	goto e
I:
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	K = aE
	goto l
G:
	h = t << 1
	goto H
J:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aL + -1
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	bE = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	Fn629(m, b+424, l1, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = f
	bG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	Fn2499(m, b+144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto w
t:
	aS = Fn2503(m, Q, 72)
	a = m.M
	g = aS
	goto u
y:
	S = int32(bY)
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	U = b + 404
	V = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if V == 0 {
		goto m
	}
	if U == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a1 == U {
		goto K
	}
	z = 0
L:
	if z != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+700))
		C = z
		c = a2
		D = T
		goto n
	}
	Fn20(m, y, T)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	z = V
	goto L
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, v, ax, ay, az, aA, aB, w, aC, aD, x, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, n, y, aN, aO, aP, aQ, aR, z, aS, aT, A, aU int64
	var aV, B, aW, aX, C, aY, aZ, a0, a1, a2, a3, D, E, a4, a5, F int64
	var a6, a7, a8, G, a9, ba, H, bb, bc, bd, I, be, bf, bg, bh, bi int64
	var bj int64
	var bk, b, bl, c, bm, bn, bo, bp, bq, br, bs, bt, bu, J, K, bv int32
	var L, N, bw, O, P, bx, by, bz, bA, bB, bC, Q, R, S, bD, T int32
	var U, V, bE, bF, W, X, bG, Y, Z, aa, bH, e, bI, bJ int32
	var bK, ab, ac, bL, bM, bN, ad, ae, af, bO, f, ag, o, ah, ai, bP float64
	var g, aj, p, ak, al, bQ, h, am, q, an, bR, j, ao, r, ap, k float64
	var aq, s, ar, as, bS, i, at, t, au, l, av, u, aw float64
	d = 0
	bk = m.G0
	b = bk - 624
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	c = bl + l1
	bK = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	Fn1689(m, b+544, b+416, b+400, b+384, b+368)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(w+-1) {
		goto f
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto c
	}
	e = l4
b:
	bi = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = b + 624
	return
a:
	return
g:
	Fn2501(m, 42, 67560)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bL
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	Fn2612(m, b+512, b+336, 69792, 1277288)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if bp != 7 {
		goto i
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		goto j
	}
i:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn653(m, b+512, l1, b+320, b+304, b+288)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	bN = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	Fn1689(m, b+560, b+272, b+256, b+240, b+224)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(z+-1) {
		goto k
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto d
	}
	e = l2
	goto b
f:
	if w == 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	bn = Fn2487(m, b+352)
	a = m.M
	if bn == 0 {
		goto c
	}
	e = l4
	goto b
j:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	af = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = af
	if A == 1 {
		f = af
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	Fn1001(m, b+512, b+192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = bO
l:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
n:
	if K&106 == 0 {
		goto o
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	ai = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ai
	if B == 1 {
		g = ai
		goto p
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn1001(m, b+512, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	g = bP
p:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
r:
	if N&1073741824 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	al = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = al
	if C == 1 {
		h = al
		goto s
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn1001(m, b+512, b+160)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	h = bQ
s:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
u:
	if P&261930 != 0 {
		goto e
	}
o:
	bx = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2928)) = uint8(bx)
	*(*int64)(unsafe.Add(a, uint32(c)+2920)) = 4607182418800017408
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if by == 0 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn1531(m, b+592, b+16, 87936, b, 1277360, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	e = b + 592
	goto b
d:
	bt = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2928)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(c)+2920)) = 4607182418800017408
	e = l2
	goto b
k:
	if z == 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	bs = Fn2487(m, b+208)
	a = m.M
	if bs != 0 {
		e = l2
		goto b
	}
	goto d
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		J = 0
		goto v
	}
	ag = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ag)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto w
	}
	ah = o
x:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
v:
	K = J
	goto n
w:
	ah = base.F64_add(o, ag)
	goto x
e:
	Fn540(m, l2, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	bR = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bR
	if D == 0 {
		goto g
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	F = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn1139(m, b+576, b+144, b+128, -1595575382)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if a6 == 1 {
		Q = b + 576
		goto y
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	Fn1001(m, b+448, b+112)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Q = b + 448
y:
	j = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
A:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G == 1 {
		T = l2
		goto B
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	Fn1001(m, b+432, b+96)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	T = b + 432
B:
	k = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
D:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(V | S)
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn1531(m, b+512, b+80, 88040, b+64, 1277432, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	as = *(*float64)(unsafe.Add(a, uint32(c)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = as
	if I == 1 {
		i = as
		goto E
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	Fn1001(m, b+512, b+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	i = bS
E:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
G:
	if G == 1 {
		Y = l2
		goto H
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	Fn1001(m, b+448, b+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Y = b + 448
H:
	l = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
J:
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2608)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(c)+2600)) = base.F64_convert_i32_s(aa | X)
	e = l3
	goto b
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		L = 0
		goto K
	}
	aj = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aj)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto L
	}
	ak = p
M:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
K:
	N = L
	goto r
L:
	ak = base.F64_add(p, aj)
	goto M
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		O = 0
		goto N
	}
	am = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), am)), h)
	if base.F64_lt(q, float64(0)) != 0 {
		goto O
	}
	an = q
P:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
N:
	P = O
	goto u
O:
	an = base.F64_add(q, am)
	goto P
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		R = 0
		goto Q
	}
	ao = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ao)), j)
	if base.F64_lt(r, float64(0)) != 0 {
		goto R
	}
	ap = r
S:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
Q:
	S = R
	goto A
R:
	ap = base.F64_add(r, ao)
	goto S
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		U = 0
		goto T
	}
	aq = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aq)), k)
	if base.F64_lt(s, float64(0)) != 0 {
		goto U
	}
	ar = s
V:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
T:
	V = U
	goto D
U:
	ar = base.F64_add(s, aq)
	goto V
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		W = 0
		goto W
	}
	at = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), at)), i)
	if base.F64_lt(t, float64(0)) != 0 {
		goto X
	}
	au = t
Y:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
W:
	X = W
	goto G
X:
	au = base.F64_add(t, at)
	goto Y
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		Z = 0
		goto Z
	}
	av = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), av)), l)
	if base.F64_lt(u, float64(0)) != 0 {
		goto aa
	}
	aw = u
ab:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
Z:
	aa = Z
	goto J
aa:
	aw = base.F64_add(u, av)
	goto ab
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, ad, ae, af, ag, ah, ai, aj, ak, al, am, h, v, an, ao, ap int64
	var w, x, aq, ar, y, as, at, z, au, av, aw, ax, A, B, C, D int64
	var E, ay, az, aA, aB, aC, aD, aE, aF, aG, F, G, H, I, J, K int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, L, N, O int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be int64
	var bf, b, bg, bh, bi, bj, bk, P, bl, Q, R, q, j, bm, bn, bo int32
	var bp, k, bq, br, l, S, T, U, n, d, bs, bt, V, bu, bv, bw int32
	var bx, e, by, bz, bA, bB, bC, bD, bE, bF, i, bG, f, W, bH, X int32
	var bI, bJ, bK, bL, Y, Z, r, o, bM, bN, bO, bP, g, aa, bQ, p int32
	var bR, bS, bT, s, t, u int32
	var bU, bV, ab, ac, bW, bX, bY, bZ, b0 float64
	c = 0
	bf = m.G0
	b = bf - 848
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
	Fn631(m, b+832, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ae
	bh = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if bh == 0 {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	Fn1531(m, b+800, b+544, 88784, b+528, 1269656, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bj == 0 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	Fn1531(m, b+784, b+512, 87936, b+496, 1269728, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	P = b + 816
	bl = 5
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[5]))))
	q = Q * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(bm) <= uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = j + R
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	bo = 7
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(j)>>4)))) = uint8(bo)
	k = j
h:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(k)
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	l = br + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bl)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	S = k + 16
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto i
	}
	U = T
j:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = n + base.I32_trunc_sat_f64_u(bU)
	bs = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = 117901057
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h
	bt = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bt)
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if V != 0 {
		goto k
	}
	bu = Fn2581(m, 100472)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bu)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	an = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	Fn1456(m, b+672, b+480, 1065104, b+464)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	Fn1531(m, b+672, b+448, 88816, b+432, 1269800, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	e = n + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	bV = *(*float64)(unsafe.Add(a, uint32(e)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bV
	if y != 6 {
		goto m
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn1507(m, b+656, b+304)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(z+-1) {
		goto n
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto b
	}
c:
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aP
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bZ
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	i = Fn2481(m, bF, 72)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	f = n + i
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i + 16
	W = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn2575(m, i, W, b+160)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	X = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -2234207627640831
	aS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	Fn2575(m, i, X, b+144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(i)
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	Fn1138(m, b+752, b+128, b+112, b+96)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
o:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
p:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn1531(m, b+672, b+80, 89152, b+64, 1065176, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = 2
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[5]))))
	r = Y * 12
	o = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(bM) <= uint32(o) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = o + Z
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = 72
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(o)>>4)))) = uint8(bO)
	g = o
r:
	aa = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	p = bQ + g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	Fn2575(m, g, 0, b+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	Fn2575(m, g, 1, b+32)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(g)
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bT == 0 {
		goto s
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	s = b + 16
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto d
	}
	if t&2147483519 == 67 {
		goto d
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b0) != 0) != 0 {
		u = s
		goto t
	}
d:
	u = b
t:
	bb = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
u:
	m.G0 = b + 848
	return
a:
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = Fn2503(m, R, 7)
	a = m.M
	k = bp
	goto h
i:
	U = S
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(V)
	goto l
m:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	Fn2612(m, b+672, b+416, 69336, 1476296)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bX
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	bY = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bY
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	aI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	aK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	Fn2440(m, b+672, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aO
	goto p
b:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	Fn2612(m, b+736, b+272, 69336, 1269872)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	bW = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bW
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = B
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = E
	ay = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	aC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn2440(m, b+752, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto o
n:
	if z == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	by = Fn2487(m, b+288)
	a = m.M
	if by == 0 {
		goto c
	}
	goto b
q:
	bP = Fn2503(m, Z, 72)
	a = m.M
	g = bP
	goto r
s:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto u
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, Z, aa, ab, ac, ad, ae, q, af, ag, ah, ai, i, u, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, v, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, w, aG, aH, aI, r, x, aJ, aK, y, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, z, aY, aZ, a0 int64
	var a1, a2, a3, A, B, C, s, D, a4, a5, a6, a7, a8, a9, ba, E int64
	var F, bb, bc, bd, be, bf, bg, G, H, bh, bi, I int64
	var bj, b, J, K, t, n, bk, bl, bm, bn, d, bo, L, bp, N, bq int32
	var br, bs, j, bt, bu, bv, bw, bx, O, by, P, Q, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, k, g, bX, e, R, S, bY, o, bZ, b0, b1, b2 int32
	var b3, b4, l, h, b5, f, T, U, b6, p, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg int32
	var ch, V, W, ci, cj, ck, cl, cm, cn, X, Y, co, cp, cq, cr float64
	_ = bC
	c = 0
	bj = m.G0
	b = bj - 704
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	t = J * 12
	n = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(bk) <= uint32(n) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = n + K
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	bm = 37
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(n)>>4)))) = uint8(bm)
	d = n
k:
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bo+d))) = l1
	L = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	N = bp + d + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(L)
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bq+d)+4)) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	Fn2612(m, b+672, b+496, 82352, 1186712)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	j = d + bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	Fn361(m, b+688, bt, b+480)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if bv != 7 {
		goto l
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(ch) == 0 {
		goto b
	}
l:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ae
	Fn719(m, b+656, b+464)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = V
	q = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto c
	}
	bx = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O == bx {
		goto c
	}
	if uint32(d) < uint32(O) {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	P = int32(uint32(d) >> 5)
	Q = by + P&134217472 + P&224
	af = *(*int64)(unsafe.Add(a, uint32(Q)))
	ag = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ag^-1) == 0 {
		goto c
	}
m:
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(d)>>9)))) = uint8(bA)
c:
	if q&4294967295 != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto b
	}
n:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	Fn2612(m, b+560, b+448, 87784, 1186784)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bC = base.B2i32(i != 1)
	if i != 1 {
		goto g
	}
	if base.F64_ne(W, float64(13)) != 0 {
		goto g
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	Fn720(m, b+688, b+432)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if bE != 7 {
		goto o
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(ci) == 0 {
		goto b
	}
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bF == 0 {
		goto p
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	Fn1531(m, b+640, b+416, 96392, b+400, 1186856, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	Fn2612(m, b+560, b+384, 97024, 1187144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	bI = *(*int32)(unsafe.Add(a, _consts[9]))
	bJ = Fn2579(m, bI+857, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(bJ)
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	Fn724(m, b+560, bL, b+368, b+352)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
d:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 704
	return
j:
	bn = Fn2503(m, K, 37)
	a = m.M
	d = bn
	goto k
a:
	return
q:
	Fn2501(m, 42, 67560)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce == 0 {
		goto q
	}
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	Fn1531(m, b+560, b+16, 96392, b, 1188080, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto d
r:
	Fn2501(m, 42, 67560)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 67560)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 67560)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i != 1 {
		goto h
	}
	if base.F64_ne(W, float64(31)) != 0 {
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	Fn721(m, b+688, b+336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if bO != 7 {
		goto t
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cj) == 0 {
		goto b
	}
t:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP == 0 {
		goto s
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	Fn1531(m, b+640, b+320, 96392, b+304, 1187360, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	Fn2612(m, b+560, b+288, 97024, 1187432)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	bS = *(*int32)(unsafe.Add(a, _consts[9]))
	bT = Fn2579(m, bS+858, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(bT)
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	Fn724(m, b+560, bV, b+272, b+256)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto d
h:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	x = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	k = b + 240
	g = b + 224
	bX = m.G0
	e = bX - 32
	m.G0 = e
	y = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if y != r {
		goto u
	}
	aL = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ck = *(*float64)(unsafe.Add(a, uint32(k)))
	cl = *(*float64)(unsafe.Add(a, uint32(g)))
	o = base.B2i32(aL == 1) & base.F64_eq(ck, cl)
e:
	m.G0 = e + 32
	if o == 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	Fn2612(m, b+640, b+208, 87856, 1187504)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	Fn2612(m, b+624, b+192, 69792, 1187576)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	Fn2612(m, b+608, b+176, 87936, 1187648)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	Fn2612(m, b+592, b+160, 94072, 1187720)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(z+-1) {
		goto v
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+592))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto i
	}
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = base.I32_wrap_i64(y)
	if S&-129 != 67 {
		goto w
	}
	if R&-129 == 67 {
		aM = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(e))) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aP
		bY = Fn2594(m, e+16, e)
		a = m.M
		o = bY
		goto e
	}
w:
	if S != R {
		o = 0
		goto e
	}
	cm = *(*float64)(unsafe.Add(a, uint32(k)))
	cn = *(*float64)(unsafe.Add(a, uint32(g)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(cm) == base.I32_trunc_sat_f64_u(cn))
	goto e
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn2612(m, b+560, b+128, 87784, 1187792)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	C = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	l = b + 112
	h = b + 96
	b5 = m.G0
	f = b5 - 32
	m.G0 = f
	D = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if D != s {
		goto x
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	co = *(*float64)(unsafe.Add(a, uint32(l)))
	cp = *(*float64)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(a4 == 1) & base.F64_eq(co, cp)
f:
	m.G0 = f + 32
	if p == 0 {
		goto y
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn2612(m, b+560, b+80, 87856, 1187864)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2612(m, b+576, b+64, 72688, 1187936)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bc
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if b9 == 0 {
		goto r
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn1531(m, b+560, b+48, 96392, b+32, 1188008, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
v:
	if z == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	b3 = Fn2487(m, b+144)
	a = m.M
	if b3 == 0 {
		goto b
	}
	goto i
y:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 0
	goto z
x:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = base.I32_wrap_i64(D)
	if U&-129 != 67 {
		goto A
	}
	if T&-129 == 67 {
		a5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = a5
		a6 = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = a6
		a7 = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(f))) = a7
		a8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = a8
		b6 = Fn2594(m, f+16, f)
		a = m.M
		p = b6
		goto f
	}
A:
	if U != T {
		p = 0
		goto f
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l)))
	cr = *(*float64)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(base.I32_trunc_sat_f64_u(cq) == base.I32_trunc_sat_f64_u(cr))
	goto f
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ax, b, C, j, D, E, F, ay, az, G, k, l, f, H, aA, aB int32
	var I, aC, J, aD, K, L, N, n, aE, O, aF, aG, P, o, p, g int32
	var Q, aH, aI, R, aJ, S, aK, T, U, V, aL, q, W, aM, X, aN int32
	var aO, aP, aQ, aR, e, Y, aS, aT, Z, aU, aa, ab, aV, aW, aX, aY int32
	var aZ, a0, r, s, t, ac, h, ad, a1, a2, ae, af, i, ag, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, u, v, w int32
	var bi, ah, ai, x, aj, ak, bj, y, bk int32
	var c, al, d, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, z, bz, bA, bB, bC, am, bD, bE, bF, bG, bH, bI, an, ao, bJ int64
	var bK, ap, aq, ar, as, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, at, b1, b2, b3, b4, b5, b6, b7, b8, b9, au int64
	var ca, cb int64
	var A, av, B, aw, cc float64
	_, _, _, _, _, _, _, _, _, _ = az, aA, aE, aG, aH, aL, aX, aZ, a5, bd
	ax = m.G0
	b = ax - 640
	m.G0 = b
	C = -1
	j = 0
p:
	switch C + -1 {
	case 0:
		N = j
		goto h
	case 1:
		V = j
		goto i
	default:
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = D
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = E + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if E < ay {
		J = F
		goto j
	}
	az = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	if G <= k {
		H = k
		goto q
	}
	l = k
r:
	if l != 0 {
		goto s
	}
	f = 8
t:
	if f < G {
		l = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f
	H = f
q:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	I = Fn906(m, aB, H*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = I
	if I != 0 {
		goto u
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 640
	return
v:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto d
w:
	if at == 0 {
		goto x
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto d
a:
	bi = int32(m.ExcTag)
	b7 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bi == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
g:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if bf != 1 {
		goto A
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	Fn2499(m, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto f
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	Fn2612(m, b+568, b+288, 88000, 1134008)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	aq = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	bL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	bN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	Fn755(m, b+504, a7, b+272, b+256, b+240, b+224)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if a9 != 0 {
		goto B
	}
	Fn2501(m, 42, 67560)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
C:
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = n + -1
	an = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 1
	goto g
i:
	if V != 0 {
		goto D
	}
	aL = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	W = q + l1
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	X = q + aM
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+2480)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(X)+2472)) = 0
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = Fn2579(m, aO+366, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = base.F64_convert_i32_u(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	bl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	Fn30(m, b+552, b+144, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 37
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(e)
	Y = q + e
	aS = 7
	*(*uint8)(unsafe.Add(a, uint32(Y)+2496)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(Y)+2488)) = 0
	aT = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if Z == aT {
		goto k
	}
	if uint32(e) < uint32(Z) {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = int32(uint32(e) >> 5)
	ab = aU + aa&134217472 + aa&224
	bu = *(*int64)(unsafe.Add(a, uint32(ab)))
	bv = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if bu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bv^-1) == 0 {
		goto k
	}
E:
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(e)>>9)))) = uint8(aW)
k:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aY + -2
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 2
	goto g
h:
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	if N != 0 {
		goto C
	}
	aE = 0
	O = n + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = O
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	if n < aF {
		S = O
		goto l
	}
	aG = 0
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	if P <= o {
		Q = o
		goto F
	}
	p = o
G:
	if p != 0 {
		goto H
	}
	g = 8
I:
	if g < P {
		p = g
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = g
	Q = g
F:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	R = Fn906(m, aI, Q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = R
	if R != 0 {
		goto J
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	K = aD + J*164 + -164
	L = b + 388
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = 0
	goto h
u:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	J = aC
	goto j
s:
	f = l << 1
	goto t
K:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	T = aK + S*164 + -164
	U = b + 388
	if U == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	V = 0
	goto i
J:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	S = aJ
	goto l
H:
	g = p << 1
	goto I
L:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = a0 + -1
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + l1
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 37
	by = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	z = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	ac = r + t
	A = *(*float64)(unsafe.Add(a, uint32(ac)+2440))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = A
	av = *(*float64)(unsafe.Add(a, _consts[13]))
	if z != 1 {
		goto M
	}
	if h != 1 {
		goto e
	}
	if base.F64_ne(av, A) != 0 {
		goto e
	}
c:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	Fn2499(m, b+304)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
m:
	af = r + ae
	B = *(*float64)(unsafe.Add(a, uint32(af)+2456))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2464)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = B
	aw = *(*float64)(unsafe.Add(a, uint32(b)+520))
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	if am != 1 {
		goto N
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(aw, B) != 0 {
		goto b
	}
	goto c
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	ae = a2
	goto m
M:
	ad = base.I32_wrap_i64(z)
	if ad&-129 != 67 {
		goto O
	}
	if h&127 == 67 {
		goto P
	}
O:
	if ad != h {
		ae = t
		goto m
	}
	if base.I32_trunc_sat_f64_u(av) != base.I32_trunc_sat_f64_u(A) {
		goto e
	}
	goto c
P:
	bz = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	a1 = Fn2594(m, b+368, b+352)
	a = m.M
	if a1 != 0 {
		goto c
	}
	goto e
N:
	ag = base.I32_wrap_i64(am)
	if ag&-129 != 67 {
		goto Q
	}
	if i&127 == 67 {
		goto R
	}
Q:
	if ag != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aw) == base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	goto b
R:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	a3 = Fn2594(m, b+336, b+320)
	a = m.M
	if a3 == 0 {
		goto b
	}
	goto c
B:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	Fn1531(m, b+424, b+208, 88040, b+192, 1134080, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	Fn1531(m, b+408, b+176, 4488, b+160, 1134152, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = be + -1
	bX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 2
	goto g
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+604))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bh != 2 {
		goto w
	}
	if at == 0 {
		goto v
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	u = b + 32
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto n
	}
	if v&2147483519 == 67 {
		goto n
	}
	cc = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cc) != 0) != 0 {
		w = u
		goto S
	}
n:
	w = b + 16
S:
	b5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto d
y:
	ah = int32(b7)
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = b + 388
	ak = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ak == 0 {
		goto o
	}
	if aj == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if bj == aj {
		goto T
	}
	y = 0
U:
	if y != 0 {
		goto V
	}
	Fn20(m, x, ai)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	C = y
	j = ai
	goto p
o:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	y = ak
	goto U
x:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto d
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, N, O, n, P, Q, o, R, S, T, U, V, W, X, Y, Z int64
	var aa, p, f, q, r, ab, ac, ad, s, ae, af, t, u, ag, ah, v int64
	var w, ai, aj, x, ak, al, am, an, ao, ap, aq, ar, as, at, y, au int64
	var av, z, aw, ax, i, A, B, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, j, k, aS, aT, aU int64
	var aV, aW, aX, C int64
	var aY, b, aZ, a0, a1, a2, D, g, a3, a4, c, E, l, a5, a6, a7 int32
	var F, h, a8, d, a9, ba, bb, G, bc, bd, be, H, bf, bg, bh, I int32
	var bi, bj, bk, bl, bm, J, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var K, L, bw, bx, by, bz float64
	e = 0
	aY = m.G0
	b = aY - 736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	Fn567(m, b+656, l1, b+528)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(n+-1) {
		goto k
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+656))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
d:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 736
	return
a:
	return
g:
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if o != 7 {
		goto h
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bw) != 0 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn2612(m, b+704, b+48, 93352, 1183400)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1682(m, b+640, b+32, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto d
k:
	if n == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	a0 = Fn2487(m, b+512)
	a = m.M
	if a0 == 0 {
		goto d
	}
	goto g
h:
	D = base.I32_wrap_i64(o)
	switch D {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 33:
		goto r
	case 67:
		goto i
	default:
	}
	if D == 195 {
		goto i
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4665051914793123840
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if h|128 != 195 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+720))
	d = a8 + base.I32_trunc_sat_f64_u(bz)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch a9 + -6 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
b:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn2612(m, b+640, b+128, 86200, 1183616)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	Fn1689(m, b+640, b+112, b+96, b+80, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4642648265865560064
	goto c
r:
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	g = b + 720
	a3 = 0
	a4 = m.G0
	c = a4 - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(b+496)))
	l = E + base.I32_trunc_sat_f64_u(bx)
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a5 == a3 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a6 != 0 {
		goto x
	}
w:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
e:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	F = base.I32_wrap_i64(r)
	if F == 33 {
		goto y
	}
	if F != 6 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
j:
	m.G0 = c + 48
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4679407688361181184
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4665034322607079424
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4657900691166068736
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4679406588849553408
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4658340495817179136
	goto c
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(E+a7)))
	if f == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto j
y:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	by = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(by))
	goto j
t:
	if h != 195 {
		goto A
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = bl
B:
	if J != 98 {
		goto b
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	z = 4679406588849553408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	bn = Fn2594(m, b+480, b+464)
	a = m.M
	if bn == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	Fn1699(m, b+704, b+448)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	A = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	Fn1709(m, b+672, b+432, b+416, b+400)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	bq = Fn2593(m, b+384, 96736, 5)
	a = m.M
	if bq != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	br = Fn2593(m, b+368, 96752, 5)
	a = m.M
	if br != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	Fn2612(m, b+688, b+352, 93352, 1183544)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	Fn1682(m, b+640, b+336, b+320, b+304)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto d
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	Fn2612(m, b+688, b+192, 93352, 1183472)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn1682(m, b+640, b+176, b+160, b+144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto d
s:
	if h != 195 {
		goto C
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = bg
D:
	if I != 115 {
		goto b
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	x = 4679407688361181184
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	bi = Fn2594(m, b+288, b+272)
	a = m.M
	if bi == 0 {
		goto b
	}
	goto f
u:
	if h != 195 {
		goto E
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = bd
F:
	if H != 102 {
		goto b
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	v = 4665034322607079424
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	bf = Fn2594(m, b+256, b+240)
	a = m.M
	if bf != 0 {
		goto f
	}
	goto b
v:
	if h != 195 {
		goto G
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = ba
H:
	if G != 117 {
		goto b
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	t = 4657900691166068736
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	bc = Fn2594(m, b+224, b+208)
	a = m.M
	if bc == 0 {
		goto b
	}
	goto f
G:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = bb
	goto H
E:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = be
	goto F
C:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = bh
	goto D
A:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = bm
	goto B
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, s, t, af, ag, ah, u, v, ai, aj, w, i, j, e, x int32
	var ak, al, y, am, z, an, A, B, C, ao, ap, k, D, f, g, aq int32
	var ar, as, at, au, av, aw, ax, E, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, h, aH, aI, aJ, F, G, l, H, I, aK, n, aL, aM, aN int32
	var c, aO, aP, aQ, aR, aS, aT, J, K, aU, aV, L, N, aW, aX, O int64
	var o, aY, aZ, a0, a1, P, a2, a3, Q, R, d, a4, p, S, a5, a6 int64
	var q, T, U, a7, a8, V, W, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, X, bB, bC, bD, bE, bF, Y, bG, bH, bI, bJ, bK, bL int64
	var Z int64
	var bM, aa, ab, bN, ac, bO, r, ad, bP, bQ float64
	_, _, _, _, _, _ = ah, aj, ak, aq, aC, aM
	ae = m.G0
	b = ae - 848
	m.G0 = b
	s = -1
	t = 0
k:
	if s == 1 {
		C = t
		goto c
	}
	c = 0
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
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	Fn2612(m, b+816, b+440, 87856, 1237688)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	Fn2612(m, b+688, b+424, 87976, 1237760)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = v
	J = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if u < ai {
		z = v
		goto d
	}
	aj = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	if w <= i {
		x = i
		goto l
	}
	j = i
m:
	if j != 0 {
		goto n
	}
	e = 8
o:
	if e < w {
		j = e
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	x = e
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	y = Fn906(m, al, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = y
	if y != 0 {
		goto p
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 848
	return
q:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aN + -1
	goto e
a:
	aJ = int32(m.ExcTag)
	bL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aJ == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
c:
	if C != 0 {
		goto t
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	Fn2612(m, b+672, b+344, 68448, 1237832)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	aW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	Fn2612(m, b+656, b+328, 97128, 1237904)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = O
	o = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+768))
	D = base.I32_trunc_sat_f64_u(bM)
	f = k + D
	g = base.I32_wrap_i64(o)
	aq = base.B2i32(g != 72)
u:
	if g != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ar)
w:
	P = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(P+-1) {
		goto x
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto f
	}
g:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	Fn283(m, b+512, l1, b+136, b+120, b+104)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	ad = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ad
	h = k + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	bP = *(*float64)(unsafe.Add(a, uint32(h)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bP
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	Fn1685(m, b+496, b+88, b+72, b+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ad
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	bQ = *(*float64)(unsafe.Add(a, uint32(h)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bQ
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	Fn1685(m, b+480, b+40, b+24, b+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto q
d:
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	A = an + z*164 + -164
	B = b + 460
	if B == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = 0
	goto c
p:
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	z = am
	goto d
n:
	e = j << 1
	goto o
y:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aD + -1
	bj = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	Fn2612(m, b+752, b+408, 4488, 1238048)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	Fn711(m, b+464, l1, b+392, b+376, b+360)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
v:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	Fn1690(m, b+640, b+312)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	goto w
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	Fn2612(m, b+736, b+280, 97144, 1237976)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if g != 72 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aw == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+ax)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto A
	}
	q = 1
	r = base.F64_reinterpret_i64(d)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = r
i:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	Fn1682(m, b+528, b+184, b+168, b+152)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto u
x:
	if P == 0 {
		goto g
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	at = Fn2487(m, b+296)
	a = m.M
	if at == 0 {
		goto g
	}
	goto f
z:
	if g&-129 != 67 {
		goto B
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn1086(m, b+720, b+232, b+216)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
b:
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	Fn1583(m, b+608, b+200, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+608))
	q = a6
	r = bO
	goto h
A:
	if d&4398046511104 == 0 {
		goto C
	}
	E = b + 624
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+624))
	p = a4
	ac = bN
D:
	if base.I32_wrap_i64(p) != 0 {
		q = p
		r = ac
		goto h
	}
	goto b
C:
	p = int64(uint64(d)>>43) & 255
	ac = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto D
B:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	Fn1683(m, b+560, b+264, b+248)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bc
	goto i
r:
	F = int32(bL)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 460
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if I == 0 {
		goto j
	}
	if H == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if aK == H {
		goto E
	}
	n = 0
F:
	if n != 0 {
		goto G
	}
	Fn20(m, l, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	s = n
	t = G
	goto k
j:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	n = I
	goto F
}
func Fn948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, K, a2, a3, L, g, N, O, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, P, bd, be, Q, R, bf, bg, S, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, T, bq, br, U, bs, s, V, bt, bu, bv, bw, W, h, X int64
	var Y, Z, bx, by, aa, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, ab, ac, bT, bU, bV, bW, bX int64
	var bY, ad int64
	var bZ, b, i, k, b0, b1, c, ae, t, b2, b3, b4, af, b5, ag, b6 int32
	var b7, ah, b8, ai, u, b9, ca, aj, ak, cb, al, am, v, cc, cd, ce int32
	var cf, an, w, cg, ch, ao, ap, ci, aq, ar, x, cj, ck, cl, cm, cn int32
	var as, y, co, cp, at, au, cq, av, aw, z, cr, cs, ax, ay, az, A int32
	var ct, cu, aA, aB, cv, aC, aD, B, cw, cx, n, l, cy, f, aE, aF int32
	var cz, p, cA, aG, C, cB, cC, aH, aI, cD, aJ, aK, D, cE, cF, cG int32
	var cH, cI, cJ, cK, aL, cL, cM, E, cN, aM, F, cO, cP, aN, aO, cQ int32
	var aP, aQ, G, cR, cS, cT, cU, aR, j, e, aS, H, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, aT, I, c6, c7, aU, aV, c8, aW, aX int32
	var J, c9, da, db int32
	var dc, dd, de, df, aY, aZ, q, a0, dg, dh, di, dj, dk, a1, dl, r float64
	var d, dm, dn, do float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b6, ca, cc, ch, cj, cp, cr, cu, cw, cC, cE, cP, cR, c7, c9
	o = 0
	bZ = m.G0
	b = bZ - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_wrap_i64(K)
	switch i {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 33:
		goto w
	case 67:
		goto j
	default:
	}
	if i == 195 {
		goto j
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665051914793123840
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	b5 = Fn2593(m, b+352, 240, 6)
	a = m.M
	if b5 == 0 {
		goto x
	}
	if i == 195 {
		goto y
	}
	ag = 5
z:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	de = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = b7 + base.I32_trunc_sat_f64_u(de)
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	b9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if u != b9 {
		al = ai
		am = u
		goto A
	}
	ca = 0
	aj = u<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[31])) = aj
	ak = Fn906(m, ai, aj<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = ak
	cb = *(*int32)(unsafe.Add(a, _consts[30]))
	al = ak
	am = cb
A:
	v = al + am<<4
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = base.F64_convert_i32_u(ah + 4)
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = cd + 1
b:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 496
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4642648265865560064
	goto c
w:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	k = b + 448
	b0 = 0
	b1 = m.G0
	c = b1 - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = *(*float64)(unsafe.Add(a, uint32(b+368)))
	t = ae + base.I32_trunc_sat_f64_u(dc)
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b2 == b0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if b3 != 0 {
		goto C
	}
B:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
d:
	O = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	af = base.I32_wrap_i64(O)
	if af == 33 {
		goto D
	}
	if af != 6 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
k:
	m.G0 = c + 48
	goto c
u:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679069588535640064
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679067389512384512
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4657900691166068736
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679065190489128960
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658340495817179136
	goto c
C:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(ae+b4)))
	if g == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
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
E:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto k
D:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	dd = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dd))
	goto k
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	ce = Fn2593(m, b+336, 2784, 6)
	a = m.M
	if ce == 0 {
		goto F
	}
	cf = 0
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, _consts[29]))
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	cg = *(*int32)(unsafe.Add(a, _consts[31]))
	if w != cg {
		aq = an
		ar = w
		goto G
	}
	ch = 0
	ao = w<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[31])) = ao
	ap = Fn906(m, an, ao<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = ap
	ci = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = ap
	ar = ci
G:
	x = aq + ar<<4
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(x))) = 3
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = df
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ck + 1
	goto b
y:
	ag = 4
	goto z
F:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	cl = Fn2593(m, b+320, 64264, 7)
	a = m.M
	if cl == 0 {
		goto H
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(P+-1) {
		goto I
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto f
	}
	q = float64(1)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = q
	cn = 0
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	co = *(*int32)(unsafe.Add(a, _consts[31]))
	if y != co {
		av = as
		aw = y
		goto J
	}
	cp = 0
	at = y<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[31])) = at
	au = Fn906(m, as, at<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = au
	cq = *(*int32)(unsafe.Add(a, _consts[30]))
	av = au
	aw = cq
J:
	z = av + aw<<4
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = q
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = cs + 1
	goto b
H:
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = base.I32_trunc_sat_f64_u(a0)
	if K&4294967295 != 0 {
		goto m
	}
	if ax != 0 {
		goto m
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	ct = *(*int32)(unsafe.Add(a, _consts[31]))
	if A != ct {
		aC = az
		aD = A
		goto K
	}
	cu = 0
	aA = A<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[31])) = aA
	aB = Fn906(m, az, aA<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = aB
	cv = *(*int32)(unsafe.Add(a, _consts[30]))
	aC = aB
	aD = cv
K:
	B = aC + aD<<4
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(B))) = ay
	*(*float64)(unsafe.Add(a, uint32(B)+8)) = float64(0)
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = cx + 1
	goto b
f:
	q = float64(0)
	goto l
I:
	if P == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	cm = Fn2487(m, b+304)
	a = m.M
	if cm == 0 {
		goto f
	}
	q = float64(1)
	goto l
m:
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	n = b + 288
	l = b + 272
	cy = m.G0
	f = cy - 32
	m.G0 = f
	S = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if S != 1 {
		goto L
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l)+8))
	dg = *(*float64)(unsafe.Add(a, uint32(n)))
	dh = *(*float64)(unsafe.Add(a, uint32(l)))
	p = base.B2i32(bh == 1) & base.F64_eq(dg, dh)
g:
	m.G0 = f + 32
	if p == 0 {
		goto M
	}
	cA = 0
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	cB = *(*int32)(unsafe.Add(a, _consts[31]))
	if C != cB {
		aJ = aG
		aK = C
		goto N
	}
	cC = 0
	aH = C<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[31])) = aH
	aI = Fn906(m, aG, aH<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = aI
	cD = *(*int32)(unsafe.Add(a, _consts[30]))
	aJ = aI
	aK = cD
N:
	D = aJ + aK<<4
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = float64(0)
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = cF + 1
	goto b
M:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[32]))
	cI = Fn2593(m, b+256, 7576, 6)
	a = m.M
	if cI == cG {
		goto h
	}
	if cH == i {
		goto h
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	Fn1165(m, b+480, b+240)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_eq(dk, float64(0)) != 0 {
		goto O
	}
	if i != 72 {
		goto P
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = base.I32_trunc_sat_f64_u(a0)
	cL = *(*int32)(unsafe.Add(a, uint32(cK+aL)))
	a1 = base.F64_convert_i32_u(cL)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a1
	s = T
	E = aL
	r = a1
Q:
	cN = 0
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	cO = *(*int32)(unsafe.Add(a, _consts[31]))
	if F != cO {
		aP = aM
		aQ = F
		goto R
	}
	cP = 0
	aN = F<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[31])) = aN
	aO = Fn906(m, aM, aN<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = aO
	cQ = *(*int32)(unsafe.Add(a, _consts[30]))
	aP = aO
	aQ = cQ
R:
	G = aP + aQ<<4
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(G))) = 12
	*(*float64)(unsafe.Add(a, uint32(G)+8)) = r
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = cS + 1
	d = float64(0)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = r
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	if s != V {
		goto T
	}
	if base.F64_lt(d, r) != 0 {
		goto n
	}
	goto b
L:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = base.I32_wrap_i64(S)
	if aF&-129 != 67 {
		goto U
	}
	if aE&-129 == 67 {
		bi = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = bi
		bj = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = bj
		bk = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bk
		bl = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = bl
		cz = Fn2594(m, f+16, f)
		a = m.M
		p = cz
		goto g
	}
U:
	if aF != aE {
		p = 0
		goto g
	}
	di = *(*float64)(unsafe.Add(a, uint32(n)))
	dj = *(*float64)(unsafe.Add(a, uint32(l)))
	p = base.B2i32(base.I32_trunc_sat_f64_u(di) == base.I32_trunc_sat_f64_u(dj))
	goto g
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	Fn2633(m, b)
	a = m.M
	db = m.ExcPending
	if db == 0 {
		goto b
	}
a:
	return
O:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	ab = 4682995394802614272
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn1270(m, b+480, b+224, b+208)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_eq(dn, float64(0)) != 0 {
		goto h
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bW
	Fn2612(m, b+432, b+192, 64976, 1051272)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = 0
	do = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aT = *(*int32)(unsafe.Add(a, _consts[29]))
	I = *(*int32)(unsafe.Add(a, _consts[30]))
	c6 = *(*int32)(unsafe.Add(a, _consts[31]))
	if I != c6 {
		aW = aT
		aX = I
		goto V
	}
	c7 = 0
	aU = I<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[31])) = aU
	aV = Fn906(m, aT, aU<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = aV
	c8 = *(*int32)(unsafe.Add(a, _consts[30]))
	aW = aV
	aX = c8
V:
	J = aW + aX<<4
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(J))) = 16
	*(*float64)(unsafe.Add(a, uint32(J)+8)) = do
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = da + 1
	goto b
P:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	Fn1690(m, b+480, b+176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bs
	dl = *(*float64)(unsafe.Add(a, uint32(b)+448))
	s = U
	E = ax
	r = dl
	goto Q
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = d
	if i != 72 {
		goto W
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	j = base.I32_trunc_sat_f64_u(d)
X:
	if 2147483646 < uint32(j) {
		goto p
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto p
	}
	e = b + 480
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aS + E
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cV) <= uint32(j) {
		goto Y
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(j) < uint32(cW) {
		goto Z
	}
Y:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = W
e:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if base.I32_wrap_i64(Y) != 0 {
		aa = Y
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(E)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	Fn1583(m, b+480, b+32, j)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aa = by
aa:
	dm = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = dm
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	Fn948(m, b+480, b+16)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto S
T:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	cT = Fn2606(m, b+160, b+144)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != -1 {
		goto b
	}
	goto n
W:
	if i&-129 != 67 {
		goto ab
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	Fn1086(m, b+480, b+96, b+80)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bI
	goto i
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ac
	}
	aR = 0
ad:
	j = aR
	goto X
ac:
	aR = -1
	goto ad
p:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	Fn1683(m, b+432, b+64, b+48)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto i
Z:
	cX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = *(*int64)(unsafe.Add(a, uint32(aS+cX+j<<3)))
	if h == 0 {
		X = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = X
		*(*int64)(unsafe.Add(a, uint32(e))) = X
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn2482(m, e, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
ab:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	Fn1683(m, b+480, b+128, b+112)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	goto i
}
func Fn1090(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, K, x, L, N, au, av, aw, f, ax, ay, az, aA, O, P, aB int64
	var aC, y, Q, R, aD, aE, aF, g, aG, aH, aI, aJ, S, aK, aL, aM int64
	var z, aN, aO, aP, aQ, aR, aS, aT, aU, aV, T, aW, aX, l, U, aY int64
	var aZ, a0, a1, a2, a3, a4, A, e, a5, B, V, W, a6, a7, a8, h int64
	var a9, ba, bb, bc, X, Y, bd, be, bf, bg, bh, bi, Z, bj, bk int64
	var bl, b, aa, bm, ab, bn, bo, bp, ac, bq, br, bs, ad, bt, ae, n int32
	var bu, o, p, af, i, ag, ah, j, C, bv, D, E, bw, ai, bx, by int32
	var bz, aj, bA, bB, bC, ak, bD, bE, bF, al, bG, bH, am, bI, bJ int32
	var F, bK, q, G, bL, r, s, bM, c, an, ao, k, bN, t, d, H float64
	var ap, aq, bO, u, bP, bQ, ar, I, bR, v, w, as, at float64
	J = 0
	bl = m.G0
	b = bl - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = base.I32_wrap_i64(K)
	if aa != 33 {
		goto y
	}
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(x) != 7 {
		f = x
		q = F
		goto i
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		f = x
		q = F
		goto i
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	N = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn1127(m, b+448, b+64, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	f = aw
	q = bK
i:
	ab = base.I32_wrap_i64(f)
	if ab != 5 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = q
j:
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1282(m, l0, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	m.G0 = b + 480
	return
y:
	if 11 < uint32(aa+-80) {
		goto d
	}
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(y) != 7 {
		r = G
		g = y
		goto k
	}
	if base.I32_trunc_sat_f64_u(G) == 0 {
		r = G
		g = y
		goto k
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	R = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	Fn1127(m, b+448, b+368, b+352)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	r = bL
	g = aF
k:
	ac = base.I32_wrap_i64(g)
	if ac != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = r
l:
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aK
	if S&4294967167 != 67 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	Fn1605(m, b+464, b+320)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(z) != 1 {
		goto d
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	if z == 1 {
		c = s
		goto B
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn1001(m, b+464, b+96)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+464))
	c = bM
B:
	an = float64(0)
	if base.F64_gt(c, an) == 0 {
		goto m
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto m
	}
	ao = float64(0)
	if base.F64_eq(base.F64_sub(c, base.F64_trunc(c)), ao) != 0 {
		goto e
	}
	if base.F64_eq(c, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(c))) != 0 {
		goto e
	}
	H = ao
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	goto b
a:
	return
z:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = q
	if ab&-129 == 67 {
		ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	Fn982(m, b+448, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto j
d:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	Fn1153(m, b+400, b+304, b+288)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(T+-1) {
		goto C
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto o
	}
p:
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	l = K
	u = bO
f:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	aj = base.I32_wrap_i64(U)
	if aj == 7 {
		goto q
	}
	if aj != 33 {
		goto D
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	Fn1131(m, b+448, b+256)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = a1
	ar = bP
E:
	if base.I32_wrap_i64(A) == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ar
F:
	e = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a5
	if base.I32_wrap_i64(e) != 33 {
		goto G
	}
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(B) != 7 {
		h = B
		v = I
		goto s
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		h = B
		v = I
		goto s
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	W = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn1127(m, b+448, b+176, b+160)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+448))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	h = a8
	v = bR
s:
	al = base.I32_wrap_i64(h)
	if al != 5 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = v
t:
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn1282(m, l0, b+128, b+112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
	if ac&-129 == 67 {
		aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
		goto l
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	Fn982(m, b+448, b+336)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto l
e:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	k = float64(0)
	ad = b + 80
	bt = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*float64)(unsafe.Add(a, uint32(ad)))
	n = ae + base.I32_trunc_sat_f64_u(bN)
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(ae+(bu-o)+-4)))
	if p < bt {
		d = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < af {
		E = af
		goto u
	}
	aR = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	i = base.I32_wrap_i64(aR)
	if 83 <= i {
		goto I
	}
	j = 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < C {
		goto J
	}
	if p < o {
		d = k
		goto c
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(j)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto v
	}
	D = base.I32_trunc_sat_f64_s(t)
K:
	if D < 0 {
		d = k
		goto c
	}
	E = D
u:
	d = base.F64_convert_i32_u(E)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ai = base.I32_trunc_sat_f64_s(d)
L:
	H = base.F64_convert_i32_u(base.F64_ge(s, k) & base.F64_lt(s, base.F64_convert_i32_s(ai)))
	goto n
m:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		H = an
		goto n
	}
	goto e
I:
	if !(85 <= uint32(i)) {
		j = 2
		goto g
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto g
	}
	if i == 90 {
		goto M
	}
	ag = 8
N:
	if i == 89 {
		goto O
	}
	ah = ag
P:
	j = ah
	goto g
M:
	ag = 4
	goto N
O:
	ah = 2
	goto P
v:
	bv = Fn2490(m, t)
	a = m.M
	D = bv
	goto K
J:
	if C*j+o <= p {
		E = C
		goto u
	}
	d = k
	goto c
w:
	bw = Fn2490(m, d)
	a = m.M
	ai = bw
	goto L
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
C:
	if T == 0 {
		goto p
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	by = Fn2487(m, b+272)
	a = m.M
	if by == 0 {
		goto p
	}
	goto o
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
r:
	Fn1412(m, b+464, base.I32_wrap_i64(l))
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto F
q:
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ak = bz + base.I32_trunc_sat_f64_u(bQ)
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+5)))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	A = a4
	ar = base.F64_convert_i32_s(bD)
	goto E
D:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	Fn1129(m, b+464, b+240)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bC != 7 {
		goto r
	}
	goto q
G:
	if e == 0 {
		goto h
	}
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = base.I32_trunc_sat_f64_u(w)
	if am == base.I32_trunc_sat_f64_u(u) {
		goto h
	}
	if base.B2i32(e == 7)&base.B2i32(am == 0) != 0 {
		goto h
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn1153(m, b+384, b+224, b+208)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(Z+-1) {
		goto R
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+384))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		l = e
		u = w
		goto f
	}
x:
	goto Q
H:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = v
	if al&-129 == 67 {
		a9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
		goto t
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	Fn982(m, b+448, b+144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto t
R:
	if Z == 0 {
		l = e
		u = w
		goto f
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bJ = Fn2487(m, b+192)
	a = m.M
	if bJ == 0 {
		l = e
		u = w
		goto f
	}
	goto x
	goto x
}
func Fn1099(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, d, ax, n, ay, o, az, aA, aB, p, aC, q, aD, c, aE int32
	var aF, e, aG, r, s, aH, aI, f, aJ, t, u, aK, aL, g, aM, v int32
	var w, aN, aO, h, aP, x, y, aQ, aR, i, aS, z, A, aT, aU, j int32
	var aV, B, C, aW, aX, k, aY, D, E, aZ, a0, l, a1, F, G int32
	var a2, a3, H, I, J, K, L, N, O, P, Q, R, S, T, U, V float64
	var W, X float64
	var a4, a5, a6, a7, a8, a9, Y, Z, ba, bb, aa, bc, bd, ab, ac, be int64
	var bf, ad, bg, bh, ae, af, bi, bj, ag, bk, bl, ah, ai, bm, bn, aj int64
	var bo, bp, ak, al, bq, br, am, bs, bt, an, ao, bu, bv, ap, bw, bx int64
	var aq, ar, by, bz, as, bA, bB, at, au, bC, bD, av, bE, bF int64
	aw = m.G0
	b = aw - 704
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto b
	}
	if d < 6 {
		goto b
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a2) == 0) != 0 {
		goto b
	}
	if d == 9 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ax
u:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	q = Fn2481(m, aC, 195)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = p + q
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	Z = 4675283970001207296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	Fn1164(m, b+672, b+400, b+384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aa+-1) {
		goto v
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+672))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto k
	}
c:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	ac = 4675286169024462848
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	Fn1164(m, b+640, b+352, b+336)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(ad+-1) {
		goto w
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+640))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto l
	}
d:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	af = 4675288368047718400
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn1164(m, b+608, b+304, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(ag+-1) {
		goto x
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+608))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto m
	}
e:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	ai = 4675290567070973952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	Fn1164(m, b+576, b+256, b+240)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aj+-1) {
		goto y
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+576))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto n
	}
f:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	al = 4675292766094229504
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = al
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn1164(m, b+544, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(am+-1) {
		goto z
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+544))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto o
	}
g:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = 4675294965117485056
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn1164(m, b+512, b+160, b+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(ap+-1) {
		goto A
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+512))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto p
	}
h:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	ar = 4675297164140740608
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn1164(m, b+480, b+112, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(as+-1) {
		goto B
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+480))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto q
	}
i:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = 4675299363163996160
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn1164(m, b+448, b+64, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(av+-1) {
		goto C
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+448))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto r
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
s:
	m.G0 = b + 704
	return
b:
	Fn2501(m, 42, 36696)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	Fn1507(m, b+688, b+416)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	n = base.I32_trunc_sat_f64_u(a3)
	if n != 0 {
		goto D
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn1094(m, l0, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto s
D:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(o+n))))
	if az != 0 {
		p = o
		goto u
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn1094(m, l0, b+16)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto s
	}
a:
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = 100
	*(*uint8)(unsafe.Add(a, uint32(c+e)+4)) = uint8(aG)
	r = -1
	if r < e {
		goto E
	}
	s = r
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	goto c
v:
	if aa == 0 {
		goto c
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	aF = Fn2487(m, b+368)
	a = m.M
	if aF == 0 {
		goto c
	}
	goto k
E:
	s = e
	goto F
l:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = 103
	*(*uint8)(unsafe.Add(a, uint32(c+f)+4)) = uint8(aJ)
	t = -1
	if t < f {
		goto G
	}
	u = t
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	goto d
w:
	if ad == 0 {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	aI = Fn2487(m, b+320)
	a = m.M
	if aI == 0 {
		goto d
	}
	goto l
G:
	u = f
	goto H
m:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = 105
	*(*uint8)(unsafe.Add(a, uint32(c+g)+4)) = uint8(aM)
	v = -1
	if v < g {
		goto I
	}
	w = v
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	goto e
x:
	if ag == 0 {
		goto e
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	aL = Fn2487(m, b+272)
	a = m.M
	if aL == 0 {
		goto e
	}
	goto m
I:
	w = g
	goto J
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 109
	*(*uint8)(unsafe.Add(a, uint32(c+h)+4)) = uint8(aP)
	x = -1
	if x < h {
		goto K
	}
	y = x
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	goto f
y:
	if aj == 0 {
		goto f
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	aO = Fn2487(m, b+224)
	a = m.M
	if aO == 0 {
		goto f
	}
	goto n
K:
	y = h
	goto L
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = 115
	*(*uint8)(unsafe.Add(a, uint32(c+i)+4)) = uint8(aS)
	z = -1
	if z < i {
		goto M
	}
	A = z
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	goto g
z:
	if am == 0 {
		goto g
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	aR = Fn2487(m, b+176)
	a = m.M
	if aR == 0 {
		goto g
	}
	goto o
M:
	A = i
	goto N
p:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = 117
	*(*uint8)(unsafe.Add(a, uint32(c+j)+4)) = uint8(aV)
	B = -1
	if B < j {
		goto O
	}
	C = B
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	goto h
A:
	if ap == 0 {
		goto h
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	aU = Fn2487(m, b+128)
	a = m.M
	if aU == 0 {
		goto h
	}
	goto p
O:
	C = j
	goto P
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = 118
	*(*uint8)(unsafe.Add(a, uint32(c+k)+4)) = uint8(aY)
	D = -1
	if D < k {
		goto Q
	}
	E = D
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	goto i
B:
	if as == 0 {
		goto i
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	aX = Fn2487(m, b+80)
	a = m.M
	if aX == 0 {
		goto i
	}
	goto q
Q:
	E = k
	goto R
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = 121
	*(*uint8)(unsafe.Add(a, uint32(c+l)+4)) = uint8(a1)
	F = -1
	if F < l {
		goto S
	}
	G = F
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	goto j
C:
	if av == 0 {
		goto j
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	a0 = Fn2487(m, b+32)
	a = m.M
	if a0 == 0 {
		goto j
	}
	goto r
S:
	G = l
	goto T
}
func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, R, i, p, e, q, S, T, r, s, U, V, j, t, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, k, ap, aq, ar, as, at, au, u, v, av, aw, w, x, ax int64
	var ay, y, z, az, aA, A, B, aB, aC, C, aD, aE, D, aF, aG, aH int64
	var aI, E, F, aJ, aK int64
	var aL, b, l, f, aM, aN, aO, G, aP, aQ, aR, H, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, I, J, K, a3, L, N, O, a4, a5 int32
	var a6, a7, a8, a9, ba, bb int32
	var bc, bd, n, P, o, Q, be, bf, g, h, bg, bh, bi float64
	c = 0
	aL = m.G0
	b = aL - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = l + base.I32_trunc_sat_f64_u(bc)
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aM) < 2 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aN) < 2 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+aO)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aQ != 0 {
		goto m
	}
n:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = T
	r = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	U = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	Fn1271(m, b+672, b+448, b+432)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+672))
	j = *(*int64)(unsafe.Add(a, uint32(b)+680))
	t = j & 4294967295
	if t != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn1244(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	m.G0 = b + 688
	return
o:
	Fn2501(m, 42, 46352)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	Fn1141(m, b+560, b+304, b+288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if aZ != 0 {
		goto p
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto b
	}
p:
	u = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Fn1139(m, b+672, b+272, b+256, 378559351)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a1 != 2 {
		goto b
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto b
	}
	w = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	Fn1090(m, b+672, b+240, b+224)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto h
	}
	K = base.I32_trunc_sat_f64_s(g)
q:
	y = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn1090(m, b+640, b+208, b+192)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto i
	}
	O = base.I32_trunc_sat_f64_s(h)
r:
	if O|K == 0 {
		goto s
	}
	A = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	Fn1139(m, b+672, b+176, b+160, 1217607948)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a5 != 2 {
		goto b
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bg) != 0 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	D = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn1139(m, b+544, b+144, b+128, 344506837)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	Fn1082(m, b+672, b+112, b+96)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(bh, float64(0)) != 0 {
		goto b
	}
	Fn2501(m, 42, 46264)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2501(m, 42, 46192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 7248)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+aR)))
	if e != 0 {
		goto u
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q
	goto d
k:
	if d&4398046511104 == 0 {
		goto v
	}
	G = b + 672
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	R = *(*int64)(unsafe.Add(a, uint32(b)+680))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+672))
	i = R
	n = bd
w:
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = n
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		goto n
	}
	goto l
v:
	i = int64(uint64(d)>>43) & 255
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto w
u:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		H = b + 672
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
e:
	if t != 6 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	Fn2440(m, b+672, b+416, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+672))
	k = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = o
	if 1 < uint64(k+-1) {
		goto y
	}
	Q = float64(0)
	if base.F64_gt(o, Q)|base.F64_lt(o, Q) == 1 {
		goto g
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
y:
	if k == 0 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	aV = Fn2487(m, b+320)
	a = m.M
	if aV != 0 {
		goto g
	}
	goto j
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
h:
	if base.F64_lt(g, float64(0)) != 0 {
		goto z
	}
	I = 2147483647
A:
	if base.F64_ne(g, g) != 0 {
		goto B
	}
	J = I
C:
	K = J
	goto q
z:
	I = -2147483648
	goto A
B:
	J = 0
	goto C
i:
	if base.F64_lt(h, float64(0)) != 0 {
		goto D
	}
	L = 2147483647
E:
	if base.F64_ne(h, h) != 0 {
		goto F
	}
	N = L
G:
	O = N
	goto r
D:
	L = -2147483648
	goto E
F:
	N = 0
	goto G
s:
	E = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn1139(m, b+672, b+80, b+64, 1512546099)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if ba != 0 {
		goto b
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto o
	}
	goto b
	goto b
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, a0, co, cp, cq, a1, cr, cs, a2, a3, a4, ct, cu, cv, cw, q int64
	var cx, cy, cz, cA, cB, a5, ag, a6, x, cC, cD, a7, j, a8, a9, ba int64
	var bb, bc, cE, cF, cG, cH, cI, cJ, cK, cL, bd, be, bf, bg, cM, cN int64
	var cO, b, cP, bh, bi, ah, ai, aj, A, bj, B, C, bk, cQ, bl, bm int32
	var ak, D, cR, cS, cT, cU, k, bn, bo, E, bp, bq, r, F, al, am int32
	var an, br, bs, cV, cW, ao, y, cX, cY, cZ, c0, c1, bt, bu, ap, aq int32
	var ar, G, bv, H, I, bw, c2, bx, by, as, J, c3, c4, c5, c6, l int32
	var bz, bA, K, bB, bC, s, L, at, au, av, bD, bE, c7, c8, aw, c9 int32
	var da, bF, bG, bH, ax, ay, az, N, bI, O, P, bJ, db, bK, bL, aA int32
	var Q, dc, dd, de, df, n, bM, bN, R, bO, bP, t, S, aB, aC, aD int32
	var bQ, bR, dg, dh, aE, bS, bT, di, dj, dk, dl, bU, bV, aF, aG, aH int32
	var T, bW, U, V, bX, dm, bY, bZ, aI, W, dn, do, dp, dq, o, b0 int32
	var b1, X, b2, b3, u, Y, aJ, aK, aL, b4, b5, dr, ds, aM, dt, b6 int32
	var b7, aN, aO, aP, Z, b8, aa, ab, b9, du, ca, cb, aQ, ac, dv, dw int32
	var dx, dy, p, cc, cd, ad, ce, cf, v, ae, aR, aS, aT, cg, ch, dz int32
	var dA, aU, z, aV, dB, c, ci, dC, cj, aW, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, aX, dL, aY, ck, cl, cm, dM, dN, dO, dP, dQ, dR int32
	var d, dS, e, af, f, aZ, w, g, cn, h, dT, dU, dV float64
	i = 0
	cO = m.G0
	b = cO - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cP == 72 {
		goto D
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto E
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	ah = base.I32_trunc_sat_f64_s(d)
F:
	ai = 0
	if 65536 < ah {
		goto G
	}
	aj = ah
H:
	if ai < aj {
		goto I
	}
	A = ai
J:
	bj = 4
	if bj < A {
		goto K
	}
	B = bj
L:
	if 16777217 <= A {
		goto M
	}
	C = B << 3
	bk = C + 16
	if uint32(bk) < 8193 {
		goto N
	}
	cQ = Fn2503(m, bk, 72)
	a = m.M
	k = cQ
g:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bo + k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	bp = k + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	if C == bn {
		goto O
	}
	base.MemoryFill(m, bo+bp, int32(0), C)
O:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	r = base.I32_trunc_sat_f64_u(d)
P:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	al = F + k
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(am) <= uint32(r) {
		ao = F
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(an) <= uint32(r) {
		ao = F
		goto i
	}
	if uint32(am) < uint32(an) {
		goto Q
	}
	br = an
R:
	bs = (br - r) << 3
	if bs == 0 {
		goto S
	}
	cV = *(*int32)(unsafe.Add(a, uint32(al)+4))
	base.MemoryFill(m, F+cV+r<<3, int32(0), bs)
S:
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = cW
i:
	*(*int32)(unsafe.Add(a, uint32(ao+k))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
b:
	m.G0 = b + 432
	return
T:
	Fn2501(m, 42, 5984)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2501(m, 45, 5936)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	z = b + 416
	aV = b + 144
	dB = m.G0
	c = dB - 48
	m.G0 = c
	ci = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if ci == 6 {
		goto V
	}
	if ci != 33 {
		goto W
	}
	dC = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = *(*float64)(unsafe.Add(a, uint32(aV)))
	aW = cj + base.I32_trunc_sat_f64_u(dT)
	dD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dD == dC {
		goto X
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if dE != 0 {
		goto Y
	}
X:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a7
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
	Fn1221(m, z, c)
	a = m.M
j:
	m.G0 = c + 48
	dV = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(dV, float64(0)) != 0 {
		goto T
	}
	dJ = 7
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aX = Fn2481(m, dK, dJ)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aY = y + aX
	*(*int64)(unsafe.Add(a, uint32(aY))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	ck = aX + 16
	cl = 2147483647
	if uint32(ck) < uint32(cl) {
		goto Z
	}
	cm = cl
aa:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cm
	bb = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aX)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	cE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn1139(m, b+352, b+128, b+112, 132808088)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	Fn1148(m, b+416, b+96, b+80)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34]))) = 2
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[35]))) = 4503668346847232
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	Fn2575(m, 1048576, 0, b+64)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35]))) = 1
	bd = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	cM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
k:
	if base.I32_trunc_sat_f64_u(cn) != 0 {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		goto U
	}
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aN = base.I32_trunc_sat_f64_s(h)
ab:
	aO = 0
	if 65536 < aN {
		goto ac
	}
	aP = aN
ad:
	if aO < aP {
		goto ae
	}
	Z = aO
af:
	b8 = 4
	if b8 < Z {
		goto ag
	}
	aa = b8
ah:
	if 16777217 <= Z {
		goto ai
	}
	ab = aa << 3
	b9 = ab + 16
	if uint32(b9) < 8193 {
		goto aj
	}
	du = Fn2503(m, b9, 72)
	a = m.M
	p = du
m:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = cd + p
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	ce = p + 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO
	if ab == cc {
		goto ak
	}
	base.MemoryFill(m, cd+ce, int32(0), ab)
ak:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_u(h)
al:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = ae + p
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(aS) <= uint32(v) {
		aU = ae
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(aT) <= uint32(v) {
		aU = ae
		goto o
	}
	if uint32(aS) < uint32(aT) {
		goto am
	}
	cg = aT
an:
	ch = (cg - v) << 3
	if ch == 0 {
		goto ao
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	base.MemoryFill(m, ae+dz+v<<3, int32(0), ch)
ao:
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = dA
o:
	*(*int32)(unsafe.Add(a, uint32(aU+p))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	goto b
c:
	switch base.I32_wrap_i64(x) {
	case 0:
		cn = w
		goto k
	default:
		goto e
	case 6:
		goto ap
	}
aq:
	Fn2501(m, 45, 5936)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn2501(m, 45, 5936)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2501(m, 45, 5936)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = *(*float64)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(dS))+12))
	if cX != 0 {
		goto as
	}
	Fn1412(m, b+384, 72)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn1328(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(cZ)
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	co = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	c1 = Fn2607(m, b+240, b+224)
	a = m.M
	switch c1 {
	case 0, 2:
		goto at
	default:
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto ar
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto p
	}
	ap = base.I32_trunc_sat_f64_s(e)
au:
	aq = 0
	if 65536 < ap {
		goto av
	}
	ar = ap
aw:
	if aq < ar {
		goto ax
	}
	G = aq
ay:
	bv = 4
	if bv < G {
		goto az
	}
	H = bv
aA:
	if 16777217 <= G {
		goto aB
	}
	I = H << 3
	bw = I + 16
	if uint32(bw) < 8193 {
		goto aC
	}
	c2 = Fn2503(m, bw, 72)
	a = m.M
	l = c2
q:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bA + l
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	bB = l + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(K))) = aq
	if I == bz {
		goto aD
	}
	base.MemoryFill(m, bA+bB, int32(0), I)
aD:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto r
	}
	s = base.I32_trunc_sat_f64_u(e)
aE:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	at = L + l
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) <= uint32(s) {
		aw = L
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(av) <= uint32(s) {
		aw = L
		goto s
	}
	if uint32(au) < uint32(av) {
		goto aF
	}
	bD = av
aG:
	bE = (bD - s) << 3
	if bE == 0 {
		goto aH
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	base.MemoryFill(m, L+c7+s<<3, int32(0), bE)
aH:
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = c8
s:
	*(*int32)(unsafe.Add(a, uint32(aw+l))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	goto b
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aI
	}
	bh = 2147483647
aJ:
	if base.F64_ne(d, d) != 0 {
		goto aK
	}
	bi = bh
aL:
	ah = bi
	goto F
aI:
	bh = -2147483648
	goto aJ
aK:
	bi = 0
	goto aL
G:
	aj = 4
	goto H
I:
	A = aj
	goto J
K:
	B = A
	goto L
M:
	Fn2571(m, base.I64_extend_i32_u(B))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+23)>>3))+uint32(_consts[36]))))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[5]))))
	ak = bl * 12
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	if !(uint32(cR) <= uint32(D)) {
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6]))) = D + bm
		cS = *(*int32)(unsafe.Add(a, _consts[8]))
		cT = 72
		*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(D)>>4)))) = uint8(cT)
		k = D
		goto g
	}
	cU = Fn2503(m, bm, 72)
	a = m.M
	k = cU
	goto g
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aM
	}
	bq = 0
aN:
	r = bq
	goto P
aM:
	bq = -1
	goto aN
Q:
	br = am
	goto R
t:
	af = *(*float64)(unsafe.Add(a, uint32(b)+400))
	bF = base.I32_trunc_sat_f64_u(af)
	q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if q != 6 {
		goto u
	}
	if bF != 57552 {
		goto u
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto aq
	}
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	ax = base.I32_trunc_sat_f64_s(f)
aO:
	ay = 0
	if 65536 < ax {
		goto aP
	}
	az = ax
aQ:
	if ay < az {
		goto aR
	}
	N = ay
aS:
	bI = 4
	if bI < N {
		goto aT
	}
	O = bI
aU:
	if 16777217 <= N {
		goto aV
	}
	P = O << 3
	bJ = P + 16
	if uint32(bJ) < 8193 {
		goto aW
	}
	db = Fn2503(m, bJ, 72)
	a = m.M
	n = db
w:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bN + n
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	bO = n + 16
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	if P == bM {
		goto aX
	}
	base.MemoryFill(m, bN+bO, int32(0), P)
aX:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto x
	}
	t = base.I32_trunc_sat_f64_u(f)
aY:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = S + n
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(aC) <= uint32(t) {
		aE = S
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(aD) <= uint32(t) {
		aE = S
		goto y
	}
	if uint32(aC) < uint32(aD) {
		goto aZ
	}
	bQ = aD
a0:
	bR = (bQ - t) << 3
	if bR == 0 {
		goto a1
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	base.MemoryFill(m, S+dg+t<<3, int32(0), bR)
a1:
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = dh
y:
	*(*int32)(unsafe.Add(a, uint32(aE+n))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	goto b
as:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	Fn1121(m, b+416, b+272, b+256)
	a = m.M
	da = m.ExcPending
	if da == 0 {
		cv = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
		cw = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
		goto t
	}
a:
	return
at:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	cr = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	a2 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	Fn1121(m, b+400, b+208, b+192)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto t
p:
	if base.F64_lt(e, float64(0)) != 0 {
		goto a2
	}
	bt = 2147483647
a3:
	if base.F64_ne(e, e) != 0 {
		goto a4
	}
	bu = bt
a5:
	ap = bu
	goto au
a2:
	bt = -2147483648
	goto a3
a4:
	bu = 0
	goto a5
av:
	ar = 4
	goto aw
ax:
	G = ar
	goto ay
az:
	H = G
	goto aA
aB:
	Fn2571(m, base.I64_extend_i32_u(H))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+23)>>3))+uint32(_consts[36]))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[5]))))
	as = bx * 12
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6])))
	c3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[7])))
	if !(uint32(c3) <= uint32(J)) {
		*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6]))) = J + by
		c4 = *(*int32)(unsafe.Add(a, _consts[8]))
		c5 = 72
		*(*uint8)(unsafe.Add(a, uint32(c4+int32(uint32(J)>>4)))) = uint8(c5)
		l = J
		goto q
	}
	c6 = Fn2503(m, by, 72)
	a = m.M
	l = c6
	goto q
r:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a6
	}
	bC = 0
a7:
	s = bC
	goto aE
a6:
	bC = -1
	goto a7
aF:
	bD = au
	goto aG
u:
	bS = base.I32_wrap_i64(q)
	if bS&-129 == 67 {
		w = af
		x = q
		goto c
	}
	if bS < 6 {
		w = af
		x = q
		goto c
	}
	bT = 0
	if base.B2i32(q != 7)|base.B2i32(bF != bT) == bT {
		w = af
		x = q
		goto c
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	Fn1121(m, b+368, b+176, b+160)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = a5 & 4294967295
	if ag != 7 {
		w = aZ
		x = ag
		goto c
	}
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		w = aZ
		x = ag
		goto c
	}
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	cn = float64(0)
	goto k
v:
	if base.F64_lt(f, float64(0)) != 0 {
		goto a8
	}
	bG = 2147483647
a9:
	if base.F64_ne(f, f) != 0 {
		goto ba
	}
	bH = bG
bb:
	ax = bH
	goto aO
a8:
	bG = -2147483648
	goto a9
ba:
	bH = 0
	goto bb
aP:
	az = 4
	goto aQ
aR:
	N = az
	goto aS
aT:
	O = N
	goto aU
aV:
	Fn2571(m, base.I64_extend_i32_u(O))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+23)>>3))+uint32(_consts[36]))))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[5]))))
	aA = bK * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[6])))
	dc = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	if !(uint32(dc) <= uint32(Q)) {
		*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[6]))) = Q + bL
		dd = *(*int32)(unsafe.Add(a, _consts[8]))
		de = 72
		*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(Q)>>4)))) = uint8(de)
		n = Q
		goto w
	}
	df = Fn2503(m, bL, 72)
	a = m.M
	n = df
	goto w
x:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bc
	}
	bP = 0
bd:
	t = bP
	goto aY
bc:
	bP = -1
	goto bd
aZ:
	bQ = aC
	goto a0
ap:
	if base.I32_trunc_sat_f64_u(w) != 57552 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto be
	}
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aF = base.I32_trunc_sat_f64_s(g)
bf:
	aG = 0
	if 65536 < aF {
		goto bg
	}
	aH = aF
bh:
	if aG < aH {
		goto bi
	}
	T = aG
bj:
	bW = 4
	if bW < T {
		goto bk
	}
	U = bW
bl:
	if 16777217 <= T {
		goto bm
	}
	V = U << 3
	bX = V + 16
	if uint32(bX) < 8193 {
		goto bn
	}
	dm = Fn2503(m, bX, 72)
	a = m.M
	o = dm
A:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = b1 + o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	b2 = o + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	if V == b0 {
		goto bo
	}
	base.MemoryFill(m, b1+b2, int32(0), V)
bo:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto B
	}
	u = base.I32_trunc_sat_f64_u(g)
bp:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = Y + o
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(aK) <= uint32(u) {
		aM = Y
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(aL) <= uint32(u) {
		aM = Y
		goto C
	}
	if uint32(aK) < uint32(aL) {
		goto bq
	}
	b4 = aL
br:
	b5 = (b4 - u) << 3
	if b5 == 0 {
		goto bs
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	base.MemoryFill(m, Y+dr+u<<3, int32(0), b5)
bs:
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ds
C:
	*(*int32)(unsafe.Add(a, uint32(aM+o))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto b
be:
	Fn2501(m, 45, 5936)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bt
	}
	bU = 2147483647
bu:
	if base.F64_ne(g, g) != 0 {
		goto bv
	}
	bV = bU
bw:
	aF = bV
	goto bf
bt:
	bU = -2147483648
	goto bu
bv:
	bV = 0
	goto bw
bg:
	aH = 4
	goto bh
bi:
	T = aH
	goto bj
bk:
	U = T
	goto bl
bm:
	Fn2571(m, base.I64_extend_i32_u(U))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+23)>>3))+uint32(_consts[36]))))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[5]))))
	aI = bY * 12
	W = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7])))
	if !(uint32(dn) <= uint32(W)) {
		*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6]))) = W + bZ
		do = *(*int32)(unsafe.Add(a, _consts[8]))
		dp = 72
		*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(W)>>4)))) = uint8(dp)
		o = W
		goto A
	}
	dq = Fn2503(m, bZ, 72)
	a = m.M
	o = dq
	goto A
B:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bx
	}
	b3 = 0
by:
	u = b3
	goto bp
bx:
	b3 = -1
	goto by
bq:
	b4 = aK
	goto br
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bz
	}
	b6 = 2147483647
bA:
	if base.F64_ne(h, h) != 0 {
		goto bB
	}
	b7 = b6
bC:
	aN = b7
	goto ab
bz:
	b6 = -2147483648
	goto bA
bB:
	b7 = 0
	goto bC
ac:
	aP = 4
	goto ad
ae:
	Z = aP
	goto af
ag:
	aa = Z
	goto ah
ai:
	Fn2571(m, base.I64_extend_i32_u(aa))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+23)>>3))+uint32(_consts[36]))))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[5]))))
	aQ = ca * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[6])))
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	if !(uint32(dv) <= uint32(ac)) {
		*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[6]))) = ac + cb
		dw = *(*int32)(unsafe.Add(a, _consts[8]))
		dx = 72
		*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(ac)>>4)))) = uint8(dx)
		p = ac
		goto m
	}
	dy = Fn2503(m, cb, 72)
	a = m.M
	p = dy
	goto m
n:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bD
	}
	cf = 0
bE:
	v = cf
	goto al
bD:
	cf = -1
	goto bE
am:
	cg = aS
	goto an
V:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = *(*float64)(unsafe.Add(a, uint32(aV)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+base.I32_trunc_sat_f64_u(dU))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(int32(uint32(dI)>>4) & 1)
	goto j
W:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto j
Y:
	dF = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	j = *(*int64)(unsafe.Add(a, uint32(cj+dF)))
	if j == 0 {
		a8 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a8
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a8
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn2482(m, c+32, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
Z:
	cm = ck
	goto aa
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, r, n, d, J, K, L, N, s, t, u, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, v, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, g, w, al, am, an, x, ao, ap, aq, k, ar, y, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, z, aH int64
	var aI, A, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, B int64
	var aS, b, aT, o, aU, aV, aW, C, aX, aY, aZ, a0, a1, a2, D, a3 int32
	var p, h, e, a4, a5, a6, E, i, a7, a8, a9, F, ba, bb, bc, bd int32
	var be, bf, bg, G, q int32
	var bh, l, j, bi, H, bj, f, bk, bl, I float64
	c = 0
	aS = m.G0
	b = aS - 736
	m.G0 = b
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
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT != 0 {
		goto k
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = r
k:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto f
	}
	if n != 7 {
		goto l
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto f
	}
l:
	o = base.I32_wrap_i64(n)
	if uint32(o+-1) < 2 {
		goto g
	}
	if o == 195 {
		goto g
	}
	if o != 67 {
		goto m
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	Fn1365(m, b+560, b+480, b+464, b+448)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
n:
	s = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	Fn1122(m, b+720, b+432)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW != 6 {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+720))
	C = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if C == 72 {
		goto p
	}
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	j = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = j
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	O = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	Fn1123(m, b+720, b+416, b+400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(bi, float64(0)) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = j
	if base.B2i32(C|128 == 195) == 0 {
		goto s
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	Fn1086(m, b+592, b+384, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
t:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn2439(m, b+640, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
r:
	H = base.F64_add(j, float64(1))
	if base.F64_lt(H, l) != 0 {
		j = H
		goto q
	}
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 736
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	bj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	D = base.I32_trunc_sat_f64_u(bj)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(D)
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	a3 = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	h = p + D
	e = a3
	f = float64(0)
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(a4) <= uint32(e) {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(a5) <= uint32(e) {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int64)(unsafe.Add(a, uint32(p+a6+e<<3)))
	if ak == 0 {
		goto c
	}
	if -1 < e {
		i = e
		goto v
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto w
	}
	E = 0
x:
	i = E
v:
	if 2147483646 < uint32(i) {
		goto h
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(a7) <= uint32(i) {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(a8) <= uint32(i) {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(p+a9+i<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
e:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aI
z:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn2439(m, b+656, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
i:
	G = e + 1
	if G < e {
		goto A
	}
	q = G
B:
	I = base.F64_convert_i32_s(q)
	if base.F64_gt(l, I) != 0 {
		e = q
		f = I
		goto u
	}
	goto b
o:
	Fn2501(m, 42, 36544)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 5200)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N
	goto n
a:
	return
s:
	V = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Fn1121(m, b+720, b+352, b+336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	goto t
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = f
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn1123(m, b+720, b+128, b+112)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto i
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	if k == 0 {
		goto j
	}
	if k != 7 {
		goto C
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto j
	}
C:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = f
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	as = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn1121(m, b+720, b+96, b+80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = f
	if base.I32_wrap_i64(k) != 6 {
		goto D
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn2439(m, b+592, b+64, b+48, b+32, b+16, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto i
w:
	E = -1
	goto x
h:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	al = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	Fn1121(m, b+624, b+240, b+224)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto z
y:
	if g&4398046511104 != 0 {
		F = b + 720
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
D:
	Fn2501(m, 42, 36576)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 36648)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	q = 2147483647
	goto B
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, s, n, d, R, S, T, U, t, u, v, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, w, ai, aj, ak, al, am, an, ao int64
	var ap, aq, x, ar, as, at, f, y, au, av, aw, z, ax, ay, az, A int64
	var aA, aB, aC, B, aD, aE, aF, aG, C, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, o, aQ, aR, aS int64
	var aT, b, aU, p, aV, aW, aX, D, aY, aZ, a0, a1, a2, a3, a4, E int32
	var a5, q, h, e, a6, a7, a8, F, i, a9, ba, bb, G, bc, bd, be int32
	var bf, bg, H, r int32
	var bh, k, I, j, bi, J, K, L, bj, N, g, bk, O, P, Q, l float64
	c = 0
	aT = m.G0
	b = aT - 688
	m.G0 = b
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
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU != 0 {
		goto m
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l3))) = s
m:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto i
	}
	if n != 7 {
		goto n
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto i
	}
n:
	p = base.I32_wrap_i64(n)
	if uint32(p+-1) < 2 {
		goto j
	}
	if p == 195 {
		goto j
	}
	if p != 67 {
		goto o
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	Fn1365(m, b+512, b+432, b+416, b+400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
p:
	t = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	Fn1122(m, b+672, b+384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX != 6 {
		goto q
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+672))
	D = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if D == 72 {
		goto r
	}
	I = float64(0)
	if base.F64_gt(k, I) == 0 {
		l = I
		goto d
	}
	j = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = j
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	X = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	Fn1123(m, b+672, b+368, b+352)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bi, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = j
	if base.B2i32(D|128 == 195) == 0 {
		goto t
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	Fn1086(m, b+544, b+336, b+320)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
u:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	Fn2439(m, b+576, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(x+-1) {
		goto v
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+576))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
e:
	l = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 688
	return
k:
	l = float64(0)
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	bj = *(*float64)(unsafe.Add(a, uint32(b)+640))
	E = base.I32_trunc_sat_f64_u(bj)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(E)
	N = float64(0)
	if base.F64_gt(k, N) == 0 {
		l = N
		goto d
	}
	a5 = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	h = q + E
	e = a5
	g = float64(0)
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(a6) <= uint32(e) {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(a7) <= uint32(e) {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int64)(unsafe.Add(a, uint32(q+a8+e<<3)))
	if at == 0 {
		goto f
	}
	if -1 < e {
		i = e
		goto x
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto y
	}
	F = 0
z:
	i = F
x:
	if 2147483646 < uint32(i) {
		goto l
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(a9) <= uint32(i) {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(ba) <= uint32(i) {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+bb+i<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
h:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
B:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
C:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	aO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn2439(m, b+672, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	if 1 < uint64(o+-1) {
		goto D
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+592))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
	goto e
i:
	Fn2501(m, 42, 5200)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	goto p
a:
	return
q:
	Fn2501(m, 42, 5800)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = base.F64_add(j, float64(1))
	if base.F64_lt(L, k) != 0 {
		j = L
		goto s
	}
	goto k
t:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	Fn1121(m, b+672, b+304, b+288)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	goto u
v:
	if x == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	a2 = Fn2487(m, b+192)
	a = m.M
	if a2 != 0 {
		goto e
	}
	goto b
c:
	H = e + 1
	if H < e {
		goto E
	}
	r = H
F:
	Q = base.F64_convert_i32_s(r)
	if base.F64_gt(k, Q) == 0 {
		goto k
	}
	e = r
	g = Q
	goto w
g:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	goto h
f:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = g
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	Fn1123(m, b+672, b+144, b+128)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	aA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	Fn1121(m, b+608, b+112, b+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto C
y:
	F = -1
	goto z
l:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn1121(m, b+592, b+176, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto B
A:
	if f&4398046511104 != 0 {
		G = b + 672
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
D:
	if o == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	bg = Fn2487(m, b)
	a = m.M
	if bg != 0 {
		goto e
	}
	goto c
E:
	r = 2147483647
	goto F
}
func Fn1328(m *base.Module) int32 {
	b := m.M
	var ak, a, f, al, am, d, an, c, g, h, i, j, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, k int32
	var l, n, o, p, q, aH, r, s, t, u, aI, aJ, v, w, x, e int64
	var y, aK, aL, z, A, B, C, aM, aN, D, E, F, G, aO, aP, H int64
	var I, J, K, aQ, aR, L, N, O, P, aS, aT, Q, R, S, T, aU int64
	var aV, U, V, W, X, aW, aX, Y, Z, aa, ab, aY, aZ, ac, ad, ae int64
	var af, a0, a1, ag, ah, a2, a3, ai, aj, a4, a5, a6, a7 int64
	_ = aD
	ak = m.G0
	a = ak - 1072
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[39]))
	if f != 0 {
		k = f
		goto b
	}
	al = *(*int32)(unsafe.Add(b, _consts[0]))
	am = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
	d = Fn2481(m, am, 7)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = al + d
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(g)
	h = d + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[39])) = d
	ao = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(ao)
	*(*int32)(unsafe.Add(b, uint32(c))) = 1048576
	ap = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(ap)
	l = 4678315323558985728
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = l
	n = 4675897497489506304
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(d)
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aH
	Fn1312(m, a+1008, a+608, a+592, a+576, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = 4675906293582528512
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = s
	t = 4678317522582241280
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = u
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aJ
	Fn1312(m, a+1008, a+560, a+544, a+528, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	v = 4645040803167600640
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = w
	x = 4678313124535730176
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = x
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e
	y = 4678314224047357952
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = e
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aL
	Fn1519(m, a+1008, a+512, a+496, a+480, a+464, 3)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = 4675920587233689600
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = A
	B = 4678316423070613504
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = C
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aN
	Fn1312(m, a+1008, a+448, a+432, a+416, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = E
	F = 4678319721605496832
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = G
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aP
	Fn1312(m, a+1008, a+400, a+384, a+368, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = 4675932681861595136
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = I
	J = 4678318622093869056
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = K
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aR
	Fn1312(m, a+1008, a+352, a+336, a+320, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = N
	O = 4678320821117124608
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = P
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aT
	Fn1312(m, a+1008, a+304, a+288, a+272, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = 4675944776489500672
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = R
	S = 4678308726489219072
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aV
	Fn1312(m, a+1008, a+256, a+240, a+224, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	U = 4675948075024384000
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = V
	W = 4678309826000846848
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aX
	Fn1312(m, a+1008, a+208, a+192, a+176, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Y = 4675951373559267328
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Z
	aa = 4678310925512474624
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ab
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aZ
	Fn1312(m, a+1008, a+160, a+144, a+128, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ac = 4675954672094150656
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ad
	ae = 4678312025024102400
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = af
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a1
	Fn1312(m, a+1008, a+112, a+96, a+80, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ag
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ah
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a3
	Fn1148(m, a+1008, a+64, a+48)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	aC = *(*int32)(unsafe.Add(b, _consts[41]))
	if aC != 0 {
		goto e
	}
	aD = Fn1327(m)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ai
	aj = 4678151496326447104
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aj
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a7
	*(*int64)(unsafe.Add(b, uint32(a))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ai
	Fn1312(m, a+1008, a+32, a+16, a, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(b, _consts[39]))
	k = aG
b:
	m.G0 = a + 1072
	return k
a:
	return 0
c:
	j = h
	goto d
}
func Fn1365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, q, ak, al, r, s, am, an, ao, ap, aq, ar, as, at, t int64
	var u, v, w, x, au, av, aw, y, ax, ay, z, A, az, aA, aB, aC int64
	var aD, aE, B, C, D, E, aF, aG, F, aH, aI, G, H, aJ, aK, aL int64
	var aM, aN, aO, I, J, aP, aQ, aR, aS, K, aT, aU, aV, aW, aX, aY int64
	var L, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, b, a8, a9, k, ba, l, N, O, P, Q, bb, d, bc, n, R int32
	var bd, S, be, bf, g, bg, h, T, bh, bi, U, bj, e, bk, o, V int32
	var bl, bm, W, bn, f, bo, p, X, bp, bq, Y, br, Z, bs, bt, bu int32
	var c int32
	var bv, aa, ab, bw, bx, ac, ad, by, bz, ae, af, bA, bB, ag, ah, bC float64
	var ai, aj, bD float64
	i = 0
	a7 = m.G0
	b = a7 - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j == i {
		goto h
	}
	if j != 7 {
		goto d
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto d
	}
h:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	k = Fn2481(m, a9, 7)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	l = a8 + k
	*(*int64)(unsafe.Add(a, uint32(l))) = 281474976710656
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	N = k + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto i
	}
	P = O
j:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(q+-1) {
		goto k
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto e
	}
	c = b + 624
a:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	m.G0 = b + 688
	return
d:
	S = base.I32_wrap_i64(j)
	if S&-129 != 67 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	g = Fn2481(m, bf, 72)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	h = be + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn2575(m, g, T, b+224)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	t = 4678159192907841536
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(g)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	Fn1066(m, b+624, b+208, b+192, b+176, b+160)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(y+-1) {
		goto m
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto f
	}
	c = b + 624
	goto a
b:
	return
i:
	P = N
	goto j
e:
	d = b + 624
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bw) == 57616 {
		c = d
		goto a
	}
	r = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1139(m, b+672, b+48, b+32, 132808088)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if n&-129 == 67 {
		c = d
		goto a
	}
	if n < 6 {
		c = d
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+672))
	R = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != R) == R {
		c = d
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn1148(m, b+640, b+16, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	c = d
	goto a
k:
	Q = b + 624
	if q == 0 {
		c = Q
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	bb = Fn2487(m, b+64)
	a = m.M
	if bb == 0 {
		c = Q
		goto a
	}
	goto e
l:
	switch S + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto p
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto c
	}
	c = l3
	goto a
f:
	e = b + 624
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(by) == 57616 {
		c = e
		goto a
	}
	z = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn1139(m, b+672, b+128, b+112, 132808088)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if o&-129 == 67 {
		c = e
		goto a
	}
	if o < 6 {
		c = e
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+672))
	V = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != V) == V {
		c = e
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn1148(m, b+640, b+96, b+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	c = e
	goto a
m:
	U = b + 624
	if y == 0 {
		c = U
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	bj = Fn2487(m, b+144)
	a = m.M
	if bj == 0 {
		c = U
		goto a
	}
	goto f
o:
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	J = 4678143799745052672
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	Fn1364(m, b+624, b+496, b+480, b+464)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(K+-1) {
		goto q
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto g
	}
	c = b + 624
	goto a
n:
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	D = 4678150396814819328
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	Fn988(m, b+624, b+400, b+384, b+368)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(F+-1) {
		goto r
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		c = b + 624
		goto a
	}
s:
	f = b + 624
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bA) == 57616 {
		c = f
		goto a
	}
	G = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	Fn1139(m, b+672, b+336, b+320, 132808088)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if p&-129 == 67 {
		c = f
		goto a
	}
	if p < 6 {
		c = f
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+672))
	X = 0
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bB) != X) == X {
		c = f
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	Fn1148(m, b+640, b+304, b+288)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	c = f
	goto a
r:
	W = b + 624
	if F == 0 {
		c = W
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	bn = Fn2487(m, b+352)
	a = m.M
	if bn == 0 {
		c = W
		goto a
	}
	goto s
g:
	Z = b + 624
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bC) == 57616 {
		c = Z
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	Fn1362(m, b+672, b+432, b+416)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	c = Z
	goto a
q:
	Y = b + 624
	if K == 0 {
		c = Y
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
	br = Fn2487(m, b+448)
	a = m.M
	if br == 0 {
		c = Y
		goto a
	}
	goto g
c:
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bD) == 57616 {
		c = l3
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	Fn1362(m, b+672, b+256, b+240)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	c = l3
	goto a
p:
	if L == 0 {
		c = l3
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	bt = Fn2487(m, b+272)
	a = m.M
	if bt == 0 {
		c = l3
		goto a
	}
	goto c
	goto c
}
func Fn1456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, bu, b, c, e, bv, n, af, ag, i, bw, bx, by, ah, bz, ai int32
	var C, aj, j, D, ak, al, am, an, E, o, ao, F, ap, aq, ar, as int32
	var u, G, p, at, au, av, H, I, aw, ax, ay, az, aA, J, aB, v int32
	var aC, bA, aD, K, w, bB, aE, L, aF, aG, q, aH, aI, N, O, bC int32
	var aJ, P, bD, Q, d, aK, bE, k, bF, bG, bH, aL, aM, R, aN, l int32
	var S, aO, aP, aQ, aR, T, r, aS, U, aT, aU, aV, aW, x, V, s int32
	var aX, aY, aZ, W, X, a0, a1, a2, a3, a4, Y, a5, y, a6, bI, a7 int32
	var Z, z, bJ, a8, aa, a9, ba, t, bb, bc, ab, A, bd, be, bf, bK int32
	var bg, bL, bh, bi, bM, bj, bk, bN, bO, bP, bl, bQ, bR, ac, bS, bT int32
	var bU, ad, bV, bW, bm, bX, bY, bZ int32
	var bn, f, bo, b0, b1, b2, bp, b3, b4, b5, b6, b7, b8, g, bq, ae int64
	var b9, ca, cb, br int64
	var cc, B, cd, bs, ce, cf, h float64
	bt = 0
	bn = 0
	bu = m.G0
	b = bu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = c + base.I32_trunc_sat_f64_u(cc)
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv != 0 {
		goto o
	}
	Q = 1
p:
	*(*int32)(unsafe.Add(a, uint32(c+l2))) = Q
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ce))+6)) = uint16(Q)
a:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 112
	return
q:
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(cf)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d))))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	bE = Fn1509(m, b)
	a = m.M
	if aK == 0 {
		goto r
	}
	k = 0
s:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bF) <= uint32(k) {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bG) <= uint32(k) {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+bH+k<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
d:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aM = base.I32_wrap_i64(ae)
	if aM == 5 {
		ab = 0
		goto i
	}
	R = base.I32_trunc_sat_f64_u(h)
	aN = 2147483647
	if uint32(R) < uint32(aN) {
		goto u
	}
	l = aN
v:
	S = *(*int32)(unsafe.Add(a, uint32(c+R)))
	if aM != 67 {
		goto w
	}
	aO = 1
	aP = S << (uint(aO) % 32)
	if aO <= aP {
		goto x
	}
	t = 374761393
e:
	bb = (int32(uint32(t)>>15) ^ t) * -2048144777
	bc = (int32(uint32(bb)>>13) ^ bb) * -1028477379
	ab = int32(uint32(bc)>>16) ^ bc
i:
	A = c + bE + k*20
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	bf = base.I32_trunc_sat_f64_s(h)
y:
	*(*uint8)(unsafe.Add(a, uint32(A)+18)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bf
	bK = 14
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(bK)
	bg = k + 1
	if bg != aK {
		k = bg
		goto s
	}
r:
	if d == 0 {
		goto a
	}
	bL = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	if bh == bL {
		goto a
	}
	bi = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bh) {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = int32(uint32(d) >> 5)
	bk = bM + bj&134217472 + bj&224
	ca = *(*int64)(unsafe.Add(a, uint32(bk)))
	cb = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ca&(int64(1)<<(uint(base.I64_extend_i32_u(bi))%64))&(cb^-1) == 0 {
		goto A
	}
z:
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
A:
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bi))))
	if bl == 7 {
		goto a
	}
	if bl == 246 {
		goto a
	}
	bQ = 7
	bR = *(*int32)(unsafe.Add(a, _consts[42]))
	ac = int32(uint32(d) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+ac))))
	switch bS + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
b:
	goto a
o:
	n = bt
	af = 1
	B = float64(0)
D:
	if -1 < n {
		i = n
		goto E
	}
	if base.F64_gt(B, float64(0)) != 0 {
		goto F
	}
	ag = 0
G:
	i = ag
E:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(B, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bw) <= uint32(i) {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bx) <= uint32(i) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+by+i<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 5 {
		N = 0
		goto l
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+96))
	C = base.I32_trunc_sat_f64_u(cd)
	aj = 2147483647
	if uint32(C) < uint32(aj) {
		goto J
	}
	j = aj
K:
	D = *(*int32)(unsafe.Add(a, uint32(c+C)))
	if ai != 67 {
		goto L
	}
	ak = 1
	al = D << (uint(ak) % 32)
	if ak <= al {
		goto M
	}
	q = 374761393
h:
	aH = (int32(uint32(q)>>15) ^ q) * -2048144777
	aI = (int32(uint32(aH)>>13) ^ aH) * -1028477379
	N = int32(uint32(aI)>>16) ^ aI
l:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	O = Fn1151(m, af, b+16, N, 14)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto m
	}
	if O == 0 {
		goto q
	}
	aJ = n + 1
	if aJ < n {
		goto N
	}
	P = aJ
O:
	bs = base.F64_convert_i32_s(P)
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(bs, base.F64_convert_i32_u(bD)) != 0 {
		n = P
		af = O
		B = bs
		goto D
	}
	Q = O
	goto p
F:
	ag = -1
	goto G
f:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	goto g
k:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = B
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn1121(m, b+96, b+48, b+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto m
	}
	goto I
H:
	if f&4398046511104 != 0 {
		ah = b + 80
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
m:
	return
J:
	j = C
	goto K
L:
	J = j + D
	if D < 4 {
		K = 374761393
		w = j
		goto P
	}
	aB = 374761393
	v = j
Q:
	aC = v + 4
	bA = *(*int32)(unsafe.Add(a, uint32(c+4+v)))
	aD = base.I32_rotl(bA*-1028477379+aB, int32(17)) * 668265263
	if v+8 <= J {
		aB = aD
		v = aC
		goto Q
	}
	K = aD
	w = aC
P:
	if J == w {
		L = K
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+w)+4))
	aE = -1
	L = base.I32_rotl(bB&int32(int64(aE<<(uint((J-w)<<3)%32))^int64(aE))*-1028477379+K, int32(17)) * 668265263
R:
	aF = (int32(uint32(L)>>15) ^ L) * -2048144777
	aG = (int32(uint32(aF)>>13) ^ aF) * -1028477379
	N = int32(uint32(aG)>>16) ^ aG
	goto l
M:
	am = j + al
	an = 0
	E = an
	o = j + 2
	ao = an
	F = 374761393
S:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+o+2))))
	aq = int32(int64(ap&255<<(uint(E)%32)) | int64(ao))
	ar = E + 8
	if ar != 32 {
		u = ar
		G = aq
		p = F
		goto T
	}
	as = 0
	u = as
	G = as
	p = base.I32_rotl(aq*-1028477379+F, int32(17)) * 668265263
T:
	at = int32(uint32(ap) >> 8)
	if at == 0 {
		H = u
		I = G
		goto U
	}
	au = int32(int64(at<<(uint(u)%32)) | int64(G))
	av = u + 8
	if av == 32 {
		goto V
	}
	H = av
	I = au
U:
	if am <= o {
		goto W
	}
	ay = H
	az = I
	aA = p
X:
	E = ay
	o = o + 2
	ao = az
	F = aA
	goto S
W:
	if H == 0 {
		q = p
		goto h
	}
	q = base.I32_rotl(I*-1028477379+p, int32(17)) * 668265263
	goto h
V:
	aw = base.I32_rotl(au*-1028477379+p, int32(17)) * 668265263
	ax = 0
	if o < am {
		ay = ax
		az = ax
		aA = aw
		goto X
	}
	q = aw
	goto h
N:
	P = 2147483647
	goto O
c:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	goto d
t:
	if g&4398046511104 != 0 {
		aL = b + 80
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
u:
	l = R
	goto v
w:
	Y = S + l
	if S < 4 {
		Z = 374761393
		z = l
		goto Y
	}
	a5 = 374761393
	y = l
Z:
	a6 = y + 4
	bI = *(*int32)(unsafe.Add(a, uint32(c+4+y)))
	a7 = base.I32_rotl(bI*-1028477379+a5, int32(17)) * 668265263
	if y+8 <= Y {
		a5 = a7
		y = a6
		goto Z
	}
	Z = a7
	z = a6
Y:
	if Y == z {
		aa = Z
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+z)+4))
	a8 = -1
	aa = base.I32_rotl(bJ&int32(int64(a8<<(uint((Y-z)<<3)%32))^int64(a8))*-1028477379+Z, int32(17)) * 668265263
aa:
	a9 = (int32(uint32(aa)>>15) ^ aa) * -2048144777
	ba = (int32(uint32(a9)>>13) ^ a9) * -1028477379
	ab = int32(uint32(ba)>>16) ^ ba
	goto i
x:
	aQ = aP + l
	aR = 0
	T = aR
	r = l + 2
	aS = aR
	U = 374761393
ab:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+r+2))))
	aU = int32(int64(aT&255<<(uint(T)%32)) | int64(aS))
	aV = T + 8
	if aV != 32 {
		x = aV
		V = aU
		s = U
		goto ac
	}
	aW = 0
	x = aW
	V = aW
	s = base.I32_rotl(aU*-1028477379+U, int32(17)) * 668265263
ac:
	aX = int32(uint32(aT) >> 8)
	if aX == 0 {
		W = x
		X = V
		goto ad
	}
	aY = int32(int64(aX<<(uint(x)%32)) | int64(V))
	aZ = x + 8
	if aZ == 32 {
		goto ae
	}
	W = aZ
	X = aY
ad:
	if aQ <= r {
		goto af
	}
	a2 = W
	a3 = X
	a4 = s
ag:
	T = a2
	r = r + 2
	aS = a3
	U = a4
	goto ab
af:
	if W == 0 {
		t = s
		goto e
	}
	t = base.I32_rotl(X*-1028477379+s, int32(17)) * 668265263
	goto e
ae:
	a0 = base.I32_rotl(aY*-1028477379+s, int32(17)) * 668265263
	a1 = 0
	if r < aQ {
		a2 = a1
		a3 = a1
		a4 = a0
		goto ag
	}
	t = a0
	goto e
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ah
	}
	bd = 2147483647
ai:
	if base.F64_ne(h, h) != 0 {
		goto aj
	}
	be = bd
ak:
	bf = be
	goto y
ah:
	bd = -2147483648
	goto ai
aj:
	be = 0
	goto ak
n:
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
C:
	if d&8191 != 0 {
		goto b
	}
	goto n
B:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[43]))
	ad = bU + ac*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if bV&8 == bT {
		bm = ac
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bm = bW
al:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bY = base.I32_rem_u_s(d-bm<<13, bX)
	if bY == 0 {
		goto n
	}
	goto b
	goto b
}
func Fn1686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, w, x, j, y, z, A, B, C, D, E, F, G, H, c, I int64
	var J, K, L, N, O, P, Q, k, R, S, T, U, V, W, X, Y int64
	var Z, aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, e, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, b, aU, aV, aW, aX, aY, aZ, l, n, a0, a1, a2, a3, a4, a5 int32
	var a6, o, p, a7, a8, a9, ba, bb, bc, bd, be, q, r, bf, bg, bh int32
	var g, bi, bj, bk, h, bl, bm, bn, i, bo, bp, bq, br int32
	var s, t, bs, u, v, bt, bu float64
	_, _, _ = bj, bm, bp
	f = 0
	aT = m.G0
	b = aT - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aU + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 19:
		goto k
	case 20:
		goto l
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	Fn2612(m, b+688, b+128, 37640, 1482632)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = au
	bc = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if bc == 6 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn1681(m, b+640, b+112, b+96, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
b:
	m.G0 = b + 768
	return
f:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	Fn1435(m, b+704, b+160, b+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto f
g:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto b
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	Fn1396(m, b+704, b+368, b+352)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto g
n:
	bn = m.G0
	i = bn - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(i))) = 16784570
	bo = *(*int32)(unsafe.Add(a, _consts[44]))
	bp = Fn2475(m, bo, 16784588, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = m.G0
	h = bk - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(h))) = 16784570
	bl = *(*int32)(unsafe.Add(a, _consts[44]))
	bm = Fn2475(m, bl, 16784588, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bh = m.G0
	g = bh - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(g))) = 16784570
	bi = *(*int32)(unsafe.Add(a, _consts[44]))
	bj = Fn2475(m, bi, 16784588, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	Fn1441(m, l0, b+608, b+592)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
k:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	Fn1443(m, l0, b+576, b+560)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
j:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	Fn1507(m, b+624, b+544)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(k+-1) {
		goto q
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+624))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto h
	}
	goto d
i:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	Fn1507(m, b+656, b+336)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(j+-1) {
		goto r
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto c
	}
s:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	Fn2612(m, b+672, b+304, 37640, 1482488)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if aX == 6 {
		goto t
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	Fn1681(m, b+640, b+288, b+272, b+256)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
u:
	N = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	goto f
r:
	if j == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	aV = Fn2487(m, b+320)
	a = m.M
	if aV == 0 {
		goto c
	}
	goto s
a:
	return
t:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+672))
	l = base.I32_trunc_sat_f64_u(bs)
	n = *(*int32)(unsafe.Add(a, uint32(aZ+l)))
	if 1843 <= uint32(n) {
		goto p
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[45])))
	m.T0[a0].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(l)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto u
h:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	Fn2612(m, b+672, b+512, 37640, 1482560)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a4 == 6 {
		goto v
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	Fn1681(m, b+640, b+496, b+480, b+464)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
w:
	af = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	goto g
q:
	if k == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	a2 = Fn2487(m, b+528)
	a = m.M
	if a2 == 0 {
		goto d
	}
	goto h
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+672))
	o = base.I32_trunc_sat_f64_u(bt)
	p = *(*int32)(unsafe.Add(a, uint32(a6+o)))
	if 1843 <= uint32(p) {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	a7 = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[45])))
	m.T0[a7].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(o)|4294967296, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto w
m:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+688))
	q = base.I32_trunc_sat_f64_u(bu)
	r = *(*int32)(unsafe.Add(a, uint32(be+q)))
	if 1843 <= uint32(r) {
		goto n
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	bf = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[45])))
	m.T0[bf].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(q)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2562(m *base.Module) {
	a := m.M
	var aX, b, V, B, C, aY, e, D, W, q, n, r, E, F, o, G int32
	var H, X, Y, i, c, s, aZ, a0, f, g, I, Z, aa, J, p, t int32
	var a1, a2, ab, K, h, L, ac, ad, ae, a3, a4, a5, N, d, af, ag int32
	var O, ah, u, ai, aj, ak, al, am, an, a6, a7, ao, ap, aq, ar, as int32
	var at, a8, a9, au, ba, av, P, aw, bb, ax, ay, Q, R, S, az, aA int32
	var v, aB, aC, aD, aE, w, aF, aG, bc, bd, be, bf, aH, aI, aJ, aK int32
	var bg, x, aL int32
	var bh, bi, y, bj, aM, bk, z, bl, aN, j, bm, bn, k, bo, aO, aP int64
	var bp, aQ, bq, l, br, aR, aS, bs, aT, bt int64
	var A, aU, bu, T, aV, U, aW float64
	_, _, _ = a3, bb, bc
	aX = m.G0
	b = aX - 64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	if V < 1 {
		goto k
	}
	B = V
	C = 0
l:
	aY = *(*int32)(unsafe.Add(a, _consts[47]))
	e = *(*int32)(unsafe.Add(a, uint32(aY+C<<2)))
	if e < 1 {
		x = B
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	W = int32(uint32(e) >> 5)
	bh = *(*int64)(unsafe.Add(a, uint32(D+W&67108608+W&224)))
	if int64(uint64(bh)>>(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&1 == 0 {
		x = B
		goto f
	}
	q = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	r = n + e
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	o = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == q {
		f = q
		g = q
		goto b
	}
	H = n + G
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(X) < uint32(Y) {
		goto m
	}
	i = Y
n:
	c = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if c == G+16 {
		f = i
		g = c
		goto b
	}
	if c < 1 {
		f = i
		g = c
		goto b
	}
	s = D + int32(uint32(c)>>5)&67108832
	bi = *(*int64)(unsafe.Add(a, uint32(s)))
	y = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if bi&y == 0 {
		f = i
		g = c
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a0 == aZ {
		goto o
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if bj&y == 0 {
		f = i
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 1
o:
	aM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if aM&y != 0 {
		f = i
		g = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aM | y
	f = i
	g = c
b:
	if o == 0 {
		K = q
		h = f
		goto p
	}
	I = n + o
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(Z) < uint32(aa) {
		goto q
	}
	J = aa
r:
	p = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if p == o+16 {
		goto d
	}
	if p < 1 {
		goto d
	}
	t = D + int32(uint32(p)>>5)&67108832
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	z = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(p)>>4))) % 64)
	if bk&z == 0 {
		goto d
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a2 == a1 {
		goto s
	}
	bl = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bl&z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 1
s:
	aN = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if aN&z != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aN | z
d:
	if uint32(f) < uint32(J) {
		goto t
	}
	ab = J
u:
	K = p
	h = ab
p:
	L = 0
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	ad = base.B2i32(F != L) & base.B2i32(E != L) & base.B2i32(ac == L)
	if ad != 1 {
		N = ac
		d = n
		goto v
	}
	ae = E << 2
	if ae == 0 {
		goto w
	}
	base.MemoryFill(m, n+F, int32(0), ae)
w:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, _consts[48]))
	N = a5
	d = a4
v:
	if N != 0 {
		goto x
	}
	O = 0
y:
	if uint32(h) <= uint32(O) {
		av = N
		goto z
	}
	ah = d + e
	u = O
A:
	ai = u << 3
	aj = d + g + ai
	j = *(*int64)(unsafe.Add(a, uint32(aj)))
	if j == -1 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
g:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != 4 {
		aU = A
		goto C
	}
	if base.F64_lt(A, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aU = base.F64_add(A, float64(-2.251799813685248e+15))
C:
	am = 1
	an = base.I32_trunc_sat_f64_s(aU)
	if an < am {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an) < uint32(a6) {
		ao = am
		goto D
	}
h:
	a7 = Fn2540(m, A, al)
	a = m.M
	ao = a7
D:
	if ao == 0 {
		goto E
	}
	if ad == 0 {
		goto e
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+48))
	ap = base.I32_trunc_sat_f64_u(bu)
	aq = (int32(uint32(ap)>>3) ^ int32(uint32(ap)>>19)) * 2146121005
	ar = int32(uint32(aq)>>15) ^ aq
F:
	as = ar & (E + -1)
	at = d + F + as<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 != 0 {
		ar = as + 1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = u + 1
e:
	au = u + 1
	if au != h {
		u = au
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, _consts[48]))
	av = ba
z:
	if av == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(h) <= uint32(P) {
		goto i
	}
	aw = P << 3
	bb = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = d + (g + aw)
	R = d + (K + aw)
	S = P
G:
	k = *(*int64)(unsafe.Add(a, uint32(Q)))
	if k == -1 {
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
c:
	if o == 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
a:
	aH = 8
	aI = S + 1
	if h != aI {
		Q = Q + aH
		R = R + aH
		S = aI
		goto G
	}
i:
	aJ = d
	aK = h
J:
	*(*int32)(unsafe.Add(a, uint32(aJ+e)+20)) = aK
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
	x = bg
f:
	aL = C + 1
	if aL < x {
		B = x
		C = aL
		goto l
	}
k:
	m.G0 = b + 64
	return
m:
	i = X
	goto n
q:
	J = Z
	goto r
t:
	ab = f
	goto u
x:
	af = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(af) < uint32(h) {
		goto K
	}
	ag = h
L:
	O = ag
	goto y
K:
	ag = af
	goto L
B:
	if j&4398046511104 != 0 {
		ak = b + 48
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
E:
	*(*int64)(unsafe.Add(a, uint32(aj))) = -1
	if o == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d+K+ai))) = -2251799813685248
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = a9 + 1
	goto e
j:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(e)>>9)))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = bf
	aK = S
	goto J
H:
	if k&4398046511104 == 0 {
		goto N
	}
	az = b + 32
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aP = bo
O:
	aA = base.I32_wrap_i64(aP)
	if uint32(aA) < 3 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if aA != 4 {
		aV = T
		goto P
	}
	if base.F64_lt(T, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	aV = base.F64_add(T, float64(-2.251799813685248e+15))
P:
	v = base.I32_trunc_sat_f64_s(aV)
	if uint32(v) < uint32(ay) {
		goto c
	}
	if v < 1 {
		goto c
	}
	aB = int32(uint32(v) >> 5)
	aC = ax + aB&67108608 + aB&224
	bp = *(*int64)(unsafe.Add(a, uint32(aC)))
	aQ = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if bp&aQ == 0 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if bq&aQ != 0 {
		goto j
	}
	goto c
N:
	aO = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	aP = aO
	goto O
I:
	if l&4398046511104 == 0 {
		goto Q
	}
	aD = b + 16
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aS = br
R:
	aE = base.I32_wrap_i64(aS)
	if uint32(aE) < 3 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if aE != 4 {
		aW = U
		goto S
	}
	if base.F64_lt(U, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	aW = base.F64_add(U, float64(-2.251799813685248e+15))
S:
	w = base.I32_trunc_sat_f64_s(aW)
	if uint32(w) < uint32(ay) {
		goto a
	}
	if w < 1 {
		goto a
	}
	aF = int32(uint32(w) >> 5)
	aG = ax + aF&67108608 + aF&224
	bs = *(*int64)(unsafe.Add(a, uint32(aG)))
	aT = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(w)>>4))) % 64)
	if bs&aT == 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if bt&aT == 0 {
		goto a
	}
	goto j
Q:
	aR = int64(uint64(l)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	aS = aR
	goto R
}
