package p41

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p40"
	"math"
	"unsafe"
)

func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, b, av, aw, v, c, ax, w, ay, x, y, az, aA, p, aB, aC int32
	var aD, z, aE, A, B, aF, aG, aH, aI, aJ, aK, C, aL, D, E, aM int32
	var aN, aO, aP, F, aQ, G, H, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, q, a4, I, J, K, r, h, a5, a6, a7, g, i int32
	var L, a8, N, a9, s, O, P, ba, bb, Q, bc, bd, be, bf, bg, bh int32
	var j, R, bi, bj, bk, bl, bm, bn, S, T, bo, bp, bq, br, bs, bt int64
	var U, bu, bv, V, bw, W, X, bx, by, bz, bA, Y, Z, bB, bC, bD int64
	var bE, aa, ab, bF, bG, bH, bI, bJ, bK, t, bL, bM, bN, ac, ad, bO int64
	var bP, ae, bQ, bR, bS, bT, bU, k, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, af, ag, ah, ai, aj, ak, al, l, am, f, an, ao, ap, b5 int64
	var d, b6, b7, b8, b9 int64
	var ca, n, o, cb, aq, ar, cc, cd, ce, cf, as, u, at, e float64
	au = m.G0
	b = au - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+752)) < 131073 {
		goto f
	}
	Fn936(m, b+752)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	c = v + l1
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2728)) = ca
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto c
	}
	ax = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if w == ax {
		goto c
	}
	if uint32(l1) < uint32(w) {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	x = int32(uint32(l1) >> 5)
	y = ay + x&134217472 + x&224
	bi = *(*int64)(unsafe.Add(a, uint32(y)))
	bj = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if bi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bj^-1) == 0 {
		goto c
	}
o:
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(l1)>>9)))) = uint8(aA)
c:
	n = base.F64_convert_i32_u(l1)
	o = float64(0)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	cb = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto p
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto h
	}
d:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(aH)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2888)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = n
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2816)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(c)+2808)) = S
	if base.F64_ge(o, float64(25)) != 0 {
		goto q
	}
	T = 37
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	aJ = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(c)+2840)) = 0
	aK = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C == aK {
		goto i
	}
	if uint32(l1) < uint32(C) {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	D = int32(uint32(l1) >> 5)
	E = aL + D&134217472 + D&224
	bo = *(*int64)(unsafe.Add(a, uint32(E)))
	bp = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bp^-1) == 0 {
		goto i
	}
r:
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(l1)>>9)))) = uint8(aN)
i:
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+2856)) = 0
	aP = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if F == aP {
		goto j
	}
	if uint32(l1) < uint32(F) {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	G = int32(uint32(l1) >> 5)
	H = aQ + G&134217472 + G&224
	bq = *(*int64)(unsafe.Add(a, uint32(H)))
	br = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(br^-1) == 0 {
		goto j
	}
s:
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(l1)>>9)))) = uint8(aS)
j:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	Fn2647(m, b+736, b+288, 87984, 1401200)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if U == 0 {
		goto b
	}
	if U != 7 {
		goto t
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(cc) == 0 {
		goto b
	}
t:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	Fn2647(m, b+720, b+272, 87984, 1401272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	if base.I32_wrap_i64(V) == 0 {
		goto u
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Fn1564(m, b+2800, b+256, 89000, b+240, 1401344, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	bB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	Fn1564(m, b+2800, b+224, 89016, b+208, 1401416, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	bF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn1564(m, b+2800, b+192, 89032, b+176, 1401488, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	Fn2647(m, b+2800, b+160, 89048, 1401560)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	if t == 0 {
		goto b
	}
	if t != 7 {
		goto v
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(cd) == 0 {
		goto b
	}
v:
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	Fn2647(m, b+704, b+144, 89048, 1401632)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if a0 == 0 {
		goto w
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	bO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn1564(m, b+2800, b+128, 30944, b+112, 1401704, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = n
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	ce = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ce
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bQ
	cf = *(*float64)(unsafe.Add(a, uint32(c)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cf
	if ae == 0 {
		goto x
	}
	as = base.F64_add(o, float64(1))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	Fn1564(m, b+2800, b+96, 67856, b+80, 1401776, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	Fn1722(m, l0, b+64, b+48, b+32, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	u = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto y
	}
	at = float64(0)
	if base.F64_gt(u, at)|base.F64_lt(u, at) == 1 {
		o = as
		goto g
	}
k:
	m.G0 = b + 2816
	return
a:
	return
x:
	Fn2536(m, 42, 67584)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2536(m, 42, 67584)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2536(m, 42, 67584)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = 72
	J = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[6]))))
	r = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	if uint32(a5) <= uint32(h) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))) = h + K
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(h)>>4)))) = uint8(I)
	g = h
A:
	i = v + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	af = 4644002864190980096
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	L = b + 448
	e = *(*float64)(unsafe.Add(a, uint32(L)))
	ah = *(*int64)(unsafe.Add(a, uint32(L)+8))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto e
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto B
	}
	aj = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aj) {
		goto C
	}
	ak = aj
D:
	l = ak
l:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = bb + g
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	if l == 0 {
		goto E
	}
	am = l
F:
	*(*int64)(unsafe.Add(a, uint32(Q+ba)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	an = 4644002864190980096
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(g)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b5
	Fn830(m, b+736, b+432, b+416, b+400, b+384)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	Fn1017(m, b+608, b+368, b+352, b+336, b+320)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	Fn2534(m, b+304)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+2904)) = 0
	aD = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if z == aD {
		goto m
	}
	if uint32(l1) < uint32(z) {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	A = int32(uint32(l1) >> 5)
	B = aE + A&134217472 + A&224
	bm = *(*int64)(unsafe.Add(a, uint32(B)))
	bn = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if bm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bn^-1) == 0 {
		goto m
	}
G:
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(l1)>>9)))) = uint8(aG)
m:
	goto d
p:
	if p&255 == 0 {
		goto d
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	aB = Fn2522(m, b+464)
	a = m.M
	if aB == 0 {
		goto d
	}
	goto h
y:
	if q&255 == 0 {
		goto k
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	a4 = Fn2522(m, b)
	a = m.M
	if a4 != 0 {
		o = as
		goto g
	}
	goto k
z:
	a7 = Fn2538(m, K, I)
	a = m.M
	g = a7
	goto A
e:
	l = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
B:
	if base.F64_ge(e, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
H:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	P = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
I:
	l = base.I64_extend_i32_u(P) | -2212217395085312
	goto l
C:
	ak = 9221120237041090560
	goto D
n:
	a8 = 0
	N = Fn2516(m, a8, 4)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	s = N + a9
	al = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(e, float64(0))
	if uint64(al) < 4294967296 {
		goto J
	}
	O = 2
K:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = O
	P = N
	goto I
J:
	O = 1
	goto K
E:
	am = -2243003720663040
	goto F
}
func Fn145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, q, r, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, s, an, ao, ap, aq, ar, as, at, au, av, t, u, v, aw int32
	var i, j, k int32
	var c, w, x, ax, ay, y, z, az, aA, A, B, aB, aC, aD, aE, C int64
	var aF, aG, aH, aI, aJ, D, aK, aL, aM, aN, aO, aP, aQ, aR, aS, f int64
	var aT, aU, aV, aW, aX, aY, aZ, E, F, a0, a1, a2, a3, a4, a5, G int64
	var a6, a7, a8, a9, ba, bb, bc, bd, H, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, I, d, br, bs, bt, bu, bv, bw, bx, by int64
	var l, J, K, n, L, N, O, P, Q, R, bz, S, T, bA, bB, bC float64
	var bD, bE, o, U, V, g, W, p, X, h, e, bF float64
	Y = m.G0
	b = Y - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+640)) < 131073 {
		goto g
	}
	Fn936(m, b+640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(w+-1) {
		goto o
	}
	l = float64(0)
	J = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_gt(J, l)|base.F64_lt(J, l) == 1 {
		goto h
	}
	e = l
	d = 2
b:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw == 0 {
		goto p
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto i
	}
	if j&2147483519 == 67 {
		goto i
	}
	bF = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bF) != 0) != 0 {
		k = i
		goto q
	}
i:
	k = b
q:
	bv = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
r:
	m.G0 = b + 2688
	return
a:
	return
h:
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(y+-1) {
		goto s
	}
	n = float64(0)
	L = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_gt(L, n)|base.F64_lt(L, n) == 1 {
		goto j
	}
	e = n
	d = 2
	goto b
o:
	x = 2
	K = float64(0)
	if w == 0 {
		e = K
		d = x
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	ab = Fn2522(m, b+448)
	a = m.M
	if ab == 0 {
		e = K
		d = x
		goto b
	}
	goto h
j:
	O = *(*float64)(unsafe.Add(a, uint32(l5)))
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	P = *(*float64)(unsafe.Add(a, uint32(l6)))
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if B != 1 {
		goto t
	}
	if A != 1 {
		goto c
	}
	if base.F64_ne(O, P) != 0 {
		goto c
	}
k:
	e = float64(1)
	d = 2
	goto b
s:
	z = 2
	N = float64(0)
	if y == 0 {
		e = N
		d = z
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	ac = Fn2522(m, b+432)
	a = m.M
	if ac == 0 {
		e = N
		d = z
		goto b
	}
	goto j
c:
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(C+-1) {
		goto u
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l5)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto l
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(D+-1) {
		goto v
	}
	S = *(*float64)(unsafe.Add(a, uint32(l6)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto m
	}
e:
	E = 4681517651174883328
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	Fn1123(m, b+512, b+224, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto w
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn2647(m, b+512, b+80, 98680, 1226744)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bD
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn1715(m, b+608, b+64, b+48, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+608))
	e = bE
	d = bb
	goto b
t:
	q = base.I32_wrap_i64(A)
	r = base.I32_wrap_i64(B)
	if r&-129 != 67 {
		goto x
	}
	if q&-129 == 67 {
		goto y
	}
x:
	if r != q {
		goto c
	}
	if base.I32_trunc_sat_f64_u(O) == base.I32_trunc_sat_f64_u(P) {
		goto k
	}
	goto c
y:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	ad = Fn2629(m, b+416, b+400)
	a = m.M
	if ad != 0 {
		goto k
	}
	goto c
l:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn2647(m, b+512, b+368, 72696, 1226528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aJ != 1 {
		goto d
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bz, float64(3)) != 0 {
		goto d
	}
	e = float64(0)
	d = 2
	goto b
u:
	if C == 0 {
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	ae = Fn2522(m, b+384)
	a = m.M
	if ae == 0 {
		goto d
	}
	goto l
m:
	aM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	Fn2647(m, b+512, b+336, 72696, 1226600)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aO != 1 {
		goto e
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bA, float64(3)) != 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	Fn2647(m, b+592, b+320, 91776, 1226672)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = Fn2516(m, aj, 6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	s = al + am
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 267
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	Fn145(m, b+512, b+304, l2, b+288, b+272, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+512))
	e = bB
	d = aZ
	goto b
v:
	if D == 0 {
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	ag = Fn2522(m, b+352)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto m
w:
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn2647(m, b+592, b+192, 98696, 1226816)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(H+-1) {
		goto z
	}
	o = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(U, o)|base.F64_lt(U, o) == 1 {
		goto n
	}
	h = o
f:
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	e = h
	d = I
	goto b
n:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn2647(m, b+544, b+160, 98696, 1226888)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	Fn1715(m, b+528, b+144, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bo == 1 {
		t = b + 528
		goto A
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	Fn1034(m, b+512, b+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = b + 512
A:
	g = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
C:
	h = base.F64_convert_i32_u(int32(uint32(v)>>4) & 1)
	goto f
z:
	V = float64(0)
	if H == 0 {
		h = V
		goto f
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	as = Fn2522(m, b+176)
	a = m.M
	if as == 0 {
		h = V
		goto f
	}
	goto n
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		u = 0
		goto D
	}
	W = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), W)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto E
	}
	X = p
F:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
D:
	v = u
	goto C
E:
	X = base.F64_add(p, W)
	goto F
p:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto r
}
func Fn146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, ah, b, u, f, g, v, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, w, d, e, n, x, as, at, au, y, z, av, aw, A, o, p int32
	var h, B, ax, ay, C, az, D, aA, E, F, aB, aC, aD, aE, aF, G int32
	var aG, aH, aI, aJ, aK, H, I, q, J, K, aL, r, aM, aN, aO int32
	var c, L, aP, aQ, N, aR, aS, O, P, Q, aT, aU, R, S, aV, aW int64
	var T, U, aX, aY, aZ, a0, a1, a2, V, W, a3, a4, a5, a6, X, Y int64
	var a7, a8, a9, ba, Z, aa, bb, bc, bd, s, t, i, be, bf, bg, bh int64
	var ab, ac, bi, bj, ad, ae, bk int64
	var bl, bm, bn, bo, j, af, k, ag float64
	_, _, _ = au, aw, ax
	l = 0
	ah = m.G0
	b = ah - 2656
	m.G0 = b
	u = -1
	f = l
	g = l
	v = l
i:
	if u == 1 {
		goto j
	}
	if 33030144 <= uint32(b+576) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+576)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	Fn936(m, b+576)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == c {
		goto b
	}
	if L != 7 {
		goto k
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	Fn2647(m, b+560, b+280, 94840, 1225376)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if N == 0 {
		goto b
	}
	if N != 7 {
		goto l
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn2647(m, b+480, b+264, 94840, 1225448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn2647(m, b+544, b+248, 94864, 1225520)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if Q == 0 {
		goto b
	}
	if Q != 7 {
		goto m
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn2647(m, b+464, b+232, 94840, 1225592)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn2647(m, b+528, b+216, 94864, 1225664)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	Fn2647(m, b+416, b+184, 82080, 1225736)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn142(m, l0, b+168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = 0
	d = b + 360
	e = b + 2640
o:
	n = w
	x = v
e:
	switch n {
	case 0:
		goto p
	default:
	}
	if x != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn2647(m, b+368, b+152, 98616, 1225880)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn2647(m, b+496, b+136, 84856, 1225952)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn2647(m, b+352, b+120, 88176, 1226024)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	if bd&4294967167 == 67 {
		goto r
	}
	j = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = j
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	G = aE
	i = s
	k = j
t:
	*(*int32)(unsafe.Add(a, _consts[11])) = G + -1
	*(*float64)(unsafe.Add(a, uint32(b)+2632)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	if 1 < uint64(i+-1) {
		goto u
	}
	ag = float64(0)
	if base.F64_gt(k, ag)|base.F64_lt(k, ag) == 1 {
		goto f
	}
c:
	m.G0 = b + 2656
	return
a:
	aK = int32(m.ExcTag)
	bk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
j:
	w = 1
	d = f
	e = g
	goto o
b:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	U = 4679407138605367296
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn1543(m, b+448, b+200, -199021106)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	goto n
p:
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn2647(m, b+400, b+40, 98592, 1225808)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Fn1303(m, b+384, b+24, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto c
	}
	au = 0
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = z
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	if y < av {
		D = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	aw = 0
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	if A <= o {
		B = o
		goto x
	}
	p = o
y:
	if p != 0 {
		goto z
	}
	h = 8
A:
	if h < A {
		p = h
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = h
	B = h
x:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	C = Fn932(m, ay, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = C
	if C != 0 {
		goto B
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	E = aA + D*164 + -164
	F = b + 300
	if F == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	n = 1
	x = 0
	goto e
B:
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	D = az
	goto g
z:
	h = p << 1
	goto A
C:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	af = *(*float64)(unsafe.Add(a, uint32(b)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	G = aF
	i = t
	k = af
	goto t
r:
	j = float64(1)
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	Fn2647(m, b+320, b+88, 98616, 1226096)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	Fn2647(m, b+304, b+72, 82080, 1226168)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn142(m, l0, b+56)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = 0
	goto e
u:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = e
	be = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	aG = Fn2522(m, b+104)
	a = m.M
	if aG == 0 {
		goto c
	}
	goto f
v:
	H = int32(bk)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 300
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if K == 0 {
		goto h
	}
	if J == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if aL == J {
		goto D
	}
	r = 0
E:
	if r != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+2652))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+2648))
		u = r
		f = aM
		g = aN
		v = I
		goto i
	}
	Fn21(m, q, I)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	r = K
	goto E
}
func Fn188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var a5, b, a6, a7, a8, P, Q, a9, R, S, y, o, ba, bb, bc, bd int32
	var h, be, T, p, U, V, bf, W, bg, z, X, Y, bh, bi, Z, A int32
	var aa, bj, ab, ac, B, q, bk, bl, bm, bn, r, bo, bp, s, ad, ae int32
	var af, c, bq, br, ag, bs, bt, f, bu, l, C, ah, D, bv, bw, bx int32
	var E, F, G, by, bz, ai, aj, bA, H, bB, bC, bD, bE, bF, ak, al int32
	var am, bG, an, ao, ap, bH, bI, bJ, bK, bL, aq, bM, bN, bO, ar, as int32
	var at, I, t, bP, bQ, bR, n, u, au, bS, av, bT, J, aw, ax, bU int32
	var bV, ay, bW, bX, bY, g, bZ int32
	var i, az, b0, b1, K, aA, b2, b3, b4, b5, b6, b7, b8, b9, aB, ca int64
	var cb, aC, aD, aE, aF, aG, v, aH, cc, aI, aJ, cd, aK, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, aL, aM, cn, co, cp, cq, cr, cs, ct, cu int64
	var aN, cv, cw, cx, cy, cz, aO, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, aP, aQ, aR, aS, aT, w, aU, aV, cP, cQ int64
	var cR, cS, cT, aW, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, L, aX, c2, c3, aY, d, c4, c5, c6, j, aZ, N, a0, k, a1 float64
	var O, a2, a3, c7, c8, x, a4, e, c9 float64
	a5 = m.G0
	b = a5 - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a6-(b+608)) < 131073 {
		goto g
	}
	Fn936(m, b+608)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	az = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if az != 7 {
		goto m
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto c
	}
m:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	Fn2647(m, b+2656, b+432, 82360, 1179152)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	K = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = L
	aA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aX = *(*float64)(unsafe.Add(a, uint32(l7)))
	if K != 1 {
		goto n
	}
	if aA != 1 {
		goto c
	}
	if base.F64_eq(L, aX) != 0 {
		goto d
	}
c:
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	c2 = *(*float64)(unsafe.Add(a, uint32(l7)))
	c3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aY = *(*float64)(unsafe.Add(a, uint32(l3)))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[6]))))
	y = R * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	if uint32(ba) <= uint32(o) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7]))) = o + S
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	bc = 72
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(o)>>4)))) = uint8(bc)
	h = o
p:
	be = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	p = T + h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	U = h + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	base.MemoryFill(m, T+U, int32(0), int32(32))
	ca = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	V = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(V)))
	aC = *(*int64)(unsafe.Add(a, uint32(V)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto e
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto q
	}
	aE = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aE) {
		goto r
	}
	aF = aE
s:
	v = aF
h:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bi + h
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	if v == 0 {
		goto t
	}
	aH = v
u:
	*(*int64)(unsafe.Add(a, uint32(Z+bh)+16)) = aH
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h+A))) = 1
	aa = b + 576
	bj = 5
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[6]))))
	B = ab * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	if uint32(bk) <= uint32(q) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = q + ac
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	bm = 7
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(q)>>4)))) = uint8(bm)
	r = q
w:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(r)
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	s = bp + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bj)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bo)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	ad = r + 16
	ae = 2147483647
	if uint32(ad) < uint32(ae) {
		goto x
	}
	af = ae
y:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = af
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	c = A + base.I32_trunc_sat_f64_u(c4)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aY
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = c5
	cc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(b8)
	bq = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = c3
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = c2
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(h)
	br = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(br)
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	if ag != 0 {
		goto z
	}
	bs = 0
	bt = m.G0
	f = bt - 32
	m.G0 = f
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[17])))
	C = Fn2607(m, l, l)
	a = m.M
	ah = l << 3
	if ah == bs {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+bv, D+96512, ah)
A:
	if l < 1 {
		goto B
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	E = 96512
	F = bw
	G = bx
C:
	aI = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if aI&-8796093022208 != -1618481116086272 {
		ai = G
		goto D
	}
	by = Fn2616(m, base.I32_wrap_i64(aI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(by)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aJ
	cd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cd
	Fn2613(m, C, F, f)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = bz
D:
	aj = F + 1
	if l != aj {
		E = E + 8
		F = aj
		G = ai
		goto C
	}
B:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(C)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	ce = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	Fn1489(m, b+2656, b+48, 1062656, b+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
E:
	H = b + 576
	if aB&4294967295 != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		g = H
		goto b
	}
F:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	Fn164(m, b+2656, l1, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ck
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC != 7 {
		goto G
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(c6) == 0 {
		g = H
		goto b
	}
G:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	Fn420(m, b+2656, l1, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g = H
b:
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	m.G0 = b + 2672
	return
a:
	return
H:
	Fn2536(m, 42, 67584)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if az == 0 {
		goto H
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	aM = 4681364269302808576
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	Fn1172(m, b+592, b+384, b+368, -732955387)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if cp == 1 {
		ak = b + 592
		goto I
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	Fn1034(m, b+496, b+352)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ak = b + 496
I:
	j = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
K:
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cs == 1 {
		an = l5
		goto L
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cu
	Fn1034(m, b+480, b+336)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	an = b + 480
L:
	k = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
N:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(ap | am)
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn1564(m, b+2656, b+320, 96448, b+304, 1179728, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	Fn2647(m, b+2656, b+288, 96472, 1179800)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aO
	*(*float64)(unsafe.Add(a, uint32(l3))) = a3
	bJ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bJ != 7 {
		goto i
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(c7) != 0 {
		goto i
	}
	x = float64(0)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = x
	a4 = float64(0)
	if base.F64_gt(x, a4)|base.F64_lt(x, a4) != 1 {
		g = l2
		goto b
	}
	if base.I32_wrap_i64(aO) != 72 {
		goto P
	}
	bL = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(a3))+12))
	if bM == bL {
		goto Q
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	Fn2647(m, b+576, b+176, 68536, 1179872)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	Fn1715(m, b+2656, b+160, b+144, b+128)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	g = l2
	goto b
n:
	P = base.I32_wrap_i64(aA)
	Q = base.I32_wrap_i64(K)
	if Q&-129 != 67 {
		goto R
	}
	if P&-129 == 67 {
		goto S
	}
R:
	if Q != P {
		goto c
	}
	if base.I32_trunc_sat_f64_u(L) != base.I32_trunc_sat_f64_u(aX) {
		goto c
	}
	goto d
S:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	a9 = Fn2629(m, b+416, b+400)
	a = m.M
	if a9 != 0 {
		goto d
	}
	goto c
o:
	bd = Fn2538(m, S, 72)
	a = m.M
	h = bd
	goto p
e:
	v = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
T:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	Y = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
U:
	v = base.I64_extend_i32_u(Y) | -2212217395085312
	goto h
r:
	aF = 9221120237041090560
	goto s
j:
	bf = 0
	W = Fn2516(m, bf, 4)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	z = W + bg
	aG = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(d, float64(0))
	if uint64(aG) < 4294967296 {
		goto V
	}
	X = 2
W:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	Y = W
	goto U
V:
	X = 1
	goto W
t:
	aH = -2243003720663040
	goto u
v:
	bn = Fn2538(m, ac, 7)
	a = m.M
	r = bn
	goto w
x:
	af = ad
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ag)
	goto E
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		al = 0
		goto X
	}
	aZ = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aZ)), j)
	if base.F64_lt(N, float64(0)) != 0 {
		goto Y
	}
	a0 = N
Z:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
X:
	am = al
	goto K
Y:
	a0 = base.F64_add(N, aZ)
	goto Z
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ao = 0
		goto aa
	}
	a1 = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a1)), k)
	if base.F64_lt(O, float64(0)) != 0 {
		goto ab
	}
	a2 = O
ac:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
aa:
	ap = ao
	goto N
ab:
	a2 = base.F64_add(O, a1)
	goto ac
i:
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	Fn1729(m, b+464, b+272, b+256)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	x = base.F64_convert_i32_u(base.B2i32(cE == 1) & base.F64_eq(c8, float64(-1)))
	goto O
P:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cT
	Fn2647(m, b+2656, b+240, 68536, 1470824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c9
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	cU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	Fn1715(m, b+2656, b+224, b+208, b+192)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = l2
	goto b
Q:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	as = 72
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[6]))))
	I = ar * 12
	t = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
	if uint32(bP) <= uint32(t) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7]))) = t + at
	bQ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(t)>>4)))) = uint8(as)
	n = t
ae:
	u = aq + n
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	cN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	au = b + 112
	e = *(*float64)(unsafe.Add(a, uint32(au)))
	aP = *(*int64)(unsafe.Add(a, uint32(au)+8))
	aQ = aP + -1
	if 3 < uint64(aQ) {
		goto f
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto af
	}
	aR = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aR) {
		goto ag
	}
	aS = aR
ah:
	w = aS
k:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = bV + n
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	if w == 0 {
		goto ai
	}
	aU = w
aj:
	*(*int64)(unsafe.Add(a, uint32(ay+bU)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(n)
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	Fn1169(m, b+2656, b+96, b+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	g = l2
	goto b
ad:
	bR = Fn2538(m, at, as)
	a = m.M
	n = bR
	goto ae
f:
	w = aP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
af:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
ak:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
al:
	w = base.I64_extend_i32_u(ax) | -2212217395085312
	goto k
ag:
	aS = 9221120237041090560
	goto ah
l:
	bS = 0
	av = Fn2516(m, bS, 4)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	J = av + bT
	aT = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(e, float64(0))
	if uint64(aT) < 4294967296 {
		goto am
	}
	aw = 2
an:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aw
	ax = av
	goto al
am:
	aw = 1
	goto an
ai:
	aU = -2243003720663040
	goto aj
}
func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a9, b, ba, bb, bc, J, n, bd, be, y, o, bf, c, af, ag, bg int32
	var K, z, p, bh, d, ah, ai, bi, L, A, q, bj, e, aj, ak, bk int32
	var N, B, r, bl, f, al, am, bm, O, C, s, bn, g, an, ao, bo int32
	var P, D, t, bp, h, ap, aq, bq, Q, E, u, br, i, ar, as, bs int32
	var R, F, v, bt, j, at, au, bu, S, bv, bw, bx, by, G, w, bz int32
	var k, av, aw, bA, T, H, x, bB, l, ax, ay, bC, U, W, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var V, bO, bP, az, X, bQ, bR, aA, aB, bS, bT, bU, bV, bW, Y, bX int64
	var bY, aC, aD, bZ, b0, b1, b2, b3, Z, b4, b5, aE, aF, b6, b7, b8 int64
	var b9, ca, aa, cb, cc, aG, aH, cd, ce, cf, cg, ch, ab, ci, cj, aI int64
	var aJ, ck, cl, cm, cn, co, ac, cp, cq, aK, aL, cr, cs, ct, cu, cv int64
	var ad, cw, cx, aM, aN, cy, cz, cA, cB, cC, ae, cD, cE, aO, aP, cF int64
	var cG, cH, cI, cJ, aQ, aR, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var aS, cU, cV, cW, cX, cY, aT, aU, cZ, c0, aV, c1, c2, c3, c4, c5 int64
	var aW, c6, c7, c8, aX, aY, c9, da, aZ, a0, db, dc, dd, de, df, dg int64
	var a1, a2, dh, di, dj, dk, a3, a4, dl, dm, a5, a6, a7, a8 int64
	var I, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB float64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR float64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0 float64
	_, _ = bd, be
	a9 = m.G0
	b = a9 - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+960)) < 131073 {
		goto o
	}
	Fn936(m, b+960)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
o:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = V
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	Fn2647(m, b+944, b+608, 87808, 1145960)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+944))
	az = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if az != 1 {
		goto r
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
s:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	a8 = 4680989335837736960
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn233(m, l0, l1, b+32)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
b:
	m.G0 = b + 3008
	return
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
u:
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	a6 = 4679480805884428288
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	Fn233(m, l0, l1, b+96)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
v:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	Fn2647(m, b+928, b+176, 68472, 1147688)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a3
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	dl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	Fn234(m, l0, l1, b+160, b+144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
w:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	Fn2647(m, b+928, b+272, 68472, 1147544)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dg
	Fn2647(m, b+912, b+256, 69872, 1147616)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	a1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	dh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	Fn234(m, l0, l1, b+240, b+224)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
p:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	Fn2647(m, b+928, b+352, 68472, 1147472)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	db = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dc
	Fn234(m, l0, l1, b+336, b+320)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
x:
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	aY = 4680991534860992512
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	Fn233(m, l0, l1, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
y:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cP
	Fn2647(m, b+928, b+560, 87864, 1146320)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cT
	G = b + 544
	w = b + 528
	bz = m.G0
	k = bz - 32
	m.G0 = k
	aS = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if aS != 1 {
		goto z
	}
	cU = *(*int64)(unsafe.Add(a, uint32(w)+8))
	dT = *(*float64)(unsafe.Add(a, uint32(G)))
	dU = *(*float64)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(cU == 1) & base.F64_eq(dT, dU)
e:
	m.G0 = k + 32
	if T != 0 {
		goto q
	}
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c0
	H = b + 512
	x = b + 496
	bB = m.G0
	l = bB - 32
	m.G0 = l
	aV = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if aV != 1 {
		goto A
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	dX = *(*float64)(unsafe.Add(a, uint32(H)))
	dY = *(*float64)(unsafe.Add(a, uint32(x)))
	U = base.B2i32(c1 == 1) & base.F64_eq(dX, dY)
f:
	m.G0 = l + 32
	if U != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4680989885593550848
	W = b + 736
B:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aW
	c6 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c6
	Fn233(m, b+912, l1, b+480)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	goto b
c:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	Fn2647(m, b+928, b+16, 68472, 1146248)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	Fn233(m, l0, l1, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
d:
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	aA = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	y = b + 592
	o = b + 576
	bf = m.G0
	c = bf - 32
	m.G0 = c
	aB = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aB != X {
		goto C
	}
	bS = *(*int64)(unsafe.Add(a, uint32(o)+8))
	dn = *(*float64)(unsafe.Add(a, uint32(y)))
	do = *(*float64)(unsafe.Add(a, uint32(o)))
	K = base.B2i32(bS == 1) & base.F64_eq(dn, do)
g:
	m.G0 = c + 32
	if K != 0 {
		goto y
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bY
	aC = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	z = b + 464
	p = b + 448
	bh = m.G0
	d = bh - 32
	m.G0 = d
	aD = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if aD != Y {
		goto D
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	dr = *(*float64)(unsafe.Add(a, uint32(z)))
	ds = *(*float64)(unsafe.Add(a, uint32(p)))
	L = base.B2i32(bZ == 1) & base.F64_eq(dr, ds)
h:
	m.G0 = d + 32
	if L != 0 {
		goto x
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Z
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b5
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	A = b + 416
	q = b + 400
	bj = m.G0
	e = bj - 32
	m.G0 = e
	aF = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if aF != Z {
		goto E
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	dv = *(*float64)(unsafe.Add(a, uint32(A)))
	dw = *(*float64)(unsafe.Add(a, uint32(q)))
	N = base.B2i32(b6 == 1) & base.F64_eq(dv, dw)
i:
	m.G0 = e + 32
	if N != 0 {
		goto p
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	cb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	aG = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	B = b + 384
	r = b + 368
	bl = m.G0
	f = bl - 32
	m.G0 = f
	aH = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if aH != aa {
		goto F
	}
	cd = *(*int64)(unsafe.Add(a, uint32(r)+8))
	dz = *(*float64)(unsafe.Add(a, uint32(B)))
	dA = *(*float64)(unsafe.Add(a, uint32(r)))
	O = base.B2i32(cd == 1) & base.F64_eq(dz, dA)
j:
	m.G0 = f + 32
	if O != 0 {
		goto p
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	ci = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	aI = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	C = b + 304
	s = b + 288
	bn = m.G0
	g = bn - 32
	m.G0 = g
	aJ = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if aJ != ab {
		goto G
	}
	ck = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dD = *(*float64)(unsafe.Add(a, uint32(C)))
	dE = *(*float64)(unsafe.Add(a, uint32(s)))
	P = base.B2i32(ck == 1) & base.F64_eq(dD, dE)
k:
	m.G0 = g + 32
	if P != 0 {
		goto w
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	cp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	D = b + 208
	t = b + 192
	bp = m.G0
	h = bp - 32
	m.G0 = h
	aL = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if aL != ac {
		goto H
	}
	cr = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dH = *(*float64)(unsafe.Add(a, uint32(D)))
	dI = *(*float64)(unsafe.Add(a, uint32(t)))
	Q = base.B2i32(cr == 1) & base.F64_eq(dH, dI)
l:
	m.G0 = h + 32
	if Q != 0 {
		goto v
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	aM = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	E = b + 128
	u = b + 112
	br = m.G0
	i = br - 32
	m.G0 = i
	aN = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if aN != ad {
		goto I
	}
	cy = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dL = *(*float64)(unsafe.Add(a, uint32(E)))
	dM = *(*float64)(unsafe.Add(a, uint32(u)))
	R = base.B2i32(cy == 1) & base.F64_eq(dL, dM)
m:
	m.G0 = i + 32
	if R != 0 {
		goto u
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	cD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	aO = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	F = b + 80
	v = b + 64
	bt = m.G0
	j = bt - 32
	m.G0 = j
	aP = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if aP != ae {
		goto J
	}
	cF = *(*int64)(unsafe.Add(a, uint32(v)+8))
	dP = *(*float64)(unsafe.Add(a, uint32(F)))
	dQ = *(*float64)(unsafe.Add(a, uint32(v)))
	S = base.B2i32(cF == 1) & base.F64_eq(dP, dQ)
n:
	m.G0 = j + 32
	if S == 0 {
		goto t
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	aR = 4679490151733264384
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	Fn233(m, l0, l1, b+48)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
r:
	J = base.I32_trunc_sat_f64_u(I)
	n = base.I32_wrap_i64(az)
	bd = base.B2i32(n != 1)
	if n != 1 {
		goto K
	}
	if J == 26 {
		goto c
	}
K:
	if n != 1 {
		goto L
	}
	if J == 27 {
		goto c
	}
L:
	be = base.B2i32(n != 1)
	if n != 1 {
		goto M
	}
	if J == 5 {
		goto c
	}
M:
	if n != 1 {
		goto d
	}
	if J == 16 {
		goto s
	}
	goto d
C:
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = base.I32_wrap_i64(aB)
	if ag&-129 != 67 {
		goto N
	}
	if af&-129 == 67 {
		bT = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(c))) = bV
		bW = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
		bg = Fn2629(m, c+16, c)
		a = m.M
		K = bg
		goto g
	}
N:
	if ag != af {
		K = 0
		goto g
	}
	dp = *(*float64)(unsafe.Add(a, uint32(y)))
	dq = *(*float64)(unsafe.Add(a, uint32(o)))
	K = base.B2i32(base.I32_trunc_sat_f64_u(dp) == base.I32_trunc_sat_f64_u(dq))
	goto g
D:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = base.I32_wrap_i64(aD)
	if ai&-129 != 67 {
		goto O
	}
	if ah&-129 == 67 {
		b0 = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(d))) = b2
		b3 = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = b3
		bi = Fn2629(m, d+16, d)
		a = m.M
		L = bi
		goto h
	}
O:
	if ai != ah {
		L = 0
		goto h
	}
	dt = *(*float64)(unsafe.Add(a, uint32(z)))
	du = *(*float64)(unsafe.Add(a, uint32(p)))
	L = base.B2i32(base.I32_trunc_sat_f64_u(dt) == base.I32_trunc_sat_f64_u(du))
	goto h
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = base.I32_wrap_i64(aF)
	if ak&-129 != 67 {
		goto P
	}
	if aj&-129 == 67 {
		b7 = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(e))) = b9
		ca = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ca
		bk = Fn2629(m, e+16, e)
		a = m.M
		N = bk
		goto i
	}
P:
	if ak != aj {
		N = 0
		goto i
	}
	dx = *(*float64)(unsafe.Add(a, uint32(A)))
	dy = *(*float64)(unsafe.Add(a, uint32(q)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(dx) == base.I32_trunc_sat_f64_u(dy))
	goto i
F:
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	am = base.I32_wrap_i64(aH)
	if am&-129 != 67 {
		goto Q
	}
	if al&-129 == 67 {
		ce = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f))) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ch
		bm = Fn2629(m, f+16, f)
		a = m.M
		O = bm
		goto j
	}
Q:
	if am != al {
		O = 0
		goto j
	}
	dB = *(*float64)(unsafe.Add(a, uint32(B)))
	dC = *(*float64)(unsafe.Add(a, uint32(r)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(dB) == base.I32_trunc_sat_f64_u(dC))
	goto j
G:
	an = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ao = base.I32_wrap_i64(aJ)
	if ao&-129 != 67 {
		goto R
	}
	if an&-129 == 67 {
		cl = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = cl
		cm = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = cm
		cn = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g))) = cn
		co = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = co
		bo = Fn2629(m, g+16, g)
		a = m.M
		P = bo
		goto k
	}
R:
	if ao != an {
		P = 0
		goto k
	}
	dF = *(*float64)(unsafe.Add(a, uint32(C)))
	dG = *(*float64)(unsafe.Add(a, uint32(s)))
	P = base.B2i32(base.I32_trunc_sat_f64_u(dF) == base.I32_trunc_sat_f64_u(dG))
	goto k
H:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aq = base.I32_wrap_i64(aL)
	if aq&-129 != 67 {
		goto S
	}
	if ap&-129 == 67 {
		cs = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = cs
		ct = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = ct
		cu = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = cu
		cv = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = cv
		bq = Fn2629(m, h+16, h)
		a = m.M
		Q = bq
		goto l
	}
S:
	if aq != ap {
		Q = 0
		goto l
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(D)))
	dK = *(*float64)(unsafe.Add(a, uint32(t)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(dJ) == base.I32_trunc_sat_f64_u(dK))
	goto l
I:
	ar = *(*int32)(unsafe.Add(a, uint32(u)+8))
	as = base.I32_wrap_i64(aN)
	if as&-129 != 67 {
		goto T
	}
	if ar&-129 == 67 {
		cz = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = cz
		cA = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = cA
		cB = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i))) = cB
		cC = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = cC
		bs = Fn2629(m, i+16, i)
		a = m.M
		R = bs
		goto m
	}
T:
	if as != ar {
		R = 0
		goto m
	}
	dN = *(*float64)(unsafe.Add(a, uint32(E)))
	dO = *(*float64)(unsafe.Add(a, uint32(u)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(dN) == base.I32_trunc_sat_f64_u(dO))
	goto m
J:
	at = *(*int32)(unsafe.Add(a, uint32(v)+8))
	au = base.I32_wrap_i64(aP)
	if au&-129 != 67 {
		goto U
	}
	if at&-129 == 67 {
		cG = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = cH
		cI = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j))) = cI
		cJ = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cJ
		bu = Fn2629(m, j+16, j)
		a = m.M
		S = bu
		goto n
	}
U:
	if au != at {
		S = 0
		goto n
	}
	dR = *(*float64)(unsafe.Add(a, uint32(F)))
	dS = *(*float64)(unsafe.Add(a, uint32(v)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(dR) == base.I32_trunc_sat_f64_u(dS))
	goto n
q:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4679489052221636608
	W = b + 720
	goto B
z:
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aw = base.I32_wrap_i64(aS)
	if aw&-129 != 67 {
		goto V
	}
	if av&-129 == 67 {
		cV = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = cV
		cW = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = cW
		cX = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(k))) = cX
		cY = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = cY
		bA = Fn2629(m, k+16, k)
		a = m.M
		T = bA
		goto e
	}
V:
	if aw != av {
		T = 0
		goto e
	}
	dV = *(*float64)(unsafe.Add(a, uint32(G)))
	dW = *(*float64)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(dV) == base.I32_trunc_sat_f64_u(dW))
	goto e
A:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ay = base.I32_wrap_i64(aV)
	if ay&-129 != 67 {
		goto W
	}
	if ax&-129 == 67 {
		c2 = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = c2
		c3 = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = c3
		c4 = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(l))) = c4
		c5 = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = c5
		bC = Fn2629(m, l+16, l)
		a = m.M
		U = bC
		goto f
	}
W:
	if ay != ax {
		U = 0
		goto f
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(H)))
	d0 = *(*float64)(unsafe.Add(a, uint32(x)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(dZ) == base.I32_trunc_sat_f64_u(d0))
	goto f
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, au, av, E, F, G, aw, ax, ay, H, I, v, k int32
	var az, aA, aB, aC, i, aD, J, l, K, L, aE, aF, n, N, o, O int32
	var p, aG, aH, aI, aJ, aK, P, f, aL, aM, aN, Q, aO, aP, aQ, aR int32
	var aS, R, aT, aU, aV, S, T, w, q, aW, aX, aY, j, r, U, aZ int32
	var V, a0, x, W, X, a1, a2, Y, a3, a4, a5, a6 int32
	var c, a7, a8, a9, ba, bb, bc, bd, s, be, bf, bg, bh, bi, bj, Z int64
	var y, bk, bl, aa, bm, bn, bo, bp, bq, g, br, z, ab, bs, bt, A int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var ac, ad, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, ae int64
	var af, ag, ah, ai, t, aj, ak, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, al int64
	var h, am, B, an, u, ao, C, ca, e, cb, cc, ap, cd, D, ce, d float64
	var cf, aq float64
	_ = aG
	ar = m.G0
	b = ar - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+608)) < 131073 {
		goto f
	}
	Fn936(m, b+608)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	c = 0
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
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	Fn2647(m, b+592, b+432, 87744, 1111328)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if a9 == 1 {
		E = b + 592
		goto o
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	Fn1034(m, b+2656, b+416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = b + 2656
o:
	h = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
q:
	if G&4194048 == 0 {
		goto g
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	Fn2647(m, b+2656, b+400, 87760, 1111400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	u = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = u
	if base.I32_wrap_i64(s) != 7 {
		C = u
		y = s
		goto h
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		C = u
		y = s
		goto h
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bf
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	H = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[6]))))
	v = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if uint32(az) <= uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))) = k + I
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = 72
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(k)>>4)))) = uint8(aB)
	i = k
s:
	aD = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	l = J + i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	K = i + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	base.MemoryFill(m, J+K, int32(0), int32(32))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(ay+i))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(i)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if aE == L {
		goto t
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	Fn1564(m, b+2656, b+384, 87760, b+368, 1111472, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	ao = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ao
	C = ao
	y = Z
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = base.I32_trunc_sat_f64_u(ca)
	o = n + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aG = base.B2i32(p != 72)
	e = float64(0)
u:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	if p != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aH)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = e
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aa
	bm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if bm != aa {
		goto x
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_lt(e, cb) != 0 {
		goto i
	}
g:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2672
	return
a:
	return
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		F = 0
		goto y
	}
	am = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), am)), h)
	if base.F64_lt(B, float64(0)) != 0 {
		goto z
	}
	an = B
A:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
y:
	G = F
	goto q
z:
	an = base.F64_add(B, am)
	goto A
t:
	Fn2536(m, 42, 67584)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aC = Fn2538(m, I, 72)
	a = m.M
	i = aC
	goto s
v:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	Fn1723(m, b+560, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto w
i:
	if p != 72 {
		goto B
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_u(e)
C:
	if 2147483646 < uint32(f) {
		goto k
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aL) <= uint32(f) {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aM) <= uint32(f) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+aN+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	D = base.F64_reinterpret_i64(g)
	A = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = D
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	bK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	Fn1729(m, b+464, b+192, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	bM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+464))
	R = base.B2i32(bM == 1) & base.F64_eq(ce, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(R)
	if R != 1 {
		goto d
	}
	if y&4294967295 != 72 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(C))+12))
	if aT == 0 {
		goto F
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	Fn2647(m, b+512, b+96, 68536, 1111544)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn1715(m, b+2656, b+80, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b8
	cf = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aq = base.F64_add(cf, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l1))) = aq
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b9
	e = aq
	goto u
x:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	aJ = Fn2641(m, b+336, b+320)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto g
	}
	goto i
B:
	if p&-129 != 67 {
		goto G
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	Fn1119(m, b+2656, b+272, b+256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	goto c
j:
	if base.F64_gt(e, float64(0)) != 0 {
		goto H
	}
	P = 0
I:
	f = P
	goto C
H:
	P = -1
	goto I
k:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bx
	Fn1716(m, b+544, b+240, b+224)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(N)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	Fn1616(m, b+2656, b+208, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	D = cd
	A = bt
	goto l
D:
	if g&4398046511104 == 0 {
		goto J
	}
	Q = b + 2656
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	br = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ap = cc
	z = br
K:
	if base.I32_wrap_i64(z) != 0 {
		D = ap
		A = z
		goto l
	}
	goto b
J:
	ap = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	z = int64(uint64(g)>>43) & 255
	goto K
G:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	Fn1716(m, b+2656, b+304, b+288)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bJ
	goto c
E:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	Fn2647(m, b+496, b+160, 68536, 1468304)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b7
	Fn1715(m, b+2656, b+144, b+128, b+112)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
F:
	S = 72
	T = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[6]))))
	w = O * 12
	q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if uint32(aW) <= uint32(q) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = q + T
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(q)>>4)))) = uint8(S)
	j = q
M:
	r = n + j
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	bV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	U = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(U)))
	ae = *(*int64)(unsafe.Add(a, uint32(U)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto e
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto N
	}
	ag = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ag) {
		goto O
	}
	ah = ag
P:
	t = ah
m:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = a2 + j
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if t == 0 {
		goto Q
	}
	aj = t
R:
	*(*int64)(unsafe.Add(a, uint32(Y+a1)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(j)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	Fn1169(m, b+2656, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto d
L:
	aY = Fn2538(m, T, S)
	a = m.M
	j = aY
	goto M
e:
	t = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
N:
	if base.F64_ge(d, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
S:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
T:
	t = base.I64_extend_i32_u(X) | -2212217395085312
	goto m
O:
	ah = 9221120237041090560
	goto P
n:
	aZ = 0
	V = Fn2516(m, aZ, 4)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = V + a0
	ai = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(d, float64(0))
	if uint64(ai) < 4294967296 {
		goto U
	}
	W = 2
V:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = W
	X = V
	goto T
U:
	W = 1
	goto V
Q:
	aj = -2243003720663040
	goto R
}
func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, aI, aJ, aK, i, v, w, n, j, aL, aM, aN, aO, c, aP int32
	var k, x, y, aQ, z, aR, A, o, aS, aT, B, aU, aV, C, aW, D int32
	var aX, aY, e, aZ, E, a0, F, G, a1, a2, a3, H, a4, I, a5, a6 int32
	var J, a7, K, L, a8, a9, ba, N, bb, O, bc, bd, P, be, Q, R int32
	var bf, bg, bh, bi, bj, S, h, bk, bl, d, T, p, bm, bn, bo, U int32
	var bp, bq, br, bs, V, bt, W, X, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, Y, bI, Z, bJ, q, r, s, bK int32
	var f, aa, bL, bM, bN, bO, bP, bQ, ab, bR, bS, bT, ac, g, ad, ae int64
	var bU, bV, bW, bX, bY, af, bZ, b0, ag, ah, b1, b2, ai, aj, ak, b3 int64
	var b4, b5, b6, b7, al, am, an, ao, ap, aq, ar, as, at, b8, b9, ca int64
	var au, av, aw, ax, ay, az, aA, aB, aC, cb, cc, cd, ce, cf, t, u int64
	var l, aD, aE, aF, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aG int64
	var cr, cs, ct, cu, cv, cw, cx float64
	aH = m.G0
	b = aH - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+704)) < 131073 {
		goto e
	}
	Fn936(m, b+704)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	f = 0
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
	aK = 0
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[6]))))
	n = v * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	if uint32(aL) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))) = j + w
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = 37
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(j)>>4)))) = uint8(aN)
	c = j
n:
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aP+c))) = aK
	k = c + 32
	x = 0
o:
	y = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aQ + k
	*(*uint8)(unsafe.Add(a, uint32(z+-16))) = uint8(y)
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(z+-24))) = aa
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	A = aR + k
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(A+-8))) = aa
	o = x + 2
	if 4 != o {
		k = k + 32
		x = o
		goto o
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aT + c + o<<4
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(aS)
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aU+c)+4)) = 5
	aV = 0
	C = Fn2516(m, aV, 6)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + aW
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = i + 868
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + aY
	aZ = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(C)
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if E == aX {
		goto f
	}
	if uint32(c) < uint32(E) {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	F = int32(uint32(c) >> 5)
	G = a0 + F&134217472 + F&224
	bL = *(*int64)(unsafe.Add(a, uint32(G)))
	bM = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if bL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bM^-1) == 0 {
		goto f
	}
p:
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(c)>>9)))) = uint8(a2)
f:
	a3 = 0
	H = Fn2516(m, a3, 6)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	I = H + a4
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I))) = i + 872
	a5 = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(H)
	a6 = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if J == a6 {
		goto g
	}
	if uint32(c) < uint32(J) {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	K = int32(uint32(c) >> 5)
	L = a7 + K&134217472 + K&224
	bN = *(*int64)(unsafe.Add(a, uint32(L)))
	bO = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bO^-1) == 0 {
		goto g
	}
q:
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>9)))) = uint8(a9)
g:
	ba = 0
	N = Fn2516(m, ba, 6)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	O = N + bb
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(O))) = i + 871
	bc = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(bc)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(N)
	bd = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if P == bd {
		goto h
	}
	if uint32(c) < uint32(P) {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = int32(uint32(c) >> 5)
	R = be + Q&134217472 + Q&224
	bP = *(*int64)(unsafe.Add(a, uint32(R)))
	bQ = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if bP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bQ^-1) == 0 {
		goto h
	}
r:
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(c)>>9)))) = uint8(bg)
h:
	bh = Fn1393(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bh)
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	bR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	Fn2647(m, b+672, b+432, 105912, 1068776)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+680))
	switch S {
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
		goto i
	default:
	}
	if S == 195 {
		goto i
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4665148671816368128
b:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bp = Fn2628(m, b+400, 7664, 6)
	a = m.M
	if bp == 0 {
		goto z
	}
	bq = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bq)
	af = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	br = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	bs = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if V == bs {
		goto j
	}
	if uint32(c) < uint32(V) {
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	W = int32(uint32(c) >> 5)
	X = bt + W&134217472 + W&224
	bZ = *(*int64)(unsafe.Add(a, uint32(X)))
	b0 = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if bZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(b0^-1) == 0 {
		goto j
	}
A:
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(c)>>9)))) = uint8(bv)
j:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	ah = 4682014630430638080
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	Fn1543(m, b+640, b+384, -731454806)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	Fn2647(m, b+624, b+368, 82136, 1313720)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ct
	ai = 4682015729942265856
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	Fn1722(m, b+544, b+352, b+336, b+320, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	al = 4682014630430638080
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn1543(m, b+544, b+288, -731454806)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn2647(m, b+544, b+272, 82136, 1314008)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aq
	cu = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cu
	ar = 4682027274814357504
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	ca = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	Fn1722(m, b+544, b+256, b+240, b+224, b+208)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	au = 4682014630430638080
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	Fn1543(m, b+544, b+192, -731454806)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	Fn2647(m, b+544, b+176, 82136, 1314584)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = az
	cv = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cv
	aA = 4682036070907379712
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	cb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	cd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	Fn1722(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	Fn2647(m, b+544, b+96, 71000, 1314656)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	cw = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cw
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	aD = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	cg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn1722(m, b+544, b+80, b+64, b+48, b+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	Y = Fn2516(m, bH, 6)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = Y + bI
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Z))) = i + 873
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(Y)
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 0 {
		goto B
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto k
	}
	if r&2147483519 == 67 {
		goto k
	}
	cx = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cx) != 0) != 0 {
		s = q
		goto C
	}
k:
	s = b
C:
	cl = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
d:
	m.G0 = b + 2752
	return
a:
	return
m:
	aO = Fn2538(m, w, 37)
	a = m.M
	c = aO
	goto n
i:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4642648265865560064
	goto b
y:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	h = b + 656
	bk = 0
	bl = m.G0
	d = bl - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*float64)(unsafe.Add(a, uint32(b+416)))
	p = T + base.I32_trunc_sat_f64_u(cr)
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if bm == bk {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bn != 0 {
		goto E
	}
D:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ac
c:
	ae = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	bU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bU
	U = base.I32_wrap_i64(ae)
	if U == 33 {
		goto F
	}
	if U != 6 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
l:
	m.G0 = d + 48
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4679409337628622848
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4665131079630323712
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4657900691166068736
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4679408238116995072
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4658340495817179136
	goto b
E:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(T+bo)))
	if g == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ad
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2517(m, d+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto l
F:
	bV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bW
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	cs = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cs))
	goto l
z:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bK == 0 {
		goto H
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto d
B:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	goto d
H:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto d
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, j, p, aZ int32
	var c, F, a0, G, q, a1, a2, a3, a4, a5, a6, a7, H, a8, I, J int32
	var r, k, a9, ba, bb, bc, l, bd, be, n, K, L, N, bf, bg, bh int32
	var O, bi, s, P, Q, bj, R, bk, t, S, T, bl, U, bm, u, V int32
	var W, bn, X, bo, v, Y, Z, bp, bq, br, bs, bt, w, x, y, bu int32
	var h, bv, bw, bx, by, bz, bA, aa, ab, bB, bC, bD, bE, ac, bF, ad int64
	var ae, bG, bH, bI, z, bJ, bK, af, bL, ag, ah, bM, bN, bO, A, bP int64
	var bQ, bR, bS, ai, bT, bU, aj, ak, i, al, am, an, ao, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, ap, aq, ar, as, B, at, au, av, aw, C, ax int64
	var ay, az, aA, D, aB, aC, aD, aE, E, aF, aG, b3, b4, b5, b6, aH int64
	var aI, aJ, aK, o, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm int64
	var cn, co, d, cp, cq, e, f, g, cr, cs, aL, aM, ct float64
	aN = m.G0
	b = aN - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+720)) < 131073 {
		goto g
	}
	Fn936(m, b+720)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	Fn2647(m, b+688, b+448, 103928, 1353176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	Fn1726(m, b+704, b+432, b+416)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aa = 4682198248872476672
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	Fn1543(m, b+672, b+400, 1417983854)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	Fn2647(m, b+672, b+384, 108600, 1353248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ac = 1
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if bF != ac {
		goto t
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+672))
	z = ac
	d = base.F64_add(cn, float64(20000))
u:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	Fn2647(m, b+656, b+336, 108608, 1353320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = 1
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if bL != af {
		goto v
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+656))
	A = af
	e = base.F64_add(cp, float64(20000))
w:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	Fn2647(m, b+576, b+288, 85056, 1353392)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	f = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Fn2647(m, b+576, b+272, 85072, 1353464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	aj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	g = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = b + 528
	p = b + 256
	aZ = m.G0
	c = aZ - 48
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if F == 6 {
		goto x
	}
	if F != 33 {
		goto y
	}
	a0 = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*float64)(unsafe.Add(a, uint32(p)))
	q = G + base.I32_trunc_sat_f64_u(cr)
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 == a0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a2 != 0 {
		goto A
	}
z:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
b:
	am = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	Fn1254(m, j, c)
	a = m.M
h:
	m.G0 = c + 48
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ao+-1) {
		goto B
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto i
	}
j:
	Fn2536(m, 42, 68128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	ad = 4671226772094713856
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	Fn1534(m, b+576, b+368, b+352)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	co = *(*float64)(unsafe.Add(a, uint32(b)+576))
	z = bI
	d = co
	goto u
v:
	ag = 4671226772094713856
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	bM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	Fn1534(m, b+576, b+320, b+304)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	cq = *(*float64)(unsafe.Add(a, uint32(b)+576))
	A = bO
	e = cq
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = *(*float64)(unsafe.Add(a, uint32(p)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+base.I32_trunc_sat_f64_u(cs))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(a6)>>4) & 1)
	goto h
y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto h
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(G+a3)))
	if i == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = al
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
		goto b
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto b
	}
	if i&4398046511104 != 0 {
		Fn2517(m, c+32, i)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
i:
	H = b + 640
	a8 = 4
	I = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[6]))))
	r = I * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	if uint32(a9) <= uint32(k) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))) = k + J
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = 7
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(k)>>4)))) = uint8(bb)
	l = k
D:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(l)
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	n = be + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(a8)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bd)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	K = l + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto E
	}
	N = L
F:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	bX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	Fn2647(m, b+624, b+224, 328, 1353536)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	Fn1181(m, b+576, b+208, b+192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ap = z + -1
	if 3 < uint64(ap) {
		goto c
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto G
	}
	aq = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aq) {
		goto H
	}
	ar = aq
I:
	B = ar
k:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	at = A + -1
	if 3 < uint64(at) {
		goto d
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto J
	}
	au = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(au) {
		goto K
	}
	av = au
L:
	C = av
l:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	ax = ai + -1
	if 3 < uint64(ax) {
		goto e
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto M
	}
	ay = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ay) {
		goto N
	}
	az = ay
O:
	D = az
m:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	aB = aj + -1
	if 3 < uint64(aB) {
		goto f
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto P
	}
	aC = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aC) {
		goto Q
	}
	aD = aC
R:
	E = aD
n:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn1751(m, b+576, b+176, b+160, b+144, 4, b+496)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b6
	aH = 4681827713453916160
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	Fn1543(m, b+576, b+128, -1907177079)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aK
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn1715(m, b+608, b+112, b+96, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	Fn497(m, b+688, b+64, b+48, b+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto S
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	w = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x < 6 {
		goto o
	}
	if x&2147483519 == 67 {
		goto o
	}
	ct = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ct) != 0) != 0 {
		y = w
		goto T
	}
o:
	y = b
T:
	cj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
U:
	m.G0 = b + 2768
	return
B:
	if ao == 0 {
		goto j
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	a7 = Fn2522(m, b+240)
	a = m.M
	if a7 == 0 {
		goto j
	}
	goto i
C:
	bc = Fn2538(m, J, 7)
	a = m.M
	l = bc
	goto D
E:
	N = K
	goto F
c:
	B = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
G:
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
	Q = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
W:
	B = base.I64_extend_i32_u(Q) | -2212217395085312
	goto k
H:
	ar = 9221120237041090560
	goto I
p:
	bh = 0
	O = Fn2516(m, bh, 4)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	s = O + bi
	as = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(d, float64(0))
	if uint64(as) < 4294967296 {
		goto X
	}
	P = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	Q = O
	goto W
X:
	P = 1
	goto Y
d:
	C = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
J:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
Z:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	T = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aa:
	C = base.I64_extend_i32_u(T) | -2212217395085312
	goto l
K:
	av = 9221120237041090560
	goto L
q:
	bj = 0
	R = Fn2516(m, bj, 4)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	t = R + bk
	aw = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(aw) < 4294967296 {
		goto ab
	}
	S = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	T = R
	goto aa
ab:
	S = 1
	goto ac
e:
	D = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
M:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ad:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ae:
	D = base.I64_extend_i32_u(W) | -2212217395085312
	goto m
N:
	az = 9221120237041090560
	goto O
r:
	bl = 0
	U = Fn2516(m, bl, 4)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	u = U + bm
	aA = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(f, float64(0))
	if uint64(aA) < 4294967296 {
		goto af
	}
	V = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	W = U
	goto ae
af:
	V = 1
	goto ag
f:
	E = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
P:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	Z = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ai:
	E = base.I64_extend_i32_u(Z) | -2212217395085312
	goto n
Q:
	aD = 9221120237041090560
	goto R
s:
	bn = 0
	X = Fn2516(m, bn, 4)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	v = X + bo
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(g, float64(0))
	if uint64(aE) < 4294967296 {
		goto aj
	}
	Y = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y
	Z = X
	goto ai
aj:
	Y = 1
	goto ak
S:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
	goto U
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, ax, ay, s, t, n, h, az, aA, aB, aC, c, aD, i, u int32
	var v, aE, w, aF, x, y, aG, aH, aI, o, z, aJ, A, d, e, aK int32
	var B, aL, aM, aN, C, aO, D, E, aP, aQ, F, G, aR, aS, aT, H int32
	var I, J, aU, K, aV, aW, aX, L, N, aY, aZ, a0, O, a1, P, a2 int32
	var Q, a3, a4, a5, R, S, a6, a7, a8, T, a9, ba, bb, U, bc, V int32
	var W, bd, be, X, Y, bf, bg, Z, bh, aa, bi, p, q, r, bj int32
	var f, ab, bk, bl, bm, bn, ac, ad, ae, bo, bp, j, bq, br, bs, bt int64
	var bu, bv, af, bw, bx, ag, by, ah, bz, bA, bB, bC, bD, ai, bE, bF int64
	var bG, bH, bI, aj, ak, al, bJ, am, bK, bL, bM, bN, bO, an, ao, bP int64
	var bQ, bR, bS, k, bT, bU, bV, bW, bX, bY, ap, bZ, b0, aq, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var ar, cf, cg, as, ch, ci, g, at, cj, ck, au, cl, l, av, cm, cn float64
	var co float64
	aw = m.G0
	b = aw - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ax-(b+576)) < 131073 {
		goto d
	}
	Fn936(m, b+576)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	s = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[6]))))
	n = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	if uint32(az) <= uint32(h) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))) = h + t
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = 37
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(h)>>4)))) = uint8(aB)
	c = h
l:
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aD+c))) = l1
	i = c + 32
	u = 0
m:
	v = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aE + i
	*(*uint8)(unsafe.Add(a, uint32(w+-16))) = uint8(v)
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(w+-24))) = ab
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aF + i
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(x+-8))) = ab
	y = u + 2
	if 2 != y {
		i = i + 32
		u = y
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG+c)+4)) = 2
	bk = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	Fn2647(m, b+560, b+384, 71000, 1328480)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	aI = 0
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	z = Fn2516(m, aI, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	A = z + aJ
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = o + 831
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(z)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + c
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	B = d + aK
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	ar = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ar
	if ac != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(ar, float64(60000))
o:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	Fn1722(m, b+2624, b+336, b+320, b+304, b+288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	af = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = cf
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto b
	}
	aN = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C == aN {
		goto b
	}
	if uint32(c) < uint32(C) {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	D = int32(uint32(c) >> 5)
	E = aO + D&134217472 + D&224
	bw = *(*int64)(unsafe.Add(a, uint32(E)))
	bx = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bx^-1) == 0 {
		goto b
	}
p:
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(c)>>9)))) = uint8(aQ)
b:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	G = d + F
	cg = *(*float64)(unsafe.Add(a, uint32(G)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cg
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	by = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	Fn2647(m, b+528, b+272, 106944, 1328912)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 0
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ah
	bz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bz != ah {
		goto q
	}
	as = float64(0)
	ch = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(ch, as) != 0 {
		goto e
	}
	g = as
f:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	at = float64(0)
	if base.F64_gt(g, at)|base.F64_lt(g, at) != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(K)
	aV = *(*int32)(unsafe.Add(a, uint32(d+K)))
	Fn554(m, b+480, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if bE == 1 {
		L = b + 480
		goto s
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	Fn1034(m, b+2624, b+224)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	L = b + 2624
s:
	cj = *(*float64)(unsafe.Add(a, uint32(L)))
	N = d + aV
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[24]))) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[25]))) = base.F64_mul(cj, float64(62500))
r:
	bH = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	Fn2647(m, b+2624, b+208, 71000, 1330280)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	a0 = 0
	O = Fn2516(m, a0, 6)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	P = O + a1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(P))) = o + 832
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = d + a2
	ck = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ck
	al = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	Fn2647(m, b+2624, b+192, 106944, 1330856)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+a4)))
	R = d + a5
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[24]))))
	au = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = base.I64_extend_i32_u(S) & 255
	if am != 1 {
		goto g
	}
	if S&255 != 1 {
		goto g
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(cl, au) == 0 {
		goto h
	}
	l = float64(50)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = l
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	T = d + a8
	an = int64(*(*uint8)(unsafe.Add(a, uint32(T)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	av = *(*float64)(unsafe.Add(a, uint32(T)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = av
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	if an != ao {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_add(av, l)
u:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	bV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	Fn1722(m, b+2624, b+112, b+96, b+80, b+64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cm
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto c
	}
	bb = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if U == bb {
		goto c
	}
	if uint32(c) < uint32(U) {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	V = int32(uint32(c) >> 5)
	W = bc + V&134217472 + V&224
	bZ = *(*int64)(unsafe.Add(a, uint32(W)))
	b0 = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if bZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(b0^-1) == 0 {
		goto c
	}
v:
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(c)>>9)))) = uint8(be)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(X)
	Y = d + X
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	cn = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cn
	if aq == 0 {
		goto w
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	Fn1564(m, b+2624, b+48, 107040, b+32, 1330928, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b6
	bg = 0
	Z = Fn2516(m, bg, 6)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Z + bh
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aa))) = o + 833
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Z)
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto x
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto j
	}
	if q&2147483519 == 67 {
		goto j
	}
	co = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(co) != 0) != 0 {
		r = p
		goto y
	}
j:
	r = b
y:
	cb = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
z:
	m.G0 = b + 2640
	return
a:
	return
k:
	aC = Fn2538(m, t, 37)
	a = m.M
	c = aC
	goto l
n:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	ae = 4678479150791524352
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	Fn1534(m, b+496, b+368, b+352)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto o
e:
	ai = 37
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(d+H)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(H)
	J = d + I
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[24]))))
	ci = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[25])))
	g = base.F64_convert_i32_u(base.B2i32(aU == 1) & base.F64_eq(ci, float64(0)))
	goto f
q:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	aS = Fn2641(m, b+256, b+240)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != -1 {
		g = float64(0)
		goto f
	}
	goto e
h:
	l = float64(800)
	goto i
g:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	a6 = Fn2641(m, b+176, b+160)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 1 {
		goto h
	}
	l = float64(50)
	goto i
t:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	Fn1534(m, b+448, b+144, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto u
w:
	Fn2536(m, 42, 67584)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto z
}
func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aM, b, aN, aO, i, g, aP, aQ, aR, C, D, E, w, l, aS, aT int32
	var aU, aV, h, aW, F, n, G, H, aX, I, aY, x, J, K, aZ, a0 int32
	var L, a1, a2, a3, a4, a5, a6, N, O, P, y, o, a7, a8, a9, j int32
	var p, Q, ba, R, bb, z, S, T, bc, bd, U, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, V, W, X, A, q, bn, bo, bp, k, r, Y, bq int32
	var Z, br, B, aa, ab, bs, bt, ac, bu, bv, bw int32
	var c, ad, bx, by, bz, ae, af, bA, bB, bC, bD, ag, ah, ai, aj, ak int64
	var s, al, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, am, an, ao, ap, aq, t, ar, as, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, at, b9, ca, au, cb, cc, cd int64
	var ce, av, aw, cf, cg, ch, ci, cj, ck, cl, cm, ax, ay, cn, co, cp int64
	var cq, cr, cs, ct, cu, az, aA, aB, aC, aD, u, aE, aF, aG, aH, cv int64
	var cw, cx, cy, cz, v, cA, cB, cC, cD, cE, cF, aI int64
	var cG, cH, aJ, d, cI, e, cJ, cK, aK, aL, f float64
	aM = m.G0
	b = aM - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+864)) < 131073 {
		goto g
	}
	Fn936(m, b+864)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	g = i + l2
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(g)+192)))
	cG = *(*float64)(unsafe.Add(a, uint32(g)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	Fn2647(m, b+832, b+576, 67872, 1080512)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aQ != 7 {
		goto r
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cH) == 0 {
		goto s
	}
r:
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	Fn2647(m, b+720, b+560, 69344, 1080584)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aJ
	C = base.I32_trunc_sat_f64_u(aJ)
	af = ae & 4294967295
	if af != 7 {
		goto h
	}
	if C != 0 {
		goto h
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bB
	D = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[6]))))
	w = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if uint32(aS) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = l + E
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	aU = 72
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(l)>>4)))) = uint8(aU)
	h = l
u:
	aW = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	n = F + h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	G = h + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, F+G, int32(0), int32(32))
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	H = b + 336
	d = *(*float64)(unsafe.Add(a, uint32(H)))
	ag = *(*int64)(unsafe.Add(a, uint32(H)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto c
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	ai = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ai) {
		goto w
	}
	aj = ai
x:
	s = aj
i:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	L = a0 + h
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	if s == 0 {
		goto y
	}
	al = s
z:
	*(*int64)(unsafe.Add(a, uint32(L+aZ)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(i+h))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(h)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if a1 == 0 {
		goto A
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	Fn1564(m, b+800, b+320, 69344, b+304, 1080656, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw == 0 {
		goto B
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
C:
	m.G0 = b + 2912
	return
a:
	return
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	cA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	cC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn1715(m, b+720, b+32, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
k:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	goto j
d:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	W = 72
	X = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[6]))))
	A = V * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	if uint32(bn) <= uint32(q) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))) = q + X
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(q)>>4)))) = uint8(W)
	k = q
E:
	r = i + k
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	Y = b + 96
	f = *(*float64)(unsafe.Add(a, uint32(Y)))
	az = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto e
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	aB = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aB) {
		goto G
	}
	aC = aB
H:
	u = aC
l:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bt + k
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	if u == 0 {
		goto I
	}
	aE = u
J:
	*(*int64)(unsafe.Add(a, uint32(ac+bs)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	aG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aG
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	cx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	Fn1171(m, b+768, b+80, b+64, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto k
A:
	Fn2536(m, 42, 67584)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	cJ = *(*float64)(unsafe.Add(a, uint32(g)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cJ
	at = int64(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	cK = *(*float64)(unsafe.Add(a, uint32(g)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = at
	if at != 6 {
		goto K
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	Fn1540(m, b+672, b+208)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(au+-1) {
		goto L
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto m
	}
	goto d
h:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	Fn1729(m, b+704, b+544, b+528)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bM != 1 {
		goto b
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(cI, float64(-1)) != 0 {
		goto b
	}
	if af != 72 {
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+C)+12))
	if a4 == 0 {
		goto N
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bO
	Fn2647(m, b+768, b+448, 68536, 1080728)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	Fn1715(m, b+800, b+432, b+416, b+400)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
t:
	aV = Fn2538(m, E, 72)
	a = m.M
	h = aV
	goto u
c:
	s = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	s = base.I64_extend_i32_u(K) | -2212217395085312
	goto i
w:
	aj = 9221120237041090560
	goto x
n:
	aX = 0
	I = Fn2516(m, aX, 4)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	x = I + aY
	ak = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(d, float64(0))
	if uint64(ak) < 4294967296 {
		goto Q
	}
	J = 2
R:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	K = I
	goto P
Q:
	J = 1
	goto R
y:
	al = -2243003720663040
	goto z
M:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	Fn2647(m, b+752, b+512, 68536, 1467152)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b7
	Fn1715(m, b+720, b+496, b+480, b+464)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
N:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	O = 72
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[6]))))
	y = N * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	if uint32(a7) <= uint32(o) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7]))) = o + P
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(o)>>4)))) = uint8(O)
	j = o
T:
	p = i + j
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	Q = b + 384
	e = *(*float64)(unsafe.Add(a, uint32(Q)))
	am = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	an = am + -1
	if 3 < uint64(an) {
		goto f
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto U
	}
	ao = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ao) {
		goto V
	}
	ap = ao
W:
	t = ap
o:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bd + j
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	if t == 0 {
		goto X
	}
	ar = t
Y:
	*(*int64)(unsafe.Add(a, uint32(U+bc)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(j)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	Fn1169(m, b+800, b+368, b+352)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
S:
	a9 = Fn2538(m, P, O)
	a = m.M
	j = a9
	goto T
f:
	t = am<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto o
U:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
Z:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	T = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aa:
	t = base.I64_extend_i32_u(T) | -2212217395085312
	goto o
V:
	ap = 9221120237041090560
	goto W
p:
	ba = 0
	R = Fn2516(m, ba, 4)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	z = R + bb
	aq = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aq) < 4294967296 {
		goto ab
	}
	S = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	T = R
	goto aa
ab:
	S = 1
	goto ac
X:
	ar = -2243003720663040
	goto Y
K:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	Fn2647(m, b+736, b+288, 69360, 1467296)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	cn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	Fn1722(m, b+784, b+272, b+256, b+240, b+224)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto j
m:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	Fn2647(m, b+752, b+176, 69360, 1081304)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	cf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	Fn1722(m, b+768, b+160, b+144, b+128, b+112)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto k
L:
	if au == 0 {
		goto d
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	bh = Fn2522(m, b+192)
	a = m.M
	if bh == 0 {
		goto d
	}
	goto m
D:
	bp = Fn2538(m, X, W)
	a = m.M
	k = bp
	goto E
e:
	u = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
F:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ad:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ae:
	u = base.I64_extend_i32_u(ab) | -2212217395085312
	goto l
G:
	aC = 9221120237041090560
	goto H
q:
	bq = 0
	Z = Fn2516(m, bq, 4)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Z + br
	aD = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(f, float64(0))
	if uint64(aD) < 4294967296 {
		goto af
	}
	aa = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	ab = Z
	goto ae
af:
	aa = 1
	goto ag
I:
	aE = -2243003720663040
	goto J
B:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto C
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, ak, al, am, an, ao, ap, aq, ar, v, w, j, as, k, x int32
	var at, au, av, aw, ax, ay, y, az, z, aA, aB, A, aC, aD, aE, B int32
	var aF, aG, aH, C, D, aI, E, F, l, g, aJ, aK, aL, aM, h, aN int32
	var aO, i, G, H, I, c, aP, J, aQ, aR, e, aS, f, n, K, o int32
	var aT, aU, aV, p, q, r, aW, aX, L, N, aY, aZ, a0, O, a1, a2 int32
	var a3, a4 int32
	var d, a5, P, a6, a7, a8, a9, ba, bb, bc, Q, bd, be, bf, bg, R int64
	var bh, s, t, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, S, T int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, U int64
	var V, bI, W, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, X, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, Y int64
	var Z, aa, b5, b6, ab, ac, u, b7, ad, ae, af, b8, ag, b9, ah, ca float64
	var ai, cb, cc float64
	aj = m.G0
	b = aj - 4672
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+576)) < 131073 {
		goto b
	}
	Fn936(m, b+576)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a5&4294967167 != 67 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(P+-1) {
		goto i
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto d
	}
e:
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = a0 + l1
	cc = *(*float64)(unsafe.Add(a, uint32(O)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cc
	X = int64(*(*uint8)(unsafe.Add(a, uint32(O)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	bU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	Fn2647(m, b+544, b+64, 72432, 1100888)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	Fn2647(m, b+528, b+48, 72320, 1100960)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	Fn1715(m, b+2624, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 0 {
		goto j
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
k:
	m.G0 = b + 4672
	return
a:
	return
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	Fn2647(m, b+2624, b+416, 72920, 1099952)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b5
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	Fn2647(m, b+544, b+400, 72848, 1100024)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if 33030144 <= uint32(b+2624) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+2624)) < 131073 {
		goto f
	}
	Fn936(m, b+2624)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	ab = float64(0)
	ar = Fn2628(m, b+384, 72928, 4)
	a = m.M
	if ar == 0 {
		goto l
	}
	u = ab
	j = 195
g:
	as = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	x = k + l1
	b7 = *(*float64)(unsafe.Add(a, uint32(x)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b7
	R = int64(*(*uint8)(unsafe.Add(a, uint32(x)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn2647(m, b+512, b+352, 72432, 1100096)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	Fn2647(m, b+528, b+336, 72320, 1100168)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	Fn2647(m, b+464, b+320, 72920, 1100240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bm&4294967167 != 67 {
		goto h
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	Fn2647(m, b+496, b+304, 72920, 1100312)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	ax = Fn2628(m, b+288, 73048, 6)
	a = m.M
	if ax != 0 {
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	Fn2647(m, b+464, b+272, 72920, 1100384)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	ad = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ad
	y = base.I32_wrap_i64(S)
	ae = ad
m:
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	Fn2647(m, b+464, b+256, 72936, 1100456)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	af = float64(0)
	z = 0
	bv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bv&4294967167 != 67 {
		A = z
		ag = af
		goto n
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	Fn2647(m, b+464, b+240, 72936, 1100528)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	A = aB
	ag = b8
n:
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	Fn2647(m, b+464, b+224, 73064, 1100600)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bA&4294967167 != 67 {
		B = z
		ah = af
		goto o
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	Fn2647(m, b+464, b+208, 73064, 1100672)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	B = aE
	ah = b9
o:
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	Fn2647(m, b+464, b+192, 72952, 1100744)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bF&4294967167 == 67 {
		goto p
	}
	C = 0
	ai = float64(0)
q:
	D = b + 480
	aI = 5
	E = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[6]))))
	l = E * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	if uint32(aJ) <= uint32(g) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = g + F
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	aL = 7
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(g)>>4)))) = uint8(aL)
	h = g
s:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(h)
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aO + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aI)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	G = h + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto t
	}
	I = H
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	cb = *(*float64)(unsafe.Add(a, uint32(b)+480))
	c = k + base.I32_trunc_sat_f64_u(cb)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ag
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ai
	aP = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aP)
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	if J != 0 {
		goto v
	}
	aQ = 0
	aR = m.G0
	e = aR - 32
	m.G0 = e
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[27])))
	n = Fn2607(m, f, f)
	a = m.M
	K = f << 3
	if K == aQ {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, uint32(o+n)+4))
	base.MemoryCopy(m, o+aT, o+73416, K)
w:
	if f < 1 {
		goto x
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	p = 73416
	q = aU
	r = aV
y:
	U = *(*int64)(unsafe.Add(a, uint32(r+p)))
	if U&-8796093022208 != -1618481116086272 {
		L = r
		goto z
	}
	aW = Fn2616(m, base.I32_wrap_i64(U))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aW)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	bI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	Fn2613(m, n, q, e)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	L = aX
z:
	N = q + 1
	if f != N {
		p = p + 8
		q = N
		r = L
		goto y
	}
x:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(n)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	Fn1489(m, b+464, b+160, 1055384, b+144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
A:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	Fn1722(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
i:
	if P == 0 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	am = Fn2522(m, b+432)
	a = m.M
	if am == 0 {
		goto e
	}
	goto d
l:
	if Q&4294967167 != 67 {
		u = ab
		j = 0
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	v = Fn2628(m, b+368, 72864, 15)
	a = m.M
	if v != 0 {
		goto B
	}
	w = -61
C:
	if v != 0 {
		goto D
	}
	ac = float64(0)
E:
	u = ac
	j = w
	goto g
B:
	w = base.I32_wrap_i64(Q)
	goto C
D:
	ac = b6
	goto E
h:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	y = as
	ae = float64(0)
	goto m
p:
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	Fn2647(m, b+464, b+176, 72952, 1100816)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+464))
	C = aH
	ai = ca
	goto q
r:
	aM = Fn2538(m, F, 7)
	a = m.M
	h = aM
	goto s
t:
	I = G
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(J)
	goto A
j:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto k
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, aM, b, I, c, J, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, s, t, u, aZ, a0, K, v, g, a1, a2, a3, L, N, a4 int32
	var a5, O, w, x, j, P, a6, a7, Q, a8, R, a9, S, T, h, U int32
	var ba, bb, bc, bd, be, bf, bg, bh, d, bi, V, W, y, k, bj, bk int32
	var bl, bm, i, X, bn, l, Y, bo, Z, bp, z, aa, ab, bq, br, ac int32
	var ad, bs, ae, bt, A, af, ag, bu, ah, bv, bw, bx, by, B, C, D int32
	var bz, ai, aj, E, ak, al, bA, F, bB, bC int32
	var n, bD, bE, bF, bG, bH, bI, bJ, bK, am, an, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, ao, bT, bU, ap, aq, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, o, b7, b8, b9, ca, ar, as, p, cb, cc, at, au int64
	var av, aw, cd, ce, cf, cg, ch, ci, cj, ck, ax, ay, az, aA, aB, q int64
	var aC, cl, cm, aD, aE, aF, aG, aH, r, aI, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, aJ, aK, cD, G, aL, e, f, cE float64
	_, _, _, _, _ = a3, a5, a6, bb, be
	H = 0
	aM = m.G0
	b = aM - 2768
	m.G0 = b
	I = -1
	c = H
	J = H
u:
	if I == 1 {
		h = c
		U = J
		goto g
	}
	if 33030144 <= uint32(b+688) {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+688)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	Fn936(m, b+688)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	Fn326(m, b+672, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aQ != 0 {
		goto i
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cA) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
v:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	Fn2647(m, b+656, b+392, 87960, 1273688)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aS != 7 {
		goto w
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto c
	}
w:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = am
	an = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	Fn1716(m, b+624, b+376, b+360)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aU != 7 {
		goto j
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cC) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 0
x:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(ao+-1) {
		goto y
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto k
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	Fn1726(m, b+640, b+232, b+216)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = a0 + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2800)))
	G = *(*float64)(unsafe.Add(a, uint32(K)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2744)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = base.I64_extend_i32_u(v) & 255
	g = b + 664
	if 1 < uint32((v+-1)&255) {
		goto z
	}
	aL = float64(0)
	if base.F64_gt(G, aL)|base.F64_lt(G, aL) == 1 {
		goto l
	}
	d = g
d:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	bi = 2
	V = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[6]))))
	y = V * 12
	k = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	if uint32(bj) <= uint32(k) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7]))) = k + W
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(k)>>4)))) = uint8(bl)
	i = k
B:
	X = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	l = bn + i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	cj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	Y = b + 88
	e = *(*float64)(unsafe.Add(a, uint32(Y)))
	ax = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	ay = ax + -1
	if 3 < uint64(ay) {
		goto e
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	az = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(az) {
		goto D
	}
	aA = az
E:
	q = aA
m:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = br + i
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	if q == 0 {
		goto F
	}
	aC = q
G:
	*(*int64)(unsafe.Add(a, uint32(ac+bq)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	ad = b + 72
	f = *(*float64)(unsafe.Add(a, uint32(ad)))
	aD = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto f
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto H
	}
	aF = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aF) {
		goto I
	}
	aG = aF
J:
	r = aG
n:
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = bu + i
	*(*int32)(unsafe.Add(a, uint32(ah))) = 2
	if r == 0 {
		goto K
	}
	aI = r
L:
	*(*int64)(unsafe.Add(a, uint32(ah+8)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(i)
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	Fn2536(m, 42, 67584)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2768
	return
O:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto b
a:
	bz = int32(m.ExcTag)
	cx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bz == 0 {
		goto P
	}
	m.ExcPending = 1
Q:
	return
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	cn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	Fn1564(m, b+416, b+56, 87960, b+40, 1273760, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if by == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	cr = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	B = b + 24
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto o
	}
	if C&2147483519 == 67 {
		goto o
	}
	cE = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cE) != 0) != 0 {
		D = B
		goto R
	}
o:
	D = b + 8
R:
	cv = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	goto b
g:
	if U != 0 {
		goto S
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = h
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	Fn1726(m, b+464, b+136, b+120)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bc + -1
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	Fn680(m, b+432, l1, b+104)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = h
	goto d
i:
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	Fn681(m, b+576, l1, b+344, b+328)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto x
k:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	bV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	Fn1716(m, b+560, b+296, b+280)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	s = b + 264
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto p
	}
	if t&2147483519 == 67 {
		goto p
	}
	cD = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cD) != 0) != 0 {
		u = s
		goto U
	}
p:
	u = b + 248
U:
	b3 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto b
y:
	if ao == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	bT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bU
	aW = Fn2522(m, b+312)
	a = m.M
	if aW == 0 {
		goto c
	}
	goto k
T:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto b
l:
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	Fn680(m, b+496, l1, b+184)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = L + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = N
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if L < a4 {
		R = N
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	a5 = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	if O <= w {
		P = w
		goto V
	}
	x = w
W:
	if x != 0 {
		goto X
	}
	j = 8
Y:
	if j < O {
		x = j
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = j
	P = j
V:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = Fn932(m, a7, P*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = Q
	if Q != 0 {
		goto Z
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if v&255 == 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ca
	a1 = Fn2522(m, b+200)
	a = m.M
	if a1 == 0 {
		d = g
		goto d
	}
	goto l
q:
	a9 = *(*int32)(unsafe.Add(a, _consts[13]))
	S = a9 + R*164 + -164
	T = b + 412
	if T == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	h = g
	U = 0
	goto g
Z:
	a8 = *(*int32)(unsafe.Add(a, _consts[11]))
	R = a8
	goto q
X:
	j = x << 1
	goto Y
aa:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bf + -1
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	cd = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn680(m, b+432, l1, b+168)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = h
	cf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	Fn2534(m, b+152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto N
A:
	bm = Fn2538(m, W, 72)
	a = m.M
	i = bm
	goto B
e:
	q = ax<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
C:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
ab:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ac:
	q = base.I64_extend_i32_u(ab) | -2212217395085312
	goto m
D:
	aA = 9221120237041090560
	goto E
r:
	bo = 0
	Z = Fn2516(m, bo, 4)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Z + bp
	aB = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aB) < 4294967296 {
		goto ad
	}
	aa = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aa
	ab = Z
	goto ac
ad:
	aa = 1
	goto ae
F:
	aC = -2243003720663040
	goto G
f:
	r = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
H:
	if base.F64_ge(f, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
af:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	ag = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ag:
	r = base.I64_extend_i32_u(ag) | -2212217395085312
	goto n
I:
	aG = 9221120237041090560
	goto J
s:
	bs = 0
	ae = Fn2516(m, bs, 4)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ae + bt
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(f, float64(0))
	if uint64(aH) < 4294967296 {
		goto ah
	}
	af = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = af
	ag = ae
	goto ag
ah:
	af = 1
	goto ai
K:
	aI = -2243003720663040
	goto L
P:
	ai = int32(cx)
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = b + 412
	al = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if al == 0 {
		goto t
	}
	if ak == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if bA == ak {
		goto aj
	}
	F = 0
ak:
	if F != 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(b)+2764))
		I = F
		c = bB
		J = aj
		goto u
	}
	Fn21(m, E, aj)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	F = al
	goto ak
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ax, b, ay, az, aA, c, aB, aC, aD, aE, aF, aG, aH, aI, aJ, v int32
	var w, aK, x, y, aL, z, A, aM, aN, aO, aP, aQ, aR, B, C, D int32
	var aS, E, F, G, aT, aU, H, I, aV, J, K, L, aW, e, aX, aY int32
	var d, N, aZ, a0, a1, a2, a3, O, a4, a5, P, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, n, Q, bf, bg, bh, bi, bj, R, bk, bl, S, bm int64
	var bn, T, bo, bp, U, bq, br, bs, bt, bu, bv, V, W, bw, bx, X int64
	var by, bz, bA, Y, bB, bC, Z, bD, bE, bF, aa, bG, bH, bI, bJ, bK int64
	var bL int64
	var bM, ab, ac, bN, bO, bP, ad, ae, af, bQ, f, ag, o, ah, ai, bR float64
	var g, aj, p, ak, al, bS, h, am, q, an, bT, j, ao, r, ap, k float64
	var aq, s, ar, as, bU, i, at, t, au, l, av, u, aw float64
	ax = m.G0
	b = ax - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+624)) < 131073 {
		goto e
	}
	Fn936(m, b+624)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aA + l1
	bM = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	Fn1722(m, b+544, b+416, b+400, b+384, b+368)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(O+-1) {
		goto g
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto c
	}
	e = l4
b:
	bK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	m.G0 = b + 2672
	return
a:
	return
h:
	Fn2536(m, 42, 67584)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2536(m, 42, 67584)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bN
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	Fn2647(m, b+512, b+336, 69816, 1277288)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aE != 7 {
		goto j
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto k
	}
j:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	Fn705(m, b+512, l1, b+320, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l2))) = be
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	bP = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn1722(m, b+560, b+272, b+256, b+240, b+224)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(R+-1) {
		goto l
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto d
	}
	e = l2
	goto b
g:
	if O == 0 {
		goto c
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	aC = Fn2522(m, b+352)
	a = m.M
	if aC == 0 {
		goto c
	}
	e = l4
	goto b
k:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	af = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = af
	if S == 1 {
		f = af
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	Fn1034(m, b+512, b+192)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = bQ
m:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	if w&106 == 0 {
		goto p
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	ai = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ai
	if T == 1 {
		g = ai
		goto q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	Fn1034(m, b+512, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	g = bR
q:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
s:
	if y&1073741824 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	al = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = al
	if U == 1 {
		h = al
		goto t
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	Fn1034(m, b+512, b+160)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	h = bS
t:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
v:
	if A&261930 != 0 {
		goto f
	}
p:
	aM = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2928)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(c)+2920)) = 4607182418800017408
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto i
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn1564(m, b+592, b+16, 87960, b, 1277360, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = b + 592
	goto b
d:
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2928)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(c)+2920)) = 4607182418800017408
	e = l2
	goto b
l:
	if R == 0 {
		goto d
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	aH = Fn2522(m, b+208)
	a = m.M
	if aH != 0 {
		e = l2
		goto b
	}
	goto d
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		v = 0
		goto w
	}
	ag = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ag)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto x
	}
	ah = o
y:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
w:
	w = v
	goto o
x:
	ah = base.F64_add(o, ag)
	goto y
f:
	Fn584(m, l2, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	bT = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bT
	if V == 0 {
		goto h
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	X = 4680788125209853952
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn1172(m, b+576, b+144, b+128, -1595575382)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if by == 1 {
		B = b + 576
		goto z
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	Fn1034(m, b+448, b+112)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	B = b + 448
z:
	j = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
B:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 1 {
		E = l2
		goto C
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	Fn1034(m, b+432, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = b + 432
C:
	k = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(G | D)
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	bF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	Fn1564(m, b+512, b+80, 88064, b+64, 1277432, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	as = *(*float64)(unsafe.Add(a, uint32(c)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = as
	if aa == 1 {
		i = as
		goto F
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn1034(m, b+512, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+512))
	i = bU
F:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
H:
	if Y == 1 {
		J = l2
		goto I
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	Fn1034(m, b+448, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	J = b + 448
I:
	l = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
K:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2608)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(c)+2600)) = base.F64_convert_i32_s(L | I)
	e = l3
	goto b
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		x = 0
		goto L
	}
	aj = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aj)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto M
	}
	ak = p
N:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
L:
	y = x
	goto s
M:
	ak = base.F64_add(p, aj)
	goto N
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto O
	}
	am = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), am)), h)
	if base.F64_lt(q, float64(0)) != 0 {
		goto P
	}
	an = q
Q:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
O:
	A = z
	goto v
P:
	an = base.F64_add(q, am)
	goto Q
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		C = 0
		goto R
	}
	ao = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ao)), j)
	if base.F64_lt(r, float64(0)) != 0 {
		goto S
	}
	ap = r
T:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
R:
	D = C
	goto B
S:
	ap = base.F64_add(r, ao)
	goto T
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		F = 0
		goto U
	}
	aq = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aq)), k)
	if base.F64_lt(s, float64(0)) != 0 {
		goto V
	}
	ar = s
W:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
U:
	G = F
	goto E
V:
	ar = base.F64_add(s, aq)
	goto W
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		H = 0
		goto X
	}
	at = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), at)), i)
	if base.F64_lt(t, float64(0)) != 0 {
		goto Y
	}
	au = t
Z:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
X:
	I = H
	goto H
Y:
	au = base.F64_add(t, at)
	goto Z
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		K = 0
		goto aa
	}
	av = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), av)), l)
	if base.F64_lt(u, float64(0)) != 0 {
		goto ab
	}
	aw = u
ac:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
aa:
	L = K
	goto K
ab:
	aw = base.F64_add(u, av)
	goto ac
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bn, b, bo, bp, bq, br, bs, bt, bu, R, bv, S, T, B, q, bw int32
	var bx, by, bz, r, bA, bB, s, U, V, W, t, d, bC, bD, X, bE int32
	var bF, i, bG, o, C, Y, D, bH, bI, bJ, E, F, G, bK, bL, Z int32
	var aa, bM, bN, j, bO, bP, bQ, bR, bS, bT, bU, ab, ac, ad, H, u int32
	var bV, bW, bX, k, l, ae, bY, af, bZ, I, ag, ah, b0, b1, ai, aj int32
	var b2, ak, b3, J, al, am, b4, an, b5, b6, b7, ao, ap, K, v, b8 int32
	var b9, ca, cb, n, aq, cc, w, ar, cd, as, ce, L, at, au, cf, cg int32
	var av, aw, ch, ax, ci, N, ay, az, cj, aA, ck, O, P, Q int32
	var c, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, p, aB, aC, cv, aD int64
	var cw, cx, cy, aE, aF, cz, cA, aG, cB, cC, aH, cD, cE, cF, cG, aI int64
	var aJ, aK, aL, aM, cH, cI, cJ, cK, cL, cM, cN, cO, cP, aN, aO, aP int64
	var aQ, aR, aS, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aT, cZ, c0, aU int64
	var aV, aW, aX, aY, x, aZ, c1, c2, a0, a1, a2, a3, a4, y, a5, a6 int64
	var a7, a8, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, a9, ba, bb int64
	var bc, bd, z, be, de, df, bf, bg, bh, bi, bj, A, bk, dg, dh, di int64
	var dj, dk, dl, dm, dn int64
	var do, dp, bl, bm, dq, dr, ds, dt, e, f, g, h, du float64
	bn = m.G0
	b = bn - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bo-(b+848)) < 131073 {
		goto f
	}
	Fn936(m, b+848)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
f:
	c = 0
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
	Fn682(m, b+832, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cm
	br = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if br == 0 {
		goto r
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cq
	Fn1564(m, b+800, b+544, 88808, b+528, 1269656, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bt == 0 {
		goto s
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cu
	Fn1564(m, b+784, b+512, 87960, b+496, 1269728, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = b + 816
	bv = 5
	S = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[6]))))
	B = S * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	if uint32(bw) <= uint32(q) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = q + T
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	by = 7
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(q)>>4)))) = uint8(by)
	r = q
u:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(r)
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	s = bB + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bv)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bA)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	U = r + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto v
	}
	W = V
w:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = t + base.I32_trunc_sat_f64_u(do)
	bC = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = 117901057
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = p
	bD = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bD)
	X = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	if X != 0 {
		goto x
	}
	bE = 0
	bF = m.G0
	i = bF - 32
	m.G0 = i
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[31])))
	C = Fn2607(m, o, o)
	a = m.M
	Y = o << 3
	if Y == bE {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+bH, D+100512, Y)
y:
	if o < 1 {
		goto z
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	E = 100512
	F = bI
	G = bJ
A:
	aB = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if aB&-8796093022208 != -1618481116086272 {
		Z = G
		goto B
	}
	bK = Fn2616(m, base.I32_wrap_i64(aB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(bK)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aC
	cv = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = cv
	Fn2613(m, C, F, i)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bL
B:
	aa = F + 1
	if o != aa {
		E = E + 8
		F = aa
		G = Z
		goto A
	}
z:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(C)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	cw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cy
	Fn1489(m, b+672, b+480, 1065104, b+464)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
C:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aF
	cz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	Fn1564(m, b+672, b+448, 88840, b+432, 1269800, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	j = t + l1
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(j)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aG
	dp = *(*float64)(unsafe.Add(a, uint32(j)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dp
	if aG != 6 {
		goto D
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cC
	Fn1540(m, b+656, b+304)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(aH+-1) {
		goto E
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto g
	}
h:
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cY
	dt = *(*float64)(unsafe.Add(a, uint32(j)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dt
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ac = 72
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[6]))))
	H = ab * 12
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	if uint32(bV) <= uint32(u) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7]))) = u + ad
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(u)>>4)))) = uint8(ac)
	k = u
G:
	l = t + k
	aT = 3
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	ae = b + 160
	e = *(*float64)(unsafe.Add(a, uint32(ae)))
	aU = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	aV = aU + -1
	if uint64(aT) < uint64(aV) {
		goto b
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto H
	}
	aW = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aW) {
		goto I
	}
	aX = aW
J:
	x = aX
i:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = b1 + k
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	if x == 0 {
		goto K
	}
	aZ = x
L:
	*(*int64)(unsafe.Add(a, uint32(ai+b0)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = -2234207627640831
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	aj = b + 144
	f = *(*float64)(unsafe.Add(a, uint32(aj)))
	a0 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto c
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto M
	}
	a2 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(a2) {
		goto N
	}
	a3 = a2
O:
	y = a3
j:
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	an = b4 + k
	*(*int32)(unsafe.Add(a, uint32(an))) = 3
	if y == 0 {
		goto P
	}
	a5 = y
Q:
	*(*int64)(unsafe.Add(a, uint32(an+16)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(k)
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
	Fn1171(m, b+752, b+128, b+112, b+96)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
R:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c7
S:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = db
	Fn1564(m, b+672, b+80, 89176, b+64, 1065176, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = 2
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[6]))))
	K = ao * 12
	v = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	if uint32(b8) <= uint32(v) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7]))) = v + ap
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	ca = 72
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(v)>>4)))) = uint8(ca)
	n = v
U:
	aq = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	w = cc + n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	ar = b + 48
	g = *(*float64)(unsafe.Add(a, uint32(ar)))
	a9 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	ba = a9 + -1
	if 3 < uint64(ba) {
		goto d
	}
	switch base.I32_wrap_i64(ba) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto V
	}
	bb = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bb) {
		goto W
	}
	bc = bb
X:
	z = bc
k:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	av = cg + n
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	if z == 0 {
		goto Y
	}
	be = z
Z:
	*(*int64)(unsafe.Add(a, uint32(av+cf)+16)) = be
	de = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	aw = b + 32
	h = *(*float64)(unsafe.Add(a, uint32(aw)))
	bf = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto e
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aa
	}
	bh = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bh) {
		goto ab
	}
	bi = bh
ac:
	A = bi
l:
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = cj + n
	*(*int32)(unsafe.Add(a, uint32(aA))) = 2
	if A == 0 {
		goto ad
	}
	bk = A
ae:
	*(*int64)(unsafe.Add(a, uint32(aA+8)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(n)
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ck == 0 {
		goto af
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	O = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P < 6 {
		goto m
	}
	if P&2147483519 == 67 {
		goto m
	}
	du = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(du) != 0) != 0 {
		Q = O
		goto ag
	}
m:
	Q = b
ag:
	dk = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
ah:
	m.G0 = b + 2896
	return
a:
	return
s:
	Fn2536(m, 42, 67584)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2536(m, 42, 67584)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bz = Fn2538(m, T, 7)
	a = m.M
	r = bz
	goto u
v:
	W = U
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(X)
	goto C
D:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cP
	Fn2647(m, b+672, b+416, 69360, 1476368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dr
	aN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aN
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	ds = *(*float64)(unsafe.Add(a, uint32(j)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ds
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	aQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aQ
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aR
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	cT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	cU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cV
	Fn2475(m, b+672, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cX
	goto S
g:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cG
	Fn2647(m, b+736, b+272, 69360, 1269872)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	dq = *(*float64)(unsafe.Add(a, uint32(j)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dq
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aM
	cH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	cL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	cM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	Fn2475(m, b+752, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto R
E:
	if aH == 0 {
		goto h
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cE
	bO = Fn2522(m, b+288)
	a = m.M
	if bO == 0 {
		goto h
	}
	goto g
F:
	bX = Fn2538(m, ad, ac)
	a = m.M
	k = bX
	goto G
b:
	x = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
ai:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	ah = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aj:
	x = base.I64_extend_i32_u(ah) | -2212217395085312
	goto i
I:
	aX = 9221120237041090560
	goto J
n:
	bY = 0
	af = Fn2516(m, bY, 4)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	I = af + bZ
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(e, float64(0))
	if uint64(aY) < 4294967296 {
		goto ak
	}
	ag = 2
al:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ag
	ah = af
	goto aj
ak:
	ag = 1
	goto al
K:
	aZ = -2243003720663040
	goto L
c:
	y = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
M:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
am:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	am = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
an:
	y = base.I64_extend_i32_u(am) | -2212217395085312
	goto j
N:
	a3 = 9221120237041090560
	goto O
o:
	b2 = 0
	ak = Fn2516(m, b2, 4)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ak + b3
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(f, float64(0))
	if uint64(a4) < 4294967296 {
		goto ao
	}
	al = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = al
	am = ak
	goto an
ao:
	al = 1
	goto ap
P:
	a5 = -2243003720663040
	goto Q
T:
	cb = Fn2538(m, ap, 72)
	a = m.M
	n = cb
	goto U
d:
	z = a9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
V:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
aq:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ar:
	z = base.I64_extend_i32_u(au) | -2212217395085312
	goto k
W:
	bc = 9221120237041090560
	goto X
p:
	cd = 0
	as = Fn2516(m, cd, 4)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	L = as + ce
	bd = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(g, float64(0))
	if uint64(bd) < 4294967296 {
		goto as
	}
	at = 2
at:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	au = as
	goto ar
as:
	at = 1
	goto at
Y:
	be = -2243003720663040
	goto Z
e:
	A = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
aa:
	if base.F64_ge(h, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
av:
	A = base.I64_extend_i32_u(az) | -2212217395085312
	goto l
ab:
	bi = 9221120237041090560
	goto ac
q:
	ch = 0
	ax = Fn2516(m, ch, 4)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	N = ax + ci
	bj = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(h, float64(0))
	if uint64(bj) < 4294967296 {
		goto aw
	}
	ay = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ay
	az = ax
	goto av
aw:
	ay = 1
	goto ax
ad:
	bk = -2243003720663040
	goto ae
af:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto ah
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, u, v, q, n, ag, ah, ai, aj, d, ak, w, al int32
	var x, am, an, ao, i, ap, aq, ar, as, at, y, au, z, A, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, B, aG, C, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, D, aQ, E, aR, aS, j, g, aT, e, F, G int32
	var aU, o, aV, aW, aX, aY, aZ, a0, k, h, a1, f, H, I, a2, p int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var c, bd, be, bf, bg, bh, bi, r, bj, bk, bl, bm, l, J, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, K, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, L, bK, bL, bM, s, N, bN, bO, O, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, P, b2, b3, b4 int64
	var b5, b6, b7, Q, R, S, t, T, b8, b9, ca, cb, cc, cd, ce, U int64
	var V, cf, cg, ch, ci, cj, ck, W, X, cl, cm, Y int64
	var cn, Z, aa, co, cp, cq, cr, cs, ct, ab, ac, cu, cv, cw, cx float64
	_ = ay
	ad = m.G0
	b = ad - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+704)) < 131073 {
		goto g
	}
	Fn936(m, b+704)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	c = 0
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[6]))))
	q = u * 12
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if uint32(ag) <= uint32(n) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = n + v
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = 37
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(n)>>4)))) = uint8(ai)
	d = n
l:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ak+d))) = l1
	w = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	x = al + d + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(w)
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(am+d)+4)) = 1
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = be
	Fn2647(m, b+672, b+496, 82376, 1186712)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	i = d + ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	Fn377(m, b+688, ap, b+480)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ar != 7 {
		goto m
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cn) == 0 {
		goto b
	}
m:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	Fn771(m, b+656, b+464)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = Z
	r = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	at = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	if y == at {
		goto c
	}
	if uint32(d) < uint32(y) {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	z = int32(uint32(d) >> 5)
	A = au + z&134217472 + z&224
	bj = *(*int64)(unsafe.Add(a, uint32(A)))
	bk = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bk^-1) == 0 {
		goto c
	}
n:
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(d)>>9)))) = uint8(aw)
c:
	if r&4294967295 != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto b
	}
o:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	Fn2647(m, b+560, b+448, 87808, 1186784)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	aa = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ay = base.B2i32(l != 1)
	if l != 1 {
		goto h
	}
	if base.F64_ne(aa, float64(13)) != 0 {
		goto h
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	Fn772(m, b+688, b+432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aA != 7 {
		goto p
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(co) == 0 {
		goto b
	}
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto q
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	Fn1564(m, b+640, b+416, 96416, b+400, 1186856, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	Fn2647(m, b+560, b+384, 97048, 1187144)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	B = Fn2516(m, aE, 6)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	C = B + aG
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 857
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(B)
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	Fn776(m, b+560, aH, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2752
	return
a:
	return
k:
	aj = Fn2538(m, v, 37)
	a = m.M
	d = aj
	goto l
r:
	Fn2536(m, 42, 67584)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ba == 0 {
		goto r
	}
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	Fn1564(m, b+560, b+16, 96416, b, 1188080, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto d
s:
	Fn2536(m, 42, 67584)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2536(m, 42, 67584)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2536(m, 42, 67584)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l != 1 {
		goto i
	}
	if base.F64_ne(aa, float64(31)) != 0 {
		goto i
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	Fn773(m, b+688, b+336)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aK != 7 {
		goto u
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		goto b
	}
u:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL == 0 {
		goto t
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	Fn1564(m, b+640, b+320, 96416, b+304, 1187360, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	Fn2647(m, b+560, b+288, 97048, 1187432)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	D = Fn2516(m, aO, 6)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + aQ
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 858
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(D)
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	Fn776(m, b+560, aR, b+272, b+256)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
i:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	N = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	bN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	j = b + 240
	g = b + 224
	aT = m.G0
	e = aT - 32
	m.G0 = e
	O = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if O != s {
		goto v
	}
	bP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cq = *(*float64)(unsafe.Add(a, uint32(j)))
	cr = *(*float64)(unsafe.Add(a, uint32(g)))
	o = base.B2i32(bP == 1) & base.F64_eq(cq, cr)
e:
	m.G0 = e + 32
	if o == 0 {
		goto b
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	Fn2647(m, b+640, b+208, 87880, 1187504)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	Fn2647(m, b+624, b+192, 69816, 1187576)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bZ
	Fn2647(m, b+608, b+176, 87960, 1187648)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	Fn2647(m, b+592, b+160, 94096, 1187720)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(P+-1) {
		goto w
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto j
	}
	goto b
v:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = base.I32_wrap_i64(O)
	if G&-129 != 67 {
		goto x
	}
	if F&-129 == 67 {
		bQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bQ
		bR = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bR
		bS = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bT
		aU = Fn2629(m, e+16, e)
		a = m.M
		o = aU
		goto e
	}
x:
	if G != F {
		o = 0
		goto e
	}
	cs = *(*float64)(unsafe.Add(a, uint32(j)))
	ct = *(*float64)(unsafe.Add(a, uint32(g)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(cs) == base.I32_trunc_sat_f64_u(ct))
	goto e
j:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	Fn2647(m, b+560, b+128, 87808, 1187792)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	S = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	k = b + 112
	h = b + 96
	a1 = m.G0
	f = a1 - 32
	m.G0 = f
	T = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if T != t {
		goto y
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cu = *(*float64)(unsafe.Add(a, uint32(k)))
	cv = *(*float64)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(b8 == 1) & base.F64_eq(cu, cv)
f:
	m.G0 = f + 32
	if p == 0 {
		goto z
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	Fn2647(m, b+560, b+80, 87880, 1187864)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn2647(m, b+576, b+64, 72712, 1187936)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cg
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if a5 == 0 {
		goto s
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	Fn1564(m, b+560, b+48, 96416, b+32, 1188008, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto d
w:
	if P == 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	aZ = Fn2522(m, b+144)
	a = m.M
	if aZ == 0 {
		goto b
	}
	goto j
z:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 0
	goto A
y:
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = base.I32_wrap_i64(T)
	if I&-129 != 67 {
		goto B
	}
	if H&-129 == 67 {
		b9 = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = b9
		ca = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = ca
		cb = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(f))) = cb
		cc = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cc
		a2 = Fn2629(m, f+16, f)
		a = m.M
		p = a2
		goto f
	}
B:
	if I != H {
		p = 0
		goto f
	}
	cw = *(*float64)(unsafe.Add(a, uint32(k)))
	cx = *(*float64)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(base.I32_trunc_sat_f64_u(cw) == base.I32_trunc_sat_f64_u(cx))
	goto f
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var az, b, C, j, aA, aB, D, E, F, aC, aD, G, k, l, f, H int32
	var aE, aF, I, aG, J, aH, K, L, N, n, aI, O, aJ, aK, P, o int32
	var p, g, Q, aL, aM, R, aN, S, aO, T, U, V, aP, q, W, aQ int32
	var X, aR, aS, Y, aT, Z, aU, e, aa, aV, aW, ab, aX, ac, ad, aY int32
	var aZ, a0, a1, a2, a3, r, s, t, ae, h, af, a4, a5, ag, ah, i int32
	var ai, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var u, v, w, bl, aj, ak, x, al, am, bm, y, bn int32
	var c, an, d, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, z, bC, bD, bE, bF, ao, bG, bH, bI, bJ, bK, bL, ap, aq, bM int64
	var bN, ar, as, at, au, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, av, b4, b5, b6, b7, b8, b9, ca, cb, cc, aw int64
	var cd, ce int64
	var A, ax, B, ay, cf float64
	_, _, _, _, _, _, _, _, _ = aD, aE, aI, aK, aL, a0, a2, a8, bg
	az = m.G0
	b = az - 2688
	m.G0 = b
	C = -1
	j = 0
q:
	switch C + -1 {
	case 0:
		N = j
		goto h
	case 1:
		V = j
		goto i
	default:
	}
	if 33030144 <= uint32(b+608) {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+608)) < 131073 {
		goto j
	}
	Fn936(m, b+608)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = D
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = E + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	if E < aC {
		J = F
		goto k
	}
	aD = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	if G <= k {
		H = k
		goto r
	}
	l = k
s:
	if l != 0 {
		goto t
	}
	f = 8
u:
	if f < G {
		l = f
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = f
	H = f
r:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	I = Fn932(m, aF, H*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = I
	if I != 0 {
		goto v
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 2688
	return
w:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto d
x:
	if av == 0 {
		goto y
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	goto d
a:
	bl = int32(m.ExcTag)
	ca = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bl == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
g:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if bi != 1 {
		goto B
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	Fn2534(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
b:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	Fn2647(m, b+568, b+288, 88024, 1134008)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	as = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	bO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	Fn808(m, b+504, ba, b+272, b+256, b+240, b+224)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bc != 0 {
		goto C
	}
	Fn2536(m, 42, 67584)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
D:
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = n + -1
	ap = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 1
	goto g
i:
	if V != 0 {
		goto E
	}
	aP = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	W = q + l1
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	X = q + aQ
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+2480)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(X)+2472)) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = Fn2516(m, aP, 6)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = Y + aT
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS + 366
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = base.F64_convert_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	Fn407(m, b+552, b+144, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 37
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(e)
	aa = q + e
	aV = 7
	*(*uint8)(unsafe.Add(a, uint32(aa)+2496)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(aa)+2488)) = 0
	aW = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if ab == aW {
		goto l
	}
	if uint32(e) < uint32(ab) {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = int32(uint32(e) >> 5)
	ad = aX + ac&134217472 + ac&224
	bx = *(*int64)(unsafe.Add(a, uint32(ad)))
	by = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(by^-1) == 0 {
		goto l
	}
F:
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(e)>>9)))) = uint8(aZ)
l:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = a1 + -2
	bz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 2
	goto g
h:
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if N != 0 {
		goto D
	}
	aI = 0
	O = n + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = O
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	if n < aJ {
		S = O
		goto m
	}
	aK = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	if P <= o {
		Q = o
		goto G
	}
	p = o
H:
	if p != 0 {
		goto I
	}
	g = 8
J:
	if g < P {
		p = g
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = g
	Q = g
G:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	R = Fn932(m, aM, Q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = R
	if R != 0 {
		goto K
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	K = aH + J*164 + -164
	L = b + 388
	if L == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = 0
	goto h
v:
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	J = aG
	goto k
t:
	f = l << 1
	goto u
L:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aO = *(*int32)(unsafe.Add(a, _consts[13]))
	T = aO + S*164 + -164
	U = b + 388
	if U == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	V = 0
	goto i
K:
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	S = aN
	goto m
I:
	g = p << 1
	goto J
M:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = a3 + -1
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + l1
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 37
	bB = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	z = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	ae = r + t
	A = *(*float64)(unsafe.Add(a, uint32(ae)+2440))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = A
	ax = *(*float64)(unsafe.Add(a, _consts[28]))
	if z != 1 {
		goto N
	}
	if h != 1 {
		goto e
	}
	if base.F64_ne(ax, A) != 0 {
		goto e
	}
c:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	Fn2534(m, b+304)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto f
n:
	ah = r + ag
	B = *(*float64)(unsafe.Add(a, uint32(ah)+2456))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2464)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = B
	ay = *(*float64)(unsafe.Add(a, uint32(b)+520))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	if ao != 1 {
		goto O
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(ay, B) != 0 {
		goto b
	}
	goto c
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = a5
	goto n
N:
	af = base.I32_wrap_i64(z)
	if af&-129 != 67 {
		goto P
	}
	if h&127 == 67 {
		goto Q
	}
P:
	if af != h {
		ag = t
		goto n
	}
	if base.I32_trunc_sat_f64_u(ax) != base.I32_trunc_sat_f64_u(A) {
		goto e
	}
	goto c
Q:
	bC = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	a4 = Fn2629(m, b+368, b+352)
	a = m.M
	if a4 != 0 {
		goto c
	}
	goto e
O:
	ai = base.I32_wrap_i64(ao)
	if ai&-129 != 67 {
		goto R
	}
	if i&127 == 67 {
		goto S
	}
R:
	if ai != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ay) == base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	goto b
S:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	a6 = Fn2629(m, b+336, b+320)
	a = m.M
	if a6 == 0 {
		goto b
	}
	goto c
C:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bV
	Fn1564(m, b+424, b+208, 88064, b+192, 1134080, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	Fn1564(m, b+408, b+176, 4488, b+160, 1134152, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bh + -1
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 2
	goto g
B:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+604))
	av = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bk != 2 {
		goto x
	}
	if av == 0 {
		goto w
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	u = b + 32
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto o
	}
	if v&2147483519 == 67 {
		goto o
	}
	cf = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cf) != 0) != 0 {
		w = u
		goto T
	}
o:
	w = b + 16
T:
	b8 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto d
z:
	aj = int32(ca)
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = b + 388
	am = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if am == 0 {
		goto p
	}
	if al == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if bm == al {
		goto U
	}
	y = 0
V:
	if y != 0 {
		goto W
	}
	Fn21(m, x, ak)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	C = y
	j = ak
	goto q
p:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	y = am
	goto V
y:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto d
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, T, n, g, U, V, c, o, j, W int32
	var X, Y, p, h, Z, d, aa, ab, ac, q, ad, ae, af, r, ag, ah int32
	var ai, s, aj, ak, al, am, an, t, ao, ap, aq, ar, as, at, au, av int32
	var aw int32
	var e, ax, ay, u, az, aA, v, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, w, f, x, y, aL, aM, aN, z, aO, aP, A, B, aQ, aR, C int64
	var D, aS, aT, E, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, F, a4 int64
	var a5, G, a6, a7, i, H, I, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, k, l, bs, bt, bu int64
	var bv, bw, bx, J int64
	var K, L, by, bz, bA, bB float64
	N = m.G0
	b = N - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+736)) < 131073 {
		goto g
	}
	Fn936(m, b+736)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	Fn640(m, b+656, l1, b+528)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(u+-1) {
		goto l
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+656))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto h
	}
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2784
	return
a:
	return
h:
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if v != 7 {
		goto i
	}
	by = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(by) != 0 {
		goto i
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn2647(m, b+704, b+48, 93376, 1183400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	Fn1715(m, b+640, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
l:
	if u == 0 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	R = Fn2522(m, b+512)
	a = m.M
	if R == 0 {
		goto d
	}
	goto h
i:
	n = base.I32_wrap_i64(v)
	switch n {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 33:
		goto s
	case 67:
		goto j
	default:
	}
	if n == 195 {
		goto j
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4665148671816368128
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if h|128 != 195 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+720))
	d = Z + base.I32_trunc_sat_f64_u(bB)
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aa + -6 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
	}
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	Fn2647(m, b+640, b+128, 86224, 1183616)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	Fn1722(m, b+640, b+112, b+96, b+80, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4642648265865560064
	goto c
s:
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	g = b + 720
	U = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*float64)(unsafe.Add(a, uint32(b+496)))
	j = o + base.I32_trunc_sat_f64_u(bz)
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W == U {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X != 0 {
		goto y
	}
x:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
e:
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	p = base.I32_wrap_i64(y)
	if p == 33 {
		goto z
	}
	if p != 6 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
k:
	m.G0 = c + 48
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4679409337628622848
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4665131079630323712
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4657900691166068736
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4679408238116995072
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4658340495817179136
	goto c
y:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(o+Y)))
	if f == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2517(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
A:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto k
z:
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	bA = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bA))
	goto k
u:
	if h != 195 {
		goto B
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	t = am
C:
	if t != 98 {
		goto b
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	G = 4679408238116995072
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	ao = Fn2629(m, b+480, b+464)
	a = m.M
	if ao == 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	Fn1732(m, b+704, b+448)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	H = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	Fn1742(m, b+672, b+432, b+416, b+400)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	ar = Fn2628(m, b+384, 96760, 5)
	a = m.M
	if ar != 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	as = Fn2628(m, b+368, 96776, 5)
	a = m.M
	if as != 0 {
		goto b
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	Fn2647(m, b+688, b+352, 93376, 1183544)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	Fn1715(m, b+640, b+336, b+320, b+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
f:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	Fn2647(m, b+688, b+192, 93376, 1183472)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	Fn1715(m, b+640, b+176, b+160, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
t:
	if h != 195 {
		goto D
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	s = ah
E:
	if s != 115 {
		goto b
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	E = 4679409337628622848
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	aj = Fn2629(m, b+288, b+272)
	a = m.M
	if aj == 0 {
		goto b
	}
	goto f
v:
	if h != 195 {
		goto F
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	r = ae
G:
	if r != 102 {
		goto b
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	C = 4665131079630323712
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	ag = Fn2629(m, b+256, b+240)
	a = m.M
	if ag != 0 {
		goto f
	}
	goto b
w:
	if h != 195 {
		goto H
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	q = ab
I:
	if q != 117 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	A = 4657900691166068736
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	ad = Fn2629(m, b+224, b+208)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto f
H:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	q = ac
	goto I
F:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	r = af
	goto G
D:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = ai
	goto E
B:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	t = an
	goto C
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var p, ai, b, z, g, h, A, aj, ak, al, B, C, am, an, D, q int32
	var r, k, E, ao, ap, F, aq, G, ar, H, I, J, as, at, au, K int32
	var i, f, av, aw, L, s, c, N, t, O, d, ax, ay, az, aA, aB int32
	var aC, P, aD, aE, aF, aG, aH, aI, aJ, aK, Q, R, u, S, T, aL int32
	var v, aM, aN, aO int32
	var e, aP, aQ, U, aR, aS, aT, aU, aV, V, aW, aX, aY, l, w, aZ int64
	var a0, W, a1, a2, a3, a4, a5, X, Y, a6, a7, Z, a8, n, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, o, aa, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, ab int64
	var by, bz, ac, j, ad, x, ae, af, y, ag, ah float64
	_, _, _, _, _ = al, an, ao, aE, aG
	p = 0
	ai = m.G0
	b = ai - 2624
	m.G0 = b
	z = -1
	g = p
	h = p
	A = p
j:
	if z == 1 {
		J = A
		goto d
	}
	if 33030144 <= uint32(b+560) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+560)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = h
	Fn936(m, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	al = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = C
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	if B < am {
		G = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = h
	an = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	if D <= q {
		E = q
		goto k
	}
	r = q
l:
	if r != 0 {
		goto m
	}
	k = 8
n:
	if k < D {
		r = k
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = k
	E = k
k:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	F = Fn932(m, ap, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = F
	if F != 0 {
		goto o
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2624
	return
g:
	goto p
a:
	aK = int32(m.ExcTag)
	bx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
d:
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = h
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	Fn2647(m, b+528, b+216, 87984, 1199096)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	if base.I32_wrap_i64(U) != 7 {
		goto t
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = h
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	Fn2647(m, b+496, b+200, 89000, 1199168)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
v:
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	if base.I32_wrap_i64(V) != 7 {
		goto w
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = g
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn2647(m, b+432, b+184, 4208, 1199240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	ac = *(*float64)(unsafe.Add(a, uint32(b)+480))
	K = base.I32_wrap_i64(l)
	i = g
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = i
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn2647(m, b+416, b+168, 87808, 1199312)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	if W != 1 {
		goto x
	}
	L = b + 528
y:
	j = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	c = i
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
A:
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
	d = f
C:
	if base.F64_ne(l2, base.F64_convert_i32_s(O&N)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	Fn2647(m, b+384, b+136, 88912, 1199384)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = c
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn2647(m, b+368, b+120, 88936, 1199456)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	Fn1726(m, b+512, b+104, b+88)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if Z&4294967295 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = d
	Fn2536(m, 42, 67584)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	H = ar + G*164 + -164
	I = b + 300
	if I == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = 0
	goto d
o:
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	G = aq
	goto f
m:
	k = r << 1
	goto n
E:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = g
	bn = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	Fn2647(m, b+496, b+280, 4488, 1199672)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = g
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	Fn763(m, b+304, l1, b+264, b+248, b+232)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
u:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 0
	goto v
c:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aF + -1
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = f
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn1034(m, b+400, b+152)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = b + 400
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		s = 0
		goto F
	}
	ad = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ad)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto G
	}
	ae = x
H:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
F:
	c = s
	N = s
	goto A
G:
	ae = base.F64_add(x, ad)
	goto H
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		t = 0
		goto I
	}
	af = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), af)), l2)
	if base.F64_lt(y, float64(0)) != 0 {
		goto J
	}
	ag = y
K:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
I:
	O = t
	d = t
	goto C
J:
	ag = base.F64_add(y, af)
	goto K
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = c
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	Fn2647(m, b+320, b+40, 4208, 1199600)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	ah = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if o != 1 {
		goto L
	}
	if l != 1 {
		i = c
		f = d
		goto b
	}
	if base.F64_ne(ah, ac) != 0 {
		i = c
		f = d
		goto b
	}
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	Fn1564(m, b+336, b+72, 89112, b+56, 1199528, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	goto h
L:
	P = base.I32_wrap_i64(o)
	if P&-129 != 67 {
		goto M
	}
	if K&-129 == 67 {
		goto N
	}
M:
	if P != K {
		i = c
		f = d
		goto b
	}
	if base.I32_trunc_sat_f64_u(ah) != base.I32_trunc_sat_f64_u(ac) {
		i = c
		f = d
		goto b
	}
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = d
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	aD = Fn2629(m, b+24, b+8)
	a = m.M
	if aD == 0 {
		i = c
		f = d
		goto b
	}
	goto c
q:
	Q = int32(bx)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 300
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if T == 0 {
		goto i
	}
	if S == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if aL == S {
		goto O
	}
	v = 0
P:
	if v != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+2620))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+2616))
		z = v
		g = aM
		h = aN
		A = R
		goto j
	}
	Fn21(m, u, R)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	v = T
	goto P
}
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, s, t, af, ag, ah, ai, aj, u, v, ak, al, w, i, j int32
	var e, x, am, an, y, ao, z, ap, A, B, C, aq, ar, k, D, f int32
	var g, as, at, au, av, aw, ax, ay, az, E, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, h, aJ, aK, aL, F, G, l, H, I, aM, n, aN, aO int32
	var aP int32
	var c, aQ, aR, aS, aT, aU, aV, J, K, aW, aX, L, N, aY, aZ, O int64
	var o, a0, a1, a2, a3, P, a4, a5, Q, R, d, a6, p, S, a7, a8 int64
	var q, T, U, a9, ba, V, W, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, X, bD, bE, bF, bG, bH, Y, bI, bJ, bK, bL, bM, bN int64
	var Z int64
	var bO, aa, ab, bP, ac, bQ, r, ad, bR, bS float64
	_, _, _, _, _, _ = aj, al, am, as, aE, aO
	ae = m.G0
	b = ae - 2896
	m.G0 = b
	s = -1
	t = 0
l:
	if s == 1 {
		C = t
		goto c
	}
	if 33030144 <= uint32(b+848) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+848)) < 131073 {
		goto d
	}
	Fn936(m, b+848)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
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
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	Fn2647(m, b+816, b+440, 87880, 1237688)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	Fn2647(m, b+688, b+424, 88000, 1237760)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = v
	J = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	if u < ak {
		z = v
		goto e
	}
	al = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	if w <= i {
		x = i
		goto m
	}
	j = i
n:
	if j != 0 {
		goto o
	}
	e = 8
p:
	if e < w {
		j = e
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = e
	x = e
m:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	y = Fn932(m, an, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = y
	if y != 0 {
		goto q
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2896
	return
r:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aP + -1
	goto f
a:
	aL = int32(m.ExcTag)
	bN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
c:
	if C != 0 {
		goto u
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	Fn2647(m, b+672, b+344, 68472, 1237832)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	Fn2647(m, b+656, b+328, 97152, 1237904)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = O
	o = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+768))
	D = base.I32_trunc_sat_f64_u(bO)
	f = k + D
	g = base.I32_wrap_i64(o)
	as = base.B2i32(g != 72)
v:
	if g != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(at)
x:
	P = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(P+-1) {
		goto y
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto g
	}
h:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	Fn300(m, b+512, l1, b+136, b+120, b+104)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	ad = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ad
	h = k + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	bR = *(*float64)(unsafe.Add(a, uint32(h)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bR
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	Fn1718(m, b+496, b+88, b+72, b+56)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ad
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	bS = *(*float64)(unsafe.Add(a, uint32(h)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bS
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	Fn1718(m, b+480, b+40, b+24, b+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto r
e:
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	A = ap + z*164 + -164
	B = b + 460
	if B == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = 0
	goto c
q:
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	z = ao
	goto e
o:
	e = j << 1
	goto p
z:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aF + -1
	bl = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	Fn2647(m, b+752, b+408, 4488, 1238048)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Fn763(m, b+464, l1, b+392, b+376, b+360)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
w:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	Fn1723(m, b+640, b+312)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a3
	goto x
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	Fn2647(m, b+736, b+280, 97168, 1237976)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if g != 72 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ay == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+az)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto B
	}
	q = 1
	r = base.F64_reinterpret_i64(d)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = r
j:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	Fn1715(m, b+528, b+184, b+168, b+152)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto v
y:
	if P == 0 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	av = Fn2522(m, b+296)
	a = m.M
	if av == 0 {
		goto h
	}
	goto g
A:
	if g&-129 != 67 {
		goto C
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn1119(m, b+720, b+232, b+216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
b:
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	Fn1616(m, b+608, b+200, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	q = a8
	r = bQ
	goto i
B:
	if d&4398046511104 == 0 {
		goto D
	}
	E = b + 624
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+624))
	p = a6
	ac = bP
E:
	if base.I32_wrap_i64(p) != 0 {
		q = p
		r = ac
		goto i
	}
	goto b
D:
	p = int64(uint64(d)>>43) & 255
	ac = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto E
C:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	bb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	Fn1716(m, b+560, b+264, b+248)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = be
	goto j
s:
	F = int32(bN)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 460
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if I == 0 {
		goto k
	}
	if H == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if aM == H {
		goto F
	}
	n = 0
G:
	if n != 0 {
		goto H
	}
	Fn21(m, l, G)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	s = n
	t = G
	goto l
k:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	n = I
	goto G
}
func Fn957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, b, Q, R, f, S, T, g, h, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, i, ae, af, j, k, ag, ah, ai, l, n, aj, ak, al int32
	var am, an, ao, ap, aq, ar int32
	var c, as, at, au, av, o, aw, ax, p, q, ay, az, aA, aB, d, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, r, s, aU, aV, aW, aX, aY, aZ, a0, a1, t, a2, u, v, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, w int64
	var bj, bk, x, y, bl, bm, z, bn, bo, e, A, B, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA int64
	var C, D, E, F, bB, G, H, bC, I, J, K, L, N, O float64
	_, _ = W, X
	P = m.G0
	b = P - 4800
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+688)) < 131073 {
		goto h
	}
	Fn936(m, b+688)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f == 5 {
		goto g
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	Fn950(m, b+2752, b+576, b+560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(o+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
i:
	G = *(*float64)(unsafe.Add(a, uint32(l5)))
	r = *(*int64)(unsafe.Add(a, _consts[33]))
	H = *(*float64)(unsafe.Add(a, _consts[34]))
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if s != 1 {
		goto p
	}
	if r != 1 {
		goto c
	}
	if base.F64_ne(G, H) != 0 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
q:
	t = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	if base.I32_wrap_i64(t) != 0 {
		goto r
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bC) == 0 {
		goto e
	}
r:
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	u = *(*int64)(unsafe.Add(a, _consts[33]))
	J = *(*float64)(unsafe.Add(a, _consts[34]))
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if v != 1 {
		goto s
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(I, J) != 0 {
		goto b
	}
k:
	if f != 1 {
		goto t
	}
	a7 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	Fn1154(m, b+2752, b+400, b+384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
u:
	w = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(w+-1) {
		goto v
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+672))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto b
	}
l:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	y = 4679056394396106752
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	Fn1717(m, b+624, b+352, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(z+-1) {
		goto w
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+624))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto b
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	A = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	B = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn2474(m, b+2752, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4800
	return
a:
	return
g:
	E = *(*float64)(unsafe.Add(a, uint32(l5)))
	p = *(*int64)(unsafe.Add(a, _consts[33]))
	F = *(*float64)(unsafe.Add(a, _consts[34]))
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if q != 1 {
		goto x
	}
	if p != 1 {
		goto d
	}
	if base.F64_ne(E, F) != 0 {
		goto d
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	W = 8
	aC = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	X = 0
	aD = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn2474(m, b+2752, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
o:
	if o == 0 {
		goto i
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	T = Fn2522(m, b+544)
	a = m.M
	if T == 0 {
		goto i
	}
	goto g
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn1718(m, b+2752, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f&-129 != 67 {
		goto f
	}
	if 33030144 <= uint32(b+2752) {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+2752)) < 131073 {
		goto n
	}
	Fn936(m, b+2752)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn1154(m, b+2736, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[41]))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	i = ad + base.I32_trunc_sat_f64_u(bB)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = ae | 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(af)
	goto f
x:
	g = base.I32_wrap_i64(p)
	h = base.I32_wrap_i64(q)
	if h&-129 != 67 {
		goto y
	}
	if g&-129 == 67 {
		goto z
	}
y:
	if h != g {
		goto d
	}
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(F) {
		goto m
	}
	goto d
z:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	U = 0
	aA = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	V = Fn2629(m, b+176, b+160)
	a = m.M
	if V == U {
		goto d
	}
	goto m
c:
	aY = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	Fn1713(m, b+672, b+496, b+480)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
p:
	j = base.I32_wrap_i64(r)
	k = base.I32_wrap_i64(s)
	if k&-129 != 67 {
		goto A
	}
	if j&-129 == 67 {
		goto B
	}
A:
	if k != j {
		goto c
	}
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto j
	}
	goto c
B:
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	ag = 0
	aW = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	ah = Fn2629(m, b+528, b+512)
	a = m.M
	if ah == ag {
		goto c
	}
	goto j
b:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	Fn941(m, b+2752, b+304, b+288, b+272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
s:
	l = base.I32_wrap_i64(u)
	n = base.I32_wrap_i64(v)
	if n&-129 != 67 {
		goto C
	}
	if l&-129 == 67 {
		goto D
	}
C:
	if n != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(I) == base.I32_trunc_sat_f64_u(J) {
		goto k
	}
	goto b
D:
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	aj = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	ak = Fn2629(m, b+464, b+448)
	a = m.M
	if ak == aj {
		goto b
	}
	goto k
t:
	bd = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn1154(m, b+2752, b+432, b+416)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	goto u
v:
	if w == 0 {
		goto l
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	an = Fn2522(m, b+368)
	a = m.M
	if an != 0 {
		goto b
	}
	goto l
w:
	if z == 0 {
		goto e
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	ap = Fn2522(m, b+320)
	a = m.M
	if ap != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a2, b, a3, a4, g, k, a5, a6, c, K, s, a7, a8, a9, L, ba int32
	var N, bb, bc, O, bd, P, t, be, bf, Q, R, bg, S, T, u, bh int32
	var bi, bj, bk, U, v, bl, bm, V, W, bn, X, Y, w, bo, bp, bq int32
	var br, bs, Z, x, bt, bu, aa, ab, bv, ac, ad, y, bw, bx, ae, af int32
	var ag, z, by, bz, ah, ai, bA, aj, ak, A, bB, bC, n, l, bD, f int32
	var al, am, bE, o, bF, an, B, bG, bH, ao, ap, bI, aq, ar, C, bJ int32
	var bK, bL, bM, bN, bO, bP, as, bQ, bR, D, bS, at, E, bT, bU, au int32
	var av, bV, aw, ax, F, bW, bX, bY, bZ, ay, h, e, az, G, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, aA, H, cb, cc, aB, aC, cd int32
	var aD, aE, I, ce, cf int32
	var p, aF, cg, ch, aG, i, aH, aI, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, aJ, cr, cs, aK, aL, ct, cu, aM, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, aN, cE, cF, aO, cG, J, aP, cH, cI, cJ, cK, aQ, j, aR int64
	var aS, aT, cL, cM, aU, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, aV, aW, c7, c8, c9, da, db int64
	var dc, aX int64
	var dd, de, df, dg, aY, aZ, q, a0, dh, di, dj, dk, dl, a1, dm, r float64
	var d, dn, do, dp float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bb, bf, bh, bm, bo, bu, bw, bz, bB, bH, bJ, bU, bW, cc, ce
	a2 = m.G0
	b = a2 - 2544
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a3-(b+464)) < 131073 {
		goto j
	}
	Fn936(m, b+464)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(aF)
	switch g {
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
		goto k
	default:
	}
	if g == 195 {
		goto k
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665148671816368128
c:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	ba = Fn2628(m, b+352, 240, 6)
	a = m.M
	if ba == 0 {
		goto y
	}
	if g == 195 {
		goto z
	}
	N = 5
A:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = bc + base.I32_trunc_sat_f64_u(df)
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	be = *(*int32)(unsafe.Add(a, _consts[46]))
	if t != be {
		S = P
		T = t
		goto B
	}
	bf = 0
	Q = t<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[46])) = Q
	R = Fn932(m, P, Q<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = R
	bg = *(*int32)(unsafe.Add(a, _consts[45]))
	S = R
	T = bg
B:
	u = S + T<<4
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = base.F64_convert_i32_u(O + 4)
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bi + 1
b:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	m.G0 = b + 2544
	return
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4642648265865560064
	goto c
x:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	k = b + 448
	a5 = 0
	a6 = m.G0
	c = a6 - 48
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*float64)(unsafe.Add(a, uint32(b+368)))
	s = K + base.I32_trunc_sat_f64_u(dd)
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a7 == a5 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a8 != 0 {
		goto D
	}
C:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aG
d:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aI
	ci = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ci
	L = base.I32_wrap_i64(aI)
	if L == 33 {
		goto E
	}
	if L != 6 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
l:
	m.G0 = c + 48
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679069588535640064
	goto c
w:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679067389512384512
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4657900691166068736
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679065190489128960
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658340495817179136
	goto c
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(K+a9)))
	if i == 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aH
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aH
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn2517(m, c+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
F:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto l
E:
	cj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ck
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	de = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(de))
	goto l
y:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = co
	bj = Fn2628(m, b+336, 2784, 6)
	a = m.M
	if bj == 0 {
		goto G
	}
	bk = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, _consts[44]))
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	bl = *(*int32)(unsafe.Add(a, _consts[46]))
	if v != bl {
		X = U
		Y = v
		goto H
	}
	bm = 0
	V = v<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[46])) = V
	W = Fn932(m, U, V<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = W
	bn = *(*int32)(unsafe.Add(a, _consts[45]))
	X = W
	Y = bn
H:
	w = X + Y<<4
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(w))) = 3
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = dg
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bp + 1
	goto b
z:
	N = 4
	goto A
G:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	bq = Fn2628(m, b+320, 64264, 7)
	a = m.M
	if bq == 0 {
		goto I
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aJ+-1) {
		goto J
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto f
	}
	q = float64(1)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = q
	bs = 0
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	bt = *(*int32)(unsafe.Add(a, _consts[46]))
	if x != bt {
		ac = Z
		ad = x
		goto K
	}
	bu = 0
	aa = x<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[46])) = aa
	ab = Fn932(m, Z, aa<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = ab
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = ab
	ad = bv
K:
	y = ac + ad<<4
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = q
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bx + 1
	goto b
I:
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = base.I32_trunc_sat_f64_u(a0)
	if aF&4294967295 != 0 {
		goto n
	}
	if ae != 0 {
		goto n
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	by = *(*int32)(unsafe.Add(a, _consts[46]))
	if z != by {
		aj = ag
		ak = z
		goto L
	}
	bz = 0
	ah = z<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[46])) = ah
	ai = Fn932(m, ag, ah<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = ai
	bA = *(*int32)(unsafe.Add(a, _consts[45]))
	aj = ai
	ak = bA
L:
	A = aj + ak<<4
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = float64(0)
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bC + 1
	goto b
f:
	q = float64(0)
	goto m
J:
	if aJ == 0 {
		goto f
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cs
	br = Fn2522(m, b+304)
	a = m.M
	if br == 0 {
		goto f
	}
	q = float64(1)
	goto m
n:
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	n = b + 288
	l = b + 272
	bD = m.G0
	f = bD - 32
	m.G0 = f
	aM = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if aM != 1 {
		goto M
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l)+8))
	dh = *(*float64)(unsafe.Add(a, uint32(n)))
	di = *(*float64)(unsafe.Add(a, uint32(l)))
	o = base.B2i32(cv == 1) & base.F64_eq(dh, di)
g:
	m.G0 = f + 32
	if o == 0 {
		goto N
	}
	bF = 0
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	B = *(*int32)(unsafe.Add(a, _consts[45]))
	bG = *(*int32)(unsafe.Add(a, _consts[46]))
	if B != bG {
		aq = an
		ar = B
		goto O
	}
	bH = 0
	ao = B<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[46])) = ao
	ap = Fn932(m, an, ao<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = ap
	bI = *(*int32)(unsafe.Add(a, _consts[45]))
	aq = ap
	ar = bI
O:
	C = aq + ar<<4
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = float64(0)
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bK + 1
	goto b
N:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[47]))
	bN = Fn2628(m, b+256, 7664, 6)
	a = m.M
	if bN == bL {
		goto h
	}
	if bM == g {
		goto h
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cD
	Fn1198(m, b+2528, b+240)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(dl, float64(0)) != 0 {
		goto P
	}
	if g != 72 {
		goto Q
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	as = base.I32_trunc_sat_f64_u(a0)
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+as)))
	a1 = base.F64_convert_i32_u(bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a1
	J = aN
	D = as
	r = a1
R:
	bS = 0
	at = *(*int32)(unsafe.Add(a, _consts[44]))
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	bT = *(*int32)(unsafe.Add(a, _consts[46]))
	if E != bT {
		aw = at
		ax = E
		goto S
	}
	bU = 0
	au = E<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[46])) = au
	av = Fn932(m, at, au<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = av
	bV = *(*int32)(unsafe.Add(a, _consts[45]))
	aw = av
	ax = bV
S:
	F = aw + ax<<4
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(F))) = 12
	*(*float64)(unsafe.Add(a, uint32(F)+8)) = r
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bX + 1
	d = float64(0)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = r
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = J
	if J != aP {
		goto U
	}
	if base.F64_lt(d, r) != 0 {
		goto o
	}
	goto b
M:
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = base.I32_wrap_i64(aM)
	if am&-129 != 67 {
		goto V
	}
	if al&-129 == 67 {
		cw = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = cw
		cx = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = cx
		cy = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = cy
		cz = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cz
		bE = Fn2629(m, f+16, f)
		a = m.M
		o = bE
		goto g
	}
V:
	if am != al {
		o = 0
		goto g
	}
	dj = *(*float64)(unsafe.Add(a, uint32(n)))
	dk = *(*float64)(unsafe.Add(a, uint32(l)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(dj) == base.I32_trunc_sat_f64_u(dk))
	goto g
h:
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dc
	Fn2668(m, b)
	a = m.M
	goto b
P:
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c6
	aV = 4682997593825869824
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Fn1303(m, b+2528, b+224, b+208)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(do, float64(0)) != 0 {
		goto h
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = da
	Fn2647(m, b+432, b+192, 64992, 1051272)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = 0
	dp = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aA = *(*int32)(unsafe.Add(a, _consts[44]))
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	cb = *(*int32)(unsafe.Add(a, _consts[46]))
	if H != cb {
		aD = aA
		aE = H
		goto W
	}
	cc = 0
	aB = H<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[46])) = aB
	aC = Fn932(m, aA, aB<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = aC
	cd = *(*int32)(unsafe.Add(a, _consts[45]))
	aD = aC
	aE = cd
W:
	I = aD + aE<<4
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(I))) = 16
	*(*float64)(unsafe.Add(a, uint32(I)+8)) = dp
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = cf + 1
	goto b
Q:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	Fn1723(m, b+2528, b+176)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cG
	dm = *(*float64)(unsafe.Add(a, uint32(b)+448))
	J = aO
	D = ae
	r = dm
	goto R
o:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = d
	if g != 72 {
		goto X
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(d)
Y:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	e = b + 2528
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	G = az + D
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(b0) <= uint32(h) {
		goto Z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(h) < uint32(b1) {
		goto aa
	}
Z:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(e))) = aQ
e:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if base.I32_wrap_i64(aS) != 0 {
		aU = aS
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(D)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	cL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	Fn1616(m, b+2528, b+32, h)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	aU = cM
ab:
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = dn
i:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	Fn978(m, b+2528, b+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto T
U:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cK
	bY = Fn2641(m, b+160, b+144)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != -1 {
		goto b
	}
	goto o
X:
	if g&-129 != 67 {
		goto ac
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	Fn1119(m, b+2528, b+96, b+80)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cW
	goto i
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ad
	}
	ay = 0
ae:
	h = ay
	goto Y
ad:
	ay = -1
	goto ae
q:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	Fn1716(m, b+432, b+64, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto i
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = *(*int64)(unsafe.Add(a, uint32(az+b2+h<<3)))
	if j == 0 {
		aR = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
		*(*int64)(unsafe.Add(a, uint32(e))) = aR
		goto e
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = j
		goto e
	}
	if j&4398046511104 != 0 {
		Fn2517(m, e, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
ac:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	Fn1716(m, b+2528, b+128, b+112)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c2
	goto i
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1160(m, b+448, b+64, b+48)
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
	Fn1315(m, l0, b+16, b)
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
	Fn1160(m, b+448, b+368, b+352)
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
	Fn1638(m, b+464, b+320)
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
	Fn1034(m, b+464, b+96)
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
	Fn1015(m, b+448, b+32)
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
	Fn1186(m, b+400, b+304, b+288)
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
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1164(m, b+448, b+256)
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
	Fn1160(m, b+448, b+176, b+160)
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
	Fn1315(m, l0, b+128, b+112)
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
	Fn1015(m, b+448, b+336)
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
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bv = Fn2525(m, t)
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
	bw = Fn2525(m, d)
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
	by = Fn2522(m, b+272)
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
	Fn1445(m, b+464, base.I32_wrap_i64(l))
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
	Fn1162(m, b+464, b+240)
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
	Fn1186(m, b+384, b+224, b+208)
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
	Fn1015(m, b+448, b+144)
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
	bJ = Fn2522(m, b+192)
	a = m.M
	if bJ == 0 {
		l = e
		u = w
		goto f
	}
	goto x
	goto x
}
func Fn1132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, h, be, K, w, L, bf, N, d, f, O, bg, i, P, bh int32
	var j, Q, bi, k, R, bj, l, S, bk, n, T, bl, o, U, bm, x int32
	var bn, V, bo, y, W, bp, X, e, g, Y, bq, p, Z, br, q, aa int32
	var bs, r, ab, bt, s, ac, bu, t, ad, bv, u, ae, bw, z, bx, by int32
	var af, ag, ah, ai, A, v, bz, bA, bB, B, c, bC, bD, C, bE, aj int32
	var ak, bF, bG, D, bH, al, am, bI, bJ, E, bK, an, ao, bL, bM, F int32
	var bN, ap, aq, bO, bP, G, bQ, ar, as, bR, bS, H, bT, at, au, bU int32
	var bV, I, bW, av, aw, bX, bY, J, bZ, ax, ay int32
	var b0, b1, b2, b3, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK float64
	var aL, aM, aN, aO float64
	var b4, b5, b6, b7, b8, b9, aP, aQ, ca, cb, aR, cc, cd, aS, aT, ce int64
	var cf, aU, cg, ch, aV, aW, ci, cj, aX, ck, cl, aY, aZ, cm, cn, a0 int64
	var co, cp, a1, a2, cq, cr, a3, cs, ct, a4, a5, cu, cv, a6, cw, cx int64
	var a7, a8, cy, cz, a9, cA, cB, ba, bb, cC, cD, bc, cE, cF int64
	bd = m.G0
	b = bd - 704
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&-129 == 67 {
		goto b
	}
	if h < 6 {
		goto b
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b0) == 0) != 0 {
		goto b
	}
	if h == 9 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	af = be
u:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ah = 195
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[6]))))
	A = ag * 12
	v = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	if uint32(bz) <= uint32(v) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))) = v + ai
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(v)>>4)))) = uint8(ah)
	B = v
w:
	c = af + B
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aP
	aQ = 4675296064629112832
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aQ
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	Fn1197(m, b+672, b+400, b+384)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aR+-1) {
		goto x
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto k
	}
c:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	aT = 4675298263652368384
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	Fn1197(m, b+640, b+352, b+336)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(aU+-1) {
		goto y
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto l
	}
d:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	aW = 4675300462675623936
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	Fn1197(m, b+608, b+304, b+288)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aX+-1) {
		goto z
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto m
	}
e:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	aZ = 4675302661698879488
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	Fn1197(m, b+576, b+256, b+240)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(a0+-1) {
		goto A
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto n
	}
f:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = 4675304860722135040
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	Fn1197(m, b+544, b+208, b+192)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(a3+-1) {
		goto B
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto o
	}
g:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	a5 = 4675307059745390592
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	Fn1197(m, b+512, b+160, b+144)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(a6+-1) {
		goto C
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto p
	}
h:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = 4675309258768646144
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn1197(m, b+480, b+112, b+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(a9+-1) {
		goto D
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto q
	}
i:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	bb = 4675311457791901696
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn1197(m, b+448, b+64, b+48)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(bc+-1) {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto r
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(B)
s:
	m.G0 = b + 704
	return
b:
	Fn2536(m, 42, 36784)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b5
	Fn1540(m, b+688, b+416)
	a = m.M
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	K = base.I32_trunc_sat_f64_u(b1)
	if K != 0 {
		goto F
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	w = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	N = Fn2516(m, bf, 195)
	a = m.M
	d = L + N
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	b2 = *(*float64)(unsafe.Add(a, uint32(b)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(b2))+4)))
	if f&64 == w {
		i = w
		goto G
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	bg = 100
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bg)
	i = O
G:
	if f&1 != 0 {
		goto H
	}
	j = i
I:
	if f&2 != 0 {
		goto J
	}
	k = j
K:
	if f&4 != 0 {
		goto L
	}
	l = k
M:
	if f&8 != 0 {
		goto N
	}
	n = l
O:
	if f&16 != 0 {
		goto P
	}
	o = n
Q:
	if f&128 != 0 {
		goto R
	}
	x = o
S:
	if f&32 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	bn = 121
	*(*uint8)(unsafe.Add(a, uint32(d+x)+4)) = uint8(bn)
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	goto s
F:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(V+K))))
	if bo != 0 {
		af = V
		goto u
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	y = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	X = Fn2516(m, bp, 195)
	a = m.M
	e = W + X
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	b3 = *(*float64)(unsafe.Add(a, uint32(b+16)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(b3))+4)))
	if g&64 == y {
		p = y
		goto U
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	bq = 100
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bq)
	p = Y
U:
	if g&1 != 0 {
		goto V
	}
	q = p
W:
	if g&2 != 0 {
		goto X
	}
	r = q
Y:
	if g&4 != 0 {
		goto Z
	}
	s = r
aa:
	if g&8 != 0 {
		goto ab
	}
	t = s
ac:
	if g&16 != 0 {
		goto ad
	}
	u = t
ae:
	if g&128 != 0 {
		goto af
	}
	z = u
ag:
	if g&32 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	bx = 121
	*(*uint8)(unsafe.Add(a, uint32(e+z)+4)) = uint8(bx)
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	goto s
H:
	P = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	bh = 103
	*(*uint8)(unsafe.Add(a, uint32(d+i)+4)) = uint8(bh)
	j = P
	goto I
J:
	Q = j + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	bi = 105
	*(*uint8)(unsafe.Add(a, uint32(d+j)+4)) = uint8(bi)
	k = Q
	goto K
L:
	R = k + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	bj = 109
	*(*uint8)(unsafe.Add(a, uint32(d+k)+4)) = uint8(bj)
	l = R
	goto M
N:
	S = l + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	bk = 115
	*(*uint8)(unsafe.Add(a, uint32(d+l)+4)) = uint8(bk)
	n = S
	goto O
P:
	T = n + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	bl = 117
	*(*uint8)(unsafe.Add(a, uint32(d+n)+4)) = uint8(bl)
	o = T
	goto Q
R:
	U = o + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	bm = 118
	*(*uint8)(unsafe.Add(a, uint32(d+o)+4)) = uint8(bm)
	x = U
	goto S
V:
	Z = p + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	br = 103
	*(*uint8)(unsafe.Add(a, uint32(e+p)+4)) = uint8(br)
	q = Z
	goto W
X:
	aa = q + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	bs = 105
	*(*uint8)(unsafe.Add(a, uint32(e+q)+4)) = uint8(bs)
	r = aa
	goto Y
Z:
	ab = r + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	bt = 109
	*(*uint8)(unsafe.Add(a, uint32(e+r)+4)) = uint8(bt)
	s = ab
	goto aa
ab:
	ac = s + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	bu = 115
	*(*uint8)(unsafe.Add(a, uint32(e+s)+4)) = uint8(bu)
	t = ac
	goto ac
ad:
	ad = t + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	bv = 117
	*(*uint8)(unsafe.Add(a, uint32(e+t)+4)) = uint8(bv)
	u = ad
	goto ae
af:
	ae = u + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	bw = 118
	*(*uint8)(unsafe.Add(a, uint32(e+u)+4)) = uint8(bw)
	z = ae
	goto ag
a:
	return
v:
	bB = Fn2538(m, ai, ah)
	a = m.M
	B = bB
	goto w
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = 100
	*(*uint8)(unsafe.Add(a, uint32(c+C)+4)) = uint8(bE)
	aj = -1
	if aj < C {
		goto ai
	}
	ak = aj
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	goto c
x:
	if aR == 0 {
		goto c
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
	bD = Fn2522(m, b+368)
	a = m.M
	if bD == 0 {
		goto c
	}
	goto k
ai:
	ak = C
	goto aj
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = 103
	*(*uint8)(unsafe.Add(a, uint32(c+D)+4)) = uint8(bH)
	al = -1
	if al < D {
		goto ak
	}
	am = al
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	goto d
y:
	if aU == 0 {
		goto d
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	bG = Fn2522(m, b+320)
	a = m.M
	if bG == 0 {
		goto d
	}
	goto l
ak:
	am = D
	goto al
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 105
	*(*uint8)(unsafe.Add(a, uint32(c+E)+4)) = uint8(bK)
	an = -1
	if an < E {
		goto am
	}
	ao = an
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
	goto e
z:
	if aX == 0 {
		goto e
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	bJ = Fn2522(m, b+272)
	a = m.M
	if bJ == 0 {
		goto e
	}
	goto m
am:
	ao = E
	goto an
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = 109
	*(*uint8)(unsafe.Add(a, uint32(c+F)+4)) = uint8(bN)
	ap = -1
	if ap < F {
		goto ao
	}
	aq = ap
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
	goto f
A:
	if a0 == 0 {
		goto f
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	bM = Fn2522(m, b+224)
	a = m.M
	if bM == 0 {
		goto f
	}
	goto n
ao:
	aq = F
	goto ap
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = 115
	*(*uint8)(unsafe.Add(a, uint32(c+G)+4)) = uint8(bQ)
	ar = -1
	if ar < G {
		goto aq
	}
	as = ar
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
	goto g
B:
	if a3 == 0 {
		goto g
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	bP = Fn2522(m, b+176)
	a = m.M
	if bP == 0 {
		goto g
	}
	goto o
aq:
	as = G
	goto ar
p:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = 117
	*(*uint8)(unsafe.Add(a, uint32(c+H)+4)) = uint8(bT)
	at = -1
	if at < H {
		goto as
	}
	au = at
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	goto h
C:
	if a6 == 0 {
		goto h
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	bS = Fn2522(m, b+128)
	a = m.M
	if bS == 0 {
		goto h
	}
	goto p
as:
	au = H
	goto at
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = 118
	*(*uint8)(unsafe.Add(a, uint32(c+I)+4)) = uint8(bW)
	av = -1
	if av < I {
		goto au
	}
	aw = av
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	goto i
D:
	if a9 == 0 {
		goto i
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	bV = Fn2522(m, b+80)
	a = m.M
	if bV == 0 {
		goto i
	}
	goto q
au:
	aw = I
	goto av
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = 121
	*(*uint8)(unsafe.Add(a, uint32(c+J)+4)) = uint8(bZ)
	ax = -1
	if ax < J {
		goto aw
	}
	ay = ax
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	goto j
E:
	if bc == 0 {
		goto j
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	bY = Fn2522(m, b+32)
	a = m.M
	if bY == 0 {
		goto j
	}
	goto r
aw:
	ay = J
	goto ax
}
func Fn1253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, a5, cH, cI, cJ, a6, cK, cL, a7, a8, a9, cM, cN, cO, cP, r int64
	var cQ, cR, cS, cT, cU, ba, ak, bb, y, cV, cW, bc, k, bd, be, bf int64
	var bg, bh, cX, cY, cZ, c0, c1, c2, c3, c4, bi, bj, bk, bl, bm, B int64
	var bn, bo, bp, bq, br, c5, c6 int64
	var c7, b, c8, bs, bt, al, am, an, C, bu, D, E, bv, c9, bw, bx int32
	var ao, F, da, db, dc, dd, l, by, bz, G, bA, bB, s, H, ap, aq int32
	var ar, bC, bD, de, df, as, z, dg, dh, di, dj, dk, bE, bF, at, au int32
	var av, I, bG, J, K, bH, dl, bI, bJ, aw, L, dm, dn, do, dp, n int32
	var bK, bL, N, bM, bN, t, O, ax, ay, az, bO, bP, dq, dr, aA, ds int32
	var dt, bQ, bR, bS, aB, aC, aD, P, bT, Q, R, bU, du, bV, bW, aE int32
	var S, dv, dw, dx, dy, o, bX, bY, T, bZ, b0, u, U, aF, aG, aH int32
	var b1, b2, dz, dA, aI, b3, b4, dB, dC, dD, dE, b5, b6, aJ, aK, aL int32
	var V, b7, W, X, b8, dF, b9, ca, aM, Y, dG, dH, dI, dJ, p, cb int32
	var cc, Z, cd, ce, v, aa, aN, aO, aP, cf, cg, dK, dL, aQ, dM, ch int32
	var ci, aR, aS, aT, ab, cj, ac, ad, ck, dN, cl, cm, aU, ae, dO, dP int32
	var dQ, dR, q, cn, co, af, cp, cq, w, ag, aV, aW, aX, cr, cs, dS int32
	var dT, aY, A, aZ, dU, c, ct, dV, cu, a0, dW, dX, dY, dZ, d0, d1 int32
	var cv, cw, cx, a1, ah, d2, d3, d4, ai, a2, cy, cz, cA, d5, d6, cB int32
	var d7, cC, d8, a3, cD, cE, cF, d9, ea, eb int32
	var d, ec, e, aj, f, a4, x, g, cG, h, ed, ee, ef, i float64
	j = 0
	c7 = m.G0
	b = c7 - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c8 == 72 {
		goto G
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto H
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto g
	}
	al = base.I32_trunc_sat_f64_s(d)
I:
	am = 0
	if 65536 < al {
		goto J
	}
	an = al
K:
	if am < an {
		goto L
	}
	C = am
M:
	bu = 4
	if bu < C {
		goto N
	}
	D = bu
O:
	if 16777217 <= C {
		goto P
	}
	E = D << 3
	bv = E + 16
	if uint32(bv) < 8193 {
		goto Q
	}
	c9 = Fn2538(m, bv, 72)
	a = m.M
	l = c9
h:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	G = bz + l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	bA = l + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if E == by {
		goto R
	}
	base.MemoryFill(m, bz+bA, int32(0), E)
R:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(d)
S:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = H + l
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(aq) <= uint32(s) {
		as = H
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(ar) <= uint32(s) {
		as = H
		goto j
	}
	if uint32(aq) < uint32(ar) {
		goto T
	}
	bC = ar
U:
	bD = (bC - s) << 3
	if bD == 0 {
		goto V
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	base.MemoryFill(m, H+de+s<<3, int32(0), bD)
V:
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	as = df
j:
	*(*int32)(unsafe.Add(a, uint32(as+l))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
b:
	m.G0 = b + 432
	return
W:
	Fn2536(m, 42, 5984)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2536(m, 45, 5936)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	A = b + 416
	aZ = b + 144
	dU = m.G0
	c = dU - 48
	m.G0 = c
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ct == 6 {
		goto Y
	}
	if ct != 33 {
		goto Z
	}
	dV = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	ed = *(*float64)(unsafe.Add(a, uint32(aZ)))
	a0 = cu + base.I32_trunc_sat_f64_u(ed)
	dW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dW == dV {
		goto aa
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if dX != 0 {
		goto ab
	}
aa:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
d:
	be = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(c))) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = be
	Fn1254(m, A, c)
	a = m.M
k:
	m.G0 = c + 48
	ef = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(ef, float64(0)) != 0 {
		goto W
	}
	cv = 7
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[6]))))
	a1 = cw * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7])))
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	if uint32(d2) <= uint32(ah) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7]))) = ah + cx
	d3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(ah)>>4)))) = uint8(cv)
	ai = ah
ad:
	a2 = z + ai
	*(*int64)(unsafe.Add(a, uint32(a2))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	cy = ai + 16
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto ae
	}
	cA = cz
af:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cA
	bg = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	cX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn1172(m, b+352, b+128, b+112, 132808088)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	Fn1181(m, b+416, b+96, b+80)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49]))) = 2
	*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[50]))) = 4503668346847232
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	cB = b + 64
	i = *(*float64)(unsafe.Add(a, uint32(cB)))
	bi = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto f
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ag
	}
	bk = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bk) {
		goto ah
	}
	bl = bk
ai:
	B = bl
l:
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[50]))) = 1
	if B == 0 {
		goto aj
	}
	bn = B
ak:
	*(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[51]))) = bn
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50]))) = 1
	bo = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn2481(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
m:
	if base.I32_trunc_sat_f64_u(cG) != 0 {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		goto X
	}
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aR = base.I32_trunc_sat_f64_s(h)
al:
	aS = 0
	if 65536 < aR {
		goto am
	}
	aT = aR
an:
	if aS < aT {
		goto ao
	}
	ab = aS
ap:
	cj = 4
	if cj < ab {
		goto aq
	}
	ac = cj
ar:
	if 16777217 <= ab {
		goto as
	}
	ad = ac << 3
	ck = ad + 16
	if uint32(ck) < 8193 {
		goto at
	}
	dN = Fn2538(m, ck, 72)
	a = m.M
	q = dN
o:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	af = co + q
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	cp = q + 16
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(af))) = aS
	if ad == cn {
		goto au
	}
	base.MemoryFill(m, co+cp, int32(0), ad)
au:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto p
	}
	w = base.I32_trunc_sat_f64_u(h)
av:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = ag + q
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(aW) <= uint32(w) {
		aY = ag
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(aX) <= uint32(w) {
		aY = ag
		goto q
	}
	if uint32(aW) < uint32(aX) {
		goto aw
	}
	cr = aX
ax:
	cs = (cr - w) << 3
	if cs == 0 {
		goto ay
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	base.MemoryFill(m, ag+dS+w<<3, int32(0), cs)
ay:
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = dT
q:
	*(*int32)(unsafe.Add(a, uint32(aY+q))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto b
c:
	switch base.I32_wrap_i64(y) {
	case 0:
		cG = x
		goto m
	default:
		goto e
	case 6:
		goto az
	}
aA:
	Fn2536(m, 45, 5936)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn2536(m, 45, 5936)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2536(m, 45, 5936)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(ec))+12))
	if dg != 0 {
		goto aC
	}
	Fn1445(m, b+384, 72)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn1361(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(di)
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	cH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	dk = Fn2642(m, b+240, b+224)
	a = m.M
	switch dk {
	case 0, 2:
		goto aD
	default:
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto aB
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	at = base.I32_trunc_sat_f64_s(e)
aE:
	au = 0
	if 65536 < at {
		goto aF
	}
	av = at
aG:
	if au < av {
		goto aH
	}
	I = au
aI:
	bG = 4
	if bG < I {
		goto aJ
	}
	J = bG
aK:
	if 16777217 <= I {
		goto aL
	}
	K = J << 3
	bH = K + 16
	if uint32(bH) < 8193 {
		goto aM
	}
	dl = Fn2538(m, bH, 72)
	a = m.M
	n = dl
s:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bL + n
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	bM = n + 16
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	if K == bK {
		goto aN
	}
	base.MemoryFill(m, bL+bM, int32(0), K)
aN:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto t
	}
	t = base.I32_trunc_sat_f64_u(e)
aO:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = O + n
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ay) <= uint32(t) {
		aA = O
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(az) <= uint32(t) {
		aA = O
		goto u
	}
	if uint32(ay) < uint32(az) {
		goto aP
	}
	bO = az
aQ:
	bP = (bO - t) << 3
	if bP == 0 {
		goto aR
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	base.MemoryFill(m, O+dq+t<<3, int32(0), bP)
aR:
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = dr
u:
	*(*int32)(unsafe.Add(a, uint32(aA+n))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	goto b
g:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aS
	}
	bs = 2147483647
aT:
	if base.F64_ne(d, d) != 0 {
		goto aU
	}
	bt = bs
aV:
	al = bt
	goto I
aS:
	bs = -2147483648
	goto aT
aU:
	bt = 0
	goto aV
J:
	an = 4
	goto K
L:
	C = an
	goto M
N:
	D = C
	goto O
P:
	Fn2606(m, base.I64_extend_i32_u(D))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+23)>>3))+uint32(_consts[52]))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[6]))))
	ao = bw * 12
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	da = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[8])))
	if !(uint32(da) <= uint32(F)) {
		*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7]))) = F + bx
		db = *(*int32)(unsafe.Add(a, _consts[9]))
		dc = 72
		*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(F)>>4)))) = uint8(dc)
		l = F
		goto h
	}
	dd = Fn2538(m, bx, 72)
	a = m.M
	l = dd
	goto h
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aW
	}
	bB = 0
aX:
	s = bB
	goto S
aW:
	bB = -1
	goto aX
T:
	bC = aq
	goto U
v:
	aj = *(*float64)(unsafe.Add(a, uint32(b)+400))
	bQ = base.I32_trunc_sat_f64_u(aj)
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if r != 6 {
		goto w
	}
	if bQ != 57552 {
		goto w
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto aA
	}
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto x
	}
	aB = base.I32_trunc_sat_f64_s(f)
aY:
	aC = 0
	if 65536 < aB {
		goto aZ
	}
	aD = aB
a0:
	if aC < aD {
		goto a1
	}
	P = aC
a2:
	bT = 4
	if bT < P {
		goto a3
	}
	Q = bT
a4:
	if 16777217 <= P {
		goto a5
	}
	R = Q << 3
	bU = R + 16
	if uint32(bU) < 8193 {
		goto a6
	}
	du = Fn2538(m, bU, 72)
	a = m.M
	o = du
y:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	T = bY + o
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	bZ = o + 16
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(T))) = aC
	if R == bX {
		goto a7
	}
	base.MemoryFill(m, bY+bZ, int32(0), R)
a7:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto z
	}
	u = base.I32_trunc_sat_f64_u(f)
a8:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = U + o
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(aG) <= uint32(u) {
		aI = U
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(aH) <= uint32(u) {
		aI = U
		goto A
	}
	if uint32(aG) < uint32(aH) {
		goto a9
	}
	b1 = aH
ba:
	b2 = (b1 - u) << 3
	if b2 == 0 {
		goto bb
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	base.MemoryFill(m, U+dz+u<<3, int32(0), b2)
bb:
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = dA
A:
	*(*int32)(unsafe.Add(a, uint32(aI+o))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto b
aC:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	a9 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cM
	Fn1154(m, b+416, b+272, b+256)
	a = m.M
	dt = m.ExcPending
	if dt == 0 {
		cO = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
		cP = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = cP
		goto v
	}
a:
	return
aD:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	cK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	a7 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	Fn1154(m, b+400, b+208, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto v
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto bc
	}
	bE = 2147483647
bd:
	if base.F64_ne(e, e) != 0 {
		goto be
	}
	bF = bE
bf:
	at = bF
	goto aE
bc:
	bE = -2147483648
	goto bd
be:
	bF = 0
	goto bf
aF:
	av = 4
	goto aG
aH:
	I = av
	goto aI
aJ:
	J = I
	goto aK
aL:
	Fn2606(m, base.I64_extend_i32_u(J))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+23)>>3))+uint32(_consts[52]))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[6]))))
	aw = bI * 12
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[7])))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[8])))
	if !(uint32(dm) <= uint32(L)) {
		*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[7]))) = L + bJ
		dn = *(*int32)(unsafe.Add(a, _consts[9]))
		do = 72
		*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(L)>>4)))) = uint8(do)
		n = L
		goto s
	}
	dp = Fn2538(m, bJ, 72)
	a = m.M
	n = dp
	goto s
t:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bg
	}
	bN = 0
bh:
	t = bN
	goto aO
bg:
	bN = -1
	goto bh
aP:
	bO = ay
	goto aQ
w:
	b3 = base.I32_wrap_i64(r)
	if b3&-129 == 67 {
		x = aj
		y = r
		goto c
	}
	if b3 < 6 {
		x = aj
		y = r
		goto c
	}
	b4 = 0
	if base.B2i32(r != 7)|base.B2i32(bQ != b4) == b4 {
		x = aj
		y = r
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	Fn1154(m, b+368, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	ba = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ak = ba & 4294967295
	if ak != 7 {
		x = a4
		y = ak
		goto c
	}
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		x = a4
		y = ak
		goto c
	}
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	cG = float64(0)
	goto m
x:
	if base.F64_lt(f, float64(0)) != 0 {
		goto bi
	}
	bR = 2147483647
bj:
	if base.F64_ne(f, f) != 0 {
		goto bk
	}
	bS = bR
bl:
	aB = bS
	goto aY
bi:
	bR = -2147483648
	goto bj
bk:
	bS = 0
	goto bl
aZ:
	aD = 4
	goto a0
a1:
	P = aD
	goto a2
a3:
	Q = P
	goto a4
a5:
	Fn2606(m, base.I64_extend_i32_u(Q))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+23)>>3))+uint32(_consts[52]))))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[6]))))
	aE = bV * 12
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	if !(uint32(dv) <= uint32(S)) {
		*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7]))) = S + bW
		dw = *(*int32)(unsafe.Add(a, _consts[9]))
		dx = 72
		*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(S)>>4)))) = uint8(dx)
		o = S
		goto y
	}
	dy = Fn2538(m, bW, 72)
	a = m.M
	o = dy
	goto y
z:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bm
	}
	b0 = 0
bn:
	u = b0
	goto a8
bm:
	b0 = -1
	goto bn
a9:
	b1 = aG
	goto ba
az:
	if base.I32_trunc_sat_f64_u(x) != 57552 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto bo
	}
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto B
	}
	aJ = base.I32_trunc_sat_f64_s(g)
bp:
	aK = 0
	if 65536 < aJ {
		goto bq
	}
	aL = aJ
br:
	if aK < aL {
		goto bs
	}
	V = aK
bt:
	b7 = 4
	if b7 < V {
		goto bu
	}
	W = b7
bv:
	if 16777217 <= V {
		goto bw
	}
	X = W << 3
	b8 = X + 16
	if uint32(b8) < 8193 {
		goto bx
	}
	dF = Fn2538(m, b8, 72)
	a = m.M
	p = dF
C:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = cc + p
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cd = p + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK
	if X == cb {
		goto by
	}
	base.MemoryFill(m, cc+cd, int32(0), X)
by:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto D
	}
	v = base.I32_trunc_sat_f64_u(g)
bz:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = aa + p
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(aO) <= uint32(v) {
		aQ = aa
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(aP) <= uint32(v) {
		aQ = aa
		goto E
	}
	if uint32(aO) < uint32(aP) {
		goto bA
	}
	cf = aP
bB:
	cg = (cf - v) << 3
	if cg == 0 {
		goto bC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	base.MemoryFill(m, aa+dK+v<<3, int32(0), cg)
bC:
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = dL
E:
	*(*int32)(unsafe.Add(a, uint32(aQ+p))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	goto b
bo:
	Fn2536(m, 45, 5936)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bD
	}
	b5 = 2147483647
bE:
	if base.F64_ne(g, g) != 0 {
		goto bF
	}
	b6 = b5
bG:
	aJ = b6
	goto bp
bD:
	b5 = -2147483648
	goto bE
bF:
	b6 = 0
	goto bG
bq:
	aL = 4
	goto br
bs:
	V = aL
	goto bt
bu:
	W = V
	goto bv
bw:
	Fn2606(m, base.I64_extend_i32_u(W))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+23)>>3))+uint32(_consts[52]))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[6]))))
	aM = b9 * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[7])))
	dG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[8])))
	if !(uint32(dG) <= uint32(Y)) {
		*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[7]))) = Y + ca
		dH = *(*int32)(unsafe.Add(a, _consts[9]))
		dI = 72
		*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(Y)>>4)))) = uint8(dI)
		p = Y
		goto C
	}
	dJ = Fn2538(m, ca, 72)
	a = m.M
	p = dJ
	goto C
D:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bH
	}
	ce = 0
bI:
	v = ce
	goto bz
bH:
	ce = -1
	goto bI
bA:
	cf = aO
	goto bB
n:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bJ
	}
	ch = 2147483647
bK:
	if base.F64_ne(h, h) != 0 {
		goto bL
	}
	ci = ch
bM:
	aR = ci
	goto al
bJ:
	ch = -2147483648
	goto bK
bL:
	ci = 0
	goto bM
am:
	aT = 4
	goto an
ao:
	ab = aT
	goto ap
aq:
	ac = ab
	goto ar
as:
	Fn2606(m, base.I64_extend_i32_u(ac))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+23)>>3))+uint32(_consts[52]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[6]))))
	aU = cl * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7])))
	dO = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[8])))
	if !(uint32(dO) <= uint32(ae)) {
		*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7]))) = ae + cm
		dP = *(*int32)(unsafe.Add(a, _consts[9]))
		dQ = 72
		*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(ae)>>4)))) = uint8(dQ)
		q = ae
		goto o
	}
	dR = Fn2538(m, cm, 72)
	a = m.M
	q = dR
	goto o
p:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bN
	}
	cq = 0
bO:
	w = cq
	goto av
bN:
	cq = -1
	goto bO
aw:
	cr = aW
	goto ax
Y:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ee = *(*float64)(unsafe.Add(a, uint32(aZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+base.I32_trunc_sat_f64_u(ee))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(d1)>>4) & 1)
	goto k
Z:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto k
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	k = *(*int64)(unsafe.Add(a, uint32(cu+dY)))
	if k == 0 {
		bd = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bd
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bd
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn2517(m, c+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
ac:
	d4 = Fn2538(m, cx, cv)
	a = m.M
	ai = d4
	goto ad
ae:
	cA = cy
	goto af
f:
	B = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
ag:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bP
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
bP:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	cE = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bQ:
	B = base.I64_extend_i32_u(cE) | -2212217395085312
	goto l
ah:
	bl = 9221120237041090560
	goto ai
F:
	d7 = 0
	cC = Fn2516(m, d7, 4)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = cC + d8
	bm = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(a3))) = base.F64_lt(i, float64(0))
	if uint64(bm) < 4294967296 {
		goto bR
	}
	cD = 2
bS:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cD
	cE = cC
	goto bQ
bR:
	cD = 1
	goto bS
aj:
	bn = -2243003720663040
	goto ak
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, B, u, f, ah, ai, aj, ak, C, D, al, am, E, F, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, G, aA, aB, aC, aD int64
	var v, aE, g, aF, aG, aH, aI, H, aJ, aK, aL, I, aM, aN, aO, J int64
	var aP, aQ, aR, aS, K, aT, aU, L, aV, aW, aX, aY int64
	var aZ, b, a0, w, a1, a2, a3, a4, N, O, a5, a6, a7, P, a8, a9 int32
	var Q, x, j, R, p, ba, S, T, r, bb, bc, bd, U, k, be, bf int32
	var bg, V, bh, bi, bj, W, bk, X, bl int32
	var bm, q, l, bn, bo, n, y, Y, Z, z, s, t, aa, o, ab, h float64
	var bp, ac, ad, bq, A, c, br, ae, af, ag, e, i float64
	_ = ba
	d = 0
	aZ = m.G0
	b = aZ - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 != 0 {
		goto p
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l3))) = B
p:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto i
	}
	if u != 7 {
		goto q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto i
	}
q:
	w = base.I32_wrap_i64(u)
	if uint32(w+-1) < 2 {
		goto j
	}
	if w == 195 {
		goto j
	}
	if w != 67 {
		goto r
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn1398(m, b+384, b+352, b+336, b+320)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
s:
	C = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	Fn1155(m, b+496, b+304)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	q = float64(-1)
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(l, float64(0)) != 0 {
		i = q
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 != 1 {
		goto t
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = bn
u:
	y = float64(0)
	if base.F64_gt(n, y)|base.F64_lt(n, y) != 1 {
		s = y
		goto k
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		z = n
		goto v
	}
	Y = float64(0)
	Z = base.F64_trunc(n)
	if base.F64_eq(Z, Y) != 0 {
		s = Y
		goto k
	}
	z = Z
v:
	if base.F64_eq(z, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		i = q
		goto d
	}
	s = z
k:
	if base.F64_eq(s, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto w
	}
	t = s
x:
	if base.F64_lt(t, float64(0)) == 0 {
		o = t
		goto l
	}
	aa = base.F64_add(l, t)
	if base.F64_lt(aa, float64(0)) == 0 {
		o = aa
		goto l
	}
	o = float64(0)
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if N == 72 {
		goto y
	}
	if base.F64_lt(o, l) == 0 {
		i = q
		goto d
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = base.I32_wrap_i64(E)
	h = o
z:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = h
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	Fn1156(m, b+496, b+272, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = h
	if base.B2i32(N|128 == 195) == 0 {
		goto A
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	Fn1119(m, b+400, b+240, b+224)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
B:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+400))
	G = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if G != 1 {
		goto C
	}
	if E != 1 {
		goto e
	}
	if base.F64_ne(ac, ab) != 0 {
		goto e
	}
	e = h
c:
	i = e
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 512
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	bq = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Q = base.I32_trunc_sat_f64_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(Q)
	if base.F64_lt(o, l) == 0 {
		i = q
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	j = x + Q
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = base.I32_trunc_sat_f64_u(A)
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.I32_wrap_i64(v)
	ba = base.B2i32(p&-129 == 67)
	c = o
D:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	r = base.I32_trunc_sat_f64_s(c)
E:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bb) <= uint32(r) {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bc) <= uint32(r) {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int64)(unsafe.Add(a, uint32(x+bd+r<<3)))
	if aE == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	k = base.I32_trunc_sat_f64_u(c)
F:
	if 2147483646 < uint32(k) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(be) <= uint32(k) {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bf) <= uint32(k) {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(x+bg+k<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
H:
	af = *(*float64)(unsafe.Add(a, uint32(b)+416))
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if L != 1 {
		goto I
	}
	if v != 1 {
		goto a
	}
	if base.F64_ne(af, A) != 0 {
		goto a
	}
	e = c
	goto c
i:
	Fn2536(m, 42, 5200)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	goto s
b:
	return
t:
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn1022(m, b+496, b+288)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+496))
	n = bo
	goto u
w:
	t = float64(0)
	goto x
e:
	ad = base.F64_add(h, float64(1))
	if base.F64_lt(ad, l) != 0 {
		h = ad
		goto z
	}
	i = q
	goto d
A:
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	Fn1154(m, b+496, b+208, b+192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	goto B
C:
	P = base.I32_wrap_i64(G)
	if P&-129 != 67 {
		goto J
	}
	if O&-129 == 67 {
		goto K
	}
J:
	if P != O {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ac) != base.I32_trunc_sat_f64_u(ab) {
		goto e
	}
	e = h
	goto c
K:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	a8 = Fn2629(m, b+176, b+160)
	a = m.M
	if a8 != 0 {
		e = h
		goto c
	}
	goto e
L:
	i = float64(-1)
	goto d
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	S = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	T = S
P:
	r = T
	goto E
M:
	S = -2147483648
	goto N
O:
	T = 0
	goto P
a:
	ag = base.F64_add(c, float64(1))
	if base.F64_lt(ag, l) != 0 {
		c = ag
		goto D
	}
	goto L
g:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	goto h
f:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn1156(m, b+496, b+80, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(br, float64(0)) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	Fn1154(m, b+368, b+48, b+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if J != 1 {
		goto Q
	}
	if v != 1 {
		goto a
	}
	if base.F64_ne(ae, A) != 0 {
		goto a
	}
	e = c
	goto c
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto R
	}
	U = 0
S:
	k = U
	goto F
R:
	U = -1
	goto S
o:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	Fn1154(m, b+416, b+144, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	goto H
G:
	if g&4398046511104 != 0 {
		V = b + 496
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
Q:
	W = base.I32_wrap_i64(J)
	if W&-129 != 67 {
		goto T
	}
	if p&-129 == 67 {
		goto U
	}
T:
	if W != p {
		goto a
	}
	if base.I32_trunc_sat_f64_u(ae) != R {
		goto a
	}
	e = c
	goto c
U:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	bk = Fn2629(m, b+16, b)
	a = m.M
	if bk != 0 {
		e = c
		goto c
	}
	goto a
I:
	X = base.I32_wrap_i64(L)
	if X&-129 != 67 {
		goto V
	}
	if p&-129 == 67 {
		goto W
	}
V:
	if X != p {
		goto a
	}
	if base.I32_trunc_sat_f64_u(af) != R {
		goto a
	}
	e = c
	goto c
W:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	bl = Fn2629(m, b+112, b+96)
	a = m.M
	if bl != 0 {
		e = c
		goto c
	}
	goto a
	goto a
}
func Fn1368(m *base.Module) int32 {
	b := m.M
	var at, a, g, au, h, i, j, e, d, av, aw, ax, c, f, k, l int32
	var n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var o int32
	var p, q, r, s, t, aN, u, v, w, x, aO, aP, y, z, A, B int64
	var aQ, aR, C, D, E, F, aS, aT, G, H, I, J, aU, aV, K, L int64
	var N, O, aW, aX, P, Q, R, S, aY, aZ, T, U, V, W, a0, a1 int64
	var X, Y, Z, aa, a2, a3, ab, ac, ad, ae, a4, a5, af, ag, ah, ai int64
	var a6, a7, aj, ak, al, am, a8, a9, an, ao, ap, aq, ba, bb, ar, as int64
	var bc, bd, be, bf int64
	at = m.G0
	a = at - 1136
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[55]))
	if g != 0 {
		o = g
		goto b
	}
	au = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[6]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	av = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[8])))
	if uint32(av) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7]))) = d + j
	aw = *(*int32)(unsafe.Add(b, _consts[9]))
	*(*uint8)(unsafe.Add(b, uint32(aw+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = au + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977759232
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[55])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(c)
	p = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = p
	q = 4678839790605434880
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = q
	Fn1345(m, a+1072, a+656, a+640, a+624, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	u = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = v
	w = 4678847487186829312
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = x
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aP
	Fn1345(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 4675418110419795968
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = z
	A = 4678843089140318208
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = B
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aR
	Fn1345(m, a+1072, a+560, a+544, a+528, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 4675419209931423744
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = D
	E = 4678837591582179328
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aT
	Fn1345(m, a+1072, a+512, a+496, a+480, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = 4675426906512818176
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = H
	I = 4678838691093807104
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = J
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aV
	Fn1345(m, a+1072, a+464, a+448, a+432, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = 4675430205047701504
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = L
	N = 4678840890117062656
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = O
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aX
	Fn1345(m, a+1072, a+416, a+400, a+384, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = 4675439001140723712
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = Q
	R = 4678844188651945984
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = S
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aZ
	Fn1345(m, a+1072, a+368, a+352, a+336, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = 4675445598210490368
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = U
	V = 4678846387675201536
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = W
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a1
	Fn1345(m, a+1072, a+320, a+304, a+288, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = 4675453294791884800
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Y
	Z = 4678841989628690432
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aa
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a3
	Fn1345(m, a+1072, a+272, a+256, a+240, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = 4675467588443045888
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ac
	ad = 4678848586698457088
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a5
	Fn1345(m, a+1072, a+224, a+208, a+192, 10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	af = 4675470886977929216
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ag
	ah = 4678845288163573760
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ai
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a7
	Fn1345(m, a+1072, a+176, a+160, a+144, 10)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aj = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ak
	al = 4678835392558923776
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a9
	Fn1345(m, a+1072, a+128, a+112, a+96, 10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	an = 4664867196839657472
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	ap = 4678836492070551552
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aq
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bb
	Fn1345(m, a+1072, a+80, a+64, a+48, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ar = 4675482981605834752
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = as
	*(*int64)(unsafe.Add(b, uint32(a))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = as
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = be
	bf = *(*int64)(unsafe.Add(b, _consts[58]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bf
	Fn1345(m, a+1072, a+32, a+16, a, 2)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, _consts[55]))
	o = aM
b:
	m.G0 = a + 1136
	return o
c:
	ax = Fn2538(m, j, i)
	b = m.M
	c = ax
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, x, aH, aI, y, z, aJ, aK, aL, aM, aN, aO, aP, aQ, A int64
	var B, C, D, E, i, F, G, H, I, J, K, aR, aS, aT, L, aU int64
	var aV, N, O, aW, aX, aY, aZ, a0, a1, P, Q, R, S, a2, a3, T int64
	var a4, a5, U, V, a6, a7, a8, a9, ba, bb, W, X, bc, bd, be, bf int64
	var Y, bg, bh, bi, bj, bk, bl, Z, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, b, bv, aa, ab, ac, q, j, bw, bx, by, k, r, ad, ae, af int32
	var ag, bz, e, bA, s, ah, bB, ai, bC, aj, ak, al, t, l, bD, bE int32
	var bF, f, n, am, bG, an, bH, u, ao, ap, bI, bJ, aq, bK, ar, bL int32
	var g, bM, v, as, bN, bO, at, bP, h, bQ, w, au, bR, bS, av, bT int32
	var aw, bU, bV, bW, c int32
	var bX, ax, ay, bY, bZ, d, az, aA, b0, b1, aB, aC, b2, b3, aD, aE float64
	var b4, aF, aG, b5 float64
	o = 0
	bu = m.G0
	b = bu - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if p == o {
		goto k
	}
	if p != 7 {
		goto e
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bX) != 0 {
		goto e
	}
k:
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	ab = 7
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[6]))))
	q = aa * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if uint32(bw) <= uint32(j) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = j + ac
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(j)>>4)))) = uint8(ab)
	k = j
m:
	r = bv + k
	*(*int64)(unsafe.Add(a, uint32(r))) = 281474976710656
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	ad = k + 16
	ae = 2147483647
	if uint32(ad) < uint32(ae) {
		goto n
	}
	af = ae
o:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto p
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto f
	}
	c = b + 624
a:
	bs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 688
	return
e:
	ai = base.I32_wrap_i64(p)
	if ai&-129 != 67 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[6]))))
	t = aj * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	if uint32(bD) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7]))) = l + al
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bE+int32(uint32(l)>>4)))) = uint8(ak)
	f = l
s:
	n = bC + f
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	am = b + 224
	d = *(*float64)(unsafe.Add(a, uint32(am)))
	A = *(*int64)(unsafe.Add(a, uint32(am)+8))
	B = A + -1
	if 3 < uint64(B) {
		goto c
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	C = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(C) {
		goto u
	}
	D = C
v:
	i = D
g:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = bJ + f
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if i == 0 {
		goto w
	}
	F = i
x:
	*(*int64)(unsafe.Add(a, uint32(aq+bI)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	G = 4678159192907841536
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(f)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	Fn1099(m, b+624, b+208, b+192, b+176, b+160)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto y
	}
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto h
	}
	c = b + 624
	goto a
l:
	by = Fn2538(m, ac, ab)
	a = m.M
	k = by
	goto m
n:
	af = ad
	goto o
f:
	e = b + 624
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bY) == 57616 {
		c = e
		goto a
	}
	y = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1172(m, b+672, b+48, b+32, 132808088)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if s&-129 == 67 {
		c = e
		goto a
	}
	if s < 6 {
		c = e
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ah = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bZ) != ah) == ah {
		c = e
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn1181(m, b+640, b+16, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	c = e
	goto a
p:
	ag = b + 624
	if x == 0 {
		c = ag
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	bz = Fn2522(m, b+64)
	a = m.M
	if bz == 0 {
		c = ag
		goto a
	}
	goto f
b:
	return
q:
	switch ai + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Z+-1) {
		goto B
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto d
	}
	c = l3
	goto a
r:
	bF = Fn2538(m, al, ak)
	a = m.M
	f = bF
	goto s
c:
	i = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
D:
	i = base.I64_extend_i32_u(ap) | -2212217395085312
	goto g
u:
	D = 9221120237041090560
	goto v
i:
	bG = 0
	an = Fn2516(m, bG, 4)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	u = an + bH
	E = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(d, float64(0))
	if uint64(E) < 4294967296 {
		goto E
	}
	ao = 2
F:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	ap = an
	goto D
E:
	ao = 1
	goto F
w:
	F = -2243003720663040
	goto x
h:
	g = b + 624
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b0) == 57616 {
		c = g
		goto a
	}
	N = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Fn1172(m, b+672, b+128, b+112, 132808088)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if v&-129 == 67 {
		c = g
		goto a
	}
	if v < 6 {
		c = g
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	as = 0
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b1) != as) == as {
		c = g
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	Fn1181(m, b+640, b+96, b+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	c = g
	goto a
y:
	ar = b + 624
	if L == 0 {
		c = ar
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	bL = Fn2522(m, b+144)
	a = m.M
	if bL == 0 {
		c = ar
		goto a
	}
	goto h
A:
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	X = 4678143799745052672
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	Fn1397(m, b+624, b+496, b+480, b+464)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Y+-1) {
		goto G
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto j
	}
	c = b + 624
	goto a
z:
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	R = 4678150396814819328
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	Fn1021(m, b+624, b+400, b+384, b+368)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(T+-1) {
		goto H
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		c = b + 624
		goto a
	}
I:
	h = b + 624
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b2) == 57616 {
		c = h
		goto a
	}
	U = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	Fn1172(m, b+672, b+336, b+320, 132808088)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if w&-129 == 67 {
		c = h
		goto a
	}
	if w < 6 {
		c = h
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	au = 0
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b3) != au) == au {
		c = h
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	Fn1181(m, b+640, b+304, b+288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	c = h
	goto a
H:
	at = b + 624
	if T == 0 {
		c = at
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	bP = Fn2522(m, b+352)
	a = m.M
	if bP == 0 {
		c = at
		goto a
	}
	goto I
j:
	aw = b + 624
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b4) == 57616 {
		c = aw
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	Fn1395(m, b+672, b+432, b+416)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	c = aw
	goto a
G:
	av = b + 624
	if Y == 0 {
		c = av
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
	bT = Fn2522(m, b+448)
	a = m.M
	if bT == 0 {
		c = av
		goto a
	}
	goto j
d:
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b5) == 57616 {
		c = l3
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn1395(m, b+672, b+256, b+240)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	c = l3
	goto a
B:
	if Z == 0 {
		c = l3
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	bV = Fn2522(m, b+272)
	a = m.M
	if bV == 0 {
		c = l3
		goto a
	}
	goto d
	goto d
}
func Fn1402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, H, I, aG, aH, J, aI, aJ, K, L, aK, aL, aM, aN, aO, aP int64
	var N, O, aQ, aR, u, P, aS, Q, R, aT, aU, aV, aW, aX, aY, S int64
	var aZ, a0, a1, a2, h, a3, a4, i, T, U, a5, a6, a7, V, j, W int64
	var a8, a9, ba, bb, X, bc, bd, be, bf, p, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, Y, br, bs, Z, aa, bt, bu, bv, bw, bx, by int64
	var bz, b, ab, ac, v, q, bA, bB, bC, bD, k, bE, ad, r, ae, af int32
	var s, w, l, bF, bG, bH, bI, bJ, bK, ag, d, ah, ai, aj, ak, n int32
	var t, bL, al, am, bM, an, ao, bN, bO, bP, ap, bQ, bR, x, bS, bT int32
	var bU, y, bV, bW, aq, bX, bY, bZ, b0, z, ar, b1, b2, as, b3, A int32
	var b4, b5, at, f, au, b6, b7, B, C, D, g, av, b8, b9, aw, ca int32
	var cb, cc, cd, ax, ce, cf, cg, c, ay, E, ch, ci, cj, ck, cl, o int32
	var cm, cn, co, cp, cq, cr, cs, F, az, ct int32
	var G, aA, cu, cv, cw, aB, cx, cy, cz, aC, aD, cA, aE, aF, cB, cC float64
	_, _, _ = b4, cf, ck
	e = 0
	bz = m.G0
	b = bz - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if H == e {
		goto q
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[6]))))
	v = ab * 12
	q = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if uint32(bA) <= uint32(q) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))) = q + ac
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	bC = 72
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(q)>>4)))) = uint8(bC)
	k = q
s:
	bE = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	r = ad + k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	ae = k + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, ad+ae, int32(0), int32(32))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[6]))))
	w = af * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if uint32(bF) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = l + s
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	bH = -2
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(l)>>4)))) = uint8(bH)
	if s == 0 {
		ag = l
		goto n
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bJ+l, bI, s)
	d = l
u:
	if -1 < k {
		aj = k
		goto v
	}
	G = base.F64_convert_i32_u(k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto w
	}
	ah = 2147483647
x:
	if base.F64_ne(G, G) != 0 {
		goto y
	}
	ai = ah
z:
	aj = ai
v:
	ak = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	t = n + d
	I = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 11
	aA = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aA
	if d == ak {
		goto b
	}
	bL = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if al == bL {
		goto b
	}
	am = int32(uint32(d) >> 4)
	if uint32(d) < uint32(al) {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	an = int32(uint32(d) >> 5)
	ao = bM + an&134217472 + an&224
	aG = *(*int64)(unsafe.Add(a, uint32(ao)))
	aH = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(am))%64))&(aH^-1) == 0 {
		goto B
	}
A:
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
B:
	bP = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bP+am))))
	if ap == 11 {
		goto b
	}
	if ap == 246 {
		goto b
	}
	bQ = 11
	bR = *(*int32)(unsafe.Add(a, _consts[59]))
	x = int32(uint32(d) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+x))))
	switch bS + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
b:
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J == 0 {
		goto d
	}
	if J != 7 {
		goto E
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		goto d
	}
E:
	if H != 6 {
		goto F
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cv) == 57664 {
		goto e
	}
F:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	K = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	Fn1172(m, b+496, b+336, b+320, 132808088)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if z&-129 == 67 {
		goto e
	}
	if z < 6 {
		goto e
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ar = 0
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cw) != ar) == ar {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	Fn1181(m, b+464, b+304, b+288)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
e:
	N = 4674876051187302400
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	Fn1154(m, b+496, b+272, b+256)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(u) != 6 {
		goto G
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	as = 0
	R = P & 4294967295
	if R == 72 {
		B = as
		goto H
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	Fn1545(m, b+432, b+240)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	A = b + 224
	b4 = 0
	b5 = m.G0
	at = 48
	f = b5 - at
	m.G0 = f
	cx = *(*float64)(unsafe.Add(a, uint32(A)))
	aX = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aY
	au = base.I32_trunc_sat_f64_u(cx)
	Fn2613(m, au, 4, f+16)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	b7 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(b6 - b7)
	S = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	aZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = aZ
	Fn2613(m, au, 5, f)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, _consts[60])) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, _consts[61])) = a1
	m.G0 = f + at
	cy = *(*float64)(unsafe.Add(a, uint32(b)+432))
	B = base.I32_trunc_sat_f64_u(cy)
H:
	C = n + B
	cz = *(*float64)(unsafe.Add(a, uint32(l0)))
	D = n + base.I32_trunc_sat_f64_u(cz)
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	g = as
o:
	if R != 72 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if av <= g {
		goto g
	}
	if uint32(av) <= uint32(g) {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(b8) <= uint32(g) {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+b9+g<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
i:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	o = g + 1
j:
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	if base.I32_trunc_sat_f64_u(aB) != 63000 {
		goto K
	}
	if a2 != 11 {
		goto L
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn1020(m, b+480, b+112, b+96, b+80)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	g = o
	goto o
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = aA
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Y+-1) {
		goto M
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto k
	}
c:
	m.G0 = b + 512
	return
q:
	Fn2536(m, 42, 33744)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bD = Fn2538(m, ac, 72)
	a = m.M
	k = bD
	goto s
n:
	d = ag
	goto u
t:
	bK = Fn2538(m, s, 0)
	a = m.M
	ag = bK
	goto n
w:
	ah = -2147483648
	goto x
y:
	ai = 0
	goto z
p:
	bZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
D:
	if d&8191 != 0 {
		goto b
	}
	goto p
C:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[63]))
	y = bU + x*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if bV&8 == bT {
		aq = x
		goto N
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = bW
N:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	bY = base.I32_rem_u_s(d-aq<<13, bX)
	if bY == 0 {
		goto p
	}
	goto b
a:
	return
G:
	Fn2536(m, 42, 33792)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2536(m, 42, 33832)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	goto i
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if a7 != 0 {
		goto O
	}
	if B == 0 {
		goto d
	}
O:
	cf = 0
	cg = m.G0
	c = cg - 16
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = *(*float64)(unsafe.Add(a, _consts[61]))
	E = ay + base.I32_trunc_sat_f64_u(cA)
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(ch) < 5 {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 4 < uint32(ci) {
		goto Q
	}
P:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(c))) = V
f:
	ck = 0
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[60])) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[61])) = a9
	m.G0 = c + 16
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	Fn1016(m, b+496, b+176)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
I:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	Fn1121(m, b+400, b+208)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(cb) < 3 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(cc) <= 2 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+cd)+16))
	if i == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
m:
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(U+-1) {
		goto S
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		o = g
		goto j
	}
	goto g
J:
	if h&4398046511104 != 0 {
		aw = b + 496
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
l:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	goto m
R:
	if i&4398046511104 != 0 {
		ax = b + 352
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
S:
	if U == 0 {
		o = g
		goto j
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	ce = Fn2522(m, b+192)
	a = m.M
	if ce == 0 {
		o = g
		goto j
	}
	goto g
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ay+cj)+32))
	if j == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
		*(*int64)(unsafe.Add(a, uint32(c))) = W
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn2517(m, c, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
K:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	Fn1715(m, b+496, b+160, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	g = o
	goto o
k:
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cB) == 57664 {
		goto c
	}
	Z = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn1172(m, b+496, b+48, b+32, 132808088)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if F&-129 == 67 {
		goto c
	}
	if F < 6 {
		goto c
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+496))
	az = 0
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != az) == az {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn1181(m, b+464, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
M:
	if Y == 0 {
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	cr = Fn2522(m, b+64)
	a = m.M
	if cr == 0 {
		goto c
	}
	goto k
	goto k
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, j, k, F, G, H, I int32
	var J, K, L, l, n, N, O, P, Q, R, S, T, U, o, p, V int32
	var W, X, g, Y, Z, aa, h, ab, ac, ad, i, ae, af, ag, ah int32
	var f, ai, aj, q, ak, al, am, an, ao, ap, aq, ar, as, at, c, au int64
	var av, aw, ax, ay, az, aA, aB, r, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, d, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, e, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var s, t, bu, u, v, bv, bw float64
	_, _, _ = Z, ac, af
	w = m.G0
	b = w - 2816
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+720)) < 131073 {
		goto e
	}
	Fn936(m, b+720)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch z + -11 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 19:
		goto l
	case 20:
		goto m
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn2647(m, b+688, b+128, 37728, 1482704)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	S = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if S == 6 {
		goto n
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn1714(m, b+640, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
b:
	m.G0 = b + 2816
	return
a:
	return
g:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto b
c:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn1468(m, b+704, b+160, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
h:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto b
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	Fn1429(m, b+704, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
o:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561786
	ae = *(*int32)(unsafe.Add(a, _consts[64]))
	af = Fn2510(m, ae, 33561804, i)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561786
	ab = *(*int32)(unsafe.Add(a, _consts[64]))
	ac = Fn2510(m, ab, 33561804, h)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = m.G0
	g = X - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561786
	Y = *(*int32)(unsafe.Add(a, _consts[64]))
	Z = Fn2510(m, Y, 33561804, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	Fn1474(m, l0, b+608, b+592)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	Fn1476(m, l0, b+576, b+560)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aB
	Fn1540(m, b+624, b+544)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(r+-1) {
		goto r
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+624))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto i
	}
	goto d
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn1540(m, b+656, b+336)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(q+-1) {
		goto s
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto c
	}
t:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	Fn2647(m, b+672, b+304, 37728, 1482560)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if C == 6 {
		goto u
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	Fn1714(m, b+640, b+288, b+272, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
v:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	goto g
s:
	if q == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	A = Fn2522(m, b+320)
	a = m.M
	if A == 0 {
		goto c
	}
	goto t
u:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+672))
	j = base.I32_trunc_sat_f64_u(bu)
	k = *(*int32)(unsafe.Add(a, uint32(E+j)))
	if 1845 <= uint32(k) {
		goto q
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	F = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[65])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(j)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto v
i:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	Fn2647(m, b+672, b+512, 37728, 1482632)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if J == 6 {
		goto w
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	Fn1714(m, b+640, b+496, b+480, b+464)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
x:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	goto h
r:
	if r == 0 {
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	H = Fn2522(m, b+528)
	a = m.M
	if H == 0 {
		goto d
	}
	goto i
w:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+672))
	l = base.I32_trunc_sat_f64_u(bv)
	n = *(*int32)(unsafe.Add(a, uint32(L+l)))
	if 1845 <= uint32(n) {
		goto p
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	N = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[65])))
	m.T0[N].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(l)|4294967296, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto x
n:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+688))
	o = base.I32_trunc_sat_f64_u(bw)
	p = *(*int32)(unsafe.Add(a, uint32(U+o)))
	if 1845 <= uint32(p) {
		goto o
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	V = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[65])))
	m.T0[V].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+640, base.I64_extend_i32_u(o)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
