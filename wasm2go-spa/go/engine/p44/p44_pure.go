package p44

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p43"
	"math"
	"unsafe"
)

func Fn117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, r, ag, ah, ai, aj, ak, j, al, s, am, an, ao, ap, aq, ar int64
	var as, at, k, au, av, t, aw, ax, ay, u, az, aA, aB, aC, v, aD int64
	var aE, l, aF, aG, w, x, y, e, z, A, B, aH, d, aI, aJ, aK int64
	var aL int64
	var aM, b, C, c, aN, D, aO, aP, aQ, aR, aS, E, aT, F, G, aU int32
	var aV, aW, aX, H, aY, I, J, aZ, a0, a1, a2, K, a3, L, N, a4 int32
	var a5, a6, a7, a8, a9, O, ba, P, Q, bb, bc, bd, be, bf, bg, R int32
	var bh, bi, bj, bk, S, T, U, n, g, bl, bm, bn, f, h, V, bo int32
	var bp, bq, br int32
	var bs, bt, W, X, bu, Y, Z, bv, o, aa, bw, ab, ac, ad, p, ae float64
	var q, af float64
	i = 0
	aM = m.G0
	b = aM - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	c = C + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	bs = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bs
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	bt = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bt
	if r == i {
		goto j
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	Fn1531(m, b+496, b+272, 67832, b+256, 1401776, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	if j != 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	D = base.I32_trunc_sat_f64_u(W)
	if D != 0 {
		goto l
	}
	X = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = X
	if D == 0 {
		goto n
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	Fn2612(m, b+496, b+240, 4208, 1401848)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	aP = *(*int32)(unsafe.Add(a, uint32(b)+504))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.B2i32(aP != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bu) != 0))
n:
	aQ = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(aQ)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2728)) = s
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2720)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(c)+2712)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	aS = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E == aS {
		goto e
	}
	if uint32(l1) < uint32(E) {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	F = int32(uint32(l1) >> 5)
	G = aT + F&134217472 + F&224
	ao = *(*int64)(unsafe.Add(a, uint32(G)))
	ap = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if ao&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ap^-1) == 0 {
		goto e
	}
o:
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l1)>>9)))) = uint8(aV)
e:
	aW = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(c)+2840)) = 0
	aX = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if H == aX {
		goto f
	}
	if uint32(l1) < uint32(H) {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	I = int32(uint32(l1) >> 5)
	J = aY + I&134217472 + I&224
	aq = *(*int64)(unsafe.Add(a, uint32(J)))
	ar = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ar^-1) == 0 {
		goto f
	}
p:
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(l1)>>9)))) = uint8(a0)
f:
	a1 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(c)+2856)) = 0
	a2 = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if K == a2 {
		goto g
	}
	if uint32(l1) < uint32(K) {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	L = int32(uint32(l1) >> 5)
	N = a3 + L&134217472 + L&224
	as = *(*int64)(unsafe.Add(a, uint32(N)))
	at = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if as&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(at^-1) == 0 {
		goto g
	}
q:
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(l1)>>9)))) = uint8(a5)
g:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(a6)
	a7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2880)) = uint8(a7)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2888)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+2872)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	a8 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(c)+2904)) = k
	a9 = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O == a9 {
		goto h
	}
	if uint32(l1) < uint32(O) {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	P = int32(uint32(l1) >> 5)
	Q = ba + P&134217472 + P&224
	au = *(*int64)(unsafe.Add(a, uint32(Q)))
	av = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(av^-1) == 0 {
		goto h
	}
r:
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(l1)>>9)))) = uint8(bc)
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(t+-1) {
		goto s
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto c
	}
t:
	S = 72
	T = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	n = T * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(bl) <= uint32(g) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = g + U
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(g)>>4)))) = uint8(S)
	f = g
v:
	h = C + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	x = 4643985272004935680
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	Fn2574(m, f, V, b+208)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	z = 4643985272004935680
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(f)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	Fn776(m, b+480, b+192, b+176, b+160, b+144)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn984(m, b+336, b+128, b+112, b+96, b+80)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn2499(m, b+64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 67560)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	X = float64(1)
	goto m
c:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = base.F64_convert_i32_u(base.B2i32(be == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bv) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = o
	aa = float64(0)
	if base.F64_gt(o, aa)|base.F64_lt(o, aa) != 0 {
		goto w
	}
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	bw = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bw
w:
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(u+-1) {
		goto x
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto d
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 512
	return
s:
	if t == 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	bd = Fn2487(m, b+224)
	a = m.M
	if bd != 0 {
		goto t
	}
	goto c
d:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn2612(m, b+496, b+32, 87920, 1401920)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+496))
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l2))) = ad
	if base.I32_wrap_i64(v) == 7 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4607182418800017408
z:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn102(m, b+448, l1, b+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+448))
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ae
	if 2 <= uint64(l+-1) {
		goto A
	}
	q = ae
B:
	af = float64(0)
	if base.F64_gt(q, af)|base.F64_lt(q, af) == 1 {
		goto i
	}
	goto b
x:
	if u == 0 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	bf = Fn2487(m, b+48)
	a = m.M
	if bf != 0 {
		goto b
	}
	goto d
i:
	bj = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2928)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(c)+2920)) = 4607182418800017408
	goto b
A:
	if l == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	bi = Fn2487(m, b)
	a = m.M
	if bi == 0 {
		goto b
	}
	goto i
y:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	R = base.I32_trunc_sat_f64_u(ad)
	if R != 0 {
		goto C
	}
	p = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = p
	if R == 0 {
		q = p
		goto B
	}
	goto z
C:
	p = float64(1)
	goto D
u:
	bn = Fn2503(m, U, S)
	a = m.M
	f = bn
	goto v
}
func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var d, P, Q, R, S, T, U, n, V, W, X, o, f, p, q, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, r, ar, as, at, au, av, aw, s, ax, ay, h, t, az, aA int64
	var aB, aC, aD, u, aE, aF, i, v, aG, aH, aI, aJ, aK, w, aL, aM int64
	var x, aN int64
	var aO, b, aP, aQ, y, g, aR, aS, c, z, k, aT, aU, aV, A, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, l int32
	var a9, ba, B, C, D, E, F, G, H, I, bb, J, K, L, bc, N float64
	var O, e float64
	d = 0
	aO = m.G0
	b = aO - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	Fn2612(m, b+576, b+384, 87856, 1433528)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	Fn2612(m, b+480, b+368, 110944, 1433600)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	y = base.I32_wrap_i64(n)
	if y != 33 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	g = b + 464
	aR = 0
	aS = m.G0
	c = aS - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(b+352)))
	k = z + base.I32_trunc_sat_f64_u(a9)
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if aT == aR {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aU != 0 {
		goto k
	}
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
c:
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	A = base.I32_wrap_i64(q)
	if A == 33 {
		goto l
	}
	if A != 6 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
d:
	m.G0 = c + 48
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	aW = Fn2593(m, b+336, 7560, 8)
	a = m.M
	C = base.F64_convert_i32_s(aW)
n:
	if base.F64_eq(C, float64(0)) != 0 {
		goto o
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn2612(m, b+544, b+80, 110944, 1433672)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn2439(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
p:
	m.G0 = b + 592
	return
a:
	return
i:
	if y == 6 {
		goto q
	}
	B = float64(0)
r:
	C = B
	goto n
k:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(z+aV)))
	if f == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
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
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto d
l:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	ba = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ba))
	goto d
q:
	B = float64(1)
	goto r
o:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	Fn2612(m, b+560, b+320, 328, 1433744)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(r+-1) {
		goto s
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+560))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
	e = float64(1)
b:
	x = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = e
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	goto p
e:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	Fn2612(m, b+544, b+288, 328, 1433816)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	Fn2612(m, b+528, b+272, 67808, 1433888)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(s+-1) {
		goto t
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+528))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto f
	}
	e = float64(1)
	goto b
s:
	F = float64(1)
	if r == 0 {
		e = F
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	a0 = Fn2487(m, b+304)
	a = m.M
	if a0 == 0 {
		e = F
		goto b
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	j = a4 + l1
	bb = *(*float64)(unsafe.Add(a, uint32(j)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bb
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	Fn1689(m, b+448, b+240, b+224, b+208, b+192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(u+-1) {
		goto u
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+448))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto g
	}
	e = float64(1)
	goto b
t:
	I = float64(1)
	if s == 0 {
		e = I
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	a3 = Fn2487(m, b+256)
	a = m.M
	if a3 == 0 {
		e = I
		goto b
	}
	goto f
g:
	bc = *(*float64)(unsafe.Add(a, uint32(j)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bc
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	v = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn1689(m, b+416, b+160, b+144, b+128, b+112)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(w+-1) {
		goto v
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+416))
	O = float64(0)
	l = base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1
h:
	e = base.F64_convert_i32_u(l)
	goto b
u:
	L = float64(1)
	if u == 0 {
		e = L
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	a6 = Fn2487(m, b+176)
	a = m.M
	if a6 == 0 {
		e = L
		goto b
	}
	goto g
v:
	if base.B2i32(w == 0) != 0 {
		l = 1
		goto h
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	a8 = Fn2487(m, b+96)
	a = m.M
	l = base.B2i32(a8 == 0)
	goto h
}
func Fn159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, aM, aN, L, aO, N, z, O, aP, aQ, aR, aS, P, Q, aT, aU int64
	var aV, aW, aX, A, aY, aZ, a0, B, R, a1, a2, a3, a4, a5, a6, S int64
	var T, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var C, U, V, bm, bn, bo, bp int64
	var bq, b, br, g, h, D, bs, W, bt, X, Y, E, j, bu, bv, bw int32
	var bx, k, by, bz, l, Z, aa, ab, e, bA, bB, bC, ac, bD, bE, bF int32
	var ad, bG, ae, af, F, n, bH, bI, bJ, bK, o, bL, bM, p, ag, ah int32
	var ai, c, aj, bN, ak, bO, bP, bQ, al, bR, am, an, G, q, bS, bT int32
	var bU, bV, r, bW, bX, s, ao, ap, aq, bY, ar, bZ, as, at, H, t int32
	var b0, b1, b2, b3, u, b4, b5, v, au, av, aw, f, b6, b7, b8, ax int32
	var ay, b9, ca, cb, az, cc, aA, aB, I, w, cd, ce, cf, cg, x, ch int32
	var ci, y, aC, aD, aE, d, aF, cj, aG, ck, cl, cm, cn, co, cp, cq int32
	var aH, cr, cs, ct int32
	var cu, aI, J, cv, aJ, cw, K, cx, aK, cy, cz, aL float64
	i = 0
	bq = m.G0
	b = bq - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	Fn2612(m, b+384, b+240, 87936, 1176488)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	if base.I32_wrap_i64(L) != 7 {
		goto b
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(cu) != 0 {
		goto b
	}
	N = 37
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	aI = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aI
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+480)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	J = *(*float64)(unsafe.Add(a, uint32(h)+472))
	cv = *(*float64)(unsafe.Add(a, uint32(h)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aI
	W = b + 352
	bt = 5
	X = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[5]))))
	E = X * 12
	j = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	if uint32(bu) <= uint32(j) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = j + Y
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	bw = 7
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(j)>>4)))) = uint8(bw)
	k = j
e:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(k)
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	l = bz + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bt)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	Z = k + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto f
	}
	ab = aa
g:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = g + base.I32_trunc_sat_f64_u(aJ)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bs)
	bA = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bA)
	bB = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(bB)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(D)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = z
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cv
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = J
	bC = 5
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bC)
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if ac != 0 {
		goto h
	}
	bD = Fn2581(m, 95960)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(bD)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	aP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	Fn1456(m, b+304, b+224, 1061720, b+208)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
i:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	ad = b + 336
	bG = 5
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[5]))))
	F = ae * 12
	n = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	if uint32(bH) <= uint32(n) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6]))) = n + af
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	bJ = 7
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(n)>>4)))) = uint8(bJ)
	o = n
k:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_convert_i32_u(o)
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	p = bM + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bG)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bL)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	ag = o + 16
	ah = 2147483647
	if uint32(ag) < uint32(ah) {
		goto l
	}
	ai = ah
m:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ai
	cw = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = g + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(D)
	aj = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = P
	bN = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bN)
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if ak != 0 {
		goto n
	}
	bO = Fn2581(m, 96016)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(bO)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	Fn1456(m, b+304, b+192, 1061792, b+176)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
o:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	al = b + 304
	bR = 2
	am = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[5]))))
	G = am * 12
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	if uint32(bS) <= uint32(q) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))) = q + an
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	bU = 7
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(q)>>4)))) = uint8(bU)
	r = q
q:
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(r)
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bX + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bR)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	ao = r + 16
	ap = 2147483647
	if uint32(ao) < uint32(ap) {
		goto r
	}
	aq = ap
s:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aq
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	aY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	K = *(*float64)(unsafe.Add(a, uint32(b)+384))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	cx = *(*float64)(unsafe.Add(a, uint32(h)+3064))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3072)))
	ar = b + 368
	bZ = 5
	as = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[5]))))
	H = as * 12
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	if uint32(b0) <= uint32(t) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6]))) = t + at
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(t)>>4)))) = uint8(b2)
	u = t
u:
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_convert_i32_u(u)
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = b5 + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(bZ)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	au = u + 16
	av = 2147483647
	if uint32(au) < uint32(av) {
		goto v
	}
	aw = av
w:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aw
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = g + base.I32_trunc_sat_f64_u(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bY)
	b6 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(b6)
	b7 = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(b7)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(A)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = B
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cx
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = K
	b8 = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(b8)
	ax = base.I32_wrap_i64(A)
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if ay != 0 {
		goto x
	}
	b9 = Fn2581(m, 96072)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(b9)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	Fn1456(m, b+304, b+160, 1061864, b+144)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	az = b + 304
	cc = 5
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[5]))))
	I = aA * 12
	w = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	cd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if uint32(cd) <= uint32(w) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = w + aB
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	cf = 7
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(w)>>4)))) = uint8(cf)
	x = w
A:
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_u(x)
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ci + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(cc)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aC = x + 16
	aD = 2147483647
	if uint32(aC) < uint32(aD) {
		goto B
	}
	aE = aD
C:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aE
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	cy = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = g + base.I32_trunc_sat_f64_u(cy)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ax)
	aF = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = S
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aK
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = S
	cj = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cj)
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if aG != 0 {
		goto D
	}
	ck = Fn2581(m, 96128)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ck)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Fn1456(m, b+304, b+128, 1061936, b+112)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
E:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	Fn1531(m, b+304, b+96, 4208, b+80, 1062008, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if co == 0 {
		goto F
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	Fn1531(m, b+304, b+64, 87936, b+48, 1176560, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	Fn2612(m, b+304, b+32, 87824, 1176632)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l2))) = U
	V = C & 4294967295
	if V != 7 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = base.I32_trunc_sat_f64_u(cz)
	if aH != 0 {
		goto H
	}
	aL = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aL
	if aH != 0 {
		goto c
	}
b:
	m.G0 = b + 400
	return
a:
	return
J:
	Fn2501(m, 42, 67560)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2501(m, 42, 67560)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = Fn2503(m, Y, 7)
	a = m.M
	k = bx
	goto e
f:
	ab = Z
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ac)
	goto i
j:
	bK = Fn2503(m, af, 7)
	a = m.M
	o = bK
	goto k
l:
	ai = ag
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ak)
	goto o
p:
	bV = Fn2503(m, an, 7)
	a = m.M
	r = bV
	goto q
r:
	aq = ao
	goto s
t:
	b3 = Fn2503(m, at, 7)
	a = m.M
	u = b3
	goto u
v:
	aw = au
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ay)
	goto y
z:
	cg = Fn2503(m, aB, 7)
	a = m.M
	x = cg
	goto A
B:
	aE = aC
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aG)
	goto E
c:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn1531(m, b+304, b+16, 87936, b, 1176704, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	if V == 0 {
		goto J
	}
	goto c
H:
	aL = float64(1)
	goto I
}
func Fn195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, B, C, D, ax, ay, az, aA, aB, E, g, F, G, aC, aD, aE int64
	var aF, aG, aH, H, I, u, aI, aJ, J, K, L, N, O, aK, v, aL int64
	var aM, aN, aO, aP, P, aQ, aR, Q, aS, aT, aU, R, S, T, aV, aW int64
	var aX, U, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, V int64
	var bb, b, e, d, bc, w, h, bd, be, c, W, x, bf, bg, bh, X int32
	var bi, Y, i, k, Z, aa, y, l, bj, bk, bl, bm, j, bn, ab, n int32
	var ac, bo, bp, bq, ad, br, ae, af, bs, bt, bu, bv, ag, o, bw, p int32
	var z, bx, ah, ai, aj, by, bz, ak, bA, al, am, A, q, bB, bC, bD int32
	var bE, r, bF, bG, s, an, ao, ap, t, aq, ar, bH, as, bI, bJ, bK int32
	var bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, at, au, bU, bV, av, bW, bX, bY, aw float64
	f = 0
	bb = m.G0
	b = bb - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	bN = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	bO = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bO
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	bP = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	Fn193(m, b+384, b+304, b+288, b+272)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bQ
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(w)
	if w != 33 {
		goto h
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	h = b + 368
	bd = 0
	be = m.G0
	c = be - 48
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, uint32(b+256)))
	x = W + base.I32_trunc_sat_f64_u(bR)
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if bf == bd {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bg != 0 {
		goto j
	}
i:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
b:
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	X = base.I32_wrap_i64(G)
	if X == 33 {
		goto k
	}
	if X != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
d:
	m.G0 = c + 48
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	bi = Fn2593(m, b+240, 7560, 8)
	a = m.M
	Y = base.B2i32(bi == 0)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(Y)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	bT = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(bT, float64(0)) != 0 {
		goto e
	}
	I = 37
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	k = e + i
	at = *(*float64)(unsafe.Add(a, uint32(k)+3336))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+3344)))
	if u != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(at) != 0 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[5]))))
	y = Z * 12
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(bj) <= uint32(l) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = l + aa
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(l)>>4)))) = uint8(bl)
	j = l
o:
	bn = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ab + j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	ac = j + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, ab+ac, int32(0), int32(32))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn2575(m, j, 0, b+192)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+j))) = 1
	J = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(j)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	Fn1369(m, b+384, b+176, b+160, b+144)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+384))
	v = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(k)+3344)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(k)+3336)) = au
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto c
	}
	bq = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad == bq {
		goto c
	}
	if uint32(i) < uint32(ad) {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = int32(uint32(i) >> 5)
	af = br + ae&134217472 + ae&224
	aL = *(*int64)(unsafe.Add(a, uint32(af)))
	aM = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if aL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(aM^-1) == 0 {
		goto c
	}
p:
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(i)>>9)))) = uint8(bt)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = au
e:
	bU = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bU
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	Fn2612(m, b+480, b+128, 90864, 1150568)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ag = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aR == 7 {
		goto q
	}
	o = ag
r:
	if o == 0 {
		p = ag
		goto s
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e+o)+6)))
	p = bw
s:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+488)))
	av = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if p == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+p<<2&28)+uint32(_consts[16])))
	if int32(uint32(z)>>16) != p {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	ah = e + bx
	ai = z & 65535
	aj = ai << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	bW = *(*float64)(unsafe.Add(a, uint32(ah+aj+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bW
t:
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	bX = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bX
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	Fn2612(m, b+432, b+96, 4392, 1150712)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	ak = b + 400
	bA = 2
	al = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[5]))))
	A = al * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if uint32(bB) <= uint32(q) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = q + am
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	bD = 7
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(q)>>4)))) = uint8(bD)
	r = q
v:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(r)
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bG + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bA)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	an = r + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto w
	}
	ap = ao
x:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ap
	bY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	t = e + base.I32_trunc_sat_f64_u(bY)
	aq = base.B2i32(Q == 7) & base.B2i32(base.I32_trunc_sat_f64_u(av) == 0)
	if aq != 0 {
		goto y
	}
	ar = base.I32_wrap_i64(Q)
z:
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(ar)
	if aq != 0 {
		goto A
	}
	aw = av
B:
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = aw
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bH)
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if as != 0 {
		goto C
	}
	bI = Fn2581(m, 91728)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(bI)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn1456(m, b+384, b+80, 1060280, b+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn1689(m, b+384, b+48, b+32, b+16, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bM == 0 {
		goto E
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
F:
	m.G0 = b + 512
	return
a:
	return
h:
	Y = base.B2i32(w != 6)
	goto m
j:
	bh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = *(*int64)(unsafe.Add(a, uint32(W+bh)))
	if g == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn2482(m, c+32, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto d
k:
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aE
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bS = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bS))
	goto d
f:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	Fn1707(m, b+416, b+224, b+208)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
n:
	bm = Fn2503(m, aa, 72)
	a = m.M
	j = bm
	goto o
q:
	o = base.I32_trunc_sat_f64_u(bV)
	goto r
g:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	Fn1525(m, b+384, b+112, 91624, 1150640)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto t
u:
	bE = Fn2503(m, am, 7)
	a = m.M
	r = bE
	goto v
w:
	ap = an
	goto x
y:
	ar = -61
	goto z
A:
	aw = float64(0)
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(as)
	goto D
E:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto F
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, W, b, d, i, X, j, n, Y, s, t, u, Z, aa, ab, ac int32
	var ad, ae, af, v, g, ag, ah, c, w, o, ai, aj, ak, x, al, am int32
	var y, an, z, p, A, e, ao, k, q, ap, B, C, D, E, aq, F int32
	var ar, G, H, as, at, au, av, aw, ax int32
	var h, ay, az, aA, aB, l, aC, aD, aE, aF, aG, I, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, J, f, K, L, aT, aU, aV, aW int64
	var aX, N, O, aY, aZ, P, a0, a1, a2, a3, a4, a5, a6, a7, a8, Q int64
	var a9, ba, R, S, T, U, bb, bc, V, bd float64
	r = 0
	h = 0
	W = m.G0
	b = W - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ay == 7 {
		goto n
	}
	i = r
o:
	if i == 0 {
		j = r
		goto p
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = X
p:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	s = d + Y
	t = n & 65535
	u = t << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	ba = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ba
q:
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	if 1 < uint64(l+-1) {
		goto r
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+288))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto f
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto s
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
t:
	m.G0 = b + 336
	return
n:
	i = base.I32_trunc_sat_f64_u(a9)
	goto o
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn1525(m, b+320, b+208, 82336, 1105352)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto q
	}
a:
	return
u:
	Fn2501(m, 42, 67560)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 67560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	Fn2612(m, b+272, b+176, 82496, 1105424)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(I+-1) {
		goto w
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto g
	}
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn2612(m, b+256, b+96, 82520, 1105568)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch v {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 33:
		goto D
	case 67:
		goto i
	default:
	}
	if v == 195 {
		goto i
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665051914793123840
b:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	al = Fn2593(m, b+64, 82480, 7)
	a = m.M
	if al != 0 {
		goto j
	}
	if base.I32_wrap_i64(l) == 0 {
		goto v
	}
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1531(m, b+320, b+48, 82520, b+32, 1105640, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
j:
	P = 37
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	y = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(y)
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an == 0 {
		goto u
	}
	z = d + y
	V = *(*float64)(unsafe.Add(a, uint32(z)+1096))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(p) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = V
	A = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a0 == 7 {
		goto E
	}
	e = A
F:
	if e == 0 {
		k = A
		goto G
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	k = ao
G:
	if k == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(q)>>16) != k {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	B = d + ap
	C = q & 65535
	D = 3
	E = C << (uint(D) % 32)
	*(*float64)(unsafe.Add(a, uint32(B+E+q&65528)+8)) = V
	*(*uint8)(unsafe.Add(a, uint32(B+C+E&524224))) = uint8(p)
	if uint32(p&255) < uint32(D) {
		goto c
	}
	aq = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F == aq {
		goto l
	}
	if uint32(e) < uint32(F) {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	G = int32(uint32(e) >> 5)
	H = ar + G&134217472 + G&224
	a1 = *(*int64)(unsafe.Add(a, uint32(H)))
	a2 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if a1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(a2^-1) == 0 {
		goto l
	}
H:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(e)>>9)))) = uint8(at)
l:
	goto c
r:
	if l == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aa = Fn2487(m, b+192)
	a = m.M
	if aa == 0 {
		goto c
	}
	goto f
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	Fn2612(m, b+256, b+144, 82496, 1105496)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	Fn1693(m, b+320, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
w:
	if I == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	ac = Fn2487(m, b+160)
	a = m.M
	if ac == 0 {
		goto h
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4642648265865560064
	goto b
D:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	g = b + 240
	ag = 0
	ah = m.G0
	c = ah - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(b+80)))
	o = w + base.I32_trunc_sat_f64_u(bb)
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if ai == ag {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aj != 0 {
		goto J
	}
I:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
d:
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	aT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	x = base.I32_wrap_i64(L)
	if x == 33 {
		goto K
	}
	if x != 6 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
m:
	m.G0 = c + 48
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679407688361181184
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665034322607079424
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4657900691166068736
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679406588849553408
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658340495817179136
	goto b
J:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(w+ak)))
	if f == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
L:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto m
K:
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aV
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	bc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bc))
	goto m
E:
	e = base.I32_trunc_sat_f64_u(bd)
	goto F
k:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn1531(m, b+320, b+16, 82432, b, 1105712, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
s:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto t
}
func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, J, K, L, i, N, O, j, P, Q, R, k, S, T, l int64
	var U, V, W, X, n, o, p, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var q, r, s, t, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, u int64
	var v, w, as, at, au, av, aw, ax, ay, x, y, az, aA, z, aB, aC int64
	var aD, A, B, aE, aF, C int64
	var aG, b, g, d, aH, aI, aJ, aK, D, aL, aM, aN, aO, aP, aQ, e int32
	var aR, f, E, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, F, G, a1, a2, H, I, a3, a4, a5, a6, a7 float64
	c = 0
	aG = m.G0
	b = aG - 752
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	J = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	Fn1686(m, b+608, b+496, b+480)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(i+-1) {
		goto f
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+608))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto b
	}
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
h:
	m.G0 = b + 752
	return
a:
	return
b:
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	Fn1707(m, b+592, b+448, b+432)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	D = g + aK
	k = int64(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	a2 = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = a2
	if k != 6 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	Fn1507(m, b+576, b+320)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(l+-1) {
		goto j
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+576))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto d
	}
e:
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a6
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	e = Fn2481(m, aQ, 72)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = g + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	Fn2575(m, e, E, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn2575(m, e, 1, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(e)
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	as = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn1138(m, b+672, b+160, b+144, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aV != 32 {
		goto m
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	x = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1421(m, b+592, b+32, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
f:
	if i == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	aI = Fn2487(m, b+464)
	a = m.M
	if aI != 0 {
		goto c
	}
	goto b
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	Fn2612(m, b+592, b+416, 69336, 1474064)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a4
	q = *(*int64)(unsafe.Add(a, uint32(b)+600))
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a5
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	Fn2439(m, b+688, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto l
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Fn2612(m, b+656, b+288, 69336, 1218320)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a3
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	ac = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	Fn2439(m, b+672, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto k
j:
	if l == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	aL = Fn2487(m, b+304)
	a = m.M
	if aL == 0 {
		goto e
	}
	goto d
m:
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	Fn2612(m, b+592, b+112, 31232, 1474136)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a7
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn1689(m, b+592, b+96, b+80, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto c
g:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto h
}
func Fn287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, R, S, s, t, T, U, j, V, W, u, v, w, x, e, X int64
	var Y, Z, aa, ab, y, k, ac, ad, z, A, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, B, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, C int64
	var aC, b, l, D, n, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, E, aR, F, G, o, f, aS, aT, aU, aV, g, aW, aX int32
	var h, H, I, J, d, aY, aZ, K, a0, a1, a2, a3, a4 int32
	var p, L, q, N, a5, O, P, a6, r, a7, i, Q, a8, a9 float64
	c = 0
	aC = m.G0
	b = aC - 528
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	D = l + l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D)+32)))
	p = *(*float64)(unsafe.Add(a, uint32(D)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto h
	}
	L = float64(0)
	if base.F64_gt(p, L)|base.F64_lt(p, L) != 1 {
		goto c
	}
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 0 {
		goto i
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
j:
	m.G0 = b + 528
	return
c:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	t = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	Fn1510(m, b+496, b+304, -731454806)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	Fn2612(m, b+512, b+288, 86768, 1314152)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+512))
	j = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = q
	if 1 < uint64(j+-1) {
		goto k
	}
	N = float64(0)
	if base.F64_gt(q, N)|base.F64_lt(q, N) != 1 {
		goto d
	}
	goto b
h:
	if n&255 == 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	aD = Fn2487(m, b+320)
	a = m.M
	if aD != 0 {
		goto b
	}
	goto c
a:
	return
d:
	u = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Fn1510(m, b+512, b+256, -731454806)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	Fn2612(m, b+512, b+240, 106096, 1314224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a5
	e = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	if 1 < uint64(e+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+480))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto e
	}
f:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = a7
m:
	k = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = i
	if 1 < uint64(k+-1) {
		goto n
	}
	Q = float64(0)
	if base.F64_gt(i, Q)|base.F64_lt(i, Q) == 1 {
		goto g
	}
	goto b
k:
	if j == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	aG = Fn2487(m, b+272)
	a = m.M
	if aG != 0 {
		goto b
	}
	goto d
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	Fn2612(m, b+512, b+208, 86024, 1314296)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.B2i32(y == 0) == 0 {
		goto o
	}
	r = float64(0)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = r
	i = r
	goto m
l:
	if e == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aJ = Fn2487(m, b+224)
	a = m.M
	if aJ == 0 {
		goto f
	}
	goto e
o:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	r = base.F64_convert_i32_u(base.B2i32(y != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a6) != 0))
	goto p
g:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	A = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn1510(m, b+464, b+176, -731454806)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn2612(m, b+448, b+160, 105904, 1314368)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn2612(m, b+432, b+144, 86024, 1314440)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn2612(m, b+416, b+128, 106112, 1314512)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn1693(m, b+512, b+112, b+96)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+520))
	E = b + 400
	aR = 3
	F = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	o = F * 12
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(aS) <= uint32(f) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = f + G
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = 7
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(f)>>4)))) = uint8(aU)
	g = f
r:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(g)
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aX + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aR)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aW)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	H = g + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto s
	}
	J = I
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = l + base.I32_trunc_sat_f64_u(a9)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ao)
	aY = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(aY)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4682016829453893632
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4682029473837613056
	aZ = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aZ)
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if K != 0 {
		goto u
	}
	a0 = Fn2581(m, 106160)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(a0)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	Fn1456(m, b+512, b+80, 1068920, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
v:
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn1689(m, b+512, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
n:
	if k == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	aL = Fn2487(m, b+192)
	a = m.M
	if aL == 0 {
		goto b
	}
	goto g
q:
	aV = Fn2503(m, G, 7)
	a = m.M
	g = aV
	goto r
s:
	J = H
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(K)
	goto v
i:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto j
}
func Fn292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, u, am, an, ao, ap, v, aq, ar, as, at, au, w, d, x, y int64
	var z, A, av, aw, ax, ay, B, az, aA, aB, aC, aD, C, D, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, E, F, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, G, a0, a1, a2, H, I, a3, a4, a5, a6 int64
	var a7, a8 int64
	var a9, b, ba, bb, bc, p, J, K, q, h, bd, be, bf, bg, f, bh int32
	var L, i, N, bi, g, r, bj, c, O, bk, P, s, bl, bm, bn, bo int32
	var bp, bq, br, bs, j, Q, R, S, bt, bu, T, bv, U, V, bw, bx int32
	var by, W, bz, X, Y, t, k, bA, bB, bC, bD, l, bE, bF, n, Z int32
	var aa, ab, o, bG, bH, ac, bI, bJ, bK, bL, bM, bN int32
	var ad, ae, af, bO, bP, ag, ah, bQ, ai, aj, ak, al, bR float64
	e = 0
	a9 = m.G0
	b = a9 - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(u+-1) {
		goto l
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto g
	}
h:
	Fn2501(m, 42, 106728)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	Fn1266(m, b+544, b+352)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	q = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(bd) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = h + K
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = 72
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(h)>>4)))) = uint8(bf)
	f = h
n:
	bh = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	i = L + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	N = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	base.MemoryFill(m, L+N, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(p+f))) = 0
	af = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = af
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	Fn1085(m, b+480, b+336, b+320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	g = b + 464
	r = b + 304
	bj = m.G0
	c = bj - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if O == 6 {
		goto o
	}
	if O != 33 {
		goto p
	}
	bk = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(r)))
	s = P + base.I32_trunc_sat_f64_u(bO)
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if bl == bk {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bm != 0 {
		goto r
	}
q:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
f:
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	Fn1221(m, g, c)
	a = m.M
i:
	m.G0 = c + 48
	A = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(A+-1) {
		goto s
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto j
	}
k:
	Fn2501(m, 42, 106440)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if u == 0 {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	ba = Fn2487(m, b+368)
	a = m.M
	if ba == 0 {
		goto h
	}
	goto g
a:
	return
m:
	bg = Fn2503(m, K, 72)
	a = m.M
	f = bg
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, uint32(r)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(bP))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(bq)>>4) & 1)
	goto i
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
r:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = *(*int64)(unsafe.Add(a, uint32(P+bn)))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
		goto f
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto f
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
j:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = af
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Fn2446(m, b+528, b+272, b+256, b+240, b+224)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Q = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bQ) != Q) == Q {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if D != 1 {
		goto t
	}
	if C != 1 {
		goto c
	}
	if base.F64_ne(aj, ai) != 0 {
		goto c
	}
b:
	W = b + 480
	bz = 2
	X = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[5]))))
	t = X * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(bA) <= uint32(k) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = k + Y
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	bC = 7
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(k)>>4)))) = uint8(bC)
	l = k
v:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(l)
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bF + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bz)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	Z = l + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto w
	}
	ab = aa
x:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ab
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	bR = *(*float64)(unsafe.Add(a, uint32(b)+544))
	o = p + base.I32_trunc_sat_f64_u(bR)
	bG = 7
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 0
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bH)
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	if ac != 0 {
		goto y
	}
	bI = Fn2581(m, 106784)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(bI)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	Fn1456(m, b+480, b+64, 1069424, b+48)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
z:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	I = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn1265(m, b+480, b+32, b+16, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	m.G0 = b + 560
	return
s:
	if A == 0 {
		goto k
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	br = Fn2487(m, b+288)
	a = m.M
	if br == 0 {
		goto k
	}
	goto j
c:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	Fn2612(m, b+512, b+176, 328, 1317176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	T = j + -6
	if 27 < uint32(T) {
		goto d
	}
	if int32(1)<<(uint(T)%32)&134217731 == 0 {
		goto d
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	Fn1251(m, b+432, b+160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+432))
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	al = *(*float64)(unsafe.Add(a, uint32(b)+512))
	F = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if F != 1 {
		goto A
	}
	if E != 1 {
		goto e
	}
	if base.F64_eq(ak, al) != 0 {
		goto d
	}
e:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aX
	goto b
t:
	R = base.I32_wrap_i64(C)
	S = base.I32_wrap_i64(D)
	if S&-129 != 67 {
		goto B
	}
	if R&-129 == 67 {
		goto C
	}
B:
	if S != R {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aj) != base.I32_trunc_sat_f64_u(ai) {
		goto c
	}
	goto b
C:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	bt = Fn2594(m, b+208, b+192)
	a = m.M
	if bt != 0 {
		goto b
	}
	goto c
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	Fn1251(m, b+416, b+112)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn1133(m, b+480, b+96, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto e
A:
	U = base.I32_wrap_i64(E)
	V = base.I32_wrap_i64(F)
	if V&-129 != 67 {
		goto D
	}
	if U&-129 == 67 {
		goto E
	}
D:
	if V != U {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ak) == base.I32_trunc_sat_f64_u(al) {
		goto d
	}
	goto e
E:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	bw = Fn2594(m, b+144, b+128)
	a = m.M
	if bw == 0 {
		goto e
	}
	goto d
u:
	bD = Fn2503(m, Y, 7)
	a = m.M
	l = bD
	goto v
w:
	ab = Z
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ac)
	goto z
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, C, D, ax, E, F, ay, az, G, q, r, e, H, aA, aB int32
	var I, aC, J, aD, K, L, N, f, d, s, aE, aF, O, aG, aH, aI int32
	var P, aJ, Q, R, t, g, aK, aL, aM, aN, h, aO, aP, i, S, T int32
	var U, V, aQ, W, X, u, j, aR, aS, aT, aU, k, aV, aW, l, Y int32
	var Z, aa, n, aX, ab, aY, aZ, a0, a1, ac, a2, ad, ae, a3, a4, a5 int32
	var a6, a7, a8, v, w, x, a9, ba, bb, af, bc, bd, be, ag, ah, y int32
	var ai, aj, bf, z, bg, bh, bi int32
	var c, bj, bk, A, o, ak, bl, bm, al, am, bn, bo, bp, bq, br, bs int64
	var bt, an, bu, bv, bw, ao, bx, by, bz, bA, ap, p, bB, bC, bD, bE int64
	var bF, aq, bG, bH, bI, bJ, bK, bL, bM, ar, as, bN, bO, bP int64
	var B, at, au, bQ, bR, av, bS, bT, bU float64
	_, _, _, _, _ = ax, az, aA, a9, bh
	aw = m.G0
	b = aw - 624
	m.G0 = b
	C = -1
	D = 0
j:
	if C == 1 {
		N = D
		goto d
	}
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	ax = 0
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	F = E + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = F
	ay = *(*int32)(unsafe.Add(a, _consts[26]))
	if E < ay {
		J = F
		goto e
	}
	az = 0
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	if G <= q {
		H = q
		goto k
	}
	r = q
l:
	if r != 0 {
		goto m
	}
	e = 8
n:
	if e < G {
		r = e
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = e
	H = e
k:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	I = Fn906(m, aB, H*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = I
	if I != 0 {
		goto o
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bi + -1
	m.G0 = b + 624
	return
q:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto f
a:
	be = int32(m.ExcTag)
	bN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if be == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
d:
	if N != 0 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto u
	}
	at = float64(0)
	if base.F64_gt(B, at)|base.F64_lt(B, at) != 1 {
		goto b
	}
g:
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	bT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	bG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	Fn2612(m, b+576, b+40, 66960, 1074680)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 0 {
		goto q
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	v = b + 24
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w < 6 {
		goto h
	}
	if w&2147483519 == 67 {
		goto h
	}
	bU = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bU) != 0) != 0 {
		x = v
		goto v
	}
h:
	x = b + 8
v:
	bL = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto f
e:
	aD = *(*int32)(unsafe.Add(a, _consts[27]))
	K = aD + J*164 + -164
	L = b + 316
	if L == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = 0
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	J = aC
	goto e
m:
	e = r << 1
	goto n
w:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ba + -1
	ar = *(*int64)(unsafe.Add(a, _consts[28]))
	as = *(*int64)(unsafe.Add(a, _consts[29]))
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	af = bb + l1
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	Fn2499(m, b+296)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto p
b:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	au = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = au
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	O = f + aF
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	bQ = *(*float64)(unsafe.Add(a, uint32(O)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	bl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	Fn1682(m, b+528, b+264, b+248, b+232)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Fn1683(m, b+512, b+216, b+200)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	Fn1683(m, b+496, b+184, b+168)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = b + 384
	aJ = 2
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[5]))))
	t = Q * 12
	g = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(aK) <= uint32(g) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = g + R
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(g)>>4)))) = uint8(aM)
	h = g
y:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(h)
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aP + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aJ)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	S = h + 16
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto z
	}
	U = T
A:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	bt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+384))
	V = b + 480
	aQ = 2
	W = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[5]))))
	u = W * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(aR) <= uint32(j) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = j + X
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	aT = 7
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(j)>>4)))) = uint8(aT)
	k = j
C:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(k)
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aW + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aQ)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aV)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	Y = k + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto D
	}
	aa = Z
E:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aa
	av = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = f + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bR
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aX)
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if ab != 0 {
		goto F
	}
	aY = Fn2581(m, 67080)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aY)
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn1456(m, b+352, b+152, 1052360, b+136)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
G:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = av
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto c
	}
	a1 = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac == a1 {
		goto c
	}
	if uint32(l1) < uint32(ac) {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = int32(uint32(l1) >> 5)
	ae = a2 + ad&134217472 + ad&224
	bx = *(*int64)(unsafe.Add(a, uint32(ae)))
	by = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(by^-1) == 0 {
		goto c
	}
H:
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(l1)>>9)))) = uint8(a4)
c:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	Fn2612(m, b+464, b+120, 66960, 1052432)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	bS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bS
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn1689(m, b+336, b+104, b+88, b+72, b+56)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto g
u:
	if s&255 == 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	aE = Fn2487(m, b+280)
	a = m.M
	if aE != 0 {
		goto g
	}
	goto b
x:
	aN = Fn2503(m, R, 7)
	a = m.M
	h = aN
	goto y
z:
	U = S
	goto A
B:
	aU = Fn2503(m, X, 7)
	a = m.M
	k = aU
	goto C
D:
	aa = Y
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ab)
	goto G
r:
	ag = int32(bN)
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	y = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = b + 316
	aj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aj == 0 {
		goto i
	}
	if ai == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if bf == ai {
		goto I
	}
	z = 0
J:
	if z != 0 {
		goto K
	}
	Fn20(m, y, ah)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	C = z
	D = ah
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	z = aj
	goto J
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, r, T, U, V, W, X, Y, s, t, u, Z, aa, ab, ac, v int64
	var ad, ae, af, ag, w, x, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, e, ax, k, y, ay, az, l, aA, aB, aC int64
	var aD, h, aE, aF, aG, aH, z int64
	var aI, b, n, c, aJ, aK, aL, aM, A, aN, B, C, aO, aP, D, o int32
	var aQ, aR, i, aS, aT, E, aU, F, G, aV, aW, aX, aY, aZ, H, a0 int32
	var I, J, a1, a2, K, j, a3, a4, a5, a6, a7, a8, L, f, a9, ba int32
	var bb, N, bc, bd, be, bf, bg int32
	var bh, bi, O, bj, P, p, Q, d, R, bk, S, bl, q float64
	g = 0
	aI = m.G0
	b = aI - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	bh = *(*float64)(unsafe.Add(a, uint32(c)+2232))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2240)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bh
	if r != 1 {
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
m:
	bi = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2240)) = uint8(aK)
	O = base.F64_add(bi, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+2232)) = O
	if base.F64_ne(O, float64(0)) != 0 {
		goto b
	}
	aL = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2304)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(c)+2296)) = 0
	aM = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A == aM {
		goto e
	}
	if uint32(l1) < uint32(A) {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	B = int32(uint32(l1) >> 5)
	C = aN + B&134217472 + B&224
	X = *(*int64)(unsafe.Add(a, uint32(C)))
	Y = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if X&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(Y^-1) == 0 {
		goto e
	}
n:
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(l1)>>9)))) = uint8(aP)
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2224)))
	if D != 7 {
		goto o
	}
	bj = *(*float64)(unsafe.Add(a, uint32(c)+2216))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto b
	}
o:
	P = base.F64_convert_i32_u(l1)
	p = *(*float64)(unsafe.Add(a, uint32(c)+2264))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2272)))
	s = base.I64_extend_i32_u(o)
	if o != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		i = D
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
r:
	t = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Fn1531(m, b+352, b+208, 68536, b+192, 1111256, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2224)))
	i = aR
q:
	aS = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2224)) = uint8(aS)
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2216))
	*(*int64)(unsafe.Add(a, uint32(c)+2216)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(i) & 255
	aT = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E == aT {
		goto f
	}
	if uint32(l1) < uint32(E) {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	F = int32(uint32(l1) >> 5)
	G = aU + F&134217472 + F&224
	ab = *(*int64)(unsafe.Add(a, uint32(G)))
	ac = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if ab&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ac^-1) == 0 {
		goto f
	}
s:
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(l1)>>9)))) = uint8(aW)
f:
	aX = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2272)) = uint8(aX)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2264)) = v
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2256)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(c)+2248)) = v
	aZ = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if H == aZ {
		goto g
	}
	if uint32(l1) < uint32(H) {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	I = int32(uint32(l1) >> 5)
	J = a0 + I&134217472 + I&224
	ad = *(*int64)(unsafe.Add(a, uint32(J)))
	ae = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ae^-1) == 0 {
		goto g
	}
t:
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(l1)>>9)))) = uint8(a2)
g:
	K = base.I32_trunc_sat_f64_u(Q)
	j = n + K
	d = float64(0)
u:
	if i&255 == 72 {
		goto v
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn1690(m, b+352, b+176)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+352))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = R
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	if w != x {
		goto w
	}
	if base.F64_lt(d, R) != 0 {
		goto h
	}
b:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto x
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
y:
	m.G0 = b + 368
	return
l:
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	Fn989(m, b+336, b+224)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto m
	}
a:
	return
z:
	Fn2501(m, 42, 67560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	if o == 0 {
		goto z
	}
	goto r
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn1693(m, b+352, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto u
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(d, base.F64_convert_i32_u(a8)) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(d)
A:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(a9) <= uint32(f) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ba) <= uint32(f) {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+bb+f<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto B
	}
	l = 1
	q = base.F64_reinterpret_i64(e)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	if i&127 != 67 {
		goto C
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn1086(m, b+352, b+96, b+80)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	goto c
w:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	a4 = Fn2606(m, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != -1 {
		goto b
	}
	goto h
C:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn1683(m, b+352, b+128, b+112)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	goto c
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto D
	}
	L = 0
E:
	f = L
	goto A
D:
	L = -1
	goto E
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	Fn1683(m, b+304, b+64, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(K)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn1583(m, b+352, b+32, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+352))
	l = az
	q = bl
	goto k
B:
	if e&4398046511104 == 0 {
		goto F
	}
	N = b + 352
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = ax
	S = bk
G:
	if base.I32_wrap_i64(k) != 0 {
		l = k
		q = S
		goto k
	}
	goto d
F:
	k = int64(uint64(e)>>43) & 255
	S = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto G
x:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto y
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, q, ac, r, ad, ae, af, ag, ah, s, t, ai, aj, ak, al, u int64
	var am, an, ao, v, d, w, x, ap, aq, ar, as, at, au, av, aw, ax int64
	var y, ay, az, z, A, aA, aB, B, C, D, E, i, aC, aD, aE, F int64
	var G, aF, aG, aH, aI, H, I, aJ, aK, J, aL, aM, aN, K, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, b, a0, f, a1, a2, a3, a4, a5, L, g, a6, a7, c, N, j int32
	var a8, a9, ba, O, bb, bc, bd, be, bf, bg, P, Q, bh, bi, bj, R int32
	var S, T, bk, bl, k, l, n, bm int32
	var U, bn, bo, bp, bq, V, o, br, bs, W, X, Y, Z, bt, h, aa float64
	var p, ab, bu float64
	e = 0
	aZ = m.G0
	b = aZ - 624
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	U = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	f = a0 + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2752)))
	bn = *(*float64)(unsafe.Add(a, uint32(f)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	Fn2612(m, b+560, b+384, 67832, 1454984)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bo
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	ad = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	Fn2612(m, b+592, b+368, 70488, 1455056)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	Fn1693(m, b+576, b+352, b+336)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	Fn1683(m, b+560, b+320, b+304)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn2612(m, b+480, b+288, 31232, 1455128)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	L = base.I32_wrap_i64(u)
	if L != 33 {
		goto g
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	g = b + 464
	a6 = 0
	a7 = m.G0
	c = a7 - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*float64)(unsafe.Add(a, uint32(b+272)))
	j = N + base.I32_trunc_sat_f64_u(bp)
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == a6 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a9 != 0 {
		goto i
	}
h:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
c:
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	O = base.I32_wrap_i64(x)
	if O == 33 {
		goto j
	}
	if O != 6 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
e:
	m.G0 = c + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	bb = Fn2593(m, b+256, 7560, 8)
	a = m.M
	o = base.F64_convert_i32_s(bb)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = o
	if base.F64_eq(o, float64(0)) != 0 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	Fn317(m, b+480, l1, b+240)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	br = *(*float64)(unsafe.Add(a, uint32(b)+480))
	y = aw
	W = br
n:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = W
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	Fn2612(m, b+480, b+224, 70488, 1455200)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	Fn1693(m, b+480, b+208, b+192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn1683(m, b+608, b+176, b+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	X = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	if i != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	Fn2612(m, b+528, b+144, 87936, 1455272)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
q:
	Y = *(*float64)(unsafe.Add(a, uint32(b)+576))
	F = *(*int64)(unsafe.Add(a, uint32(b)+616))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+608))
	G = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if G != 1 {
		goto r
	}
	if F != 1 {
		goto b
	}
	if base.F64_ne(Y, Z) != 0 {
		goto b
	}
d:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bl == 0 {
		goto s
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto f
	}
	if l&2147483519 == 67 {
		goto f
	}
	bu = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bu) != 0) != 0 {
		n = k
		goto t
	}
f:
	n = b
t:
	aV = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
u:
	m.G0 = b + 624
	return
a:
	return
g:
	if L == 6 {
		goto v
	}
	V = float64(0)
w:
	o = V
	goto l
i:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int64)(unsafe.Add(a, uint32(N+ba)))
	if d == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto e
j:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	bq = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bq))
	goto e
v:
	V = float64(1)
	goto w
m:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+560))
	y = ax
	W = bs
	goto n
p:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 0
	goto q
x:
	Fn2501(m, 42, 67560)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	bt = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bt
	if H == 0 {
		goto x
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	J = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn1139(m, b+512, b+96, b+80, -1554927784)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aL == 1 {
		R = b + 512
		goto y
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn1001(m, b+400, b+64)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	R = b + 400
y:
	h = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
A:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(T | 1024)
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	Fn1531(m, b+480, b+48, 32800, b+32, 1455344, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto d
r:
	P = base.I32_wrap_i64(F)
	Q = base.I32_wrap_i64(G)
	if Q&-129 != 67 {
		goto B
	}
	if P&-129 == 67 {
		goto C
	}
B:
	if Q != P {
		goto b
	}
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(Z) {
		goto b
	}
	goto d
C:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	bh = Fn2594(m, b+128, b+112)
	a = m.M
	if bh != 0 {
		goto d
	}
	goto b
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		S = 0
		goto D
	}
	aa = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aa)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto E
	}
	ab = p
F:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
D:
	T = S
	goto A
E:
	ab = base.F64_add(p, aa)
	goto F
s:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto u
}
func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, d, e, c, T, U, V, g, W, X, Y, h, Z, aa, i int32
	var ab, ac, j, ad, ae, af, ag, k, ah, ai, aj, l, ak, n, al, am int32
	var an, ao, o, ap, aq, ar, p, as, q, at, au, av, r, aw, ax, s int32
	var ay, az, t, aA, u, v, aB, aC int32
	var f, w, x, aD, aE, y, z, aF, aG, A, B, aH, aI, C, D, aJ int64
	var aK, E, F, aL, aM, G, H, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var I, J, aW, aX, K, L, aY, aZ, a0, a1, a2, a3, a4, a5, a6, N int64
	var O, a7, a8, P, Q, a9, ba, bb, bc, R int64
	var bd, be, bf float64
	S = m.G0
	b = S - 624
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d|128 != 195 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = e + base.I32_trunc_sat_f64_u(bd)
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	switch T + -7 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	case 10:
		goto n
	case 11:
		goto o
	}
a:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 624
	return
c:
	az = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == az {
		goto d
	}
	if uint32(l1) < uint32(t) {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	u = int32(uint32(l1) >> 5)
	v = aA + u&134217472 + u&224
	bb = *(*int64)(unsafe.Add(a, uint32(v)))
	bc = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if bb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bc^-1) == 0 {
		goto d
	}
p:
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(l1)>>9)))) = uint8(aC)
d:
	goto a
e:
	s = e + l1
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[33]))) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[34]))) = 0
	goto c
q:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	Q = 4680911820267978752
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	ax = Fn2594(m, b+80, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
f:
	r = e + l1
	aw = 7
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))) = 0
	goto c
r:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	O = 4680906322709839872
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	av = Fn2594(m, b+48, b+32)
	a = m.M
	if av == 0 {
		goto a
	}
	goto f
g:
	q = e + l1
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a0
	bf = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bf
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	Fn2612(m, b+592, b+336, 85016, 1179080)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	Fn1701(m, b+416, b+320, b+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
o:
	if d != 195 {
		goto s
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = aq
t:
	if p != 108 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = 4681225730837708800
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	as = Fn2594(m, b+400, b+384)
	a = m.M
	if as == 0 {
		goto a
	}
	goto g
n:
	if d != 195 {
		goto u
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = an
v:
	if o != 103 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	J = 4681224081570267136
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	ap = Fn2594(m, b+368, b+352)
	a = m.M
	if ap != 0 {
		goto g
	}
	goto a
h:
	n = e + l1
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aP
	be = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = be
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	Fn2612(m, b+592, b+224, 85016, 1179008)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	Fn1701(m, b+416, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto w
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ai
x:
	if l != 112 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	H = 4680933260744720384
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	ak = Fn2594(m, b+288, b+272)
	a = m.M
	if ak == 0 {
		goto a
	}
	goto h
m:
	if d != 195 {
		goto y
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = af
z:
	if k != 112 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	F = 4680899725640073216
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	ah = Fn2594(m, b+256, b+240)
	a = m.M
	if ah != 0 {
		goto h
	}
	goto a
k:
	if d != 195 {
		goto A
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = Z
B:
	switch i&65535 + -100 {
	case 0:
		goto C
	default:
		goto a
	case 9:
		goto D
	}
j:
	if d != 195 {
		goto E
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = X
F:
	switch h&65535 + -102 {
	case 0:
		goto r
	default:
		goto a
	case 7:
		goto q
	}
i:
	if d != 195 {
		goto G
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = U
H:
	if g != 102 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	x = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	W = Fn2594(m, b+16, b)
	a = m.M
	if W != 0 {
		goto f
	}
	goto a
G:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = V
	goto H
E:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = Y
	goto F
A:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = aa
	goto B
D:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	D = 4680925014407512064
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	ae = Fn2594(m, b+176, b+160)
	a = m.M
	if ae != 0 {
		goto e
	}
	goto a
C:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	z = 4680922815384256512
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	ab = Fn2594(m, b+144, b+128)
	a = m.M
	if ab != 0 {
		goto I
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	B = 4680923914895884288
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ac = Fn2594(m, b+112, b+96)
	a = m.M
	if ac == 0 {
		goto a
	}
I:
	j = e + l1
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = 0
	goto c
y:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ag
	goto z
w:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aj
	goto x
b:
	return
u:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ao
	goto v
s:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = ar
	goto t
}
func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, T, b, U, p, q, j, e, V, W, X, Y, c, Z, f, r int32
	var s, aa, t, ab, u, v, ac, g, ad, w, ae, x, y, af, ag, ah int32
	var ai, aj, z, ak, A, al, B, C, am, an, D, ao, ap, aq, ar, as int32
	var at, au, av, E, aw, ax, ay, az, aA, aB, k, l, n, aC, aD, aE int32
	var aF int32
	var d, F, o, aG, aH, aI, aJ, aK, aL, aM, h, aN, aO, i, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, G, H, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, I, J, K, a8, a9, ba, bb, bc, bd, be, bf, L, bg int64
	var bh, bi, N, O, bj, bk, bl, bm, bn, bo, bp, bq, P, Q, br, bs int64
	var bt, bu, R, bv, bw, bx float64
	S = 0
	d = 0
	T = m.G0
	b = T - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[5]))))
	j = p * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(V) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = e + q
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = 37
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(e)>>4)))) = uint8(X)
	c = e
i:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z+c))) = S
	f = c + 32
	r = 0
j:
	s = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aa + f
	*(*uint8)(unsafe.Add(a, uint32(t+-16))) = uint8(s)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(t+-24))) = F
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	u = ab + f
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(u+-8))) = F
	v = r + 2
	if 2 != v {
		f = f + 32
		r = v
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac+c)+4)) = 2
	g = U + c
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bt
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto b
	}
	ad = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w == ad {
		goto b
	}
	if uint32(c) < uint32(w) {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	x = int32(uint32(c) >> 5)
	y = ae + x&134217472 + x&224
	aG = *(*int64)(unsafe.Add(a, uint32(y)))
	aH = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aH^-1) == 0 {
		goto b
	}
k:
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(c)>>9)))) = uint8(ag)
b:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	Fn2612(m, b+512, b+368, 69928, 1083104)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aK != 1 {
		goto c
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bu, float64(-1)) != 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	Fn2612(m, b+496, b+352, 69944, 1083176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	Fn1693(m, b+480, b+336, b+320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = R
	i = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(i)
	z = base.I32_wrap_i64(i)
	if uint32(z) < 3 {
		goto l
	}
	ak = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A == ak {
		goto d
	}
	if uint32(c) < uint32(A) {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	B = int32(uint32(c) >> 5)
	C = al + B&134217472 + B&224
	aP = *(*int64)(unsafe.Add(a, uint32(C)))
	aQ = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aQ^-1) == 0 {
		goto d
	}
m:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(c)>>9)))) = uint8(an)
d:
	if i != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto e
	}
n:
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	ao = Fn2579(m, D+33, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ao)
	aq = Fn2579(m, D+34, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aq)
	if z != 32 {
		goto o
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	Fn1421(m, b+400, b+224, b+208, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	Fn2612(m, b+400, b+176, 69928, 1084256)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	bv = *(*float64)(unsafe.Add(a, uint32(b)+496))
	E = base.B2i32(I == 1) & base.F64_eq(bv, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(E)
	if E != 1 {
		goto c
	}
	if o&4294967295 == 0 {
		goto q
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	Fn1531(m, b+400, b+160, 69928, b+144, 1084328, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	Fn1531(m, b+448, b+128, 69944, b+112, 1084400, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn2612(m, b+400, b+96, 69928, 1084472)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	bg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	if L != 1 {
		goto f
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bw, float64(1)) != 0 {
		goto f
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	Fn2612(m, b+400, b+80, 69944, 1084544)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn2612(m, b+464, b+64, 30496, 1084616)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aB == 0 {
		goto r
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	k = b + 48
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto g
	}
	if l&2147483519 == 67 {
		goto g
	}
	bx = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != 0) != 0 {
		n = k
		goto s
	}
g:
	n = b + 32
s:
	bn = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
t:
	m.G0 = b + 528
	return
h:
	Y = Fn2503(m, q, 37)
	a = m.M
	c = Y
	goto i
a:
	return
q:
	Fn2501(m, 42, 67560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 68376)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if i == 0 {
		goto e
	}
	goto d
o:
	G = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	Fn2612(m, b+432, b+304, 31232, 1467512)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	Fn1689(m, b+400, b+288, b+272, b+256, b+240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
r:
	br = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto t
f:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	Fn2612(m, b+400, b+16, 69944, 1084688)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn2499(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, K, b, d, f, L, g, n, N, t, u, v, O, P, w, h int32
	var Q, i, o, R, x, y, z, S, T, U, V, W, X, Y, Z, j int32
	var aa, k, A, ab, ac, ad, ae, af int32
	var c, ag, ah, ai, aj, p, ak, al, am, an, ao, ap, aq, ar, as, q int64
	var at, au, av, aw, ax, ay, az, aA, B, aB, aC, aD, aE, C, D, E int64
	var aF, aG, F, r, aH, aI, aJ, aK, aL, aM, e, G, aN, aO, aP, aQ int64
	var aR, l, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, H, I, a3, J float64
	s = 0
	c = 0
	K = m.G0
	b = K - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag == 7 {
		goto k
	}
	f = s
l:
	if f == 0 {
		g = s
		goto m
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = L
m:
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[42])))
	if int32(uint32(n)>>16) != g {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	t = d + N
	u = n & 65535
	v = u << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	aX = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aX
n:
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	if p == 0 {
		goto d
	}
	if p != 7 {
		goto o
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		goto d
	}
o:
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	Fn2612(m, b+416, b+256, 68008, 1317536)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	w = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 7 {
		goto p
	}
	h = w
q:
	if h == 0 {
		i = w
		goto r
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = Q
r:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[43])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	x = d + R
	y = o & 65535
	z = y << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	a0 = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a0
s:
	q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	if q == 0 {
		goto f
	}
	if q != 7 {
		goto t
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto f
	}
t:
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn2612(m, b+368, b+224, 106704, 1317680)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn2612(m, b+368, b+208, 69488, 1317752)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(B+-1) {
		goto u
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+432))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*float64)(unsafe.Add(a, uint32(l0))) = a2
v:
	m.G0 = b + 448
	return
k:
	f = base.I32_trunc_sat_f64_u(aW)
	goto l
c:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	Fn1525(m, b+368, b+272, 97256, 1317464)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto n
	}
a:
	return
f:
	Fn2501(m, 42, 106656)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2501(m, 42, 106656)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = base.I32_trunc_sat_f64_u(aZ)
	goto q
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	Fn1525(m, b+368, b+240, 67544, 1317608)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto s
g:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn2612(m, b+400, b+176, 106600, 1317824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if C == 0 {
		goto w
	}
	if C != 7 {
		goto i
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(a3) != 0 {
		goto i
	}
w:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
b:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	Fn2612(m, b+368, b+128, 106600, 1317896)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	j = Fn2481(m, Z, 72)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = d + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn2575(m, j, A, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(j)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn1066(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn1682(m, l0, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto v
u:
	if B == 0 {
		goto h
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	V = Fn2487(m, b+192)
	a = m.M
	if V == 0 {
		goto h
	}
	goto g
i:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	F = 4682070155767840768
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	Fn1121(m, b+384, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	J = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = J
	if r == 0 {
		goto b
	}
	if r != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, o, N, O, p, q, P, Q, R, S, f, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r, s, aj, t, ak int64
	var al, am, an, ao, u, v, ap, aq, w, ar, x, as, at, au, av, y int64
	var z, A, aw, ax, ay, az, h, B, aA, aB, aC, C int64
	var aD, b, i, c, aE, aF, aG, aH, k, D, g, E, l, aI, aJ, aK int32
	var F, aL, aM, aN, aO, aP, aQ, aR, j, G, aS, aT, aU, aV, aW int32
	var e, H, I, J, K, aX, n, L, aY, aZ float64
	d = 0
	aD = m.G0
	b = aD - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	e = float64(0)
j:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	H = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = H
	if o != 72 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(H))))
	J = base.F64_convert_i32_u(aE)
l:
	if base.F64_lt(e, J) != 0 {
		goto g
	}
m:
	aX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aX
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn2612(m, b+432, b+256, 107240, 1349864)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+120))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = n
	L = *(*float64)(unsafe.Add(a, uint32(b)+432))
	x = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if x != 1 {
		goto n
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(L, n) != 0 {
		goto c
	}
b:
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aZ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn1693(m, b+480, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto o
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
p:
	m.G0 = b + 496
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = e
	K = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = K
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(k)
	if k != 72 {
		goto q
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto h
	}
	g = base.I32_trunc_sat_f64_u(e)
r:
	if 2147483646 < uint32(g) {
		goto i
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto i
	}
	E = base.I32_trunc_sat_f64_u(K)
	l = i + E
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aI) <= uint32(g) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aJ) <= uint32(g) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+aK+g<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
e:
	s = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	if base.I32_wrap_i64(s) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(E)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn1583(m, b+368, b+48, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
f:
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn2612(m, b+480, b+32, 89352, 1349792)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1693(m, b+480, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto j
u:
	P = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	aG = Fn2606(m, b+288, b+272)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != -1 {
		goto m
	}
	goto g
k:
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	Fn1690(m, b+480, b+304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+480))
	p = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = I
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	if p != q {
		goto u
	}
	J = I
	goto l
a:
	return
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	goto e
q:
	if k&127 != 67 {
		goto v
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn1086(m, b+480, b+112, b+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	goto f
h:
	if base.F64_gt(e, float64(0)) != 0 {
		goto w
	}
	D = 0
x:
	g = D
	goto r
w:
	D = -1
	goto x
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1683(m, b+384, b+80, b+64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
s:
	if f&4398046511104 != 0 {
		F = b + 480
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
v:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn1683(m, b+480, b+144, b+128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	goto f
y:
	Fn2501(m, 42, 67560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	aY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aY
	if y == 0 {
		goto y
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn1531(m, b+480, b+208, 107240, b+192, 1349936, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	goto b
n:
	G = base.I32_wrap_i64(x)
	if G&-129 != 67 {
		goto z
	}
	if j&127 == 67 {
		goto A
	}
z:
	if G != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(L) == base.I32_trunc_sat_f64_u(n) {
		goto c
	}
	goto b
A:
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aS = Fn2594(m, b+240, b+224)
	a = m.M
	if aS == 0 {
		goto b
	}
	goto c
o:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto p
}
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, x, y, aw, ax, z, ay, az, A, aA, aB, aC, aD, aE, aF, B int64
	var aG, aH, aI, aJ, C, h, D, E, aK, aL, aM, aN, aO, aP, aQ, o int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, p, F, ba, bb, G, bc, bd, be, H, i, I, J, bf int64
	var bg, bh, bi, bj, K, bk, q, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var L int64
	var bu, b, bv, N, O, r, l, bw, bx, by, bz, c, bA, n, P, Q int32
	var bB, R, bC, S, s, bD, bE, T, bF, g, bG, U, bH, V, W, bI int32
	var bJ, bK, X, bL, Y, Z, bM, bN, bO, aa, bP, ab, ac, bQ, bR, bS int32
	var bT, t, bU, ad, bV, ae, af, bW, bX, j, bY, bZ, d, ag, u, b0 int32
	var b1, b2, ah, b3, b4, b5, ai, b6, aj, ak, b7, b8, al, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, am, ci, an, k, cj, ck, e, ao, v, cl int32
	var cm, cn, ap, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, aq, w, cE, cF, ar, cG, cH, as, at, au float64
	var av float64
	f = 0
	bu = m.G0
	b = bu - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[5]))))
	r = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(bw) <= uint32(l) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = l + O
	bx = *(*int32)(unsafe.Add(a, _consts[8]))
	by = 37
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(l)>>4)))) = uint8(by)
	c = l
o:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bA+c))) = l1
	n = c + 32
	P = 0
p:
	Q = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bB + n
	*(*uint8)(unsafe.Add(a, uint32(R+-16))) = uint8(Q)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(R+-24))) = x
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	S = bC + n
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(S+-8))) = x
	s = P + 2
	if 4 != s {
		n = n + 32
		P = s
		goto p
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bE + c + s<<4
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(bD)
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bF+c)+4)) = 5
	g = bv + c
	cy = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cy
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto d
	}
	bG = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if U == bG {
		goto d
	}
	if uint32(c) < uint32(U) {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	V = int32(uint32(c) >> 5)
	W = bH + V&134217472 + V&224
	aw = *(*int64)(unsafe.Add(a, uint32(W)))
	ax = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ax^-1) == 0 {
		goto d
	}
q:
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(c)>>9)))) = uint8(bJ)
d:
	cz = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = cz
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto e
	}
	bK = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if X == bK {
		goto e
	}
	if uint32(c) < uint32(X) {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = int32(uint32(c) >> 5)
	Z = bL + Y&134217472 + Y&224
	ay = *(*int64)(unsafe.Add(a, uint32(Z)))
	az = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(az^-1) == 0 {
		goto e
	}
r:
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(c)>>9)))) = uint8(bN)
e:
	cA = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = cA
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+80)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto f
	}
	bO = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if aa == bO {
		goto f
	}
	if uint32(c) < uint32(aa) {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = int32(uint32(c) >> 5)
	ac = bP + ab&134217472 + ab&224
	aA = *(*int64)(unsafe.Add(a, uint32(ac)))
	aB = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aB^-1) == 0 {
		goto f
	}
s:
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(c)>>9)))) = uint8(bR)
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	Fn2612(m, b+368, b+240, 68448, 1149632)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	Fn2612(m, b+352, b+224, 91592, 1149704)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+352))
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = cB
	t = base.I32_wrap_i64(B)
	if uint32(t) < 3 {
		goto j
	}
	bU = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad == bU {
		goto k
	}
	if uint32(c) < uint32(ad) {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = int32(uint32(c) >> 5)
	af = bV + ae&134217472 + ae&224
	aG = *(*int64)(unsafe.Add(a, uint32(af)))
	aH = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aH^-1) == 0 {
		goto k
	}
t:
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(c)>>9)))) = uint8(bX)
k:
	if t != 33 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	j = b + 288
	bY = 0
	bZ = m.G0
	d = bZ - 48
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = *(*float64)(unsafe.Add(a, uint32(b+208)))
	u = ag + base.I32_trunc_sat_f64_u(cC)
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b0 == bY {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if b1 != 0 {
		goto v
	}
u:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
b:
	E = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	aK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aK
	ah = base.I32_wrap_i64(E)
	if ah == 33 {
		goto w
	}
	if ah != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
l:
	m.G0 = d + 48
	aN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	b3 = Fn2593(m, b+192, 7560, 8)
	a = m.M
	w = base.F64_convert_i32_s(b3)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = w
	if base.F64_eq(w, float64(0)) != 0 {
		goto z
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	Fn2612(m, b+272, b+176, 4392, 1149776)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	cE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cE
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto g
	}
	b5 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if ai == b5 {
		goto g
	}
	if uint32(c) < uint32(ai) {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = int32(uint32(c) >> 5)
	ak = b6 + aj&134217472 + aj&224
	aS = *(*int64)(unsafe.Add(a, uint32(ak)))
	aT = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if aS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aT^-1) == 0 {
		goto g
	}
A:
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(c)>>9)))) = uint8(b8)
g:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	b9 = Fn2579(m, al+513, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(b9)
	cb = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cb == 0 {
		goto B
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn1531(m, b+320, b+160, 91392, b+144, 1149848, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	cd = Fn2579(m, al+514, c)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(cd)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cf == 0 {
		goto C
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn1531(m, b+272, b+128, 71024, b+112, 1150352, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
z:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	Fn2612(m, b+272, b+96, 87856, 1150424)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	if base.I32_wrap_i64(p) == 7 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
E:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn2612(m, b+272, b+80, 91624, 1150496)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	bc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	an = base.I32_wrap_i64(G)
	if an != 33 {
		goto F
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	k = b + 256
	cj = 0
	ck = m.G0
	e = ck - 48
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(b+64)))
	v = ao + base.I32_trunc_sat_f64_u(cG)
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if cl == cj {
		goto G
	}
	cm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cm != 0 {
		goto H
	}
G:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = H
c:
	J = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = J
	bf = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bf
	ap = base.I32_wrap_i64(J)
	if ap == 33 {
		goto I
	}
	if ap != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
m:
	m.G0 = e + 48
	bi = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	co = Fn2593(m, b+48, 7560, 8)
	a = m.M
	at = base.F64_convert_i32_s(co)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = at
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
L:
	q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	bl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	if 1 < uint64(q+-1) {
		goto M
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+368))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto h
	}
i:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 384
	return
n:
	bz = Fn2503(m, O, 37)
	a = m.M
	c = bz
	goto o
a:
	return
j:
	if t == 6 {
		goto N
	}
	aq = float64(0)
O:
	w = aq
	goto y
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(ag+b2)))
	if h == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = D
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto l
w:
	aL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aM
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	cD = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cD))
	goto l
N:
	aq = float64(1)
	goto O
P:
	Fn2501(m, 42, 67560)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2501(m, 42, 67560)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2501(m, 42, 67560)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	cF = *(*float64)(unsafe.Add(a, uint32(b)+304))
	am = base.I32_trunc_sat_f64_u(cF)
	if am != 0 {
		goto Q
	}
	ar = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ar
	if am == 0 {
		goto L
	}
	goto E
Q:
	ar = float64(1)
	goto R
F:
	if an == 6 {
		goto S
	}
	as = float64(0)
T:
	at = as
	goto K
H:
	cn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ao+cn)))
	if i == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = I
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2482(m, e+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto m
I:
	bg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bh
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	cH = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cH))
	goto m
S:
	as = float64(1)
	goto T
h:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	cq = *(*int32)(unsafe.Add(a, _consts[41]))
	cr = Fn2579(m, cq+515, c)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(cr)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if ct == 0 {
		goto P
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn1531(m, b+272, b+16, 71024, b, 1150784, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto i
M:
	if q == 0 {
		goto i
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	cp = Fn2487(m, b+32)
	a = m.M
	if cp == 0 {
		goto i
	}
	goto h
	goto h
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, av, b, G, H, I, o, p, s, aw, e, x, k, ax, ay, c int32
	var J, y, az, aA, aB, K, aC, f, aD, z, g, h, aE, aF, L, l int32
	var aG, aH, d, N, A, aI, aJ, aK, O, aL, aM, P, Q, aN, aO, R int32
	var B, C, q, S, aP, aQ, T, aR, U, aS, V, W, r, X, t, u int32
	var v, aT, aU, aV, Y, Z, D, aa, ab, aW, E, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5 int32
	var ac, a6, a7, ad, i, ae, af, a8, a9, ba, bb, bc, bd, ag, w, ah int64
	var be, bf, bg, bh, bi, ai, bj, bk, bl, aj, j, ak, al, bm, bn, bo int64
	var bp, bq, br, bs, bt, am, an, ao, bu, bv, bw, bx, by, bz, ap int64
	var bA, bB, bC, aq, ar, bD, bE, F, as, bF, bG, bH, at, au, bI, bJ float64
	_, _, _, _, _ = aM, aO, aP, a2, a4
	n = 0
	av = m.G0
	b = av - 448
	m.G0 = b
	G = -1
	H = n
	I = n
	o = n
	p = n
	s = n
k:
	if G == 1 {
		r = H
		X = I
		t = o
		u = p
		v = s
		goto e
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	e = aw + l1
	bA = *(*float64)(unsafe.Add(a, uint32(e)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bA
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_extend_i32_u(x)
	if x != 33 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	k = b + 320
	ax = 0
	ay = m.G0
	c = ay - 48
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(b+216)))
	y = J + base.I32_trunc_sat_f64_u(bB)
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if az == ax {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if aA != 0 {
		goto n
	}
m:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
b:
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	K = base.I32_wrap_i64(af)
	if K == 33 {
		goto o
	}
	if K != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
f:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
	bb = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	aC = Fn2593(m, b+200, 7560, 8)
	a = m.M
	ar = base.F64_convert_i32_s(aC)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ar
	bd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	f = b + 392
	bD = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(bD, float64(0)) != 0 {
		goto r
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	bE = *(*float64)(unsafe.Add(a, uint32(e)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	be = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	Fn1682(m, b+288, b+184, b+168, b+152)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
r:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+576)))
	F = *(*float64)(unsafe.Add(a, uint32(e)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(z) & 255
	g = e + 576
	h = e + 568
	if 1 < uint32((z+-1)&255) {
		goto s
	}
	as = float64(0)
	if base.F64_gt(F, as)|base.F64_lt(F, as) == 1 {
		goto g
	}
a:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 448
	return
t:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = a5 + -1
	goto a
u:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = a3 + -1
	goto a
c:
	aV = int32(m.ExcTag)
	bz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aV == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
e:
	if X != 0 {
		goto u
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(v))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = t
	bI = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = r
	bs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	Fn2612(m, b+256, b+72, 89128, 1135952)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = r
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(r)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	bJ = *(*float64)(unsafe.Add(a, uint32(r)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = v
	bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	bv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	Fn1689(m, b+240, b+56, b+40, b+24, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	goto t
l:
	if x == 6 {
		goto x
	}
	aq = float64(0)
y:
	ar = aq
	goto q
n:
	aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(J+aB)))
	if i == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
		goto b
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto b
	}
	if i&4398046511104 != 0 {
		Fn2482(m, c+32, i)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto f
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	bC = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bC))
	goto f
x:
	aq = float64(1)
	goto y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = g
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = h
	bF = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn2612(m, b+368, b+120, 89128, 1135880)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if L != 33 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
	bk = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	l = b + 272
	aG = 0
	aH = m.G0
	d = aH - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(b+104)))
	A = N + base.I32_trunc_sat_f64_u(bG)
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == aG {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aJ != 0 {
		goto B
	}
A:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
d:
	al = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	bm = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bm
	O = base.I32_wrap_i64(al)
	if O == 33 {
		goto C
	}
	if O != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
h:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
	bp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	aL = Fn2593(m, b+88, 7560, 8)
	a = m.M
	au = base.F64_convert_i32_s(aL)
E:
	if base.F64_eq(au, float64(0)) != 0 {
		goto a
	}
	aM = 0
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = P + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = Q
	aN = *(*int32)(unsafe.Add(a, _consts[26]))
	if P < aN {
		U = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
	aO = 0
	R = *(*int32)(unsafe.Add(a, _consts[25]))
	B = *(*int32)(unsafe.Add(a, _consts[26]))
	if R <= B {
		S = B
		goto F
	}
	C = B
G:
	if C != 0 {
		goto H
	}
	q = 8
I:
	if q < R {
		C = q
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	S = q
F:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[27]))
	T = Fn906(m, aQ, S*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = T
	if T != 0 {
		goto J
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if z&255 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	aE = Fn2487(m, b+136)
	a = m.M
	if aE == 0 {
		goto a
	}
	goto g
z:
	if L == 6 {
		goto K
	}
	at = float64(0)
L:
	au = at
	goto E
B:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = *(*int64)(unsafe.Add(a, uint32(N+aK)))
	if j == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn2482(m, d+32, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
D:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto h
C:
	bn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	bH = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bH))
	goto h
K:
	at = float64(1)
	goto L
i:
	aS = *(*int32)(unsafe.Add(a, _consts[27]))
	V = aS + U*164 + -164
	W = b + 236
	if W == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	r = e
	X = 0
	t = h
	u = g
	v = f
	goto e
J:
	aR = *(*int32)(unsafe.Add(a, _consts[25]))
	U = aR
	goto i
H:
	q = C << 1
	goto I
M:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Y = int32(bz)
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = b + 236
	ab = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ab == 0 {
		goto j
	}
	if aa == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if aW == aa {
		goto N
	}
	E = 0
O:
	if E != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(b)+444))
		aY = *(*int32)(unsafe.Add(a, uint32(b)+440))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+436))
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+432))
		G = E
		H = aX
		I = Z
		o = aZ
		p = a0
		s = aY
		goto k
	}
	Fn20(m, D, Z)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	E = ab
	goto O
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, K, L, N, o, O, P, Q, p, R, S, q, T, U, V, W int64
	var r, s, t, X, Y, Z, aa, ab, ac, ad, ae, af, u, v, w, x int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, y, z, A, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, B, C, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN int64
	var aO, b, aP, aQ, D, d, aR, aS, aT, aU, aV, aW, f, aX, g, E int32
	var aY, aZ, a0, a1, a2, a3, F, G, j, h, a4, a5, a6, a7, e, H int32
	var a8, i, a9, ba, bb, bc, k, l, n, bd int32
	var be, I, J, bf, bg, bh, bi, bj float64
	c = 0
	aO = m.G0
	b = aO - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	Fn636(m, b+656, l1, b+432)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = N
	o = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l4))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	Fn2612(m, b+640, b+416, 88816, 1262960)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	Q = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	d = D + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3104)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	be = *(*float64)(unsafe.Add(a, uint32(d)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = be
	if p != 6 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	Fn1507(m, b+528, b+304)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(q+-1) {
		goto f
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+528))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto b
	}
c:
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	bi = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bi
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	f = Fn2481(m, aW, 72)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = D + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn2575(m, f, E, b+176)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	Fn2575(m, f, 1, b+160)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(f)
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	Fn1138(m, b+592, b+144, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if a1 == 0 {
		goto i
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	Fn1531(m, b+448, b+96, 89152, b+80, 1263464, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aB
	a3 = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	j = F * 12
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(a4) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = h + G
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = 72
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(h)>>4)))) = uint8(a6)
	e = h
k:
	H = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	i = a8 + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn2612(m, b+448, b+64, 87936, 1263536)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn2578(m, e, 0, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn2578(m, e, 1, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(e)
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc == 0 {
		goto l
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto d
	}
	if l&2147483519 == 67 {
		goto d
	}
	bj = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bj) != 0) != 0 {
		n = k
		goto m
	}
d:
	n = b
m:
	aK = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
n:
	m.G0 = b + 672
	return
a:
	return
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	Fn2612(m, b+544, b+400, 69336, 1475360)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bg
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	bh = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bh
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	Fn2439(m, b+608, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto h
b:
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	Fn2612(m, b+576, b+272, 69336, 1263392)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bf
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	ab = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn2439(m, b+592, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto g
f:
	if q == 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	aR = Fn2487(m, b+288)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto b
i:
	Fn2501(m, 42, 67560)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = Fn2503(m, G, 72)
	a = m.M
	e = a7
	goto k
l:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto n
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var f, q, ae, af, ag, ah, r, ai, aj, ak, al, s, am, an, ao, ap int64
	var aq, ar, as, at, au, t, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, u int64
	var aS, b, aT, d, v, aU, aV, aW, aX, aY, aZ, w, a0, x, y, o int32
	var g, a1, a2, a3, a4, h, a5, a6, i, z, A, B, c, a7, C, a8 int32
	var a9, ba, D, bb, E, F, p, j, bc, bd, be, bf, k, bg, bh, l int32
	var G, H, I, n, bi, J, bj, bk, bl, bm, bn, bo, K, bp, bq, br int32
	var bs, L, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, N, bH, O float64
	_ = aT
	e = 0
	aS = m.G0
	b = aS - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	P = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if uint64(P) < 3 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	aT = Fn2487(m, b+352)
	a = m.M
d:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	v = d + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(v)+3456)))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = S
	bz = *(*float64)(unsafe.Add(a, uint32(v)+3448))
	*(*float64)(unsafe.Add(a, uint32(l6))) = bz
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	Fn2612(m, b+416, b+336, 67600, 1306160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if aV != 7 {
		goto b
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(bA) != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aW == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Fn1531(m, b+400, b+288, 67600, b+272, 1306232, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = b + 384
	a0 = 5
	x = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	o = x * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(a1) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = g + y
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = 7
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(g)>>4)))) = uint8(a3)
	h = g
h:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(h)
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	i = a6 + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(a0)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	z = h + 16
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto i
	}
	B = A
j:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	bC = *(*float64)(unsafe.Add(a, uint32(b)+384))
	c = d + base.I32_trunc_sat_f64_u(bC)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bB
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	a7 = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a7)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if C != 0 {
		goto k
	}
	a8 = Fn2581(m, 91408)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(a8)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn1456(m, b+432, b+256, 1059992, b+240)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ah
	r = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l5))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ai
	bD = *(*float64)(unsafe.Add(a, uint32(l4)))
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = b + 448
	bb = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[5]))))
	p = E * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if uint32(bc) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = j + F
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(j)>>4)))) = uint8(be)
	k = j
n:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(k)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	l = bh + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bb)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bg)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	G = k + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto o
	}
	I = H
p:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	bE = *(*float64)(unsafe.Add(a, uint32(b)+400))
	n = d + base.I32_trunc_sat_f64_u(bE)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bD
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bi)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if J != 0 {
		goto q
	}
	bj = Fn2581(m, 105288)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(bj)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	Fn1456(m, b+448, b+224, 1068272, b+208)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
r:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bm == 0 {
		goto s
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	Fn1531(m, b+448, b+192, 91392, b+176, 1306376, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if bo != 0 {
		goto c
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(bF) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 0
t:
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = t
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l7))) = av
	if base.I32_wrap_i64(t) == 7 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4607182418800017408
v:
	bp = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bp == 0 {
		goto w
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn1531(m, b+448, b+160, 71024, b+144, 1306448, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
x:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn688(m, l4, l1, b+128, b+112, b+96)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bs == 7 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4607182418800017408
z:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	Fn696(m, b+448, l1, b+80, b+64, b+48)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn689(m, b+448, l1, b+32, b+16, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
A:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 464
	return
a:
	return
w:
	Fn2501(m, 42, 67560)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 67560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2501(m, 42, 67560)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aY == 0 {
		goto B
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	Fn1531(m, b+400, b+320, 105264, b+304, 1306304, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto f
g:
	a4 = Fn2503(m, y, 7)
	a = m.M
	h = a4
	goto h
i:
	B = z
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(C)
	goto l
m:
	bf = Fn2503(m, F, 7)
	a = m.M
	k = bf
	goto n
o:
	I = G
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(J)
	goto r
c:
	at = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	bG = *(*float64)(unsafe.Add(a, uint32(l7)))
	K = base.I32_trunc_sat_f64_u(bG)
	if K != 0 {
		goto C
	}
	N = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = N
	if K == 0 {
		goto x
	}
	goto v
C:
	N = float64(1)
	goto D
y:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	bH = *(*float64)(unsafe.Add(a, uint32(l4)))
	L = base.I32_trunc_sat_f64_u(bH)
	if L != 0 {
		goto E
	}
	O = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = O
	if L == 0 {
		goto A
	}
	goto z
E:
	O = float64(1)
	goto F
}
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, I, J, i, K, L, j, N, O, k, l, P, Q, R, S int64
	var T, U, n, o, V, W, X, Y, Z, aa, ab, ac, p, ad, ae, q int64
	var r, af, ag, ah, ai, aj, ak, al, am, an, ao, s, ap, aq, t, u int64
	var ar, as, at, au, av, aw, v, w, ax, ay, az, aA, aB, aC, aD, aE int64
	var x int64
	var aF, b, f, aG, aH, aI, y, z, aJ, aK, aL, aM, A, B, C, aN int32
	var D, aO, aP, g, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, E, F, aZ, d, e, G, H, a0, a1 float64
	_ = aN
	c = 0
	aF = m.G0
	b = aF - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h == c {
		goto c
	}
	if h != 7 {
		goto j
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		goto c
	}
j:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	Fn726(m, b+480, b+336)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if f < 6 {
		goto f
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aY) == 0) != 0 {
		goto f
	}
	if f|128 == 195 {
		goto f
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	j = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	Fn1127(m, b+464, b+320, b+304)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
k:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	Fn1168(m, l3, b+288, b+272)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	Fn2612(m, b+432, b+256, 4392, 1165544)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	F = *(*float64)(unsafe.Add(a, uint32(b)+432))
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if o != 1 {
		goto l
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(E, F) != 0 {
		goto b
	}
g:
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p == 0 {
		goto m
	}
	if p != 7 {
		goto c
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto c
	}
m:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn2612(m, b+480, b+176, 93024, 1165688)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = *(*float64)(unsafe.Add(a, uint32(b)+480))
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if r != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	A = base.B2i32(q != 1) | base.F64_ne(e, d)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(A)
	if A != 0 {
		goto d
	}
e:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 496
	return
o:
	Fn2501(m, 42, 67560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 67560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 67560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if s == 0 {
		goto i
	}
	if s != 7 {
		goto r
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto i
	}
r:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn726(m, b+448, b+96)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if g < 6 {
		goto h
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a1) == 0) != 0 {
		goto h
	}
	if g|128 == 195 {
		goto h
	}
	t = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn1127(m, b+384, b+80, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
s:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1168(m, b+384, b+48, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aS == 0 {
		goto o
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn1531(m, b+448, b+16, 93024, b, 1165832, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
f:
	N = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	goto k
a:
	return
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == 0 {
		goto q
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn1531(m, b+384, b+208, 4392, b+192, 1165616, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto g
l:
	y = base.I32_wrap_i64(n)
	z = base.I32_wrap_i64(o)
	if z&-129 != 67 {
		goto u
	}
	if y&-129 == 67 {
		goto v
	}
u:
	if z != y {
		goto b
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(F) {
		goto b
	}
	goto g
v:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	aJ = Fn2594(m, b+240, b+224)
	a = m.M
	if aJ != 0 {
		goto g
	}
	goto b
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto p
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn1531(m, b+448, b+128, 93024, b+112, 1165760, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
n:
	B = base.I32_wrap_i64(q)
	C = base.I32_wrap_i64(r)
	if C&-129 != 67 {
		goto w
	}
	if B&-129 == 67 {
		goto x
	}
w:
	if C == B {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	goto d
x:
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	D = Fn2594(m, b+160, b+144)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if D != 0 {
		goto z
	}
	H = float64(1)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = H
	if D != 0 {
		goto e
	}
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	aN = base.B2i32(base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d))
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d) {
		goto B
	}
	G = float64(0)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = G
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	goto e
B:
	G = float64(1)
	goto C
z:
	H = float64(0)
	goto A
i:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 0
	goto t
h:
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	goto s
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, T, q, r, U, V, W, s, t, X int32
	var Y, Z int32
	var aa, ab, u, ac, ad, f, ae, af, ag, ah, ai, aj, ak, al, v, am int64
	var an, g, ao, ap, aq, ar, as, at, h, au, av, aw, ax, ay, az, i int64
	var aA, aB, aC, aD, aE, aF, w, x, aG, aH, aI, aJ, aK, aL, l, y int64
	var aM, aN, aO, aP, aQ, aR, j, aS, aT, aU, aV, aW, aX, k, aY, aZ int64
	var a0, a1, a2, a3 int64
	var e, z, A, c, B, C, D, n, d, E, F, G, H, I, J, a4 float64
	var o, K, p, L float64
	N = m.G0
	b = N - 544
	m.G0 = b
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	e = float64(0)
j:
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(u+-1) {
		goto k
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+512))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	c = float64(0)
l:
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(v+-1) {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+496))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto g
	}
h:
	if base.F64_gt(e, c) == 0 {
		d = e
		goto n
	}
	D = e
o:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	Fn1682(m, b+528, b+256, b+240, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l1))) = az
	n = base.F64_add(D, float64(-1))
	if base.F64_gt(n, c) != 0 {
		D = n
		goto o
	}
	d = n
n:
	if base.F64_gt(c, d) == 0 {
		goto p
	}
	E = c
q:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn1682(m, b+528, b+208, b+192, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aF
	F = base.F64_add(E, float64(-1))
	if base.F64_gt(F, d) != 0 {
		E = F
		goto q
	}
p:
	G = float64(0)
	if base.F64_gt(d, G)|base.F64_lt(d, G) != 1 {
		goto i
	}
	H = d
r:
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto s
	}
	if w != 1 {
		goto d
	}
	if base.F64_ne(I, J) != 0 {
		goto d
	}
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
t:
	m.G0 = b + 544
	return
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	Fn1682(m, b+528, b+368, b+352, b+336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	e = base.F64_add(e, float64(1))
	goto j
k:
	if u == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	O = Fn2487(m, b+384)
	a = m.M
	if O == 0 {
		goto f
	}
	goto e
a:
	return
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn1682(m, b+528, b+304, b+288, b+272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	c = base.F64_add(c, float64(1))
	goto l
m:
	if v == 0 {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Q = Fn2487(m, b+320)
	a = m.M
	if Q == 0 {
		goto h
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto t
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	Fn1682(m, b+528, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aX
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn1682(m, b+528, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a3
	p = base.F64_add(H, float64(-1))
	L = float64(0)
	if base.F64_gt(p, L)|base.F64_lt(p, L) != 0 {
		H = p
		goto r
	}
	goto i
d:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V != 7 {
		goto u
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto c
	}
u:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	Fn2612(m, b+528, b+128, 87824, 1168712)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+528))
	l = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = o
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y != 1 {
		goto v
	}
	if l != 1 {
		goto c
	}
	if base.F64_ne(K, o) != 0 {
		goto c
	}
	goto b
s:
	q = base.I32_wrap_i64(w)
	r = base.I32_wrap_i64(x)
	if r&-129 != 67 {
		goto w
	}
	if q&-129 == 67 {
		goto x
	}
w:
	if r != q {
		goto d
	}
	if base.I32_trunc_sat_f64_u(I) != base.I32_trunc_sat_f64_u(J) {
		goto d
	}
	goto b
x:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	U = Fn2594(m, b+160, b+144)
	a = m.M
	if U != 0 {
		goto b
	}
	goto d
v:
	s = base.I32_wrap_i64(l)
	t = base.I32_wrap_i64(y)
	if t&-129 != 67 {
		goto y
	}
	if s&-129 == 67 {
		goto z
	}
y:
	if t != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(K) == base.I32_trunc_sat_f64_u(o) {
		goto b
	}
	goto c
z:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	X = Fn2594(m, b+112, b+96)
	a = m.M
	if X == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, ab, b, d, g, ac, h, p, ad, v, w, x, ae, af, ag, y int32
	var e, ah, i, q, ai, z, A, B, C, aj, D, ak, E, F, al, am int32
	var an, G, j, ao, k, r, ap, H, I, J, aq, ar, K, l, as, n int32
	var s, at, L, N, O, au, av, P, aw, ax, ay, az, aA, aB int32
	var o, aC, aD, aE, aF, Q, aG, aH, aI, R, S, f, T, t, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, U, V, aW, aX, aY int64
	var aZ, a0, a1, W, X, a2, a3, c, Y, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, Z int64
	var be, bf, bg, aa, bh, bi, bj, bk, bl, bm, bn float64
	_ = ax
	u = 0
	o = 0
	ab = m.G0
	b = ab - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aC == 7 {
		goto h
	}
	g = u
i:
	if g == 0 {
		h = u
		goto j
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ac
j:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(p)>>16) != h {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	v = d + ad
	w = p & 65535
	x = w << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	bf = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bf
k:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	if base.I32_wrap_i64(Q) != 7 {
		goto d
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bg) != 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	R = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	Fn1369(m, b+528, b+288, b+272, b+256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ag == 0 {
		goto l
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+528))
	t = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aa
	y = 0
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aJ == 7 {
		goto m
	}
	e = y
n:
	if e == 0 {
		i = y
		goto o
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	i = ah
o:
	if i == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[48])))
	if int32(uint32(q)>>16) != i {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	z = d + ai
	A = q & 65535
	B = 3
	C = A << (uint(B) % 32)
	*(*float64)(unsafe.Add(a, uint32(z+C+q&65528)+8)) = aa
	*(*uint8)(unsafe.Add(a, uint32(z+A+C&524224))) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < uint32(B) {
		goto b
	}
	aj = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if D == aj {
		goto b
	}
	if uint32(e) < uint32(D) {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	E = int32(uint32(e) >> 5)
	F = ak + E&134217472 + E&224
	aK = *(*int64)(unsafe.Add(a, uint32(F)))
	aL = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aL^-1) == 0 {
		goto b
	}
p:
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(e)>>9)))) = uint8(am)
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
d:
	G = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l3)))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aS == 7 {
		goto q
	}
	j = G
r:
	if j == 0 {
		k = G
		goto s
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ao
s:
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[49])))
	if int32(uint32(r)>>16) != k {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	H = d + ap
	I = r & 65535
	J = I << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	bj = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bj
t:
	U = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	Fn1707(m, b+528, b+192, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = 0
	bk = *(*float64)(unsafe.Add(a, uint32(l3)))
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aY == 7 {
		goto u
	}
	l = K
v:
	if l == 0 {
		n = K
		goto w
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = as
w:
	if n == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[50])))
	if int32(uint32(s)>>16) != n {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	L = d + at
	N = s & 65535
	O = N << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	bl = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bl
x:
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn2612(m, b+528, b+144, 87840, 1291112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	bm = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bm
	P = d + l1
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	bn = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bn
	aw = *(*int32)(unsafe.Add(a, _consts[41]))
	ax = Fn2579(m, aw+136, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn778(m, b+320, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto y
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
z:
	m.G0 = b + 544
	return
h:
	g = base.I32_trunc_sat_f64_u(be)
	goto i
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	Fn1525(m, b+528, b+304, 91928, 1290824)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto k
	}
a:
	return
l:
	Fn2501(m, 42, 67560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e = base.I32_trunc_sat_f64_u(bh)
	goto n
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn1531(m, b+528, b+240, 91928, b+224, 1290896, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
q:
	j = base.I32_trunc_sat_f64_u(bi)
	goto r
f:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	Fn1525(m, b+528, b+208, 91928, 1290968)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto t
u:
	l = base.I32_trunc_sat_f64_u(bk)
	goto v
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn1525(m, b+528, b+160, 98544, 1291040)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto x
y:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto z
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, D, E, h, F, G, i, j, k, l, H, I, J, K, n int64
	var o, L, N, O, P, Q, R, S, T, U, V, W, X, p, q, Y int64
	var Z, aa, ab, r, s, ac, ad, ae, af, ag, ah, ai, aj, t, u, ak int64
	var al, am, an, v, w, ao, ap, aq, ar, as, at, au, av, x, aw, ax int64
	var ay, az int64
	var aA, b, aB, y, aC, aD, d, aE, aF, aG, aH, e, aI, aJ, aK, f int32
	var aL, aM, aN, aO int32
	var aP, z, A, aQ, aR, aS, B, C float64
	c = 0
	aA = m.G0
	b = aA - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aB + l1
	aP = *(*float64)(unsafe.Add(a, uint32(y)+968))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(y)+976)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aP
	if g != 9 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	Fn1507(m, b+496, b+256)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(h+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+496))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto b
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aS) == 0) != 0 {
		goto b
	}
	if f|128 == 195 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	u = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn1127(m, b+592, b+96, b+80)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
k:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn1168(m, b+576, b+64, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	Fn1547(m, l0, b+32, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
l:
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
m:
	x = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(x+-1) {
		goto n
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+608))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto c
	}
h:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
o:
	m.G0 = b + 640
	return
i:
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	Fn2612(m, b+560, b+384, 82136, 1469456)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 6 {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aR) == 0) != 0 {
		goto d
	}
	if e|128 == 195 {
		goto d
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	Fn1127(m, b+528, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
p:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	Fn1168(m, b+512, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	Fn1682(m, b+608, b+304, b+288, b+272)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto m
f:
	i = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	Fn2612(m, b+576, b+224, 82136, 1155464)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto e
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aQ) == 0) != 0 {
		goto e
	}
	if d|128 == 195 {
		goto e
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	l = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	Fn1127(m, b+560, b+208, b+192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
q:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	L = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn1168(m, b+544, b+176, b+160)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn1682(m, l0, b+144, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto l
j:
	if h == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	aC = Fn2487(m, b+240)
	a = m.M
	if aC == 0 {
		goto g
	}
	goto f
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	goto q
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	goto p
b:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = an
	goto k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681160309895856128
	goto o
n:
	if x == 0 {
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	aO = Fn2487(m, b)
	a = m.M
	if aO == 0 {
		goto h
	}
	goto c
	goto c
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, Q, R, S, T, U, V, W, t, u, v, n, d, i, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, o, p, w, aq, x, y, ar, as, at, au, c, z, av, aw, ax int64
	var ay, j, e, az, aA, aB, aC, k, l, aD, aE, A, q, aF, aG, B int64
	var aH, b, aI, aJ, C, D, E, aK, F, aL, aM, aN, aO, aP, aQ, aR int32
	var G, H, I, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5 int32
	var g, J, r, K, L, a6, a7, a8, h, N, s, O, a9, P float64
	_, _ = aX, a0
	f = 0
	aH = m.G0
	b = aH - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	Fn2612(m, b+576, b+368, 88008, 1253096)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if S == 1 {
		C = b + 576
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	Fn1001(m, b+512, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	C = b + 512
g:
	g = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
i:
	if E&18874368 == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	Fn2612(m, b+512, b+336, 87840, 1253168)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+512))
	t = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l5))) = L
	u = t & 4294967295
	if u != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto c
	}
j:
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	v = 0
	n = u
	d = v
	i = v
d:
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Fn2612(m, b+480, b+320, 87784, 1253240)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if Z != 1 {
		goto e
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(a6, float64(22)) != 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	Fn2612(m, b+480, b+304, 87936, 1253312)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aN != 7 {
		k = d
		l = i
		goto f
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		k = d
		l = i
		goto f
	}
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	Fn2612(m, b+480, b+288, 87784, 1253384)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if ae != 1 {
		j = d
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(a8, float64(30)) != 0 {
		j = d
		goto b
	}
	if n != 9 {
		goto k
	}
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	Fn1099(m, b+560, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if al == 1 {
		G = b + 560
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	Fn1001(m, b+480, b+240)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	G = b + 480
m:
	h = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
o:
	if I&18874368 == 0 {
		j = d
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn2612(m, b+480, b+224, 87856, 1253528)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	Fn2612(m, b+480, b+208, 88296, 1253600)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aq
	if base.I32_wrap_i64(w) != 7 {
		goto p
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		j = d
		goto b
	}
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aU == 0 {
		goto q
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	Fn1531(m, b+480, b+192, 88296, b+176, 1253672, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	Fn2612(m, b+528, b+160, 87840, 1253744)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if d == 6 {
		goto r
	}
	aX = Fn2579(m, F+580, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	Fn851(m, b+480, b+144, l2, b+128, b+112, b+96, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	j = 6
b:
	if i == 6 {
		goto s
	}
	a0 = Fn2579(m, F+586, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
s:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	Fn857(m, b+480, b+64, l2, b+48, b+32, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = j
	l = 6
f:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn2612(m, b+480, b, 87808, 1253816)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+480))
	A = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l5))) = P
	q = A & 4294967295
	if q != 7 {
		n = q
		d = k
		i = l
		goto d
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		n = q
		d = k
		i = l
		goto d
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 0 {
		goto t
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
u:
	m.G0 = b + 592
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		D = 0
		goto v
	}
	J = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), J)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto w
	}
	K = r
x:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
v:
	E = D
	goto i
w:
	K = base.F64_add(r, J)
	goto x
q:
	Fn2501(m, 42, 67560)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn2612(m, b+480, b+272, 32800, 1253456)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	goto l
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		H = 0
		goto y
	}
	N = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), N)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto z
	}
	O = s
A:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
y:
	I = H
	goto o
z:
	O = base.F64_add(s, N)
	goto A
t:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto u
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, A, B, C, D, E, k, F, G, l, H, I, c, n, J, K int64
	var L, N, d, O, P, Q, R, S, T, U, V, W, X, Y, o, Z int64
	var e, aa, ab, ac, ad, ae, af, p, q, f, ag, ah, ai, aj, ak, al int64
	var r, s, g, am, an, ao, ap, aq, ar, t int64
	var as, b, at, au, av, aw, ax, u, ay, az, aA, aB, aC, aD, aE, aF int32
	var v, w, x, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU int32
	var aV, i, y, j, z, aW, aX float64
	_, _, _, _ = ay, aB, aI, aQ
	h = 0
	as = m.G0
	b = as - 752
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	Fn2612(m, b+688, b+480, 87784, 1250720)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if C != 1 {
		goto c
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_ne(aV, float64(30)) != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	Fn2612(m, b+736, b+464, 87856, 1250792)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if av == 0 {
		goto d
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	Fn1531(m, b+720, b+448, 88296, b+432, 1250864, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	Fn2612(m, b+704, b+416, 87840, 1253024)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	ay = Fn2579(m, u+580, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	Fn851(m, b+672, b+400, l2, b+384, b+368, b+352, b+336)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn2579(m, u+586, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	O = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	Fn857(m, b+560, b+320, l2, b+304, b+288, b+272)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT == 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
f:
	m.G0 = b + 752
	return
a:
	return
d:
	Fn2501(m, 42, 67560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	Fn2612(m, b+736, b+256, 88008, 1253888)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if U == 1 {
		v = b + 736
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	Fn1001(m, b+688, b+240)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	v = b + 688
g:
	i = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
i:
	if x&33554432 == 0 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Fn2612(m, b+720, b+224, 87840, 1253960)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = o
	Z = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l5))) = Z
	if base.I32_wrap_i64(o) != 7 {
		goto k
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto b
	}
k:
	aH = *(*int32)(unsafe.Add(a, _consts[41]))
	aI = Fn2579(m, aH+587, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	aa = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn858(m, b+672, b+208, l2, b+192, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	Fn2612(m, b+672, b+144, 87808, 1254032)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l5))) = q
l:
	aM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aM != 7 {
		goto m
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		goto b
	}
m:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn858(m, b+672, b+128, l2, b+112, b+96, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn2612(m, b+672, b+64, 87808, 1254032)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l5))) = s
	goto l
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		w = 0
		goto n
	}
	y = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), y)), i)
	if base.F64_lt(j, float64(0)) != 0 {
		goto o
	}
	z = j
p:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
n:
	x = w
	goto i
o:
	z = base.F64_add(j, y)
	goto p
j:
	aP = *(*int32)(unsafe.Add(a, _consts[41]))
	aQ = Fn2579(m, aP+586, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn857(m, b+688, b+48, l2, b+32, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
e:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto f
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, I, J, e, f, g, h, K, L, c, N, O, P, Q, i, j int64
	var R, S, k, l, T, U, n, o, V, W, X, Y, Z, aa, ab, p int64
	var ac, ad, ae, q, r, af, ag, s, t, ah, ai, u, v, aj, ak, w int64
	var x, al, am, y, z, an, ao, A, B, ap, aq, C, D, ar, as, E int64
	var F, at, au, av, aw, G int64
	var ax, b, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var H, aV, aW float64
	_ = aB
	d = 0
	ax = m.G0
	b = ax - 800
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	Fn2612(m, b+768, b+496, 87824, 1247336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	H = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = H
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if base.I32_wrap_i64(e) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(H) == 0 {
		goto d
	}
c:
	if f == 0 {
		goto e
	}
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	Fn1531(m, b+768, b+480, 87824, b+464, 1247408, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[41]))
	aB = Fn2579(m, aA+597, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	Fn863(m, b+688, b+448, l2, b+432, b+416, b+400)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	if f == 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	Fn1531(m, b+688, b+384, 87840, b+368, 1247480, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	Fn1531(m, b+688, b+352, 87792, b+336, 1247552, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	Fn1531(m, b+688, b+320, 87808, b+304, 1247624, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Fn2612(m, b+688, b+288, 87784, 1247696)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if Z != 1 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_ne(aV, float64(5)) != 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	Fn2612(m, b+752, b+272, 87856, 1247768)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	ac = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ac
	if base.I32_wrap_i64(p) != 7 {
		goto g
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto b
	}
g:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	Fn848(m, b+688, l2, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Fn1531(m, b+688, b+240, 87856, b+224, 1247840, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	Fn1531(m, b+688, b+208, 4488, b+192, 1247912, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	Fn1531(m, b+688, b+176, 87920, b+160, 1247984, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	Fn1531(m, b+688, b+144, 87976, b+128, 1248056, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn1531(m, b+688, b+112, 87936, b+96, 1248128, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn1531(m, b+688, b+80, 87904, b+64, 1248200, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn1531(m, b+688, b+48, 87856, b+32, 1248272, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn1531(m, b+688, b+16, 87960, b, 1248344, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS == 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
i:
	m.G0 = b + 800
	return
a:
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto i
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, D, E, F, G, H, I, J, K, g, h, L, N, O, P, Q int64
	var R, S, T, i, j, U, k, V, W, l, n, o, p, q, r, s int64
	var X, Y, Z, aa, ab, t, ac, ad, u, ae, af, ag, ah, ai, aj, v int64
	var ak, al, am, an, ao, ap, w, aq, ar, x int64
	var as, b, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, y, z, aJ, aK, aL, aM, A, aN, aO int32
	var aP, aQ, aR, d, f, aS, aT, e, B, C, aU, aV, aW, aX, aY float64
	c = 0
	as = m.G0
	b = as - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at != 7 {
		goto d
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = d
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 1 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn2612(m, b+304, b+240, 87936, 1257920)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	Fn2612(m, b+336, b+224, 99552, 1257992)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn2612(m, b+320, b+208, 99568, 1258064)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
i:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn2612(m, b+304, b+192, 87936, 1258136)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aD != 7 {
		goto j
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		e = f
		goto k
	}
j:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn2612(m, b+304, b+176, 87936, 1258208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	Fn2612(m, b+304, b+160, 99552, 1258280)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(k) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aT) != 0))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = e
	B = float64(0)
	if base.F64_gt(e, B)|base.F64_lt(e, B) != 1 {
		goto l
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn2612(m, b+304, b+144, 87936, 1258352)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn2612(m, b+304, b+128, 99552, 1258424)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Fn2612(m, b+304, b+112, 99568, 1258496)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l2))) = r
l:
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if X != 1 {
		goto b
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(C, aU) != 0 {
		goto b
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 400
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	Fn2612(m, b+304, b+288, 87936, 1257704)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if av != 7 {
		goto f
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto f
	}
	d = float64(0)
	goto e
a:
	return
f:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	Fn2612(m, b+368, b+272, 87936, 1257776)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	Fn2612(m, b+352, b+256, 99552, 1257848)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+360))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = base.F64_convert_i32_u(base.B2i32(ay != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aR) != 0))
	goto e
n:
	Fn2501(m, 42, 67560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	if t != 7 {
		goto o
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto g
	}
o:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn2612(m, b+304, b+64, 99432, 1258568)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	if base.I32_wrap_i64(u) != 1 {
		goto p
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
h:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	aX = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_add(aX, float64(1))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	if base.I32_wrap_i64(v) == 0 {
		goto n
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn1531(m, b+304, b+32, 99432, b+16, 1258640, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if w == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	aY = *(*float64)(unsafe.Add(a, uint32(b)+384))
	A = base.B2i32(w != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aY) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(A)
	if A != 1 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn850(m, b+368, l1, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+392))
	z = base.I32_wrap_i64(s)
	if z&-129 != 67 {
		goto q
	}
	if y&-129 == 67 {
		goto r
	}
q:
	if z != y {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(C) != base.I32_trunc_sat_f64_u(aV) {
		goto b
	}
	goto c
r:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	aJ = Fn2594(m, b+96, b+80)
	a = m.M
	if aJ != 0 {
		goto c
	}
	goto b
p:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn989(m, b+304, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, ap, b, g, u, v, f, w, x, aq, ar, as, at, au, av, y int32
	var q, z, A, B, C, r, D, E, F, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, G, j, h, aF, d, H, I, aG, n, aH, k, i, aI, e int32
	var J, K, aJ, o, aK, aL, c int32
	var p, L, N, O, P, Q, R, S, aM, aN, T, aO, aP, aQ, U, aR int64
	var aS, V, aT, aU, aV, W, X, Y, aW, aX, aY, aZ, Z, aa, a0, a1 int64
	var ab, ac, a2, a3, a4, a5, a6, a7, ad, ae, a8, a9, af, ag, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, ah, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, ai, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, aj, ak, s, al, am, t, an, ao, bG, bH, bI, bJ, bK, bL float64
	var bM, bN float64
	l = 0
	p = 0
	ap = m.G0
	b = ap - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = base.I32_wrap_i64(L)
	N = 4294967295
	O = L & N
	P = 7
	bE = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = base.I32_trunc_sat_f64_u(bE)
	v = base.B2i32(g == l) | base.B2i32(O == P)&base.B2i32(u == l)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_wrap_i64(Q)
	R = Q & N
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bF)
	x = base.B2i32(f == l) | base.B2i32(R == P)&base.B2i32(w == l)
	if x != 0 {
		goto k
	}
	if v == 0 {
		goto l
	}
k:
	c = v & x
a:
	m.G0 = b + 496
	return c
l:
	if g != 2 {
		goto m
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(S+-1) {
		goto n
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l0)))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto d
	}
	s = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = s
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	ar = Fn1003(m, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	c = ar
	goto a
m:
	if f != 2 {
		goto o
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(U+-1) {
		goto p
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto e
	}
	t = float64(1)
i:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = t
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	au = Fn1003(m, b+64, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = au
	goto a
d:
	s = float64(0)
	goto h
n:
	if S == 0 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aq = Fn2487(m, b+32)
	a = m.M
	if aq == 0 {
		goto d
	}
	s = float64(1)
	goto h
b:
	return 0
o:
	y = -129
	q = f & y
	z = 67
	A = 5
	W = 7
	B = 0
	C = base.B2i32(q != z) & (base.B2i32(A < f) & (base.B2i32(R != W) | base.B2i32(w != B)))
	r = g & y
	D = base.B2i32(r != z) & (base.B2i32(A < g) & (base.B2i32(O != W) | base.B2i32(u != B)))
	if D != 1 {
		goto j
	}
	if C == 0 {
		goto j
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Y != 1 {
		goto q
	}
	if X != 1 {
		goto c
	}
	if base.F64_ne(an, ao) != 0 {
		goto c
	}
	c = 1
	goto a
e:
	t = float64(0)
	goto i
p:
	if U == 0 {
		goto e
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	at = Fn2487(m, b+80)
	a = m.M
	if at == 0 {
		goto e
	}
	t = float64(1)
	goto i
j:
	if D == 0 {
		goto r
	}
	if g != 10 {
		goto s
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	aa = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn1127(m, b+464, b+176, b+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
t:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	az = Fn1003(m, b+144, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	c = az
	goto a
c:
	c = 0
	goto a
q:
	E = base.I32_wrap_i64(X)
	F = base.I32_wrap_i64(Y)
	if F&-129 != 67 {
		goto u
	}
	if E&-129 == 67 {
		goto v
	}
u:
	if F != E {
		goto c
	}
	if base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(ao) {
		goto c
	}
	c = 1
	goto a
v:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	aw = Fn2594(m, b+112, b+96)
	a = m.M
	if aw == 0 {
		goto c
	}
	c = 1
	goto a
r:
	if C == 0 {
		goto w
	}
	if f != 10 {
		goto x
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	ae = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	Fn1127(m, b+448, b+272, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
y:
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	aD = Fn1003(m, b+240, b+224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	c = aD
	goto a
s:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	ac = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn1127(m, b+464, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto t
w:
	G = 67
	if base.B2i32(r == G)&base.B2i32(q == G) != 0 {
		goto z
	}
	if g != f {
		goto A
	}
z:
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	j = b + 336
	h = b + 320
	aF = m.G0
	d = aF - 32
	m.G0 = d
	ah = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if ah != 1 {
		goto B
	}
	bk = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bG = *(*float64)(unsafe.Add(a, uint32(j)))
	bH = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(bk == 1) & base.F64_eq(bG, bH)
f:
	m.G0 = d + 32
	c = base.B2i32(n != 0)
	goto a
x:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	ag = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	Fn1127(m, b+448, b+304, b+288)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto y
A:
	if r != 67 {
		goto C
	}
	if f == 1 {
		goto D
	}
	c = 0
	goto a
B:
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = base.I32_wrap_i64(ah)
	if I&-129 != 67 {
		goto E
	}
	if H&-129 == 67 {
		bl = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(d))) = bn
		bo = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
		aG = Fn2594(m, d+16, d)
		a = m.M
		n = aG
		goto f
	}
E:
	if I != H {
		n = 0
		goto f
	}
	bI = *(*float64)(unsafe.Add(a, uint32(j)))
	bJ = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(bI) == base.I32_trunc_sat_f64_u(bJ))
	goto f
C:
	if q == 67 {
		goto F
	}
	c = 0
	goto a
D:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	Fn1119(m, b+432, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	k = b + 368
	i = b + 352
	aI = m.G0
	e = aI - 32
	m.G0 = e
	ai = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if ai != 1 {
		goto G
	}
	bv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bK = *(*float64)(unsafe.Add(a, uint32(k)))
	bL = *(*float64)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(bv == 1) & base.F64_eq(bK, bL)
g:
	m.G0 = e + 32
	c = base.B2i32(o != 0)
	goto a
G:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = base.I32_wrap_i64(ai)
	if K&-129 != 67 {
		goto H
	}
	if J&-129 == 67 {
		bw = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bw
		bx = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(e))) = by
		bz = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bz
		aJ = Fn2594(m, e+16, e)
		a = m.M
		o = aJ
		goto g
	}
H:
	if K != J {
		o = 0
		goto g
	}
	bM = *(*float64)(unsafe.Add(a, uint32(k)))
	bN = *(*float64)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(bM) == base.I32_trunc_sat_f64_u(bN))
	goto g
F:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	aK = Fn1003(m, b+416, b+400)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	c = aK
	goto a
}
func Fn1024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, G, ax, ay, H, s, c, g, I, az, aA, aB, J, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, N, O, P, Q int64
	var aN, z, h, R, aO, aP, aQ, S, aR, aS, aT, aU, i, t int64
	var aV, b, T, U, aW, aX, aY, V, A, j, W, aZ, n, X, f, B int32
	var a0, Y, o, a1, a2, a3, Z, a4, aa, a5, ab, a6, ac, a7, a8, ad int32
	var ae, af, ag, ah, a9, ai, aj, ak, ba, al, am, an, C, u, bb, bc int32
	var bd, be, v, bf, ao, w, ap, aq, p, bg, bh, bi, ar, bj, bk, as int32
	var D, bl int32
	var bm, bn, bo, at, au, k, d, av, E, F, x, l, aw, y float64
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
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	T = Fn2607(m, b+224, b+208)
	a = m.M
	if T != 2 {
		V = T
		goto i
	}
	if G == 2 {
		goto c
	}
	if G&4294967167 != 67 {
		goto c
	}
	U = base.I32_trunc_sat_f64_u(bm)
	if U != 0 {
		goto r
	}
	t = r
	y = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 368
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bn)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	W = j + A
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ != 0 {
		goto s
	}
	t = 1
	y = float64(0)
	goto d
i:
	if V == 0 {
		goto c
	}
	t = r
	y = float64(0)
	goto d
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
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(bo)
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
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a2) <= uint32(o) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a3+o<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
f:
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
	aa = Fn2607(m, b+160, b+144)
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
	ac = Fn2607(m, b+96, b+80)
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
	aj = Fn2607(m, b+64, b+48)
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
	am = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[5]))))
	C = am * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(bb) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = u + an
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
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
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bh) <= uint32(p) {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bi+p<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
h:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
S:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn2586(m, b+352, base.I32_trunc_sat_f64_u(x), b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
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
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aw, base.F64_convert_i32_u(bl)) != 0 {
		f = D
		c = i
		k = aw
		d = l
		B = n
		goto t
	}
	t = i
	y = l
	goto d
v:
	Y = -1
	goto w
e:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto f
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
	Fn1121(m, b+304, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto y
x:
	if g&4398046511104 != 0 {
		Z = b + 352
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
b:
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
	Fn1601(m, b+256, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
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
	be = Fn2503(m, an, 72)
	a = m.M
	v = be
	goto N
P:
	aq = -1
	goto Q
g:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto h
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
	Fn1121(m, b+288, b+32, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto S
R:
	if h&4398046511104 != 0 {
		ar = b + 352
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
T:
	D = 2147483647
	goto U
}
func Fn1083(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, ap, aq, ar, as, at, au, av, aw, ax, O, ay, az, P, aA, aB int64
	var aC, aD, Q, aE, aF int64
	var aG, b, k, A, R, B, l, S, T, aH, U, q, aI, r, s, V int32
	var n, W, X, o, C, aJ, D, E, aK, Y, p, F, aL, aM, Z, aa int32
	var aN, aO, aP, aQ, ab, ac, f, ad, G, t, H, u, aR, aS, aT, aU int32
	var aV, I, ae, af, v, J, ag, d, aW int32
	var aX, w, aY, x, e, ah, c, ai, K, aj, aZ, g, L, ak, al, i float64
	var am, an, y, ao, a0, z, j, a1, h float64
	N = 0
	aG = m.G0
	b = aG - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&-129 != 67 {
		d = -1
		goto a
	}
	A = -1
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l0)))
	B = base.I32_trunc_sat_f64_u(aX)
	l = R + B
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S != A {
		p = S
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	T = b + 112
	w = float64(0)
	aH = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(T)))
	q = U + base.I32_trunc_sat_f64_u(aY)
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(U+(aI-r)+-4)))
	if s < aH {
		e = w
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if -1 < V {
		E = V
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(T)+8))
	n = base.I32_wrap_i64(ar)
	if 83 <= n {
		goto q
	}
	o = 1
d:
	C = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if -1 < C {
		goto r
	}
	if s < r {
		e = w
		goto c
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(s-r), base.F64_convert_i32_u(o)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto i
	}
	D = base.I32_trunc_sat_f64_s(x)
s:
	if D < 0 {
		e = w
		goto c
	}
	E = D
h:
	e = base.F64_convert_i32_u(E)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto j
	}
	Y = base.I32_trunc_sat_f64_s(e)
t:
	p = Y
p:
	if p == 0 {
		d = A
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	if k != 195 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F < 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	ah = base.F64_convert_i32_u(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ah
	z = ah
e:
	j = base.F64_add(z, float64(-48))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_s(j)
w:
	if 9 < uint32(f) {
		d = A
		goto a
	}
	if f != 0 {
		goto x
	}
	ad = -1
y:
	if 1 < p {
		goto z
	}
	G = f
A:
	if f == 0 {
		d = G
		goto a
	}
	if p < 2 {
		d = G
		goto a
	}
	t = f
	H = 0
B:
	u = H + 1
	if k != 195 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if aR <= u {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+5+H))))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(aS)
	I = b + 160
l:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	a1 = *(*float64)(unsafe.Add(a, uint32(I)))
	h = base.F64_add(a1, float64(-48))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto m
	}
	v = base.I32_trunc_sat_f64_s(h)
E:
	J = -1
	if 9 < uint32(v) {
		d = J
		goto a
	}
	if 214748364 < t {
		d = J
		goto a
	}
	if base.B2i32(t == 214748364)&base.B2i32(6 < uint32(v)) != 0 {
		d = J
		goto a
	}
	ag = v + t*10
	if p+-1 != u {
		t = ag
		H = u
		goto B
	}
	d = ag
a:
	m.G0 = b + 192
	return d
F:
	Fn2501(m, 42, 2800)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto G
	}
	W = 8
H:
	if n == 89 {
		goto I
	}
	X = W
J:
	o = X
	goto d
G:
	W = 4
	goto H
I:
	X = 2
	goto J
i:
	aJ = Fn2490(m, x)
	a = m.M
	D = aJ
	goto s
r:
	if C*o+r <= s {
		E = C
		goto h
	}
	e = w
	goto c
j:
	aK = Fn2490(m, e)
	a = m.M
	Y = aK
	goto t
u:
	if k != 67 {
		goto F
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn1063(m, b+176, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	ao = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ao
	if O == 1 {
		z = ao
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	Fn1001(m, b+176, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+176))
	z = a0
	goto e
v:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aM != 1 {
		goto K
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ge(c, float64(0)) == 0 {
		g = c
		goto f
	}
	if base.F64_lt(c, base.F64_convert_i32_s(F)) == 0 {
		g = c
		goto f
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
M:
	an = base.F64_add(base.F64_convert_i32_u(B), base.F64_convert_i32_s(aa))
N:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(an))+4)))
	y = base.F64_convert_i32_u(aO)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	z = y
	goto e
f:
	L = float64(0)
	if base.F64_gt(g, L)|base.F64_lt(g, L) != 1 {
		i = L
		goto g
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	i = g
g:
	am = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(i, float64(0)) != 0 {
		y = am
		goto n
	}
	if base.F64_ge(i, base.F64_convert_i32_s(F)) != 0 {
		y = am
		goto n
	}
	an = base.F64_add(i, base.F64_convert_i32_u(B))
	goto N
K:
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn989(m, b+176, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = aZ
	goto f
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		Z = 0
		goto P
	}
	ai = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ai)), c)
	if base.F64_lt(K, float64(0)) != 0 {
		goto Q
	}
	aj = K
R:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
P:
	aa = Z
	goto M
Q:
	aj = base.F64_add(K, ai)
	goto R
b:
	return 0
O:
	ak = float64(0)
	al = base.F64_trunc(g)
	if base.F64_eq(al, ak) != 0 {
		i = ak
		goto g
	}
	i = al
	goto g
k:
	if base.F64_lt(j, float64(0)) != 0 {
		goto S
	}
	ab = 2147483647
T:
	if base.F64_ne(j, j) != 0 {
		goto U
	}
	ac = ab
V:
	f = ac
	goto w
S:
	ab = -2147483648
	goto T
U:
	ac = 0
	goto V
x:
	ad = f
	goto y
z:
	G = ad
	goto A
o:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	if Q == 1 {
		I = b + 160
		goto l
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn1001(m, b+176, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	I = b + 176
	goto l
D:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 9221120237041090560
	goto o
C:
	if k != 67 {
		goto W
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(u)
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn1063(m, b+144, b+32, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto o
W:
	Fn2501(m, 42, 2800)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if base.F64_lt(h, float64(0)) != 0 {
		goto X
	}
	ae = 2147483647
Y:
	if base.F64_ne(h, h) != 0 {
		goto Z
	}
	af = ae
aa:
	v = af
	goto E
X:
	ae = -2147483648
	goto Y
Z:
	af = 0
	goto aa
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, J, i, p, d, q, K, L, r, s, N, O, k, t, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, l, aa, ab, ac, ad, ae int64
	var af, u, v, ag, ah, w, ai, aj, x, ak, al, am, an, y, ao int64
	var ap, b, j, f, aq, ar, as, z, at, au, av, A, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, g, B, aH, aI, aJ, C, aK, aL int32
	var aM, aN, n, D, o, E, aO, aP, F, G, H, aQ, h, I float64
	e = 0
	ap = m.G0
	b = ap - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = j + base.I32_trunc_sat_f64_u(aM)
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aq) < 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ar) < 2 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(j+as)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
n:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if au != 0 {
		goto o
	}
p:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	r = 4675414811884912640
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1271(m, b+384, b+240, b+224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+384))
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	t = k & 4294967295
	if t != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn1135(m, l0, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
h:
	m.G0 = b + 400
	return
d:
	Fn2501(m, 42, 46624)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn1141(m, b+288, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aD != 0 {
		goto q
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto e
	}
q:
	u = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn1139(m, b+384, b+96, b+80, 378559351)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if aF != 2 {
		goto j
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto j
	}
	Fn2501(m, 42, 46552)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 46480)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 7248)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+av)))
	if d != 0 {
		goto s
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	goto c
m:
	if c&4398046511104 == 0 {
		goto t
	}
	z = b + 384
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+384))
	i = J
	n = aN
u:
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto b
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = n
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		goto p
	}
	goto n
t:
	i = int64(uint64(c)>>43) & 255
	n = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto u
s:
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		A = b + 384
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
g:
	if t != 6 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn1689(m, b+384, b+208, b+192, b+176, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = o
	if 1 < uint64(l+-1) {
		goto w
	}
	E = float64(0)
	if base.F64_gt(o, E)|base.F64_lt(o, E) == 1 {
		goto i
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
w:
	if l == 0 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	az = Fn2487(m, b+144)
	a = m.M
	if az != 0 {
		goto i
	}
	goto k
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto h
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	g = base.I32_wrap_i64(w)
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = base.I32_trunc_sat_f64_u(F)
	if base.B2i32(g == 7)&base.B2i32(B == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = F
	if g == 7 {
		C = B
		goto l
	}
	if g != 33 {
		goto x
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn1245(m, b+384, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(x+-1) {
		goto y
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	H = float64(0)
	h = base.F64_convert_i32_u(base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1)
f:
	I = float64(0)
	if base.F64_gt(h, I)|base.F64_lt(h, I) == 1 {
		goto d
	}
	goto e
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j+C)+4)))
	h = base.F64_convert_i32_u(aK & 1)
	goto f
x:
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn1129(m, b+368, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	if base.I32_wrap_i64(y) != 7 {
		goto e
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	C = base.I32_trunc_sat_f64_u(aQ)
	goto l
y:
	if base.B2i32(x == 0) != 0 {
		h = base.F64_convert_i32_u(int32(1))
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	aI = Fn2487(m, b+48)
	a = m.M
	h = base.F64_convert_i32_u(base.B2i32(aI == 0))
	goto f
}
func Fn1169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, e, B, C, D, E, F, l, n, G, H, I, J, o, K int32
	var L, N, p, q, O, h, P, Q int32
	var i, R, r, s, d, t, S, T, u, U, f, v, c, V float64
	var W, X, Y, Z, aa, ab, ac, j, w, ad, ae, af, ag, ah, ai, aj int64
	var k, ak, g, x, al, am, an, ao, y, ap, aq, ar, as, at, au, av int64
	var aw, z, ax, ay, az, aA, aB, aC, aD, aE int64
	A = m.G0
	b = A - 288
	m.G0 = b
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(W)
	switch e {
	case 0:
		goto j
	default:
	case 7:
		goto k
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn1165(m, b+272, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(R, float64(0)) != 0 {
		goto l
	}
	d = float64(32160)
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn1121(m, b+272, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	l = base.I32_wrap_i64(j)
	if l|128 == 195 {
		goto m
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	n = base.I32_wrap_i64(w)
	if n == 7 {
		goto e
	}
	if n != 33 {
		goto n
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn1131(m, b+256, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	S = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = ag
	u = S
o:
	if base.I32_wrap_i64(k) != 0 {
		g = k
		f = u
		goto p
	}
q:
	Fn1412(m, b+272, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	U = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = ak
	f = U
p:
	Fn1412(m, b+224, 7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if g != 1 {
		goto r
	}
	h = base.B2i32(x == 1) & base.F64_eq(f, v)
f:
	if base.B2i32(l|base.I32_trunc_sat_f64_u(t) == 0)&h != 1 {
		c = d
		goto a
	}
	switch e + -4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		c = d
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 24:
		goto z
	case 25:
		goto A
	case 26:
		goto B
	case 27:
		goto C
	case 28:
		goto D
	case 45:
		goto E
	case 46:
		goto F
	}
a:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4674674840559419392
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
g:
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn1167(m, b+208, b+64, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4664515353118769152
	if z&4294967167 == 67 {
		goto G
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn982(m, b+272, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
G:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn1167(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 288
	return
k:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674558292326875136
	goto h
j:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674551695257108480
	goto h
c:
	return
l:
	if e != 6 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))))
	if E&7 == 1 {
		goto I
	}
	r = float64(32200)
J:
	d = r
	goto b
H:
	if 9 <= uint32(e+-40) {
		goto K
	}
	d = float64(32216)
	goto b
I:
	r = float64(32176)
	goto J
K:
	if e&-33 == 2 {
		d = float64(32232)
		goto b
	}
	s = float64(32144)
	switch e + -1 {
	case 0, 34:
		goto L
	case 1, 2, 3, 4, 5, 6, 7, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		d = s
		goto b
	case 8:
		goto M
	case 9:
		goto N
	case 35:
		goto i
	default:
	}
	if e == 67 {
		goto i
	}
	if e != 195 {
		d = s
		goto b
	}
i:
	d = float64(32264)
	goto b
L:
	d = float64(32248)
	goto b
M:
	d = float64(32288)
	goto b
N:
	d = float64(32280)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4674674840559419392
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	if j&4294967167 == 67 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn982(m, b+272, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	goto g
e:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = J + base.I32_trunc_sat_f64_u(T)
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	k = aj
	u = base.F64_convert_i32_s(K)
	goto o
n:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn1129(m, b+272, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if I != 7 {
		goto q
	}
	goto e
r:
	p = base.I32_wrap_i64(x)
	q = base.I32_wrap_i64(g)
	if q&-129 != 67 {
		goto O
	}
	if p&-129 == 67 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
		O = Fn2594(m, b+96, b+80)
		a = m.M
		h = base.B2i32(O != 0)
		goto f
	}
O:
	if q != p {
		c = d
		goto a
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(v))
	goto f
F:
	c = float64(32520)
	goto a
E:
	c = float64(32496)
	goto a
A:
	c = float64(32472)
	goto a
y:
	c = float64(32456)
	goto a
x:
	c = float64(32432)
	goto a
w:
	c = float64(32416)
	goto a
s:
	c = float64(32400)
	goto a
t:
	c = float64(32384)
	goto a
D:
	c = float64(32368)
	goto a
z:
	c = float64(32352)
	goto a
B:
	c = float64(32336)
	goto a
C:
	c = float64(32320)
	goto a
u:
	c = float64(32312)
	goto a
v:
	c = float64(32304)
	goto a
}
func Fn1200(m *base.Module, l0 int32) {
	a := m.M
	var ab, ac, b, k, p, ad, z, ae, af, A, ag, q, B, h, ah, r int32
	var c, ai, C, f, s, aj, ak, d, t, u, al, am, v, w, an, ao int32
	var D, ap, E, F, e, i, x, aq, l, ar, as, at, y, G, au, av int32
	var aw, ax, ay, az, aA, aB, aC int32
	var H, aD, aE, I, J, aF, aG, aH, aI, aJ, aK, aL, K, L, aM, aN int64
	var N, n, aO, aP, aQ, O, o, aR, aS, aT, P, Q, R, S, T, U int64
	var V, W, X, Y int64
	var aU, aV, aW, g, aX, aY, j, aZ, Z, aa float64
	_, _, _, _, _ = ab, ad, af, ai, as
	ab = 0
	ac = m.G0
	b = ac - 464
	m.G0 = b
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	if p <= k {
		goto d
	}
	aU = *(*float64)(unsafe.Add(a, _consts[57]))
	if base.F64_eq(aU, float64(0)) != 0 {
		goto f
	}
	ad = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, _consts[58]))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(aV)+k<<1)+4)))
	q = z
	B = ae
g:
	if B != 60 {
		goto d
	}
	h = k + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 0
	if p <= h {
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	r = p
	c = h
	g = float64(0)
i:
	ai = 0
	aX = *(*float64)(unsafe.Add(a, _consts[58]))
	C = base.I32_trunc_sat_f64_u(aX)
	f = q + C
	aY = *(*float64)(unsafe.Add(a, _consts[57]))
	s = base.F64_eq(aY, float64(0))
	if s != 0 {
		goto j
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1)+4)))
	d = aj
k:
	if d == 62 {
		goto l
	}
	if d&64512 != 55296 {
		goto m
	}
	t = 1
	u = c + t
	if r <= u {
		e = d
		j = g
		i = t
		goto b
	}
	if s != 0 {
		goto n
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f+u<<1)+4)))
	v = al
o:
	if v&64512 != 56320 {
		e = d
		j = g
		i = t
		goto b
	}
	e = d<<10 + v + -56613888
	j = g
	i = 2
b:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	Fn1593(m, b+448, e, b+192)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	x = Fn2481(m, ah, 72)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = q + x
	if e != 0 {
		goto q
	}
	I = -2243003720663040
r:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(x)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn1101(m, b+368, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	Fn1167(m, b+448, b+160, b+144)
	a = m.M
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[55]))
	y = at + i
	*(*int32)(unsafe.Add(a, _consts[55])) = y
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	if y < G {
		r = G
		c = y
		g = j
		goto i
	}
h:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	L = 4673623707443265536
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn1174(m, b, b+128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = 4673652294745587712
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn1174(m, b, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = 4673634702559543296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn1174(m, b, b+112)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = 4673634702559543296
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn1174(m, b, b+208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = 4673634702559543296
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn1174(m, b, b+224)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = 4673614911350243328
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn1174(m, b, b+240)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, _consts[58]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aW)+k)+4)))
	q = A
	B = ag
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[55])) = c + 1
	if h == c {
		goto s
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto u
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
c:
	m.G0 = b + 464
	return
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+c)+4)))
	d = ak
	goto k
m:
	if d == 92 {
		goto v
	}
	e = d
	j = g
	i = 1
	goto b
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+u)+4)))
	v = am
	goto o
v:
	w = c + 1
	if r <= w {
		goto e
	}
	if s != 0 {
		goto w
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<1)+4)))
	D = an
x:
	if D != 117 {
		goto e
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = c + 2
	E = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = E | 16
	F = Fn1597(m, 117)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = E
	if F <= -1 {
		goto t
	}
	e = F
	j = float64(1)
	i = ap
	goto b
w:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+w)+4)))
	D = ao
	goto x
a:
	return
q:
	I = base.I64_reinterpret_f64(base.F64_convert_i32_u(e))
	goto r
u:
	av = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(C)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	Z = base.F64_convert_i32_s(c)
	aa = base.F64_convert_i32_s(h)
	if av != 195 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = Z
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn1562(m, l0, b+48, b+32, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
y:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = Z
	O = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	Fn1111(m, l0, b+96, b+80, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, W, k, z, d, A, X, Y, B, C, Z, aa, o, D, E int64
	var ab, ac, ad, F, ae, af, ag, ah, ai, aj, ak, al, am, p, an, ao int64
	var G, ap, aq, ar, H, as, at, au, av, l, aw, ax int64
	var ay, b, h, e, az, aA, aB, I, aC, aD, aE, J, aF, q, K, aG int32
	var aH, aI, aJ, aK, aL, aM, r, s, L, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV int32
	var aW, aX, t, N, u, aY, O, P, aZ, f, v, Q, w, R, S, x float64
	var a0, T, U, a1, g, y, V, n, i float64
	j = 0
	ay = m.G0
	b = ay - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = h + base.I32_trunc_sat_f64_u(aW)
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(az) < 2 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aA) < 2 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+aB)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
m:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD != 0 {
		goto n
	}
o:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	B = 4675426906512818176
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn1271(m, b+304, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	D = o & 4294967295
	if D != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto h
	}
	u = float64(0)
	q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if q&-129 == 67 {
		i = u
		goto d
	}
	if q < 6 {
		i = u
		goto d
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aY) == 0) != 0 {
		i = u
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	K = base.I32_wrap_i64(E)
	if K == 7 {
		goto i
	}
	if K != 33 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1245(m, b+304, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(F+-1) {
		goto q
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = float64(0)
	f = base.F64_convert_i32_u(base.F64_gt(O, P) | base.F64_lt(O, P) ^ 1)
e:
	v = float64(0)
	if base.F64_gt(f, v)|base.F64_lt(f, v) != 0 {
		goto r
	}
	Q = float64(1)
s:
	i = Q
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 320
	return
b:
	Fn2501(m, 42, 7248)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+aE)))
	if d != 0 {
		goto t
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	goto c
l:
	if c&4398046511104 == 0 {
		goto u
	}
	I = b + 304
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = W
	t = aX
v:
	if k == 0 {
		goto b
	}
	if k != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto b
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		goto o
	}
	goto m
u:
	k = int64(uint64(c)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto v
t:
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		J = b + 304
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
h:
	if D != 6 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn1682(m, b+304, b+176, b+160, b+144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	if 1 < uint64(p+-1) {
		goto y
	}
	R = float64(0)
	r = base.F64_gt(w, R) | base.F64_lt(w, R)
j:
	S = base.F64_convert_i32_s(r)
	x = float64(0)
	s = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if s&-129 == 67 {
		n = x
		goto g
	}
	if s < 6 {
		n = x
		goto g
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a0) == 0) != 0 {
		n = x
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	L = base.I32_wrap_i64(G)
	if L == 7 {
		goto k
	}
	if L != 33 {
		goto z
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn1245(m, b+304, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(H+-1) {
		goto A
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = float64(0)
	g = base.F64_convert_i32_u(base.F64_gt(T, U) | base.F64_lt(T, U) ^ 1)
f:
	y = float64(0)
	if base.F64_gt(g, y)|base.F64_lt(g, y) != 0 {
		goto B
	}
	V = float64(1)
C:
	n = V
g:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = n
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	aS = Fn2607(m, b+64, b+48)
	a = m.M
	switch aS {
	case 0, 2:
		goto D
	default:
		i = S
		goto d
	}
i:
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aZ))+4)))
	f = base.F64_convert_i32_u(aK & 1)
	goto e
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn1129(m, b+288, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aJ != 7 {
		f = float64(0)
		goto e
	}
	goto i
q:
	if base.B2i32(F == 0) != 0 {
		f = base.F64_convert_i32_u(int32(1))
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	aH = Fn2487(m, b+16)
	a = m.M
	f = base.F64_convert_i32_u(base.B2i32(aH == 0))
	goto e
r:
	Q = v
	goto s
D:
	Fn2501(m, 42, 46808)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2501(m, 42, 46736)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.B2i32(p == 0) != 0 {
		r = 0
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	aM = Fn2487(m, b+128)
	a = m.M
	r = aM
	goto j
k:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(a1))+4)))
	g = base.F64_convert_i32_u(aR & 1)
	goto f
z:
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1129(m, b+288, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aQ != 7 {
		g = float64(0)
		goto f
	}
	goto k
A:
	if base.B2i32(H == 0) != 0 {
		g = base.F64_convert_i32_u(int32(1))
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	aO = Fn2487(m, b+96)
	a = m.M
	g = base.F64_convert_i32_u(base.B2i32(aO == 0))
	goto f
B:
	V = y
	goto C
}
func Fn1323(m *base.Module) int32 {
	b := m.M
	var V, a, f, W, X, c, Y, e, g, h, i, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, j int32
	var k, l, n, o, p, d, an, q, r, s, t, ao, ap, u, v, w int64
	var x, aq, ar, y, z, A, B, as, at, C, D, E, F, au, av, G int64
	var H, I, J, aw, ax, K, L, N, O, ay, az, P, Q, aA, aB, aC int64
	var aD, R, S, aE, aF, aG, aH, T, U, aI, aJ, aK, aL int64
	_ = ai
	V = m.G0
	a = V - 832
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[61]))
	if f != 0 {
		j = f
		goto b
	}
	W = *(*int32)(unsafe.Add(b, _consts[0]))
	X = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	c = Fn2481(m, X, 7)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = W + c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 281474978283520
	g = c + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(b, _consts[61])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(c)
	k = 4676224052442955776
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	l = 4678247153838063616
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = p
	an = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	Fn1519(m, a+752, a+480, a+464, a+448, a+432, 3)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = 4675406015791890432
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = r
	s = 4678244954814808064
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = t
	ao = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ap
	Fn1312(m, a+752, a+416, a+400, a+384, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = v
	w = 4678243855303180288
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = x
	aq = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ar
	Fn1312(m, a+752, a+368, a+352, a+336, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = z
	A = 4678246054326435840
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = B
	as = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = at
	Fn1312(m, a+752, a+320, a+304, a+288, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 4676225151954583552
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = D
	E = 4678241656279924736
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = F
	au = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = av
	Fn1312(m, a+752, a+272, a+256, a+240, 10)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = 4676156982233661440
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = H
	I = 4678242755791552512
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = J
	aw = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ax
	Fn1312(m, a+752, a+224, a+208, a+192, 10)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = L
	N = 4678248253349691392
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = O
	ay = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = az
	Fn1312(m, a+752, a+176, a+160, a+144, 10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	P = 4678240556768296960
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	aA = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aB
	aC = *(*int64)(unsafe.Add(b, _consts[63]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aC
	aD = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aD
	Fn1312(m, a+752, a+128, a+112, a+96, 10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = 4625196817309499392
	ah = *(*int32)(unsafe.Add(b, _consts[65]))
	if ah != 0 {
		goto e
	}
	ai = Fn1322(m)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = R
	S = 4678149297303191552
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = S
	aE = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = R
	Fn1312(m, a+752, a+80, a+64, a+48, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	T = 4674608869861752832
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = U
	*(*int64)(unsafe.Add(b, uint32(a))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	aI = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aJ
	aK = *(*int64)(unsafe.Add(b, _consts[53]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aK
	aL = *(*int64)(unsafe.Add(b, _consts[54]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aL
	Fn1312(m, a+752, a+32, a+16, a, 2)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, _consts[61]))
	j = am
b:
	m.G0 = a + 832
	return j
a:
	return 0
c:
	i = g
	goto d
}
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, ax, ay, G, H, az, aA, aB, aC, aD, aE, I, d, J, aF int64
	var aG, K, e, L, aH, aI, N, aJ, aK, O, P, aL, aM, aN, aO, aP int64
	var aQ, Q, aR, aS, R, S, aT, aU, aV, aW, aX, aY int64
	var aZ, b, s, T, g, a0, U, V, t, i, a1, a2, a3, a4, j, a5 int32
	var W, k, X, a6, a7, u, Y, a8, a9, ba, Z, bb, bc, bd, be, aa int32
	var ab, ac, ad, v, w, l, ae, n, o, af, bf, ag, ah, x, p, bg int32
	var bh, bi, bj, f, ai, aj, q, ak, al, h, r, y, z, A, am, an int32
	var bk, bl, B, bm, bn, C, ao, bo, bp, bq, D, ap, br, bs int32
	var bt, aq, ar, bu, bv, c, as, at, au, bw, bx, av, aw, by, bz float64
	E = 0
	aZ = m.G0
	b = aZ - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = base.I32_trunc_sat_f64_u(bt)
	g = s + T
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch a0 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Q+-1) {
		goto p
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto e
	}
a:
	m.G0 = b + 288
	return
q:
	Fn2501(m, 45, 5960)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a9 != 0 {
		goto r
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
c:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bb != 1 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bd != 0 {
		goto t
	}
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	as = float64(0)
	if base.F64_gt(c, as) == 0 {
		goto f
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		ab = 0
		goto u
	}
f:
	ab = base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0))
u:
	if base.F64_lt(c, as)|base.F64_gt(c, float64(4.294967295e+09))|ab == 1 {
		goto q
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	v = base.I32_trunc_sat_f64_s(c)
v:
	w = 0
	if w < v {
		goto w
	}
	l = w
x:
	ae = 4
	if ae < l {
		goto y
	}
	n = ae
z:
	if 16777217 <= l {
		goto A
	}
	o = n << 3
	af = o + 16
	if uint32(af) < 8193 {
		goto B
	}
	bf = Fn2503(m, af, 72)
	a = m.M
	f = bf
h:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aj + f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	ak = f + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	if o == ai {
		goto C
	}
	base.MemoryFill(m, aj+ak, int32(0), o)
C:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	h = base.I32_trunc_sat_f64_u(c)
D:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	y = r + f
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) <= uint32(h) {
		B = r
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(A) <= uint32(h) {
		B = r
		goto j
	}
	if uint32(z) < uint32(A) {
		goto E
	}
	am = A
F:
	an = (am - h) << 3
	if an == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	base.MemoryFill(m, r+bk+h<<3, int32(0), an)
G:
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	B = bl
j:
	*(*int32)(unsafe.Add(a, uint32(B+f))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(N+-1) {
		goto H
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto k
	}
	goto a
m:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[5]))))
	t = U * 12
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(a1) <= uint32(i) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = i + V
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = 72
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(i)>>4)))) = uint8(a3)
	j = i
J:
	a5 = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	k = W + j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	X = j + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, W+X, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(F+-1) {
		goto K
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto l
	}
	goto a
I:
	a4 = Fn2503(m, V, 72)
	a = m.M
	j = a4
	goto J
l:
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bu) == 57552 {
		goto a
	}
	G = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1139(m, b+272, b+128, b+112, 132808088)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if u&-129 == 67 {
		goto a
	}
	if u < 6 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Y = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bv) != Y) == Y {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn1148(m, b+240, b+96, b+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
K:
	if F == 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	a6 = Fn2487(m, b+144)
	a = m.M
	if a6 == 0 {
		goto a
	}
	goto l
b:
	return
r:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(s+ba)))
	if d == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Z = b + 272
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
t:
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(s+be)))
	if e == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		aa = b + 272
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto L
	}
	ac = 2147483647
M:
	if base.F64_ne(c, c) != 0 {
		goto N
	}
	ad = ac
O:
	v = ad
	goto v
L:
	ac = -2147483648
	goto M
N:
	ad = 0
	goto O
w:
	l = v
	goto x
y:
	n = l
	goto z
A:
	Fn2571(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[66]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[5]))))
	x = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if !(uint32(bg) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = p + ah
		bh = *(*int32)(unsafe.Add(a, _consts[8]))
		bi = 72
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(p)>>4)))) = uint8(bi)
		f = p
		goto h
	}
	bj = Fn2503(m, ah, 72)
	a = m.M
	f = bj
	goto h
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto P
	}
	al = 0
Q:
	h = al
	goto D
P:
	al = -1
	goto Q
E:
	am = z
	goto F
k:
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bw) == 57552 {
		goto a
	}
	O = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn1139(m, b+272, b+208, b+192, 132808088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if C&-129 == 67 {
		goto a
	}
	if C < 6 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ao = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != ao) == ao {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn1148(m, b+240, b+176, b+160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto a
H:
	if N == 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	bm = Fn2487(m, b+224)
	a = m.M
	if bm == 0 {
		goto a
	}
	goto k
e:
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(by) == 57552 {
		goto a
	}
	R = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn1139(m, b+272, b+48, b+32, 132808088)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if D&-129 == 67 {
		goto a
	}
	if D < 6 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ap = 0
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != ap) == ap {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn1148(m, b+240, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto a
p:
	if Q == 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	bp = Fn2487(m, b+64)
	a = m.M
	if bp == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, e, q, V, W, r, X, s, f, t, n, Y, Z, aa, u int64
	var v, w, ab, ac, x, g, y, z, A, B, h, C, D, E, ad, ae int64
	var af, ag, ah, ai, aj, ak, F, i, G, H, I, J, K, al, am, an int64
	var ao int64
	var ap, b, j, L, c, aq, ar, as, N, O, at, o, au, av, aw, P int32
	var ax, ay, k, az, aA, Q, aB, l, aC, aD, R, aE, aF, aG, aH, S int32
	var aI, aJ int32
	var aK, aL, T, U, aM float64
	d = 0
	ap = m.G0
	b = ap - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = base.I32_trunc_sat_f64_u(aK)
	c = j + L
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aq) < 3 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(ar) {
		goto j
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
b:
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	aL = *(*float64)(unsafe.Add(a, uint32(b)+288))
	O = base.I32_trunc_sat_f64_u(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(O)
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn1088(m, b+272, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = j + O
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(au) < 3 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 2 < uint32(av) {
		goto l
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
c:
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	if 1 < uint64(n+-1) {
		goto m
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+288))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto g
	}
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(k) < 4 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(az) {
		goto o
	}
n:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	l = k
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	if uint32(l) < 5 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(aC) {
		goto q
	}
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn1468(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aF) < 5 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(aG) {
		goto s
	}
r:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn2604(m, b+224, b+32, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	aM = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Fn2578(m, base.I32_trunc_sat_f64_u(aM), 4, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
t:
	m.G0 = b + 320
	return
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+as)+16))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		N = b + 192
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
a:
	return
l:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aw)+16))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		P = b + 192
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
g:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn2578(m, L, 0, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto t
m:
	if n == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ax = Fn2487(m, b+128)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
o:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aA)+24))
	if g == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
		l = k
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
		l = k
		goto d
	}
	if g&4398046511104 != 0 {
		Q = b + 192
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		aB = *(*int32)(unsafe.Add(a, uint32(c)))
		l = aB
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	l = k
	goto d
q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aD)+32))
	if h == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		R = b + 192
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
s:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+aH)+32))
	if i == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
		goto f
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
		goto f
	}
	if i&4398046511104 != 0 {
		S = b + 192
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
}
func Fn2596(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, eE, b, o, az, bs, f, bt, bu, bv, bw, c, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, u, aA, aB, bN int32
	var bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, p, q, r, S int32
	var P, aC, bZ, b0, aD, b1, aE, b2, aF, b3, aG, T, aH, aI, aJ, v int32
	var aK, aL, aM, b4, b5, b6, aN, b7, b8, b9, w, U, V, W, ca, cb int32
	var cc, cd, aO, ce, cf, cg, ch, ci, cj, ck, X int32
	var aP, cl, Y, Q, e, h, cm, x, cn, co, Z, cp, cq, cr, cs, ct int64
	var i, cu, y, cv, cw, aa, cx, cy, cz, cA, cB, cC, eF, aQ, eG, ab int64
	var cD, aR, aS, cE, s, z, cF, cG, ac, cH, cI, cJ, cK, cL, cM, A int64
	var cN, cO, ad, cP, cQ, cR, cS, cT, cU, eH, aT, eI, ae, cV, aU, aV int64
	var cW, t, B, cX, cY, af, cZ, c0, c1, c2, c3, c4, C, c5, c6, ag int64
	var c7, c8, c9, da, db, dc, eJ, aW, eK, ah, dd, aX, aY, ai, aj, ak int64
	var eL, de, df, dg, eM, eN, dh, di, dj, eO, eP, dk, dl, dm, eQ, j int64
	var dn, D, do, dp, al, dq, dr, ds, dt, du, k, dv, E, dw, dx, am int64
	var dy, dz, dA, dB, dC, dD, eR, aZ, eS, an, dE, a0, a1, dF, F, G int64
	var dG, dH, ao, dI, dJ, dK, dL, dM, dN, H, dO, dP, ap, dQ, dR, dS int64
	var dT, dU, dV, eT, a2, eU, aq, dW, a3, a4, dX, I, J, dY, dZ, ar int64
	var d0, d1, d2, d3, d4, d5, K, d6, d7, as, d8, d9, ea, eb, ec, ed int64
	var eV, a5, eW, at, ee, a6, a7, a8, a9, ba, ef, l, g, n, L, R int64
	var bb, eg, eh, ei, ej, bc, bd, be, ek, bf, N, bg, bh, au, el, em int64
	var av, bi, en, bj, aw, eo, bk, ep, eq, ax, O, er, es, et, eu, bl int64
	var ev, bm, ew, ex, ey, bn, ez, bo, bp, bq, eA, eB, br, eC, eD int64
	ay = 0
	eE = m.G0
	b = eE - 288
	m.G0 = b
	aP = base.I64_reinterpret_f64(l0)
	o = base.I32_wrap_i64(int64(uint64(aP)>>52)) & 2047
	if 2045 < uint32(o+-1) {
		X = ay
		goto b
	}
	cl = aP & 4503599627370495
	az = base.B2i32(cl != 0) | base.B2i32(uint32(o) < 2)
	Y = aP & 1
	bs = o + -1077
	Q = cl << 2
	e = Q | 18014398509481984
	if uint32(o) < 1077 {
		goto k
	}
	f = int32(uint32(bs*78913)>>18) - base.B2i32(1080 < uint32(o))
	if 31 < uint32(f) {
		X = ay
		goto b
	}
	bt = b + 128
	bu = f << 4
	h = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[69])))
	cm = 0
	x = 32
	cn = int64(uint64(e) >> (uint(x) % 64))
	co = int64(uint64(h) >> (uint(x) % 64))
	Z = 4294967295
	cp = e & Z
	cq = h & Z
	cr = cp * cq
	cs = int64(uint64(cr)>>(uint(x)%64)) + cp*co
	ct = cs&Z + cn*cq
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = cm*h + cm*e + cn*co + int64(uint64(cs)>>(uint(x)%64)) + int64(uint64(ct)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(bt))) = ct<<(uint(x)%64) | cr&Z
	bv = b + 112
	i = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[70])))
	cu = 0
	y = 32
	cv = int64(uint64(e) >> (uint(y) % 64))
	cw = int64(uint64(i) >> (uint(y) % 64))
	aa = 4294967295
	cx = e & aa
	cy = i & aa
	cz = cx * cy
	cA = int64(uint64(cz)>>(uint(y)%64)) + cx*cw
	cB = cA&aa + cv*cy
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = cu*i + cu*e + cv*cw + int64(uint64(cA)>>(uint(y)%64)) + int64(uint64(cB)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(bv))) = cB<<(uint(y)%64) | cz&aa
	bw = b + 96
	cC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	aQ = cC + eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ab = eG + base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(cC)))
	c = f - o + int32(uint32(f*1217359)>>19) + 1138
	if c <= 63 {
		goto l
	}
	aR = int64(uint64(ab) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aS = 0
d:
	*(*int64)(unsafe.Add(a, uint32(bw))) = aR
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aS
	bx = b + 80
	cE = 0
	s = Q | 18014398509481986
	z = 32
	cF = int64(uint64(s) >> (uint(z) % 64))
	cG = int64(uint64(h) >> (uint(z) % 64))
	ac = 4294967295
	cH = s & ac
	cI = h & ac
	cJ = cH * cI
	cK = int64(uint64(cJ)>>(uint(z)%64)) + cH*cG
	cL = cK&ac + cF*cI
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = cE*h + cE*s + cF*cG + int64(uint64(cK)>>(uint(z)%64)) + int64(uint64(cL)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = cL<<(uint(z)%64) | cJ&ac
	by = b + 64
	cM = 0
	A = 32
	cN = int64(uint64(s) >> (uint(A) % 64))
	cO = int64(uint64(i) >> (uint(A) % 64))
	ad = 4294967295
	cP = s & ad
	cQ = i & ad
	cR = cP * cQ
	cS = int64(uint64(cR)>>(uint(A)%64)) + cP*cO
	cT = cS&ad + cN*cQ
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = cM*i + cM*s + cN*cO + int64(uint64(cS)>>(uint(A)%64)) + int64(uint64(cT)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cT<<(uint(A)%64) | cR&ad
	bz = b + 48
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aT = cU + eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ae = eI + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(cU)))
	if c <= 63 {
		goto m
	}
	aU = int64(uint64(ae) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aV = 0
e:
	*(*int64)(unsafe.Add(a, uint32(bz))) = aU
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = aV
	bA = b + 32
	cW = 0
	t = Q - base.I64_extend_i32_u(az) + 18014398509481983
	B = 32
	cX = int64(uint64(t) >> (uint(B) % 64))
	cY = int64(uint64(h) >> (uint(B) % 64))
	af = 4294967295
	cZ = t & af
	c0 = h & af
	c1 = cZ * c0
	c2 = int64(uint64(c1)>>(uint(B)%64)) + cZ*cY
	c3 = c2&af + cX*c0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = cW*h + cW*t + cX*cY + int64(uint64(c2)>>(uint(B)%64)) + int64(uint64(c3)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = c3<<(uint(B)%64) | c1&af
	bB = b + 16
	c4 = 0
	C = 32
	c5 = int64(uint64(t) >> (uint(C) % 64))
	c6 = int64(uint64(i) >> (uint(C) % 64))
	ag = 4294967295
	c7 = t & ag
	c8 = i & ag
	c9 = c7 * c8
	da = int64(uint64(c9)>>(uint(C)%64)) + c7*c6
	db = da&ag + c5*c8
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = c4*i + c4*t + c5*c6 + int64(uint64(da)>>(uint(C)%64)) + int64(uint64(db)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = db<<(uint(C)%64) | c9&ag
	dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aW = dc + eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = eK + base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dc)))
	if c <= 63 {
		goto n
	}
	aX = int64(uint64(ah) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aY = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= 21 {
		goto o
	}
	l = ak
	g = aj
	p = 0
	q = 0
	r = f
	n = ai
a:
	if p != 0 {
		L = l
		R = g
		S = p
		P = q
		aC = r
		bb = n
		goto g
	}
	if q == 0 {
		goto p
	}
	L = l
	R = g
	S = p
	P = q
	aC = r
	bb = n
g:
	eg = 10
	eh = base.I64_div_u_s(bb, eg)
	ei = base.I64_div_u_s(L, eg)
	if uint64(eh) <= uint64(ei) {
		goto q
	}
	bZ = 0
	aD = bZ
	bc = L
	aE = bZ
	be = R
	aF = S
	aG = P
	bf = eh
	bg = ei
	b0 = aD
	ej = bc
	b1 = aE
	bd = be
	b2 = aF
	b3 = aG
	ek = bf
	N = bg
r:
	if b0 != 0 {
		goto s
	}
	T = b3
t:
	if base.I32_wrap_i64(ej+N*4294967286) != 0 {
		goto u
	}
	aH = b2
v:
	aI = b1 + 1
	bh = 10
	au = base.I64_div_u_s(bd, bh)
	aJ = base.I32_wrap_i64(bd + au*4294967286)
	el = base.I64_div_u_s(ek, bh)
	em = base.I64_div_u_s(N, bh)
	if uint64(em) < uint64(el) {
		aD = aJ
		bc = N
		aE = aI
		be = au
		aF = aH
		aG = T
		bf = el
		bg = em
		b0 = aD
		ej = bc
		b1 = aE
		bd = be
		b2 = aF
		b3 = aG
		ek = bf
		N = bg
		goto r
	}
	if aH == 0 {
		goto w
	}
	av = N
	aK = aI
	bi = au
	aL = T
	aM = aJ
x:
	en = base.I64_div_u_s(av, int64(10))
	if base.I32_wrap_i64(en*4294967286+av) == 0 {
		goto y
	}
	w = aM
	ax = av
	U = aK
	O = bi
	V = aL
	W = 1
c:
	if O&1 == 0 {
		goto z
	}
	ca = 5
A:
	if w == 5 {
		goto B
	}
	cb = w
C:
	if V != 0 {
		goto D
	}
	cc = w
E:
	ci = (base.I32_wrap_i64(Y)|(W^-1))&base.B2i32(O == ax) | base.B2i32(4 < uint32(cc))
	cj = U
	eD = O
	ck = aC
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + ck
	*(*int64)(unsafe.Add(a, uint32(l1))) = eD + base.I64_extend_i32_u(ci)&1
	X = 1
b:
	m.G0 = b + 288
	return X
p:
	er = 100
	es = base.I64_div_u_s(n, er)
	et = base.I64_div_u_s(l, er)
	if uint64(et) < uint64(es) {
		goto G
	}
	cd = 0
	bl = g
	aO = 0
	ev = n
	bm = l
H:
	ew = 10
	ex = base.I64_div_u_s(ev, ew)
	ey = base.I64_div_u_s(bm, ew)
	if uint64(ex) <= uint64(ey) {
		cg = cd
		br = bl
		ch = aO
		eC = bm
		goto I
	}
	bn = bl
	ce = aO
	ez = ex
	bo = ey
J:
	cf = ce + 1
	bp = 10
	bq = base.I64_div_u_s(bn, bp)
	eA = base.I64_div_u_s(ez, bp)
	eB = base.I64_div_u_s(bo, bp)
	if uint64(eB) < uint64(eA) {
		bn = bq
		ce = cf
		ez = eA
		bo = eB
		goto J
	}
	cg = base.B2i32(4 < uint64(bq*-10+bn))
	br = bq
	ch = cf
	eC = bo
I:
	ci = base.B2i32(br == eC) | cg
	cj = ch
	eD = br
	ck = r
	goto F
k:
	bM = 1077 - o
	u = int32(uint32(bM*732923)>>20) - base.B2i32(o != 1076)
	aA = bM - u
	if 63 < aA {
		X = ay
		goto b
	}
	aB = u + bs
	bN = b + 272
	bO = aA << 4
	j = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[67])))
	dn = 0
	D = 32
	do = int64(uint64(e) >> (uint(D) % 64))
	dp = int64(uint64(j) >> (uint(D) % 64))
	al = 4294967295
	dq = e & al
	dr = j & al
	ds = dq * dr
	dt = int64(uint64(ds)>>(uint(D)%64)) + dq*dp
	du = dt&al + do*dr
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = dn*j + dn*e + do*dp + int64(uint64(dt)>>(uint(D)%64)) + int64(uint64(du)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(bN))) = du<<(uint(D)%64) | ds&al
	bP = b + 256
	k = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[68])))
	dv = 0
	E = 32
	dw = int64(uint64(e) >> (uint(E) % 64))
	dx = int64(uint64(k) >> (uint(E) % 64))
	am = 4294967295
	dy = e & am
	dz = k & am
	dA = dy * dz
	dB = int64(uint64(dA)>>(uint(E)%64)) + dy*dx
	dC = dB&am + dw*dz
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = dv*k + dv*e + dw*dx + int64(uint64(dB)>>(uint(E)%64)) + int64(uint64(dC)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bP))) = dC<<(uint(E)%64) | dA&am
	bQ = b + 240
	dD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	aZ = dD + eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	an = eS + base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dD)))
	d = u - aA*1217359>>19 + 60
	if d <= 63 {
		goto K
	}
	a0 = int64(uint64(an) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a1 = 0
h:
	*(*int64)(unsafe.Add(a, uint32(bQ))) = a0
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = a1
	bR = b + 224
	dF = 0
	F = Q | 18014398509481986
	G = 32
	dG = int64(uint64(F) >> (uint(G) % 64))
	dH = int64(uint64(j) >> (uint(G) % 64))
	ao = 4294967295
	dI = F & ao
	dJ = j & ao
	dK = dI * dJ
	dL = int64(uint64(dK)>>(uint(G)%64)) + dI*dH
	dM = dL&ao + dG*dJ
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = dF*j + dF*F + dG*dH + int64(uint64(dL)>>(uint(G)%64)) + int64(uint64(dM)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(bR))) = dM<<(uint(G)%64) | dK&ao
	bS = b + 208
	dN = 0
	H = 32
	dO = int64(uint64(F) >> (uint(H) % 64))
	dP = int64(uint64(k) >> (uint(H) % 64))
	ap = 4294967295
	dQ = F & ap
	dR = k & ap
	dS = dQ * dR
	dT = int64(uint64(dS)>>(uint(H)%64)) + dQ*dP
	dU = dT&ap + dO*dR
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = dN*k + dN*F + dO*dP + int64(uint64(dT)>>(uint(H)%64)) + int64(uint64(dU)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bS))) = dU<<(uint(H)%64) | dS&ap
	bT = b + 192
	dV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	a2 = dV + eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aq = eU + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(dV)))
	if d <= 63 {
		goto L
	}
	a3 = int64(uint64(aq) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a4 = 0
i:
	*(*int64)(unsafe.Add(a, uint32(bT))) = a3
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = a4
	bU = b + 176
	dX = 0
	I = Q - base.I64_extend_i32_u(az) + 18014398509481983
	J = 32
	dY = int64(uint64(I) >> (uint(J) % 64))
	dZ = int64(uint64(j) >> (uint(J) % 64))
	ar = 4294967295
	d0 = I & ar
	d1 = j & ar
	d2 = d0 * d1
	d3 = int64(uint64(d2)>>(uint(J)%64)) + d0*dZ
	d4 = d3&ar + dY*d1
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = dX*j + dX*I + dY*dZ + int64(uint64(d3)>>(uint(J)%64)) + int64(uint64(d4)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(bU))) = d4<<(uint(J)%64) | d2&ar
	bV = b + 160
	d5 = 0
	K = 32
	d6 = int64(uint64(I) >> (uint(K) % 64))
	d7 = int64(uint64(k) >> (uint(K) % 64))
	as = 4294967295
	d8 = I & as
	d9 = k & as
	ea = d8 * d9
	eb = int64(uint64(ea)>>(uint(K)%64)) + d8*d7
	ec = eb&as + d6*d9
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = d5*k + d5*I + d6*d7 + int64(uint64(eb)>>(uint(K)%64)) + int64(uint64(ec)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bV))) = ec<<(uint(K)%64) | ea&as
	bW = b + 144
	ed = *(*int64)(unsafe.Add(a, uint32(b)+184))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	a5 = ed + eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	at = eW + base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(ed)))
	if d <= 63 {
		goto M
	}
	a6 = int64(uint64(at) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a7 = 0
j:
	*(*int64)(unsafe.Add(a, uint32(bW))) = a6
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = a7
	bX = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if uint32(bX) < uint32(u) {
		goto N
	}
	L = a8
	R = ba
	S = base.B2i32(Y == 0) & az
	P = bX
	aC = aB
	bb = a9 - Y
	goto g
l:
	if c == 0 {
		aR = aQ
		aS = ab
		goto d
	}
	cD = base.I64_extend_i32_u(c)
	aR = ab<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aQ)>>(uint(cD)%64))
	aS = int64(uint64(ab) >> (uint(cD) % 64))
	goto d
m:
	if c == 0 {
		aU = aT
		aV = ae
		goto e
	}
	cV = base.I64_extend_i32_u(c)
	aU = ae<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aT)>>(uint(cV)%64))
	aV = int64(uint64(ae) >> (uint(cV) % 64))
	goto e
n:
	if c == 0 {
		aX = aW
		aY = ah
		goto f
	}
	dd = base.I64_extend_i32_u(c)
	aX = ah<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aW)>>(uint(dd)%64))
	aY = int64(uint64(ah) >> (uint(dd) % 64))
	goto f
o:
	eL = base.I64_rem_u_s(e, int64(5))
	if eL != 0 {
		goto O
	}
	bC = 0
	de = e
P:
	bD = bC + 1
	df = 5
	dg = base.I64_div_u_s(de, df)
	eM = base.I64_rem_u_s(dg, df)
	if eM == 0 {
		bC = bD
		de = dg
		goto P
	}
	l = ak
	g = aj
	p = 0
	q = base.B2i32(uint32(f) <= uint32(bD))
	r = f
	n = ai
	goto a
O:
	if base.I32_wrap_i64(Y) != 0 {
		goto Q
	}
	bE = 0
	eN = base.I64_rem_u_s(t, int64(5))
	if eN != 0 {
		bH = bE
		goto R
	}
	bF = 0
	dh = t
S:
	bG = bF + 1
	di = 5
	dj = base.I64_div_u_s(dh, di)
	eO = base.I64_rem_u_s(dj, di)
	if eO == 0 {
		bF = bG
		dh = dj
		goto S
	}
	bH = bG
R:
	l = ak
	g = aj
	p = base.B2i32(uint32(f) <= uint32(bH))
	q = bE
	r = f
	n = ai
	goto a
Q:
	bI = 0
	eP = base.I64_rem_u_s(s, int64(5))
	if eP != 0 {
		bL = bI
		goto T
	}
	bJ = 0
	dk = s
U:
	bK = bJ + 1
	dl = 5
	dm = base.I64_div_u_s(dk, dl)
	eQ = base.I64_rem_u_s(dm, dl)
	if eQ == 0 {
		bJ = bK
		dk = dm
		goto U
	}
	bL = bK
T:
	l = ak
	g = aj
	p = 0
	q = bI
	r = f
	n = ai - base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(bL)))
	goto a
K:
	if d == 0 {
		a0 = aZ
		a1 = an
		goto h
	}
	dE = base.I64_extend_i32_u(d)
	a0 = an<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(aZ)>>(uint(dE)%64))
	a1 = int64(uint64(an) >> (uint(dE) % 64))
	goto h
L:
	if d == 0 {
		a3 = a2
		a4 = aq
		goto i
	}
	dW = base.I64_extend_i32_u(d)
	a3 = aq<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a2)>>(uint(dW)%64))
	a4 = int64(uint64(aq) >> (uint(dW) % 64))
	goto i
M:
	if d == 0 {
		a6 = a5
		a7 = at
		goto j
	}
	ee = base.I64_extend_i32_u(d)
	a6 = at<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a5)>>(uint(ee)%64))
	a7 = int64(uint64(at) >> (uint(ee) % 64))
	goto j
N:
	bY = 0
	if !(uint32(u) <= 62) {
		l = a8
		g = ba
		p = bY
		q = 0
		r = aB
		n = a9
		goto a
	}
	ef = -1
	l = a8
	g = ba
	p = bY
	q = base.B2i32(e&(ef<<(uint(base.I64_extend_i32_u(u))%64)^ef) == 0)
	r = aB
	n = a9
	goto a
q:
	v = 0
	if S == v {
		w = v
		ax = L
		U = v
		O = R
		V = P
		W = v
		goto c
	}
	av = L
	aK = v
	bi = R
	aL = P
	aM = v
	goto x
s:
	T = 0
	goto t
u:
	aH = 0
	goto v
w:
	w = aJ
	ax = N
	U = aI
	O = au
	V = T
	W = 0
	goto c
y:
	b4 = aM
	b5 = aK
	bj = bi
	b6 = aL
	aw = en
V:
	if b4 != 0 {
		goto W
	}
	aN = b6
X:
	b7 = 1
	b8 = b5 + b7
	eo = 10
	bk = base.I64_div_u_s(bj, eo)
	ep = 4294967286
	b9 = base.I32_wrap_i64(bj + bk*ep)
	eq = base.I64_div_u_s(aw, eo)
	if base.I32_wrap_i64(aw+eq*ep) == 0 {
		b4 = b9
		b5 = b8
		bj = bk
		b6 = aN
		aw = eq
		goto V
	}
	w = b9
	ax = aw
	U = b8
	O = bk
	V = aN
	W = b7
	goto c
W:
	aN = 0
	goto X
z:
	ca = 4
	goto A
B:
	cb = ca
	goto C
D:
	cc = cb
	goto E
G:
	eu = base.I64_div_u_s(g, int64(100))
	cd = base.B2i32(49 < uint64(eu*-100+g))
	bl = eu
	aO = 2
	ev = es
	bm = et
	goto H
}
