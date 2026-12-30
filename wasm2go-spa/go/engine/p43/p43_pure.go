package p43

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p42"
	"math"
	"unsafe"
)

func Fn77(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, n, o, ar, as int64
	var at, au, av, p, aw, ax, ay, q, r, az, aA, aB, aC, aD, s, aE int64
	var aF, aG, aH, aI, aJ, aK, t, aL, aM, u, aN, aO, v, w, aP, aQ int64
	var x, aR, aS, aT, y, aU, aV, aW, z, A, aX, aY, B, aZ int64
	var a0, b, a1, a2, a3, a4, a5, C, D, E, a6, a7, a8, F, G, H int32
	var a9, ba, bb, bc, I, J, K, bd, be, bf, bg, bh, bi, bj, L, N int32
	var O, bk, bl, bm, bn, d, P, bo, Q, bp, R, S, bq, br, bs int32
	var e, T, i, U, f, V, j, W, g, X, k, Y, Z, aa, ab, ac float64
	var h, ad, l, ae, af, bt, bu float64
	c = 0
	a0 = m.G0
	b = a0 - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	Fn2612(m, b+560, b+368, 68448, 1376504)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	a2 = Fn2593(m, b+352, 88200, 10)
	a = m.M
	if a2 == 0 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn2612(m, b+544, b+336, 97256, 1376576)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Fn2612(m, b+528, b+320, 98264, 1376648)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ao == 1 {
		C = b + 528
		goto h
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	Fn1001(m, b+576, b+304)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	C = b + 576
h:
	e = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
j:
	if E&4 == 0 {
		goto k
	}
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto l
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	o = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn1139(m, b+512, b+64, b+48, -1554927784)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if at == 1 {
		F = b + 512
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn1001(m, b+464, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	F = b + 464
m:
	f = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(H & -16777217)
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1531(m, b+576, b+16, 32800, b, 1376720, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 592
	return
a:
	return
c:
	A = 37
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	af = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = af
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	d = bn + l1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3376)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2432)) = uint8(P)
	bt = *(*float64)(unsafe.Add(a, uint32(d)+3368))
	*(*float64)(unsafe.Add(a, uint32(d)+2424)) = bt
	if uint32(P) < 3 {
		goto d
	}
	bo = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == bo {
		goto d
	}
	if uint32(l1) < uint32(Q) {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	R = int32(uint32(l1) >> 5)
	S = bp + R&134217472 + R&224
	aX = *(*int64)(unsafe.Add(a, uint32(S)))
	aY = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if aX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aY^-1) == 0 {
		goto d
	}
p:
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(l1)>>9)))) = uint8(br)
d:
	bu = *(*float64)(unsafe.Add(a, uint32(d)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bu
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn2499(m, b+80)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 67560)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ba == 0 {
		goto q
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	r = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	Fn1139(m, b+512, b+288, b+272, -1554927784)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aB == 1 {
		I = b + 512
		goto r
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn1001(m, b+464, b+256)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	I = b + 464
r:
	g = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
t:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(K | 16777216)
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1531(m, b+576, b+240, 32800, b+224, 1376792, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	Fn78(m, b+576, b+208)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(t+-1) {
		goto u
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto e
	}
	goto b
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		D = 0
		goto v
	}
	T = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), T)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto w
	}
	U = i
x:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
v:
	E = D
	goto j
w:
	U = base.F64_add(i, T)
	goto x
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		G = 0
		goto y
	}
	V = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), V)), f)
	if base.F64_lt(j, float64(0)) != 0 {
		goto z
	}
	W = j
A:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
y:
	H = G
	goto o
z:
	W = base.F64_add(j, V)
	goto A
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		J = 0
		goto B
	}
	X = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), X)), g)
	if base.F64_lt(k, float64(0)) != 0 {
		goto C
	}
	Y = k
D:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
B:
	K = J
	goto t
C:
	Y = base.F64_add(k, X)
	goto D
e:
	Fn76(m, b+576, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(u+-1) {
		goto E
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto f
	}
	goto c
u:
	if t == 0 {
		goto e
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	bf = Fn2487(m, b+192)
	a = m.M
	if bf != 0 {
		goto b
	}
	goto e
f:
	v = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn1139(m, b+576, b+160, b+144, -1554927784)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	if x == 1 {
		L = b + 512
		goto F
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	Fn1001(m, b+464, b+128)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = b + 464
F:
	h = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
H:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(O | 8192)
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn1531(m, b+576, b+112, 32800, b+96, 1377152, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
E:
	if u == 0 {
		goto c
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	bh = Fn2487(m, b+176)
	a = m.M
	if bh == 0 {
		goto c
	}
	goto f
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		N = 0
		goto I
	}
	ad = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ad)), h)
	if base.F64_lt(l, float64(0)) != 0 {
		goto J
	}
	ae = l
K:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
I:
	O = N
	goto H
J:
	ae = base.F64_add(l, ad)
	goto K
}
func Fn97(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, F, G, H, l, I, J, K, n, o, p, L, N, O, q int64
	var P, Q, r, R, S, T, U, s, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, f, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, t, ax, u, ay, az, aA, v int64
	var aB, b, aC, c, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, g, h, w, x, i, y, z, A, d, a2, B, C, D float64
	var E, e, a3, a4 float64
	j = 0
	aB = m.G0
	b = aB - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aC + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	Fn96(m, b+432, l1, b+400, b+384)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	I = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	Fn96(m, b+432, l1, b+368, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	Fn96(m, b+432, l1, b+336, b+320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	Fn2612(m, b+432, b+304, 72672, 1405448)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+432))
	q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if q == 1 {
		goto k
	}
	if base.I32_wrap_i64(q) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(g)&-3 == 9 {
		goto d
	}
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	Fn2612(m, b+464, b+288, 109768, 1405664)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn2612(m, b+432, b+272, 97824, 1405736)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l3))) = a2
	if 1 < uint64(f+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto g
	}
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	aV = Fn2593(m, b+160, 97384, 3)
	a = m.M
	if aV != 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	aW = Fn2593(m, b+144, 109520, 4)
	a = m.M
	if aW == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4611686018427387904
c:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn95(m, b+432, l1, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn96(m, b+432, l1, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 480
		return
	}
a:
	return
d:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn2612(m, b+464, b+128, 97168, 1405520)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(r+-1) {
		goto o
	}
	h = float64(0)
	w = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_gt(w, h)|base.F64_lt(w, h) == 1 {
		goto i
	}
	d = h
b:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	goto c
k:
	if base.F64_eq(g, float64(9)) != 0 {
		goto d
	}
	if base.F64_ne(g, float64(11)) != 0 {
		goto f
	}
	goto d
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn2612(m, b+448, b+96, 97824, 1405592)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(s+-1) {
		goto p
	}
	i = float64(0)
	y = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(y, i)|base.F64_lt(y, i) == 1 {
		goto j
	}
	d = i
	goto b
o:
	x = float64(0)
	if r == 0 {
		d = x
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	aI = Fn2487(m, b+112)
	a = m.M
	if aI == 0 {
		d = x
		goto b
	}
	goto i
j:
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	aL = Fn2593(m, b+64, 97840, 26)
	a = m.M
	if aL != 0 {
		d = float64(1)
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	aM = Fn2593(m, b+48, 109480, 34)
	a = m.M
	if aM != 0 {
		goto q
	}
	A = float64(0)
r:
	d = A
	goto b
p:
	z = float64(0)
	if s == 0 {
		d = z
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	aK = Fn2487(m, b+80)
	a = m.M
	if aK == 0 {
		d = z
		goto b
	}
	goto j
q:
	A = float64(2)
	goto r
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	aQ = Fn2593(m, b+240, 97840, 26)
	a = m.M
	if aQ != 0 {
		goto s
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	aR = Fn2593(m, b+208, 109480, 34)
	a = m.M
	if aR == 0 {
		goto t
	}
	e = float64(2)
e:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	goto c
l:
	if f == 0 {
		goto h
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aP = Fn2487(m, b+256)
	a = m.M
	if aP == 0 {
		goto h
	}
	goto g
s:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	aU = Fn2593(m, b+224, 109784, 13)
	a = m.M
	if aU != 0 {
		goto u
	}
	E = float64(1)
v:
	e = E
	goto e
t:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	aS = Fn2593(m, b+192, 97384, 3)
	a = m.M
	if aS != 0 {
		e = float64(1)
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	aT = Fn2593(m, b+176, 109520, 4)
	a = m.M
	if aT != 0 {
		goto w
	}
	D = float64(0)
x:
	e = D
	goto e
w:
	D = float64(2)
	goto x
u:
	E = float64(0)
	goto v
m:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	goto c
}
func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, h, D, E, i, f, j, F, G, H, I, k, J, K, L, N int64
	var O, P, Q, l, n, R, S, T, U, V, W, X, o, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, p, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, b, aQ, aR, d, aS, aT, aU, aV, q, r, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, s, t, u, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, v, w, bf, x, y, z, A, e, B, g, C float64
	c = 0
	aP = m.G0
	b = aP - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if h != 7 {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto b
	}
g:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn2612(m, b+592, b+448, 87976, 1441808)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bd
	i = *(*int64)(unsafe.Add(a, uint32(b)+600))
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aR + l1
	be = *(*float64)(unsafe.Add(a, uint32(d)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = be
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	G = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	Fn1689(m, b+480, b+432, b+416, b+400, b+384)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(k+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto c
	}
b:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn766(m, l0, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	m.G0 = b + 608
	return
a:
	return
c:
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	Fn2612(m, b+592, b+352, 68440, 1441880)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	bf = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bf
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	Fn2612(m, b+528, b+336, 68440, 1441952)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+544))
	l = *(*int64)(unsafe.Add(a, uint32(b)+536))
	y = *(*float64)(unsafe.Add(a, uint32(b)+528))
	n = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if n != 1 {
		goto j
	}
	if l != 1 {
		goto b
	}
	if base.F64_ne(x, y) != 0 {
		goto b
	}
d:
	aX = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2928)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(d)+2920)) = 0
	V = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l5))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	if base.I32_wrap_i64(o) == 0 {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn1531(m, b+592, b+288, 87904, b+272, 1442024, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	Fn123(m, b+592, l1, b+256, b+240)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(p+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+592))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	Fn2612(m, b+496, b+160, 88040, 1442168)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if a7 == 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn1531(m, b+592, b+144, 88040, b+128, 1442240, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn124(m, l0, l1, b+112, b+96, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto i
h:
	if k == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	aT = Fn2487(m, b+368)
	a = m.M
	if aT == 0 {
		goto b
	}
	goto c
j:
	q = base.I32_wrap_i64(l)
	r = base.I32_wrap_i64(n)
	if r&-129 != 67 {
		goto n
	}
	if q&-129 == 67 {
		goto o
	}
n:
	if r != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto d
o:
	R = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	aW = Fn2594(m, b+320, b+304)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto d
k:
	Fn2501(m, 42, 67560)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h != 9 {
		goto p
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn1099(m, b+512, b+192)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
q:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if ao == 1 {
		s = b + 512
		goto r
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn1001(m, b+592, b+176)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = b + 592
r:
	e = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
t:
	if u&131072 == 0 {
		goto b
	}
	a4 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2928)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(d)+2920)) = 4607182418800017408
	goto b
l:
	if p == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	a0 = Fn2487(m, b+224)
	a = m.M
	if a0 == 0 {
		goto f
	}
	goto e
p:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	Fn2612(m, b+512, b+208, 32800, 1442096)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto q
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		t = 0
		goto u
	}
	B = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), B)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto v
	}
	C = g
w:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
u:
	u = t
	goto t
v:
	C = base.F64_add(g, B)
	goto w
m:
	Fn2501(m, 42, 67560)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, v, ag, q, w, ah, ai, h, x, aj, ak, y, al, am, an, ao int64
	var z, ap, aq, ar, as, at, A, au, av, aw, ax, ay, az, aA, B, C int64
	var D, aB, aC, E, F, aD, aE, r, aF, aG, aH, aI, aJ, aK, aL, G int64
	var H, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, b, g, c, aX, aY, I, aZ, J, a0, K, L, s, i, a1, a2 int32
	var a3, a4, j, a5, a6, k, N, O, P, e, a7, Q, a8, a9, ba, R int32
	var S, bb, T, U, t, l, bc, bd, be, bf, n, bg, bh, o, V, W int32
	var X, f, bi, Y, bj, bk, bl, bm, bn, Z, bo, bp, bq, br, bs, aa int32
	var bt, bu, bv, bw, bx int32
	var by, u, bz, bA, p, bB, bC, bD, bE, ab, bF, bG, ac, ad, bH, bI float64
	var ae, af float64
	d = 0
	aW = m.G0
	b = aW - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	by = *(*float64)(unsafe.Add(a, uint32(c)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = by
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	Fn2612(m, b+528, b+352, 69792, 1409984)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+528))
	q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+536)))
	if q != 7 {
		h = q
		p = u
		goto b
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		h = q
		p = u
		goto b
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	bz = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	Fn2612(m, b+512, b+336, 99416, 1410056)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+520)))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	h = ai
	p = bA
b:
	I = 7
	if base.I32_wrap_i64(h) != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		R = I
		ab = float64(0)
		goto d
	}
c:
	bB = *(*float64)(unsafe.Add(a, uint32(c)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bB
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	Fn2612(m, b+448, b+320, 69528, 1422944)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	J = b + 432
	a0 = 2
	K = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[5]))))
	s = K * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(a1) <= uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = i + L
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = 7
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(i)>>4)))) = uint8(a3)
	j = i
f:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(j)
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = a6 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(a0)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	N = j + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto g
	}
	P = O
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	bD = *(*float64)(unsafe.Add(a, uint32(b)+432))
	e = g + base.I32_trunc_sat_f64_u(bD)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bC
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a7)
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if Q != 0 {
		goto i
	}
	a8 = Fn2581(m, 110560)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(a8)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	Fn1456(m, b+544, b+304, 1072664, b+288)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
j:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	bE = *(*float64)(unsafe.Add(a, uint32(b)+480))
	R = base.I32_wrap_i64(z)
	ab = bE
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	bF = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	S = b + 544
	bb = 2
	T = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	t = T * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(bc) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = l + U
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(l)>>4)))) = uint8(be)
	n = l
l:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(n)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bh + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(bb)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bg)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	V = n + 16
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto m
	}
	X = W
n:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	as = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	bG = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = g + base.I32_trunc_sat_f64_u(bG)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ab
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bF
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bi)
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if Y != 0 {
		goto o
	}
	bj = Fn2581(m, 110592)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(bj)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	Fn1456(m, b+544, b+272, 1072736, b+256)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
p:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if bm == 0 {
		goto q
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	Fn1531(m, b+544, b+240, 87936, b+224, 1423016, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if B == 7 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4607182418800017408
s:
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn104(m, b+544, l1, b+208, b+192)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
t:
	bH = *(*float64)(unsafe.Add(a, uint32(c)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*float64)(unsafe.Add(a, uint32(c)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bI
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Fn96(m, b+512, l1, b+176, b+160)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ae
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	Fn2612(m, b+512, b+144, 69792, 1423232)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn96(m, b+496, l1, b+128, b+112)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	Fn113(m, b+544, l1, b+96)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if B == 7 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4607182418800017408
v:
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn101(m, b+544, l1, b+80, b+64, b+48, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
w:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu == 0 {
		goto x
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn1531(m, b+480, b+16, 88024, b, 1423448, 1)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		m.G0 = b + 560
		return
	}
a:
	return
e:
	a4 = Fn2503(m, L, 7)
	a = m.M
	j = a4
	goto f
g:
	P = N
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Q)
	goto j
k:
	bf = Fn2503(m, U, 7)
	a = m.M
	n = bf
	goto l
m:
	X = V
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Y)
	goto p
x:
	Fn2501(m, 42, 67560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 67560)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	Z = base.I32_trunc_sat_f64_u(ac)
	if Z != 0 {
		goto y
	}
	ad = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ad
	if Z == 0 {
		goto t
	}
	goto s
y:
	ad = float64(1)
	goto z
u:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	aa = base.I32_trunc_sat_f64_u(ac)
	if aa != 0 {
		goto A
	}
	af = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = af
	if aa == 0 {
		goto w
	}
	goto v
A:
	af = float64(1)
	goto B
}
func Fn134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, Y, Z, j, v, k, l, w, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, d, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, x, aK, aL int64
	var aM, aN, aO, y, z, aP, n, aQ, aR, aS, aT, o, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, A, B, a2, a3, a4, a5, C int64
	var a6, b, a7, p, a8, a9, ba, bb, bc, bd, D, be, bf, bg, bh, bi int32
	var bj, E, bk, F, bl, G, H, q, g, bm, bn, bo, bp, h, bq, br int32
	var i, I, J, K, e, bs, bt, L, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC int32
	var N, O, r, s, P, Q, bD, bE, bF, bG, bH, f, bI, bJ, R, S float64
	var bK, bL, T, U, bM, t, V, u, W, X float64
	c = 0
	a6 = m.G0
	b = a6 - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	Fn133(m, b+416, b+320)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	O = float64(0)
	r = O
	k = j
	s = O
	l = j
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(w+-1) {
		goto o
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto d
	}
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
p:
	m.G0 = b + 448
	return
a:
	return
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	Fn2612(m, b+432, b+288, 72672, 1228256)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ae != 1 {
		goto f
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(bD, float64(3)) != 0 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn2612(m, b+384, b+272, 92872, 1228328)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if bb != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	bE = *(*float64)(unsafe.Add(a, uint32(b)+384))
	bc = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(bE))))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(bc)
	D = 1
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if am != 1 {
		goto g
	}
	if D == 0 {
		goto g
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+400))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = 1
	f = base.F64_add(bF, bG)
s:
	if k != 1 {
		goto h
	}
	if v != 1 {
		goto h
	}
	if base.F64_le(r, N) != 0 {
		goto i
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l2))) = f
	T = f
	y = d
	z = d
	U = f
t:
	bM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	t = bM
	n = aP
u:
	if 1 < uint64(n+-1) {
		goto v
	}
	V = float64(0)
	if base.F64_gt(t, V)|base.F64_lt(t, V) == 1 {
		goto j
	}
k:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
w:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn133(m, b+432, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	r = U
	k = z
	s = T
	l = y
	goto n
o:
	if w == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	a8 = Fn2487(m, b+304)
	a = m.M
	if a8 == 0 {
		goto e
	}
	goto d
f:
	T = s
	y = l
	z = k
	U = r
	goto t
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	Fn1690(m, b+368, b+256)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	D = base.B2i32(al == 1)
	goto r
g:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	Fn1501(m, b+432, b+240, b+224)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+432))
	d = ar
	f = bH
	goto s
i:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	if d != 1 {
		goto l
	}
	if v != 1 {
		goto l
	}
	if base.F64_ge(f, N) == 0 {
		goto b
	}
x:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aC == 1 {
		E = l3
		goto y
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn1001(m, b+432, b+144)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	E = b + 432
y:
	bI = *(*float64)(unsafe.Add(a, uint32(E)))
	if l == 1 {
		R = s
		goto z
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	Fn1001(m, b+352, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	R = bJ
z:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	S = base.F64_sub(bI, R)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = S
	F = b + 432
	bl = 2
	G = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[5]))))
	q = G * 12
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(bm) <= uint32(g) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = g + H
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	bo = 7
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(g)>>4)))) = uint8(bo)
	h = g
B:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(h)
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	i = br + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bl)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	I = h + 16
	J = 2147483647
	if uint32(I) < uint32(J) {
		goto C
	}
	K = J
D:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	bK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = p + base.I32_trunc_sat_f64_u(bK)
	bL = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bL
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aJ)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = S
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bt)
	L = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	if L != 0 {
		goto E
	}
	bu = Fn2581(m, 98744)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(bu)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn1456(m, b+432, b+112, 1063304, b+96)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
F:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto p
h:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	bf = Fn2606(m, b+208, b+192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 0 < bf {
		goto b
	}
	goto i
l:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	bh = Fn2606(m, b+176, b+160)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 1 < uint32(bh) {
		goto b
	}
	goto x
A:
	bp = Fn2503(m, H, 7)
	a = m.M
	h = bp
	goto B
C:
	K = I
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(L)
	goto F
j:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	Fn2612(m, b+432, b+64, 97008, 1228400)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+432))
	o = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = u
	if 1 < uint64(o+-1) {
		goto G
	}
	W = float64(0)
	if base.F64_gt(u, W)|base.F64_lt(u, W) == 1 {
		goto c
	}
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	Fn2612(m, b+432, b+16, 91752, 1228544)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	X = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = X
	t = X
	n = A
	goto u
v:
	if n == 0 {
		goto k
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	bx = Fn2487(m, b+80)
	a = m.M
	if bx == 0 {
		goto k
	}
	goto j
c:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn2612(m, b+400, b+32, 97008, 1228472)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	goto w
G:
	if o == 0 {
		goto m
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	bz = Fn2487(m, b+48)
	a = m.M
	if bz == 0 {
		goto m
	}
	goto c
	goto c
}
func Fn158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, G, p, aB, aC, v, aD, aE, H, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, I, J, aP, w, q, K, L, N, aQ, x, O, P, Q int64
	var aR, y, R, S, T, aS, z, U, V, aT, A, W, X, aU, B, aV int64
	var aW, aX, aY, aZ, a0, Y, Z, aa, e, ab, ac, ad, a1, d, a2, a3 int64
	var a4, a5 int64
	var a6, b, C, ae, af, D, r, a7, a8, a9, ba, c, bb, s, ag, ah int32
	var bc, ai, bd, aj, E, be, bf, ak, bg, f, bh, al, bi, am, an, bj int32
	var bk, bl, ao, bm, ap, aq, bn, bo, bp, ar, bq, as, at, br, bs, bt int32
	var bu, bv, bw, au, g, av, bx, by, bz, bA, bB, bC, bD, bE, bF, aw int32
	var ax, ay, F, t, bG, bH, bI, j, u, az, bJ, bK, bL, bM int32
	var h, aA, bN, bO, k, bP, l, n, bQ, i float64
	o = 0
	a6 = m.G0
	b = a6 - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[5]))))
	D = ae * 12
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	if uint32(a7) <= uint32(r) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))) = r + af
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = 37
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(r)>>4)))) = uint8(a9)
	c = r
p:
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bb+c))) = l1
	s = c + 32
	ag = 0
q:
	ah = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bc + s
	*(*uint8)(unsafe.Add(a, uint32(ai+-16))) = uint8(ah)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(ai+-24))) = G
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bd + s
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(aj+-8))) = G
	E = ag + 2
	if 2 != E {
		s = s + 32
		ag = E
		goto q
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bf + c + E<<4
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+16)) = uint8(be)
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bg+c)+4)) = 3
	f = C + c
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = h
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto b
	}
	bh = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if al == bh {
		goto b
	}
	if uint32(c) < uint32(al) {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	am = int32(uint32(c) >> 5)
	an = bi + am&134217472 + am&224
	aB = *(*int64)(unsafe.Add(a, uint32(an)))
	aC = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aC^-1) == 0 {
		goto b
	}
r:
	bj = *(*int32)(unsafe.Add(a, _consts[3]))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(c)>>9)))) = uint8(bk)
b:
	aA = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aA
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto c
	}
	bl = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if ao == bl {
		goto c
	}
	if uint32(c) < uint32(ao) {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = int32(uint32(c) >> 5)
	aq = bm + ap&134217472 + ap&224
	aD = *(*int64)(unsafe.Add(a, uint32(aq)))
	aE = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if aD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aE^-1) == 0 {
		goto c
	}
s:
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(c)>>9)))) = uint8(bo)
c:
	bN = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bN
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto d
	}
	bp = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if ar == bp {
		goto d
	}
	if uint32(c) < uint32(ar) {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	as = int32(uint32(c) >> 5)
	at = bq + as&134217472 + as&224
	aF = *(*int64)(unsafe.Add(a, uint32(at)))
	aG = *(*int64)(unsafe.Add(a, uint32(at)+16))
	if aF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aG^-1) == 0 {
		goto d
	}
t:
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(c)>>9)))) = uint8(bs)
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn2612(m, b+512, b+248, 87784, 1176416)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aJ != 1 {
		goto h
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bO, float64(5)) != 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn159(m, b+512, bu, b+232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	Fn2612(m, b+496, b+216, 88816, 1176776)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(au)
	g = C + au
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3200)))
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bP = *(*float64)(unsafe.Add(a, uint32(g)+3192))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bP
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aO
	l = *(*float64)(unsafe.Add(a, uint32(g)+472))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+480)))
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l3)))
	if v&4294967295 != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto i
	}
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3216)))
	bQ = *(*float64)(unsafe.Add(a, uint32(g)+3208))
	i = bQ
	w = aP
u:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	K = p + -1
	if 3 < uint64(K) {
		goto e
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto v
	}
	L = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(L) {
		goto w
	}
	N = L
x:
	x = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	O = I + -1
	if 3 < uint64(O) {
		goto f
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto y
	}
	P = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(P) {
		goto z
	}
	Q = P
A:
	y = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	R = J + -1
	if 3 < uint64(R) {
		goto g
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto B
	}
	S = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(S) {
		goto C
	}
	T = S
D:
	z = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	switch av + -1 {
	case 0:
		goto E
	default:
	case 3:
		goto F
	}
G:
	A = base.I64_extend_i32_u(av)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
m:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	switch base.I32_wrap_i64(w) + -1 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	}
J:
	B = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
n:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	Fn1718(m, b+264, b+200, b+184, b+168, 5, b+280)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 528
	return
o:
	ba = Fn2503(m, af, 37)
	a = m.M
	c = ba
	goto p
a:
	return
h:
	aw = 72
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[5]))))
	F = ax * 12
	t = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	if uint32(bG) <= uint32(t) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6]))) = t + ay
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(t)>>4)))) = uint8(aw)
	j = t
L:
	u = C + j
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j + 16
	az = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	Z = 4647081496748752896
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn2574(m, j, az, b+152)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	ab = 4647081496748752896
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(j)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	Fn776(m, b+496, b+136, b+120, b+104, b+88)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	Fn984(m, b+400, b+72, b+56, b+40, b+24)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn2499(m, b+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = *(*int32)(unsafe.Add(a, _consts[14]))
	by = Fn2579(m, bx+457, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	i = base.F64_convert_i32_u(by)
	w = 6
	goto u
e:
	x = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
v:
	if base.F64_ge(h, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
M:
	aQ = Fn2603(m, h)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = aQ
	goto j
w:
	N = 9221120237041090560
	goto x
f:
	y = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto k
y:
	if base.F64_ge(k, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
N:
	aR = Fn2603(m, k)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	y = aR
	goto k
z:
	Q = 9221120237041090560
	goto A
g:
	z = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto l
B:
	if base.F64_ge(n, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
O:
	aS = Fn2603(m, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	z = aS
	goto l
C:
	T = 9221120237041090560
	goto D
F:
	if base.F64_ge(l, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto G
	}
P:
	aT = Fn2603(m, l)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	A = aT
	goto m
E:
	U = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(U) {
		goto Q
	}
	V = U
R:
	A = V
	goto m
Q:
	V = 9221120237041090560
	goto R
I:
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto J
	}
S:
	aU = Fn2603(m, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	B = aU
	goto n
H:
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto T
	}
	X = W
U:
	B = X
	goto n
T:
	X = 9221120237041090560
	goto U
K:
	bI = Fn2503(m, ay, aw)
	a = m.M
	j = bI
	goto L
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, ad, ae, af, ag, ah, ai, aj, ak, al, i, am, an, ao, ap, aq int64
	var u, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, v, g, w int64
	var x, aD, aE, aF, aG, aH, y, z, aI, aJ, A, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, B int64
	var aT, b, aU, C, d, j, aV, k, p, aW, D, E, F, aX, aY, G int32
	var l, aZ, n, q, a0, H, I, J, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var K, h, a9, ba, c, L, r, bb, bc, bd, N, be, bf, O, P, s int32
	var Q, f, bg, o, t, bh, R, S, T, U, bi, V, bj, W, X, bk int32
	var bl, bm, bn, bo int32
	var bp, bq, br, Y, Z, aa, ab, bs, bt, ac, bu float64
	e = 0
	aT = m.G0
	b = aT - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4607182418800017408
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ad == 7 {
		goto p
	}
	j = C
q:
	if j == 0 {
		k = C
		goto r
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aV
r:
	if k == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[15])))
	if int32(uint32(p)>>16) != k {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	D = d + aW
	E = p & 65535
	F = E << 3
	*(*int64)(unsafe.Add(a, uint32(D+F+p&65528)+8)) = 4607182418800017408
	aX = 2
	*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))) = uint8(aX)
s:
	G = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ai == 7 {
		goto t
	}
	l = G
u:
	if l == 0 {
		n = G
		goto v
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aZ
v:
	if n == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[16])))
	if int32(uint32(q)>>16) != n {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	H = d + a0
	I = q & 65535
	J = I << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	br = *(*float64)(unsafe.Add(a, uint32(H+J+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = br
w:
	i = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	if 1 < uint64(i+-1) {
		goto x
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto i
	}
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bn == 0 {
		goto y
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
z:
	m.G0 = b + 368
	return
A:
	Fn2501(m, 42, 67560)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = 37
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	O = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(O)
	P = d + O
	s = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1104)))
	ac = *(*float64)(unsafe.Add(a, uint32(P)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = base.I64_extend_i32_u(s) & 255
	Q = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l3)))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aK == 7 {
		goto B
	}
	f = Q
C:
	if f == 0 {
		o = Q
		goto D
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	o = bg
D:
	if o == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[17])))
	if int32(uint32(t)>>16) != o {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	R = d + bh
	S = t & 65535
	T = 3
	U = S << (uint(T) % 32)
	*(*float64)(unsafe.Add(a, uint32(R+U+t&65528)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(R+S+U&524224))) = uint8(s)
	if uint32(s&255) < uint32(T) {
		goto c
	}
	bi = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if V == bi {
		goto k
	}
	if uint32(f) < uint32(V) {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	W = int32(uint32(f) >> 5)
	X = bj + W&134217472 + W&224
	aL = *(*int64)(unsafe.Add(a, uint32(X)))
	aM = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if aL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(aM^-1) == 0 {
		goto k
	}
E:
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(f)>>9)))) = uint8(bl)
k:
	goto c
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn2612(m, b+288, b+96, 82416, 1105136)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+296))
	switch K {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 33:
		goto L
	case 67:
		goto l
	default:
	}
	if K == 195 {
		goto l
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4665051914793123840
b:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	be = Fn2593(m, b+64, 82480, 7)
	a = m.M
	if be != 0 {
		goto e
	}
	if base.I32_wrap_i64(i) == 0 {
		goto A
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1531(m, b+352, b+48, 82416, b+32, 1105208, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
o:
	Fn2501(m, 42, 67560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j = base.I32_trunc_sat_f64_u(bp)
	goto q
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	Fn1531(m, b+352, b+240, 82200, b+224, 1104848, 1)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		goto s
	}
a:
	return
t:
	l = base.I32_trunc_sat_f64_u(bq)
	goto u
h:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Fn1525(m, b+352, b+208, 82336, 1104920)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto w
i:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn2612(m, b+304, b+176, 82456, 1104992)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(u+-1) {
		goto M
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto m
	}
	goto f
x:
	if i == 0 {
		goto c
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	a2 = Fn2487(m, b+192)
	a = m.M
	if a2 == 0 {
		goto c
	}
	goto i
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	Fn2612(m, b+288, b+144, 82456, 1105064)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn1693(m, b+352, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto e
M:
	if u == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	a4 = Fn2487(m, b+160)
	a = m.M
	if a4 == 0 {
		goto f
	}
	goto m
l:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4642648265865560064
	goto b
L:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	h = b + 272
	a9 = 0
	ba = m.G0
	c = ba - 48
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b+80)))
	r = L + base.I32_trunc_sat_f64_u(bs)
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if bb == a9 {
		goto N
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bc != 0 {
		goto O
	}
N:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
d:
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	N = base.I32_wrap_i64(x)
	if N == 33 {
		goto P
	}
	if N != 6 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
n:
	m.G0 = c + 48
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4679407688361181184
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4665034322607079424
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4657900691166068736
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4679406588849553408
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4658340495817179136
	goto b
O:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(L+bd)))
	if g == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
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
Q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto n
P:
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bt = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bt))
	goto n
B:
	f = base.I32_trunc_sat_f64_u(bu)
	goto C
j:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn1531(m, b+352, b+16, 82392, b, 1105280, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
y:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto z
}
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, al, b, x, e, y, am, an, ao, z, j, ap, aq, c, A, o int32
	var ar, as, at, B, au, av, aw, n, C, k, ax, ay, d, D, p, az int32
	var aA, aB, E, aC, aD, aE, F, G, aF, aG, H, q, r, l, I, aH int32
	var aI, J, aJ, K, aK, L, N, f, O, aL, aM, aN, P, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, Q, R, s, S, T, aY, t, aZ, a0 int32
	var a1 int32
	var g, U, a2, a3, a4, V, h, W, X, a5, a6, a7, a8, a9, Y, Z int64
	var ba, bb, bc, bd, aa, i, ab, ac, be, bf, bg, bh, bi, bj, bk, ad int64
	var ae, af, bl, bm, ag, ah, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, ai, aj, u, v, by, bz, bA, bB, bC, bD, bE, ak int64
	var bF, bG, bH, bI, bJ float64
	_, _, _, _, _, _ = aE, aG, aH, aP, aR, aT
	w = 0
	al = m.G0
	b = al - 496
	m.G0 = b
	x = -1
	e = w
	y = w
o:
	if x == 1 {
		f = e
		O = y
		goto f
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	am = Fn1360(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = base.F64_convert_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	Fn2612(m, b+456, b+256, 73640, 1055528)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+464))
	switch z {
	case 0:
		goto p
	case 1:
		goto q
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
		goto g
	default:
	}
	if z == 195 {
		goto g
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4665051914793123840
b:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	au = Fn2593(m, b+224, 2584, 9)
	a = m.M
	if au != 0 {
		goto h
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	Z = 4679796915477413888
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	Fn1510(m, b+424, b+208, 1159059753)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn2612(m, b+408, b+192, 73680, 1101896)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = b + 416
	C = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if C == 6 {
		goto i
	}
	if C != 33 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = n
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	k = b + 360
	ax = 0
	ay = m.G0
	d = ay - 48
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, uint32(b+176)))
	p = D + base.I32_trunc_sat_f64_u(bH)
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az == ax {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aA != 0 {
		goto x
	}
w:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
c:
	ac = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	be = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = be
	E = base.I32_wrap_i64(ac)
	if E == 33 {
		goto y
	}
	if E != 6 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
j:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = n
	bh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	aC = Fn2593(m, b+160, 7560, 8)
	a = m.M
	if aC != 0 {
		goto i
	}
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD == 0 {
		goto A
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
e:
	m.G0 = b + 496
	return
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 0 {
		goto C
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto e
k:
	goto B
a:
	aX = int32(m.ExcTag)
	bC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aX == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return
f:
	if O != 0 {
		goto F
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	af = 4679796915477413888
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn1510(m, b+472, b+64, 1159059753)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	Fn2612(m, b+328, b+48, 73680, 1101968)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = base.F64_convert_i32_u(l2)
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aN + l2
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bn
	bJ = *(*float64)(unsafe.Add(a, uint32(P)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn1682(m, b+312, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aQ + -1
	goto k
g:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4642648265865560064
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	j = b + 440
	ap = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(b+240)))
	o = A + base.I32_trunc_sat_f64_u(bF)
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if ar == ap {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if as != 0 {
		goto H
	}
G:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
d:
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	B = base.I32_wrap_i64(X)
	if B == 33 {
		goto I
	}
	if B != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
l:
	m.G0 = c + 48
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4679407688361181184
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4665034322607079424
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4657900691166068736
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4679406588849553408
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4658340495817179136
	goto b
H:
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+at)))
	if h == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2482(m, c+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
J:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto l
I:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bG = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bG))
	goto l
i:
	aE = 0
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	G = F + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = G
	aF = *(*int32)(unsafe.Add(a, _consts[19]))
	if F < aF {
		K = G
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = n
	aG = 0
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if H <= q {
		I = q
		goto K
	}
	r = q
L:
	if r != 0 {
		goto M
	}
	l = 8
N:
	if l < H {
		r = l
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = l
	I = l
K:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
	J = Fn906(m, aI, I*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = J
	if J != 0 {
		goto O
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(D+aB)))
	if i == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ab
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ab
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2482(m, d+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto j
y:
	bf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bg
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	bI = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bI))
	goto j
A:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto e
m:
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	L = aK + K*164 + -164
	N = b + 276
	if N == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	f = n
	O = 0
	goto f
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	K = aJ
	goto m
M:
	l = r << 1
	goto N
P:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	bu = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	aT = 8
	bv = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	Fn2612(m, b+472, b+144, 68208, 1102040)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn2612(m, b+296, b+128, 68008, 1102112)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	by = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	Fn1682(m, b+280, b+112, b+96, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto k
D:
	Q = int32(bC)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 276
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if T == 0 {
		goto n
	}
	if S == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY == S {
		goto Q
	}
	t = 0
R:
	if t != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
		x = t
		e = aZ
		y = R
		goto o
	}
	Fn20(m, s, R)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	t = T
	goto R
C:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto e
}
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, s, t, W, u, v, X, Y, w, j, k, g, x, Z, aa int32
	var y, ab, z, ac, A, B, C, ad, ae, af, d, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, e, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, l, aU, aV, n, aW, aX, aY, aZ, a0, D, E, o int32
	var F, G, a1, p, a2 int32
	var c, H, I, i, a3, a4, a5, a6, J, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, f, bi, bj, bk, bl, q, bm, bn, bo, bp, bq, br int64
	var bs, K, L, bt, bu, bv, bw, N, O, bx, by, P, Q, bz, bA, bB int64
	var bC, R, S, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var r, bO, h, T, U, bP, bQ, bR, bS float64
	_, _, _, _, _, _, _ = W, Y, Z, af, aO, aQ, aS
	V = m.G0
	b = V - 560
	m.G0 = b
	s = -1
	t = 0
o:
	if s == 1 {
		C = t
		goto f
	}
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	W = 0
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	X = *(*int32)(unsafe.Add(a, _consts[19]))
	if u < X {
		z = v
		goto g
	}
	Y = 0
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	if w <= j {
		x = j
		goto p
	}
	k = j
q:
	if k != 0 {
		goto r
	}
	g = 8
s:
	if g < w {
		k = g
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	x = g
p:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	y = Fn906(m, aa, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = y
	if y != 0 {
		goto t
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = b + 560
	return
b:
	goto u
a:
	a0 = int32(m.ExcTag)
	bN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a0 == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
f:
	if C != 0 {
		goto x
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	i = H
	r = float64(0)
h:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	Fn221(m, b+512, l1, b+120, b+104)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if i&4294967167 != 67 {
		goto y
	}
	if J&4294967167 != 67 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn2587(m, b+496, b+56, b+40)
	a = m.M
i:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	f = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	h = *(*float64)(unsafe.Add(a, uint32(b)+544))
	af = base.B2i32(f&-129 != 67)
	if f&-129 != 67 {
		goto j
	}
	d = base.I32_trunc_sat_f64_u(h)
	ag = *(*int32)(unsafe.Add(a, _consts[25]))
	if ag != d {
		goto z
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ah
z:
	ai = *(*int32)(unsafe.Add(a, _consts[27]))
	if ai != d {
		goto A
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = aj
A:
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	if ak != d {
		goto B
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = al
B:
	am = *(*int32)(unsafe.Add(a, _consts[31]))
	if am != d {
		goto C
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = an
C:
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	if ao != d {
		goto D
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ap
D:
	aq = *(*int32)(unsafe.Add(a, _consts[35]))
	if aq != d {
		goto E
	}
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = ar
E:
	as = *(*int32)(unsafe.Add(a, _consts[37]))
	if as != d {
		goto F
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = at
F:
	au = *(*int32)(unsafe.Add(a, _consts[39]))
	if au != d {
		goto j
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = av
j:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	Fn2612(m, b+480, b+24, 4488, 1147760)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bm
	if 1 < uint64(q+-1) {
		goto G
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+480))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		i = f
		r = h
		goto h
	}
k:
	if f&-129 != 67 {
		goto l
	}
	e = base.I32_trunc_sat_f64_u(h)
	ay = *(*int32)(unsafe.Add(a, _consts[25]))
	if ay != e {
		goto H
	}
	az = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = az
H:
	aA = *(*int32)(unsafe.Add(a, _consts[27]))
	if aA != e {
		goto I
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = aB
I:
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	if aC != e {
		goto J
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aD
J:
	aE = *(*int32)(unsafe.Add(a, _consts[31]))
	if aE != e {
		goto K
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = aF
K:
	aG = *(*int32)(unsafe.Add(a, _consts[33]))
	if aG != e {
		goto L
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = aH
L:
	aI = *(*int32)(unsafe.Add(a, _consts[35]))
	if aI != e {
		goto M
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aJ
M:
	aK = *(*int32)(unsafe.Add(a, _consts[37]))
	if aK != e {
		goto N
	}
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = aL
N:
	aM = *(*int32)(unsafe.Add(a, _consts[39]))
	if aM != e {
		goto l
	}
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = aN
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aP + -1
	goto b
g:
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	A = ac + z*164 + -164
	B = b + 332
	if B == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = 0
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	z = ab
	goto g
r:
	g = k << 1
	goto s
O:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aR + -1
	bp = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	aS = 8
	bq = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	Fn2612(m, b+512, b+312, 344, 1147832)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if l < 6 {
		goto d
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bP) == 0) != 0 {
		goto d
	}
	if l|128 == 195 {
		goto d
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	L = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	Fn1127(m, b+496, b+296, b+280)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
P:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	O = 4681009127047036928
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	bx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	Fn1168(m, b+480, b+264, b+248)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if n < 6 {
		goto e
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bQ) == 0) != 0 {
		goto e
	}
	if n|128 == 195 {
		goto e
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn1127(m, b+448, b+232, b+216)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
Q:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	bD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	Fn1168(m, b+432, b+200, b+184)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	Fn2612(m, b+416, b+168, 90864, 1147904)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bH != 1 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if bI != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	bR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(bR, bS)
	goto b
c:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	Fn1004(m, b+400, b+88, b+72)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	goto i
y:
	if i != 1 {
		goto c
	}
	if J != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	bO = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(r, bO)
	goto i
G:
	if q == 0 {
		goto k
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	ax = Fn2487(m, b+8)
	a = m.M
	if ax != 0 {
		i = f
		r = h
		goto h
	}
	goto k
d:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	goto P
e:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	goto Q
m:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	Fn1501(m, l0, b+152, b+136)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
v:
	D = int32(bN)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 332
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if G == 0 {
		goto n
	}
	if F == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a1 == F {
		goto R
	}
	p = 0
S:
	if p != 0 {
		goto T
	}
	Fn20(m, o, E)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	s = p
	t = E
	goto o
n:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	p = G
	goto S
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, p, ad, ae, af, ag, ah, ai, i, q, aj, ak, r, al, am, an int64
	var s, ao, ap, aq, ar, as, j, t, u, v, at, au, w, av, aw, ax int64
	var x, ay, az, aA, y, z, aB, aC, aD, aE, A, B, aF, aG, aH, aI int64
	var aJ, aK, k, C, l, aL, g, aM, aN, aO, aP, D int64
	var aQ, b, aR, c, aS, aT, E, aU, aV, F, G, H, aW, aX, I, aY int32
	var aZ, J, K, L, a0, a1, a2, a3, a4, a5, a6, a7, N, a8, O, P int32
	var a9, ba, bb, bc, bd, Q, be, R, S, bf, bg int32
	var h, T, U, e, V, n, W, bh, X, f, Y, o, Z, aa, ab, ac float64
	d = 0
	aQ = m.G0
	b = aQ - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aR + l1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = base.F64_convert_i32_u(l1)
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	Fn2612(m, b+480, b+304, 87824, 1370960)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn68(m, b+496, l1, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = int64(*(*uint32)(unsafe.Add(a, uint32(b)+504)))
	if i != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto k
	}
j:
	E = base.I32_wrap_i64(i)
	if E == 0 {
		goto l
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	aj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	r = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	Fn1139(m, b+464, b+256, b+240, -1554927784)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if al == 1 {
		F = b + 464
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	Fn1001(m, b+384, b+224)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	F = b + 384
m:
	e = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
o:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(H & 32767)
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn1531(m, b+416, b+208, 32800, b+192, 1371032, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = U
	if 2 < uint32(E) {
		goto c
	}
g:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 512
	return
c:
	bd = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == bd {
		goto h
	}
	if uint32(l1) < uint32(Q) {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	R = int32(uint32(l1) >> 5)
	S = be + R&134217472 + R&224
	aO = *(*int64)(unsafe.Add(a, uint32(S)))
	aP = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if aO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aP^-1) == 0 {
		goto h
	}
p:
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(l1)>>9)))) = uint8(bg)
h:
	goto g
q:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	bc = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = 0
	goto c
a:
	return
d:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aL
	g = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(g)
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = ac
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto e
	}
	a7 = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if N == a7 {
		goto e
	}
	if uint32(l1) < uint32(N) {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	O = int32(uint32(l1) >> 5)
	P = a8 + O&134217472 + O&224
	aM = *(*int64)(unsafe.Add(a, uint32(P)))
	aN = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aN^-1) == 0 {
		goto e
	}
r:
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(l1)>>9)))) = uint8(ba)
e:
	if g&4294967295 != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto f
	}
	goto q
s:
	Fn2501(m, 42, 67560)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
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
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	Fn2612(m, b+416, b+176, 4488, 1371104)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	u = j & 4294967295
	if u != 7 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	bh = *(*float64)(unsafe.Add(a, uint32(b)+496))
	I = base.I32_trunc_sat_f64_u(bh)
	if I != 0 {
		goto u
	}
	X = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = X
	if I != 0 {
		goto i
	}
w:
	if 1 < uint64(p+-1) {
		goto x
	}
	aa = float64(0)
	if base.F64_gt(T, aa)|base.F64_lt(T, aa) != 1 {
		goto b
	}
	goto d
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		G = 0
		goto y
	}
	V = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), V)), e)
	if base.F64_lt(n, float64(0)) != 0 {
		goto z
	}
	W = n
A:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
y:
	H = G
	goto o
z:
	W = base.F64_add(n, V)
	goto A
i:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	w = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn1139(m, b+448, b+160, b+144, -1554927784)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if av == 1 {
		J = b + 448
		goto B
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn1001(m, b+416, b+128)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	J = b + 416
B:
	f = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
D:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(L | 32768)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn1531(m, b+464, b+112, 32800, b+96, 1371176, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn1531(m, b+416, b+80, 88008, b+64, 1371248, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn1531(m, b+416, b+48, 87792, b+32, 1371320, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto w
t:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4607182418800017408
	if u == 0 {
		goto s
	}
	goto i
u:
	X = float64(1)
	goto v
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		K = 0
		goto E
	}
	Y = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Y)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto F
	}
	Z = o
G:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
E:
	L = K
	goto D
F:
	Z = base.F64_add(o, Y)
	goto G
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn2612(m, b+416, b, 87808, 1371392)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(l2))) = C
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = k
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = k & 4294967295
	if l != 7 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto d
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = ab
	if uint32(base.I32_wrap_i64(l)) <= 2 {
		goto g
	}
	goto c
x:
	if p == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	a3 = Fn2487(m, b+16)
	a = m.M
	if a3 != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, at, au, z, av, aw, ax, A, ay, az, aA, aB, aC, B, C, aD int64
	var aE, aF, aG, aH, D, aI, aJ, aK, aL, aM, aN, aO, E, F, aP, aQ int64
	var aR, aS, aT, G, aU, aV, aW, aX, aY, aZ, a0, H, a1, a2, I, J int64
	var d, K, L, N, a3, c, a4, a5, a6, a7 int64
	var a8, b, a9, O, ba, P, Q, u, l, bb, bc, bd, be, n, bf, bg int32
	var o, R, S, T, f, e, bh, bi, U, bj, bk, bl, g, v, bm, V int32
	var bn, W, X, bo, bp, Y, bq, Z, aa, w, p, br, bs, bt, bu, q int32
	var bv, bw, r, ab, ac, ad, h, bx, by, ae, bz, bA, bB, bC, bD, bE int32
	var bF, af, ag, ah, bG, bH, bI, ai, bJ, aj, ak, bK, bL, al, am, an int32
	var x, s, bM, bN, bO, j, t, ao, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, ap, aq, b0, b1, b2, b3, i, ar, y, as, b4 float64
	k = 0
	a8 = m.G0
	b = a8 - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	Fn2612(m, b+656, b+368, 69528, 1129112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(l0))) = bW
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = av
	bX = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	O = b + 640
	ba = 3
	P = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[5]))))
	u = P * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(bb) <= uint32(l) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = l + Q
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(l)>>4)))) = uint8(bd)
	n = l
g:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(n)
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bg + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(ba)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bf)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	R = n + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto h
	}
	T = S
i:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+640))
	e = f + base.I32_trunc_sat_f64_u(bY)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bX
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bZ
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	bh = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	bi = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bi)
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	if U != 0 {
		goto j
	}
	bj = Fn2581(m, 88488)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(bj)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	Fn1456(m, b+576, b+352, 1058480, b+336)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
k:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aC
	g = f + l1
	ap = *(*float64)(unsafe.Add(a, uint32(g)+2152))
	aq = base.F64_convert_i32_u(l1)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2160)))
	if v != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ap) != 0 {
		goto c
	}
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if B != 7 {
		goto l
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto m
	}
l:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aq
	b1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+2152)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+2160)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto b
	}
	bm = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if V == bm {
		goto b
	}
	if uint32(l1) < uint32(V) {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	W = int32(uint32(l1) >> 5)
	X = bn + W&134217472 + W&224
	aD = *(*int64)(unsafe.Add(a, uint32(X)))
	aE = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if aD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aE^-1) == 0 {
		goto b
	}
n:
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(l1)>>9)))) = uint8(bp)
b:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aG
	Y = b + 624
	bq = 2
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[5]))))
	w = Z * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(br) <= uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = p + aa
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	bt = 7
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(p)>>4)))) = uint8(bt)
	q = p
p:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(q)
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bw + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bq)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ab = q + 16
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto q
	}
	ad = ac
r:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	h = f + base.I32_trunc_sat_f64_u(b2)
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bx)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = b3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aH)
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(by)
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	if ae != 0 {
		goto s
	}
	bz = Fn2581(m, 88528)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(bz)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	Fn1456(m, b+576, b+288, 1058552, b+272)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
t:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if bC == 0 {
		goto u
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	Fn1531(m, b+576, b+256, 87920, b+240, 1129184, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if B == 0 {
		goto v
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	F = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn1139(m, b+608, b+224, b+208, -1554927784)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aR == 1 {
		af = b + 608
		goto w
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	Fn1001(m, b+576, b+192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	af = b + 576
w:
	i = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
y:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(ah | 524288)
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn1531(m, b+656, b+176, 32800, b+160, 1129256, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
d:
	m.G0 = b + 672
	return
a:
	return
f:
	be = Fn2503(m, Q, 7)
	a = m.M
	n = be
	goto g
h:
	T = R
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(U)
	goto k
z:
	Fn2501(m, 42, 67560)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 67560)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2501(m, 42, 67560)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	al = 72
	am = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[5]))))
	x = am * 12
	s = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(bM) <= uint32(s) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = s + an
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(s)>>4)))) = uint8(al)
	j = s
B:
	t = f + j
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j + 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	I = 4644126009493291008
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	Fn2574(m, j, ao, b+144)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	K = 4644126009493291008
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(j)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn776(m, b+656, b+128, b+112, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn984(m, b+480, b+64, b+48, b+32, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn2499(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ap
	if v == 0 {
		goto z
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	Fn1531(m, b+576, b+320, 4208, b+304, 1129328, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	H = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(g)+2160)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(g)+2152)) = b4
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto d
	}
	bI = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if ai == bI {
		goto e
	}
	if uint32(l1) < uint32(ai) {
		goto C
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = int32(uint32(l1) >> 5)
	ak = bJ + aj&134217472 + aj&224
	a1 = *(*int64)(unsafe.Add(a, uint32(ak)))
	a2 = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if a1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a2^-1) == 0 {
		goto e
	}
C:
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(l1)>>9)))) = uint8(bL)
e:
	goto d
o:
	bu = Fn2503(m, aa, 7)
	a = m.M
	q = bu
	goto p
q:
	ad = ab
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ae)
	goto t
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ag = 0
		goto D
	}
	ar = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ar)), i)
	if base.F64_lt(y, float64(0)) != 0 {
		goto E
	}
	as = y
F:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
D:
	ah = ag
	goto y
E:
	as = base.F64_add(y, ar)
	goto F
A:
	bO = Fn2503(m, an, al)
	a = m.M
	j = bO
	goto B
}
func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, f, p, q, X, Y, r, Z, aa, ab, ac, ad, ae, af, ag, s int64
	var t, ah, ai, aj, ak, al, am, u, v, an, ao, w, ap, x, aq, ar int64
	var y, as, at, z, au, av, A, aw, ax, ay, az, aA, aB, B, aC, aD int64
	var C, aE, aF, D, aG, aH, E, F, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var G int64
	var aQ, b, aR, aS, H, e, c, aT, g, i, aU, I, J, K, L, aV int32
	var N, aW, O, P, aX, aY, aZ, j, a0, a1, k, a2, a3, a4, l, a5 int32
	var a6, a7, a8, h, n, a9, Q, R, S, T, ba, U, bb, V, W, bc int32
	var bd, be, bf int32
	var o, bg, bh, bi, bj, bk, bl, bm float64
	d = 0
	aQ = m.G0
	b = aQ - 576
	m.G0 = b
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
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4680375258593624064
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	Fn1510(m, b+528, b+304, -1925467671)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Fn2612(m, b+512, b+288, 97168, 1234592)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if base.I32_wrap_i64(f) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = o
	H = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == 7 {
		goto k
	}
	c = H
l:
	if c == 0 {
		g = H
		goto m
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e+c)+6)))
	g = aT
m:
	if g == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[46])))
	if int32(uint32(i)>>16) != g {
		goto g
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+520))
	aU = *(*int32)(unsafe.Add(a, uint32(e+c)+12))
	I = e + aU
	J = i & 65535
	K = 3
	L = J << (uint(K) % 32)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(I+L+i&65528)+8)) = bg
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < uint32(K) {
		goto b
	}
	aV = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if N == aV {
		goto b
	}
	if uint32(c) < uint32(N) {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	O = int32(uint32(c) >> 5)
	P = aW + O&134217472 + O&224
	Z = *(*int64)(unsafe.Add(a, uint32(P)))
	aa = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if Z&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aa^-1) == 0 {
		goto b
	}
n:
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(c)>>9)))) = uint8(aY)
b:
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ag
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	t = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	Fn1127(m, b+560, b+240, b+224)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
o:
	u = 4681551186279530496
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	Fn1168(m, b+560, b+208, b+192)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	k = base.I32_wrap_i64(w)
	if k < 6 {
		goto e
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bi) == 0) != 0 {
		goto e
	}
	if k|128 == 195 {
		goto e
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	y = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn1127(m, b+496, b+176, b+160)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
p:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	A = 4681552835546972160
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn1168(m, b+480, b+144, b+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aw != 1 {
		goto h
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ax != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bj = *(*float64)(unsafe.Add(a, uint32(b)+480))
	bk = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bj, bk)
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aF
q:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	E = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1168(m, b+432, b+48, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = o
	if c != 0 {
		goto r
	}
	h = 0
s:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(n)>>16) != h {
		goto i
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+440))
	a9 = *(*int32)(unsafe.Add(a, uint32(e+c)+12))
	Q = e + a9
	R = n & 65535
	S = 3
	T = R << (uint(S) % 32)
	bm = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(Q+T+n&65528)+8)) = bm
	*(*uint8)(unsafe.Add(a, uint32(Q+R+T&524224))) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < uint32(S) {
		goto c
	}
	ba = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if U == ba {
		goto c
	}
	if uint32(c) < uint32(U) {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	V = int32(uint32(c) >> 5)
	W = bb + V&134217472 + V&224
	aI = *(*int64)(unsafe.Add(a, uint32(W)))
	aJ = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if aI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aJ^-1) == 0 {
		goto c
	}
t:
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(c)>>9)))) = uint8(bd)
c:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bf == 0 {
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
v:
	m.G0 = b + 576
	return
a:
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = base.I32_trunc_sat_f64_u(o)
	goto l
g:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	Fn1531(m, b+560, b+272, 99136, b+256, 1234664, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
d:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	goto o
e:
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	goto p
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn1501(m, b+464, b+112, b+96)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if l < 6 {
		goto f
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bl) == 0) != 0 {
		goto f
	}
	if l|128 == 195 {
		goto f
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	C = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1127(m, b+448, b+80, b+64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto q
r:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e+c)+6)))
	h = a8
	goto s
i:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn1531(m, b+560, b+16, 99152, b, 1234736, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
u:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto v
}
func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, o, I, J, K, L, N, O, P, Q, R, S, T, e, U, V int64
	var W, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, ah, p, q, ai int64
	var aj, g, ak, al, am, an, ao, ap, aq, ar, as, r, at, au, av, aw int64
	var ax, ay, az, aA, aB, s, t, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, b, j, u, v, k, h, aV, aW, aX, aY, d, aZ, w, a0, x int32
	var a1, i, l, a2, y, a3, z, A, a4, a5, a6, a7, a8, a9, B, C int32
	var ba, bb, D, E, bc, bd, F, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, n int32
	var bx, G, H, by, bz float64
	c = 0
	aU = m.G0
	b = aU - 688
	m.G0 = b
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	k = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	if uint32(aV) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))) = h + v
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	aX = 37
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(h)>>4)))) = uint8(aX)
	d = h
g:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aZ+d))) = l1
	w = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = a0 + d + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(w)
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a1+d)+4)) = 1
	i = j + d
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bx
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(o)
	l = base.I32_wrap_i64(o)
	if uint32(l) < 3 {
		goto c
	}
	a2 = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if y == a2 {
		goto c
	}
	if uint32(d) < uint32(y) {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	z = int32(uint32(d) >> 5)
	A = a3 + z&134217472 + z&224
	I = *(*int64)(unsafe.Add(a, uint32(A)))
	J = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if I&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(J^-1) == 0 {
		goto c
	}
h:
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(d)>>9)))) = uint8(a5)
c:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = L
	Fn2612(m, b+672, b+496, 68536, 1078424)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	a7 = Fn2593(m, b+480, 68552, 9)
	a = m.M
	if a7 != 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	a8 = Fn2593(m, b+448, 68568, 8)
	a = m.M
	if a8 != 0 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	Fn2612(m, b+656, b+400, 68536, 1078640)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if T&4294967167 != 67 {
		goto k
	}
	if l != 32 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(B)
	C = j + B
	e = int64(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	G = *(*float64)(unsafe.Add(a, uint32(C)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	X = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn1421(m, b+640, b+144, b+128, b+112)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
b:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn2612(m, b+512, b+96, 68536, 1079216)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	bm = Fn2593(m, b+80, 68552, 9)
	a = m.M
	if bm != 0 {
		goto m
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	bn = Fn2593(m, b+48, 68568, 8)
	a = m.M
	if bn != 0 {
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn2499(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = Fn2503(m, v, 37)
	a = m.M
	d = aY
	goto g
a:
	return
d:
	aS = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = b + 688
	return
n:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	Fn2612(m, b+624, b+32, 68584, 1079360)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	Fn2499(m, b+16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn2612(m, b+624, b+64, 4392, 1079288)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	n = b + 624
	goto d
e:
	Fn2501(m, 42, 68376)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2501(m, 42, 67560)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	Fn2612(m, b+656, b+432, 68584, 1078568)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	Fn2499(m, b+416)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	Fn2612(m, b+656, b+464, 4392, 1078496)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	n = b + 656
	goto d
k:
	if l == 0 {
		goto o
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	q = 4679450569314664448
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	Fn1531(m, b+640, b+384, 68536, b+368, 1078712, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	if g == 0 {
		goto e
	}
	if g != 7 {
		goto p
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto e
	}
p:
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	be = Fn2579(m, F+26, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(be)
	bg = Fn2579(m, F+27, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(bg)
	if base.I32_wrap_i64(g) != 32 {
		goto q
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	Fn1421(m, b+576, b+272, b+256, b+240)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
l:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	Fn2612(m, b+608, b+224, 31232, 1466792)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	E = j + D
	H = *(*float64)(unsafe.Add(a, uint32(E)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = H
	f = int64(*(*uint8)(unsafe.Add(a, uint32(E)+80)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Fn1689(m, b+640, b+208, b+192, b+176, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
q:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	Fn2612(m, b+560, b+352, 31232, 1466864)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bz
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	Fn1689(m, b+576, b+336, b+320, b+304, b+288)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, r, s, P, Q, R, S, T, U, V, W, X, Y, Z, aa, t int64
	var u, ab, ac, ad, ae, v, af, ag, ah, ai, aj, ak, al, am, w, x int64
	var an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, az, aA, aB int64
	var z, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, b, aO, aP, aQ, i, j, k, aR, d, f, A, aS, B, C, l int32
	var aT, aU, aV, aW, aX, aY, aZ, D, a0, a1, a2, a3, a4, E, a5, a6 int32
	var a7, F, a8, G, H, a9, ba, bb, n, o, p int32
	var bc, bd, e, g, I, J, be, h, K, L, bf, bg, N, bh, bi, bj float64
	var bk, O, bl, q, bm, bn, bo float64
	_ = aS
	c = 0
	aN = m.G0
	b = aN - 512
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = 4680424186861060096
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	Fn1090(m, b+496, b+304, b+288)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto k
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn2612(m, b+480, b+32, 82768, 1106432)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto f
	}
	if j&2147483519 == 67 {
		goto f
	}
	bd = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0) != 0 {
		k = i
		goto m
	}
f:
	k = b
m:
	X = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
d:
	m.G0 = b + 512
	return
a:
	return
k:
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aR + l1
	e = *(*float64)(unsafe.Add(a, uint32(d)+1144))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1152)))
	t = base.I64_extend_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if u != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if f != 1 {
		goto b
	}
	if base.F64_ne(g, e) != 0 {
		goto b
	}
c:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	bn = *(*float64)(unsafe.Add(a, uint32(d)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bn
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == 0 {
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	n = b + 64
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto g
	}
	if o&2147483519 == 67 {
		goto g
	}
	bo = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bo) != 0) != 0 {
		p = n
		goto p
	}
g:
	p = b + 48
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto d
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = h
	if 1 < uint32((l+-1)&255) {
		goto q
	}
	K = float64(0)
	if base.F64_gt(h, K)|base.F64_lt(h, K) == 1 {
		goto i
	}
e:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1168)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(d)+1160)) = 0
	q = float64(0)
r:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(d)+1176)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = q
	bm = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+1144)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+1152)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto c
	}
	a7 = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F == a7 {
		goto j
	}
	if uint32(l1) < uint32(F) {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	G = int32(uint32(l1) >> 5)
	H = a8 + G&134217472 + G&224
	aC = *(*int64)(unsafe.Add(a, uint32(H)))
	aD = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aD^-1) == 0 {
		goto j
	}
s:
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(l1)>>9)))) = uint8(ba)
j:
	goto c
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1152)))
	be = *(*float64)(unsafe.Add(a, uint32(d)+1144))
	h = be
	l = C
	v = base.I64_extend_i32_u(C) & 255
	goto h
n:
	A = base.I32_wrap_i64(u)
	if A&-129 != 67 {
		goto t
	}
	if f&127 == 67 {
		goto u
	}
t:
	if A == f {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	h = e
	l = f
	v = t
	goto h
u:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	B = Fn2594(m, b+272, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if B != 0 {
		goto w
	}
	J = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = J
	if B != 0 {
		goto c
	}
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	aS = base.B2i32(base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e))
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e) {
		goto y
	}
	I = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = I
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e) {
		goto b
	}
	goto c
y:
	I = float64(1)
	goto z
w:
	J = float64(0)
	goto x
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	Fn2612(m, b+448, b+224, 68448, 1106504)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	aV = Fn2593(m, b+208, 82784, 9)
	a = m.M
	if aV == 0 {
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	Fn2612(m, b+496, b+192, 82800, 1106576)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+496))
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bf = *(*float64)(unsafe.Add(a, uint32(d)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = L
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn2612(m, b+400, b+176, 82800, 1106648)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if w == 1 {
		N = L
		goto A
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn1001(m, b+496, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	N = bg
A:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aq == 1 {
		D = b + 400
		goto B
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn1001(m, b+320, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = b + 320
B:
	bh = *(*float64)(unsafe.Add(a, uint32(D)))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1168)) = uint8(a0)
	*(*float64)(unsafe.Add(a, uint32(d)+1160)) = base.F64_sub(N, bh)
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn2612(m, b+384, b+128, 82816, 1106720)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(d)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bi
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	bj = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Fn2612(m, b+352, b+112, 82816, 1106792)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aw == 1 {
		O = bj
		goto C
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn1001(m, b+496, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+496))
	O = bk
C:
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if az == 1 {
		E = b + 352
		goto D
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn1001(m, b+320, b+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	E = b + 320
D:
	bl = *(*float64)(unsafe.Add(a, uint32(E)))
	q = base.F64_sub(O, bl)
	goto r
q:
	if l&255 == 0 {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	aT = Fn2487(m, b+240)
	a = m.M
	if aT == 0 {
		goto e
	}
	goto i
o:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto d
}
func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, aC, A, B, C, aD, aE, aF, aG, aH, D, aI, aJ, aK, E, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, F, aW, G, p, aX, aY int64
	var n, H, I, aZ, a0, a1, a2, a3, a4, a5, J, a6, a7, a8, K, a9 int64
	var ba, bb, bc, L int64
	var bd, b, be, N, bf, bg, O, P, Q, bh, R, bi, bj, bk, S, T int32
	var U, bl, bm, h, bn, V, W, X, Y, Z, aa, bo, bp, bq, ab, ac int32
	var ad, br, ae, af, bs, bt, q, bu, ag, ah, bv, ai, aj, bw, bx, by int32
	var bz, ak, i, al, s, am, j, an, t, ao, bA, r, bB, d, ap, u float64
	var aq, k, ar, v, as, o, l, at, w, au, bC, e, av, x, aw, ax float64
	var bD, f, ay, y, az, bE, g, aA, z, aB float64
	c = 0
	bd = m.G0
	b = bd - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4607182418800017408
d:
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if A == 0 {
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	Fn1139(m, b+400, b+272, b+256, -1554927784)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aF == 1 {
		O = b + 400
		goto f
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	Fn1001(m, b+432, b+240)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	O = b + 432
f:
	i = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
h:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(Q | 4)
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	Fn1531(m, b+448, b+224, 32800, b+208, 1389176, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	E = A
i:
	R = base.I32_wrap_i64(E)
	if R != 9 {
		goto j
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn1099(m, b+416, b+176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
k:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if aR == 1 {
		S = b + 416
		goto l
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	Fn1001(m, b+448, b+160)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	S = b + 448
l:
	j = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
n:
	if U&16384 == 0 {
		goto o
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	Fn2612(m, b+448, b+144, 87784, 1389320)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	G = 1
	if F != G {
		goto p
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_eq(bA, float64(22)) != 0 {
		n = G
		o = float64(5.36870912e+08)
		goto b
	}
p:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	h = bm + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(h)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	r = *(*float64)(unsafe.Add(a, uint32(h)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = r
	if p == 1 {
		d = r
		goto q
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	Fn1001(m, b+432, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+432))
	d = bB
q:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
s:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+656)) = uint8(X)
	Y = W << (uint(X) % 32)
	k = base.F64_convert_i32_s(Y)
	*(*float64)(unsafe.Add(a, uint32(h)+648)) = k
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) != 0 {
		aa = Y
		goto t
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		Z = 0
		goto u
	}
	ar = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ar)), k)
	if base.F64_lt(v, float64(0)) != 0 {
		goto v
	}
	as = v
w:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
u:
	aa = Z
t:
	if aa&62914560 != 0 {
		n = p
		o = r
		goto b
	}
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+656)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(h)+648)) = 4706261610602168320
	n = p
	o = r
b:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l3))) = o
	if R == 0 {
		goto x
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn1139(m, b+384, b+112, b+96, -1595575382)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if a1 == 1 {
		ab = b + 384
		goto y
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn1001(m, b+432, b+80)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ab = b + 432
y:
	l = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
A:
	if n == 1 {
		e = o
		goto B
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	Fn1001(m, b+288, b+64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = bC
B:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
D:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(af | ad)
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn1531(m, b+448, b+48, 88040, b+32, 1389392, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	q = bt + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(q)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	ax = *(*float64)(unsafe.Add(a, uint32(q)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ax
	if K == 1 {
		f = ax
		goto E
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn1001(m, b+448, b+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = bD
E:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
G:
	if n == 1 {
		g = o
		goto H
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	Fn1001(m, b+432, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+432))
	g = bE
H:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
J:
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+3536)) = uint8(bw)
	*(*float64)(unsafe.Add(a, uint32(q)+3528)) = base.F64_convert_i32_s(aj | ah)
o:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 464
	return
x:
	Fn2501(m, 42, 67560)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	N = base.I32_trunc_sat_f64_u(bz)
	if N != 0 {
		goto K
	}
	ak = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ak
	if N != 0 {
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = aC
	goto i
K:
	ak = float64(1)
	goto L
a:
	return
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		P = 0
		goto M
	}
	al = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), al)), i)
	if base.F64_lt(s, float64(0)) != 0 {
		goto N
	}
	am = s
O:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
M:
	Q = P
	goto h
N:
	am = base.F64_add(s, al)
	goto O
j:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn2612(m, b+448, b+192, 32800, 1389248)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	goto k
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		T = 0
		goto P
	}
	an = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), an)), j)
	if base.F64_lt(t, float64(0)) != 0 {
		goto Q
	}
	ao = t
R:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
P:
	U = T
	goto n
Q:
	ao = base.F64_add(t, an)
	goto R
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		V = 0
		goto S
	}
	ap = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ap)), d)
	if base.F64_lt(u, float64(0)) != 0 {
		goto T
	}
	aq = u
U:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
S:
	W = V
	goto s
T:
	aq = base.F64_add(u, ap)
	goto U
v:
	as = base.F64_add(v, ar)
	goto w
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ac = 0
		goto V
	}
	at = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), at)), l)
	if base.F64_lt(w, float64(0)) != 0 {
		goto W
	}
	au = w
X:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
V:
	ad = ac
	goto A
W:
	au = base.F64_add(w, at)
	goto X
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ae = 0
		goto Y
	}
	av = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), av)), e)
	if base.F64_lt(x, float64(0)) != 0 {
		goto Z
	}
	aw = x
aa:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
Y:
	af = ae
	goto D
Z:
	aw = base.F64_add(x, av)
	goto aa
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ag = 0
		goto ab
	}
	ay = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ay)), f)
	if base.F64_lt(y, float64(0)) != 0 {
		goto ac
	}
	az = y
ad:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
ab:
	ah = ag
	goto G
ac:
	az = base.F64_add(y, ay)
	goto ad
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ai = 0
		goto ae
	}
	aA = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aA)), g)
	if base.F64_lt(z, float64(0)) != 0 {
		goto af
	}
	aB = z
ag:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
ae:
	aj = ai
	goto J
af:
	aB = base.F64_add(z, aA)
	goto ag
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, E, at, au, av, aw, ax, ay, az, aA, F, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, G, aP, aQ, aR, aS, aT, H int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, I, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, J, j, bi, bj, bk, K int64
	var bl, b, c, i, bm, bn, L, bo, N, O, x, k, bp, bq, br, bs int32
	var l, bt, bu, n, P, Q, R, e, bv, S, bw, bx, by, bz, T, bA int32
	var U, V, y, o, bB, bC, bD, bE, p, bF, bG, q, W, X, Y, f int32
	var bH, Z, bI, bJ, bK, bL, r, bM, s, aa, bN, bO, bP, ab, bQ, ac int32
	var ad, z, t, bR, bS, bT, bU, u, bV, bW, v, ae, af, ag, g, bX int32
	var ah, bY, bZ, b0, b1, A, b2, b3, ai, b4, b5, aj, ak, B, w, b6 int32
	var b7, b8, b9, d, ca, al, cb, am, cc, C, cd, ce, an, cf, ao, ap int32
	var cg, ch, ci, aq, cj, ck, cl int32
	var ar, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, D, as float64
	var cz float64
	h = 0
	bl = m.G0
	b = bl - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	ar = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ar
	if E != 72 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ar))+12))
	if bm == 0 {
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn2612(m, b+528, b+224, 68512, 1153088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	cm = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cm
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	cn = *(*float64)(unsafe.Add(a, uint32(l4)))
	co = *(*float64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	L = b + 416
	bo = 3
	N = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[5]))))
	x = N * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(bp) <= uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = k + O
	bq = *(*int32)(unsafe.Add(a, _consts[8]))
	br = 7
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(k)>>4)))) = uint8(br)
	l = k
i:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_convert_i32_u(l)
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bu + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bo)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bt)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	P = l + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto j
	}
	R = Q
k:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
	cp = *(*float64)(unsafe.Add(a, uint32(b)+416))
	e = c + base.I32_trunc_sat_f64_u(cp)
	cq = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cq
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = co
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cn
	bv = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bv)
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if S != 0 {
		goto l
	}
	bw = Fn2581(m, 92016)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(bw)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn1456(m, b+528, b+208, 1060424, b+192)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
m:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	Fn1682(m, b+528, b+176, b+160, b+144)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	D = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = D
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(A) & 255
	if 1 < uint32((A+-1)&255) {
		goto n
	}
	as = float64(0)
	if base.F64_gt(D, as)|base.F64_lt(D, as) != 1 {
		goto b
	}
d:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 544
	return
f:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	Fn2612(m, b+432, b+320, 68512, 1469024)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	cv = *(*float64)(unsafe.Add(a, uint32(l4)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ab = b + 400
	bQ = 3
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[5]))))
	z = ac * 12
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(bR) <= uint32(t) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = t + ad
	bS = *(*int32)(unsafe.Add(a, _consts[8]))
	bT = 7
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(t)>>4)))) = uint8(bT)
	u = t
p:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_u(u)
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	v = bW + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(bQ)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bV)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ae = u + 16
	af = 2147483647
	if uint32(ae) < uint32(af) {
		goto q
	}
	ag = af
r:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ag
	cx = *(*float64)(unsafe.Add(a, uint32(b)+400))
	g = c + base.I32_trunc_sat_f64_u(cx)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cw
	cy = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cy
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cv
	bX = 3
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bX)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if ah != 0 {
		goto s
	}
	bY = Fn2581(m, 111968)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(bY)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	Fn1456(m, b+528, b+304, 1153160, b+288)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
t:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	Fn1682(m, b+528, b+272, b+256, b+240)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto c
g:
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = b + 432
	bA = 3
	U = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[5]))))
	y = U * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(bB) <= uint32(o) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = o + V
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	bD = 7
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(o)>>4)))) = uint8(bD)
	p = o
v:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(p)
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	q = bG + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bA)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	W = p + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto w
	}
	Y = X
x:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y
	ct = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = c + base.I32_trunc_sat_f64_u(ct)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aM)
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cs
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cr
	cu = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cu
	bH = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bH)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if Z != 0 {
		goto y
	}
	bI = Fn2581(m, 92056)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(bI)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	Fn1456(m, b+528, b+128, 1060496, b+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
z:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	r = Fn2481(m, bL, 72)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	s = c + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn2575(m, r, aa, b+96)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(r)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn1136(m, b+528, b+80, b+64)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		goto c
	}
a:
	return
h:
	bs = Fn2503(m, O, 7)
	a = m.M
	l = bs
	goto i
j:
	R = P
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(S)
	goto m
u:
	bE = Fn2503(m, V, 7)
	a = m.M
	p = bE
	goto v
w:
	Y = W
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Z)
	goto z
o:
	bU = Fn2503(m, ad, 7)
	a = m.M
	u = bU
	goto p
q:
	ag = ae
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ah)
	goto t
b:
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[53]))) = 4607182418800017408
	ai = *(*int32)(unsafe.Add(a, _consts[14]))
	b4 = Fn2579(m, ai+758, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[5]))))
	B = aj * 12
	w = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if uint32(b6) <= uint32(w) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = w + ak
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	b8 = 37
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(w)>>4)))) = uint8(b8)
	d = w
B:
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ca+d))) = l1
	al = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	am = cb + d + al
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+16)) = uint8(al)
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cc+d)+4)) = 1
	C = c + d
	cd = 6
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(cd)
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = base.F64_convert_i32_u(b4)
	ce = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if an == ce {
		goto e
	}
	if uint32(d) < uint32(an) {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = int32(uint32(d) >> 5)
	ap = cf + ao&134217472 + ao&224
	bf = *(*int64)(unsafe.Add(a, uint32(ap)))
	bg = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bg^-1) == 0 {
		goto e
	}
C:
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(d)>>9)))) = uint8(ch)
e:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = c + ci
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bh
	cz = *(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cz
	cj = Fn2579(m, ai+786, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(cj)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	Fn1682(m, b+480, b+32, b+16, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
n:
	if A&255 == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	b2 = Fn2487(m, b+48)
	a = m.M
	if b2 != 0 {
		goto d
	}
	goto b
A:
	b9 = Fn2503(m, ak, 37)
	a = m.M
	d = b9
	goto B
}
func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, G, H, I, J, K, L, N, O, P, Q, R, S, j, k, T int64
	var U, V, W, X, Y, l, n, Z, aa, ab, ac, o, p, ad, ae, af int64
	var ag, ah, ai, q, r, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, s, t, ax, ay, az, aA, aB, aC, u, v, aD, aE, aF int64
	var aG, w, x, aH, aI, aJ, aK, aL, aM, y, z, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, b, A, a4, B, C, i, f, a5, a6, a7, a8, g, a9, ba, h int32
	var D, E, F, bb, bc, bd, c, be, bf, d, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv float64
	e = 0
	a3 = m.G0
	b = a3 - 752
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	A = b + 736
	a4 = 2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[5]))))
	i = B * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if uint32(a5) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = f + C
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	a7 = 7
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(f)>>4)))) = uint8(a7)
	g = f
h:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(g)
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ba + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(a4)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	D = g + 16
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto i
	}
	F = E
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	Fn1699(m, b+720, b+512)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = L
	Fn1699(m, b+704, b+496)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	Fn1126(m, b+688, b+480, b+464, b+448)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < 6 {
		goto b
	}
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bs) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	k = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	Fn1127(m, b+656, b+432, b+416)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = W
k:
	l = 4680662231128473600
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	Fn1168(m, b+656, b+400, b+384)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto c
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bt) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	p = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	Fn1127(m, b+656, b+368, b+352)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
l:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	r = 4680663330640101376
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	aj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	Fn1168(m, b+672, b+336, b+320)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bi != 1 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	Fn1126(m, b+656, b+256, b+240, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
n:
	if c < 6 {
		goto d
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bu) == 0) != 0 {
		goto d
	}
	if c|128 == 195 {
		goto d
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	t = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn1127(m, b+656, b+208, b+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
o:
	u = 4680664430151729152
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	aD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn1168(m, b+656, b+176, b+160)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aG
	if d < 6 {
		goto e
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bv) == 0) != 0 {
		goto e
	}
	if d|128 == 195 {
		goto e
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	x = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	Fn1127(m, b+656, b+144, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aK
p:
	y = 4680664979907543040
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	Fn1168(m, b+656, b+112, b+96)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aQ
	bp = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bp != 1 {
		goto q
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1126(m, b+656, b+32, b+16, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
f:
	m.G0 = b + 752
	return
g:
	a8 = Fn2503(m, C, 7)
	a = m.M
	g = a8
	goto h
i:
	F = D
	goto j
a:
	return
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Y
	goto k
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	goto l
m:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	Fn1126(m, b+656, b+304, b+288, b+272)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto n
d:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	goto o
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	goto p
q:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	Fn1126(m, b+656, b+80, b+64, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, D, E, F, G, H, I, J, K, L, N, f, O, P, Q, R int64
	var S, T, U, g, h, V, W, X, Y, i, j, Z, aa, ab, ac, k int64
	var ad, l, n, ae, af, o, p, ag, ah, ai, aj, q, ak, al, am, an int64
	var ao, ap, aq, r, s, t, ar, as, u, v, at, au, w int64
	var av, b, aw, x, d, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0 int32
	var e, y, z, a1, a2, a3, A, B, a4, C, a5, a6, a7 float64
	c = 0
	av = m.G0
	b = av - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aw + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2048)))
	e = *(*float64)(unsafe.Add(a, uint32(x)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto i
	}
	y = float64(0)
	if base.F64_gt(e, y)|base.F64_lt(e, y) != 1 {
		goto c
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 528
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2501(m, 42, 67560)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	Fn2612(m, b+496, b+336, 109600, 1390040)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	az = Fn2593(m, b+320, 107640, 7)
	a = m.M
	if az != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	aA = Fn2593(m, b+304, 109616, 9)
	a = m.M
	if aA == 0 {
		goto m
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	Fn2612(m, b+448, b+288, 109432, 1390112)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 0
	f = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = z
	if base.I32_wrap_i64(f) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto n
	}
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn2612(m, b+448, b+272, 87824, 1390184)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if aD != 7 {
		goto o
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto p
	}
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
p:
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	Fn2612(m, b+464, b+256, 87808, 1390256)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	g = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_wrap_i64(g) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto d
	}
n:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+520))
	switch aF {
	case 0:
		goto q
	default:
	case 7:
		goto r
	}
s:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn1531(m, b+448, b+128, 87808, b+112, 1390616, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
i:
	if d&255 == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	ax = Fn2487(m, b+352)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto c
a:
	return
m:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn2612(m, b+512, b+96, 109432, 1390688)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+512))
	q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l3))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	if base.I32_wrap_i64(q) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto t
	}
e:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	Fn2612(m, b+512, b+80, 87824, 1390760)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aR != 7 {
		goto u
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto v
	}
u:
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
v:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn2612(m, b+464, b+64, 87808, 1390832)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aq
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_wrap_i64(r) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto e
	}
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+488))
	switch aT {
	case 0:
		goto w
	default:
	case 7:
		goto x
	}
y:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1531(m, b+512, b+16, 87808, b, 1390976, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
q:
	Fn2501(m, 42, 67560)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a3) != 0 {
		goto s
	}
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(h+-1) {
		goto z
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto f
	}
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 0 {
		goto l
	}
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn1531(m, b+448, b+160, 109432, b+144, 1390400, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn2612(m, b+448, b+208, 109432, 1390472)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	if base.I32_wrap_i64(k) == 0 {
		goto k
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1531(m, b+448, b+192, 87808, b+176, 1390544, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
f:
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn2612(m, b+448, b+224, 109432, 1390328)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if aI != 7 {
		goto h
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto h
	}
	goto g
z:
	if h == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	aG = Fn2487(m, b+240)
	a = m.M
	if aG != 0 {
		goto g
	}
	goto f
w:
	Fn2501(m, 42, 67560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aU == 0 {
		goto j
	}
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn1531(m, b+512, b+48, 109432, b+32, 1390904, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, al, b, x, e, y, am, an, ao, z, j, ap, aq, c, A, o int32
	var ar, as, at, B, au, av, aw, n, C, k, ax, ay, d, D, p, az int32
	var aA, aB, E, aC, aD, aE, F, G, aF, aG, H, q, r, l, I, aH int32
	var aI, J, aJ, K, aK, L, N, f, O, aL, aM, aN, P, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, Q, R, s, S, T, aY, t, aZ, a0 int32
	var a1 int32
	var g, U, a2, a3, a4, V, h, W, X, a5, a6, a7, a8, a9, Y, Z int64
	var ba, bb, bc, bd, aa, i, ab, ac, be, bf, bg, bh, bi, bj, bk, ad int64
	var ae, af, bl, bm, ag, ah, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, ai, aj, u, v, by, bz, bA, bB, bC, bD, bE, ak int64
	var bF, bG, bH, bI, bJ float64
	_, _, _, _, _, _ = aE, aG, aH, aP, aR, aT
	w = 0
	al = m.G0
	b = al - 496
	m.G0 = b
	x = -1
	e = w
	y = w
o:
	if x == 1 {
		f = e
		O = y
		goto f
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	am = Fn1360(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = base.F64_convert_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	Fn2612(m, b+456, b+256, 73640, 1069064)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+464))
	switch z {
	case 0:
		goto p
	case 1:
		goto q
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
		goto g
	default:
	}
	if z == 195 {
		goto g
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4665051914793123840
b:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	au = Fn2593(m, b+224, 2584, 9)
	a = m.M
	if au != 0 {
		goto h
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	Z = 4679796915477413888
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	Fn1510(m, b+424, b+208, 1159059753)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn2612(m, b+408, b+192, 73680, 1316744)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = b + 416
	C = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if C == 6 {
		goto i
	}
	if C != 33 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = n
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	k = b + 360
	ax = 0
	ay = m.G0
	d = ay - 48
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, uint32(b+176)))
	p = D + base.I32_trunc_sat_f64_u(bH)
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az == ax {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aA != 0 {
		goto x
	}
w:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
c:
	ac = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	be = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = be
	E = base.I32_wrap_i64(ac)
	if E == 33 {
		goto y
	}
	if E != 6 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
j:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = n
	bh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	aC = Fn2593(m, b+160, 7560, 8)
	a = m.M
	if aC != 0 {
		goto i
	}
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD == 0 {
		goto A
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
e:
	m.G0 = b + 496
	return
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 0 {
		goto C
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto e
k:
	goto B
a:
	aX = int32(m.ExcTag)
	bC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aX == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return
f:
	if O != 0 {
		goto F
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	af = 4679796915477413888
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn1510(m, b+472, b+64, 1159059753)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	Fn2612(m, b+328, b+48, 73680, 1316816)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = base.F64_convert_i32_u(l2)
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aN + l2
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bn
	bJ = *(*float64)(unsafe.Add(a, uint32(P)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn1682(m, b+312, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aQ + -1
	goto k
g:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4642648265865560064
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	j = b + 440
	ap = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(b+240)))
	o = A + base.I32_trunc_sat_f64_u(bF)
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if ar == ap {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if as != 0 {
		goto H
	}
G:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
d:
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	B = base.I32_wrap_i64(X)
	if B == 33 {
		goto I
	}
	if B != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
l:
	m.G0 = c + 48
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4679407688361181184
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4665034322607079424
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4657900691166068736
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4679406588849553408
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4658340495817179136
	goto b
H:
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+at)))
	if h == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2482(m, c+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
J:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto l
I:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bG = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bG))
	goto l
i:
	aE = 0
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	G = F + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = G
	aF = *(*int32)(unsafe.Add(a, _consts[19]))
	if F < aF {
		K = G
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = n
	aG = 0
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if H <= q {
		I = q
		goto K
	}
	r = q
L:
	if r != 0 {
		goto M
	}
	l = 8
N:
	if l < H {
		r = l
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = l
	I = l
K:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
	J = Fn906(m, aI, I*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = J
	if J != 0 {
		goto O
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(D+aB)))
	if i == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ab
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ab
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2482(m, d+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto j
y:
	bf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bg
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	bI = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bI))
	goto j
A:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto e
m:
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	L = aK + K*164 + -164
	N = b + 276
	if N == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	f = n
	O = 0
	goto f
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	K = aJ
	goto m
M:
	l = r << 1
	goto N
P:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	bu = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	aT = 8
	bv = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	Fn2612(m, b+472, b+144, 68208, 1316888)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn2612(m, b+296, b+128, 68008, 1316960)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	by = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	Fn1682(m, b+280, b+112, b+96, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto k
D:
	Q = int32(bC)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 276
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if T == 0 {
		goto n
	}
	if S == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY == S {
		goto Q
	}
	t = 0
R:
	if t != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
		x = t
		e = aZ
		y = R
		goto o
	}
	Fn20(m, s, R)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	t = T
	goto R
C:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto e
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, as, b, D, r, E, at, e, F, h, au, av, c, G, s, aw int32
	var ax, ay, H, az, aA, aB, I, t, aC, aD, aE, J, K, aF, aG, L int32
	var u, v, k, N, aH, aI, O, aJ, P, aK, Q, R, i, S, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, w, T, aY, U int32
	var aZ, V, W, x, l, a0, a1, a2, a3, n, a4, a5, o, X, Y, Z int32
	var f, a6, a7, a8, aa, a9, ba, bb, bc, bd, be, ab, ac, y, ad, ae int32
	var bf, z, bg, bh int32
	var j, bi, bj, af, g, ag, ah, bk, bl, bm, bn, bo, bp, bq, p, br int64
	var bs, bt, bu, bv, bw, ai, aj, q, bx, by, ak, al, am, an, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, A, ao, bO int64
	var bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, ap, aq, B, ar, bY, bZ, b0 float64
	_, _, _, _, _ = aE, aG, aH, aM, aP
	C = 0
	as = m.G0
	b = as - 608
	m.G0 = b
	D = -1
	r = C
	E = C
j:
	if D == 1 {
		i = r
		S = E
		goto e
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	Fn631(m, l0, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = l2 + 8
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F != 33 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = e
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	h = b + 504
	au = 0
	av = m.G0
	c = av - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*float64)(unsafe.Add(a, uint32(b+288)))
	s = G + base.I32_trunc_sat_f64_u(bW)
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if aw == au {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ax != 0 {
		goto m
	}
l:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = af
b:
	ah = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah
	bk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bk
	H = base.I32_wrap_i64(ah)
	if H == 33 {
		goto n
	}
	if H != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
f:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = e
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	az = Fn2593(m, b+272, 7560, 8)
	a = m.M
	aq = base.F64_convert_i32_s(az)
p:
	if base.F64_eq(aq, float64(0)) != 0 {
		d = e
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = e
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	Fn1693(m, b+488, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = base.F64_convert_i32_u(l1)
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aB + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2800)))
	B = *(*float64)(unsafe.Add(a, uint32(I)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = base.I64_extend_i32_u(t) & 255
	if 1 < uint32((t+-1)&255) {
		goto q
	}
	ar = float64(0)
	if base.F64_gt(B, ar)|base.F64_lt(B, ar) == 1 {
		goto g
	}
	d = e
c:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aT != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = b + 608
	return
a:
	be = int32(m.ExcTag)
	bV = int64(m.ExcVals[0])
	m.ExcPending = 0
	if be == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
e:
	if S != 0 {
		goto v
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = i
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn1693(m, b+408, b+160, b+144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aN + -1
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn629(m, b+376, l1, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = i
	goto c
k:
	if F == 6 {
		goto w
	}
	ap = float64(0)
x:
	aq = ap
	goto p
m:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(G+ay)))
	if g == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ag
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ag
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
o:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto f
n:
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bm
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bX = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bX))
	goto f
w:
	ap = float64(1)
	goto x
g:
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn629(m, b+440, l1, b+208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	K = J + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = K
	aF = *(*int32)(unsafe.Add(a, _consts[19]))
	if J < aF {
		P = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = e
	aG = 0
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if L <= u {
		N = u
		goto y
	}
	v = u
z:
	if v != 0 {
		goto A
	}
	k = 8
B:
	if k < L {
		v = k
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = k
	N = k
y:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
	O = Fn906(m, aI, N*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = O
	if O != 0 {
		goto C
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if t&255 == 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = e
	bv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	aC = Fn2487(m, b+224)
	a = m.M
	if aC == 0 {
		d = e
		goto c
	}
	goto g
h:
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = aK + P*164 + -164
	R = b + 308
	if R == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	i = e
	S = 0
	goto e
C:
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	P = aJ
	goto h
A:
	k = v << 1
	goto B
D:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aQ + -1
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	bz = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	Fn629(m, b+376, l1, b+192)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = i
	bB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	Fn2499(m, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	Fn1531(m, b+552, b+112, 88784, b+96, 1262744, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if bD != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	Fn1531(m, b+360, b+80, 87936, b+64, 1262816, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = base.F64_convert_i32_u(l1)
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	T = w + l1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3072)))
	bY = *(*float64)(unsafe.Add(a, uint32(T)+3064))
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	bN = *(*int64)(unsafe.Add(a, uint32(d)))
	U = b + 520
	aZ = 5
	V = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[5]))))
	x = V * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(a0) <= uint32(l) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = l + W
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = 7
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(l)>>4)))) = uint8(a2)
	n = l
G:
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_convert_i32_u(n)
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	o = a5 + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aZ)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	X = n + 16
	Y = 2147483647
	if uint32(X) < uint32(Y) {
		goto H
	}
	Z = Y
I:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+520))
	f = w + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aY)
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a6)
	a7 = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(a7)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bN)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bY
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = bZ
	a8 = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a8)
	aa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	if aa != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	a9 = Fn2581(m, 99912)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	bO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn1456(m, b+328, b+48, 1063808, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
K:
	if bM != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
F:
	a3 = Fn2503(m, W, 7)
	a = m.M
	n = a3
	goto G
H:
	Z = X
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aa)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn1531(m, b+312, b+16, 88816, b, 1262888, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto s
t:
	ab = int32(bV)
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = b + 308
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ae == 0 {
		goto i
	}
	if ad == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if bf == ad {
		goto M
	}
	z = 0
N:
	if z != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(b)+604))
		D = z
		r = bg
		E = ac
		goto j
	}
	Fn20(m, y, ac)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	z = ae
	goto N
}
func Fn643(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32) {
	a := m.M
	var c, H, I, J, K, L, N, O, P, Q, R, f, S, T, U, V int64
	var W, X, Y, Z, aa, j, ab, ac, k, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, l, n, ao, ap, o, aq, ar, as, p, at, au, av int64
	var aw, ax, ay, az, q, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var r int64
	var aL, b, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, s, t, u, v, w, a3, x, y, a4, a5, a6, a7 int32
	var a8 int32
	var a9, ba, bb, bc, bd, z, A, be, d, B, g, C, D, h, E, F float64
	var i, G float64
	c = 0
	aL = m.G0
	b = aL - 624
	m.G0 = b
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
	Fn319(m, b+608, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aN != 0 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l5))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	Fn2612(m, b+592, b+368, 87936, 1273112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	Fn2612(m, b+560, b+352, 88912, 1273184)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	Q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	e = aQ + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2848)))
	if f != 7 {
		goto g
	}
	ba = *(*float64)(unsafe.Add(a, uint32(e)+2840))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto b
	}
g:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aR != 7 {
		goto h
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto b
	}
h:
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	bc = *(*float64)(unsafe.Add(a, uint32(e)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	Fn2612(m, b+528, b+336, 87936, 1273256)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	Fn2612(m, b+512, b+320, 88904, 1273328)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aU != 7 {
		goto d
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
i:
	j = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(j+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
b:
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	be = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = be
	if l == 0 {
		goto k
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	o = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	Fn1139(m, b+496, b+160, b+144, -1554927784)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if aq == 1 {
		s = b + 496
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn1001(m, b+384, b+128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	s = b + 384
l:
	d = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
n:
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(w | u)
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Fn1531(m, b+432, b+112, 32800, b+96, 1273472, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	if base.F64_lt(base.F64_abs(l3), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l3))
r:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(y | 1)
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn634(m, b+480, l1, b+80, b+64, b+48, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if a5 == 0 {
		goto s
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn1531(m, b+464, b+16, 87936, b, 1273544, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
t:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 624
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	goto f
s:
	Fn2501(m, 42, 67560)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2501(m, 42, 67560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn630(m, b+448, l1, b+304, b+288)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto i
e:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = l3
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	aX = *(*int32)(unsafe.Add(a, uint32(b)+616))
	Fn634(m, b+528, l1, b+256, b+240, b+224, b+208)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto u
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn1531(m, b+432, b+192, 87936, b+176, 1273400, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto t
j:
	if j == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	aW = Fn2487(m, b+272)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto e
u:
	Fn2501(m, 42, 67560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto v
	}
	B = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	C = g
x:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
v:
	u = t
	goto n
w:
	C = base.F64_add(g, B)
	goto x
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		v = 0
		goto y
	}
	D = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), D)), l2)
	if base.F64_lt(h, float64(0)) != 0 {
		goto z
	}
	E = h
A:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
y:
	w = v
	goto p
z:
	E = base.F64_add(h, D)
	goto A
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(l3)&9223372036854775807 {
		x = 0
		goto B
	}
	F = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(l3, base.F64_mul(base.F64_trunc(base.F64_mul(l3, float64(2.3283064365386963e-10))), F)), l3)
	if base.F64_lt(i, float64(0)) != 0 {
		goto C
	}
	G = i
D:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
B:
	y = x
	goto r
C:
	G = base.F64_add(i, F)
	goto D
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, J, K, v, L, N, O, P, Q, R, S, T, U, d, V, W int64
	var X, Y, Z, h, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, w int64
	var x, al, am, y, an, ao, ap, z, aq, ar, as, at, au, av, aw, A int64
	var B, ax, ay, az, aA, aB, aC, aD, e, aE, aF, i, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP int64
	var aQ, b, aR, aS, aT, C, aU, aV, aW, aX, aY, aZ, o, p, q, a0 int32
	var a1, a2, a3, a4, j, a5, k, D, a6, a7, a8, a9, ba, bb, bc, E int32
	var bd, be, bf, l, bg, r, s, t int32
	var F, G, bh, f, H, bi, u, bj, bk, bl, g, I, n, bm float64
	c = 0
	aQ = m.G0
	b = aQ - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	Fn2612(m, b+512, b+384, 68296, 1107080)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(v+-1) {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+512))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto f
	}
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn2612(m, b+528, b+224, 68448, 1107296)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	a1 = Fn2593(m, b+208, 84744, 8)
	a = m.M
	if a1 == 0 {
		goto o
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	Fn737(m, b+528, b+192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = y
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l4))) = an
	if y != 1 {
		goto g
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(bk, float64(13)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4680497304384307200
	l = b + 464
h:
	aG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto p
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto i
	}
	if s&2147483519 == 67 {
		goto i
	}
	bm = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bm) != 0) != 0 {
		t = r
		goto q
	}
i:
	t = b
q:
	aM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
c:
	m.G0 = b + 544
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aT + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(C)+1232)))
	bh = *(*float64)(unsafe.Add(a, uint32(C)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	Fn2612(m, b+448, b+352, 68296, 1107152)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	Fn1683(m, b+528, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+528))
	d = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = f
	if 1 < uint64(d+-1) {
		goto r
	}
	H = float64(0)
	if base.F64_gt(f, H)|base.F64_lt(f, H) != 1 {
		goto d
	}
	h = d
	u = f
j:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	aY = Fn2593(m, b+272, 83528, 12)
	a = m.M
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto s
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	o = b + 256
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto k
	}
	if p&2147483519 == 67 {
		goto k
	}
	bj = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bj) != 0) != 0 {
		q = o
		goto t
	}
k:
	q = b + 240
t:
	af = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto c
n:
	if v == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	aS = Fn2487(m, b+368)
	a = m.M
	if aS == 0 {
		goto b
	}
	goto f
d:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Fn2612(m, b+432, b+288, 68296, 1107224)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+432))
	h = Z
	u = bi
	goto j
r:
	if d == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	aW = Fn2487(m, b+304)
	a = m.M
	if aW != 0 {
		h = d
		u = f
		goto j
	}
	goto d
s:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto c
o:
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn2612(m, b+464, b+144, 68448, 1107512)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	a9 = Fn2593(m, b+128, 84792, 7)
	a = m.M
	if a9 != 0 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn2612(m, b+528, b+112, 68448, 1107584)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	bb = Fn2593(m, b+96, 84808, 5)
	a = m.M
	if bb != 0 {
		goto l
	}
	i = 195
	n = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = n
	l = b + 448
	goto h
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	j = Fn2481(m, a4, 72)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = a3 + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn2575(m, j, D, b+176)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(j)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	Fn1623(m, b+464, b+160)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = b + 464
	goto h
l:
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bc + l1
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1248)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	bl = *(*float64)(unsafe.Add(a, uint32(E)+1240))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bl
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	Fn2612(m, b+416, b+80, 84760, 1107656)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	Fn1683(m, b+528, b+64, b+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+528))
	e = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	if 1 < uint64(e+-1) {
		goto u
	}
	I = float64(0)
	if base.F64_gt(g, I)|base.F64_lt(g, I) == 1 {
		i = e
		n = g
		goto e
	}
m:
	i = 195
	n = float64(83528)
	goto e
u:
	if e == 0 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	bf = Fn2487(m, b+32)
	a = m.M
	if bf != 0 {
		i = e
		n = g
		goto e
	}
	goto m
p:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto c
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var e, t, u, f, v, w, x, i, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, h, j, c, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, k, d, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, l int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, n int64
	var aL, b, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, o, a8, a9 int32
	var g, ba, p, q, bb, r, s float64
	_, _ = aN, aY
	e = 0
	aL = m.G0
	b = aL - 720
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	t = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	Fn2612(m, b+656, b+560, 87784, 1194776)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = *(*int64)(unsafe.Add(a, uint32(b)+664))
	aN = base.B2i32(f != 1)
	if f != 1 {
		goto e
	}
	if base.F64_ne(g, float64(5))&base.F64_ne(g, float64(6)) != 0 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	Fn2612(m, b+656, b+544, 87856, 1194848)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	ba = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ba
	i = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(i+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto f
	}
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	Fn2612(m, b+672, b+432, 97288, 1194992)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l7)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	Fn1682(m, b+688, b+416, b+400, b+384)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	Fn197(m, b+656, l2, b+368, b+352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	o = a7 + l2
	a8 = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+912)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(o)+904)) = 4607182418800017408
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 == 0 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
k:
	m.G0 = b + 720
	return
a:
	return
e:
	if f != 1 {
		goto l
	}
	if base.F64_eq(g, float64(4)) != 0 {
		goto b
	}
l:
	if f != 1 {
		goto c
	}
	if base.F64_ne(g, float64(27)) != 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	Fn197(m, b+656, l2, b+336, b+320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	Fn2612(m, b+688, b+304, 68448, 1196504)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	aU = Fn2593(m, b+288, 88264, 4)
	a = m.M
	if aU == 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	Fn2612(m, b+672, b+272, 87856, 1196576)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l7))) = W
c:
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Fn2612(m, b+656, b+256, 87840, 1196648)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	j = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l5))) = j
	if base.I32_wrap_i64(h) != 7 {
		goto m
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto b
	}
m:
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	aY = Fn2579(m, aX+574, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	Fn772(m, b+608, b+240, l2, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	Fn2612(m, b+608, b+128, 87808, 1196720)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+608))
	k = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l5))) = r
	if base.I32_wrap_i64(k) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto b
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	Fn772(m, b+608, b+112, l2, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn2612(m, b+608, b, 87808, 1196792)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+608))
	l = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l5))) = s
	if base.I32_wrap_i64(l) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto d
	}
	goto b
f:
	A = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	Fn2612(m, b+672, b+512, 97272, 1194920)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l7)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	I = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	Fn1689(m, b+688, b+496, b+480, b+464, b+448)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto i
h:
	if i == 0 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	aP = Fn2487(m, b+528)
	a = m.M
	if aP == 0 {
		goto g
	}
	goto f
j:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto k
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var f, o, e, H, I, J, K, L, N, O, P, p, Q, g, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, q, ad, ae, af, ag, r int64
	var ah, ai, aj, ak, al, am, an, s, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, c, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, t int64
	var u, aK, aL, v, w, aM, aN, aO, aP, d, aQ, aR, x, y, z, aS int64
	var aT, aU, aV int64
	var aW, b, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, h, i, j, bg, bh, k, l, n int32
	var bi, A, bj, bk, bl, B, C, bm, bn, D, bo, bp, E, F, bq, G float64
	var br float64
	_ = bb
	f = 0
	aW = m.G0
	b = aW - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aX != 7 {
		goto n
	}
	bi = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto h
	}
n:
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l6)))
	e = 0
i:
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn2612(m, b+608, b+480, 87784, 1235600)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if J != 1 {
		goto o
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(bj, float64(5)) != 0 {
		goto j
	}
o:
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	Fn2612(m, b+656, b+464, 87784, 1235672)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if N != 1 {
		goto p
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(bk, float64(27)) != 0 {
		goto j
	}
p:
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	Fn2612(m, b+608, b+448, 87784, 1235744)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	if p != 1 {
		goto c
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_ne(bl, float64(6)) != 0 {
		goto c
	}
j:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	R = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn2440(m, b+592, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(q+-1) {
		goto q
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+592))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto c
	}
d:
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf == 0 {
		goto r
	}
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	h = b + 64
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto k
	}
	if i&2147483519 == 67 {
		goto k
	}
	bq = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bq) != 0) != 0 {
		j = h
		goto s
	}
k:
	j = b + 48
s:
	aO = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
e:
	m.G0 = b + 672
	return
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh == 0 {
		goto t
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto l
	}
	if l&2147483519 == 67 {
		goto l
	}
	br = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(br) != 0) != 0 {
		n = k
		goto u
	}
l:
	n = b
u:
	aU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto e
a:
	return
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn2612(m, b+608, b+32, 87808, 1236176)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+608))
	x = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l5))) = G
	if base.I32_wrap_i64(x) != 7 {
		e = d
		goto i
	}
	if base.I32_trunc_sat_f64_u(G) != 0 {
		e = d
		goto i
	}
	goto h
c:
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn2612(m, b+608, b+320, 87784, 1235816)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	if r != 1 {
		goto m
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_ne(bm, float64(22)) != 0 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	Fn2612(m, b+640, b+304, 87936, 1235888)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if a6 != 7 {
		d = e
		goto b
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(bn) != 0 {
		d = e
		goto b
	}
m:
	if 1 < uint64(o+-1) {
		goto v
	}
	D = float64(0)
	if base.F64_gt(A, D)|base.F64_lt(A, D) != 1 {
		goto f
	}
g:
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn2612(m, b+608, b+240, 87840, 1236104)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	if e == 6 {
		goto w
	}
	bb = Fn2579(m, aY+136, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
w:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	aA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	Fn778(m, b+560, b+224, l2, b+208, b+192, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(t+-1) {
		goto x
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+560))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
	d = 6
	goto b
q:
	if q == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	a3 = Fn2487(m, b+336)
	a = m.M
	if a3 != 0 {
		goto d
	}
	goto c
f:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn2612(m, b+608, b+272, 87784, 1235960)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao
	if s != 1 {
		goto y
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(bo, float64(5)) != 0 {
		d = e
		goto b
	}
y:
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn2612(m, b+608, b+256, 87784, 1236032)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if ar != 1 {
		goto g
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(bp, float64(27)) != 0 {
		d = e
		goto b
	}
	goto g
v:
	if o == 0 {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	a7 = Fn2487(m, b+288)
	a = m.M
	if a7 != 0 {
		goto g
	}
	goto f
x:
	u = 6
	if t == 0 {
		d = u
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	be = Fn2487(m, b+80)
	a = m.M
	if be == 0 {
		d = u
		goto b
	}
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, R, S, T, U, V, W, X, v, Y, n, Z, aa, ab, ac, o int64
	var ad, ae, k, c, af, ag, ah, ai, aj, ak, al, am, d, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, w, x, aD int64
	var aE, e, aF, aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, y int64
	var aP, b, aQ, aR, z, A, B, aS, aT, aU, p, i, aV, aW, aX, C int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, D, E, a7, a8, F, G, a9 int32
	var ba, bb, bc, bd, be, H, bf int32
	var h, I, q, J, K, r, s, bg, f, bh, g, L, t, N, O, u float64
	var P, Q float64
	_, _, _, _ = aY, aZ, a3, bb
	j = 0
	aP = m.G0
	b = aP - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	R = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	Fn2612(m, b+640, b+464, 88008, 1257416)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if T == 1 {
		z = b + 640
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V
	Fn1001(m, b+608, b+448)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	z = b + 608
i:
	h = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
k:
	if B&10256 == 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	Fn2612(m, b+608, b+432, 87840, 1257488)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+608))
	v = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l6))) = K
	if base.I32_wrap_i64(v) != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto c
	}
l:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	p = aU + 619
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	i = aT
	n = Y
d:
	if base.I32_wrap_i64(n) != 9 {
		goto m
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	Fn1099(m, b+576, b+400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
n:
	r = *(*float64)(unsafe.Add(a, uint32(b)+576))
	o = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = r
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	Fn2612(m, b+576, b+384, 87784, 1257632)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+576))
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if k != 1 {
		goto o
	}
	if base.F64_eq(s, float64(22)) != 0 {
		goto e
	}
	if base.F64_eq(s, float64(24)) != 0 {
		goto f
	}
g:
	if i&1 != 0 {
		goto p
	}
	bb = Fn2579(m, p, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
p:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	Fn870(m, b+576, b+368, l2, b+352, b+336, b+320, b+304)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	aL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn2612(m, b+576, b, 87808, 1259432)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l6))) = Q
	H = 1
	if base.I32_wrap_i64(l) != 7 {
		i = H
		n = l
		goto d
	}
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		i = H
		n = l
		goto d
	}
c:
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf == 0 {
		goto q
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
r:
	m.G0 = b + 656
	return
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		A = 0
		goto s
	}
	I = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), I)), h)
	if base.F64_lt(q, float64(0)) != 0 {
		goto t
	}
	J = q
u:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
s:
	B = A
	goto k
t:
	J = base.F64_add(q, I)
	goto u
m:
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	Fn2612(m, b+576, b+416, 32800, 1257560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto n
h:
	if G&2048 == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn2612(m, b+576, b+192, 87824, 1259360)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn867(m, b+576, l2, b+176, b+160)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		F = 0
		goto w
	}
	O = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), O)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto x
	}
	P = u
y:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
w:
	G = F
	goto h
e:
	if i&1 != 0 {
		goto z
	}
	a3 = Fn2579(m, p, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
z:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn870(m, b+576, b+144, l2, b+128, b+112, b+96, b+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if o == 1 {
		g = r
		goto A
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn1001(m, b+576, b+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = bh
A:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
C:
	if E&2048 == 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn2612(m, b+592, b+48, 87824, 1258712)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	Fn866(m, b+576, l2, b+32, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
f:
	if i&1 != 0 {
		goto D
	}
	aZ = Fn2579(m, p, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
D:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	af = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn870(m, b+576, b+288, l2, b+272, b+256, b+240, b+224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if o == 1 {
		f = r
		goto E
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	Fn1001(m, b+576, b+208)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = bg
E:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
	goto h
o:
	C = base.I32_trunc_sat_f64_u(s)
	aY = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto F
	}
	if C == 22 {
		goto e
	}
F:
	if base.I32_wrap_i64(k) != 1 {
		goto g
	}
	if C != 24 {
		goto g
	}
	goto f
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		D = 0
		goto G
	}
	L = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), L)), g)
	if base.F64_lt(t, float64(0)) != 0 {
		goto H
	}
	N = t
I:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
G:
	E = D
	goto C
H:
	N = base.F64_add(t, L)
	goto I
x:
	P = base.F64_add(u, O)
	goto y
q:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto r
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var fE, h, c, aC, cb, cc, fF, cd, Z, fG, aa, ab, ce, H, cf, cg int32
	var I, aD, fH, aE, aF, fI, ch, n, ac, ci, cj, fJ, y, J, fK, fL int32
	var fM, aG, fN, ck, aH, ad, fO, fP, cl, fQ, fR, fS, fT, cm, cn, aI int32
	var ae, fU, fV, fW, co, fX, z, K, fY, fZ, f0, aJ, f1, cp, aK, af int32
	var f2, f3, cq, f4, f5, f6, f7, o, p, f8, f9, ag, aL, cr, ga, cs int32
	var ct, cu, aM, cv, aN, aO, aP, cw, cx, cy, cz, aQ, aR, aS, cA, cB int32
	var cC, cD, cE, cF, gb, gc, ah, aT, t, cG, cH, cI, cJ, aU, cK, L int32
	var cL, i, cM, aV, aW, b, f, u, gd, ge, d, cN, cO, cP, cQ, cR int32
	var cS, aX, cT, cU, ai, aY, aZ, A, cV, cW, aj, N, ak, O, cX, P int32
	var v, al, a0, a1, cY, a2, cZ, a3, c0, c1, c2, c3, c4, a4, a5, c5 int32
	var a6, c6, c7, c8, a7, a8, c9, a9, da, db, dc, dd, de, df, am, B int32
	var ba, bb, dg, bc, dh, bd, di, dj, dk, dl, dm, be, bf, dn, bg, do int32
	var dp, dq, bh, bi, dr, bj, ds, dt, du, dv, dw, dx, dy, an, dz, Q int32
	var R, dA, S, w, ao, bk, bl, dB, bm, dC, bn, dD, dE, dF, dG, dH int32
	var bo, bp, dI, bq, dJ, dK, dL, br, bs, dM, bt, dN, dO, dP, dQ, dR int32
	var dS, ap, bu, bv, dT, bw, dU, bx, dV, dW, dX, dY, dZ, by, d0, bz int32
	var bA, d1, d2, d3, bB, bC, d4, bD, d5, d6, d7, d8, d9, ea, bE, eb int32
	var ec, ed, ee, bF, ef, e, T, gf, bG, gg, eg, gh, eh, ei, ej, ek int32
	var el, em, en, eo, gi, ep, bH, bI, eq, bJ, bK, gj, aq, bL, gk, gl int32
	var er, es, ar, et, bM, gm, bN, gn, gp, U, eu, q, C, ev, ew, ex int32
	var ey, ez, eA, gq, D, V, gr, gs, gt, bO, gu, eB, bP, as, gv, gw int32
	var eC, gx, gy, gz, gA, eD, eE, bQ, at, gB, gC, gD, eF, gE, E, W int32
	var gF, gG, gH, bR, gI, eG, bS, au, gJ, gK, eH, gL, gM, gN, gO, av int32
	var bT, eI, X, eJ, gP, bU, bV, Y, eK, gQ, eL, bW, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, gR, gS, j, k, r, eV, bX, eW, eX int32
	var gT, aw, gU, ax, s, bY, g, F, gV, x, gW, gX, eY, eZ, gY, e0 float64
	var G, l, e1, e2 float64
	var gZ, g0, g1, e3, g2, g3, e4, bZ, g4, g5, e5, e6, b0, e7, b1, e8 int64
	var e9, ay, fa, fb, fc, g6, g7, g8, fd, b2, g9, ha, fe, ff, b3, fg int64
	var b4, fh, fi, az, fj, fk, fl, hb, hc, hd, he, hf, fm, b5, hg, hh int64
	var fn, fo, b6, fp, b7, fq, fr, aA, fs, ft, fu, hi, hj, hk, fv, b8 int64
	var hl, hm, fw, fx, b9, fy, ca, fz, fA, aB, fB, fC, fD, hn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fL, fQ, fT, fZ, f4, f7, gg, gh, gj, gs, gx, gA, gG, gL, gO
	fE = m.G0
	h = fE - 48
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gT = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = base.I32_trunc_sat_f64_u(gT)
	cb = *(*int32)(unsafe.Add(a, uint32(c+aC)))
	if cb != -1 {
		n = cb
		goto F
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = g0
	cc = h + 16
	aw = float64(0)
	fF = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	gU = *(*float64)(unsafe.Add(a, uint32(cc)))
	Z = cd + base.I32_trunc_sat_f64_u(gU)
	fG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(cd+(fG-aa)+-4)))
	if ab < fF {
		s = aw
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Z)))
	if -1 < ce {
		aF = ce
		goto m
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	H = base.I32_wrap_i64(g1)
	if 83 <= H {
		goto G
	}
	I = 1
f:
	aD = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if -1 < aD {
		goto H
	}
	if ab < aa {
		s = aw
		goto c
	}
	ax = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ab-aa), base.F64_convert_i32_u(I)))
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aE = base.I32_trunc_sat_f64_s(ax)
I:
	if aE < 0 {
		s = aw
		goto c
	}
	aF = aE
m:
	s = base.F64_convert_i32_u(aF)
c:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto o
	}
	ch = base.I32_trunc_sat_f64_s(s)
J:
	n = ch
F:
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ac = n << 1
	ci = ac + 6
	if uint32(ci) < 8193 {
		goto K
	}
	cj = 67
	fJ = m.G0
	y = fJ - 32
	m.G0 = y
	J = ci
p:
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	if fK != 0 {
		goto L
	}
	Fn2505(m)
	a = m.M
	goto p
G:
	if !(85 <= uint32(H)) {
		I = 2
		goto f
	}
	if !(87 <= uint32(H)) {
		I = 4
		goto f
	}
	if H == 90 {
		goto M
	}
	cf = 8
N:
	if H == 89 {
		goto O
	}
	cg = cf
P:
	I = cg
	goto f
M:
	cf = 4
	goto N
O:
	cg = 2
	goto P
n:
	fH = Fn2490(m, ax)
	a = m.M
	aE = fH
	goto I
H:
	if aD*I+aa <= ab {
		aF = aD
		goto m
	}
	s = aw
	goto c
o:
	fI = Fn2490(m, s)
	a = m.M
	ch = fI
	goto J
g:
	if uint32(aC) < 2147483647 {
		goto Q
	}
	p = 2147483647
R:
	bY = base.F64_convert_i32_u(o)
	if e3 == 67 {
		goto S
	}
	f8 = Fn1030(m, l2)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto q
	}
	L = 0
	cL = f8
T:
	if n <= L {
		eW = L
		e1 = bY
		goto U
	}
	if l2 != 0 {
		goto V
	}
	i = 3
W:
	if l2 != 0 {
		goto X
	}
	cM = 36208
Y:
	aV = c + cM
	aW = c + p
	b = L
	f = L
	g = bY
	u = n
Z:
	if e3 != 67 {
		goto aa
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(aW+f<<1)+4)))
	d = gd
ab:
	if 127 < uint32(d) {
		goto ac
	}
	if l2 == 0 {
		goto ad
	}
	if uint32(d+-97) < 26 {
		goto ae
	}
	cN = d
af:
	cP = cN
ag:
	cQ = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g)+b<<(uint(cQ)%32))+4)) = uint16(cP)
	cR = b + cQ
	if cR < b {
		goto ah
	}
	cS = cR
ai:
	j = cS
	k = f
	l = g
	r = u
a:
	eV = k + 1
	if eV < k {
		goto aj
	}
	bX = eV
ak:
	if bX < n {
		b = j
		f = bX
		g = l
		u = r
		goto Z
	}
	eW = j
	e1 = l
U:
	eX = base.I32_trunc_sat_f64_u(e1)
	*(*int32)(unsafe.Add(a, uint32(c+eX))) = eW
	e2 = base.F64_convert_i32_u(eX)
al:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = e2
	m.G0 = h + 48
	return
K:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+13)>>3))+uint32(_consts[60]))))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[5]))))
	aI = cm * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	fU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7])))
	if uint32(fU) <= uint32(ae) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6]))) = ae + cn
	fV = *(*int32)(unsafe.Add(a, _consts[8]))
	fW = 67
	*(*uint8)(unsafe.Add(a, uint32(fV+int32(uint32(ae)>>4)))) = uint8(fW)
	o = ae
	goto g
an:
	o = cl
	goto g
ao:
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = fR
	*(*int32)(unsafe.Add(a, uint32(y))) = J
	g6 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(g6) >> 20)
	fS = *(*int32)(unsafe.Add(a, _consts[63]))
	fT = Fn2475(m, fS, 16784746, y)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = y + 32
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6]))) = ad + ck
	fP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(ad)>>4)))) = uint8(cj)
	cl = ad
	goto r
L:
	fL = 0
	g2 = *(*int64)(unsafe.Add(a, _consts[64]))
	g3 = *(*int64)(unsafe.Add(a, _consts[65]))
	e4 = g2 + g3
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	g4 = *(*int64)(unsafe.Add(a, _consts[67]))
	if g4 < 51 {
		b1 = bZ
		goto aq
	}
	g5 = *(*int64)(unsafe.Add(a, _consts[68]))
	e5 = g5 << 1
	e6 = 134217728
	if e5 < e6 {
		goto ar
	}
	b0 = e6
as:
	if bZ < b0 {
		goto at
	}
	e7 = bZ
au:
	b1 = e7
aq:
	e8 = 134217728
	e9 = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(e9) < uint64(e8) {
		goto av
	}
	ay = 0
aw:
	fa = 1048576
	if uint64(fa) < uint64(ay) {
		goto ax
	}
	fb = fa
ay:
	if uint64(ay) < uint64(b1) {
		goto az
	}
	fc = b1
aA:
	if e4 < fc {
		goto aB
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, e4)
	a = m.M
aB:
	if uint32(J) < 8193 {
		goto aC
	}
	fM = Fn2525(m, J, cj)
	a = m.M
	cl = fM
	goto r
ar:
	b0 = e5
	goto as
at:
	e7 = b0
	goto au
av:
	ay = int64(uint64(e8-e9) >> 2)
	goto aw
ax:
	fb = ay
	goto ay
az:
	fc = fb
	goto aA
aC:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[60]))))
	fN = Fn2523(m, aG)
	a = m.M
	if fN == 0 {
		goto ao
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[5]))))
	aH = aG * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	fO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	if uint32(fO) <= uint32(ad) {
		J = ck
		goto p
	}
	goto ap
am:
	co = 67
	fX = m.G0
	z = fX - 32
	m.G0 = z
	K = cn
s:
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	if fY != 0 {
		goto aD
	}
	Fn2505(m)
	a = m.M
	goto s
aE:
	o = cq
	goto g
aF:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = f5
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	hb = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(hb) >> 20)
	f6 = *(*int32)(unsafe.Add(a, _consts[63]))
	f7 = Fn2475(m, f6, 16784746, z)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = z + 32
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6]))) = af + cp
	f3 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(f3+int32(uint32(af)>>4)))) = uint8(co)
	cq = af
	goto t
aD:
	fZ = 0
	g7 = *(*int64)(unsafe.Add(a, _consts[64]))
	g8 = *(*int64)(unsafe.Add(a, _consts[65]))
	fd = g7 + g8
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	g9 = *(*int64)(unsafe.Add(a, _consts[67]))
	if g9 < 51 {
		b4 = b2
		goto aH
	}
	ha = *(*int64)(unsafe.Add(a, _consts[68]))
	fe = ha << 1
	ff = 134217728
	if fe < ff {
		goto aI
	}
	b3 = ff
aJ:
	if b2 < b3 {
		goto aK
	}
	fg = b2
aL:
	b4 = fg
aH:
	fh = 134217728
	fi = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(fi) < uint64(fh) {
		goto aM
	}
	az = 0
aN:
	fj = 1048576
	if uint64(fj) < uint64(az) {
		goto aO
	}
	fk = fj
aP:
	if uint64(az) < uint64(b4) {
		goto aQ
	}
	fl = b4
aR:
	if fd < fl {
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, fd)
	a = m.M
aS:
	if uint32(K) < 8193 {
		goto aT
	}
	f0 = Fn2525(m, K, co)
	a = m.M
	cq = f0
	goto t
aI:
	b3 = fe
	goto aJ
aK:
	fg = b3
	goto aL
aM:
	az = int64(uint64(fh-fi) >> 2)
	goto aN
aO:
	fk = az
	goto aP
aQ:
	fl = fk
	goto aR
aT:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[60]))))
	f1 = Fn2523(m, aJ)
	a = m.M
	if f1 == 0 {
		goto aF
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[5]))))
	aK = aJ * 12
	af = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[7])))
	if uint32(f2) <= uint32(af) {
		K = cp
		goto s
	}
	goto aG
Q:
	p = aC
	goto R
S:
	if ac < 1 {
		goto u
	}
	ag = ac + p
	aL = p
	cr = 0
aU:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(c+4+aL))))
	cs = cr | ga
	ct = aL + 2
	if ct < ag {
		aL = ct
		cr = cs
		goto aU
	}
	if 127 < cs {
		goto aV
	}
	cu = 2147483647
	if uint32(o) < uint32(cu) {
		goto aW
	}
	aM = cu
aX:
	if l2 == 0 {
		goto aY
	}
	cv = c + 4
	aN = cv + aM
	aO = p
aZ:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(cv+aO))))
	if uint32((aP+-97)&65535) < 26 {
		goto a0
	}
	cw = aP
a1:
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(cw)
	cx = 2
	cy = aO + cx
	if cy < ag {
		aN = aN + cx
		aO = cy
		goto aZ
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c+o))) = n
	e2 = bY
	goto al
q:
	return
aV:
	cD = c + 4
	cE = 2147483647
	if uint32(o) < uint32(cE) {
		goto a2
	}
	cF = cE
a3:
	gb = Fn1030(m, l2)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto q
	}
	ah = p
	aT = cD + cF
a4:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(cD+ah))))
	if 127 < uint32(t) {
		cK = ah
		goto a5
	}
	if l2 == 0 {
		goto a6
	}
	if uint32((t+-97)&65535) < 26 {
		goto a7
	}
	cG = t
a8:
	cI = cG
a9:
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(cI)
	cJ = 2
	aU = ah + cJ
	if aU < ag {
		ah = aU
		aT = aT + cJ
		goto a4
	}
	cK = aU
a5:
	L = (cK - p) >> 1
	cL = gb
	goto T
aW:
	aM = o
	goto aX
aY:
	cz = c + 4
	aQ = cz + aM
	aR = p
ba:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(cz+aR))))
	if uint32((aS+-65)&65535) < 26 {
		goto bb
	}
	cA = aS
bc:
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(cA)
	cB = 2
	cC = aR + cB
	if cC < ag {
		aQ = aQ + cB
		aR = cC
		goto ba
	}
	goto u
a0:
	cw = aP + -32
	goto a1
bb:
	cA = aS | 32
	goto bc
a2:
	cF = o
	goto a3
a6:
	if uint32((t+-65)&65535) < 26 {
		goto bd
	}
	cH = t
be:
	cI = cH
	goto a9
a7:
	cG = t + -32
	goto a8
bd:
	cH = t | 32
	goto be
V:
	i = 2
	goto W
X:
	cM = 35384
	goto Y
aa:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aW+f)+4)))
	d = ge
	goto ab
ac:
	if 1535 < uint32(d) {
		goto bf
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+cL+d<<1))))
	if l2 != 0 {
		goto v
	}
	if d != 931 {
		goto v
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hd
	cT = h + 32
	F = float64(0)
	cU = f + -1
	if cU < 0 {
		x = F
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	gV = *(*float64)(unsafe.Add(a, uint32(h)))
	aY = base.I32_trunc_sat_f64_u(gV)
	aZ = *(*int32)(unsafe.Add(a, uint32(ai+aY)))
	A = ai + 34388
	cV = 2147483647
	if uint32(aY) < uint32(cV) {
		goto bg
	}
	cW = cV
bh:
	aj = ai + cW
	N = cU
bi:
	ak = N + -1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(aj+N<<1)+4)))
	if N != 0 {
		goto bj
	}
	P = ak
	v = O
h:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = al
	a0 = al
	a1 = al
	cY = al
bk:
	a2 = a0 + 1
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(A+a0))))
	a3 = int32(int64(cZ&127<<(uint(a1)%32)) | int64(cY))
	if cZ < 0 {
		a0 = a2
		a1 = a1 + 7
		cY = a3
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = a2
	if a3 < 1 {
		goto w
	}
	c0 = 0
	c1 = a2
	c2 = c0
	c3 = c0
bl:
	c4 = 0
	a4 = c1
	a5 = c4
	c5 = c4
bm:
	a6 = a4 + 1
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(A+a4))))
	c7 = int32(int64(c6&127<<(uint(a5)%32)) | int64(c5))
	if c6 < 0 {
		a4 = a6
		a5 = a5 + 7
		c5 = c7
		goto bm
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = a6
	a7 = a6
	a8 = c8
	c9 = c8
bn:
	a9 = a7 + 1
	da = int32(*(*int8)(unsafe.Add(a, uint32(A+a7))))
	db = int32(int64(da&127<<(uint(a8)%32)) | int64(c9))
	if da < 0 {
		a7 = a9
		a8 = a8 + 7
		c9 = db
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = a9
	dc = c7 + c3
	if v < dc {
		goto w
	}
	dd = db + dc
	if v <= dd {
		goto bo
	}
	de = 1
	df = c2 + de
	if df != a3 {
		c1 = a9
		c2 = df
		c3 = dd + de
		goto bl
	}
w:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = am
	B = ai + 34028
	ba = am
	bb = am
	dg = am
bp:
	bc = ba + 1
	dh = int32(*(*int8)(unsafe.Add(a, uint32(B+ba))))
	bd = int32(int64(dh&127<<(uint(bb)%32)) | int64(dg))
	if dh < 0 {
		ba = bc
		bb = bb + 7
		dg = bd
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = bc
	if bd < 1 {
		x = F
		goto b
	}
	di = 0
	dj = bc
	dk = di
	dl = di
bq:
	dm = 0
	be = dj
	bf = dm
	dn = dm
br:
	bg = be + 1
	do = int32(*(*int8)(unsafe.Add(a, uint32(B+be))))
	dp = int32(int64(do&127<<(uint(bf)%32)) | int64(dn))
	if do < 0 {
		be = bg
		bf = bf + 7
		dn = dp
		goto br
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bg
	bh = bg
	bi = dq
	dr = dq
bs:
	bj = bh + 1
	ds = int32(*(*int8)(unsafe.Add(a, uint32(B+bh))))
	dt = int32(int64(ds&127<<(uint(bi)%32)) | int64(dr))
	if ds < 0 {
		bh = bj
		bi = bi + 7
		dr = dt
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = bj
	du = dp + dl
	if v < du {
		x = F
		goto b
	}
	dv = dt + du
	if v <= dv {
		goto bt
	}
	dw = 1
	dx = dk + dw
	if dx != bd {
		dj = bj
		dk = dx
		dl = dv + dw
		goto bq
	}
	x = F
b:
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(cT))) = x
	gW = *(*float64)(unsafe.Add(a, uint32(h)+32))
	if base.F64_ne(gW, float64(0)) != 0 {
		eb = 962
		goto bu
	}
v:
	if aX != 0 {
		goto bv
	}
	bE = 1114112
bw:
	if 1535 < uint32(bE) {
		eu = d
		q = f
		C = bE
		goto x
	}
	eb = aX
bu:
	ec = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g)+b<<(uint(ec)%32))+4)) = uint16(eb)
	ed = b + ec
	if ed < b {
		goto bx
	}
	ee = ed
by:
	j = ee
	k = f
	l = g
	r = u
	goto a
ad:
	if uint32(d+-65) < 26 {
		goto bz
	}
	cO = d
bA:
	cP = cO
	goto ag
ae:
	cN = d + -32
	goto af
bz:
	cO = d | 32
	goto bA
ah:
	cS = 2147483647
	goto ai
bB:
	eU = c + base.I32_trunc_sat_f64_u(g) + b<<1
	gR = C&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(eU)+6)) = uint16(gR)
	gS = int32(uint32(C+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(eU)+4)) = uint16(gS)
	j = b + 2
	k = q
	l = g
	r = u
	goto a
y:
	eR = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g)+b<<(uint(eR)%32))+4)) = uint16(eP)
	eS = b + eR
	if eS < b {
		goto bC
	}
	eT = eS
bD:
	j = eT
	k = eQ
	l = g
	r = u
	goto a
x:
	if C < 1114112 {
		goto bE
	}
	ev = n + (q ^ -1)
	ew = b + 3
	if u < ev+ew {
		goto bF
	}
	G = g
	X = u
	eJ = b << 1
bG:
	gP = *(*int32)(unsafe.Add(a, uint32(aV)))
	bU = gP >> 2
	if bU < 1 {
		goto i
	}
	bV = aV + 4
	Y = aV + 8 + bU<<1
	eK = bU
bH:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	if eu != gQ {
		goto bI
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(Y+-4))))
	if eL == 0 {
		goto i
	}
	bW = c + base.I32_trunc_sat_f64_u(G) + eJ + 4
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(eL)
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(Y+-2))))
	if eM != 0 {
		goto bJ
	}
	j = 1 + b
	k = q
	l = G
	r = X
	goto a
bf:
	bF = f + 1
	if bF < n {
		goto bK
	}
	e = d
	T = f
j:
	if e&-2048 != 55296 {
		goto bL
	}
	eP = e
	eQ = T
	goto y
bg:
	cW = aY
	goto bh
bM:
	x = F
	goto b
bj:
	if O&64512 != 56320 {
		P = ak
		v = O
		goto h
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aj+ak<<1)+4)))
	if cX&64512 != 55296 {
		P = ak
		v = O
		goto h
	}
	P = N + -2
	v = O + cX<<10 + -56613888
	goto h
bo:
	if 0 <= P {
		N = P
		goto bi
	}
	goto bM
bt:
	dy = f + 1
	if aZ <= dy {
		goto d
	}
	an = dy
bN:
	dz = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(aj+an<<(uint(dz)%32))+4)))
	R = an + dz
	if R < aZ {
		goto bO
	}
	S = R
	w = Q
k:
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = ao
	bk = ao
	bl = ao
	dB = ao
bP:
	bm = bk + 1
	dC = int32(*(*int8)(unsafe.Add(a, uint32(A+bk))))
	bn = int32(int64(dC&127<<(uint(bl)%32)) | int64(dB))
	if dC < 0 {
		bk = bm
		bl = bl + 7
		dB = bn
		goto bP
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = bm
	if bn < 1 {
		goto z
	}
	dD = 0
	dE = bm
	dF = dD
	dG = dD
bQ:
	dH = 0
	bo = dE
	bp = dH
	dI = dH
bR:
	bq = bo + 1
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(A+bo))))
	dK = int32(int64(dJ&127<<(uint(bp)%32)) | int64(dI))
	if dJ < 0 {
		bo = bq
		bp = bp + 7
		dI = dK
		goto bR
	}
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bq
	br = bq
	bs = dL
	dM = dL
bS:
	bt = br + 1
	dN = int32(*(*int8)(unsafe.Add(a, uint32(A+br))))
	dO = int32(int64(dN&127<<(uint(bs)%32)) | int64(dM))
	if dN < 0 {
		br = bt
		bs = bs + 7
		dM = dO
		goto bS
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = bt
	dP = dK + dG
	if w < dP {
		goto z
	}
	dQ = dO + dP
	if w <= dQ {
		goto bT
	}
	dR = 1
	dS = dF + dR
	if dS != bn {
		dE = bt
		dF = dS
		dG = dQ + dR
		goto bQ
	}
z:
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = ap
	bu = ap
	bv = ap
	dT = ap
bU:
	bw = bu + 1
	dU = int32(*(*int8)(unsafe.Add(a, uint32(B+bu))))
	bx = int32(int64(dU&127<<(uint(bv)%32)) | int64(dT))
	if dU < 0 {
		bu = bw
		bv = bv + 7
		dT = bx
		goto bU
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = bw
	if bx < 1 {
		goto d
	}
	dV = 0
	dW = bw
	dX = dV
	dY = dV
bV:
	dZ = 0
	by = dW
	d0 = dZ
	bz = dZ
bW:
	bA = by + 1
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(B+by))))
	d2 = int32(int64(d1&127<<(uint(bz)%32)) | int64(d0))
	if d1 < 0 {
		by = bA
		d0 = d2
		bz = bz + 7
		goto bW
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bA
	bB = bA
	bC = d3
	d4 = d3
bX:
	bD = bB + 1
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(B+bB))))
	d6 = int32(int64(d5&127<<(uint(bC)%32)) | int64(d4))
	if d5 < 0 {
		bB = bD
		bC = bC + 7
		d4 = d6
		goto bX
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = bD
	d7 = d2 + dY
	if w < d7 {
		goto d
	}
	d8 = d6 + d7
	if w <= d8 {
		x = F
		goto b
	}
	d9 = 1
	ea = dX + d9
	if ea != bx {
		dW = bD
		dX = ea
		dY = d8 + d9
		goto bV
	}
d:
	x = float64(1)
	goto b
bO:
	if Q&64512 != 55296 {
		S = R
		w = Q
		goto k
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(aj+R<<1)+4)))
	if dA&64512 != 56320 {
		S = R
		w = Q
		goto k
	}
	S = an + 2
	w = Q<<10 + dA + -56613888
	goto k
bT:
	if S < aZ {
		an = S
		goto bN
	}
	goto d
bv:
	bE = aX
	goto bw
bx:
	ee = 2147483647
	goto by
bK:
	if d&64512 != 55296 {
		e = d
		T = f
		goto j
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aW+bF<<1)+4)))
	if ef&64512 != 56320 {
		e = d
		T = f
		goto j
	}
	e = d<<10 + ef + -56613888
	T = bF
	goto j
bL:
	gf = m.G0
	bG = gf - 16
	m.G0 = bG
	Fn1027(m, bG, i)
	a = m.M
	gg = base.B2i32(i == 2)
	if i == 2 {
		goto bY
	}
	eg = 17000080
bZ:
	gh = base.B2i32(i == 1)
	if i == 1 {
		goto b0
	}
	eh = eg
b1:
	if i != 0 {
		goto b2
	}
	ei = 17000032
b3:
	gX = *(*float64)(unsafe.Add(a, uint32(ei)))
	ej = base.I32_trunc_sat_f64_u(gX)
	if i == 2 {
		goto b4
	}
	ek = 17000928
b5:
	if i == 1 {
		goto b6
	}
	el = ek
b7:
	if i != 0 {
		goto b8
	}
	em = 17000916
b9:
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = en + -1
	if eo < 1 {
		goto ca
	}
	gi = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = gi
	bI = eo
cb:
	eq = 1
	bJ = int32(uint32(bI+bH+eq) >> (uint(eq) % 32))
	bK = *(*int32)(unsafe.Add(a, uint32(ep+ej+bJ<<4)))
	gj = base.B2i32(e < bK)
	if e < bK {
		goto cc
	}
	aq = bJ
cd:
	if e < bK {
		goto ce
	}
	bL = bI
cf:
	if aq < bL {
		bH = aq
		bI = bL
		goto cb
	}
	er = aq << 4
	es = ep
cg:
	ar = es + ej + er
	et = *(*int32)(unsafe.Add(a, uint32(ar)))
	if e < et {
		U = e
		goto e
	}
	bM = e - et
	eY = base.F64_convert_i32_s(bM)
	gm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eZ = base.F64_convert_i32_s(bN)
	if bM < 1 {
		goto A
	}
	if bN < 1 {
		goto A
	}
	gn = base.I32_rem_u_s(bM, bN)
	e0 = base.F64_convert_i32_u(gn)
ch:
	if base.F64_ne(e0, float64(0)) != 0 {
		U = e
		goto e
	}
	if base.F64_ge(base.F64_div(eY, eZ), base.F64_convert_i32_s(gm)) != 0 {
		U = e
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	U = gp + e
e:
	m.G0 = bG + 16
	eu = e
	q = T
	C = U
	goto x
bY:
	eg = 17000064
	goto bZ
b0:
	eh = 17000048
	goto b1
b2:
	ei = eh
	goto b3
ca:
	if en == 0 {
		U = e
		goto e
	}
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	er = gk
	es = gl
	goto cg
b4:
	ek = 17000924
	goto b5
b6:
	el = 17000920
	goto b7
b8:
	em = el
	goto b9
cc:
	aq = bH
	goto cd
ce:
	bL = bJ + -1
	goto cf
A:
	gY = Fn2648(m, eY, eZ)
	a = m.M
	e0 = gY
	goto ch
bE:
	if 65536 <= C {
		goto bB
	}
	eP = C
	eQ = q
	goto y
bF:
	ex = ev*3 + ew
	ey = ex << 1
	ez = ey + 6
	if uint32(ez) < 8193 {
		goto ci
	}
	eA = 67
	gq = m.G0
	D = gq - 32
	m.G0 = D
	V = ez
B:
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	if gr != 0 {
		goto cj
	}
	Fn2505(m)
	a = m.M
	goto B
l:
	bT = b << 1
	if bT == 0 {
		goto ck
	}
	eI = 4
	base.MemoryCopy(m, c+av+eI, c+base.I32_trunc_sat_f64_u(g)+eI, bT)
ck:
	G = base.F64_convert_i32_u(av)
	X = ex
	eJ = bT
	goto bG
ci:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ey+13)>>3))+uint32(_consts[60]))))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(eD<<1)+uint32(_consts[5]))))
	bQ = eD * 12
	at = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6])))
	gB = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[7])))
	if uint32(gB) <= uint32(at) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6]))) = at + eE
	gC = *(*int32)(unsafe.Add(a, _consts[8]))
	gD = 67
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(at)>>4)))) = uint8(gD)
	av = at
	goto l
cm:
	av = eC
	goto l
cn:
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = gy
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	hi = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(hi) >> 20)
	gz = *(*int32)(unsafe.Add(a, _consts[63]))
	gA = Fn2475(m, gz, 16784746, D)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = D + 32
	goto cm
co:
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[6]))) = as + eB
	gw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(gw+int32(uint32(as)>>4)))) = uint8(eA)
	eC = as
	goto C
cj:
	gs = 0
	he = *(*int64)(unsafe.Add(a, _consts[64]))
	hf = *(*int64)(unsafe.Add(a, _consts[65]))
	fm = he + hf
	b5 = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	hg = *(*int64)(unsafe.Add(a, _consts[67]))
	if hg < 51 {
		b7 = b5
		goto cp
	}
	hh = *(*int64)(unsafe.Add(a, _consts[68]))
	fn = hh << 1
	fo = 134217728
	if fn < fo {
		goto cq
	}
	b6 = fo
cr:
	if b5 < b6 {
		goto cs
	}
	fp = b5
ct:
	b7 = fp
cp:
	fq = 134217728
	fr = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(fr) < uint64(fq) {
		goto cu
	}
	aA = 0
cv:
	fs = 1048576
	if uint64(fs) < uint64(aA) {
		goto cw
	}
	ft = fs
cx:
	if uint64(aA) < uint64(b7) {
		goto cy
	}
	fu = b7
cz:
	if fm < fu {
		goto cA
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, fm)
	a = m.M
cA:
	if uint32(V) < 8193 {
		goto cB
	}
	gt = Fn2525(m, V, eA)
	a = m.M
	eC = gt
	goto C
cq:
	b6 = fn
	goto cr
cs:
	fp = b6
	goto ct
cu:
	aA = int64(uint64(fq-fr) >> 2)
	goto cv
cw:
	ft = aA
	goto cx
cy:
	fu = ft
	goto cz
cB:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[60]))))
	gu = Fn2523(m, bO)
	a = m.M
	if gu == 0 {
		goto cn
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[5]))))
	bP = bO * 12
	as = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[6])))
	gv = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[7])))
	if uint32(gv) <= uint32(as) {
		V = eB
		goto B
	}
	goto co
cl:
	eF = 67
	gE = m.G0
	E = gE - 32
	m.G0 = E
	W = eE
D:
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	if gF != 0 {
		goto cC
	}
	Fn2505(m)
	a = m.M
	goto D
cD:
	av = eH
	goto l
cE:
	gL = 0
	gM = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = gM
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	hn = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(hn) >> 20)
	gN = *(*int32)(unsafe.Add(a, _consts[63]))
	gO = Fn2475(m, gN, 16784746, E)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = E + 32
	goto cD
cF:
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[6]))) = au + eG
	gK = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(gK+int32(uint32(au)>>4)))) = uint8(eF)
	eH = au
	goto E
cC:
	gG = 0
	hj = *(*int64)(unsafe.Add(a, _consts[64]))
	hk = *(*int64)(unsafe.Add(a, _consts[65]))
	fv = hj + hk
	b8 = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	hl = *(*int64)(unsafe.Add(a, _consts[67]))
	if hl < 51 {
		ca = b8
		goto cG
	}
	hm = *(*int64)(unsafe.Add(a, _consts[68]))
	fw = hm << 1
	fx = 134217728
	if fw < fx {
		goto cH
	}
	b9 = fx
cI:
	if b8 < b9 {
		goto cJ
	}
	fy = b8
cK:
	ca = fy
cG:
	fz = 134217728
	fA = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(fA) < uint64(fz) {
		goto cL
	}
	aB = 0
cM:
	fB = 1048576
	if uint64(fB) < uint64(aB) {
		goto cN
	}
	fC = fB
cO:
	if uint64(aB) < uint64(ca) {
		goto cP
	}
	fD = ca
cQ:
	if fv < fD {
		goto cR
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, fv)
	a = m.M
cR:
	if uint32(W) < 8193 {
		goto cS
	}
	gH = Fn2525(m, W, eF)
	a = m.M
	eH = gH
	goto E
cH:
	b9 = fw
	goto cI
cJ:
	fy = b9
	goto cK
cL:
	aB = int64(uint64(fz-fA) >> 2)
	goto cM
cN:
	fC = aB
	goto cO
cP:
	fD = fC
	goto cQ
cS:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[60]))))
	gI = Fn2523(m, bR)
	a = m.M
	if gI == 0 {
		goto cE
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[5]))))
	bS = bR * 12
	au = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[6])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[7])))
	if uint32(gJ) <= uint32(au) {
		W = eG
		goto D
	}
	goto cF
i:
	j = 0 + b
	k = q
	l = G
	r = X
	goto a
bI:
	eO = eK + -1
	if eO != 0 {
		bV = bV + 2
		Y = Y + 6
		eK = eO
		goto bH
	}
	goto i
bJ:
	*(*uint16)(unsafe.Add(a, uint32(bW)+2)) = uint16(eM)
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if eN == 0 {
		j = 2 + b
		k = q
		l = G
		r = X
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(bW)+4)) = uint16(eN)
	j = 3 + b
	k = q
	l = G
	r = X
	goto a
bC:
	eT = 2147483647
	goto bD
aj:
	bX = 2147483647
	goto ak
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cC = Fn2503(m, aP, 67)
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
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	if cS != 0 {
		goto H
	}
	Fn2505(m)
	a = m.M
	goto m
s:
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dr) != 0 {
		goto f
	}
	Fn2501(m, 42, 39840)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 39840)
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
	Fn982(m, b+336, b+256)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto u
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO+13)>>3))+uint32(_consts[60]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[5]))))
	V = aQ * 12
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	if !(uint32(cD) <= uint32(x)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6]))) = x + aR
		cE = *(*int32)(unsafe.Add(a, _consts[8]))
		cF = 67
		*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(x)>>4)))) = uint8(cF)
		g = x
		goto h
	}
	cG = Fn2503(m, aR, 67)
	a = m.M
	g = cG
	goto h
z:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	Fn982(m, b+336, b+240)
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
	cP = Fn2490(m, N)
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
	cQ = Fn2490(m, d)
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
	aJ = 4675729272210456576
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	Fn1167(m, b+304, b+176, b+160)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4675731471233712128
	if aK&4294967167 == 67 {
		goto W
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Fn982(m, b+336, b+144)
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
	Fn1167(m, b+336, b+128, b+112)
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
	Fn982(m, b+336, b+96)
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
	Fn982(m, b+320, b+80)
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
	Fn1167(m, b+288, b+64, b+48)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	cq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4675732570745339904
	if aM&4294967167 == 67 {
		goto Z
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn982(m, b+320, b+32)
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
	Fn1167(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 352
	return
G:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7+13)>>3))+uint32(_consts[60]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[5]))))
	ai = bc * 12
	G = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	if uint32(c2) <= uint32(G) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6]))) = G + bd
	c3 = *(*int32)(unsafe.Add(a, _consts[8]))
	c4 = 195
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(G)>>4)))) = uint8(c4)
	r = G
	goto d
ab:
	r = bb
	goto d
ac:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cZ
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	bV = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bV) >> 20)
	c0 = *(*int32)(unsafe.Add(a, _consts[63]))
	c1 = Fn2475(m, c0, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6]))) = F + ba
	cX = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(F)>>4)))) = uint8(a9)
	bb = F
	goto n
H:
	cT = 0
	bR = *(*int64)(unsafe.Add(a, _consts[64]))
	bS = *(*int64)(unsafe.Add(a, _consts[65]))
	aq = bR + bS
	O = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	bT = *(*int64)(unsafe.Add(a, _consts[67]))
	if bT < 51 {
		Q = O
		goto ae
	}
	bU = *(*int64)(unsafe.Add(a, _consts[68]))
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
	av = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, aq)
	a = m.M
ap:
	if uint32(p) < 8193 {
		goto aq
	}
	cU = Fn2525(m, p, a9)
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
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[60]))))
	cV = Fn2523(m, ag)
	a = m.M
	if cV == 0 {
		goto ac
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[5]))))
	ah = ag * 12
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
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
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c6 != 0 {
		goto ar
	}
	Fn2505(m)
	a = m.M
	goto o
as:
	r = bg
	goto d
at:
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = dd
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	b0 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(b0) >> 20)
	de = *(*int32)(unsafe.Add(a, _consts[63]))
	df = Fn2475(m, de, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6]))) = H + bf
	db = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(H)>>4)))) = uint8(be)
	bg = H
	goto p
ar:
	c7 = 0
	bW = *(*int64)(unsafe.Add(a, _consts[64]))
	bX = *(*int64)(unsafe.Add(a, _consts[65]))
	az = bW + bX
	R = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	bY = *(*int64)(unsafe.Add(a, _consts[67]))
	if bY < 51 {
		T = R
		goto av
	}
	bZ = *(*int64)(unsafe.Add(a, _consts[68]))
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
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, az)
	a = m.M
aG:
	if uint32(q) < 8193 {
		goto aH
	}
	c8 = Fn2525(m, q, be)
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[60]))))
	c9 = Fn2523(m, aj)
	a = m.M
	if c9 == 0 {
		goto at
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[5]))))
	ak = aj * 12
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	da = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	if uint32(da) <= uint32(H) {
		q = bf
		goto o
	}
	goto au
N:
	Fn2501(m, 42, 39904)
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
	Fn1063(m, b+336, b+208, b+192)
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
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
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
		bu = 39976
		goto aO
	}
	j = am
	K = 0
aP:
	bo = c + K
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(c+j)+4)) = uint8(dj)
	bp = j + 1
	if bp < j {
		goto aQ
	}
	bq = bp
aR:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[72]))))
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
	bu = K + 39978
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
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	V = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	Fn1121(m, b+512, b+416, b+400)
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
	Fn1682(m, b+528, b+384, b+368, b+352)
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
	K = Fn2607(m, b+144, b+128)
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
	Fn1139(m, b+528, b+112, b+96, -1308455042)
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
	Fn1693(m, b+528, b+80, b+64)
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
	Fn2501(m, 42, 192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2501(m, 42, 152)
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
	H = Fn2607(m, b+304, b+288)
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
	Fn1139(m, b+496, b+272, b+256, 1769632442)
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
	Fn1693(m, b+528, b+240, b+224)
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
	Fn1564(m, l0, b+336, b+320)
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
	Fn1139(m, b+496, b+208, b+192, -1308455042)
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
	Fn1693(m, b+528, b+176, b+160)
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
	Fn2501(m, 42, 192)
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
	Fn1139(m, b+528, b+48, b+32, 1769632442)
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
	Fn1693(m, b+528, b+16, b)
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
func Fn1131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, aa, h, q, x, e, y, ab, ac, z, A, ad, ae, r, B int64
	var l, af, ag, ah, ai, aj, C, ak, al, s, am, an, ao, ap, aq, n int64
	var i, ar, as, D, at, au, av, aw, E, ax, ay, az, aA, aB, aC, F int64
	var aD, aE, t, G, H, aF int64
	var aG, b, f, g, aH, aI, aJ, I, aK, aL, aM, J, aN, K, u, aO int32
	var aP, L, N, aQ, aR, aS, O, o, c, aT, aU, aV, P, aW, aX, aY int32
	var Q, R, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, p, v, S, T, ba, bb, U, V, w, W, X, bc, j, Y float64
	var bd, be, Z, bf float64
	k = 0
	aG = m.G0
	b = aG - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = f + base.I32_trunc_sat_f64_u(a8)
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aH) < 2 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aI) < 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+aJ)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto s
	}
	v = base.F64_reinterpret_i64(d)
	q = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aL != 0 {
		goto u
	}
t:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
c:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	z = 4675441200163979264
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn1271(m, b+336, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	B = r & 4294967295
	if B != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto g
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if l == 0 {
		goto h
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	K = base.I32_trunc_sat_f64_u(T)
	if l != 7 {
		goto v
	}
	if K == 0 {
		goto h
	}
v:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	u = base.I32_wrap_i64(l)
	if u == 7 {
		L = K
		goto i
	}
	if u != 33 {
		goto w
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn1131(m, b+304, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = ah
	U = ba
x:
	if base.I32_wrap_i64(s) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
k:
	m.G0 = b + 352
	return
y:
	Fn2501(m, 42, 45896)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 5720)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2501(m, 42, 45832)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2501(m, 42, 45760)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 5720)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 7248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if d&4398046511104 == 0 {
		goto A
	}
	I = b + 336
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	p = a9
	h = aa
B:
	if h == 0 {
		goto b
	}
	if h != 7 {
		v = p
		q = h
		goto f
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto b
	}
	v = p
	q = h
	goto f
A:
	p = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto B
u:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+aM)))
	if e == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		J = b + 336
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
g:
	if B != 6 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn1682(m, b+336, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	O = base.I32_wrap_i64(n)
	if O < 6 {
		goto m
	}
	if O&-129 == 67 {
		goto m
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = base.I32_trunc_sat_f64_u(w)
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
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	if c == 7 {
		P = o
		goto n
	}
	if c != 33 {
		goto C
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn1245(m, b+336, b+128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(D+-1) {
		goto D
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+336))
	X = float64(0)
	j = base.F64_convert_i32_u(base.F64_gt(W, X) | base.F64_lt(W, X) ^ 1)
e:
	Y = float64(0)
	if base.F64_gt(j, Y)|base.F64_lt(j, Y) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	goto k
j:
	Fn1412(m, l0, u)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto k
i:
	N = f + L
	al = int64(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	s = al
	U = base.F64_convert_i32_s(aQ)
	goto x
w:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn1129(m, b+336, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	if base.I32_wrap_i64(C) != 7 {
		goto j
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+320))
	L = base.I32_trunc_sat_f64_u(bb)
	goto i
o:
	if i != 7 {
		goto E
	}
	if o == 0 {
		goto l
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = w
	if c == 7 {
		Q = o
		goto q
	}
	if c != 33 {
		goto F
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn1131(m, b+304, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+304))
	t = aA
	Z = bd
G:
	if base.I32_wrap_i64(t) == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
H:
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	Fn1082(m, b+320, b+48, b+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_eq(bf, float64(0)) != 0 {
		goto y
	}
	goto p
d:
	if i == 0 {
		goto l
	}
	goto o
n:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+P)+4)))
	j = base.F64_convert_i32_u(aW & 1)
	goto e
C:
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn1129(m, b+320, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	if base.I32_wrap_i64(E) != 7 {
		goto p
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = base.I32_trunc_sat_f64_u(bc)
	goto n
D:
	if base.B2i32(D == 0) != 0 {
		j = base.F64_convert_i32_u(int32(1))
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	aU = Fn2487(m, b+112)
	a = m.M
	j = base.F64_convert_i32_u(base.B2i32(aU == 0))
	goto e
r:
	Fn1412(m, b+224, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto H
q:
	R = f + Q
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	t = aE
	Z = base.F64_convert_i32_s(aZ)
	goto G
F:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn1129(m, b+336, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	if base.I32_wrap_i64(F) != 7 {
		goto r
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Q = base.I32_trunc_sat_f64_u(be)
	goto q
}
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, R, h, o, t, e, u, S, T, v, w, U, V, p, x int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, y, ah, ai, i, aj int64
	var ak, z, al, am, an, ao, A, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, B, az, aA, q, C, D, aB, aC int64
	var aD, b, j, g, aE, aF, aG, E, aH, aI, aJ, F, aK, aL, aM, aN int32
	var aO, aP, l, c, aQ, aR, aS, G, aT, aU, aV, H, I, aW, aX, aY int32
	var aZ, a0 int32
	var a1, a2, n, r, J, K, L, s, N, O, a3, k, P, a4, a5, Q float64
	var a6 float64
	f = 0
	aD = m.G0
	b = aD - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = j + base.I32_trunc_sat_f64_u(a1)
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aE) < 2 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aF) < 2 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+aG)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	r = base.F64_reinterpret_i64(d)
	o = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = r
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aI != 0 {
		goto r
	}
q:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	v = 4675455493815140352
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn1271(m, b+384, b+240, b+224)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = *(*int64)(unsafe.Add(a, uint32(b)+392))
	x = p & 4294967295
	if x != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1161(m, l0, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	m.G0 = b + 400
	return
s:
	Fn2501(m, 42, 46064)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 5720)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	s = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = base.I32_trunc_sat_f64_u(s)
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	c = base.I32_wrap_i64(i)
	if c&-129 == 67 {
		goto e
	}
	if c < 6 {
		goto e
	}
	if base.B2i32(c == 7)&base.B2i32(l == 0) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = s
	if c == 7 {
		G = l
		goto k
	}
	if c != 33 {
		goto t
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn1245(m, b+384, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(z+-1) {
		goto u
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+384))
	O = float64(0)
	k = base.F64_convert_i32_u(base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1)
f:
	P = float64(0)
	if base.F64_gt(k, P)|base.F64_lt(k, P) != 1 {
		goto l
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
v:
	if i != 7 {
		goto w
	}
	if l == 0 {
		goto i
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	if c == 7 {
		H = l
		goto m
	}
	if c != 33 {
		goto x
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1131(m, b+352, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = aw
	Q = a4
y:
	if base.I32_wrap_i64(q) == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Q
z:
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1082(m, b+384, b+48, b+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(a6, float64(0)) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
A:
	Fn2501(m, 42, 45992)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 7248)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if d&4398046511104 == 0 {
		goto B
	}
	E = b + 384
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = a2
	h = R
C:
	if h == 0 {
		goto b
	}
	if h != 7 {
		r = n
		o = h
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto b
	}
	r = n
	o = h
	goto g
B:
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto C
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aJ)))
	if e == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		F = b + 384
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
h:
	if x != 6 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn1689(m, b+304, b+208, b+192, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(y+-1) {
		goto D
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+304))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto j
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
D:
	if y == 0 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aN = Fn2487(m, b+144)
	a = m.M
	if aN != 0 {
		goto j
	}
	goto o
e:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	if i == 0 {
		goto i
	}
	goto v
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+G)+4)))
	k = base.F64_convert_i32_u(aT & 1)
	goto f
t:
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn1129(m, b+368, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	if base.I32_wrap_i64(A) != 7 {
		goto l
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	G = base.I32_trunc_sat_f64_u(a3)
	goto k
u:
	if base.B2i32(z == 0) != 0 {
		k = base.F64_convert_i32_u(int32(1))
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	aR = Fn2487(m, b+112)
	a = m.M
	k = base.F64_convert_i32_u(base.B2i32(aR == 0))
	goto f
n:
	Fn1412(m, b+256, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto z
m:
	I = j + H
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = aA
	Q = base.F64_convert_i32_s(aW)
	goto y
x:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn1129(m, b+384, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	if base.I32_wrap_i64(B) != 7 {
		goto n
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	H = base.I32_trunc_sat_f64_u(a5)
	goto m
}
func Fn1184(m *base.Module) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[75]))
	Z = *(*int32)(unsafe.Add(a, _consts[76]))
	if Z <= f {
		p = f
		i = -1
		goto e
	}
	bd = 0
	bY = *(*float64)(unsafe.Add(a, _consts[77]))
	bZ = *(*float64)(unsafe.Add(a, _consts[78]))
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
	aO = 4665500515537256448
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	G = Fn1596(m, f, i, b+192)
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
	aQ = 4676965123280076800
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	ad = Fn1596(m, ac, p, b+176)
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
	bg = Fn1599(m, ad, b+160)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = v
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
	a7 = 4665562088188411904
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn1174(m, b, b+128)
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
	a5 = 4665777592467456000
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn1174(m, b, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if g < 1 {
		goto b
	}
	ae = c + 8336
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
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if bm <= af {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+j)+uint32(_consts[80]))))
	J = bn
L:
	switch J + -59 {
	case 0, 2:
		goto c
	default:
	}
	bo = *(*int32)(unsafe.Add(a, _consts[76]))
	if bo <= q+j {
		K = -1
		goto i
	}
	bp = 0
	b0 = *(*float64)(unsafe.Add(a, _consts[78]))
	ai = base.I32_trunc_sat_f64_u(b0)
	b1 = *(*float64)(unsafe.Add(a, _consts[77]))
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
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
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
	bu = Fn2607(m, b+64, b+48)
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
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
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
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if bx <= an {
		goto n
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+8342+r))))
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
	b2 = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_ne(b2, float64(0)) != 0 {
		goto U
	}
	Fn1026(m, s)
	a = m.M
U:
	bA = 0
	O = *(*int32)(unsafe.Add(a, _consts[82]))
	P = *(*int32)(unsafe.Add(a, _consts[83]))
	if P < 1 {
		R = O
		goto p
	}
	bB = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, _consts[81]))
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
	Fn1020(m, s, 1)
	a = m.M
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*int32)(unsafe.Add(a, _consts[82]))
	b5 = *(*float64)(unsafe.Add(a, _consts[84]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[82]))
	aJ = bN + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = aJ
	R = aJ
p:
	m.G0 = s + 16
	T = R - O
	goto g
x:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	aV = 4665658845211656192
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	bi = Fn1596(m, f, p, b+112)
	a = m.M
	if bi == -1 {
		q = f
		goto f
	}
	bj = 0
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if bk&128 == bj {
		goto H
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = 4665614864746545152
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	Fn1174(m, b, b+96)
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
	aT = 4665614864746545152
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn1174(m, b, b+144)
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
	a3 = 4665614864746545152
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn1174(m, b, b)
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
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if bP <= l {
		Y = ba
		goto r
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8340+l))))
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
	bR = Fn2607(m, b+32, b+16)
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
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+uint32(_consts[86]))))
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
	bO = Fn1594(m, y)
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
	Fn1020(m, s, 1)
	a = m.M
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[82]))
	b4 = *(*float64)(unsafe.Add(a, _consts[84]))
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
	bI = *(*int32)(unsafe.Add(a, _consts[82]))
	aD = bI + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = aD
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
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, g, D, E, h, i, j, F, G, H, I int32
	var k, l, J, K, L, N, n, o, p, q, O, P, Q, R, S, T int64
	var U, V, W, X, r, s, t, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai int64
	var aj, ak, d, f, u, v, e, w, x, c, al, am float64
	y = m.G0
	b = y - 336
	m.G0 = b
	k = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Fn1121(m, b+304, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if A != 1 {
		goto f
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = aj
g:
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 1 {
		c = f
		goto b
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = d
		goto h
	}
	u = float64(0)
	v = base.F64_trunc(d)
	if base.F64_eq(v, u) != 0 {
		c = u
		goto b
	}
	e = v
h:
	w = float64(0)
	if base.F64_le(e, w) != 0 {
		c = w
		goto b
	}
	x = float64(9.007199254740991e+15)
	if base.F64_gt(e, x) != 0 {
		c = x
		goto b
	}
	c = e
b:
	if l4&33 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(al))))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	if base.F64_gt(c, base.F64_convert_i32_s(D)) == C {
		goto j
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1126(m, b+320, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch l3 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 336
	return
a:
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn989(m, b+320, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = ak
	goto g
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto c
i:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1014(m, b+240, b+16, b, l3, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	goto d
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_s(c)
m:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn1014(m, b+240, b+144, b+128, l3, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	r = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(am))+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(G)
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn1126(m, b+240, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	h = 2147483647
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	i = h
q:
	j = i
	goto m
n:
	h = -2147483648
	goto o
p:
	i = 0
	goto q
}
func Fn1279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, aj, b, q, i, k, ak, al, D, am, l, an, ao, E, n, ap int32
	var aq, c, F, t, ar, as, at, G, au, o, u, av, d, H, aw, I int32
	var v, ax, ay, az, aA, aB, aC, aD, aE, aF, w, aG, x, J, K, L int32
	var aH, aI, aJ, aK, y, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var j, aU, aV, N, e, O, aW, aX, f, aY, p, z, aZ, a0, P, g int64
	var Q, R, a1, a2, a3, a4, a5, S, h, T, U, V, W, X, a6, a7 int64
	var A, Y, Z, aa, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, ab, ac, ad, bv, bw int64
	var B, ae, bx, r, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN int64
	var bO, bP, s, C, bQ, bR, bS, bT, bU, af, ag, ah float64
	ai = 0
	j = 0
	aj = m.G0
	b = aj - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = q + base.I32_trunc_sat_f64_u(bO)
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == ai {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak != 0 {
		goto n
	}
m:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	l = k
c:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	if uint32(l) < 2 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(an) < 2 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+ao)+8))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto o
	}
	C = base.F64_reinterpret_i64(f)
	z = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = C
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	n = b + 592
	ap = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(b+432)))
	t = F + base.I32_trunc_sat_f64_u(bQ)
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if ar == ap {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if as != 0 {
		goto q
	}
p:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
d:
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a1
	G = base.I32_wrap_i64(R)
	if G == 33 {
		goto r
	}
	if G != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 4607182418800017408
i:
	m.G0 = c + 48
	bR = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bR, float64(0)) != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au == 0 {
		goto u
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	o = b + 592
	u = b + 416
	av = m.G0
	d = av - 48
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if H == 6 {
		goto v
	}
	if H != 33 {
		goto w
	}
	aw = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, uint32(u)))
	v = I + base.I32_trunc_sat_f64_u(bS)
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax == aw {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ay != 0 {
		goto y
	}
x:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S
e:
	U = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	Fn1221(m, o, d)
	a = m.M
j:
	m.G0 = d + 48
	bU = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bU, float64(0)) != 0 {
		goto z
	}
	W = 4664867196839657472
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Fn1271(m, b+592, b+400, b+384)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+592))
	A = *(*int64)(unsafe.Add(a, uint32(b)+600))
	Y = A & 4294967295
	if Y != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto k
	}
	aE = 7
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	w = Fn2481(m, aF, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	x = q + w
	*(*int64)(unsafe.Add(a, uint32(x))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	J = w + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto A
	}
	L = K
B:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	Z = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(w)
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn1139(m, b+512, b+288, b+272, 132808088)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	Fn1148(m, b+592, b+256, b+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	Fn2446(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	m.G0 = b + 608
	return
n:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+al)))
	if e == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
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
		D = b + 592
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		am = *(*int32)(unsafe.Add(a, uint32(i)))
		l = am
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto c
C:
	Fn2501(m, 42, 7424)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2501(m, 42, 7496)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2501(m, 42, 7424)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2501(m, 42, 7336)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2501(m, 42, 7296)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 7248)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if f&4398046511104 == 0 {
		goto E
	}
	E = b + 592
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = bP
	p = aY
F:
	if p == 0 {
		goto b
	}
	if p != 7 {
		C = s
		z = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto b
	}
	C = s
	z = p
	goto h
E:
	s = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto F
q:
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(F+at)))
	if g == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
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
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
	Fn1280(m, n, c)
	a = m.M
	goto i
u:
	ac = 4665016730421035008
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ad
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn1271(m, b+592, b+160, b+144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+592))
	B = *(*int64)(unsafe.Add(a, uint32(b)+600))
	ae = B & 4294967295
	if ae != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto l
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	by = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(bT))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[87]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(aC)>>4) & 1)
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto j
y:
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(I+az)))
	if h == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = T
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = T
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
a:
	return
k:
	if Y != 6 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = af
	bm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	bo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	Fn2439(m, b+528, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+536))
	y = base.I32_wrap_i64(ab)
	if y&-129 == 67 {
		goto g
	}
	if y < 6 {
		goto g
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(l0))) = ag
	goto f
A:
	L = J
	goto B
l:
	if ae != 6 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ah
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	bF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	Fn2439(m, b+528, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto f
}
func Fn1419(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b4))))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	Fn1129(m, b+336, b+240)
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
	aP = *(*int32)(unsafe.Add(a, _consts[88]))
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
	Fn1408(m, b+320, b+112, b+96)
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
	Fn1086(m, b+304, b+80, b+64)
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
	Fn1312(m, b+384, b+48, b+32, b+16, 4)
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
	Fn1129(m, b+384, b)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[88]))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89]))) = int32(int64(a5<<(uint(a3)%32)) | int64(b3))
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
	bA = Fn2594(m, b+176, b+160)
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
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bM = Fn2594(m, b+208, b+192)
	a = m.M
	if bM != 0 {
		l = L
		goto d
	}
N:
	aJ = k + 1
	goto K
g:
	bD = Fn2490(m, n)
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
	bS = Fn2594(m, b+144, b+128)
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
	aU = Fn1585(m, aR, w, g)
	a = m.M
	if aU == 0 {
		d = aO
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[88]))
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
func Fn1492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, p, e, q, U, V, r, f, s, t, u, W, X, g, v, n int64
	var Y, Z, aa, w, x, y, ab, ac, ad, ae, h, z, A, B, af, ag int64
	var ah, ai, aj, ak, al, am, i, C, D, E, F, G, an, ao, ap, aq int64
	var H, ar, as, at, au int64
	var av, b, j, I, d, k, aw, ax, J, ay, l, K, az, aA, L, o int32
	var aB, aC, aD, aE, N, aF, aG, aH, aI, aJ, O, aK, aL, aM, aN, P int32
	var aO, aP, aQ int32
	var aR, aS, Q, R, aT, S, T float64
	c = 0
	av = m.G0
	b = av - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = base.I32_trunc_sat_f64_u(aR)
	d = j + I
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k) < 3 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aw) {
		goto o
	}
n:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	l = k
b:
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	aS = *(*float64)(unsafe.Add(a, uint32(b)+320))
	K = base.I32_trunc_sat_f64_u(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(K)
	if uint32(l) < 4 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(az) {
		goto q
	}
p:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	o = j + K
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn1088(m, b+288, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aC) < 3 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aD) <= 2 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aE)+16))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	if 1 < uint64(n+-1) {
		goto s
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto k
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aH) < 5 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aI) <= 4 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aJ)+32))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
h:
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn1468(m, b+256, b+112, b+96, b+80, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aL) < 5 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aM) <= 4 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+aN)+32))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn2604(m, b+240, b+48, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	aT = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Fn2578(m, base.I32_trunc_sat_f64_u(aT), 4, b+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(H+-1) {
		goto v
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+256))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto d
	}
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
w:
	m.G0 = b + 352
	return
o:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+ax)+16))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
		l = k
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
		l = k
		goto b
	}
	if e&4398046511104 != 0 {
		J = b + 208
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		ay = *(*int32)(unsafe.Add(a, uint32(d)))
		l = ay
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto b
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aA)+24))
	if f == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		L = b + 208
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
a:
	return
e:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	goto f
r:
	if g&4398046511104 != 0 {
		N = b + 208
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
k:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn2578(m, I, 0, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto w
s:
	if n == 0 {
		goto l
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	aF = Fn2487(m, b+144)
	a = m.M
	if aF == 0 {
		goto l
	}
	goto k
g:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	goto h
t:
	if h&4398046511104 != 0 {
		O = b + 208
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
i:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	goto j
u:
	if i&4398046511104 != 0 {
		P = b + 208
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
v:
	if H == 0 {
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	aQ = Fn2487(m, b)
	a = m.M
	if aQ == 0 {
		goto d
	}
	goto m
	goto m
}
