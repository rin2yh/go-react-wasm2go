package p42

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p41"
	"unsafe"
)

func Fn57(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, r, s, t, ao, u, v, w, l, j, ap, aq, ar, as, h, at int32
	var x, k, y, z, au, av, aw, ax, ay, A, B, C, az, aA, aB, D int32
	var aC, aD, aE, aF, aG int32
	var c, aH, aI, E, F, n, e, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var G, H, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, I, J int64
	var a4, a5, a6, a7, a8, K, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, L, N, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, O int64
	var bw, bx, by, d, bz, bA, bB, bC, i, bD, bE, P, o, bF, bG, Q int64
	var R, bH, f, S, p, T, U, g, V, q, W, X float64
	_ = ac
	Y = m.G0
	b = Y - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+704)) < 131073 {
		goto c
	}
	Fn936(m, b+704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	c = 0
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
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	Fn2647(m, b+592, b+464, 87864, 1344320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+592))
	E = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(l5))) = R
	F = E & 4294967295
	if F != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto g
	}
f:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	n = F
	e = 0
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	Fn2647(m, b+576, b+448, 87808, 1344392)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aL != 1 {
		goto e
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.F64_ne(bH, float64(30)) != 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	Fn2647(m, b+672, b+432, 88000, 1344464)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	Fn2647(m, b+576, b+416, 87880, 1344536)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = H
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	Fn839(m, b+656, l2, b+400, b+384)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	Fn2647(m, b+576, b+368, 30584, 1344608)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn2647(m, b+640, b+352, 98552, 1344680)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	Fn48(m, b+688, l2, b+336, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	J = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	Fn1172(m, b+624, b+304, b+288, -1554927784)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if a6 == 1 {
		r = b + 624
		goto i
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	Fn1034(m, b+528, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = b + 528
i:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
k:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(t & -5)
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn1564(m, b+576, b+256, 32888, b+240, 1344752, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	u = Fn2628(m, b+224, 98464, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	if u != 0 {
		goto l
	}
	U = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = U
	if u != 0 {
		i = e
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bh
	v = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[4]))))
	l = v * 12
	j = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	if uint32(ap) <= uint32(j) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5]))) = j + w
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(j)>>4)))) = uint8(ar)
	h = j
o:
	at = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	k = x + h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	y = h + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(32))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(ae+h))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(h)
	au = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if au == z {
		goto p
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	Fn1564(m, b+608, b+208, 87960, b+192, 1344824, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn51(m, b+576, l2, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = e
b:
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn2647(m, b+576, b, 87832, 1344968)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+576))
	P = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(l5))) = X
	o = P & 4294967295
	if o != 7 {
		n = o
		e = i
		goto d
	}
	if base.I32_trunc_sat_f64_u(X) != 0 {
		n = o
		e = i
		goto d
	}
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto q
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
r:
	m.G0 = b + 2752
	return
a:
	return
p:
	Fn2536(m, 42, 67584)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2536(m, 42, 67584)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn2647(m, b+576, b+96, 88032, 1344896)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bw
	if O == 1 {
		A = b + 672
		goto s
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	Fn1034(m, b+576, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = b + 576
s:
	g = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	if C&33554432 == 0 {
		i = e
		goto b
	}
	if e != 6 {
		az = 0
		aA = Fn2516(m, az, 6)
		a = m.M
		aB = *(*int32)(unsafe.Add(a, _consts[2]))
		D = aA + aB
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(D))) = ad + 585
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	Fn57(m, b+576, b+64, l2, b+48, b+32, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = 6
	goto b
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto v
	}
	S = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), S)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto w
	}
	T = p
x:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
v:
	t = s
	goto k
w:
	T = base.F64_add(p, S)
	goto x
l:
	U = float64(0)
	goto m
n:
	as = Fn2538(m, w, 72)
	a = m.M
	h = as
	goto o
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		B = 0
		goto y
	}
	V = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), V)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto z
	}
	W = q
A:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
y:
	C = B
	goto u
z:
	W = base.F64_add(q, V)
	goto A
q:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto r
}
func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, c, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am int32
	var g, l, an, ao, ap, n, aq, ar, as, o, p, q, at, au, av, r int64
	var aw, ax, s, ay, az, aA, aB, t, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, u, a4, v, a5, a6, a7, w int64
	var a8, a9, ba, i, j, x, y, k, z, A, B, d, bb, C, D, E float64
	var e, F, f, bc, bd float64
	G = m.G0
	b = G - 4560
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+464)) < 131073 {
		goto f
	}
	Fn936(m, b+464)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	c = J + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	Fn104(m, b+2512, l1, b+400, b+384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	Fn104(m, b+2512, l1, b+368, b+352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	ba = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ba
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	Fn104(m, b+2512, l1, b+336, b+320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn2647(m, b+2512, b+304, 72696, 1405520)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if r == 1 {
		goto o
	}
	if base.I32_wrap_i64(r) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(i)&-3 == 9 {
		goto e
	}
g:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	Fn2647(m, b+448, b+288, 109792, 1405736)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn2647(m, b+2512, b+272, 97848, 1405808)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = bb
	if 1 < uint64(h+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto h
	}
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	aj = Fn2628(m, b+160, 97408, 3)
	a = m.M
	if aj != 0 {
		goto q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	ak = Fn2628(m, b+144, 109544, 4)
	a = m.M
	if ak == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4611686018427387904
c:
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	bc = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	Fn103(m, b+2512, l1, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	bd = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn104(m, b+2512, l1, b+16, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = b + 4560
		return
	}
a:
	return
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn2647(m, b+448, b+128, 97192, 1405592)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(s+-1) {
		goto s
	}
	j = float64(0)
	x = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(x, j)|base.F64_lt(x, j) == 1 {
		goto j
	}
	d = j
b:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	goto c
o:
	if base.F64_eq(i, float64(9)) != 0 {
		goto e
	}
	if base.F64_ne(i, float64(11)) != 0 {
		goto g
	}
	goto e
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn2647(m, b+432, b+96, 97848, 1405664)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(t+-1) {
		goto t
	}
	k = float64(0)
	z = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_gt(z, k)|base.F64_lt(z, k) == 1 {
		goto k
	}
	d = k
	goto b
s:
	y = float64(0)
	if s == 0 {
		d = y
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Q = Fn2522(m, b+112)
	a = m.M
	if Q == 0 {
		d = y
		goto b
	}
	goto j
k:
	if 33030144 <= uint32(b+2512) {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+2512)) < 131073 {
		goto l
	}
	Fn936(m, b+2512)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	V = Fn2628(m, b+64, 97864, 26)
	a = m.M
	if V != 0 {
		d = float64(1)
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	W = Fn2628(m, b+48, 109504, 34)
	a = m.M
	if W != 0 {
		goto u
	}
	B = float64(0)
v:
	d = B
	goto b
t:
	A = float64(0)
	if t == 0 {
		d = A
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	S = Fn2522(m, b+80)
	a = m.M
	if S == 0 {
		d = A
		goto b
	}
	goto k
u:
	B = float64(2)
	goto v
h:
	if 33030144 <= uint32(b+2512) {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+2512)) < 131073 {
		goto m
	}
	Fn936(m, b+2512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	ac = Fn2628(m, b+240, 97864, 26)
	a = m.M
	if ac != 0 {
		e = float64(1)
		goto w
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	ad = Fn2628(m, b+224, 109504, 34)
	a = m.M
	if ad != 0 {
		goto x
	}
	E = float64(0)
y:
	e = E
w:
	if 33030144 <= uint32(b+2512) {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+2512)) < 131073 {
		goto n
	}
	Fn936(m, b+2512)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	if base.F64_ne(e, float64(0)) != 0 {
		goto z
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	ag = Fn2628(m, b+208, 97408, 3)
	a = m.M
	if ag == 0 {
		goto A
	}
	f = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = f
	goto c
p:
	if h == 0 {
		goto i
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	Z = Fn2522(m, b+256)
	a = m.M
	if Z == 0 {
		goto i
	}
	goto h
x:
	E = float64(2)
	goto y
z:
	if base.F64_ne(e, float64(1)) != 0 {
		f = e
		goto d
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	ai = Fn2628(m, b+176, 109808, 13)
	a = m.M
	if ai == 0 {
		f = e
		goto d
	}
	f = float64(0)
	goto d
A:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	ah = Fn2628(m, b+192, 109544, 4)
	a = m.M
	if ah != 0 {
		goto B
	}
	F = float64(0)
C:
	f = F
	goto d
B:
	F = float64(2)
	goto C
q:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	goto c
}
func Fn137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, b, aF, aG, aH, G, h, aI, aJ, aK, aL, aM, aN, H, I, J int32
	var aO, k, aP, aQ, c, K, v, aR, aS, aT, L, aU, l, aV, aW, d int32
	var N, w, aX, aY, aZ, O, a0, x, a1, a2, P, a3, a4, a5, a6, Q int32
	var R, S, a7, a8, a9, T, U, V, y, q, ba, bb, bc, p, r, W int32
	var bd, X, be, z, Y, Z, bf, bg, aa, bh, bi, bj, bk int32
	var s, bl, bm, A, bn, bo, ab, ac, bp, bq, br, bs, bt, ad, bu, bv int64
	var bw, bx, by, ae, i, af, ag, bz, bA, bB, bC, bD, bE, bF, ah, j int64
	var ai, aj, bG, bH, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ, ak, al int64
	var bR, bS, bT, bU, bV, am, bW, bX, bY, an, ao, ap, aq, ar, as, at int64
	var au, t, av, g, aw, ax, ay, bZ, e, b0, b1, b2, b3 int64
	var C, b4, b5, u, az, n, aA, D, aB, b6, b7, b8, b9, ca, E, o float64
	var aC, F, aD, f float64
	aE = m.G0
	b = aE - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+768)) < 131073 {
		goto g
	}
	Fn936(m, b+768)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	Fn2647(m, b+2816, b+448, 68464, 1439288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	C = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = C
	G = base.I32_trunc_sat_f64_u(C)
	h = base.I32_wrap_i64(A)
	if h != 7 {
		goto h
	}
	if G != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI != 7 {
		goto i
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(b4) != 0 {
		goto i
	}
	u = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = u
	az = float64(0)
	if base.F64_gt(u, az)|base.F64_lt(u, az) != 1 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL == 0 {
		goto p
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn1172(m, b+720, b+64, b+48, -1554927784)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if br == 1 {
		H = b + 720
		goto q
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	Fn1034(m, b+672, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = b + 672
q:
	n = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
s:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(J | 4194816)
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn1564(m, b+2816, b+16, 32888, b, 1439432, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 2832
	return
a:
	return
t:
	Fn2536(m, 42, 67584)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	T = 72
	U = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[4]))))
	y = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if uint32(ba) <= uint32(q) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5]))) = q + V
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(q)>>4)))) = uint8(T)
	p = q
w:
	r = a9 + p
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ao = 4643703797028225024
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	W = b + 240
	f = *(*float64)(unsafe.Add(a, uint32(W)))
	aq = *(*int64)(unsafe.Add(a, uint32(W)+8))
	ar = aq + -1
	if 3 < uint64(ar) {
		goto f
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto x
	}
	as = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(as) {
		goto y
	}
	at = as
z:
	t = at
j:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = bg + p
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	if t == 0 {
		goto A
	}
	av = t
B:
	*(*int64)(unsafe.Add(a, uint32(aa+bf)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	aw = 4643703797028225024
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(p)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bZ
	Fn830(m, b+736, b+224, b+208, b+192, b+176)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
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
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	Fn1017(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	Fn2534(m, b+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2536(m, 42, 67584)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if h == 6 {
		goto k
	}
	if h != 33 {
		goto C
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	k = b + 656
	aP = 0
	aQ = m.G0
	c = aQ - 48
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	b6 = *(*float64)(unsafe.Add(a, uint32(b+432)))
	v = K + base.I32_trunc_sat_f64_u(b6)
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if aR == aP {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aS != 0 {
		goto E
	}
D:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
d:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag
	bz = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bz
	L = base.I32_wrap_i64(ag)
	if L == 33 {
		goto F
	}
	if L != 6 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
l:
	m.G0 = c + 48
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	aU = Fn2628(m, b+416, 7648, 8)
	a = m.M
	if aU != 0 {
		goto k
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	l = b + 640
	aV = 0
	aW = m.G0
	d = aW - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	b8 = *(*float64)(unsafe.Add(a, uint32(b+400)))
	w = N + base.I32_trunc_sat_f64_u(b8)
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if aX == aV {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aY != 0 {
		goto I
	}
H:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
e:
	aj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	bG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bG
	O = base.I32_wrap_i64(aj)
	if O == 33 {
		goto J
	}
	if O != 6 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
m:
	m.G0 = d + 48
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	a0 = Fn2628(m, b+384, 7664, 6)
	a = m.M
	x = base.B2i32(a0 == 0)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(x)
	if x != 0 {
		goto u
	}
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a1 != 7 {
		goto M
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto b
	}
M:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	Fn2647(m, b+2816, b+368, 68464, 1439504)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = E
	if B != 1 {
		goto N
	}
	if A != 1 {
		goto b
	}
	if base.F64_ne(E, C) != 0 {
		goto b
	}
	goto c
i:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	Fn2647(m, b+736, b+80, 68464, 1439360)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+744))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	u = base.F64_convert_i32_u(base.B2i32(aK != 7) | base.B2i32(base.I32_trunc_sat_f64_u(b5) != 0))
	goto o
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		I = 0
		goto O
	}
	aA = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aA)), n)
	if base.F64_lt(D, float64(0)) != 0 {
		goto P
	}
	aB = D
Q:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
O:
	J = I
	goto s
P:
	aB = base.F64_add(D, aA)
	goto Q
C:
	x = base.B2i32(uint32(h&-5) < 3) | base.B2i32(h&-129 == 67)
	goto L
E:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(K+aT)))
	if i == 0 {
		af = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = af
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = af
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
G:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto l
F:
	bA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bB
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b7))
	goto l
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(N+aZ)))
	if j == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
		goto e
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
		goto e
	}
	if j&4398046511104 != 0 {
		Fn2517(m, d+32, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
K:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto m
J:
	bH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b9))
	goto m
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 0 {
		goto t
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	al = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	Fn1172(m, b+720, b+320, b+304, -1554927784)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bT == 1 {
		Q = b + 720
		goto R
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	Fn1034(m, b+672, b+288)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = b + 672
R:
	o = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
T:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(S | 4194816)
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn1564(m, b+2816, b+272, 32888, b+256, 1439576, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
N:
	P = base.I32_wrap_i64(B)
	if P&-129 != 67 {
		goto U
	}
	if h&-129 == 67 {
		goto V
	}
U:
	if P != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(E) != G {
		goto b
	}
	goto c
V:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	a3 = Fn2629(m, b+352, b+336)
	a = m.M
	if a3 != 0 {
		goto c
	}
	goto b
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		R = 0
		goto W
	}
	aC = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aC)), o)
	if base.F64_lt(F, float64(0)) != 0 {
		goto X
	}
	aD = F
Y:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
W:
	S = R
	goto T
X:
	aD = base.F64_add(F, aC)
	goto Y
v:
	bc = Fn2538(m, V, T)
	a = m.M
	p = bc
	goto w
f:
	t = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
Z:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	Z = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aa:
	t = base.I64_extend_i32_u(Z) | -2212217395085312
	goto j
y:
	at = 9221120237041090560
	goto z
n:
	bd = 0
	X = Fn2516(m, bd, 4)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	z = X + be
	au = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(f, float64(0))
	if uint64(au) < 4294967296 {
		goto ab
	}
	Y = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Y
	Z = X
	goto aa
ab:
	Y = 1
	goto ac
A:
	av = -2243003720663040
	goto B
}
func Fn147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, V, W, X, Y, Z, aa, r, ab, s, ac, ad, t int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var c, ar, k, as, at, au, av, aw, h, ax, ay, az, aA, aB, aC, aD int64
	var e, aE, aF, aG, aH, aI, aJ, aK, u, v, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, l, aT, aU, aV, aW, aX, aY, aZ, n, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, w, d, a8, a9, ba, bb, bc, bd, x, y, be, bf, z int64
	var A, o int64
	var B, C, D, bg, f, E, bh, i, F, G, p, H, I, J, K, L float64
	var bi, N, g, O, P, Q, j, R, q float64
	S = m.G0
	b = S - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+480)) < 131073 {
		goto f
	}
	Fn936(m, b+480)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	c = 0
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
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	if 1 < uint64(k+-1) {
		goto r
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto g
	}
h:
	bg = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = bg
s:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = f
	if 1 < uint64(h+-1) {
		goto t
	}
	E = float64(0)
	if base.F64_gt(f, E)|base.F64_lt(f, E) == 1 {
		goto i
	}
	e = h
	i = f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = i
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	if 1 < uint64(e+-1) {
		goto u
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+464))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto j
	}
c:
	m.G0 = b + 2544
	return
a:
	return
g:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	Fn2647(m, b+2528, b+352, 94312, 1171376)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	f = D
	goto s
r:
	if k == 0 {
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	V = Fn2522(m, b+368)
	a = m.M
	if V == 0 {
		goto h
	}
	goto g
i:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	Fn2647(m, b+448, b+320, 94312, 1171448)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	Fn1732(m, b+2528, b+304)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	e = aD
	i = bh
	goto b
t:
	if h == 0 {
		e = 0
		i = f
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	X = Fn2522(m, b+336)
	a = m.M
	if X == 0 {
		e = h
		i = f
		goto b
	}
	goto i
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	r = Fn2628(m, b+272, 30960, 5)
	a = m.M
	if r != 0 {
		goto v
	}
	d = 2
	g = base.F64_convert_i32_u(r)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	if 1 < uint64(d+-1) {
		goto w
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+448))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto d
	}
l:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	x = 2
	ao = Fn2628(m, b+32, 93312, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	Q = base.F64_convert_i32_s(ao)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = Q
	y = x
	j = Q
x:
	R = float64(0)
	if base.F64_gt(j, R)|base.F64_lt(j, R) == 1 {
		o = y
		q = j
		goto m
	}
n:
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	Fn2647(m, b+2528, b+16, 93168, 1171880)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	aq = Fn2628(m, b, 2608, 4)
	a = m.M
	o = 2
	q = base.F64_convert_i32_s(aq)
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	goto c
u:
	if e == 0 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aa = Fn2522(m, b+288)
	a = m.M
	if aa == 0 {
		goto c
	}
	goto j
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn2647(m, b+2528, b+256, 68472, 1171520)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	s = Fn2628(m, b+240, 86032, 4)
	a = m.M
	if s != 0 {
		t = s
		goto y
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn2647(m, b+432, b+224, 68472, 1171592)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	ad = Fn2628(m, b+208, 86008, 6)
	a = m.M
	t = ad
y:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	p = base.F64_convert_i32_s(t)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = p
	H = float64(0)
	if base.F64_gt(p, H)|base.F64_lt(p, H) != 0 {
		goto z
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	Fn2647(m, b+416, b+192, 68472, 1171664)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	af = Fn2628(m, b+176, 86024, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(af)
z:
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	if 1 < uint64(l+-1) {
		goto A
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+432))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto e
	}
o:
	n = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	if 1 < uint64(n+-1) {
		goto B
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+416))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto p
	}
q:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	Fn2647(m, b+384, b+96, 68472, 1171808)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	w = 2
	al = Fn2628(m, b+80, 85976, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	N = base.F64_convert_i32_s(al)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = N
	d = w
	g = N
	goto k
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	Fn2647(m, b+400, b+144, 68472, 1171736)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	ai = Fn2628(m, b+128, 86048, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(ai)
	goto o
A:
	if l == 0 {
		goto e
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	ag = Fn2522(m, b+160)
	a = m.M
	if ag != 0 {
		goto o
	}
	goto e
p:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = a3
	g = bi
	goto k
B:
	if n == 0 {
		goto q
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	aj = Fn2522(m, b+112)
	a = m.M
	if aj == 0 {
		goto q
	}
	goto p
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	if uint64(d+-1) < 2 {
		y = d
		j = g
		goto x
	}
	if d == 0 {
		goto n
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	an = Fn2522(m, b+48)
	a = m.M
	if an != 0 {
		o = d
		q = g
		goto m
	}
	goto n
w:
	if d == 0 {
		goto l
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	am = Fn2522(m, b+64)
	a = m.M
	if am == 0 {
		goto l
	}
	goto d
	goto d
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, aA, aB, c, aC, D, aD, E, F, aE, aF, aG, o int32
	var G, aH, p, H, aI, aJ, aK, aL, q, I, aM, aN, aO, r, J, aP int32
	var aQ, n, j, aR, g, K, L, aS, s, t, k, aT, aU, d, N, u int32
	var aV, aW, aX, O, aY, aZ, P, l, a0, a1, e, Q, v, a2, a3, a4 int32
	var R, a5, a6, S, a7, T, U, a8, a9, ba, V, bb, W, X, bc, bd int32
	var be, bf, bg, bh, bi int32
	var f, bj, bk, Y, bl, bm, bn, bo, bp, Z, bq, br, bs, bt, aa, bu int64
	var bv, bw, bx, ab, by, bz, bA, bB, ac, ad, ae, bC, bD, bE, bF, af int64
	var ag, ah, bG, bH, ai, bI, bJ, bK, bL, bM, bN, bO, aj, h, ak, al int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, am, i, an, ao, bY, bZ, b0 int64
	var b1, b2, b3, w, b4, b5, b6, b7, ap, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, aq int64
	var cm, cn, x, ar, y, as, z, A, at, B, au, co, cp, cq, cr, cs float64
	var ct, C, cu, cv, av, aw, cw, cx, cy float64
	ax = m.G0
	b = ax - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+496)) < 131073 {
		goto l
	}
	Fn936(m, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
l:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	c = aB + l1
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+2728)) = f
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if D == aA {
		goto m
	}
	if uint32(l1) < uint32(D) {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	E = int32(uint32(l1) >> 5)
	F = aD + E&134217472 + E&224
	bj = *(*int64)(unsafe.Add(a, uint32(F)))
	bk = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if bj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bk^-1) == 0 {
		goto m
	}
v:
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(l1)>>9)))) = uint8(aF)
m:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	cm = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = cm
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bl
	cn = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cn
	if Y == 0 {
		goto w
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	Fn1564(m, b+448, b+336, 67856, b+320, 1464344, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+2440))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = x
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Z != 1 {
		goto x
	}
	if o != 1 {
		goto b
	}
	if base.F64_ne(ar, x) != 0 {
		goto b
	}
c:
	Fn245(m, l3, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4613937818241073152
n:
	cx = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = cx
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(ap)
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto i
	}
	ba = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	if V == ba {
		goto i
	}
	if uint32(l1) < uint32(V) {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	W = int32(uint32(l1) >> 5)
	X = bb + W&134217472 + W&224
	b8 = *(*int64)(unsafe.Add(a, uint32(X)))
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if b8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b9^-1) == 0 {
		goto i
	}
y:
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(l1)>>9)))) = uint8(bd)
i:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	if be != 7 {
		goto o
	}
	cy = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if base.I32_trunc_sat_f64_u(cy) != 0 {
		goto o
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4607182418800017408
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	Fn2647(m, b+432, b+64, 69816, 1464488)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	Fn241(m, b+416, l1, b+48, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn251(m, b+2544, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
o:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 2560
	return
a:
	return
d:
	z = base.F64_convert_i32_u(l1)
	A = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = A
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab != 1 {
		goto z
	}
	if q != 1 {
		goto e
	}
	if base.F64_ne(at, A) != 0 {
		goto e
	}
p:
	Fn245(m, l3, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = z
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(aO)
	ac = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ac
	goto n
w:
	Fn2536(m, 42, 67584)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*float64)(unsafe.Add(a, uint32(c)+2456))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2464)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = y
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa != 1 {
		goto A
	}
	if p != 1 {
		goto d
	}
	if base.F64_ne(as, y) != 0 {
		goto d
	}
	goto c
x:
	G = base.I32_wrap_i64(Z)
	if G&-129 != 67 {
		goto B
	}
	if o&127 == 67 {
		goto C
	}
B:
	if G != o {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ar) != base.I32_trunc_sat_f64_u(x) {
		goto b
	}
	goto c
C:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	aH = Fn2629(m, b+304, b+288)
	a = m.M
	if aH != 0 {
		goto c
	}
	goto b
A:
	H = base.I32_wrap_i64(aa)
	if H&-129 != 67 {
		goto D
	}
	if p&127 == 67 {
		goto E
	}
D:
	if H != p {
		goto d
	}
	if base.I32_trunc_sat_f64_u(as) == base.I32_trunc_sat_f64_u(y) {
		goto c
	}
	goto d
E:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	aI = Fn2629(m, b+272, b+256)
	a = m.M
	if aI == 0 {
		goto d
	}
	goto c
e:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = z
	ad = 37
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	B = *(*float64)(unsafe.Add(a, uint32(c)+3432))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3440)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = B
	au = *(*float64)(unsafe.Add(a, uint32(l3)))
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ae != 1 {
		goto F
	}
	if r != 1 {
		goto f
	}
	if base.F64_ne(au, B) != 0 {
		goto f
	}
q:
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(aQ)
	af = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
r:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	goto n
z:
	I = base.I32_wrap_i64(ab)
	if I&-129 != 67 {
		goto G
	}
	if q&127 == 67 {
		goto H
	}
G:
	if I != q {
		goto e
	}
	if base.I32_trunc_sat_f64_u(at) == base.I32_trunc_sat_f64_u(A) {
		goto p
	}
	goto e
H:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	aM = Fn2629(m, b+240, b+224)
	a = m.M
	if aM == 0 {
		goto e
	}
	goto p
f:
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	n = b + 176
	j = b + 160
	aR = m.G0
	g = aR - 32
	m.G0 = g
	ai = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if ai != 1 {
		goto I
	}
	bI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	co = *(*float64)(unsafe.Add(a, uint32(n)))
	cp = *(*float64)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(bI == 1) & base.F64_eq(co, cp)
j:
	m.G0 = g + 32
	if s != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t != 33 {
		goto J
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	k = b + 368
	aT = 0
	aU = m.G0
	d = aU - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	cs = *(*float64)(unsafe.Add(a, uint32(b+144)))
	u = N + base.I32_trunc_sat_f64_u(cs)
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if aV == aT {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aW != 0 {
		goto L
	}
K:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
g:
	al = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	bP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bP
	O = base.I32_wrap_i64(al)
	if O == 33 {
		goto M
	}
	if O != 6 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
s:
	m.G0 = d + 48
	bS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	aY = Fn2628(m, b+128, 7664, 6)
	a = m.M
	C = base.F64_convert_i32_s(aY)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = C
	if base.F64_eq(C, float64(0)) != 0 {
		goto k
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	Fn2647(m, b+400, b+112, 31320, 1464416)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if P != 33 {
		goto P
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	l = b + 352
	a0 = 0
	a1 = m.G0
	e = a1 - 48
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	cu = *(*float64)(unsafe.Add(a, uint32(b+96)))
	v = Q + base.I32_trunc_sat_f64_u(cu)
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a2 == a0 {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if a3 != 0 {
		goto R
	}
Q:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
h:
	ao = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	bY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bY
	R = base.I32_wrap_i64(ao)
	if R == 33 {
		goto S
	}
	if R != 6 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
t:
	m.G0 = e + 48
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	a5 = Fn2628(m, b+80, 7648, 8)
	a = m.M
	aw = base.F64_convert_i32_s(a5)
U:
	if base.F64_eq(aw, float64(0)) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4618441417868443648
V:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	cw = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto r
	}
	a6 = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	if S == a6 {
		goto u
	}
	if uint32(l1) < uint32(S) {
		goto W
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[11]))
	T = int32(uint32(l1) >> 5)
	U = a7 + T&134217472 + T&224
	b4 = *(*int64)(unsafe.Add(a, uint32(U)))
	b5 = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if b4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b5^-1) == 0 {
		goto u
	}
W:
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(l1)>>9)))) = uint8(a9)
u:
	goto r
F:
	J = base.I32_wrap_i64(ae)
	if J&-129 != 67 {
		goto X
	}
	if r&127 == 67 {
		goto Y
	}
X:
	if J != r {
		goto f
	}
	if base.I32_trunc_sat_f64_u(au) == base.I32_trunc_sat_f64_u(B) {
		goto q
	}
	goto f
Y:
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	aP = Fn2629(m, b+208, b+192)
	a = m.M
	if aP == 0 {
		goto f
	}
	goto q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	goto V
I:
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = base.I32_wrap_i64(ai)
	if L&-129 != 67 {
		goto Z
	}
	if K&-129 == 67 {
		bJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(g))) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bM
		aS = Fn2629(m, g+16, g)
		a = m.M
		s = aS
		goto j
	}
Z:
	if L != K {
		s = 0
		goto j
	}
	cq = *(*float64)(unsafe.Add(a, uint32(n)))
	cr = *(*float64)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(base.I32_trunc_sat_f64_u(cq) == base.I32_trunc_sat_f64_u(cr))
	goto j
J:
	C = base.F64_convert_i32_u(base.B2i32(2 < uint32(t&-5)) & base.B2i32(t&-129 != 67))
	goto O
L:
	aX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(N+aX)))
	if h == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
		goto g
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto g
	}
	if h&4398046511104 != 0 {
		Fn2517(m, d+32, h)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
N:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto s
M:
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bR
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	ct = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ct))
	goto s
P:
	if P == 6 {
		goto aa
	}
	av = float64(0)
ab:
	aw = av
	goto U
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(Q+a4)))
	if i == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = an
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = an
		goto h
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto h
	}
	if i&4398046511104 != 0 {
		Fn2517(m, e+32, i)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
T:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto t
S:
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b0
	Fn1316(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	cv = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cv))
	goto t
aa:
	av = float64(1)
	goto ab
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ak, b, al, am, x, c, d, an, k, r, ao, y, z, A, B, ap int32
	var C, aq, D, E, ar, as, at, F, e, au, l, s, av, G, H, I int32
	var J, aw, K, ax, L, N, ay, az, aA, n, t, O, f, aB, o, u int32
	var aC, P, Q, R, S, aD, T, aE, U, V, aF, aG, aH, aI, W, g int32
	var aJ, p, v, aK, X, Y, Z, aa, aL, ab, aM, ac, ad, aN, aO, aP int32
	var aQ, aR int32
	var w, aS, ae, aT, aU, aV, aW, aX, aY, aZ, af, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, h, bd, be, bf, i, bg, bh, bi int64
	var bj, bk, bl, bm, bn, ag int64
	var bo, bp, bq, br, ah, bs, ai, j, aj, bt, q float64
	ak = m.G0
	b = ak - 2240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+144)) < 131073 {
		goto g
	}
	Fn936(m, b+144)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(w) == 0 {
		goto m
	}
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aS == 7 {
		goto n
	}
	d = x
o:
	if d == 0 {
		k = x
		goto p
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = an
p:
	if k == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[18])))
	if int32(uint32(r)>>16) != k {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + ao
	z = r & 65535
	A = 3
	B = z << (uint(A) % 32)
	bp = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(y+B+r&65528)+8)) = bp
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(A) {
		goto b
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if C == ap {
		goto b
	}
	if uint32(d) < uint32(C) {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	D = int32(uint32(d) >> 5)
	E = aq + D&134217472 + D&224
	aT = *(*int64)(unsafe.Add(a, uint32(E)))
	aU = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aU^-1) == 0 {
		goto b
	}
q:
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(d)>>9)))) = uint8(as)
b:
	F = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l3)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aZ == 7 {
		goto r
	}
	e = F
s:
	if e == 0 {
		l = F
		goto t
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = au
t:
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[19])))
	if int32(uint32(s)>>16) != l {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	G = c + av
	H = s & 65535
	I = 3
	J = H << (uint(I) % 32)
	br = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(G+J+s&65528)+8)) = br
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < uint32(I) {
		goto c
	}
	aw = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	if K == aw {
		goto c
	}
	if uint32(e) < uint32(K) {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	L = int32(uint32(e) >> 5)
	N = ax + L&134217472 + L&224
	a0 = *(*int64)(unsafe.Add(a, uint32(N)))
	a1 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if a0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(a1^-1) == 0 {
		goto c
	}
u:
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(e)>>9)))) = uint8(az)
c:
	n = c + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	ah = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(t) & 255
	O = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a6 == 7 {
		goto v
	}
	f = O
w:
	if f == 0 {
		o = O
		goto x
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = aB
x:
	if o == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[20])))
	if int32(uint32(u)>>16) != o {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	P = c + aC
	Q = u & 65535
	R = 3
	S = Q << (uint(R) % 32)
	*(*float64)(unsafe.Add(a, uint32(P+S+u&65528)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(t)
	if uint32(t&255) < uint32(R) {
		goto d
	}
	aD = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	if T == aD {
		goto d
	}
	if uint32(f) < uint32(T) {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	U = int32(uint32(f) >> 5)
	V = aE + U&134217472 + U&224
	a7 = *(*int64)(unsafe.Add(a, uint32(V)))
	a8 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(a8^-1) == 0 {
		goto d
	}
y:
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(f)>>9)))) = uint8(aG)
d:
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = j
	if 1 < uint64(h+-1) {
		goto z
	}
	aj = float64(0)
	if base.F64_gt(j, aj)|base.F64_lt(j, aj) != 1 {
		goto f
	}
	i = h
	q = j
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ai
	W = 0
	if w == 7 {
		goto A
	}
	g = W
B:
	if g == 0 {
		p = W
		goto C
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = aJ
C:
	if p == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[21])))
	if int32(uint32(v)>>16) != p {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	X = c + aK
	Y = v & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	*(*float64)(unsafe.Add(a, uint32(X+aa+v&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(Z) {
		goto e
	}
	aL = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	if ab == aL {
		goto e
	}
	if uint32(g) < uint32(ab) {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = int32(uint32(g) >> 5)
	ad = aM + ac&134217472 + ac&224
	bg = *(*int64)(unsafe.Add(a, uint32(ad)))
	bh = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bh^-1) == 0 {
		goto e
	}
D:
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(g)>>9)))) = uint8(aO)
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto E
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
F:
	m.G0 = b + 2240
	return
a:
	return
m:
	Fn2536(m, 42, 67584)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = base.I32_trunc_sat_f64_u(bo)
	goto o
h:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	Fn1564(m, b+2224, b+128, 67568, b+112, 1074752, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	e = base.I32_trunc_sat_f64_u(bq)
	goto s
i:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn1564(m, b+2224, b+96, 67624, b+80, 1074824, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
v:
	f = base.I32_trunc_sat_f64_u(bs)
	goto w
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn1564(m, b+2224, b+64, 67640, b+48, 1074896, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
f:
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	bt = *(*float64)(unsafe.Add(a, uint32(n)+40))
	i = bf
	q = bt
	goto k
z:
	if h == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	aI = Fn2522(m, b+32)
	a = m.M
	if aI != 0 {
		i = h
		q = j
		goto k
	}
	goto f
A:
	g = base.I32_trunc_sat_f64_u(ai)
	goto B
l:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn1564(m, b+2224, b+16, 67648, b, 1074968, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
E:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto F
}
func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, ao, b, F, q, r, s, t, G, ap, aq, ar, l, h, i, p int32
	var u, H, v, as, I, at, J, K, au, av, aw, L, N, ax, ay, O int32
	var w, x, n, P, az, aA, Q, aB, R, aC, S, T, d, e, c, f int32
	var U, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, o, V, aN, W, aO int32
	var X, Y, aP, aQ, aR, aS, aT, y, z, A, aU, Z, aa, B, ab, ac int32
	var aV, C, aW, aX, aY, aZ, a0 int32
	var D, E, a1, g, a2, ad, ae, a3, a4, a5, af, a6, a7, a8 float64
	var j, ag, a9, ba, ah, bb, bc, ai, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var aj, ak, bB, bC, bD, bE, bF, bG, bH, al, bI, bJ, bK, bL, bM, am int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, an, bW, bX int64
	_, _, _, _ = ay, az, aI, aL
	k = 0
	ao = m.G0
	b = ao - 2544
	m.G0 = b
	F = -1
	D = float64(0)
	q = k
	r = k
	s = k
	t = k
	G = k
l:
	if F == 1 {
		g = D
		d = q
		e = r
		c = s
		f = t
		U = G
		goto e
	}
	if 33030144 <= uint32(b+464) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+464)) < 131073 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = t
	Fn936(m, b+464)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ar
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	ag = 37
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	h = l + l1
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	p = l + i
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p)+288)))
	E = *(*float64)(unsafe.Add(a, uint32(p)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	a1 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*uint8)(unsafe.Add(a, uint32(p)+288)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(p)+280)) = a1
	v = b + 456
	if uint32(H) < 3 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = l
	as = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	if I == as {
		goto c
	}
	if uint32(i) < uint32(I) {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	J = int32(uint32(i) >> 5)
	K = at + J&134217472 + J&224
	a9 = *(*int64)(unsafe.Add(a, uint32(K)))
	ba = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(ba^-1) == 0 {
		goto c
	}
m:
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(i)>>9)))) = uint8(av)
c:
	aw = 0
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	N = L + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = N
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	if L < ax {
		R = N
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = l
	ay = 0
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	if O <= w {
		P = w
		goto n
	}
	x = w
o:
	if x != 0 {
		goto p
	}
	n = 8
q:
	if n < O {
		x = n
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = n
	P = n
n:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = Fn932(m, aA, P*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = Q
	if Q != 0 {
		goto r
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2544
	return
s:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto b
t:
	if am == 0 {
		goto u
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
a:
	aU = int32(m.ExcTag)
	bT = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aU == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
e:
	if U != 0 {
		goto x
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a2
	if ah != 6 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	Fn1540(m, b+360, b+192)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if 1 < uint64(ai+-1) {
		goto z
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+360))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto h
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	Fn1598(m, b+328, b+80, b+64, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+328))
	af = a5
	al = bH
A:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = af
B:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = aM + -1
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = a6
	bI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 2
C:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	V = f + o
	*(*uint8)(unsafe.Add(a, uint32(V)+288)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(V)+280)) = g
	if uint32(d&255) < 3 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	aN = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	if W == aN {
		goto d
	}
	if uint32(o) < uint32(W) {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	X = int32(uint32(o) >> 5)
	Y = aO + X&134217472 + X&224
	bJ = *(*int64)(unsafe.Add(a, uint32(Y)))
	bK = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if bJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(bK^-1) == 0 {
		goto d
	}
D:
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(o)>>9)))) = uint8(aQ)
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if aR != 1 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	Fn2534(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	S = aC + R*164 + -164
	T = b + 292
	if T == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	g = E
	d = u
	e = v
	c = h
	f = l
	U = 0
	goto e
r:
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	R = aB
	goto g
p:
	n = x << 1
	goto q
F:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = aJ + -1
	aj = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 1
	goto C
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	Fn2647(m, b+376, b+272, 7544, 1467800)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bs = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bz
	Fn1722(m, b+312, b+256, b+240, b+224, b+208)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = a4
	bA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	goto B
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	Fn2647(m, b+392, b+160, 7544, 1094264)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	Fn1722(m, b+344, b+144, b+128, b+112, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+344))
	af = a3
	al = bp
	goto A
z:
	if ai == 0 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	aD = Fn2522(m, b+176)
	a = m.M
	if aD == 0 {
		goto i
	}
	goto h
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+428))
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aT != 2 {
		goto t
	}
	if am == 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	y = b + 32
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto j
	}
	if z&2147483519 == 67 {
		goto j
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0) != 0 {
		A = y
		goto G
	}
j:
	A = b + 16
G:
	bR = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto b
v:
	Z = int32(bT)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 292
	ac = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ac == 0 {
		goto k
	}
	if ab == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if aV == ab {
		goto H
	}
	C = 0
I:
	if C != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(b)+2540))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+2536))
		aY = *(*int32)(unsafe.Add(a, uint32(b)+2532))
		a8 = *(*float64)(unsafe.Add(a, uint32(b)+2520))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2519)))
		F = C
		D = a8
		q = aZ
		r = aY
		s = aX
		t = aW
		G = aa
		goto l
	}
	Fn21(m, B, aa)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	C = ac
	goto I
u:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto b
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var am, b, an, ao, j, h, ap, aq, c, z, o, ar, as, at, A, au int32
	var av, aw, ax, ay, az, aA, aB, aC, B, C, p, aD, q, D, aE, aF int32
	var aG, aH, aI, E, aJ, aK, aL, F, aM, aN, aO, G, H, aP, I, J int32
	var r, k, aQ, aR, aS, aT, l, aU, aV, n, K, L, N, d, aW, O int32
	var aX, aY, e, aZ, i, s, P, t, a0, a1, a2, u, v, w, a3, a4 int32
	var Q, R, a5, a6, a7, S, a8, a9, ba, bb int32
	var f, bc, x, bd, be, T, g, U, V, bf, bg, bh, bi, bj, bk, bl int64
	var W, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, X, bw, bx, by, bz int64
	var Y, bA, Z, aa, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, ab, ac, bQ, ad, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, ae, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, af int64
	var cd, ce, ag, cf, cg, ch, ah, y, ci, cj, ai, aj, ck, ak, cl, al float64
	var cm, cn, co float64
	am = m.G0
	b = am - 4656
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+560)) < 131073 {
		goto d
	}
	Fn936(m, b+560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bc&4294967167 != 67 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	j = base.I32_wrap_i64(x)
	if j != 33 {
		goto k
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	h = b + 480
	ap = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	cd = *(*float64)(unsafe.Add(a, uint32(b+432)))
	o = z + base.I32_trunc_sat_f64_u(cd)
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if ar == ap {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if as != 0 {
		goto m
	}
l:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
c:
	V = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	bf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf
	A = base.I32_wrap_i64(V)
	if A == 33 {
		goto n
	}
	if A != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
e:
	m.G0 = c + 48
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	au = Fn2628(m, b+416, 7664, 6)
	a = m.M
	ag = base.F64_convert_i32_s(au)
p:
	if base.F64_eq(ag, float64(0)) != 0 {
		goto q
	}
	if j != 7 {
		goto r
	}
	cf = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cf) == 0 {
		goto f
	}
r:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	Fn2647(m, b+2608, b+400, 72920, 1097288)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if W == 0 {
		goto g
	}
	if W != 7 {
		goto s
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(cg) == 0 {
		goto g
	}
s:
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	Fn2647(m, b+544, b+384, 72920, 1097360)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	ax = Fn2628(m, b+368, 73048, 6)
	a = m.M
	if ax == 0 {
		goto b
	}
g:
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	Fn2647(m, b+2608, b+352, 72920, 1097432)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	Fn2647(m, b+528, b+336, 72848, 1097504)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if 33030144 <= uint32(b+2608) {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+2608)) < 131073 {
		goto h
	}
	Fn936(m, b+2608)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	aC = Fn2628(m, b+320, 72928, 4)
	a = m.M
	if aC == 0 {
		goto t
	}
	p = 195
	y = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	aD = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	D = q + l1
	ci = *(*float64)(unsafe.Add(a, uint32(D)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = ci
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(D)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	Fn2647(m, b+464, b+288, 72432, 1097576)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn2647(m, b+512, b+272, 72336, 1097648)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	Fn2647(m, b+464, b+256, 72936, 1097720)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bD&4294967167 != 67 {
		E = 0
		ai = float64(0)
		goto u
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	Fn2647(m, b+464, b+240, 72936, 1097792)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+464))
	E = aI
	ai = cj
u:
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	Fn2647(m, b+464, b+224, 73064, 1097864)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aj = float64(0)
	bI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bI&4294967167 != 67 {
		F = aD
		ak = aj
		goto v
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bK
	Fn2647(m, b+464, b+208, 73064, 1097936)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+464))
	F = aL
	ak = ck
v:
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	Fn2647(m, b+464, b+192, 72952, 1098008)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if bN&4294967167 != 67 {
		al = aj
		G = 0
		goto w
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	Fn2647(m, b+464, b+176, 72952, 1098080)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+464))
	al = cl
	G = aO
w:
	H = b + 496
	aP = 4
	I = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[4]))))
	r = I * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	if uint32(aQ) <= uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5]))) = k + J
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	aS = 7
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(k)>>4)))) = uint8(aS)
	l = k
y:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(l)
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	n = aV + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aP)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aU)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	K = l + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto z
	}
	N = L
A:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	cm = *(*float64)(unsafe.Add(a, uint32(b)+496))
	d = q + base.I32_trunc_sat_f64_u(cm)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = al
	aW = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aW)
	O = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	if O != 0 {
		goto B
	}
	aX = 0
	aY = m.G0
	e = aY - 32
	m.G0 = e
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[29])))
	s = Fn2607(m, i, i)
	a = m.M
	P = i << 3
	if P == aX {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+a0, t+73168, P)
C:
	if i < 1 {
		goto D
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	u = 73168
	v = a1
	w = a2
E:
	ab = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ab&-8796093022208 != -1618481116086272 {
		Q = w
		goto F
	}
	a3 = Fn2616(m, base.I32_wrap_i64(ab))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(a3)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ac
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bQ
	Fn2613(m, s, v, e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = a4
F:
	R = v + 1
	if i != R {
		u = u + 8
		v = R
		w = Q
		goto E
	}
D:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(s)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	bR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	Fn1489(m, b+464, b+160, 1055240, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
G:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	Fn1722(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == 0 {
		goto H
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
I:
	m.G0 = b + 4656
	return
a:
	return
k:
	ag = base.F64_convert_i32_u(base.B2i32(2 < uint32(j&-5)) & base.B2i32(j&-129 != 67))
	goto p
m:
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(z+at)))
	if g == 0 {
		U = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2517(m, c+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto e
n:
	bg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bh
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	ce = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ce))
	goto e
j:
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	S = a7 + l1
	co = *(*float64)(unsafe.Add(a, uint32(S)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = co
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(S)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	Fn2647(m, b+528, b+64, 72432, 1098152)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	Fn2647(m, b+512, b+48, 72336, 1098224)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	Fn1715(m, b+464, b+32, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
f:
	if x != 7 {
		goto b
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cn) != 0 {
		goto b
	}
	goto j
q:
	if x == 0 {
		goto j
	}
	goto f
t:
	if X&4294967167 != 67 {
		p = 0
		y = float64(0)
		goto i
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	B = Fn2628(m, b+304, 72864, 15)
	a = m.M
	if B != 0 {
		goto J
	}
	C = -61
K:
	if B != 0 {
		goto L
	}
	ah = float64(0)
M:
	p = C
	y = ah
	goto i
J:
	C = base.I32_wrap_i64(X)
	goto K
L:
	ah = ch
	goto M
x:
	aT = Fn2538(m, J, 7)
	a = m.M
	l = aT
	goto y
z:
	N = K
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(O)
	goto G
H:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto I
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a6, b, a7, a8, p, z, n, a9, ba, bb, O, bc, bd, be, bf, P int32
	var bg, bh, bi, bj, bk, Q, R, S, A, r, bl, bm, bn, j, o, T int32
	var bo, U, bp, B, V, W, bq, br, X, Y, bs, Z, bt, C, aa, ab int32
	var bu, ac, ad, bv, ae, bw, D, af, ag, bx, ah, by, bz, E, F, G int32
	var ai, aj, ak, H, s, bA, bB, bC, q, t, al, bD, am, bE, I, an int32
	var ao, bF, bG, ap, bH, bI, bJ int32
	var u, k, bK, J, aq, bL, bM, ar, l, bN, K, as, bO, bP, L, bQ int64
	var bR, at, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, au int64
	var av, aw, ax, ay, v, az, b5, b6, aA, aB, aC, aD, aE, w, aF, b7 int64
	var b8, aG, aH, aI, aJ, aK, x, aL, d, aM, aN, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aO, aP, aQ, aR, aS, aT int64
	var aU, y, aV, i, aW, aX, aY, co, aZ, a0, c, cp, cq int64
	var cr, cs, a1, ct, a2, cu, a3, cv, N, a4, a5, cw, cx, cy, e, f float64
	var g, cz, h float64
	a6 = m.G0
	b = a6 - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a7-(b+720)) < 131073 {
		goto i
	}
	Fn936(m, b+720)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	cr = *(*float64)(unsafe.Add(a, uint32(l6)))
	z = base.I32_trunc_sat_f64_u(cr)
	n = p + z
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(a9) < 3 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ba) < 3 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = *(*int64)(unsafe.Add(a, uint32(p+bb)+16))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
k:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bd) < 3 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(be) < 3 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	l = *(*int64)(unsafe.Add(a, uint32(p+bf)+16))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto z
	}
	L = 1
	N = base.F64_reinterpret_i64(l)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = N
A:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(at+-1) {
		goto B
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto m
	}
c:
	ai = 72
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[4]))))
	H = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	if uint32(bA) <= uint32(s) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))) = s + ak
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(s)>>4)))) = uint8(ai)
	q = s
D:
	t = p + q
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	aO = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	al = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(al)))
	aQ = *(*int64)(unsafe.Add(a, uint32(al)+8))
	aR = aQ + -1
	if 3 < uint64(aR) {
		goto e
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto E
	}
	aS = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aS) {
		goto F
	}
	aT = aS
G:
	y = aT
n:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = bG + q
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	if y == 0 {
		goto H
	}
	aV = y
I:
	*(*int64)(unsafe.Add(a, uint32(ap+bF)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	aW = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(q)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	co = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	Fn636(m, b+672, b+128, b+112, b+96, b+80)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a0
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
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1017(m, b+544, b+64, b+48, b+32, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	Fn2534(m, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
	goto A
o:
	if base.I32_wrap_i64(ar) != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto j
	}
	goto k
d:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(z)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	bL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bL
	Fn1616(m, b+672, b+416, 2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+680)))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ar = bM
	a2 = ct
	goto o
y:
	if k&4398046511104 == 0 {
		goto J
	}
	O = b + 672
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+680)))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+672))
	J = bK
	a1 = cs
K:
	if base.I32_wrap_i64(J) != 0 {
		ar = J
		a2 = a1
		goto o
	}
	goto d
J:
	J = int64(uint64(k)>>43) & 255
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto K
b:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(z)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	bO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bO
	Fn1616(m, b+672, b+400, 2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+672))
	L = bP
	N = cv
	goto l
z:
	if l&4398046511104 == 0 {
		goto L
	}
	P = b + 672
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+672))
	K = bN
	a3 = cu
M:
	if base.I32_wrap_i64(K) != 0 {
		L = K
		N = a3
		goto l
	}
	goto b
L:
	K = int64(uint64(l)>>43) & 255
	a3 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto M
m:
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	Fn2647(m, b+688, b+368, 72696, 1094696)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bW != 1 {
		goto N
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(cw, float64(1)) != 0 {
		goto p
	}
N:
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	Fn2647(m, b+672, b+352, 72696, 1094768)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if bZ != 1 {
		goto O
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(cx, float64(9)) != 0 {
		goto p
	}
O:
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b1
	Fn2647(m, b+672, b+336, 72696, 1094840)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if b2 != 1 {
		goto c
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(cy, float64(11)) != 0 {
		goto c
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	R = 72
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[4]))))
	A = Q * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	if uint32(bl) <= uint32(r) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5]))) = r + S
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(r)>>4)))) = uint8(R)
	j = r
Q:
	o = p + j
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	T = b + 320
	e = *(*float64)(unsafe.Add(a, uint32(T)))
	au = *(*int64)(unsafe.Add(a, uint32(T)+8))
	av = au + -1
	if 3 < uint64(av) {
		goto f
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	aw = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aw) {
		goto S
	}
	ax = aw
T:
	v = ax
q:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	X = br + j
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	if v == 0 {
		goto U
	}
	az = v
V:
	*(*int64)(unsafe.Add(a, uint32(X+bq)+16)) = az
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	Y = b + 304
	f = *(*float64)(unsafe.Add(a, uint32(Y)))
	aA = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto g
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto W
	}
	aC = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aC) {
		goto X
	}
	aD = aC
Y:
	w = aD
r:
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = bu + j
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	if w == 0 {
		goto Z
	}
	aF = w
aa:
	*(*int64)(unsafe.Add(a, uint32(ac+8)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = -2190227162529792
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b8
	ad = b + 288
	g = *(*float64)(unsafe.Add(a, uint32(ad)))
	aG = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	aH = aG + -1
	if 3 < uint64(aH) {
		goto h
	}
	switch base.I32_wrap_i64(aH) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ab
	}
	aI = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aI) {
		goto ac
	}
	aJ = aI
ad:
	x = aJ
s:
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = bx + j
	*(*int32)(unsafe.Add(a, uint32(ah))) = 4
	if x == 0 {
		goto ae
	}
	aL = x
af:
	*(*int64)(unsafe.Add(a, uint32(ah+24)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(o))) = 4
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	cd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	Fn638(m, b+672, l1, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cf
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto ag
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	E = b + 176
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F < 6 {
		goto t
	}
	if F&2147483519 == 67 {
		goto t
	}
	cz = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cz) != 0) != 0 {
		G = E
		goto ah
	}
t:
	G = b + 160
ah:
	ck = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
ai:
	m.G0 = b + 2768
	return
B:
	if at == 0 {
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	bh = Fn2522(m, b+384)
	a = m.M
	if bh == 0 {
		goto c
	}
	goto m
P:
	bn = Fn2538(m, S, R)
	a = m.M
	j = bn
	goto Q
f:
	v = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto q
R:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
aj:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ak:
	v = base.I64_extend_i32_u(W) | -2212217395085312
	goto q
S:
	ax = 9221120237041090560
	goto T
u:
	bo = 0
	U = Fn2516(m, bo, 4)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	B = U + bp
	ay = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(e, float64(0))
	if uint64(ay) < 4294967296 {
		goto al
	}
	V = 2
am:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = V
	W = U
	goto ak
al:
	V = 1
	goto am
U:
	az = -2243003720663040
	goto V
g:
	w = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
W:
	if base.F64_ge(f, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
an:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ao:
	w = base.I64_extend_i32_u(ab) | -2212217395085312
	goto r
X:
	aD = 9221120237041090560
	goto Y
v:
	bs = 0
	Z = Fn2516(m, bs, 4)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	C = Z + bt
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(f, float64(0))
	if uint64(aE) < 4294967296 {
		goto ap
	}
	aa = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	ab = Z
	goto ao
ap:
	aa = 1
	goto aq
Z:
	aF = -2243003720663040
	goto aa
h:
	x = aG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto s
ab:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
ar:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	ag = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
as:
	x = base.I64_extend_i32_u(ag) | -2212217395085312
	goto s
ac:
	aJ = 9221120237041090560
	goto ad
w:
	bv = 0
	ae = Fn2516(m, bv, 4)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	D = ae + bw
	aK = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(aK) < 4294967296 {
		goto at
	}
	af = 2
au:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = af
	ag = ae
	goto as
at:
	af = 1
	goto au
ae:
	aL = -2243003720663040
	goto af
ag:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	goto ai
C:
	bC = Fn2538(m, ak, ai)
	a = m.M
	q = bC
	goto D
e:
	y = aQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
E:
	if base.F64_ge(h, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
av:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	ao = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aw:
	y = base.I64_extend_i32_u(ao) | -2212217395085312
	goto n
F:
	aT = 9221120237041090560
	goto G
x:
	bD = 0
	am = Fn2516(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	I = am + bE
	aU = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(h, float64(0))
	if uint64(aU) < 4294967296 {
		goto ax
	}
	an = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = an
	ao = am
	goto aw
ax:
	an = 1
	goto ay
H:
	aV = -2243003720663040
	goto I
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, Q, l, n, f, i, R, S, T, U, V, W, X int32
	var Y, Z, g, e, aa, d, o, p, ab, h, ac, q, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap int32
	var c, r, s, aq, ar, as, j, at, au, av, aw, ax, ay, t, u, az int64
	var aA, aB, aC, aD, aE, aF, aG, v, w, aH, aI, x, y, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, k, z, aZ int64
	var a0, A, a1, a2, a3, a4, a5, B, a6, a7, a8, C, a9, ba, bb, bc int64
	var bd, be, bf, bg, D, E, bh, bi, bj, bk, F, G, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, H, I, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, J int64
	var bF, bG, bH, bI, bJ, bK, bL, K, L float64
	N = m.G0
	b = N - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+912)) < 131073 {
		goto h
	}
	Fn936(m, b+912)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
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
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	s = 4681157011360972800
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	Fn1729(m, b+800, b+624, b+608)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+808))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = base.B2i32(as == 1) & base.F64_eq(bF, float64(0))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if j == 0 {
		goto c
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = base.I32_trunc_sat_f64_u(bG)
	if j != 7 {
		goto i
	}
	if n == 0 {
		goto c
	}
i:
	f = base.I32_wrap_i64(j)
	if f == 2 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	i = 0
	R = Fn2628(m, b+592, i, i)
	a = m.M
	if R == i {
		goto j
	}
c:
	if l == 0 {
		goto k
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn2647(m, b+880, b+64, 93440, 1155032)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	az = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1722(m, b+768, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2960
	return
a:
	return
d:
	H = 4681160859651670016
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn1201(m, b+848, b+320, b+304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bB
	bE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	Fn1718(m, b+896, b+288, b+272, b+256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	Fn2536(m, 42, 67584)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2536(m, 42, 67584)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if l == 0 {
		goto n
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn2647(m, b+880, b+240, 93440, 1155176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn1722(m, b+768, b+224, b+208, b+192, b+176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	U = Fn2628(m, b+160, 93456, 5)
	a = m.M
	if U == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto m
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn1564(m, b+880, b+144, 93472, b+128, 1155104, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn1718(m, b+896, b+112, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
n:
	if f != 1 {
		goto e
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	g = b + 576
	e = b + 560
	aa = m.G0
	d = aa - 32
	m.G0 = d
	A = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if A != k {
		goto p
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bH = *(*float64)(unsafe.Add(a, uint32(g)))
	bI = *(*float64)(unsafe.Add(a, uint32(e)))
	h = base.B2i32(a1 == 1) & base.F64_eq(bH, bI)
f:
	m.G0 = d + 32
	if h != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	q = ac + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(q)+960)))
	bL = *(*float64)(unsafe.Add(a, uint32(q)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a8
	Fn1719(m, b+688, b+544, b+528)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(C+-1) {
		goto q
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+688))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto d
	}
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	af = Fn2628(m, b+496, 93456, 5)
	a = m.M
	if af == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto l
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	Fn1564(m, b+864, b+480, 93472, b+464, 1155248, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = base.I32_wrap_i64(A)
	if p&-129 != 67 {
		goto s
	}
	if o&-129 == 67 {
		a2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
		a3 = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(d))) = a4
		a5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = a5
		ab = Fn2629(m, d+16, d)
		a = m.M
		h = ab
		goto f
	}
s:
	if p != o {
		h = 0
		goto f
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(g)))
	bK = *(*float64)(unsafe.Add(a, uint32(e)))
	h = base.B2i32(base.I32_trunc_sat_f64_u(bJ) == base.I32_trunc_sat_f64_u(bK))
	goto f
q:
	if C == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ba
	ae = Fn2522(m, b+512)
	a = m.M
	if ae == 0 {
		goto d
	}
	goto e
r:
	if f < 6 {
		goto g
	}
	if base.B2i32(n == 0)&base.B2i32(f == 7) != 0 {
		goto g
	}
	if f|128 == 195 {
		goto g
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	E = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn1160(m, b+848, b+448, b+432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
t:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	bl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	Fn1201(m, b+832, b+416, b+400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	Fn1736(m, b+816, b+384)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	Fn1718(m, b+880, b+368, b+352, b+336)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
g:
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	goto t
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var be, b, bf, bg, bh, bi, bj, S, T, U, bk, V, bl, W, X, C int32
	var p, bm, bn, bo, bp, q, bq, br, r, Y, Z, aa, h, i, bs, ab int32
	var bt, bu, g, bv, n, D, ac, E, bw, bx, by, F, G, H, bz, bA int32
	var ad, ae, bB, s, bC, bD, bE, af, ag, I, t, bF, bG, bH, bI, j int32
	var bJ, ah, u, ai, aj, bK, ak, bL, J, al, am, bM, bN, an, bO, bP int32
	var bQ, ao, ap, aq, K, v, bR, bS, bT, bU, k, bV, ar, w, as, at int32
	var bW, au, bX, L, av, aw, bY, bZ, ax, b0, b1, b2, b3, b4, ay, az int32
	var aA, N, x, b5, b6, b7, o, y, aB, b8, aC, b9, O, aD, aE, ca int32
	var cb, aF, cc, cd, ce, cf, cg, ch, ci int32
	var c, aG, aH, cj, ck, cl, cm, cn, aI, co, cp, cq, cr, cs, ct, cu int64
	var aJ, aK, cv, aL, cw, cx, cy, cz, cA, aM, cB, P, aN, aO, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, aP, aQ, aR, aS, aT, z, aU, cK, cL, cM int64
	var cN, cO, cP, Q, aV, cQ, cR, cS, cT, aW, aX, aY, aZ, a0, A, a1 int64
	var cU, cV, cW, cX, cY, cZ, a2, c0, c1, c2, c3, c4, c5, c6, a3, a4 int64
	var a5, a6, a7, B, a8, a9, c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, ba int64
	var l, bb, R, bc, di, dj, dk, dl, dm, dn, d, bd, e, do, f float64
	be = m.G0
	b = be - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bf-(b+656)) < 131073 {
		goto f
	}
	Fn936(m, b+656)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	c = 0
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
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto o
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	aH = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	Fn1172(m, b+640, b+432, b+416, -1554927784)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if cl == 1 {
		S = b + 640
		goto p
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cn
	Fn1034(m, b+480, b+400)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = b + 480
p:
	l = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
r:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(U | 16384)
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn1564(m, b+512, b+384, 32888, b+368, 1264256, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cs
	di = *(*float64)(unsafe.Add(a, uint32(l3)))
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = b + 624
	bl = 2
	W = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[4]))))
	C = W * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	if uint32(bm) <= uint32(p) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5]))) = p + X
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	bo = 7
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(p)>>4)))) = uint8(bo)
	q = p
t:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(q)
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	r = br + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bl)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Y = q + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto u
	}
	aa = Z
v:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = h + base.I32_trunc_sat_f64_u(dj)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ct)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = di
	dk = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dk
	cu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cu)
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bs)
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if ab != 0 {
		goto w
	}
	bt = 0
	bu = m.G0
	g = bu - 32
	m.G0 = g
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[32])))
	D = Fn2607(m, n, n)
	a = m.M
	ac = n << 3
	if ac == bt {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	bw = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bw, E+100096, ac)
x:
	if n < 1 {
		goto y
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	F = 100096
	G = bx
	H = by
z:
	aJ = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aJ&-8796093022208 != -1618481116086272 {
		ad = H
		goto A
	}
	bz = Fn2616(m, base.I32_wrap_i64(aJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bz)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aK
	cv = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cv
	Fn2613(m, D, G, g)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = bA
A:
	ae = G + 1
	if n != ae {
		F = F + 8
		G = ae
		H = ad
		goto z
	}
y:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(D)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	cw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cy
	Fn1489(m, b+512, b+352, 1064096, b+336)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
B:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cA
	s = h + l1
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2736)))
	dl = *(*float64)(unsafe.Add(a, uint32(s)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	cB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cB
	Fn2647(m, b+512, b+320, 87984, 1264328)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l3))) = aN
	if base.I32_wrap_i64(P) != 7 {
		goto g
	}
	dm = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dm) != 0 {
		goto g
	}
	Fn683(m, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	dn = *(*float64)(unsafe.Add(a, uint32(s)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dn
	if aO == 0 {
		goto C
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	Fn1564(m, b+608, b+64, 87984, b+48, 1264400, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cH
	af = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[4]))))
	I = af * 12
	t = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	bF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	if uint32(bF) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5]))) = t + ag
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	bH = 72
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(t)>>4)))) = uint8(bH)
	j = t
E:
	bJ = 0
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	u = ah + j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	ai = j + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, ah+ai, int32(0), int32(32))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	aj = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(aj)))
	aP = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	aQ = aP + -1
	if 3 < uint64(aQ) {
		goto c
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto F
	}
	aR = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aR) {
		goto G
	}
	aS = aR
H:
	z = aS
h:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	an = bN + j
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	if z == 0 {
		goto I
	}
	aU = z
J:
	*(*int64)(unsafe.Add(a, uint32(an+bM)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(h+j))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(j)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if bO == 0 {
		goto K
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	Fn1564(m, b+512, b+16, 89032, b, 1264472, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 2704
	return
a:
	return
L:
	Fn2536(m, 42, 67584)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2536(m, 42, 67584)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2536(m, 42, 67584)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2536(m, 42, 67584)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		T = 0
		goto M
	}
	bb = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bb)), l)
	if base.F64_lt(R, float64(0)) != 0 {
		goto N
	}
	bc = R
O:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bc))
M:
	U = T
	goto r
N:
	bc = base.F64_add(R, bb)
	goto O
s:
	bp = Fn2538(m, X, 7)
	a = m.M
	q = bp
	goto t
u:
	aa = Y
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ab)
	goto B
g:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cP
	Fn2647(m, b+512, b+304, 89032, 1264544)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	*(*int64)(unsafe.Add(a, uint32(l4))) = aV
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = Q
	bd = *(*float64)(unsafe.Add(a, uint32(l4)))
	ao = base.I32_wrap_i64(Q)
	if ao == 72 {
		goto P
	}
	if ao != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		goto i
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[4]))))
	K = ap * 12
	v = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	if uint32(bR) <= uint32(v) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))) = v + aq
	bS = *(*int32)(unsafe.Add(a, _consts[7]))
	bT = 72
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(v)>>4)))) = uint8(bT)
	k = v
R:
	bV = 0
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	w = ar + k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	as = k + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, ar+as, int32(0), int32(32))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cT
	at = b + 176
	e = *(*float64)(unsafe.Add(a, uint32(at)))
	aW = *(*int64)(unsafe.Add(a, uint32(at)+8))
	aX = aW + -1
	if 3 < uint64(aX) {
		goto d
	}
	switch base.I32_wrap_i64(aX) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto S
	}
	aY = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aY) {
		goto T
	}
	aZ = aY
U:
	A = aZ
j:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = bZ + k
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	if A == 0 {
		goto V
	}
	a1 = A
W:
	*(*int64)(unsafe.Add(a, uint32(ax+bY)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(h+k))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(k)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if b0 == 0 {
		goto L
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	Fn1564(m, b+576, b+160, 89032, b+144, 1264616, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
D:
	bI = Fn2538(m, ag, 72)
	a = m.M
	j = bI
	goto E
c:
	z = aP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
F:
	if base.F64_ge(d, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
X:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	am = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Y:
	z = base.I64_extend_i32_u(am) | -2212217395085312
	goto h
G:
	aS = 9221120237041090560
	goto H
k:
	bK = 0
	ak = Fn2516(m, bK, 4)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	J = ak + bL
	aT = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(d, float64(0))
	if uint64(aT) < 4294967296 {
		goto Z
	}
	al = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = al
	am = ak
	goto Y
Z:
	al = 1
	goto aa
I:
	aU = -2243003720663040
	goto J
i:
	da = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = db
	Fn2647(m, b+544, b+128, 68536, 1475648)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dh
	Fn1715(m, b+608, b+112, b+96, b+80)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bd))+12))
	if b2 == 0 {
		goto ab
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cZ
	Fn2647(m, b+512, b+288, 68536, 1264688)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = do
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c4
	Fn1715(m, b+592, b+272, b+256, b+240)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
Q:
	bU = Fn2538(m, aq, 72)
	a = m.M
	k = bU
	goto R
d:
	A = aW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
S:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
ac:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ad:
	A = base.I64_extend_i32_u(aw) | -2212217395085312
	goto j
T:
	aZ = 9221120237041090560
	goto U
l:
	bW = 0
	au = Fn2516(m, bW, 4)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	L = au + bX
	a0 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(e, float64(0))
	if uint64(a0) < 4294967296 {
		goto ae
	}
	av = 2
af:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = av
	aw = au
	goto ad
ae:
	av = 1
	goto af
V:
	a1 = -2243003720663040
	goto W
ab:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	az = 72
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[4]))))
	N = ay * 12
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	if uint32(b5) <= uint32(x) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5]))) = x + aA
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(x)>>4)))) = uint8(az)
	o = x
ah:
	y = h + o
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c6
	aB = b + 224
	f = *(*float64)(unsafe.Add(a, uint32(aB)))
	a3 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto e
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ai
	}
	a5 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(a5) {
		goto aj
	}
	a6 = a5
ak:
	B = a6
m:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = cb + o
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
	if B == 0 {
		goto al
	}
	a8 = B
am:
	*(*int64)(unsafe.Add(a, uint32(aF+ca)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(o)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	Fn1169(m, b+592, b+208, b+192)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
ag:
	b7 = Fn2538(m, aA, az)
	a = m.M
	o = b7
	goto ah
e:
	B = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
ai:
	if base.F64_ge(f, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
an:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ao:
	B = base.I64_extend_i32_u(aE) | -2212217395085312
	goto m
aj:
	a6 = 9221120237041090560
	goto ak
n:
	b8 = 0
	aC = Fn2516(m, b8, 4)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	O = aC + b9
	a7 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(f, float64(0))
	if uint64(a7) < 4294967296 {
		goto ap
	}
	aD = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aD
	aE = aC
	goto ao
ap:
	aD = 1
	goto aq
al:
	a8 = -2243003720663040
	goto am
}
func Fn731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b4, b, b5, b6, ah, v, b7, b8, O, w, b9, c, aS, aT, ca, ai int32
	var P, x, cb, d, aU, aV, cc, aj, Q, y, cd, e, aW, aX, ce, ak int32
	var R, z, cf, f, aY, aZ, cg, al, S, A, ch, g, a0, a1, ci, am int32
	var T, B, cj, h, a2, a3, ck, an, U, C, cl, i, a4, a5, cm, ao int32
	var V, D, cn, j, a6, a7, co, ap, W, E, cp, k, a8, a9, cq, aq int32
	var X, F, cr, l, ba, bb, cs, ar, Y, G, ct, n, bc, bd, cu, as int32
	var Z, H, cv, o, be, bf, cw, at, aa, I, cx, p, bg, bh, cy, au int32
	var ab, J, cz, q, bi, bj, cA, av, ac, K, cB, r, bk, bl, cC, aw int32
	var ad, L, cD, s, bm, bn, cE, ax, ae, bo, N, cF, t, bp, bq, cG int32
	var ay, af, cH, u, br, bs, cI, az int32
	var ag, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX float64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd float64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt float64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ float64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS float64
	var bt, aA, bu, dT, dU, bv, dV, dW, dX, dY, dZ, aB, bw, d0, d1, bx int64
	var d2, d3, d4, d5, d6, aC, by, d7, d8, bz, d9, ea, eb, ec, ed, aD int64
	var bA, ee, ef, bB, eg, eh, ei, ej, ek, aE, bC, el, em, bD, en, eo int64
	var ep, eq, er, aF, bE, es, et, bF, eu, ev, ew, ex, ey, aG, bG, ez int64
	var eA, bH, eB, eC, eD, eE, eF, aH, bI, eG, eH, bJ, eI, eJ, eK, eL int64
	var eM, aI, bK, eN, eO, bL, eP, eQ, eR, eS, eT, aJ, bM, eU, eV, bN int64
	var eW, eX, eY, eZ, e0, aK, bO, e1, e2, bP, e3, e4, e5, e6, e7, aL int64
	var bQ, e8, e9, bR, fa, fb, fc, fd, fe, aM, bS, ff, fg, bT, fh, fi int64
	var fj, fk, fl, aN, bU, fm, fn, bV, fo, fp, fq, fr, fs, aO, bW, ft int64
	var fu, bX, fv, fw, fx, fy, fz, aP, bY, fA, fB, bZ, fC, fD, fE, fF int64
	var fG, aQ, b0, fH, fI, b1, fJ, fK, fL, fM, fN, aR, b2, fO, fP, b3 int64
	var fQ, fR, fS, fT, fU, fV, fW int64
	_, _ = b7, b8
	b4 = m.G0
	b = b4 - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b5-(b+864)) < 131073 {
		goto v
	}
	Fn936(m, b+864)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto z
	}
v:
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt != 1 {
		goto A
	}
	if base.F64_eq(ag, float64(2)) != 0 {
		goto w
	}
	if base.F64_eq(ag, float64(8)) != 0 {
		goto x
	}
	if base.F64_eq(ag, float64(32)) != 0 {
		goto y
	}
	if base.F64_ne(ag, float64(256)) != 0 {
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4638707616191610880
b:
	fV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fW
	m.G0 = b + 2912
	return
z:
	return
B:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4625196817309499392
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4616189618054758400
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4607182418800017408
	goto b
c:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	bu = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	O = b + 560
	w = b + 544
	b9 = m.G0
	c = b9 - 32
	m.G0 = c
	bv = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if bv != aA {
		goto C
	}
	dV = *(*int64)(unsafe.Add(a, uint32(w)+8))
	cJ = *(*float64)(unsafe.Add(a, uint32(O)))
	cK = *(*float64)(unsafe.Add(a, uint32(w)))
	ai = base.B2i32(dV == 1) & base.F64_eq(cJ, cK)
d:
	m.G0 = c + 32
	if ai != 0 {
		goto a
	}
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aB
	bw = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	P = b + 528
	x = b + 512
	cb = m.G0
	d = cb - 32
	m.G0 = d
	bx = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if bx != aB {
		goto D
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cN = *(*float64)(unsafe.Add(a, uint32(P)))
	cO = *(*float64)(unsafe.Add(a, uint32(x)))
	aj = base.B2i32(d2 == 1) & base.F64_eq(cN, cO)
e:
	m.G0 = d + 32
	if aj != 0 {
		goto a
	}
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aC
	by = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = by
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	Q = b + 496
	y = b + 480
	cd = m.G0
	e = cd - 32
	m.G0 = e
	bz = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if bz != aC {
		goto E
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	cR = *(*float64)(unsafe.Add(a, uint32(Q)))
	cS = *(*float64)(unsafe.Add(a, uint32(y)))
	ak = base.B2i32(d9 == 1) & base.F64_eq(cR, cS)
f:
	m.G0 = e + 32
	if ak != 0 {
		goto a
	}
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	bA = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	R = b + 464
	z = b + 448
	cf = m.G0
	f = cf - 32
	m.G0 = f
	bB = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if bB != aD {
		goto F
	}
	eg = *(*int64)(unsafe.Add(a, uint32(z)+8))
	cV = *(*float64)(unsafe.Add(a, uint32(R)))
	cW = *(*float64)(unsafe.Add(a, uint32(z)))
	al = base.B2i32(eg == 1) & base.F64_eq(cV, cW)
g:
	m.G0 = f + 32
	if al != 0 {
		goto a
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aE
	bC = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bC
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	S = b + 432
	A = b + 416
	ch = m.G0
	g = ch - 32
	m.G0 = g
	bD = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if bD != aE {
		goto G
	}
	en = *(*int64)(unsafe.Add(a, uint32(A)+8))
	cZ = *(*float64)(unsafe.Add(a, uint32(S)))
	c0 = *(*float64)(unsafe.Add(a, uint32(A)))
	am = base.B2i32(en == 1) & base.F64_eq(cZ, c0)
h:
	m.G0 = g + 32
	if am != 0 {
		goto a
	}
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
	bE = 4670232813583204352
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	T = b + 400
	B = b + 384
	cj = m.G0
	h = cj - 32
	m.G0 = h
	bF = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if bF != aF {
		goto H
	}
	eu = *(*int64)(unsafe.Add(a, uint32(B)+8))
	c3 = *(*float64)(unsafe.Add(a, uint32(T)))
	c4 = *(*float64)(unsafe.Add(a, uint32(B)))
	an = base.B2i32(eu == 1) & base.F64_eq(c3, c4)
i:
	m.G0 = h + 32
	if an != 0 {
		goto a
	}
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	bG = 4674736413210574848
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	ez = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	U = b + 368
	C = b + 352
	cl = m.G0
	i = cl - 32
	m.G0 = i
	bH = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if bH != aG {
		goto I
	}
	eB = *(*int64)(unsafe.Add(a, uint32(C)+8))
	c7 = *(*float64)(unsafe.Add(a, uint32(U)))
	c8 = *(*float64)(unsafe.Add(a, uint32(C)))
	ao = base.B2i32(eB == 1) & base.F64_eq(c7, c8)
j:
	m.G0 = i + 32
	if ao != 0 {
		goto a
	}
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	bI = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
	eG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	V = b + 336
	D = b + 320
	cn = m.G0
	j = cn - 32
	m.G0 = j
	bJ = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if bJ != aH {
		goto J
	}
	eI = *(*int64)(unsafe.Add(a, uint32(D)+8))
	db = *(*float64)(unsafe.Add(a, uint32(V)))
	dc = *(*float64)(unsafe.Add(a, uint32(D)))
	ap = base.B2i32(eI == 1) & base.F64_eq(db, dc)
k:
	m.G0 = j + 32
	if ap != 0 {
		goto a
	}
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	bK = 4683743612465315840
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	W = b + 304
	E = b + 288
	cp = m.G0
	k = cp - 32
	m.G0 = k
	bL = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if bL != aI {
		goto K
	}
	eP = *(*int64)(unsafe.Add(a, uint32(E)+8))
	df = *(*float64)(unsafe.Add(a, uint32(W)))
	dg = *(*float64)(unsafe.Add(a, uint32(E)))
	aq = base.B2i32(eP == 1) & base.F64_eq(df, dg)
l:
	m.G0 = k + 32
	if aq != 0 {
		goto a
	}
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	bM = 4688247212092686336
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bM
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	X = b + 272
	F = b + 256
	cr = m.G0
	l = cr - 32
	m.G0 = l
	bN = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if bN != aJ {
		goto L
	}
	eW = *(*int64)(unsafe.Add(a, uint32(F)+8))
	dj = *(*float64)(unsafe.Add(a, uint32(X)))
	dk = *(*float64)(unsafe.Add(a, uint32(F)))
	ar = base.B2i32(eW == 1) & base.F64_eq(dj, dk)
m:
	m.G0 = l + 32
	if ar != 0 {
		goto a
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	bO = 4692750811720056832
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bO
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Y = b + 240
	G = b + 224
	ct = m.G0
	n = ct - 32
	m.G0 = n
	bP = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if bP != aK {
		goto M
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	dn = *(*float64)(unsafe.Add(a, uint32(Y)))
	do = *(*float64)(unsafe.Add(a, uint32(G)))
	as = base.B2i32(e3 == 1) & base.F64_eq(dn, do)
n:
	m.G0 = n + 32
	if as != 0 {
		goto a
	}
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	bQ = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	Z = b + 208
	H = b + 192
	cv = m.G0
	o = cv - 32
	m.G0 = o
	bR = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if bR != aL {
		goto N
	}
	fa = *(*int64)(unsafe.Add(a, uint32(H)+8))
	dr = *(*float64)(unsafe.Add(a, uint32(Z)))
	ds = *(*float64)(unsafe.Add(a, uint32(H)))
	at = base.B2i32(fa == 1) & base.F64_eq(dr, ds)
o:
	m.G0 = o + 32
	if at != 0 {
		goto a
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	bS = 4701758010974797824
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bS
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	aa = b + 176
	I = b + 160
	cx = m.G0
	p = cx - 32
	m.G0 = p
	bT = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if bT != aM {
		goto O
	}
	fh = *(*int64)(unsafe.Add(a, uint32(I)+8))
	dv = *(*float64)(unsafe.Add(a, uint32(aa)))
	dw = *(*float64)(unsafe.Add(a, uint32(I)))
	au = base.B2i32(fh == 1) & base.F64_eq(dv, dw)
p:
	m.G0 = p + 32
	if au != 0 {
		goto a
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	bU = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	fm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	ab = b + 144
	J = b + 128
	cz = m.G0
	q = cz - 32
	m.G0 = q
	bV = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if bV != aN {
		goto P
	}
	fo = *(*int64)(unsafe.Add(a, uint32(J)+8))
	dz = *(*float64)(unsafe.Add(a, uint32(ab)))
	dA = *(*float64)(unsafe.Add(a, uint32(J)))
	av = base.B2i32(fo == 1) & base.F64_eq(dz, dA)
q:
	m.G0 = q + 32
	if av != 0 {
		goto a
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	bW = 4710765210229538816
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	ac = b + 112
	K = b + 96
	cB = m.G0
	r = cB - 32
	m.G0 = r
	bX = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if bX != aO {
		goto Q
	}
	fv = *(*int64)(unsafe.Add(a, uint32(K)+8))
	dD = *(*float64)(unsafe.Add(a, uint32(ac)))
	dE = *(*float64)(unsafe.Add(a, uint32(K)))
	aw = base.B2i32(fv == 1) & base.F64_eq(dD, dE)
r:
	m.G0 = r + 32
	if aw != 0 {
		goto a
	}
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aP
	bY = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bY
	fA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	ad = b + 80
	L = b + 64
	cD = m.G0
	s = cD - 32
	m.G0 = s
	bZ = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if bZ != aP {
		goto R
	}
	fC = *(*int64)(unsafe.Add(a, uint32(L)+8))
	dH = *(*float64)(unsafe.Add(a, uint32(ad)))
	dI = *(*float64)(unsafe.Add(a, uint32(L)))
	ax = base.B2i32(fC == 1) & base.F64_eq(dH, dI)
s:
	m.G0 = s + 32
	if ax != 0 {
		goto a
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	b0 = 4719772409484279808
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	fH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	ae = b + 48
	bo = 32
	N = b + bo
	cF = m.G0
	t = cF - bo
	m.G0 = t
	b1 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if b1 != aQ {
		goto S
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(N)+8))
	dL = *(*float64)(unsafe.Add(a, uint32(ae)))
	dM = *(*float64)(unsafe.Add(a, uint32(N)))
	ay = base.B2i32(fJ == 1) & base.F64_eq(dL, dM)
t:
	m.G0 = t + 32
	if ay != 0 {
		goto a
	}
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	b2 = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	fO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fP
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	af = b + 16
	cH = m.G0
	u = cH - 32
	m.G0 = u
	b3 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if b3 != aR {
		goto T
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dP = *(*float64)(unsafe.Add(a, uint32(af)))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)))
	az = base.B2i32(fQ == 1) & base.F64_eq(dP, dQ)
u:
	m.G0 = u + 32
	if az == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4728779608739020800
	goto b
A:
	ah = base.I32_trunc_sat_f64_u(ag)
	v = base.I32_wrap_i64(bt)
	b7 = base.B2i32(v != 1)
	if v != 1 {
		goto U
	}
	if ah == 2 {
		goto w
	}
U:
	if v != 1 {
		goto V
	}
	if ah == 8 {
		goto x
	}
V:
	b8 = base.B2i32(v != 1)
	if v != 1 {
		goto W
	}
	if ah == 32 {
		goto y
	}
W:
	if v != 1 {
		goto c
	}
	if ah == 256 {
		goto a
	}
	goto c
C:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = base.I32_wrap_i64(bv)
	if aT&-129 != 67 {
		goto X
	}
	if aS&-129 == 67 {
		dW = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = dW
		dX = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = dX
		dY = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(c))) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = dZ
		ca = Fn2629(m, c+16, c)
		a = m.M
		ai = ca
		goto d
	}
X:
	if aT != aS {
		ai = 0
		goto d
	}
	cL = *(*float64)(unsafe.Add(a, uint32(O)))
	cM = *(*float64)(unsafe.Add(a, uint32(w)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(cL) == base.I32_trunc_sat_f64_u(cM))
	goto d
D:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aV = base.I32_wrap_i64(bx)
	if aV&-129 != 67 {
		goto Y
	}
	if aU&-129 == 67 {
		d3 = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = d4
		d5 = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(d))) = d5
		d6 = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = d6
		cc = Fn2629(m, d+16, d)
		a = m.M
		aj = cc
		goto e
	}
Y:
	if aV != aU {
		aj = 0
		goto e
	}
	cP = *(*float64)(unsafe.Add(a, uint32(P)))
	cQ = *(*float64)(unsafe.Add(a, uint32(x)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(cP) == base.I32_trunc_sat_f64_u(cQ))
	goto e
E:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aX = base.I32_wrap_i64(bz)
	if aX&-129 != 67 {
		goto Z
	}
	if aW&-129 == 67 {
		ea = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ec
		ed = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ed
		ce = Fn2629(m, e+16, e)
		a = m.M
		ak = ce
		goto f
	}
Z:
	if aX != aW {
		ak = 0
		goto f
	}
	cT = *(*float64)(unsafe.Add(a, uint32(Q)))
	cU = *(*float64)(unsafe.Add(a, uint32(y)))
	ak = base.B2i32(base.I32_trunc_sat_f64_u(cT) == base.I32_trunc_sat_f64_u(cU))
	goto f
F:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aZ = base.I32_wrap_i64(bB)
	if aZ&-129 != 67 {
		goto aa
	}
	if aY&-129 == 67 {
		eh = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = eh
		ei = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = ei
		ej = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(f))) = ej
		ek = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ek
		cg = Fn2629(m, f+16, f)
		a = m.M
		al = cg
		goto g
	}
aa:
	if aZ != aY {
		al = 0
		goto g
	}
	cX = *(*float64)(unsafe.Add(a, uint32(R)))
	cY = *(*float64)(unsafe.Add(a, uint32(z)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(cX) == base.I32_trunc_sat_f64_u(cY))
	goto g
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a1 = base.I32_wrap_i64(bD)
	if a1&-129 != 67 {
		goto ab
	}
	if a0&-129 == 67 {
		eo = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = eo
		ep = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = ep
		eq = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(g))) = eq
		er = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = er
		ci = Fn2629(m, g+16, g)
		a = m.M
		am = ci
		goto h
	}
ab:
	if a1 != a0 {
		am = 0
		goto h
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(S)))
	c2 = *(*float64)(unsafe.Add(a, uint32(A)))
	am = base.B2i32(base.I32_trunc_sat_f64_u(c1) == base.I32_trunc_sat_f64_u(c2))
	goto h
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a3 = base.I32_wrap_i64(bF)
	if a3&-129 != 67 {
		goto ac
	}
	if a2&-129 == 67 {
		ev = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ey
		ck = Fn2629(m, h+16, h)
		a = m.M
		an = ck
		goto i
	}
ac:
	if a3 != a2 {
		an = 0
		goto i
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(T)))
	c6 = *(*float64)(unsafe.Add(a, uint32(B)))
	an = base.B2i32(base.I32_trunc_sat_f64_u(c5) == base.I32_trunc_sat_f64_u(c6))
	goto i
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a5 = base.I32_wrap_i64(bH)
	if a5&-129 != 67 {
		goto ad
	}
	if a4&-129 == 67 {
		eC = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(i))) = eE
		eF = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = eF
		cm = Fn2629(m, i+16, i)
		a = m.M
		ao = cm
		goto j
	}
ad:
	if a5 != a4 {
		ao = 0
		goto j
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(U)))
	da = *(*float64)(unsafe.Add(a, uint32(C)))
	ao = base.B2i32(base.I32_trunc_sat_f64_u(c9) == base.I32_trunc_sat_f64_u(da))
	goto j
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a7 = base.I32_wrap_i64(bJ)
	if a7&-129 != 67 {
		goto ae
	}
	if a6&-129 == 67 {
		eJ = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = eJ
		eK = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = eK
		eL = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(j))) = eL
		eM = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = eM
		co = Fn2629(m, j+16, j)
		a = m.M
		ap = co
		goto k
	}
ae:
	if a7 != a6 {
		ap = 0
		goto k
	}
	dd = *(*float64)(unsafe.Add(a, uint32(V)))
	de = *(*float64)(unsafe.Add(a, uint32(D)))
	ap = base.B2i32(base.I32_trunc_sat_f64_u(dd) == base.I32_trunc_sat_f64_u(de))
	goto k
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a9 = base.I32_wrap_i64(bL)
	if a9&-129 != 67 {
		goto af
	}
	if a8&-129 == 67 {
		eQ = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = eQ
		eR = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = eR
		eS = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(k))) = eS
		eT = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = eT
		cq = Fn2629(m, k+16, k)
		a = m.M
		aq = cq
		goto l
	}
af:
	if a9 != a8 {
		aq = 0
		goto l
	}
	dh = *(*float64)(unsafe.Add(a, uint32(W)))
	di = *(*float64)(unsafe.Add(a, uint32(E)))
	aq = base.B2i32(base.I32_trunc_sat_f64_u(dh) == base.I32_trunc_sat_f64_u(di))
	goto l
L:
	ba = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bb = base.I32_wrap_i64(bN)
	if bb&-129 != 67 {
		goto ag
	}
	if ba&-129 == 67 {
		eX = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = eY
		eZ = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(l))) = eZ
		e0 = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = e0
		cs = Fn2629(m, l+16, l)
		a = m.M
		ar = cs
		goto m
	}
ag:
	if bb != ba {
		ar = 0
		goto m
	}
	dl = *(*float64)(unsafe.Add(a, uint32(X)))
	dm = *(*float64)(unsafe.Add(a, uint32(F)))
	ar = base.B2i32(base.I32_trunc_sat_f64_u(dl) == base.I32_trunc_sat_f64_u(dm))
	goto m
M:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bd = base.I32_wrap_i64(bP)
	if bd&-129 != 67 {
		goto ah
	}
	if bc&-129 == 67 {
		e4 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = e4
		e5 = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = e5
		e6 = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(n))) = e6
		e7 = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = e7
		cu = Fn2629(m, n+16, n)
		a = m.M
		as = cu
		goto n
	}
ah:
	if bd != bc {
		as = 0
		goto n
	}
	dp = *(*float64)(unsafe.Add(a, uint32(Y)))
	dq = *(*float64)(unsafe.Add(a, uint32(G)))
	as = base.B2i32(base.I32_trunc_sat_f64_u(dp) == base.I32_trunc_sat_f64_u(dq))
	goto n
N:
	be = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bf = base.I32_wrap_i64(bR)
	if bf&-129 != 67 {
		goto ai
	}
	if be&-129 == 67 {
		fb = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = fb
		fc = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(o))) = fd
		fe = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = fe
		cw = Fn2629(m, o+16, o)
		a = m.M
		at = cw
		goto o
	}
ai:
	if bf != be {
		at = 0
		goto o
	}
	dt = *(*float64)(unsafe.Add(a, uint32(Z)))
	du = *(*float64)(unsafe.Add(a, uint32(H)))
	at = base.B2i32(base.I32_trunc_sat_f64_u(dt) == base.I32_trunc_sat_f64_u(du))
	goto o
O:
	bg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bh = base.I32_wrap_i64(bT)
	if bh&-129 != 67 {
		goto aj
	}
	if bg&-129 == 67 {
		fi = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = fj
		fk = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(p))) = fk
		fl = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fl
		cy = Fn2629(m, p+16, p)
		a = m.M
		au = cy
		goto p
	}
aj:
	if bh != bg {
		au = 0
		goto p
	}
	dx = *(*float64)(unsafe.Add(a, uint32(aa)))
	dy = *(*float64)(unsafe.Add(a, uint32(I)))
	au = base.B2i32(base.I32_trunc_sat_f64_u(dx) == base.I32_trunc_sat_f64_u(dy))
	goto p
P:
	bi = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bj = base.I32_wrap_i64(bV)
	if bj&-129 != 67 {
		goto ak
	}
	if bi&-129 == 67 {
		fp = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = fp
		fq = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = fq
		fr = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = fr
		fs = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fs
		cA = Fn2629(m, q+16, q)
		a = m.M
		av = cA
		goto q
	}
ak:
	if bj != bi {
		av = 0
		goto q
	}
	dB = *(*float64)(unsafe.Add(a, uint32(ab)))
	dC = *(*float64)(unsafe.Add(a, uint32(J)))
	av = base.B2i32(base.I32_trunc_sat_f64_u(dB) == base.I32_trunc_sat_f64_u(dC))
	goto q
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bl = base.I32_wrap_i64(bX)
	if bl&-129 != 67 {
		goto al
	}
	if bk&-129 == 67 {
		fw = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = fx
		fy = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(r))) = fy
		fz = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = fz
		cC = Fn2629(m, r+16, r)
		a = m.M
		aw = cC
		goto r
	}
al:
	if bl != bk {
		aw = 0
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(ac)))
	dG = *(*float64)(unsafe.Add(a, uint32(K)))
	aw = base.B2i32(base.I32_trunc_sat_f64_u(dF) == base.I32_trunc_sat_f64_u(dG))
	goto r
R:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bn = base.I32_wrap_i64(bZ)
	if bn&-129 != 67 {
		goto am
	}
	if bm&-129 == 67 {
		fD = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = fE
		fF = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(s))) = fF
		fG = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = fG
		cE = Fn2629(m, s+16, s)
		a = m.M
		ax = cE
		goto s
	}
am:
	if bn != bm {
		ax = 0
		goto s
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(ad)))
	dK = *(*float64)(unsafe.Add(a, uint32(L)))
	ax = base.B2i32(base.I32_trunc_sat_f64_u(dJ) == base.I32_trunc_sat_f64_u(dK))
	goto s
S:
	bp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bq = base.I32_wrap_i64(b1)
	if bq&-129 != 67 {
		goto an
	}
	if bp&-129 == 67 {
		fK = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = fK
		fL = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = fL
		fM = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(t))) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = fN
		cG = Fn2629(m, t+16, t)
		a = m.M
		ay = cG
		goto t
	}
an:
	if bq != bp {
		ay = 0
		goto t
	}
	dN = *(*float64)(unsafe.Add(a, uint32(ae)))
	dO = *(*float64)(unsafe.Add(a, uint32(N)))
	ay = base.B2i32(base.I32_trunc_sat_f64_u(dN) == base.I32_trunc_sat_f64_u(dO))
	goto t
T:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = base.I32_wrap_i64(b3)
	if bs&-129 != 67 {
		goto ao
	}
	if br&-129 == 67 {
		fR = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(u))) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = fU
		cI = Fn2629(m, u+16, u)
		a = m.M
		az = cI
		goto u
	}
ao:
	if bs != br {
		az = 0
		goto u
	}
	dR = *(*float64)(unsafe.Add(a, uint32(af)))
	dS = *(*float64)(unsafe.Add(a, uint32(b)))
	az = base.B2i32(base.I32_trunc_sat_f64_u(dR) == base.I32_trunc_sat_f64_u(dS))
	goto u
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, b, at, au, av, c, j, u, aw, ax, ay, az, aA, aB, aC, aD int32
	var v, w, x, y, k, z, aE, i, l, A, aF, aG, B, C, aH, D int32
	var E, aI, F, G, H, aJ, aK, I, J, aL, aM int32
	var d, K, aN, aO, aP, aQ, aR, aS, L, N, aT, aU, O, P, Q, R int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, S, a3, a4, T, a5, a6, a7, a8 int64
	var U, a9, ba, bb, bc, V, bd, be, W, bf, bg, bh, bi, bj, X, Y int64
	var Z, aa, bk, bl, bm, bn, bo, bp, ab int64
	var n, ac, ad, ae, bq, br, bs, af, bt, e, ag, o, ah, p, ai, q float64
	var aj, ak, bu, f, al, r, am, an, bv, g, ao, s, ap, h, aq, t float64
	var ar, bw, bx, by float64
	as = m.G0
	b = as - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+560)) < 131073 {
		goto g
	}
	Fn936(m, b+560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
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
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	c = av + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = n
	ac = base.F64_convert_i32_u(l1)
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K != 1 {
		goto i
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(ad, n) != 0 {
		goto e
	}
b:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	Fn2647(m, b+544, b+336, 90544, 1137608)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if az != 7 {
		goto h
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bq) == 0 {
		goto j
	}
h:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = N
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	Fn89(m, b+2608, l1, b+320, b+304)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	br = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = br
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	bs = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bs
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	Fn153(m, b+2608, l1, b+288, b+272, b+256, b+240)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	Fn729(m, b+2608, b+224, b+208)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	af = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = af
	if S == 1 {
		e = af
		goto k
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	Fn1034(m, b+2608, b+192)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	e = bt
k:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
m:
	x = w & 2
	if x != 0 {
		goto n
	}
	y = 1
	i = int32(uint32(x)>>(uint(y)%32)) ^ y
d:
	if i == 0 {
		goto o
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = q
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U != 1 {
		goto p
	}
	if l != 1 {
		goto c
	}
	if base.F64_eq(aj, q) != 0 {
		goto f
	}
c:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn752(m, b+2608, l1, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
o:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2624
	return
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	if ax != 1 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if base.F64_ne(ae, float64(2))&base.F64_ne(ae, float64(9)) == 0 {
		goto h
	}
	goto b
i:
	u = base.I32_wrap_i64(K)
	if u&-129 != 67 {
		goto q
	}
	if j&127 == 67 {
		goto r
	}
q:
	if u != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	goto b
r:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aw = Fn2629(m, b+368, b+352)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto e
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		v = 0
		goto s
	}
	ag = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ag)), e)
	if base.F64_lt(o, float64(0)) != 0 {
		goto t
	}
	ah = o
u:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
s:
	w = v
	goto m
t:
	ah = base.F64_add(o, ag)
	goto u
n:
	p = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = p
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if T == 1 {
		i = base.B2i32(k != 1) | base.F64_ne(ai, p)
		goto d
	}
	z = base.I32_wrap_i64(T)
	if z&-129 != 67 {
		goto v
	}
	if k&127 == 67 {
		a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
		a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
		a7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
		a8 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
		aE = Fn2629(m, b+176, b+160)
		a = m.M
		i = base.B2i32(aE == 0)
		goto d
	}
v:
	if z != k {
		i = 1
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(ai) != base.I32_trunc_sat_f64_u(p))
	goto d
f:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	ak = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ak
	if V == 1 {
		f = ak
		goto w
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	Fn1034(m, b+2608, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	f = bu
w:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
y:
	if C&2 != 0 {
		goto z
	}
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = an
	if W == 1 {
		g = an
		goto A
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	Fn1034(m, b+2608, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	g = bv
A:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
C:
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bh == 1 {
		F = l4
		goto D
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	Fn1034(m, b+400, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = b + 400
D:
	h = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
F:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = base.F64_convert_i32_s(H | E)
z:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	I = 1
	bw = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	J = base.B2i32(aK == I) & base.F64_eq(bw, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(J)
	if J != I {
		goto c
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	bx = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bx
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	by = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = by
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn153(m, b+480, l1, b+64, b+48, b+32, b+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
p:
	A = base.I32_wrap_i64(U)
	if A&-129 != 67 {
		goto G
	}
	if l&127 == 67 {
		goto H
	}
G:
	if A != l {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(q) {
		goto f
	}
	goto c
H:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	aF = Fn2629(m, b+144, b+128)
	a = m.M
	if aF == 0 {
		goto c
	}
	goto f
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		B = 0
		goto I
	}
	al = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), al)), f)
	if base.F64_lt(r, float64(0)) != 0 {
		goto J
	}
	am = r
K:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
I:
	C = B
	goto y
J:
	am = base.F64_add(r, al)
	goto K
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		D = 0
		goto L
	}
	ao = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ao)), g)
	if base.F64_lt(s, float64(0)) != 0 {
		goto M
	}
	ap = s
N:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
L:
	E = D
	goto C
M:
	ap = base.F64_add(s, ao)
	goto N
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		G = 0
		goto O
	}
	aq = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aq)), h)
	if base.F64_lt(t, float64(0)) != 0 {
		goto P
	}
	ar = t
Q:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
O:
	H = G
	goto F
P:
	ar = base.F64_add(t, aq)
	goto Q
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, i, R, S, T, U, V, W, X, Y, j, Z, aa int32
	var e, ab, ac, f, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, l, aA, aB, aC int64
	var aD, aE, aF, aG, aH, h, n, c, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, o, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, p, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, q int64
	var g, bk, r, s, t, u, bl, v, w float64
	_ = B
	x = m.G0
	b = x - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+752)) < 131073 {
		goto e
	}
	Fn936(m, b+752)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	Fn2647(m, b+704, b+576, 87808, 1194776)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	B = base.B2i32(f != 1)
	if f != 1 {
		goto f
	}
	if base.F64_ne(g, float64(5))&base.F64_ne(g, float64(6)) != 0 {
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	Fn2647(m, b+704, b+560, 87880, 1194848)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	bk = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bk
	k = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(k+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(l6)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto g
	}
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	Fn2647(m, b+688, b+448, 97312, 1194992)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l7)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	Fn1715(m, b+720, b+432, b+416, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	Fn208(m, b+704, l2, b+384, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	j = Y + l2
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+912)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(j)+904)) = 4607182418800017408
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto l
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
m:
	m.G0 = b + 2800
	return
a:
	return
f:
	if f != 1 {
		goto n
	}
	if base.F64_eq(g, float64(4)) != 0 {
		goto c
	}
n:
	if f != 1 {
		goto b
	}
	if base.F64_ne(g, float64(27)) != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	Fn208(m, b+704, l2, b+352, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn2647(m, b+720, b+320, 68472, 1196504)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	Fn814(m, b+704, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(l+-1) {
		goto o
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+704))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto i
	}
b:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn2647(m, b+672, b+256, 87864, 1196648)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	n = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l5))) = n
	if base.I32_wrap_i64(h) != 7 {
		goto p
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto c
	}
p:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn2516(m, N, 6)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	i = P + Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 574
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn826(m, b+624, b+240, l2, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	Fn2647(m, b+624, b+128, 87832, 1196720)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+624))
	o = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l5))) = v
	if base.I32_wrap_i64(o) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	Fn826(m, b+624, b+112, l2, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn2647(m, b+624, b, 87832, 1196792)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+624))
	p = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l5))) = w
	if base.I32_wrap_i64(p) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto d
	}
	goto c
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	Fn2647(m, b+688, b+528, 97296, 1194920)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l7)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	aq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	Fn1722(m, b+720, b+512, b+496, b+480, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
j:
	if k == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	D = Fn2522(m, b+544)
	a = m.M
	if D == 0 {
		goto h
	}
	goto g
i:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn2647(m, b+688, b+272, 87880, 1196576)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l7))) = aF
	goto b
o:
	if l == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	J = Fn2522(m, b+288)
	a = m.M
	if J == 0 {
		goto b
	}
	goto i
l:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto m
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, O, d, P, Q, R, g int32
	var S, T, h, U, V, W, X, i, Y, Z, aa, ab, e, ac int32
	var c, ad, ae, j, af, ag, ah, ai, aj, ak, al, am, an, ao, k, ap int64
	var aq, ar, as, at, l, au, av, aw, n, ax, ay, az, aA, o, p, aB int64
	var aC, aD, aE, aF, aG, q, r, aH, aI, s, aJ, t, u, aK, aL, aM int64
	var aN, aO, aP, v, aQ, aR, w, f, x, aS, aT, aU, aV, aW, aX, aY int64
	var y, aZ, a0, z, a1, a2, A, a3, a4, B, a5, a6, a7, a8, a9, ba int64
	var bb, bc int64
	var bd, be, bf, bg, C, D, bh, bi, bj, bk, bl float64
	E = m.G0
	b = E - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+672)) < 131073 {
		goto f
	}
	Fn936(m, b+672)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	c = 0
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
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	Fn2647(m, b+656, b+400, 320, 1233800)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto j
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto b
	}
j:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	Fn2647(m, b+640, b+384, 320, 1233872)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	J = Fn2628(m, b+368, 98544, 4)
	a = m.M
	if J != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn2647(m, b+528, b+352, 320, 1233944)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	e = b + 640
g:
	bb = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 2720
	return
a:
	return
k:
	Fn2536(m, 42, 67584)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	Fn2647(m, b+528, b+336, 88304, 1234016)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	if base.I32_wrap_i64(k) != 7 {
		goto l
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto m
	}
l:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn2647(m, b+528, b+320, 88304, 1234088)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = at
	e = b + 640
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	d = O + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1632)))
	bf = *(*float64)(unsafe.Add(a, uint32(d)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	Fn2647(m, b+624, b+304, 99120, 1234160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1648)))
	bg = *(*float64)(unsafe.Add(a, uint32(d)+1640))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	if n != 1 {
		goto n
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
o:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	C = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = base.F64_add(C, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = D
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1648)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(d)+1640)) = D
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g < 6 {
		goto c
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	o = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	Fn1160(m, b+528, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
p:
	q = 4681549537012088832
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn1201(m, b+528, b+240, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	h = base.I32_wrap_i64(s)
	if h < 6 {
		goto d
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bi) == 0) != 0 {
		goto d
	}
	if h|128 == 195 {
		goto d
	}
	t = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Fn1160(m, b+528, b+208, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
q:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	w = 4681550086767902720
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1201(m, b+608, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = C
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	x = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	Fn1441(m, b+576, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aT != 1 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aU != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	bj = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(bj, bk)
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a2
i:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	B = 4681549537012088832
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1201(m, l2, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto k
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn1564(m, b+528, b+16, 88304, b, 1234232, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	e = b + 656
	goto g
n:
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn1022(m, b+528, b+288)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
c:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aG
	goto p
d:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	goto q
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn1534(m, b+560, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if i < 6 {
		goto e
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bl) == 0) != 0 {
		goto e
	}
	if i|128 == 195 {
		goto e
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn1160(m, b+544, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, n, ac, o, p, ad, q, g, ae int32
	var af, ag, ah, r, d, ai, aj, ak, s, al, am, an, ao, t, u, ap int32
	var aq, v, w, ar, as, at, x, y, au int32
	var f, z, av, aw, ax, ay, az, aA, aB, aC, aD, A, B, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, e, aO, i, C, aP, aQ, j, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, D, E, F, G, a1, a2, a3, a4 int64
	var a5, a6, k, a7, H, a8, a9, ba, bb, bc, bd, I, J, K, L, be int64
	var bf, bg, bh int64
	var bi, bj, N, c, O, bk, bl, P, bm, l, Q, R, S, T, U, bn float64
	var bo, h float64
	V = m.G0
	b = V - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+416)) < 131073 {
		goto i
	}
	Fn936(m, b+416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if z != 72 {
		goto m
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(bi))))
	n = Y
	N = base.F64_convert_i32_u(aa)
n:
	if n != 0 {
		goto o
	}
	if base.F64_eq(N, float64(0)) != 0 {
		goto c
	}
o:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	Fn849(m, b+2480, b+320)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aB
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = base.I32_wrap_i64(z)
	c = float64(0)
p:
	if p == 72 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	Fn1723(m, b+2480, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = O
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = B
	if A != B {
		goto r
	}
	if base.F64_lt(c, O) == 0 {
		goto c
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	if p&-129 != 67 {
		goto t
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	Fn1119(m, b+2480, b+224, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn2647(m, b+384, b+144, 68472, 1284848)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = *(*float64)(unsafe.Add(a, uint32(b)+384))
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if G != 1 {
		goto u
	}
	if F != 1 {
		goto a
	}
	if base.F64_eq(R, Q) != 0 {
		goto g
	}
a:
	c = base.F64_add(c, float64(1))
	goto p
b:
	return
m:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	Fn1723(m, b+2480, b+336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	n = base.B2i32(ax != 1)
	N = bj
	goto n
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2496
	return
c:
	h = float64(-1)
	goto d
t:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	Fn1716(m, b+2480, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	d = base.I32_trunc_sat_f64_u(c)
w:
	if 2147483646 < uint32(d) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ai) <= uint32(d) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aj) <= uint32(d) {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+ak+d<<3)))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto x
	}
	j = 1
	l = base.F64_reinterpret_i64(e)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = l
	goto f
r:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	af = Fn2641(m, b+288, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != -1 {
		goto c
	}
	goto s
q:
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_trunc_sat_f64_u(bk)
	g = o + q
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(c, base.F64_convert_i32_u(ae)) != 0 {
		goto v
	}
	goto c
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto y
	}
	r = 0
z:
	d = r
	goto w
y:
	r = -1
	goto z
k:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	Fn1716(m, b+368, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(q)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	Fn1616(m, b+2480, b+160, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	j = aQ
	l = bm
	goto l
x:
	if e&4398046511104 == 0 {
		goto A
	}
	s = b + 2480
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	i = aO
	P = bl
B:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		l = P
		goto l
	}
	goto e
A:
	i = int64(uint64(e)>>43) & 255
	P = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto B
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	Fn2647(m, b+2480, b+96, 94704, 1284920)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if k != 1 {
		goto C
	}
	if H != 1 {
		goto a
	}
	if base.F64_eq(T, S) != 0 {
		goto h
	}
	goto a
u:
	t = base.I32_wrap_i64(F)
	u = base.I32_wrap_i64(G)
	if u&-129 != 67 {
		goto D
	}
	if t&-129 == 67 {
		goto E
	}
D:
	if u != t {
		goto a
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(Q) {
		goto g
	}
	goto a
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	ap = Fn2629(m, b+128, b+112)
	a = m.M
	if ap == 0 {
		goto a
	}
	goto g
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn2647(m, b+2480, b+48, 91928, 1284992)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn849(m, b+2480, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	U = *(*float64)(unsafe.Add(a, uint32(l5)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if L != 1 {
		goto F
	}
	if K != 1 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.F64_eq(bn, U) != 0 {
		h = c
		goto d
	}
	goto a
C:
	v = base.I32_wrap_i64(H)
	w = base.I32_wrap_i64(k)
	if w&-129 != 67 {
		goto G
	}
	if v&-129 == 67 {
		goto H
	}
G:
	if w != v {
		goto a
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(S) {
		goto h
	}
	goto a
H:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	ar = Fn2629(m, b+80, b+64)
	a = m.M
	if ar == 0 {
		goto a
	}
	goto h
F:
	x = base.I32_wrap_i64(K)
	y = base.I32_wrap_i64(L)
	if y&-129 != 67 {
		goto I
	}
	if x&-129 == 67 {
		goto J
	}
I:
	if y != x {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(bo) == base.I32_trunc_sat_f64_u(U) {
		h = c
		goto d
	}
	goto a
J:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	au = Fn2629(m, b+16, b)
	a = m.M
	if au != 0 {
		h = c
		goto d
	}
	goto a
	goto a
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, ac, n, s, t, o, h, ad, ae, af, ag, d, ah, i int32
	var u, v, ai, w, aj, x, y, ak, j, al, z, am, A, B, an, ao int32
	var ap, C, aq, D, E, ar, as, at, p, q, k, au, av, aw, ax, ay int32
	var az, F, f, aA, aB, aC, G, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, H, aN, aO, I, aP, J, aQ, aR, aS int32
	var c, K, L, aT, aU, N, aV, aW, aX, aY, O, aZ, a0, P, Q, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, g, bd, be, bf, bg int64
	var bh, R, r, bi, S, bj, bk, T, U, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, l, V, bO, bP, bQ, bR, bS, bT, bU, W int64
	var bV, bW, X, e, Y, bX, bY, Z, bZ, b0, b1 float64
	aa = m.G0
	b = aa - 2656
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+576)) < 131073 {
		goto i
	}
	Fn936(m, b+576)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	c = 0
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
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[4]))))
	o = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	if uint32(ad) <= uint32(h) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = h + t
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(h)>>4)))) = uint8(af)
	d = h
q:
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ah+d))) = l1
	i = d + 32
	u = 0
r:
	v = 0
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	w = ai + i
	*(*uint8)(unsafe.Add(a, uint32(w+-16))) = uint8(v)
	K = 0
	*(*int64)(unsafe.Add(a, uint32(w+-24))) = K
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	x = aj + i
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(x+-8))) = K
	y = u + 2
	if 2 != y {
		i = i + 32
		u = y
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ak+d)+4)) = 2
	j = n + d
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bV
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto d
	}
	al = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if z == al {
		goto d
	}
	if uint32(d) < uint32(z) {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	A = int32(uint32(d) >> 5)
	B = am + A&134217472 + A&224
	aT = *(*int64)(unsafe.Add(a, uint32(B)))
	aU = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aU^-1) == 0 {
		goto d
	}
s:
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(d)>>9)))) = uint8(ao)
d:
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = bW
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto e
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if C == ap {
		goto e
	}
	if uint32(d) < uint32(C) {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	D = int32(uint32(d) >> 5)
	E = aq + D&134217472 + D&224
	aV = *(*int64)(unsafe.Add(a, uint32(E)))
	aW = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aW^-1) == 0 {
		goto e
	}
t:
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(d)>>9)))) = uint8(as)
e:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	Fn2647(m, b+2640, b+416, 91808, 1195352)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	X = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = X
	p = base.I32_trunc_sat_f64_u(X)
	q = base.I32_wrap_i64(O)
	if q != 7 {
		goto u
	}
	if p == 0 {
		goto f
	}
u:
	k = n + p
	e = float64(0)
v:
	if q == 72 {
		goto w
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	Fn1723(m, b+2640, b+400)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = Y
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = Q
	if P != Q {
		goto x
	}
	if base.F64_lt(e, Y) != 0 {
		goto j
	}
f:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn2647(m, b+2640, b+80, 72696, 1195712)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if bK != 1 {
		goto y
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.F64_eq(b0, float64(3)) != 0 {
		goto k
	}
y:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	Fn2647(m, b+528, b+64, 91952, 1195784)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	l = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	if base.I32_wrap_i64(l) != 7 {
		goto z
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	H = base.I32_trunc_sat_f64_u(b1)
	if H == 0 {
		goto l
	}
	if l != 7 {
		goto b
	}
	if H != 0 {
		goto b
	}
A:
	Fn2536(m, 42, 68400)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	ag = Fn2538(m, t, 37)
	a = m.M
	d = ag
	goto q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = Z
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	Fn2647(m, b+2640, b+240, 82136, 1195424)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bp
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bZ
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	Fn2647(m, b+496, b+224, 68472, 1195496)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	Fn2647(m, b+480, b+208, 91832, 1195568)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	Fn2647(m, b+464, b+192, 91928, 1195640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	Fn848(m, b+448, b+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	bG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	Fn2474(m, b+2640, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto v
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	if base.I32_wrap_i64(r) != 0 {
		T = r
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(p)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	bj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	Fn1616(m, b+512, b+256, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+520))
	T = bk
B:
	bY = *(*float64)(unsafe.Add(a, uint32(b)+512))
	U = T
	Z = bY
	goto m
g:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = R
	goto c
h:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	U = bh
	Z = bX
	goto m
w:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(e, base.F64_convert_i32_u(az)) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(e)
C:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aA) <= uint32(f) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aB) <= uint32(f) {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+aC+f<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = g
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	if q&-129 != 67 {
		goto E
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	Fn1119(m, b+2640, b+320, b+304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
x:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	av = Fn2641(m, b+384, b+368)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto f
	}
	goto j
E:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn1716(m, b+2640, b+352, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto F
	}
	F = 0
G:
	f = F
	goto C
F:
	F = -1
	goto G
o:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	Fn1716(m, b+2640, b+288, b+272)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
D:
	if g&4398046511104 != 0 {
		G = b + 2640
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
k:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2656
	return
l:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn871(m, b+2640, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto k
b:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn2516(m, aN, 6)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	J = I + aP
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(J))) = aO + 769
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(I)
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	bO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	Fn1733(m, b+2640, b+48, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto l
z:
	if l == 0 {
		goto A
	}
	goto b
	goto b
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aY, b, aZ, a0, a1, a2, a3, H, n, a4, a5, c, I, x, a6, a7 int32
	var a8, J, a9, ba, bb, bc, K, L, N, y, q, bd, be, bf, o, r int32
	var O, bg, P, bh, z, Q, R, bi, bj, S, T, bk, U, bl, A, V int32
	var W, bm, X, bn, bo, bp, bq, br, bs, bt, bu, bv, Y, bw, bx, by int32
	var B, C, D, bz, Z, aa, ab, E, s, bA, bB, bC, p, t, ac, bD int32
	var ad, bE, F, ae, af, bF, bG, ag, bH, bI, bJ int32
	var ah, bK, bL, bM, bN, ai, bO, bP, bQ, aj, l, ak, al, bR, bS, bT int64
	var bU, bV, bW, bX, am, an, ao, ap, aq, ar, as, at, au, av, aw, u int64
	var ax, bY, bZ, ay, az, aA, aB, aC, v, aD, i, aE, aF, aG, b0, aH int64
	var aI, d, b1, b2, b3, b4, j, b5, b6, b7, b8, b9, ca, aJ, cb, cc int64
	var cd, ce, G, cf, cg, ch, ci, cj, ck, cl, cm, cn, aK, aL, aM, aN int64
	var aO, aP, aQ, w, aR, k, aS, aT, aU, co, e, cp, cq, cr, cs int64
	var ct, cu, cv, aV, aW, f, g, cw, cx, cy, aX, cz, h float64
	aY = m.G0
	b = aY - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+992)) < 131073 {
		goto f
	}
	Fn936(m, b+992)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
f:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ah
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bL
	Fn2647(m, b+976, b+560, 101680, 1307528)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if a2 != 0 {
		goto g
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(ct) != 0 {
		goto g
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	Fn2647(m, b+944, b+416, 69872, 1307600)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	bO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bO
	H = base.I32_wrap_i64(ai)
	if H != 33 {
		goto q
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	n = b + 928
	a4 = 0
	a5 = m.G0
	c = a5 - 48
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	cu = *(*float64)(unsafe.Add(a, uint32(b+400)))
	x = I + base.I32_trunc_sat_f64_u(cu)
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a6 == a4 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if a7 != 0 {
		goto s
	}
r:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
b:
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	bR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bR
	J = base.I32_wrap_i64(al)
	if J == 33 {
		goto t
	}
	if J != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
h:
	m.G0 = c + 48
	bU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	a9 = Fn2628(m, b+384, 7648, 8)
	a = m.M
	aW = base.F64_convert_i32_s(a9)
v:
	if base.F64_ne(aW, float64(0)) != 0 {
		goto w
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	Fn1519(m, b+944, b+368)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = an
	ao = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	Fn1102(m, l4, b+352, b+336)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	K = 72
	L = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[4]))))
	y = L * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if uint32(bd) <= uint32(q) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5]))) = q + N
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(q)>>4)))) = uint8(K)
	o = q
y:
	r = bc + o
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aq = 4643422322051514368
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	O = b + 320
	f = *(*float64)(unsafe.Add(a, uint32(O)))
	as = *(*int64)(unsafe.Add(a, uint32(O)+8))
	at = as + -1
	if 3 < uint64(at) {
		goto c
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	au = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(au) {
		goto A
	}
	av = au
B:
	u = av
i:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	S = bj + o
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	if u == 0 {
		goto C
	}
	ax = u
D:
	*(*int64)(unsafe.Add(a, uint32(S+bi)+16)) = ax
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	T = b + 304
	g = *(*float64)(unsafe.Add(a, uint32(T)))
	ay = *(*int64)(unsafe.Add(a, uint32(T)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto d
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	aA = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aA) {
		goto F
	}
	aB = aA
G:
	v = aB
j:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	X = bm + o
	*(*int32)(unsafe.Add(a, uint32(X))) = 2
	if v == 0 {
		goto H
	}
	aD = v
I:
	*(*int64)(unsafe.Add(a, uint32(X+8)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	aE = 4643422322051514368
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	Fn830(m, b+944, b+288, b+272, b+256, b+240)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aI
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	Fn1017(m, b+672, b+224, b+208, b+192, b+176)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b2
	Fn2534(m, b+160)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
w:
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = 72
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[4]))))
	E = aa * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	if uint32(bA) <= uint32(s) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5]))) = s + ab
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(s)>>4)))) = uint8(Z)
	p = s
K:
	t = bz + p
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	aK = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	ac = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(ac)))
	aM = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto e
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	aO = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aO) {
		goto M
	}
	aP = aO
N:
	w = aP
k:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = bG + p
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	if w == 0 {
		goto O
	}
	aR = w
P:
	*(*int64)(unsafe.Add(a, uint32(ag+bF)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	aS = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(p)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	Fn830(m, b+960, b+128, b+112, b+96, b+80)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	cp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	Fn1017(m, b+832, b+64, b+48, b+32, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	Fn2534(m, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b4
	Fn775(m, l4, l1, b+544)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if br != 7 {
		goto Q
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		goto R
	}
Q:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = Fn2516(m, bs, 6)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = bu + bv
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt + 135
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	Fn831(m, b+608, b+528, l1, b+512, b+496, b+480)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ca
S:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aJ
	cb = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cb
	if base.I32_wrap_i64(aJ) != 7 {
		goto l
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cx) != 0 {
		goto l
	}
	G = 7
	aX = float64(0)
T:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aX
	cf = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if by == 0 {
		goto U
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cj
	B = b + 448
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto m
	}
	if C&2147483519 == 67 {
		goto m
	}
	cz = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cz) != 0) != 0 {
		D = B
		goto V
	}
m:
	D = b + 432
V:
	ck = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
W:
	m.G0 = b + 3040
	return
q:
	if H == 6 {
		goto X
	}
	aV = float64(0)
Y:
	aW = aV
	goto v
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(I+a8)))
	if l == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
		goto b
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto b
	}
	if l&4398046511104 != 0 {
		Fn2517(m, c+32, l)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto h
t:
	bS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bT
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	cv = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cv))
	goto h
X:
	aV = float64(1)
	goto Y
x:
	bf = Fn2538(m, N, K)
	a = m.M
	o = bf
	goto y
c:
	u = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
Z:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	R = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aa:
	u = base.I64_extend_i32_u(R) | -2212217395085312
	goto i
A:
	av = 9221120237041090560
	goto B
n:
	bg = 0
	P = Fn2516(m, bg, 4)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	z = P + bh
	aw = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(f, float64(0))
	if uint64(aw) < 4294967296 {
		goto ab
	}
	Q = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	R = P
	goto aa
ab:
	Q = 1
	goto ac
C:
	ax = -2243003720663040
	goto D
d:
	v = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
E:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
ad:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ae:
	v = base.I64_extend_i32_u(W) | -2212217395085312
	goto j
F:
	aB = 9221120237041090560
	goto G
o:
	bk = 0
	U = Fn2516(m, bk, 4)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	A = U + bl
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(g, float64(0))
	if uint64(aC) < 4294967296 {
		goto af
	}
	V = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	W = U
	goto ae
af:
	V = 1
	goto ag
H:
	aD = -2243003720663040
	goto I
R:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 0
	goto S
l:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	Fn2647(m, b+608, b+464, 87880, 1309184)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+616))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+608))
	G = ce
	aX = cy
	goto T
U:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	goto W
J:
	bC = Fn2538(m, ab, Z)
	a = m.M
	p = bC
	goto K
e:
	w = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto k
L:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ai:
	w = base.I64_extend_i32_u(af) | -2212217395085312
	goto k
M:
	aP = 9221120237041090560
	goto N
p:
	bD = 0
	ad = Fn2516(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	F = ad + bE
	aQ = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(h, float64(0))
	if uint64(aQ) < 4294967296 {
		goto aj
	}
	ae = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	af = ad
	goto ai
aj:
	ae = 1
	goto ak
O:
	aR = -2243003720663040
	goto P
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn1304(m, b+672, b+448, b+432)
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
	Fn1277(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	m.G0 = b + 688
	return
o:
	Fn2536(m, 42, 46352)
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
	Fn1174(m, b+560, b+304, b+288)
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
	Fn1172(m, b+672, b+272, b+256, 378559351)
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
	Fn1123(m, b+672, b+240, b+224)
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
	Fn1123(m, b+640, b+208, b+192)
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
	Fn1172(m, b+672, b+176, b+160, 1217607948)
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
	Fn1172(m, b+544, b+144, b+128, 344506837)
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
	Fn1115(m, b+672, b+112, b+96)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(bh, float64(0)) != 0 {
		goto b
	}
	Fn2536(m, 42, 46264)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2536(m, 42, 46192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2536(m, 42, 7248)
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
	Fn2475(m, b+672, b+416, b+400, b+384, b+368, b+352, b+336)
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
	aV = Fn2522(m, b+320)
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
	Fn1172(m, b+672, b+80, b+64, 1512546099)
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
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1398(m, b+560, b+480, b+464, b+448)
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
	Fn1155(m, b+720, b+432)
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
	Fn1156(m, b+720, b+416, b+400)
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
	Fn1119(m, b+592, b+384, b+368)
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
	Fn2474(m, b+640, b+320, b+304, b+288, b+272, b+256)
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
	p = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn2474(m, b+656, b+208, b+192, b+176, b+160, b+144)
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
	Fn2536(m, 42, 36632)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2536(m, 42, 5200)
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
	Fn1154(m, b+720, b+352, b+336)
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
	Fn1156(m, b+720, b+128, b+112)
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
	Fn1154(m, b+720, b+96, b+80)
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
	Fn2474(m, b+592, b+64, b+48, b+32, b+16, b)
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
	Fn1154(m, b+624, b+240, b+224)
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
	Fn2536(m, 42, 36664)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2536(m, 42, 36736)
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
func Fn1264(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn1167(m, b+544, b+352)
	a = m.M
	bF = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(bF, float64(0)) != 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn1188(m, b+544, b+336)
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
	U = Fn2612(m, d, k)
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
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	if Z == bc {
		goto b
	}
	aa = int32(uint32(d) >> 4)
	if uint32(d) < uint32(Z) {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = int32(uint32(d) >> 5)
	ac = bd + ab&134217472 + ab&224
	aq = *(*int64)(unsafe.Add(a, uint32(ac)))
	ar = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(aa))%64))&(ar^-1) == 0 {
		goto w
	}
v:
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(d)>>9)))) = uint8(bf)
w:
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bg+aa))))
	if ad == 72 {
		goto b
	}
	if ad == 246 {
		goto b
	}
	bh = 72
	bi = *(*int32)(unsafe.Add(a, _consts[35]))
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
	p = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn2536(m, 42, 5200)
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
	Fn1398(m, b+400, b+320, b+304, b+288)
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
	Fn1155(m, b+544, b+272)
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
	Fn1539(m, b+544, b+16, b)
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
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(d)>>4)))) = uint8(bh)
	goto b
y:
	if d&8191 != 0 {
		goto b
	}
	goto k
x:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn1157(m, b+480, b+256, b+240)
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
	Fn1156(m, b+544, b+224, b+208)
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
	Fn1157(m, b+416, b+160, b+144)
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
	Fn1170(m, b+544, b+128, b+112, b+96)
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
	Fn1261(m, b+544, b+80, b+64)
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
	Fn1539(m, b+544, b+48, b+32)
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
	Fn1261(m, b+544, b+192, b+176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1398(m, b+512, b+432, b+416, b+400)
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
	Fn1155(m, b+672, b+384)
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
	Fn1156(m, b+672, b+368, b+352)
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
	Fn1119(m, b+544, b+336, b+320)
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
	Fn2474(m, b+576, b+272, b+256, b+240, b+224, b+208)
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
	q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn2474(m, b+672, b+80, b+64, b+48, b+32, b+16)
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
	Fn2536(m, 42, 5200)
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
	Fn2536(m, 42, 5800)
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
	Fn1154(m, b+672, b+304, b+288)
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
	a2 = Fn2522(m, b+192)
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
	Fn1156(m, b+672, b+144, b+128)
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
	Fn1154(m, b+608, b+112, b+96)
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
	Fn1154(m, b+592, b+176, b+160)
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
	bg = Fn2522(m, b)
	a = m.M
	if bg != 0 {
		goto e
	}
	goto c
E:
	r = 2147483647
	goto F
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn1167(m, b+448, b+304)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bI, float64(0)) != 0 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	Fn1188(m, b+448, b+288)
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
	Y = Fn2612(m, c, h)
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
	ba = Fn2612(m, S, ad)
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
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	if ae == bb {
		goto b
	}
	af = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ae) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = int32(uint32(c) >> 5)
	ah = bc + ag&134217472 + ag&224
	aA = *(*int64)(unsafe.Add(a, uint32(ah)))
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(af))%64))&(aB^-1) == 0 {
		goto t
	}
s:
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(c)>>9)))) = uint8(be)
t:
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bf+af))))
	if ai == 72 {
		goto b
	}
	if ai == 246 {
		goto b
	}
	bg = 72
	bh = *(*int32)(unsafe.Add(a, _consts[35]))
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
	q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	br = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn2536(m, 42, 5200)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2536(m, 42, 38448)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2536(m, 45, 38496)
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
	Fn1398(m, b+336, b+272, b+256, b+240)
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
	Fn1155(m, b+448, b+224)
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
	Fn1156(m, b+448, b+208, b+192)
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
	Fn1157(m, b+352, b+144, b+128)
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
	Fn1170(m, b+448, b+112, b+96, b+80)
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
	Fn1170(m, b+448, b+64, b+48, b+32)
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
	Fn1539(m, b+448, b+16, b)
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
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(c)>>4)))) = uint8(bg)
	goto b
v:
	if c&8191 != 0 {
		goto b
	}
	goto k
u:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn1261(m, b+448, b+176, b+160)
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
func Fn1352(m *base.Module) int32 {
	b := m.M
	var ah, a, l, ai, n, o, p, j, d, aj, ak, al, c, k, q, r int32
	var s, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, t int32
	var u, v, w, x, y, aE, z, A, e, f, aF, aG, B, C, g, h int64
	var aH, aI, D, E, F, G, aJ, aK, H, I, J, K, aL, aM, L, N int64
	var O, P, aN, aO, Q, R, aP, aQ, aR, aS, S, T, U, V, aT, aU int64
	var W, X, Y, Z, aV, aW, aa, i, ab, aX, aY, ac, ad, ae, aZ, a0 int64
	var a1, a2, a3, af, ag, a4, a5, a6, a7 int64
	ah = m.G0
	a = ah - 1088
	m.G0 = a
	l = *(*int32)(unsafe.Add(b, _consts[37]))
	if l != 0 {
		t = l
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, _consts[2]))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
	o = 7
	p = int32(*(*uint16)(unsafe.Add(b, uint32(n<<1)+uint32(_consts[4]))))
	j = n * 12
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[5])))
	aj = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[6])))
	if uint32(aj) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[5]))) = d + p
	ak = *(*int32)(unsafe.Add(b, _consts[7]))
	*(*uint8)(unsafe.Add(b, uint32(ak+int32(uint32(d)>>4)))) = uint8(o)
	c = d
d:
	k = ai + c
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 281474977759232
	q = c + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto e
	}
	s = r
f:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(b, _consts[37])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(c)
	u = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = u
	v = 4678227362628763648
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = v
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = y
	aE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	Fn1345(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = 4676043732536000512
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	e = 4678225163605508096
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aG
	Fn1552(m, a+1072, a+560, a+544, a+528, a+512, 3)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 4676045931559256064
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	g = 4678225163605508096
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = g
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h
	aH = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aI
	Fn1552(m, a+1072, a+496, a+480, a+464, a+448, 3)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 4675932681861595136
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = E
	F = 4678226263117135872
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aK
	Fn1345(m, a+1072, a+432, a+416, a+400, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = I
	J = 4678221865070624768
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	aL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aM
	Fn1345(m, a+1072, a+384, a+368, a+352, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = 4676058026187161600
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	O = 4678224064093880320
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = P
	aN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aO
	Fn1345(m, a+1072, a+336, a+320, a+304, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = 4678220765558996992
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	aP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aQ
	as = 0
	aR = *(*int64)(unsafe.Add(b, _consts[39]))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aR
	aS = *(*int64)(unsafe.Add(b, _consts[40]))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aS
	Fn1345(m, a+1072, a+288, a+272, a+256, as)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 4676062424233672704
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	U = 4678222964582252544
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	aT = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aU
	Fn1345(m, a+1072, a+240, a+224, a+208, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	W = 4644055640749113344
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = X
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Z
	aV = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aW
	Fn1345(m, a+1072, a+192, a+176, a+160, 2)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aa = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aa
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	aX = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aY
	Fn1345(m, a+1072, a+144, a+128, a+112, 2)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	ax = *(*int32)(unsafe.Add(b, _consts[41]))
	if ax != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[41])) = 1
	ac = 4678147098279936000
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	Fn1162(m, a+1072, a+96)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4644477853214179328
	az = Fn1352(m)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(az)
	ae = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ae
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a3
	Fn1549(m, a+1008, a+80, a+64, a+48, 0)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = af
	ag = 4678147098279936000
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a7
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	Fn1345(m, a+1072, a+32, a+16, a, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[37]))
	t = aD
b:
	m.G0 = a + 1088
	return t
c:
	al = Fn2538(m, p, o)
	b = m.M
	c = al
	goto d
e:
	s = q
	goto f
a:
	return 0
}
func Fn1361(m *base.Module) int32 {
	b := m.M
	var ap, a, h, aq, i, j, k, g, e, ar, as, at, d, c, l, n int32
	var o, p, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, q int32
	var r, s, t, u, v, aN, w, x, y, z, aO, aP, A, B, C, f int64
	var D, aQ, aR, E, F, G, H, aS, aT, I, J, K, L, aU, aV, N int64
	var O, P, Q, aW, aX, R, S, T, U, aY, aZ, V, W, X, Y, a0 int64
	var a1, Z, aa, ab, ac, a2, a3, ad, ae, af, ag, a4, a5, ah, ai, aj int64
	var ak, a6, a7, al, am, a8, a9, an, ao, ba, bb, bc, bd int64
	_ = aJ
	ap = m.G0
	a = ap - 1072
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[42]))
	if h != 0 {
		q = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, _consts[2]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[4]))))
	g = i * 12
	e = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[6])))
	if uint32(ar) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[5]))) = e + k
	as = *(*int32)(unsafe.Add(b, _consts[7]))
	*(*uint8)(unsafe.Add(b, uint32(as+int32(uint32(e)>>4)))) = uint8(j)
	d = e
d:
	c = aq + d
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(l)
	n = d + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(b, _consts[42])) = d
	au = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(au)
	*(*int32)(unsafe.Add(b, uint32(c))) = 1048576
	av = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(av)
	r = 4678315323558985728
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = r
	s = 4675897497489506304
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = s
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(d)
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aN
	Fn1345(m, a+1008, a+608, a+592, a+576, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = 4675906293582528512
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = x
	y = 4678317522582241280
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aP
	Fn1345(m, a+1008, a+560, a+544, a+528, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 4645040803167600640
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = B
	C = 4678313124535730176
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = C
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f
	D = 4678314224047357952
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aR
	Fn1552(m, a+1008, a+512, a+496, a+480, a+464, 3)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 4675920587233689600
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = F
	G = 4678316423070613504
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = H
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aT
	Fn1345(m, a+1008, a+448, a+432, a+416, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	K = 4678319721605496832
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = L
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aV
	Fn1345(m, a+1008, a+400, a+384, a+368, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4675932681861595136
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = O
	P = 4678318622093869056
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = Q
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aX
	Fn1345(m, a+1008, a+352, a+336, a+320, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = S
	T = 4678320821117124608
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = U
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aZ
	Fn1345(m, a+1008, a+304, a+288, a+272, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = 4675944776489500672
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = W
	X = 4678308726489219072
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Y
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a1
	Fn1345(m, a+1008, a+256, a+240, a+224, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Z = 4675948075024384000
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aa
	ab = 4678309826000846848
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ac
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a3
	Fn1345(m, a+1008, a+208, a+192, a+176, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ad = 4675951373559267328
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ae
	af = 4678310925512474624
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	Fn1345(m, a+1008, a+160, a+144, a+128, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ah = 4675954672094150656
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ai
	aj = 4678312025024102400
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a7
	Fn1345(m, a+1008, a+112, a+96, a+80, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = al
	am = 7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = am
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a9
	Fn1181(m, a+1008, a+64, a+48)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	aI = *(*int32)(unsafe.Add(b, _consts[43]))
	if aI != 0 {
		goto g
	}
	aJ = Fn1360(m)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = an
	ao = 4678151496326447104
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ao
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bd
	*(*int64)(unsafe.Add(b, uint32(a))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	Fn1345(m, a+1008, a+32, a+16, a, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, _consts[42]))
	q = aM
b:
	m.G0 = a + 1072
	return q
c:
	at = Fn2538(m, k, j)
	b = m.M
	d = at
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, aC, b, N, p, j, q, O, aD, aE, aF, aG, P, Q, R, C int32
	var t, aH, aI, aJ, k, D, u, l, S, T, aK, c, aL, v, w, E int32
	var U, F, V, aM, aN, aO, W, X, Y, aP, aQ, Z, G, H, r, aa int32
	var aR, aS, ab, aT, ac, aU, ad, ae, d, e, f, af, n, x, aV, aW int32
	var ag, aX, aY, aZ, I, a0, a1, a2, ah, a3, y, a4, a5, ai, a6, a7 int32
	var a8, a9, ba, J, aj, bb, bc, ak, al, K, am, an, bd, L, be, bf int32
	var bg, bh int32
	var o, ao, ap, aq, bi, ar, z, bj, bk, bl, bm, g, bn, bo, h, as int64
	var bp, bq, A, br, bs, bt, bu, at, bv, bw, i, au, av, aw, B, bx int64
	var by, bz, bA, ax, bB, bC, ay, az, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, aA, aB, bM, bN float64
	_, _, _, _, _ = aO, aQ, aR, aY, a7
	s = 0
	aC = m.G0
	b = aC - 480
	m.G0 = b
	N = -1
	p = s
	j = s
	q = s
	O = s
m:
	if N == 1 {
		d = p
		e = j
		f = q
		af = O
		goto i
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aD != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	Fn2536(m, 42, 31176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 480
	return
a:
	goto p
b:
	bc = int32(m.ExcTag)
	bJ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bc == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
i:
	if af != 0 {
		goto s
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	n = d + e
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aV == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+aW)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	y = x
d:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	if uint32(y) < 2 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a4) <= 1 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a5)+8))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	bz = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Fn1722(m, b+272, b+136, b+120, b+104, b+88)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = a8 + -1
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ax+-1) {
		goto w
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto j
	}
	goto a
n:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == 6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	Fn2536(m, 42, 31216)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	P = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	Q = 32
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[4]))))
	C = P * 12
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	if uint32(aH) <= uint32(t) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5]))) = t + R
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(t)>>4)))) = uint8(Q)
	k = t
z:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	D = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	l = u + k
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ao
	ap = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(l))) = ap
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	*(*uint8)(unsafe.Add(a, uint32(l)+34)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ap
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	S = b + 336
	T = b + 200
	aK = m.G0
	c = aK - 48
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	v = Fn2615(m, D, 2)
	a = m.M
	w = aL + v
	bK = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = bK
	ar = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+32)) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto A
	}
	Fn2565(m, v)
	a = m.M
A:
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	U = 0
	F = Fn2607(m, U, E)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[44]))
	aM = Fn2614(m, V+E, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aM)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bj
	Fn2613(m, F, U, c+16)
	a = m.M
	aN = Fn2614(m, V+3, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	bk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bk
	Fn2613(m, F, 1, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(F)
	m.G0 = c + 48
	aO = 0
	W = *(*int32)(unsafe.Add(a, _consts[22]))
	X = W + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = X
	bL = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Y = base.I32_trunc_sat_f64_u(bL)
	aP = *(*int32)(unsafe.Add(a, _consts[23]))
	if W < aP {
		ac = X
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	aQ = 0
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	if Z <= G {
		aa = G
		goto B
	}
	H = G
C:
	if H != 0 {
		goto D
	}
	r = 8
E:
	if r < Z {
		H = r
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = r
	aa = r
B:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	ab = Fn932(m, aS, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = ab
	if ab != 0 {
		goto F
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aJ = Fn2538(m, R, Q)
	a = m.M
	k = aJ
	goto z
k:
	aU = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = aU + ac*164 + -164
	ae = b + 220
	if ae == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	d = u
	e = Y
	f = k
	af = 0
	goto i
F:
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = aT
	goto k
D:
	r = H << 1
	goto E
G:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	y = x
	goto d
s:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = aZ + -1
	bn = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bo
	I = d + e
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(a0) < 2 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(a1) <= 1 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+a2)+8))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
h:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	bt = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	Fn1715(m, b+224, b+184, b+168, b+152)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto v
t:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		ag = b + 320
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		aX = *(*int32)(unsafe.Add(a, uint32(n)))
		y = aX
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	y = x
	goto d
g:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	goto h
H:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		ah = b + 256
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
e:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	goto f
u:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		ai = b + 304
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
j:
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bM) == 57624 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	az = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn1172(m, b+448, b+56, b+40, 132808088)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if J&-129 == 67 {
		goto a
	}
	if J < 6 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aj = 0
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bN) != aj) == aj {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	Fn1181(m, b+416, b+24, b+8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto a
w:
	if ax == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	a9 = Fn2522(m, b+72)
	a = m.M
	if a9 == 0 {
		goto a
	}
	goto j
q:
	ak = int32(bJ)
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = b + 220
	an = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if an == 0 {
		goto l
	}
	if am == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == am {
		goto I
	}
	L = 0
J:
	if L != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(b)+476))
		bf = *(*int32)(unsafe.Add(a, uint32(b)+472))
		bg = *(*int32)(unsafe.Add(a, uint32(b)+468))
		N = L
		p = bf
		j = bg
		q = be
		O = al
		goto m
	}
	Fn21(m, K, al)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	L = an
	goto J
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bE = Fn1542(m, b)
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
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	if bh == bL {
		goto a
	}
	bi = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bh) {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, _consts[11]))
	bj = int32(uint32(d) >> 5)
	bk = bM + bj&134217472 + bj&224
	ca = *(*int64)(unsafe.Add(a, uint32(bk)))
	cb = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ca&(int64(1)<<(uint(base.I64_extend_i32_u(bi))%64))&(cb^-1) == 0 {
		goto A
	}
z:
	bN = *(*int32)(unsafe.Add(a, _consts[10]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
A:
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bi))))
	if bl == 7 {
		goto a
	}
	if bl == 246 {
		goto a
	}
	bQ = 7
	bR = *(*int32)(unsafe.Add(a, _consts[35]))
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
	O = Fn1184(m, af, b+16, N, 14)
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
	Fn1154(m, b+96, b+48, b+32)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
C:
	if d&8191 != 0 {
		goto b
	}
	goto n
B:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[36]))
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
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1314(m, b+192, b+48, b+32)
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
	Fn1123(m, l0, b+16, b)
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
	c = *(*int32)(unsafe.Add(a, _consts[2]))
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
	w = Fn1116(m, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	if w == -1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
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
	u = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bT = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bF = Fn2629(m, b+80, b+64)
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
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bR = Fn2629(m, b+112, b+96)
	a = m.M
	if bR != 0 {
		i = ac
		goto b
	}
af:
	a3 = r + 1
	goto ac
k:
	bI = Fn2525(m, s)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	b1 = Fn2629(m, b+160, b+144)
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
	be = Fn1618(m, bb, G, e)
	a = m.M
	if be == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[45]))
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
func Fn1630(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, Z, aG, aH, aI, aJ, aK, aL, t, aa, E, ab, w, F, aM, aN int32
	var aO, aP, aQ, aR, u, ac, G, ad, x, ae, aS, f, aT, af, aU, aV int32
	var aW, aX, aY, aZ, ag, ah, ai, aj, y, H, I, J, a0, a1, i, ak int32
	var K, al, am, an, a2, g, a3, ao, d, a4, a5, j, ap, L, aq, N int32
	var ar, a6, a7, k, as, O, at, a8, a9, l, au, P, av, ba, bb, n int32
	var aw, Q, bc, R, z, e, bd, be, ax, A, bf, bg, bh, bi, bj, bk int32
	var bl, ay, az, bm, o, B, C, bn, h, bo, bp, p, aA, S, T, bq int32
	var br, q, aB, U, V, bs, bt, r, aC, W, X, bu, bv, s, aD, Y int32
	var aE, aF, c int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, v, bI, bJ, bK float64
	var bL, D float64
	_, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aM, aP, aU, aX, a3, bg, bj, bm, bn
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	if l0 != 120 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	if Z <= b {
		E = -1
		goto d
	}
	bw = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto s
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = *(*float64)(unsafe.Add(a, _consts[49]))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+base.I32_trunc_sat_f64_u(bx)+b<<1)+4)))
	t = aI
t:
	aa = t + -48
	if uint32(aa) < 10 {
		w = aa
		goto e
	}
	if 5 < uint32(t+-97) {
		E = t
		goto d
	}
	w = t + -87
e:
	F = b + 1
	if Z <= F {
		G = -1
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto u
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	bA = *(*float64)(unsafe.Add(a, _consts[49]))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(bA)+F<<1)+4)))
	u = aO
v:
	ac = u + -48
	if uint32(ac) < 10 {
		x = ac
		goto g
	}
	if 5 < uint32(u+-97) {
		G = u
		goto f
	}
	x = u + -87
g:
	ae = -1
	if w < 0 {
		c = ae
		goto a
	}
	if x < 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = b + 2
	return x + w<<4
a:
	return c
r:
	aS = 0
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	aT = *(*int32)(unsafe.Add(a, _consts[50]))
	af = aT & 144
	if af == aS {
		goto c
	}
	if f <= b {
		goto c
	}
	bC = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto w
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	bD = *(*float64)(unsafe.Add(a, _consts[49]))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(bD)+b<<1)+4)))
	ag = aW
x:
	if ag != 123 {
		goto c
	}
	if b+1 < f {
		goto y
	}
	return -1
d:
	if uint32(E+-65) < 6 {
		goto z
	}
	ab = -1
A:
	w = ab
	goto e
s:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	by = *(*float64)(unsafe.Add(a, _consts[49]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(by)+b)+4)))
	t = aL
	goto t
z:
	ab = E + -55
	goto A
f:
	if uint32(G+-65) < 6 {
		goto B
	}
	ad = -1
C:
	x = ad
	goto g
u:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = *(*float64)(unsafe.Add(a, _consts[49]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(bB)+F)+4)))
	u = aR
	goto v
B:
	ad = G + -55
	goto C
c:
	g = -1
	if f <= b {
		c = g
		goto a
	}
	a3 = 0
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	bH = *(*float64)(unsafe.Add(a, _consts[49]))
	d = ao + base.I32_trunc_sat_f64_u(bH)
	v = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v, float64(0)) != 0 {
		goto D
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+b<<1)+4)))
	j = a4
E:
	ap = j + -48
	if uint32(ap) < 10 {
		L = ap
		goto h
	}
	if 5 < uint32(j+-97) {
		goto F
	}
	L = j + -87
h:
	if f < b {
		goto G
	}
	aq = f
H:
	N = aq - b
	if N == 1 {
		c = g
		goto a
	}
	ar = b + 1
	if base.F64_ne(v, float64(0)) != 0 {
		goto I
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ar)+4)))
	k = a6
J:
	as = k + -48
	if uint32(as) < 10 {
		O = as
		goto i
	}
	if uint32(k+-97) < 6 {
		goto K
	}
	if uint32(k+-71) < 4294967290 {
		c = g
		goto a
	}
	O = k + -55
i:
	if N == 2 {
		c = g
		goto a
	}
	at = b + 2
	if base.F64_ne(v, float64(0)) != 0 {
		goto L
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+at)+4)))
	l = a8
M:
	au = l + -48
	if uint32(au) < 10 {
		P = au
		goto j
	}
	if uint32(l+-97) < 6 {
		goto N
	}
	if uint32(l+-71) < 4294967290 {
		c = g
		goto a
	}
	P = l + -55
j:
	if N == 3 {
		c = g
		goto a
	}
	av = b + 3
	if base.F64_ne(v, float64(0)) != 0 {
		goto O
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+av)+4)))
	n = ba
P:
	aw = n + -48
	if uint32(aw) < 10 {
		Q = aw
		goto k
	}
	if uint32(n+-97) < 6 {
		goto Q
	}
	if uint32(n+-71) < 4294967290 {
		c = g
		goto a
	}
	Q = n + -55
k:
	bc = 0
	R = 4
	z = b + R
	*(*int32)(unsafe.Add(a, _consts[46])) = z
	e = Q + (P+(L<<8+O<<(uint(R)%32)))<<(uint(R)%32)
	if af == bc {
		c = e
		goto a
	}
	if e&-1024 != 55296 {
		c = e
		goto a
	}
	if f <= z {
		c = e
		goto a
	}
	if base.F64_eq(v, float64(0)) != 0 {
		goto R
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d+z<<1)+4)))
	ax = bd
S:
	if ax != 92 {
		c = e
		goto a
	}
	A = b + 5
	if f <= A {
		c = e
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[47]))
	if bf <= A {
		ay = -1
		goto l
	}
	bI = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto T
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bJ = *(*float64)(unsafe.Add(a, _consts[49]))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh+base.I32_trunc_sat_f64_u(bJ)+A<<1)+4)))
	az = bi
U:
	if az != 117 {
		c = e
		goto a
	}
	bm = 0
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	B = o + 2
	*(*int32)(unsafe.Add(a, _consts[46])) = B
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	if C <= B {
		goto b
	}
	bn = 0
	bL = *(*float64)(unsafe.Add(a, _consts[49]))
	h = ao + base.I32_trunc_sat_f64_u(bL)
	D = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(D, float64(0)) != 0 {
		goto V
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(h+B<<1)+4)))
	p = bo
W:
	aA = p + -48
	if uint32(aA) < 10 {
		S = aA
		goto m
	}
	if 5 < uint32(p+-97) {
		goto X
	}
	S = p + -87
m:
	T = o + 3
	if C <= T {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto Y
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+T)+4)))
	q = bq
Z:
	aB = q + -48
	if uint32(aB) < 10 {
		U = aB
		goto n
	}
	if uint32(q+-97) < 6 {
		goto aa
	}
	if uint32(q+-71) < 4294967290 {
		goto b
	}
	U = q + -55
n:
	V = o + 4
	if C <= V {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto ab
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+V)+4)))
	r = bs
ac:
	aC = r + -48
	if uint32(aC) < 10 {
		W = aC
		goto o
	}
	if uint32(r+-97) < 6 {
		goto ad
	}
	if uint32(r+-71) < 4294967290 {
		goto b
	}
	W = r + -55
o:
	X = o + 5
	if C <= X {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto ae
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+X)+4)))
	s = bu
af:
	aD = s + -48
	if uint32(aD) < 10 {
		Y = aD
		goto p
	}
	if uint32(s+-97) < 6 {
		goto ag
	}
	if uint32(s+-71) < 4294967290 {
		goto b
	}
	Y = s + -55
p:
	aE = 4
	aF = Y + (W+(S<<8+U<<(uint(aE)%32)))<<(uint(aE)%32)
	if uint32(aF+-57344) < 4294966272 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = o + 6
	return e<<10 + aF + -56613888
w:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	bE = *(*float64)(unsafe.Add(a, _consts[49]))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(bE)+b)+4)))
	ag = aZ
	goto x
y:
	ah = 0
	bF = *(*float64)(unsafe.Add(a, _consts[49]))
	ai = base.I32_trunc_sat_f64_u(bF)
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = *(*float64)(unsafe.Add(a, _consts[48]))
	y = ah
	H = ai + b<<1 + aj + 6
	I = ah
	J = -2 - b
ah:
	if base.F64_eq(bG, float64(0)) != 0 {
		goto ai
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	i = a0
aj:
	if i == 125 {
		goto ak
	}
	ak = i + -48
	if uint32(ak) < 10 {
		K = ak
		goto q
	}
	if 5 < uint32(i+-97) {
		goto al
	}
	K = i + -87
q:
	al = K + I<<4
	if al <= 1114111 {
		goto am
	}
	return -1
an:
	return -1
ak:
	if y != 0 {
		goto ao
	}
	return -1
ai:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+b+aj+5+y))))
	i = a1
	goto aj
al:
	if uint32(i+-71) < 4294967290 {
		goto an
	}
	K = i + -55
	goto q
am:
	am = -1
	an = y + 1
	if f+(b^-1) != an {
		y = an
		H = H + 2
		I = al
		J = J + am
		goto ah
	}
	c = am
	goto a
ao:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = a2 - J
	return I
D:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+b)+4)))
	j = a5
	goto E
F:
	if uint32(j+-71) < 4294967290 {
		c = g
		goto a
	}
	L = j + -55
	goto h
G:
	aq = b
	goto H
I:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+ar<<1)+4)))
	k = a7
	goto J
K:
	O = k + -87
	goto i
L:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+at<<1)+4)))
	l = a9
	goto M
N:
	P = l + -87
	goto j
O:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d+av<<1)+4)))
	n = bb
	goto P
Q:
	Q = n + -87
	goto k
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+z)+4)))
	ax = be
	goto S
l:
	az = ay
	goto U
T:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	bK = *(*float64)(unsafe.Add(a, _consts[49]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(bK)+A)+4)))
	ay = bl
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[46])) = o
	c = e
	goto a
V:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+B)+4)))
	p = bp
	goto W
X:
	if uint32(p+-71) < 4294967290 {
		goto b
	}
	S = p + -55
	goto m
Y:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(h+T<<1)+4)))
	q = br
	goto Z
aa:
	U = q + -87
	goto n
ab:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(h+V<<1)+4)))
	r = bt
	goto ac
ad:
	W = r + -87
	goto o
ae:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(h+X<<1)+4)))
	s = bv
	goto af
ag:
	Y = s + -87
	goto p
}
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aG = Fn1689(m, l1)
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
	aM = Fn1689(m, l1)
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
	aR = Fn1689(m, l1)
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
	aW = Fn1689(m, l1)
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
	a2 = Fn1689(m, l1)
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
	Fn2688(m, b+32, s, r, 0, 4610278643543834624)
	a = m.M
	ba = 16
	gf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn2688(m, b+ba, gf, gg, d7, d8)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fG = m.G0
	R = fG - ba
	m.G0 = R
	Fn2690(m, R, gh, gi, l, n)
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
	Fn2688(m, b+80, s, r, 0, 4611123068473966592)
	a = m.M
	co = b + 64
	gn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fH = m.G0
	cp = 16
	S = fH - cp
	m.G0 = S
	Fn2690(m, S, gn, gp, l, n)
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
	Fn2705(m, Q, base.I64_extend_i32_u(cm), d3, 112-cn)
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
	bg = Fn1689(m, l1)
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
	eo = Fn1696(m, l1, l5)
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
	Fn2705(m, W, t, 0, cw+49)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = 68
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
	Fn2688(m, b+144, gI, gJ, ez, eA)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn2688(m, b+128, gK, gL, ez, eA)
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
	Fn2705(m, X, u, 0, cB+49)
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
	Fn2690(m, Z, o, g, 0, -4611967493404098560)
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
		D = 33775696
		goto b
	}
	if base.B2i32(G|o|(4611123068473966592|bC) == 0) == 0 {
		goto a0
	}
	D = 33775704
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
	Fn2690(m, aa, o, g, eE, eF)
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
		E = 33775696
		goto c
	}
	if base.B2i32(e|y|(0|bI) == 0) == 0 {
		goto bh
	}
	E = 33775704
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
	Fn2688(m, b+304, bG, bF, g7, g8)
	a = m.M
	dk = b + 272
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f3 = m.G0
	dl = 16
	ag = f3 - dl
	m.G0 = ag
	Fn2690(m, ag, g9, ha, bE, bH)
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
	Fn2688(m, b+288, bG, bF, e3, e4)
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
	Fn2690(m, ah, hd, he, hf, hg)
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
	Fn2690(m, ai, hj, hk, bE, bH^int64(-9223372036854775807-1))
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
		F = 33775696
		goto d
	}
	if base.B2i32(f|w|(0|bJ) == 0) == 0 {
		goto bs
	}
	F = 33775704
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
	*(*int32)(unsafe.Add(a, _consts[51])) = 68
bv:
	dw = b + 224
	j = base.I32_wrap_i64(bD)
	f6 = m.G0
	c = f6 - 80
	m.G0 = c
	if j < 16384 {
		goto bw
	}
	Fn2688(m, c+32, w, k, 0, 9222809086901354496)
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
	Fn2688(m, c, ap, aq, 0, base.I64_extend_i32_u(aj+16383)<<48)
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
	Fn2705(m, Y, base.I64_extend_i32_u(cF), ev, 112-cG)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = 68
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
	Fn2688(m, b+192, hx, hy, fg, fh)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2688(m, b+176, hz, hA, fg, fh)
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
	D = 33775712
	goto b
bG:
	if o^G|(g^A) == 0 {
		goto bH
	}
	cO = 33775720
bI:
	D = cO
	goto b
bF:
	if o^G|(g^A) == 0 {
		goto bJ
	}
	cN = 33775720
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
	D = 33775712
	goto b
bD:
	cL = base.B2i32(uint64(o) < uint64(G))
	goto bE
bL:
	cM = base.B2i32(uint64(G) < uint64(o))
	goto bM
bJ:
	cN = 33775704
	goto bK
bH:
	cO = 33775704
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
	Fn2705(m, ab, base.I64_extend_i32_u(cZ), eL, 112-c0)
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
	Fn2705(m, ad, v, 0, c6+49)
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
	Fn2705(m, ae, base.I64_extend_i32_u(da), eT, 112-db)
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
	E = 33775712
	goto c
b5:
	if y^e|(p^e) == 0 {
		goto b6
	}
	dh = 33775720
b7:
	E = dh
	goto c
b4:
	if y^e|(p^e) == 0 {
		goto b8
	}
	dg = 33775720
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
	E = 33775712
	goto c
b2:
	de = base.B2i32(uint64(y) < uint64(e))
	goto b3
ca:
	df = base.B2i32(uint64(e) < uint64(y))
	goto cb
b8:
	dg = 33775704
	goto b9
b6:
	dh = 33775704
	goto b7
bi:
	di = 1
	goto bj
bk:
	dj = base.I32_clz(bn) ^ 31
	Fn2705(m, af, base.I64_extend_i32_u(bn), 0, 112-dj)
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
	F = 33775712
	goto d
cg:
	if w^f|(k^f) == 0 {
		goto ch
	}
	du = 33775720
ci:
	F = du
	goto d
cf:
	if w^f|(k^f) == 0 {
		goto cj
	}
	dt = 33775720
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
	F = 33775712
	goto d
cd:
	dr = base.B2i32(uint64(w) < uint64(f))
	goto ce
cl:
	ds = base.B2i32(uint64(f) < uint64(w))
	goto cm
cj:
	dt = 33775704
	goto ck
ch:
	du = 33775704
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
	Fn2688(m, c+64, w, k, 0, 32088147345014784)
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
	Fn2688(m, c+16, e8, e7, 0, 9222809086901354496)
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
	Fn2688(m, c+48, fa, e9, 0, 32088147345014784)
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
	Fn2705(m, ak, base.I64_extend_i32_u(dE), fc, 112-dF)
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
func Fn1753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[52])) = 9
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
	Z = Fn2516(m, 2, 32)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[2]))
	J = Z + cO
	*(*uint8)(unsafe.Add(a, uint32(J)+32)) = uint8(av)
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bO
	bP = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(J))) = bP
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bP
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cP)+33)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	cQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cQ)+34)) = uint8(av)
	cR = 0
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = K + 1
	cS = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	aw = *(*int32)(unsafe.Add(a, _consts[23]))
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
	*(*int32)(unsafe.Add(a, _consts[23])) = L
	bu = L
D:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[24]))
	bv = Fn932(m, cV, bu*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = bv
	if bv != 0 {
		goto l
	}
	Fn1336(m)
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
	Fn2539(m, 33561659)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	co = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	cp = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, _consts[53])) = cp
	dL = *(*int64)(unsafe.Add(a, _consts[54]))
	dM = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[54])) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = dL
	dN = *(*int64)(unsafe.Add(a, _consts[55]))
	dO = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, _consts[55])) = dO
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = dN
	cq = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, _consts[56])) = cq
	H = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if H == co {
		goto g
	}
	cr = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a8 == cr {
		goto g
	}
	if uint32(H) < uint32(a8) {
		goto N
	}
	cs = *(*int32)(unsafe.Add(a, _consts[11]))
	a9 = int32(uint32(H) >> 5)
	ba = cs + a9&134217472 + a9&224
	dP = *(*int64)(unsafe.Add(a, uint32(ba)))
	dQ = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if dP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&(dQ^-1) == 0 {
		goto g
	}
N:
	ct = *(*int32)(unsafe.Add(a, _consts[10]))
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
	dR = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	Fn2534(m, b+184)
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
	Fn2539(m, 33561659)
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
	bR = Fn2538(m, aF, g)
	a = m.M
	n = bR
f:
	if n < 1 {
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[9]))
	if bZ == bY {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE+175)>>3))+uint32(_consts[57]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[4]))))
	af = aG * 12
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	if uint32(bS) <= uint32(u) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5]))) = u + P
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, bW+u, bV, P)
	n = u
	goto f
W:
	bX = Fn2538(m, P, g)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(n)>>4)))) = uint8(g)
	goto c
R:
	if n&8191 != 0 {
		goto c
	}
	goto p
Q:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[36]))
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
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = C + 1
	cc = *(*int32)(unsafe.Add(a, _consts[23]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	al = *(*int32)(unsafe.Add(a, _consts[23]))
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
	*(*int32)(unsafe.Add(a, _consts[23])) = D
	aX = D
ae:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[24]))
	aY = Fn932(m, cf, aX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = aY
	if aY != 0 {
		goto q
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cg = *(*int32)(unsafe.Add(a, _consts[24]))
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
	*(*int32)(unsafe.Add(a, _consts[22])) = z
	a6 = E
	a7 = F
	goto n
b:
	cm = Fn2657(m, f)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a3 == ci {
		goto b
	}
	if uint32(G) < uint32(a3) {
		goto ak
	}
	cj = *(*int32)(unsafe.Add(a, _consts[11]))
	a4 = int32(uint32(G) >> 5)
	a5 = cj + a4&134217472 + a4&224
	dJ = *(*int64)(unsafe.Add(a, uint32(a5)))
	dK = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	if dJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(G)>>4)))%64))&(dK^-1) == 0 {
		goto b
	}
ak:
	ck = *(*int32)(unsafe.Add(a, _consts[10]))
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
	cw = Fn2538(m, bc, ao)
	a = m.M
	s = cw
r:
	if s < 1 {
		goto d
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	if cC == cB {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, _consts[35]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[2]))
	V = cM + s
	*(*int32)(unsafe.Add(a, uint32(V)+116)) = s
	cN = *(*int32)(unsafe.Add(a, uint32(V)+116))
	bg = B
	d = V
	I = V
	bh = cN
	goto z
al:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb+175)>>3))+uint32(_consts[57]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[4]))))
	ap = bd * 12
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6])))
	if !(uint32(cx) <= uint32(U)) {
		*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5]))) = U + be
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[7]))
		*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(U)>>4)))) = uint8(cy)
		s = U
		goto r
	}
	cA = Fn2538(m, be, ao)
	a = m.M
	s = cA
	goto r
s:
	cL = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(ao)
	goto d
an:
	if s&8191 != 0 {
		goto d
	}
	goto s
am:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[36]))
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
	cW = *(*int32)(unsafe.Add(a, _consts[24]))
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
	*(*int32)(unsafe.Add(a, _consts[22])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	da = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, _consts[53])) = da
	em = *(*int64)(unsafe.Add(a, _consts[54]))
	en = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, _consts[54])) = en
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = em
	eo = *(*int64)(unsafe.Add(a, _consts[55]))
	ep = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, _consts[55])) = ep
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eo
	db = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, _consts[56])) = db
	O = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if O == c9 {
		goto h
	}
	dc = 0
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
	if bH == dc {
		goto h
	}
	if uint32(O) < uint32(bH) {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, _consts[11]))
	bI = int32(uint32(O) >> 5)
	bJ = dd + bI&134217472 + bI&224
	eq = *(*int64)(unsafe.Add(a, uint32(bJ)))
	er = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(O)>>4)))%64))&(er^-1) == 0 {
		goto h
	}
aq:
	de = *(*int32)(unsafe.Add(a, _consts[10]))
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
	eu = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	Fn1072(m, b+256, b+104, b+88)
	a = m.M
	goto e
ar:
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = t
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
	Fn1249(m, b+272, b+56, b+40)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		ay = by
		goto m
	}
	goto e
a:
	c2 = Fn2657(m, e)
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
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	if bB == cY {
		goto a
	}
	if uint32(N) < uint32(bB) {
		goto at
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[11]))
	bC = int32(uint32(N) >> 5)
	bD = cZ + bC&134217472 + bC&224
	ec = *(*int64)(unsafe.Add(a, uint32(bD)))
	ed = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if ec&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(N)>>4)))%64))&(ed^-1) == 0 {
		goto a
	}
at:
	c0 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2652(m, b+24, aa, b+8)
	a = m.M
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bE = 0
	A = Fn2654(m, 247, c6, bE)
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
	Fn21(m, az, bL)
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
