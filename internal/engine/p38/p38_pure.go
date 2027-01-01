package p38

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p37"
	"math"
	"unsafe"
)

func Fn73(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, ao, c, D, ap, o, aq, l, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, aJ, p int32
	var aK, F, G, q, r, aL, aM, aN, aO, aP, H, aQ, I, aR, aS, aT int32
	var J, aU, K, L, aV, aW, N, s, O, aX, aY, P, aZ, Q, R, a0 int32
	var a1, t, a2, a3 int32
	var d, g, S, a4, i, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, T, U, V, W, u, bh, bi, bj, X, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, Y, Z, aa, ab, bv, bw, v, bx, by, bz, bA int64
	var bB, bC, ac, n, bD, ad, ae, bE, bF, w, bG, e, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, x, bP, bQ, bR, bS, bT, bU, af, y, bV, bW, h int64
	var ag int64
	var ah, j, z, f, bX, bY, bZ, b0, A, ai, aj, k, b1, ak, B, C float64
	_ = ar
	al = m.G0
	b = al - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+656)) < 131073 {
		goto j
	}
	Fn947(m, b+656)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ao + l1
	ah = *(*float64)(unsafe.Add(a, uint32(c)+3944))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3952)))
	if D != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto p
	}
o:
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	j = base.F64_convert_i32_u(l1)
	z = ah
	o = D
	g = 0
k:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = z
	S = base.I64_extend_i32_u(o) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	Fn2675(m, b+496, b+448, 87664, 1245824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if i == 1 {
		goto q
	}
	l = base.I32_trunc_sat_f64_u(f)
	ar = base.B2i32(i&4294967295 != 1)
	if i&4294967295 != 1 {
		goto r
	}
	if base.B2i32(l == 0)|base.B2i32(l&-5 == 11) != 0 {
		goto d
	}
r:
	if i&4294967295 != 1 {
		goto s
	}
	if l&-2 == 22 {
		goto f
	}
s:
	if i&4294967295 != 1 {
		goto b
	}
	if l != 24 {
		goto b
	}
t:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	Fn2675(m, b+496, b+240, 87816, 1246472)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn2675(m, b+496, b+224, 69448, 1246544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	Fn49(m, b+496, l1, b+208)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	Fn2675(m, b+496, b+192, 87720, 1246616)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	A = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = A
	p = base.I32_wrap_i64(v)
	if p != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto v
	}
u:
	if p == 0 {
		goto w
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	Fn1577(m, b+496, b+176, 4488, b+160, 1246688, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+3952)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+3944)) = A
	if 2 < uint32(p) {
		y = g
		goto g
	}
	h = g
e:
	C = *(*float64)(unsafe.Add(a, uint32(c)+3944))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3952)))
	if t != 7 {
		z = C
		o = t
		g = h
		goto k
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		z = C
		o = t
		g = h
		goto k
	}
p:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2704
	return
a:
	return
w:
	Fn2564(m, 42, 67664)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2564(m, 42, 67664)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	Fn2675(m, b+624, b+400, 87816, 1245896)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if au != 7 {
		goto y
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(bX) == 0 {
		goto b
	}
y:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	Fn2675(m, b+608, b+384, 87816, 1245968)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	Fn2675(m, b+592, b+368, 99432, 1246040)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ax != 7 {
		goto z
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto b
	}
z:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	Fn2675(m, b+496, b+352, 87816, 1246112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	Fn2675(m, b+496, b+336, 99432, 1246184)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	Fn2675(m, b+560, b+320, 99448, 1246256)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	if u != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 0
	goto b
d:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	Fn544(m, b+496, l1, float64(8), b+432, b+416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
q:
	if base.F64_eq(f, float64(15)) != 0 {
		goto d
	}
	if base.F64_eq(f, float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(f, float64(11)) != 0 {
		goto d
	}
	if base.F64_eq(f, float64(23)) != 0 {
		goto f
	}
	if base.F64_eq(f, float64(22)) != 0 {
		goto f
	}
	if base.F64_eq(f, float64(24)) != 0 {
		goto t
	}
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	E = base.B2i32(u != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bZ) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(E)
	if E != 1 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	Fn2675(m, b+496, b+304, 99312, 1246328)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
	if base.I32_wrap_i64(X) != 1 {
		goto B
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
C:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(b0, float64(1))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if aD == 0 {
		goto D
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	Fn1577(m, b+496, b+272, 99312, b+256, 1246400, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
B:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	Fn1114(m, b+496, b+288)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto C
D:
	Fn2564(m, 42, 67664)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if P == aY {
		goto l
	}
	if uint32(l1) < uint32(P) {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = int32(uint32(l1) >> 5)
	R = aZ + Q&134217472 + Q&224
	bV = *(*int64)(unsafe.Add(a, uint32(R)))
	bW = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if bV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bW^-1) == 0 {
		goto l
	}
E:
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(l1)>>9)))) = uint8(a1)
l:
	h = y
	goto e
v:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	ai = *(*float64)(unsafe.Add(a, uint32(c)+3944))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3952)))
	if F != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		h = g
		goto e
	}
F:
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = base.I32_wrap_i64(ac)
	k = ai
	q = F
	r = base.B2i32(g == 6)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	n = base.I64_extend_i32_u(q) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	Fn2675(m, b+496, b+144, 87688, 1246760)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	bE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	Fn2675(m, b+496, b+128, 4488, 1246832)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	bG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if r&1 == 0 {
		aN = 0
		aO = Fn2544(m, aN, 6)
		a = m.M
		aP = *(*int32)(unsafe.Add(a, _consts[1]))
		H = aO + aP
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(H))) = ap + 594
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	Fn64(m, b+496, b+112, l1, b+96, b+80, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if n != 1 {
		goto G
	}
	if ac != 1 {
		goto c
	}
	if base.F64_ne(k, aj) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	aS = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3952)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(c)+3944)) = 0
	y = 6
	goto g
n:
	O = base.I32_wrap_i64(x)
	if O == 0 {
		goto x
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn1577(m, b+496, b+16, 4488, b, 1247984, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+3952)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+3944)) = ak
	af = 6
	if uint32(O) <= 2 {
		h = af
		goto e
	}
	y = af
	goto g
H:
	h = 6
	goto e
c:
	ak = *(*float64)(unsafe.Add(a, uint32(b)+528))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+536)))
	if x != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+3952)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+3944)) = b1
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto i
	}
	aT = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if J == aT {
		goto i
	}
	if uint32(l1) < uint32(J) {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	K = int32(uint32(l1) >> 5)
	L = aU + K&134217472 + K&224
	bP = *(*int64)(unsafe.Add(a, uint32(L)))
	bQ = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bQ^-1) == 0 {
		goto i
	}
I:
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(l1)>>9)))) = uint8(aW)
i:
	B = *(*float64)(unsafe.Add(a, uint32(c)+3944))
	N = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3952)))
	if s != 7 {
		k = B
		q = s
		r = N
		goto m
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		k = B
		q = s
		r = N
		goto m
	}
	goto H
G:
	I = base.I32_wrap_i64(n)
	if I&127 != 67 {
		goto J
	}
	if G&-129 == 67 {
		goto K
	}
J:
	if I != G {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) == base.I32_trunc_sat_f64_u(aj) {
		goto h
	}
	goto c
K:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	aR = Fn2657(m, b+48, b+32)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto h
	goto h
}
func Fn116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ae, b, af, ag, ah, p, j, y, z, k, A, ai, aj, ak, al, am int32
	var an, ao, ap, B, C, aq, q, g, ar, as, c, D, r, at, au, av int32
	var E, aw, ax, F, G, l, H, ay, az, aA, aB, i, h, aC, e, I int32
	var J, aD, n, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, s, aT int32
	var d, aU, aV, aW, K, t, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, L, bi, bj, bk, bl int64
	var bm, u, bn, N, bo, bp, bq, br, O, bs, bt, P, f, Q, R, bu int64
	var bv, bw, bx, by, bz, bA, S, T, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, U, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, V, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, W, X, ce, cf, cg, ch, Y, Z, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var o, v, aa, cC, ab, ac, cD, cE, w, cF, x, ad, cG, cH, cI, cJ float64
	ae = m.G0
	b = ae - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+912)) < 131073 {
		goto h
	}
	Fn947(m, b+912)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	d = 0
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
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	Fn2675(m, b+880, b+720, 68552, 1125008)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	o = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = o
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	j = p + l1
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(y)
	K = 37
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	t = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aW
	z = p + y
	v = *(*float64)(unsafe.Add(a, uint32(z)+136))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = v
	aa = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if t != 1 {
		goto l
	}
	if k != 1 {
		goto c
	}
	if base.F64_ne(aa, v) != 0 {
		goto c
	}
i:
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a2
	Fn2675(m, b+816, b+672, 67648, 1125368)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a4
	Fn2675(m, b+800, b+656, 69592, 1125440)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a6
	Fn2675(m, b+768, b+640, 68400, 1125512)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	bc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	Fn403(m, b+2960, l1, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bh
	L = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = L
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bk
	Fn114(m, b+2960, b+544, b+528)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = l2
m:
	cA = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	m.G0 = b + 2976
	return
a:
	return
n:
	Fn2564(m, 42, 67664)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 7 {
		goto o
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cC) == 0 {
		goto b
	}
o:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	Fn2675(m, b+2960, b+512, 87752, 1125584)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bn
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if u != 1 {
		goto p
	}
	if N != 1 {
		goto d
	}
	if base.F64_ne(ac, ab) != 0 {
		goto d
	}
f:
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bV
	Fn2675(m, b+864, b+320, 67648, 1125800)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	Fn115(m, b+2960, l1, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b0
	V = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l3))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn114(m, b+2960, b+272, b+256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH == 0 {
		goto q
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	Fn1577(m, b+2960, b+240, 4488, b+224, 1125872, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
r:
	s = l3
	goto m
l:
	A = base.I32_wrap_i64(t)
	if A&-129 != 67 {
		goto s
	}
	if k&127 == 67 {
		goto t
	}
s:
	if A != k {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(v) {
		goto i
	}
	goto c
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	ai = Fn2657(m, b+704, b+688)
	a = m.M
	if ai == 0 {
		goto c
	}
	goto i
b:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = o
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	Fn2675(m, b+864, b+208, 68552, 1125944)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	Fn2675(m, b+2960, b+192, 68400, 1126016)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	Fn2675(m, b+800, b+176, 67648, 1126088)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	Fn2675(m, b+784, b+160, 87880, 1126160)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Y
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Z
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	Fn821(m, l3, aO, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	Fn114(m, b+2960, b+48, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR == 0 {
		goto n
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	Fn1577(m, b+2960, b+16, 4488, b, 1126232, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto r
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+904))
	q = base.I32_wrap_i64(O)
	if q != 33 {
		goto u
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	g = b + 752
	ar = 0
	as = m.G0
	c = as - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = *(*float64)(unsafe.Add(a, uint32(b+464)))
	r = D + base.I32_trunc_sat_f64_u(cD)
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if at == ar {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if au != 0 {
		goto w
	}
v:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
e:
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	bu = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bu
	E = base.I32_wrap_i64(R)
	if E == 33 {
		goto x
	}
	if E != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
j:
	m.G0 = c + 48
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = by
	aw = Fn2656(m, b+448, 7664, 6)
	a = m.M
	w = base.F64_convert_i32_s(aw)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = w
	if base.F64_eq(w, float64(0)) != 0 {
		goto b
	}
	if O&4294967295 != 7 {
		goto A
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		goto b
	}
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	Fn2675(m, b+848, b+432, 68344, 1125656)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = o
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(F)
	S = 37
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	G = p + F
	x = *(*float64)(unsafe.Add(a, uint32(G)+344))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = x
	ad = *(*float64)(unsafe.Add(a, uint32(b)+848))
	T = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if T != 1 {
		goto B
	}
	if l != 1 {
		goto b
	}
	if base.F64_ne(ad, x) != 0 {
		goto b
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = o
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	Fn113(m, b+832, az, b+384)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	Fn2675(m, b+816, b+368, 68552, 1125728)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	i = b + 352
	h = b + 336
	aC = m.G0
	e = aC - 32
	m.G0 = e
	U = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if U != 1 {
		goto C
	}
	bN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cG = *(*float64)(unsafe.Add(a, uint32(i)))
	cH = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(bN == 1) & base.F64_eq(cG, cH)
g:
	m.G0 = e + 32
	if n == 0 {
		goto b
	}
	goto f
p:
	B = base.I32_wrap_i64(N)
	C = base.I32_wrap_i64(u)
	if C&-129 != 67 {
		goto D
	}
	if B&-129 == 67 {
		goto E
	}
D:
	if C != B {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ac) != base.I32_trunc_sat_f64_u(ab) {
		goto d
	}
	goto f
E:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	aq = Fn2657(m, b+496, b+480)
	a = m.M
	if aq != 0 {
		goto f
	}
	goto d
u:
	w = base.F64_convert_i32_u(base.B2i32(2 < uint32(q&-5)) & base.B2i32(q&-129 != 67))
	goto z
w:
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(D+av)))
	if f == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2545(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
y:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto j
x:
	bv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bw
	Fn1237(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	cE = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cE))
	goto j
B:
	H = base.I32_wrap_i64(T)
	if H&-129 != 67 {
		goto F
	}
	if l&127 == 67 {
		goto G
	}
F:
	if H != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(x) {
		goto k
	}
	goto b
G:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	ay = Fn2657(m, b+416, b+400)
	a = m.M
	if ay == 0 {
		goto b
	}
	goto k
C:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = base.I32_wrap_i64(U)
	if J&-129 != 67 {
		goto H
	}
	if I&-129 == 67 {
		bO = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bO
		bP = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bP
		bQ = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bQ
		bR = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bR
		aD = Fn2657(m, e+16, e)
		a = m.M
		n = aD
		goto g
	}
H:
	if J != I {
		n = 0
		goto g
	}
	cI = *(*float64)(unsafe.Add(a, uint32(i)))
	cJ = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(cI) == base.I32_trunc_sat_f64_u(cJ))
	goto g
q:
	Fn2564(m, 42, 67664)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var T, a, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, k, l, n, al, am, an, ao, ap, o, p, aq, ar, as int32
	var q, at, au, r, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, aE, aF, s, aG, aH, aI, aJ, aK, aL, aM, aN, t, aO, aP, e int64
	var aQ, aR, aS, aT, aU, u, aV, aW, aX, aY, aZ, a0, v, a1, a2, a3 int64
	var a4, a5, w, x, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, y, bl, bm, bn, z, bo, bp, bq, br, bs, bt, bu, A int64
	var B, C, D, bv, bw, bx, by, bz, bA, E, bB, bC, F, bD, bE, bF int64
	var f, bG, bH, bI, bJ, bK, bL, bM, g, h, bN, bO, G, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, i, H, I, J, K, L, b6, d, N, j, O, b7 float64
	var P, Q, b8, R, b9, S, ca, cb, cc float64
	T = m.G0
	a = T - 2656
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto k
	}
	U = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(U-(a+608)) < 131073 {
		goto k
	}
	Fn947(m, a+608)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	aE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aF
l:
	s = int64(*(*uint32)(unsafe.Add(b, uint32(a)+600)))
	if s != 7 {
		goto q
	}
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto d
	}
q:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aH
	Fn2675(m, a+528, a+512, 87664, 1392416)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if aI != 1 {
		goto m
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.F64_ne(b3, float64(13)) != 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aK
	Fn2675(m, a+576, a+496, 87816, 1392488)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(a)+584))
	if Y != 7 {
		goto r
	}
	b4 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.I32_trunc_sat_f64_u(b4) == 0 {
		goto b
	}
r:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aM
	Fn2675(m, a+528, a+480, 93936, 1392560)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aN
	t = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 2
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	i = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(t) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(b5) == 0))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = i
	H = float64(0)
	if base.F64_gt(i, H)|base.F64_lt(i, H) != 0 {
		goto s
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aP
	Fn409(m, a+560, a+464)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
s:
	e = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aQ
	if 1 < uint64(e+-1) {
		goto t
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+560))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto g
	}
n:
	u = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(u+-1) {
		goto u
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+544))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto o
	}
b:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	P = *(*float64)(unsafe.Add(b, uint32(l2)))
	Q = *(*float64)(unsafe.Add(b, uint32(a)+592))
	D = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if D != 1 {
		goto v
	}
	if C != 1 {
		goto e
	}
	if base.F64_eq(Q, P) != 0 {
		goto d
	}
e:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	Fn2675(m, a+528, a+176, 87688, 1393640)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(a)+536))
	if as != 7 {
		goto f
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.I32_trunc_sat_f64_u(b8) != 0 {
		goto f
	}
	R = *(*float64)(unsafe.Add(b, uint32(l2)))
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	q = base.I32_wrap_i64(E)
w:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bC
	Fn2675(m, a+528, a+160, 4488, 1393712)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = F
	bD = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bD
	if base.I32_wrap_i64(F) != 7 {
		goto x
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.I32_trunc_sat_f64_u(b9) == 0 {
		goto h
	}
x:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bF
	Fn2675(m, a+528, a+144, 4488, 1393784)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f
	bG = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bG
	S = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if f != 1 {
		goto y
	}
	if E != 1 {
		goto c
	}
	if base.F64_ne(S, R) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
i:
	m.G0 = a + 2656
	return
a:
	return
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto i
p:
	Fn2564(m, 42, 67664)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a0
	Fn2675(m, a+528, a+400, 87664, 1393064)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	if v != 1 {
		goto j
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.F64_ne(b6, float64(19)) != 0 {
		goto j
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a3
	Fn2675(m, a+560, a+384, 87856, 1393136)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a5
	Fn2675(m, a+528, a+368, 109800, 1393208)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = w
	ah = Fn2656(m, a+352, 109816, 11)
	b = m.M
	if ah != 0 {
		goto j
	}
	if s != 9 {
		goto z
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a7
	Fn1083(m, a+528, a+320)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a9
A:
	be = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if be == 1 {
		k = a + 560
		goto B
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bg
	Fn1126(m, a+528, a+304)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = a + 528
B:
	d = *(*float64)(unsafe.Add(b, uint32(k)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
D:
	if n&128 == 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bi
	goto i
g:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aU
	Fn510(m, a+544, a+432)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
t:
	if e == 0 {
		goto g
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aS
	ab = Fn2550(m, a+448)
	b = m.M
	if ab != 0 {
		goto n
	}
	goto g
o:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aY
	goto i
u:
	if u == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	ad = Fn2550(m, a+416)
	b = m.M
	if ad == 0 {
		goto b
	}
	goto o
j:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bk
	Fn2675(m, a+528, a+288, 87720, 1393352)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = y
	bl = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bl
	if base.I32_wrap_i64(y) != 7 {
		goto E
	}
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto b
	}
E:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bn
	Fn2675(m, a+528, a+272, 87720, 1393424)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	bo = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bo
	if base.I32_wrap_i64(z) == 0 {
		goto F
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bs
	Fn1577(m, a+528, a+256, 4488, a+240, 1393496, 1)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bu
	Fn2675(m, a+528, a+224, 87720, 1393568)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = A
	goto l
z:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bb
	Fn2675(m, a+528, a+336, 32888, 1393280)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bd
	goto A
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		l = 0
		goto G
	}
	N = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), N)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto H
	}
	O = j
I:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
G:
	n = l
	goto D
H:
	O = base.F64_add(j, N)
	goto I
F:
	Fn2564(m, 42, 67664)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	o = base.I32_wrap_i64(C)
	p = base.I32_wrap_i64(D)
	if p&-129 != 67 {
		goto J
	}
	if o&-129 == 67 {
		goto K
	}
J:
	if p != o {
		goto e
	}
	if base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(P) {
		goto e
	}
	goto d
K:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	aq = Fn2657(m, a+208, a+192)
	b = m.M
	if aq != 0 {
		goto d
	}
	goto e
f:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bO
	Fn2675(m, a+528, a+64, 87688, 1393928)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = G
	cb = *(*float64)(unsafe.Add(b, uint32(a)+528))
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = cb
	bP = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bQ
	Fn2675(m, a+528, a+48, 4488, 1394000)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bS
	if base.I32_wrap_i64(G) == 0 {
		goto p
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bW
	Fn1577(m, a+528, a+32, 4488, a+16, 1394072, 1)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b0
	Fn2675(m, a+528, a, 87688, 1394144)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b1
	cc = *(*float64)(unsafe.Add(b, uint32(a)+528))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = cc
	goto l
c:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bM
	Fn2675(m, a+528, a+96, 4488, 1393856)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	Fn2675(m, a+528, a+80, 87688, 1393640)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(a)+536))
	if ay != 7 {
		goto f
	}
	ca = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto w
	}
	goto f
y:
	r = base.I32_wrap_i64(f)
	if r&-129 != 67 {
		goto L
	}
	if q&-129 == 67 {
		goto M
	}
L:
	if r != q {
		goto c
	}
	if base.I32_trunc_sat_f64_u(S) == base.I32_trunc_sat_f64_u(R) {
		goto h
	}
	goto c
M:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bK
	av = Fn2657(m, a+128, a+112)
	b = m.M
	if av == 0 {
		goto c
	}
	goto h
	goto p
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bu-(b+528)) < 131073 {
		goto g
	}
	Fn947(m, b+528)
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
	Fn2675(m, b+2576, b+416, 87600, 1142432)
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
	Fn2675(m, b+2576, b+400, 90448, 1142504)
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
	Fn2675(m, b+2576, b+384, 90472, 1142576)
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
	Fn2675(m, b+2576, b+368, 90576, 1142648)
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
	Fn1126(m, b+2576, b+352)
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
	Fn1126(m, b+2576, b+336)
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
	Fn442(m, b+496, b+320)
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
	Fn1126(m, b+2576, b+224)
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
	Fn1126(m, b+448, b+208)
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
	Fn442(m, b+496, b+192)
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
	Fn1126(m, b+2576, b+304)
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
	Fn442(m, b+496, b+288)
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
	Fn1126(m, b+2576, b+256)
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
	Fn442(m, b+496, b+240)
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
	bF = Fn2550(m, b+272)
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
	Fn442(m, b+496, b+128)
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
	Fn1126(m, b+2576, b+160)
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
	Fn1126(m, b+448, b+144)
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
	bL = Fn2550(m, b+176)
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
	Fn1126(m, b+2576, b+80)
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
	Fn1126(m, b+448, b+64)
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
	Fn1126(m, b+448, b+32)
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
	Fn1126(m, b+448, b)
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
	bP = Fn2657(m, b+112, b+96)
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
	Fn1126(m, b+2576, b+48)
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
	Fn1126(m, b+2576, b+16)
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
func Fn473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, ao, b, E, l, n, s, t, u, F, ap, aq, ar, as, i, o int32
	var p, q, at, v, w, au, av, G, H, aw, ax, I, x, y, k, J int32
	var ay, az, K, aA, L, aB, N, O, c, d, e, f, g, P, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, z, A, B, aY, Q, R, C, S, T, aZ, D, a0 int32
	var a1, a2, a3, a4, a5 int32
	var h, U, a6, a7, a8, V, a9, W, X, Y, Z, aa, ba, bb, bc, bd int64
	var ab, ac, ad, be, bf, ae, bg, bh, r, bi, bj, bk, bl, af, ag, ah int64
	var bm, bn, bo, bp, bq, br, ai, bs, bt, bu, bv, aj, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, ak, bF, bG, bH, bI, bJ, bK, bL, bM, bN, al int64
	var bO, bP int64
	var bQ, bR, bS, bT, am, an, bU, bV, bW, bX float64
	_, _, _, _, _ = ax, ay, aI, aK, aM
	j = 0
	ao = m.G0
	b = ao - 2736
	m.G0 = b
	E = -1
	l = j
	n = j
	s = j
	t = j
	u = j
	F = j
k:
	if E == 1 {
		c = l
		d = n
		e = s
		f = t
		g = u
		P = F
		goto f
	}
	if 33030144 <= uint32(b+656) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+656)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = u
	Fn947(m, b+656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ar
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	i = as + l1
	bQ = *(*float64)(unsafe.Add(a, uint32(i)+88))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = l
	o = b + 632
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	p = i + 96
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	q = i + 88
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	Fn2675(m, b+608, b+304, 67952, 1089800)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	V = int64(*(*uint8)(unsafe.Add(a, uint32(i)+112)))
	bR = *(*float64)(unsafe.Add(a, uint32(i)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	v = i + 112
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = v
	w = i + 104
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn2675(m, b+488, b+288, 71208, 1089872)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = H
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	if G < aw {
		L = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	ax = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if I <= x {
		J = x
		goto l
	}
	y = x
m:
	if y != 0 {
		goto n
	}
	k = 8
o:
	if k < I {
		y = k
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = k
	J = k
l:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	K = Fn943(m, az, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = K
	if K != 0 {
		goto p
	}
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 2736
	return
q:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto c
r:
	if ak == 0 {
		goto s
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto c
a:
	aY = int32(m.ExcTag)
	bL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aY == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
f:
	if P != 0 {
		goto v
	}
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = Y
	bS = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bS
	if Y != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn2564(m, 42, 67664)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
h:
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	N = aB + L*164 + -164
	O = b + 324
	if O == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	c = w
	d = v
	e = o
	f = p
	g = q
	P = 0
	goto f
p:
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	L = aA
	goto h
n:
	k = y << 1
	goto o
x:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	bU = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bU
	if ah != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn2564(m, 42, 67664)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
e:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aN + -1
	goto d
v:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aL + -1
	af = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = 1
	goto d
w:
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	Fn1577(m, b+472, b+272, 67952, b+256, 1089944, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bd
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	bT = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = bT
	if ab != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn2564(m, 42, 67664)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
z:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	ad = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	Fn1577(m, b+440, b+240, 71208, b+224, 1090016, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ae+-1) {
		goto A
	}
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto e
	}
B:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	Fn1740(m, b+408, b+192, b+176)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aJ + -1
	bk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = 2
	goto d
A:
	if ae == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	aG = Fn2550(m, b+208)
	a = m.M
	if aG == 0 {
		goto e
	}
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	Fn1577(m, b+360, b+160, 67952, b+144, 1090088, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	bV = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = bV
	if ai != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn2564(m, 42, 67664)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	Fn1577(m, b+344, b+128, 71208, b+112, 1090160, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	bW = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	bw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	Fn2675(m, b+520, b+96, 71200, 1090232)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	Fn2675(m, b+504, b+80, 71048, 1090304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	Fn1740(m, b+328, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+588))
	if aV != 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	Fn2562(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+588))
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aX != 2 {
		goto r
	}
	if ak == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	z = b + 32
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A < 6 {
		goto i
	}
	if A&2147483519 == 67 {
		goto i
	}
	bX = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bX) != 0) != 0 {
		B = z
		goto E
	}
i:
	B = b + 16
E:
	bJ = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto c
t:
	Q = int32(bL)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	C = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 324
	T = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if T == 0 {
		goto j
	}
	if S == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aZ == S {
		goto F
	}
	D = 0
G:
	if D != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+2732))
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+2728))
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+2724))
		a3 = *(*int32)(unsafe.Add(a, uint32(b)+2720))
		a4 = *(*int32)(unsafe.Add(a, uint32(b)+2716))
		E = D
		l = a3
		n = a4
		s = a2
		t = a1
		u = a0
		F = R
		goto k
	}
	Fn21(m, C, R)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	D = T
	goto G
s:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto c
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, v, ar, as, w, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, x, y, aW, z, A, l, h, aX int32
	var aY, aZ, a0, i, a1, a2, j, B, C, D, E, d, F, a3, G, a4 int32
	var a5, e, a6, g, n, H, o, a7, a8, a9, p, q, r, ba, bb, I int32
	var J, bc int32
	var c, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, K, L, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, s, bD, bE int64
	var bF, bG, bH, bI, bJ, t, bK, bL, bM, bN, bO, bP, bQ, u, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, N, b2, b3, b4, b5, b6, b7 int64
	var b8, O, P, b9, ca, cb, cc, cd, ce, Q, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var R, S, cB, T, cC, cD, cE int64
	var U, V, k, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, cF float64
	var ai, aj, ak, cG, cH, cI, cJ, f, cK, cL, cM float64
	al = m.G0
	b = al - 2864
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+784)) < 131073 {
		goto f
	}
	Fn947(m, b+784)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	Fn2675(m, b+768, b+576, 94696, 1336976)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	Fn2675(m, b+752, b+560, 94720, 1337048)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	Fn2675(m, b+2848, b+544, 107744, 1337120)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	v = Fn2656(m, b+528, 107760, 8)
	a = m.M
	if v != 0 {
		w = v
		goto m
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	Fn2675(m, b+736, b+512, 107744, 1337192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	as = Fn2656(m, b+496, 107776, 5)
	a = m.M
	w = as
m:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	U = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = U
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bs
	Fn2675(m, b+720, b+480, 75776, 1337264)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	au = Fn2656(m, b+464, 98320, 4)
	a = m.M
	if au != 0 {
		goto n
	}
	k = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = k
	W = float64(0)
	if base.F64_gt(k, W)|base.F64_lt(k, W) != 0 {
		goto p
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	Fn2675(m, b+688, b+416, 107824, 1337408)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	ay = Fn2656(m, b+400, 98320, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	if ay != 0 {
		goto q
	}
	X = float64(1)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = X
p:
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bD
	if 1 < uint64(s+-1) {
		goto s
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto c
	}
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	if 1 < uint64(t+-1) {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto d
	}
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	bR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bR
	if 1 < uint64(u+-1) {
		goto u
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+672))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto e
	}
i:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	Fn2675(m, b+624, b+240, 103864, 1337696)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 0
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = N
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if b2 != N {
		goto v
	}
	ah = float64(0)
	cF = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ge(cF, ah) == 0 {
		f = ah
		goto b
	}
w:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b8
	Fn2675(m, b+2848, b+192, 107872, 1337768)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	O = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = ai
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = P
	if O != P {
		goto x
	}
	aj = float64(0)
	if base.F64_ge(ai, aj) == 0 {
		f = aj
		goto b
	}
y:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	Fn2675(m, b+2848, b+144, 98800, 1337840)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	Fn2675(m, l0, b+128, 103880, 1337912)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = ak
	if Q != 1 {
		goto j
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ch != 1 {
		goto j
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_le(ak, cG) != 0 {
		goto k
	}
	f = float64(0)
b:
	y = b + 2848
	aW = 4
	z = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[12]))))
	l = z * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if uint32(aX) <= uint32(h) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = h + A
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	aZ = 7
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(h)>>4)))) = uint8(aZ)
	i = h
A:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(i)
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	j = a2 + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aW)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(a1)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	B = i + 16
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto B
	}
	D = C
C:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = E + base.I32_trunc_sat_f64_u(cK)
	cL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cL
	cz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = U
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cz)
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(F)
	cM = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cM
	cA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	a3 = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a3)
	G = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	if G != 0 {
		goto D
	}
	a4 = 0
	a5 = m.G0
	e = a5 - 32
	m.G0 = e
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17])))
	n = Fn2635(m, g, g)
	a = m.M
	H = g << 3
	if H == a4 {
		goto E
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, uint32(o+n)+4))
	base.MemoryCopy(m, o+a7, o+107936, H)
E:
	if g < 1 {
		goto F
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	p = 107936
	q = a8
	r = a9
G:
	R = *(*int64)(unsafe.Add(a, uint32(r+p)))
	if R&-8796093022208 != -1618481116086272 {
		I = r
		goto H
	}
	ba = Fn2644(m, base.I32_wrap_i64(R))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(ba)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	cB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cB
	Fn2641(m, n, q, e)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	I = bb
H:
	J = q + 1
	if g != J {
		p = p + 8
		q = J
		r = I
		goto G
	}
F:
	m.G0 = e + 32
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(n)
	cC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1501(m, b+2848, b+16, 1070216, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
I:
	m.G0 = b + 2864
	return
a:
	return
n:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	Fn2675(m, b+704, b+448, 107792, 1337336)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	aw = Fn2656(m, b+432, 107808, 7)
	a = m.M
	if aw != 0 {
		goto J
	}
	V = float64(1)
K:
	k = V
	goto o
J:
	V = float64(0)
	goto K
q:
	X = float64(0)
	goto r
c:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	Fn2675(m, b+672, b+368, 107840, 1337480)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	aB = Fn2656(m, b+352, 98320, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	if aB != 0 {
		goto L
	}
	aa = float64(1)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aa
	goto g
s:
	if s == 0 {
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	az = Fn2550(m, b+384)
	a = m.M
	if az != 0 {
		goto g
	}
	goto c
L:
	aa = float64(0)
	goto M
d:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	Fn2675(m, b+656, b+320, 107840, 1337552)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bQ
	aE = Fn2656(m, b+304, 98320, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	if aE != 0 {
		goto N
	}
	ad = float64(1)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ad
	goto h
t:
	if t == 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bM
	aC = Fn2550(m, b+336)
	a = m.M
	if aC != 0 {
		goto h
	}
	goto d
N:
	ad = float64(0)
	goto O
e:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	Fn2675(m, b+640, b+272, 107848, 1337624)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	aH = Fn2656(m, b+256, 107864, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	if aH != 0 {
		goto P
	}
	ag = float64(1)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ag
	goto i
u:
	if u == 0 {
		goto e
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	aF = Fn2550(m, b+288)
	a = m.M
	if aF != 0 {
		goto i
	}
	goto e
P:
	ag = float64(0)
	goto Q
v:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	aJ = Fn2669(m, b+224, b+208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ <= 0 {
		goto w
	}
	f = float64(0)
	goto b
x:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	aM = Fn2669(m, b+176, b+160)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM <= 0 {
		goto y
	}
	f = float64(0)
	goto b
k:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	Fn2675(m, b+2848, b+80, 98792, 1337984)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	co = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	*(*float64)(unsafe.Add(a, uint32(l0))) = cH
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	Fn2675(m, b+608, b+64, 107888, 1338056)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cr != 1 {
		goto l
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if cs != 1 {
		goto l
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l0)))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	x = base.F64_le(cI, cJ)
R:
	f = base.F64_convert_i32_u(x)
	goto b
j:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	aQ = Fn2669(m, b+112, b+96)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= 0 {
		goto k
	}
	f = float64(0)
	goto b
l:
	ct = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	aU = Fn2669(m, b+48, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	x = base.B2i32(aU < 1)
	goto R
z:
	a0 = Fn2566(m, A, 7)
	a = m.M
	i = a0
	goto A
B:
	D = B
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(G)
	goto I
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aZ, b, a0, a1, j, O, P, A, p, a2, a3, a4, a5, f, a6, Q int32
	var a7, R, a8, k, a9, ba, bb, bc, S, T, B, q, bd, be, bf, bg int32
	var l, bh, U, r, V, W, bi, X, bj, Y, Z, bk, aa, ab, C, s int32
	var bl, bm, bn, bo, t, bp, bq, u, ac, ad, ae, c, br, bs, bt, af int32
	var bu, bv, h, bw, n, D, ag, E, bx, by, bz, F, G, H, bA, bB int32
	var ah, ai, bC, bD, aj, bE, ak, al, bF, bG, am, an, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, ao, ap, aq, I, v, b3, b4, b5, o, w, ar, b6, as, b7 int32
	var J, at, au, b8, b9, av, ca, cb, cc int32
	var d, cd, ce, aw, cf, cg, ch, ci, ax, cj, ck, cl, cm, cn, co, cp int64
	var K, ay, az, cq, aA, cr, cs, ct, cu, L, cv, cw, aB, cx, cy, cz int64
	var x, aC, aD, cA, cB, aE, aF, cC, cD, y, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, N, aG, aH, cM, cN, cO, cP, aI, aJ, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, aK, aL, aM, aN, aO, aP, aQ, aR, z int64
	var aS, i, aT, aU, aV, di, e, dj, dk, dl, dm int64
	var aW, aX, dn, aY, do, dp, dq, dr, ds, dt, du, g float64
	aZ = m.G0
	b = aZ - 3008
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a0-(b+944)) < 131073 {
		goto e
	}
	Fn947(m, b+944)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[12]))))
	A = O * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	if uint32(a2) <= uint32(p) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))) = p + P
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = 37
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(p)>>4)))) = uint8(a4)
	f = p
k:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a6+f))) = l1
	Q = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	R = a7 + f + Q
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(Q)
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a8+f)+4)) = 1
	k = j + f
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ce
	Fn755(m, b+2992, a9, b+592)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(aw+-1) {
		goto l
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		goto b
	}
m:
	ao = 72
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[12]))))
	I = ap * 12
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	if uint32(b3) <= uint32(v) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13]))) = v + aq
	b4 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(v)>>4)))) = uint8(ao)
	o = v
o:
	w = j + o
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aL = 4647239826423152640
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	ar = b + 560
	g = *(*float64)(unsafe.Add(a, uint32(ar)))
	aN = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	aO = aN + -1
	if 3 < uint64(aO) {
		goto c
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto p
	}
	aP = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aP) {
		goto q
	}
	aQ = aP
r:
	z = aQ
f:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = b9 + o
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	if z == 0 {
		goto s
	}
	aS = z
t:
	*(*int64)(unsafe.Add(a, uint32(av+b8)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	aT = 4647239826423152640
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(o)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	di = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = di
	Fn841(m, b+928, b+544, b+528, b+512, b+496)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	dj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dk
	Fn1109(m, b+752, b+480, b+464, b+448, b+432)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dm
	Fn2562(m, b+416)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	a5 = Fn2566(m, P, 37)
	a = m.M
	f = a5
	goto k
b:
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	Fn2675(m, b+928, b+400, 73800, 1266416)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ax
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cj
	if base.I32_wrap_i64(ax) != 7 {
		goto u
	}
	dn = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dn) == 0 {
		goto g
	}
u:
	ck = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cn
	S = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[12]))))
	B = S * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	if uint32(bd) <= uint32(q) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13]))) = q + T
	be = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = 72
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(q)>>4)))) = uint8(bf)
	l = q
w:
	bh = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	r = U + l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	V = l + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, U+V, int32(0), int32(32))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(j+l))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 72
	aY = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = aY
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	X = Fn2544(m, W, 6)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = X + bj
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi + 416
	Z = b + 880
	bk = 16
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[12]))))
	C = aa * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	if uint32(bl) <= uint32(s) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13]))) = s + ab
	bm = *(*int32)(unsafe.Add(a, _consts[15]))
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(s)>>4)))) = uint8(bn)
	t = s
y:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(t)
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	u = bq + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bk)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	ac = t + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto z
	}
	ae = ad
A:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ae
	do = *(*float64)(unsafe.Add(a, uint32(b)+880))
	c = j + base.I32_trunc_sat_f64_u(do)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = dp
	co = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(co)
	cp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(cp)
	br = 519
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1208420291
	bs = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(bs)
	dq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = dq
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4679457716140244992
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = K
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aY
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = base.F64_convert_i32_u(X)
	bt = 9
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bt)
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if af != 0 {
		goto B
	}
	bu = 0
	bv = m.G0
	h = bv - 32
	m.G0 = h
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[23])))
	D = Fn2635(m, n, n)
	a = m.M
	ag = n << 3
	if ag == bu {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bx, E+100280, ag)
C:
	if n < 1 {
		goto D
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	F = 100280
	G = by
	H = bz
E:
	ay = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if ay&-8796093022208 != -1618481116086272 {
		ah = H
		goto F
	}
	bA = Fn2644(m, base.I32_wrap_i64(ay))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(bA)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = az
	cq = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = cq
	Fn2641(m, D, G, h)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = bB
F:
	ai = G + 1
	if n != ai {
		F = F + 8
		G = ai
		H = ah
		goto E
	}
D:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(D)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	cr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	Fn1501(m, b+672, b+384, 1064384, b+368)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
G:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	L = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cu
	dr = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = L
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto d
	}
	bD = 0
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	if aj == bD {
		goto d
	}
	if uint32(f) < uint32(aj) {
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = int32(uint32(f) >> 5)
	al = bE + ak&134217472 + ak&224
	cv = *(*int64)(unsafe.Add(a, uint32(al)))
	cw = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if cv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(cw^-1) == 0 {
		goto d
	}
H:
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(f)>>9)))) = uint8(bG)
d:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	an = j + am
	ds = *(*float64)(unsafe.Add(a, uint32(an)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ds
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(an)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cx
	Fn2675(m, b+2992, b+352, 67952, 1266632)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if bI != 7 {
		goto I
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if base.I32_trunc_sat_f64_u(dt) == 0 {
		goto J
	}
I:
	cy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aC
	aD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aD
	cA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	Fn1729(m, b+672, b+336, b+320, b+304)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
K:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	cE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	cI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	Fn1729(m, b+672, b+256, b+240, b+224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	Fn2675(m, b+672, b+208, 68704, 1266704)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aG
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l6))) = aG
	aH = N & 4294967295
	if aH != 7 {
		goto h
	}
	du = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(du) != 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bN == 0 {
		goto L
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	Fn1577(m, b+672, b+80, 68704, b+64, 1266776, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aJ
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn1577(m, b+672, b+48, 4208, b+32, 1064528, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	Fn484(m, b+672, bQ, b+16, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
g:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bY == 0 {
		goto M
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dh
N:
	m.G0 = b + 3008
	return
l:
	if aw == 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	bb = Fn2550(m, b+576)
	a = m.M
	if bb != 0 {
		goto m
	}
	goto b
O:
	Fn2564(m, 42, 67664)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2564(m, 42, 67664)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2564(m, 42, 67664)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2564(m, 42, 67664)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bg = Fn2566(m, T, 72)
	a = m.M
	l = bg
	goto w
x:
	bo = Fn2566(m, ab, 7)
	a = m.M
	t = bo
	goto y
z:
	ae = ac
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(af)
	goto G
J:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	cC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	Fn1577(m, b+672, b+288, 100248, b+272, 1064456, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto K
h:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cZ
	Fn2675(m, b+672, b+192, 4208, 1268792)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bT == 0 {
		goto Q
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c5
	Fn1577(m, b+672, b+176, 4208, b+160, 1268864, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c7
	if aH == 0 {
		goto P
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = db
	Fn1577(m, b+864, b+144, 4208, b+128, 1268936, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bW == 0 {
		goto O
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	Fn1577(m, b+848, b+112, 68704, b+96, 1269008, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto g
M:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto N
n:
	b5 = Fn2566(m, aq, ao)
	a = m.M
	o = b5
	goto o
c:
	z = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto f
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
R:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
S:
	z = base.I64_extend_i32_u(au) | -2212217395085312
	goto f
q:
	aQ = 9221120237041090560
	goto r
i:
	b6 = 0
	as = Fn2544(m, b6, 4)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	J = as + b7
	aR = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(g, float64(0))
	if uint64(aR) < 4294967296 {
		goto T
	}
	at = 2
U:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = at
	au = as
	goto S
T:
	at = 1
	goto U
s:
	aS = -2243003720663040
	goto t
}
func Fn797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aT, b, aU, aV, E, w, F, aW, aX, aY, aZ, a0, a1, a2, G, a3 int32
	var a4, a5, a6, H, I, a7, l, J, a8, a9, ba, bb, K, L, N, x int32
	var n, bc, bd, be, i, o, O, bf, P, bg, y, Q, R, bh, bi, S int32
	var bj, bk, bl, bm, bn, bo, bp, T, U, V, z, p, bq, br, bs, j int32
	var q, W, bt, X, bu, A, Y, Z, bv, bw, aa, bx, by, bz int32
	var k, ab, B, ac, r, ad, bA, bB, bC, ae, bD, bE, bF, bG, af, ag int64
	var bH, bI, bJ, bK, ah, ai, bL, bM, bN, bO, bP, bQ, aj, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, s, ak, al, b1, b2, b3, b4, b5, b6 int64
	var C, b7, b8, b9, am, an, ao, ap, aq, ar, as, t, at, g, au, av int64
	var aw, ca, c, cb, cc, cd, ce, D, cf, cg, ch, ci, cj, ck, cl, cm int64
	var ax, ay, az, aA, aB, aC, aD, aE, u, aF, h, aG, aH, aI, cn, d int64
	var co, cp, cq, cr int64
	var cs, ct, cu, cv, aJ, aK, aL, aM, cw, aN, aO, aP, aQ, aR, cx, e float64
	var cy, v, aS, f float64
	aT = m.G0
	b = aT - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+1040)) < 131073 {
		goto f
	}
	Fn947(m, b+1040)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab == k {
		goto v
	}
	if ab != 7 {
		goto g
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cs) != 0 {
		goto g
	}
v:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if B == 0 {
		goto h
	}
	ct = *(*float64)(unsafe.Add(a, uint32(l5)))
	E = base.I32_trunc_sat_f64_u(ct)
	if B != 7 {
		goto w
	}
	if E == 0 {
		goto h
	}
w:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ac == 0 {
		goto x
	}
	if ac != 7 {
		goto i
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cu) != 0 {
		goto i
	}
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	F = w + l1
	cv = *(*float64)(unsafe.Add(a, uint32(F)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cv
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = r
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(F)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	Fn1729(m, b+832, b+480, b+464, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(ae+-1) {
		goto y
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto j
	}
b:
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bQ
h:
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aj != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4607182418800017408
A:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
B:
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bS
g:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	Fn789(m, l4, b+176)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 0 {
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	Fn1577(m, b+1024, b+160, 92904, b+144, 1202048, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn2675(m, b+3104, b+128, 92752, 1202120)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ak
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l5))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if s != 1 {
		goto D
	}
	l = base.B2i32(al == 1) & base.F64_eq(aO, aN)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(l)
	if l == 0 {
		goto l
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	J = 0
	a8 = Fn2656(m, b+80, J, J)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	if a8 != 0 {
		goto E
	}
	aP = float64(1)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aP
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = C
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b7
	if 1 < uint64(C+-1) {
		goto G
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto m
	}
n:
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	v = cy
H:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = v
	if 1 < uint64(D+-1) {
		goto I
	}
	aS = float64(0)
	if base.F64_gt(v, aS)|base.F64_lt(v, aS) == 1 {
		goto o
	}
c:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	Fn791(m, b+3104, b, b)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		ax = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
		*(*int64)(unsafe.Add(a, uint32(l0))) = ax
		m.G0 = b + 3120
		return
	}
a:
	return
p:
	T = 72
	U = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[12]))))
	z = U * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	if uint32(bq) <= uint32(p) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13]))) = p + V
	br = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(p)>>4)))) = uint8(T)
	j = p
K:
	q = w + j
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	ay = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	W = b + 336
	f = *(*float64)(unsafe.Add(a, uint32(W)))
	aA = *(*int64)(unsafe.Add(a, uint32(W)+8))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto d
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	aC = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aC) {
		goto M
	}
	aD = aC
N:
	u = aD
q:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = bw + j
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	if u == 0 {
		goto O
	}
	aF = u
P:
	*(*int64)(unsafe.Add(a, uint32(aa+bv)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	aG = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(j)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	cn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	Fn841(m, b+992, b+320, b+304, b+288, b+272)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	Fn1109(m, b+720, b+256, b+240, b+224, b+208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	Fn2562(m, b+192)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2564(m, 42, 67664)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	K = 72
	L = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[12]))))
	x = L * 12
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	if uint32(bc) <= uint32(n) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))) = n + N
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(n)>>4)))) = uint8(K)
	i = n
R:
	o = bb + i
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	am = 4636174341401214976
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	O = b + 640
	e = *(*float64)(unsafe.Add(a, uint32(O)))
	ao = *(*int64)(unsafe.Add(a, uint32(O)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto e
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto S
	}
	aq = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aq) {
		goto T
	}
	ar = aq
U:
	t = ar
r:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bi + i
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	if t == 0 {
		goto V
	}
	at = t
W:
	*(*int64)(unsafe.Add(a, uint32(S+bh)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	au = 4636174341401214976
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(i)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	ca = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	Fn841(m, b+1024, b+624, b+608, b+592, b+576)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cc
	Fn1109(m, b+896, b+560, b+544, b+528, b+512)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ce
	Fn2562(m, b+496)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if base.I32_wrap_i64(B) != 72 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w+E)))
	aM = base.F64_convert_i32_u(aY)
Y:
	if base.F64_gt(aM, float64(1)) == 0 {
		goto s
	}
	goto p
y:
	if ae == 0 {
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bE
	aX = Fn2550(m, b+432)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto j
s:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	Fn1730(m, b+3104, b+368, b+352)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bO
	goto b
Z:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bK
	a0 = Fn2669(m, b+400, b+384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == -1 {
		goto p
	}
	goto s
X:
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bG
	Fn1737(m, b+3104, b+416)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	af = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = aL
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ag
	if af != ag {
		goto Z
	}
	aM = aL
	goto Y
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	cw = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = base.B2i32(aj == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cw) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(G)
	if G != 1 {
		goto B
	}
	goto A
D:
	H = base.I32_wrap_i64(al)
	I = base.I32_wrap_i64(s)
	if I&-129 != 67 {
		goto aa
	}
	if H&-129 == 67 {
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
		b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
		b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
		a7 = Fn2657(m, b+112, b+96)
		a = m.M
		l = a7
		goto k
	}
aa:
	if I != H {
		*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 0
		goto l
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(aO) == base.I32_trunc_sat_f64_u(aN))
	goto k
E:
	aP = float64(0)
	goto F
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	ba = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	cx = *(*float64)(unsafe.Add(a, uint32(l5)))
	v = base.F64_convert_i32_u(base.B2i32(ba != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cx) != 0))
	goto H
G:
	if C == 0 {
		goto n
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	a9 = Fn2550(m, b+64)
	a = m.M
	if a9 == 0 {
		goto n
	}
	goto m
Q:
	be = Fn2566(m, N, K)
	a = m.M
	i = be
	goto R
e:
	t = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto r
S:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
ab:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	R = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ac:
	t = base.I64_extend_i32_u(R) | -2212217395085312
	goto r
T:
	ar = 9221120237041090560
	goto U
t:
	bf = 0
	P = Fn2544(m, bf, 4)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	y = P + bg
	as = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(e, float64(0))
	if uint64(as) < 4294967296 {
		goto ad
	}
	Q = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Q
	R = P
	goto ac
ad:
	Q = 1
	goto ae
V:
	at = -2243003720663040
	goto W
o:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	Fn1577(m, b+992, b+32, 4392, b+16, 1202192, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
I:
	if D == 0 {
		goto c
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	bn = Fn2550(m, b+48)
	a = m.M
	if bn == 0 {
		goto c
	}
	goto o
J:
	bs = Fn2566(m, V, T)
	a = m.M
	j = bs
	goto K
d:
	u = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
L:
	if base.F64_ge(f, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	Z = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ag:
	u = base.I64_extend_i32_u(Z) | -2212217395085312
	goto q
M:
	aD = 9221120237041090560
	goto N
u:
	bt = 0
	X = Fn2544(m, bt, 4)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	A = X + bu
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(f, float64(0))
	if uint64(aE) < 4294967296 {
		goto ah
	}
	Y = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Y
	Z = X
	goto ag
ah:
	Y = 1
	goto ai
O:
	aF = -2243003720663040
	goto P
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cb, b, cc, cd, L, k, r, N, ce, e, an, cf, ao, O, cg, ch int32
	var ci, cj, ck, cl, cm, ap, cn, aq, ar, P, w, co, cp, cq, cr, x int32
	var cs, ct, y, as, at, au, cu, cv, cw, av, cx, Q, aw, ax, cy, s int32
	var R, cz, f, ay, cA, az, S, cB, cC, cD, cE, cF, cG, cH, aA, cI int32
	var aB, aC, T, z, cJ, cK, cL, cM, A, cN, cO, B, aD, aE, aF, cP int32
	var cQ, cR, aG, cS, U, aH, aI, cT, t, V, cU, g, aJ, cV, aK, W int32
	var cW, cX, cY, cZ, c0, c1, c2, aL, c3, aM, aN, X, C, c4, c5, c6 int32
	var c7, D, c8, c9, E, aO, aP, aQ, da, db, dc, aR, dd, Y, aS, aT int32
	var de, u, Z, df, h, aU, dg, aV, aa, dh, di, dj, dk, dl, dm, dn int32
	var aW, do, aX, aY, ab, F, dp, dq, dr, ds, G, dt, du, H, aZ, a0 int32
	var a1, dv, dw, dx, a2, dy, ac, a3, a4, dz, dA, a5, a6, ad, I, dB int32
	var dC, dD, dE, J, dF, dG, K, a7, a8, a9, i, dH, ba, dI, dJ, l int32
	var dK, v, ae, bb, af, dL, dM, dN, ag, ah, ai, dO, dP, bc, bd, dQ int32
	var dR, dS, dT, dU int32
	var d, be, j, dV, bf, n, bg, bh, bi, bj, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, bk, bl, bm, bn, aj, bo, bp, d4, d5, d6, bq, d7, br, o int64
	var bs, bt, bu, bv, d8, d9, ea, eb, ec, ed, ee, ef, bw, bx, by, bz int64
	var ak, bA, bB, eg, eh, ei, bC, ej, bD, p, bE, bF, bG, bH, ek, el int64
	var em, en, eo, ep, eq, er, bI, bJ, bK, bL, al, bM, bN, es, et, eu int64
	var bO, ev, bP, q, bQ, bR, bS, bT, ew, ex, ey, ez, eA, eB, eC, eD int64
	var bU, bV, bW, bX, am, bY, bZ, eE, eF, eG, b0, b1, eH, b2, eI, eJ int64
	var eK int64
	var c, eL, eM, eN, b3, b4, eO, eP, eQ, eR, b5, b6, eS, eT, eU, eV float64
	var b7, b8, eW, eX, eY, eZ, b9, ca, e0, e1 float64
	cb = m.G0
	b = cb - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cc-(b+896)) < 131073 {
		goto j
	}
	Fn947(m, b+896)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
j:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	k = L + l1
	be = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eL = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	dV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dV
	r = b + 688
	N = b + 528
	ce = m.G0
	e = ce - 48
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if an == 6 {
		goto E
	}
	if an != 33 {
		goto F
	}
	cf = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	eM = *(*float64)(unsafe.Add(a, uint32(N)))
	O = ao + base.I32_trunc_sat_f64_u(eM)
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if cg == cf {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ch != 0 {
		goto H
	}
G:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bf
b:
	bh = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(e))) = bi
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bh
	Fn1170(m, r, e)
	a = m.M
k:
	m.G0 = e + 48
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(bj+-1) {
		goto I
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto l
	}
m:
	Fn2564(m, 42, 68208)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
E:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	eN = *(*float64)(unsafe.Add(a, uint32(N)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+base.I32_trunc_sat_f64_u(eN))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[26]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(cl)>>4) & 1)
	goto k
F:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto k
H:
	ci = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ao+ci)))
	if n == 0 {
		bg = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bg
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bg
		goto b
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
		goto b
	}
	if n&4398046511104 != 0 {
		Fn2545(m, e+32, n)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto b
l:
	ap = b + 864
	cn = 2
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[12]))))
	P = aq * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	co = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	if uint32(co) <= uint32(w) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13]))) = w + ar
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	cq = 7
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(w)>>4)))) = uint8(cq)
	x = w
K:
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_convert_i32_u(x)
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ct + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(cn)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cs)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	as = x + 16
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto L
	}
	au = at
M:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = au
	dY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dZ
	Fn2675(m, b+848, b+496, 328, 1234376)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d3
	Fn1276(m, b+672, b+480, b+464)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = -536561674255608
	bk = j + -1
	if 3 < uint64(bk) {
		goto f
	}
	switch base.I32_wrap_i64(bk) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	bl = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(bl) {
		goto O
	}
	bm = bl
P:
	aj = bm
n:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	Fn1765(m, b+672, b+448, b+432, b+416, 2, b+656)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	eO = *(*float64)(unsafe.Add(a, uint32(b)+672))
	eP = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eP
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d7
	s = b + 640
	R = b + 400
	cz = m.G0
	f = cz - 48
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ay == 6 {
		goto Q
	}
	if ay != 33 {
		goto R
	}
	cA = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	eQ = *(*float64)(unsafe.Add(a, uint32(R)))
	S = az + base.I32_trunc_sat_f64_u(eQ)
	cB = *(*int32)(unsafe.Add(a, uint32(S)))
	if cB == cA {
		goto S
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if cC != 0 {
		goto T
	}
S:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = br
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = br
c:
	bt = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(f))) = bu
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bt
	Fn1170(m, s, f)
	a = m.M
o:
	m.G0 = f + 48
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(bv+-1) {
		goto U
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto p
	}
q:
	Fn2564(m, 42, 68208)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if bj == 0 {
		goto m
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dX
	cm = Fn2550(m, b+512)
	a = m.M
	if cm == 0 {
		goto m
	}
	goto l
J:
	cr = Fn2566(m, ar, 7)
	a = m.M
	x = cr
	goto K
L:
	au = as
	goto M
f:
	aj = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto n
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
V:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
W:
	aj = base.I64_extend_i32_u(ax) | -2212217395085312
	goto n
O:
	bm = 9221120237041090560
	goto P
r:
	cw = 0
	av = Fn2544(m, cw, 4)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = av + cx
	bn = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(c, float64(0))
	if uint64(bn) < 4294967296 {
		goto X
	}
	aw = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	ax = av
	goto W
X:
	aw = 1
	goto Y
Q:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = *(*float64)(unsafe.Add(a, uint32(R)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+base.I32_trunc_sat_f64_u(eR))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[26]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(cG)>>4) & 1)
	goto o
R:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto o
T:
	cD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = *(*int64)(unsafe.Add(a, uint32(az+cD)))
	if o == 0 {
		bs = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = bs
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = bs
		goto c
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
		goto c
	}
	if o&4398046511104 != 0 {
		Fn2545(m, f+32, o)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
p:
	aA = b + 816
	cI = 2
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[12]))))
	T = aB * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	cJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	if uint32(cJ) <= uint32(z) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13]))) = z + aC
	cK = *(*int32)(unsafe.Add(a, _consts[15]))
	cL = 7
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(z)>>4)))) = uint8(cL)
	A = z
aa:
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_convert_i32_u(A)
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	B = cO + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(cI)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cN)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	aD = A + 16
	aE = 2147483647
	if uint32(aD) < uint32(aE) {
		goto ab
	}
	aF = aE
ac:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	ea = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eb
	Fn2675(m, b+800, b+368, 328, 1234448)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ef
	Fn1276(m, b+672, b+352, b+336)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = -536561674255592
	bw = j + -1
	if 3 < uint64(bw) {
		goto g
	}
	switch base.I32_wrap_i64(bw) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ad
	}
	bx = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(bx) {
		goto ae
	}
	by = bx
af:
	ak = by
s:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	eg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	Fn1765(m, b+672, b+320, b+304, b+288, 2, b+624)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+680))
	eS = *(*float64)(unsafe.Add(a, uint32(b)+672))
	eT = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = eT
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	ej = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ej
	t = b + 608
	V = b + 272
	cU = m.G0
	g = cU - 48
	m.G0 = g
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aJ == 6 {
		goto ag
	}
	if aJ != 33 {
		goto ah
	}
	cV = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	eU = *(*float64)(unsafe.Add(a, uint32(V)))
	W = aK + base.I32_trunc_sat_f64_u(eU)
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if cW == cV {
		goto ai
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cX != 0 {
		goto aj
	}
ai:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bD
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bD
d:
	bF = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(g))) = bG
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bF
	Fn1170(m, t, g)
	a = m.M
t:
	m.G0 = g + 48
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(bH+-1) {
		goto ak
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto u
	}
v:
	Fn2564(m, 42, 68208)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if bv == 0 {
		goto q
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d9
	cH = Fn2550(m, b+384)
	a = m.M
	if cH == 0 {
		goto q
	}
	goto p
Z:
	cM = Fn2566(m, aC, 7)
	a = m.M
	A = cM
	goto aa
ab:
	aF = aD
	goto ac
g:
	ak = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
ad:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto g
	}
al:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aI = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
am:
	ak = base.I64_extend_i32_u(aI) | -2212217395085312
	goto s
ae:
	by = 9221120237041090560
	goto af
w:
	cR = 0
	aG = Fn2544(m, cR, 4)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aG + cS
	bz = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(c, float64(0))
	if uint64(bz) < 4294967296 {
		goto an
	}
	aH = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aH
	aI = aG
	goto am
an:
	aH = 1
	goto ao
ag:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	eV = *(*float64)(unsafe.Add(a, uint32(V)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(eV))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[26]))))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(int32(uint32(c1)>>4) & 1)
	goto t
ah:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto t
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aK+cY)))
	if p == 0 {
		bE = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = bE
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bE
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2545(m, g+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
u:
	aL = b + 768
	c3 = 2
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[12]))))
	X = aM * 12
	C = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	if uint32(c4) <= uint32(C) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13]))) = C + aN
	c5 = *(*int32)(unsafe.Add(a, _consts[15]))
	c6 = 7
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(C)>>4)))) = uint8(c6)
	D = C
aq:
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_convert_i32_u(D)
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	E = c9 + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(c3)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(c8)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	aO = D + 16
	aP = 2147483647
	if uint32(aO) < uint32(aP) {
		goto ar
	}
	aQ = aP
as:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aQ
	em = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = en
	Fn2675(m, b+752, b+240, 328, 1234520)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = er
	Fn1276(m, b+672, b+224, b+208)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = -536561674255576
	bI = j + -1
	if 3 < uint64(bI) {
		goto h
	}
	switch base.I32_wrap_i64(bI) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto at
	}
	bJ = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(bJ) {
		goto au
	}
	bK = bJ
av:
	al = bK
x:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	bM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	es = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	Fn1765(m, b+672, b+192, b+176, b+160, 2, b+592)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	eW = *(*float64)(unsafe.Add(a, uint32(b)+672))
	eX = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = eX
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	ev = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	u = b + 576
	Z = b + 144
	df = m.G0
	h = df - 48
	m.G0 = h
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aU == 6 {
		goto aw
	}
	if aU != 33 {
		goto ax
	}
	dg = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	eY = *(*float64)(unsafe.Add(a, uint32(Z)))
	aa = aV + base.I32_trunc_sat_f64_u(eY)
	dh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dh == dg {
		goto ay
	}
	di = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if di != 0 {
		goto az
	}
ay:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bP
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bP
e:
	bR = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bS
	*(*int64)(unsafe.Add(a, uint32(h))) = bS
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bR
	Fn1170(m, u, h)
	a = m.M
y:
	m.G0 = h + 48
	bT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(bT+-1) {
		goto aA
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto z
	}
A:
	Fn2564(m, 42, 68208)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if bH == 0 {
		goto v
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = el
	c2 = Fn2550(m, b+256)
	a = m.M
	if c2 == 0 {
		goto v
	}
	goto u
ap:
	c7 = Fn2566(m, aN, 7)
	a = m.M
	D = c7
	goto aq
ar:
	aQ = aO
	goto as
h:
	al = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto x
at:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto h
	}
aB:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	aT = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
aC:
	al = base.I64_extend_i32_u(aT) | -2212217395085312
	goto x
au:
	bK = 9221120237041090560
	goto av
B:
	dc = 0
	aR = Fn2544(m, dc, 4)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = aR + dd
	bL = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(c, float64(0))
	if uint64(bL) < 4294967296 {
		goto aD
	}
	aS = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aS
	aT = aR
	goto aC
aD:
	aS = 1
	goto aE
aw:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	eZ = *(*float64)(unsafe.Add(a, uint32(Z)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+base.I32_trunc_sat_f64_u(eZ))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[26]))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(int32(uint32(dm)>>4) & 1)
	goto y
ax:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto y
az:
	dj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aV+dj)))
	if q == 0 {
		bQ = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = bQ
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = bQ
		goto e
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = q
		goto e
	}
	if q&4398046511104 != 0 {
		Fn2545(m, h+32, q)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
z:
	aW = b + 720
	do = 2
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[12]))))
	ab = aX * 12
	F = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13])))
	dp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	if uint32(dp) <= uint32(F) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13]))) = F + aY
	dq = *(*int32)(unsafe.Add(a, _consts[15]))
	dr = 7
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(F)>>4)))) = uint8(dr)
	G = F
aG:
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_convert_i32_u(G)
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	H = du + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(do)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(dt)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	aZ = G + 16
	a0 = 2147483647
	if uint32(aZ) < uint32(a0) {
		goto aH
	}
	a1 = a0
aI:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a1
	ey = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ez
	Fn2675(m, b+704, b+112, 328, 1234592)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eD
	Fn1276(m, b+672, b+96, b+80)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = -536561674255568
	bU = j + -1
	if 3 < uint64(bU) {
		goto i
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aJ
	}
	bV = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(bV) {
		goto aK
	}
	bW = bV
aL:
	am = bW
C:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	bY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	eE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	Fn1765(m, b+672, b+64, b+48, b+32, 2, b+560)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	dA = 5
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[12]))))
	ad = a5 * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13])))
	dB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	if uint32(dB) <= uint32(I) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13]))) = I + a6
	dC = *(*int32)(unsafe.Add(a, _consts[15]))
	dD = 7
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(I)>>4)))) = uint8(dD)
	J = I
aN:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	K = dG + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(dA)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(dF)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	a7 = J + 16
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto aO
	}
	a9 = a8
aP:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a9
	e1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = L + base.I32_trunc_sat_f64_u(e1)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(eu)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(d6)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ei)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(eG)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = eO
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = eS
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = eW
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = e0
	dH = 5
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dH)
	ba = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	if ba != 0 {
		goto aQ
	}
	dI = 0
	dJ = m.G0
	l = dJ - 32
	m.G0 = l
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[30])))
	ae = Fn2635(m, v, v)
	a = m.M
	bb = v << 3
	if bb == dI {
		goto aR
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	dL = *(*int32)(unsafe.Add(a, uint32(af+ae)+4))
	base.MemoryCopy(m, af+dL, af+99160, bb)
aR:
	if v < 1 {
		goto aS
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = 99160
	ah = dM
	ai = dN
aT:
	b0 = *(*int64)(unsafe.Add(a, uint32(ai+ag)))
	if b0&-8796093022208 != -1618481116086272 {
		bc = ai
		goto aU
	}
	dO = Fn2644(m, base.I32_wrap_i64(b0))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(dO)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = b1
	eH = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = eH
	Fn2641(m, ae, ah, l)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = dP
aU:
	bd = ah + 1
	if v != bd {
		ag = ag + 8
		ah = bd
		ai = bc
		goto aT
	}
aS:
	m.G0 = l + 32
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ae)
	eI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	Fn1501(m, b+672, b+16, 1063304, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
aV:
	m.G0 = b + 2944
	return
aA:
	if bT == 0 {
		goto A
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	dn = Fn2550(m, b+128)
	a = m.M
	if dn == 0 {
		goto A
	}
	goto z
aF:
	ds = Fn2566(m, aY, 7)
	a = m.M
	G = ds
	goto aG
aH:
	a1 = aZ
	goto aI
i:
	am = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto C
aJ:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aW:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	a4 = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
aX:
	am = base.I64_extend_i32_u(a4) | -2212217395085312
	goto C
aK:
	bW = 9221120237041090560
	goto aL
D:
	dx = 0
	a2 = Fn2544(m, dx, 4)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = a2 + dy
	bX = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(c, float64(0))
	if uint64(bX) < 4294967296 {
		goto aY
	}
	a3 = 2
aZ:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a3
	a4 = a2
	goto aX
aY:
	a3 = 1
	goto aZ
aM:
	dE = Fn2566(m, a6, 7)
	a = m.M
	J = dE
	goto aN
aO:
	a9 = a7
	goto aP
aQ:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ba)
	goto aV
}
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn947(m, b+992)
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
	Fn2675(m, b+976, b+560, 101536, 1307096)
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
	Fn2675(m, b+944, b+416, 69952, 1307168)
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
	I = *(*int32)(unsafe.Add(a, _consts[1]))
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
	a9 = Fn2656(m, b+384, 7648, 8)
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
	Fn1532(m, b+944, b+368)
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
	Fn1051(m, l4, b+352, b+336)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	K = 72
	L = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[12]))))
	y = L * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	if uint32(bd) <= uint32(q) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13]))) = q + N
	be = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn841(m, b+944, b+288, b+272, b+256, b+240)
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
	Fn1109(m, b+672, b+224, b+208, b+192, b+176)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b2
	Fn2562(m, b+160)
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
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = 72
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[12]))))
	E = aa * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if uint32(bA) <= uint32(s) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = s + ab
	bB = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn841(m, b+960, b+128, b+112, b+96, b+80)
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
	Fn1109(m, b+832, b+64, b+48, b+32, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	Fn2562(m, b)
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
	Fn786(m, l4, l1, b+544)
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
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = Fn2544(m, bs, 6)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = bu + bv
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt + 132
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
	Fn842(m, b+608, b+528, l1, b+512, b+496, b+480)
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
		Fn2545(m, c+32, l)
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
	Fn1237(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	cv = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cv))
	goto h
X:
	aV = float64(1)
	goto Y
x:
	bf = Fn2566(m, N, K)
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
	P = Fn2544(m, bg, 4)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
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
	U = Fn2544(m, bk, 4)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2675(m, b+608, b+464, 87736, 1308752)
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
	bC = Fn2566(m, ab, Z)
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
	ad = Fn2544(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bf, b, bg, bh, ab, q, bi, bj, c, ac, S, bk, bl, bm, ad, bn int32
	var bo, bp, ae, T, bq, af, br, ag, bs, bt, bu, ah, bv, bw, bx, by int32
	var ai, bz, aj, ak, al, am, U, E, bA, bB, bC, x, F, an, bD, ao int32
	var bE, V, ap, aq, bF, bG, ar, bH, bI, bJ, as, W, at, bK, y, r int32
	var bL, f, au, av, bM, G, bN, bO, bP, aw, z, s, bQ, g, ax, ay int32
	var bR, H, bS, bT, az, A, t, bU, h, aA, aB, bV, I, bW, B, u int32
	var bX, i, aC, aD, bY, J, bZ, b0, aE, b1, C, v, b2, j, aF, aG int32
	var b3, K, b4, D, w, b5, k, aH, aI, b6, L, b7, b8, b9, aJ, X int32
	var ca, cb, aK, cc, aL, cd, ce, aM int32
	var N, o, aN, cf, cg, aO, p, aP, aQ, ch, ci, cj, ck, d, cl, cm int64
	var cn, co, cp, aR, cq, cr, cs, ct, cu, cv, aS, aT, aU, aV, aW, O int64
	var aX, l, aY, cw, cx, cy, P, cz, cA, aZ, cB, cC, cD, cE, cF, cG int64
	var cH, a0, a1, a2, cI, cJ, a3, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var a4, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, Y, Q, c3, a5, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, R, dd, de, a6, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, a7, dq, dr, ds, dt, du, dv, dw, a8 int64
	var dx, dy, dz, dA, dB, a9 int64
	var dC, dD, dE, n, dF, dG, dH, dI, dJ, ba, bb, Z, dK, e, dL, dM float64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aa, d1 float64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, bc, bd, be, ee float64
	bf = m.G0
	b = bf - 4800
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bg-(b+704)) < 131073 {
		goto m
	}
	Fn947(m, b+704)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
m:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	o = 195
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ab = base.I32_wrap_i64(aN)
	switch ab {
	case 0:
		goto B
	case 1:
		n = float64(2784)
		d = o
		goto b
	case 2:
		goto C
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 33:
		goto G
	case 67:
		goto n
	default:
	}
	if ab == 195 {
		goto n
	}
D:
	n = float64(7664)
	d = o
b:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	cl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	bn = Fn2656(m, b+496, 240, 6)
	a = m.M
	if bn == 0 {
		goto H
	}
	dF = *(*float64)(unsafe.Add(a, uint32(l1)))
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+2752) {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bo-(b+2752)) < 131073 {
		goto o
	}
	Fn947(m, b+2752)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
o:
	ae = 4
	T = base.I32_trunc_sat_f64_u(dF) << (uint(ae) % 32)
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	af = bq + base.I32_trunc_sat_f64_u(dG)
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31]))) = br
	if aN&4294967295 == 195 {
		goto I
	}
	ag = 5
J:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32]))) = ag
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[33]))) = base.F64_convert_i32_u(af + 4)
c:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	m.G0 = b + 4800
	return
a:
	return
n:
	n = float64(240)
	d = o
	goto b
G:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cg
	q = b + 2752
	bi = 0
	bj = m.G0
	c = bj - 48
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = *(*float64)(unsafe.Add(a, uint32(b+512)))
	S = ac + base.I32_trunc_sat_f64_u(dC)
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if bk == bi {
		goto K
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bl != 0 {
		goto L
	}
K:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aO
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	ch = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ch
	ad = base.I32_wrap_i64(aQ)
	if ad == 33 {
		goto M
	}
	if ad != 6 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
p:
	m.G0 = c + 48
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	n = dE
	d = ck
	goto b
E:
	n = float64(64376)
	d = o
	goto b
F:
	n = float64(64360)
	d = o
	goto b
B:
	n = float64(2584)
	d = o
	goto b
C:
	n = float64(64344)
	d = o
	goto b
L:
	bm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	p = *(*int64)(unsafe.Add(a, uint32(ac+bm)))
	if p == 0 {
		aP = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aP
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aP
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2545(m, c+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
N:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto p
M:
	ci = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cj
	Fn1237(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	dD = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dD))
	goto p
H:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cn
	bs = Fn2656(m, b+480, 2784, 6)
	a = m.M
	if bs == 0 {
		goto O
	}
	dH = *(*float64)(unsafe.Add(a, uint32(l1)))
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+2752) {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bt-(b+2752)) < 131073 {
		goto q
	}
	Fn947(m, b+2752)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
q:
	ah = base.I32_trunc_sat_f64_u(dH) << 4
	*(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[32]))) = 3
	*(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[33]))) = dI
	goto c
I:
	ag = ae
	goto J
O:
	co = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	bv = Fn2656(m, b+464, 64344, 7)
	a = m.M
	if bv == 0 {
		goto P
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aR+-1) {
		goto Q
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		goto e
	}
	Z = float64(1)
r:
	if 33030144 <= uint32(b+2752) {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bx-(b+2752)) < 131073 {
		goto s
	}
	Fn947(m, b+2752)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
s:
	ai = base.I32_trunc_sat_f64_u(dJ) << 4
	*(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[32]))) = 2
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[33]))) = Z
	goto c
P:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ct
	bz = Fn2656(m, b+432, 64392, 6)
	a = m.M
	if bz == 0 {
		goto R
	}
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	al = 72
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[12]))))
	U = ak * 12
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	bA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	if uint32(bA) <= uint32(E) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13]))) = E + am
	bB = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(E)>>4)))) = uint8(al)
	x = E
T:
	F = aj + x
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	an = b + 416
	e = *(*float64)(unsafe.Add(a, uint32(an)))
	aS = *(*int64)(unsafe.Add(a, uint32(an)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto f
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto U
	}
	aU = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aU) {
		goto V
	}
	aV = aU
W:
	O = aV
t:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = bG + x
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	if O == 0 {
		goto X
	}
	aX = O
Y:
	*(*int64)(unsafe.Add(a, uint32(ar+bF)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(x)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	cy = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	Fn1048(m, b+2752, b+400, b+384, b+368, b+352)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if 33030144 <= uint32(b+2752) {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bI-(b+2752)) < 131073 {
		goto u
	}
	Fn947(m, b+2752)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
u:
	as = 4
	W = base.I32_trunc_sat_f64_u(dK) << (uint(as) % 32)
	at = aj + base.I32_trunc_sat_f64_u(dL)
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[31]))) = bK
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[33]))) = base.F64_convert_i32_u(at + as)
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32]))) = 11
	goto c
e:
	Z = float64(0)
	goto r
Q:
	if aR == 0 {
		goto e
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	bw = Fn2550(m, b+448)
	a = m.M
	if bw == 0 {
		goto e
	}
	Z = float64(1)
	goto r
R:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = P
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	y = b + 336
	r = b + 320
	bL = m.G0
	f = bL - 32
	m.G0 = f
	aZ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aZ != 1 {
		goto Z
	}
	cB = *(*int64)(unsafe.Add(a, uint32(r)+8))
	dM = *(*float64)(unsafe.Add(a, uint32(y)))
	dN = *(*float64)(unsafe.Add(a, uint32(r)))
	G = base.B2i32(cB == 1) & base.F64_eq(dM, dN)
g:
	m.G0 = f + 32
	if G != 0 {
		goto aa
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cH
	bN = Fn2656(m, b+304, 64376, 6)
	a = m.M
	if bN == 0 {
		goto ab
	}
aa:
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bO-(b+2752)) < 131073 {
		goto v
	}
	Fn947(m, b+2752)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
v:
	aw = base.I32_trunc_sat_f64_u(dQ) << 4
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[32]))) = a0
	*(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[33]))) = a0
	goto c
S:
	bC = Fn2566(m, am, al)
	a = m.M
	x = bC
	goto T
f:
	O = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto t
U:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
ac:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ad:
	O = base.I64_extend_i32_u(aq) | -2212217395085312
	goto t
V:
	aV = 9221120237041090560
	goto W
w:
	bD = 0
	ao = Fn2544(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	V = ao + bE
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(e, float64(0))
	if uint64(aW) < 4294967296 {
		goto ae
	}
	ap = 2
af:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ap
	aq = ao
	goto ad
ae:
	ap = 1
	goto af
X:
	aX = -2243003720663040
	goto Y
ab:
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	z = b + 288
	s = b + 272
	bQ = m.G0
	g = bQ - 32
	m.G0 = g
	a3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if a3 != 1 {
		goto ag
	}
	cK = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dR = *(*float64)(unsafe.Add(a, uint32(z)))
	dS = *(*float64)(unsafe.Add(a, uint32(s)))
	H = base.B2i32(cK == 1) & base.F64_eq(dR, dS)
h:
	m.G0 = g + 32
	if H == 0 {
		goto ah
	}
	dV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bS-(b+2752)) < 131073 {
		goto x
	}
	Fn947(m, b+2752)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
x:
	az = base.I32_trunc_sat_f64_u(dV) << 4
	*(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[33]))) = 0
	goto c
Z:
	au = *(*int32)(unsafe.Add(a, uint32(r)+8))
	av = base.I32_wrap_i64(aZ)
	if av&-129 != 67 {
		goto ai
	}
	if au&-129 == 67 {
		cC = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = cC
		cD = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = cD
		cE = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f))) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cF
		bM = Fn2657(m, f+16, f)
		a = m.M
		G = bM
		goto g
	}
ai:
	if av != au {
		G = 0
		goto g
	}
	dO = *(*float64)(unsafe.Add(a, uint32(y)))
	dP = *(*float64)(unsafe.Add(a, uint32(r)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(dO) == base.I32_trunc_sat_f64_u(dP))
	goto g
ah:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cS
	A = b + 256
	t = b + 240
	bU = m.G0
	h = bU - 32
	m.G0 = h
	a4 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if a4 != 1 {
		goto aj
	}
	cT = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dW = *(*float64)(unsafe.Add(a, uint32(A)))
	dX = *(*float64)(unsafe.Add(a, uint32(t)))
	I = base.B2i32(cT == 1) & base.F64_eq(dW, dX)
i:
	m.G0 = h + 32
	if I == 0 {
		goto ak
	}
	aa = float64(0)
	Y = 1
al:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c3
	B = b + 192
	u = b + 176
	bX = m.G0
	i = bX - 32
	m.G0 = i
	a5 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if a5 != 1 {
		goto am
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	d1 = *(*float64)(unsafe.Add(a, uint32(B)))
	d2 = *(*float64)(unsafe.Add(a, uint32(u)))
	J = base.B2i32(c4 == 1) & base.F64_eq(d1, d2)
j:
	m.G0 = i + 32
	if J != 0 {
		goto an
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bZ-(b+2752)) < 131073 {
		goto y
	}
	Fn947(m, b+2752)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
y:
	aE = base.I32_trunc_sat_f64_u(d5) << 4
	*(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[32]))) = 6
	*(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[33]))) = aa
	goto c
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ay = base.I32_wrap_i64(a3)
	if ay&-129 != 67 {
		goto ao
	}
	if ax&-129 == 67 {
		cL = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = cL
		cM = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = cM
		cN = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g))) = cN
		cO = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = cO
		bR = Fn2657(m, g+16, g)
		a = m.M
		H = bR
		goto h
	}
ao:
	if ay != ax {
		H = 0
		goto h
	}
	dT = *(*float64)(unsafe.Add(a, uint32(z)))
	dU = *(*float64)(unsafe.Add(a, uint32(s)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(dT) == base.I32_trunc_sat_f64_u(dU))
	goto h
ak:
	cY = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	Fn1727(m, b+2752, b+224, b+208)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	aa = d0
	Y = c2
	goto al
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aB = base.I32_wrap_i64(a4)
	if aB&-129 != 67 {
		goto ap
	}
	if aA&-129 == 67 {
		cU = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = cV
		cW = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = cW
		cX = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = cX
		bV = Fn2657(m, h+16, h)
		a = m.M
		I = bV
		goto i
	}
ap:
	if aB != aA {
		I = 0
		goto i
	}
	dY = *(*float64)(unsafe.Add(a, uint32(A)))
	dZ = *(*float64)(unsafe.Add(a, uint32(t)))
	I = base.B2i32(base.I32_trunc_sat_f64_u(dY) == base.I32_trunc_sat_f64_u(dZ))
	goto i
an:
	c9 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dc
	Fn1727(m, b+656, b+160, b+144)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	dd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = de
	C = b + 128
	v = b + 112
	b2 = m.G0
	j = b2 - 32
	m.G0 = j
	a6 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if a6 != 1 {
		goto aq
	}
	df = *(*int64)(unsafe.Add(a, uint32(v)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(C)))
	d7 = *(*float64)(unsafe.Add(a, uint32(v)))
	K = base.B2i32(df == 1) & base.F64_eq(d6, d7)
k:
	m.G0 = j + 32
	if K != 0 {
		goto ar
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	Fn950(m, b+528, b+96)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dp
	D = b + 80
	w = b + 64
	b5 = m.G0
	k = b5 - 32
	m.G0 = k
	a7 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if a7 != 1 {
		goto as
	}
	dq = *(*int64)(unsafe.Add(a, uint32(w)+8))
	ea = *(*float64)(unsafe.Add(a, uint32(D)))
	eb = *(*float64)(unsafe.Add(a, uint32(w)))
	L = base.B2i32(dq == 1) & base.F64_eq(ea, eb)
l:
	m.G0 = k + 32
	if L != 0 {
		goto at
	}
ar:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw
	b7 = Fn2694(m, b+48)
	a = m.M
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a8
	bc = base.F64_convert_i32_u(b7)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bc
	dx = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	Fn1734(m, b+2752, b+32, b+16, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	be = bc
au:
	ee = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cd-(b+2752)) < 131073 {
		goto z
	}
	Fn947(m, b+2752)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
z:
	aM = base.I32_trunc_sat_f64_u(ee) << 4
	*(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[32]))) = 8
	*(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[33]))) = be
	goto c
am:
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = base.I32_wrap_i64(a5)
	if aD&-129 != 67 {
		goto av
	}
	if aC&-129 == 67 {
		c5 = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = c5
		c6 = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i))) = c7
		c8 = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = c8
		bY = Fn2657(m, i+16, i)
		a = m.M
		J = bY
		goto j
	}
av:
	if aD != aC {
		J = 0
		goto j
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(B)))
	d4 = *(*float64)(unsafe.Add(a, uint32(u)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(d3) == base.I32_trunc_sat_f64_u(d4))
	goto j
at:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+656))
	b9 = *(*int32)(unsafe.Add(a, _consts[40]))
	aJ = b9 + base.I32_trunc_sat_f64_u(bd)<<2
	X = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if X < 1 {
		goto A
	}
	ca = *(*int32)(unsafe.Add(a, _consts[41]))
	if X == ca {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, _consts[42]))
	aK = cb + X<<2
	cc = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cc + aL
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
A:
	be = bd
	goto au
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aG = base.I32_wrap_i64(a6)
	if aG&-129 != 67 {
		goto aw
	}
	if aF&-129 == 67 {
		dg = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = dh
		di = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j))) = di
		dj = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = dj
		b3 = Fn2657(m, j+16, j)
		a = m.M
		K = b3
		goto k
	}
aw:
	if aG != aF {
		K = 0
		goto k
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(C)))
	d9 = *(*float64)(unsafe.Add(a, uint32(v)))
	K = base.B2i32(base.I32_trunc_sat_f64_u(d8) == base.I32_trunc_sat_f64_u(d9))
	goto k
as:
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aI = base.I32_wrap_i64(a7)
	if aI&-129 != 67 {
		goto ax
	}
	if aH&-129 == 67 {
		dr = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(k))) = dt
		du = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = du
		b6 = Fn2657(m, k+16, k)
		a = m.M
		L = b6
		goto l
	}
ax:
	if aI != aH {
		L = 0
		goto l
	}
	ec = *(*float64)(unsafe.Add(a, uint32(D)))
	ed = *(*float64)(unsafe.Add(a, uint32(w)))
	L = base.B2i32(base.I32_trunc_sat_f64_u(ec) == base.I32_trunc_sat_f64_u(ed))
	goto l
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, b, az, aA, J, aB, aC, aD, aE, aF, aG, aH, aI, K, aJ, aK int32
	var L, aL, N, O, x, p, aM, aN, aO, aP, q, aQ, aR, r, P, Q int32
	var R, aS, aT, e, aU, n, s, S, y, aV, aW, aX, z, A, B, aY int32
	var aZ, T, U, t, u, V, W, C, X, o, Y, D, a0, a1, Z, a2 int32
	var a3, aa, g, a4, a5, a6, ab, a7, a8, a9, ba, bb, bc, bd, ac, ad int32
	var be, bf, bg, ae, l, bh, bi, c, af, E, bj, bk, bl, ag, bm, bn int32
	var bo int32
	var d, bp, bq, br, bs, bt, bu, bv, bw, bx, by, ah, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ai, aj, bN, h, bO, F int64
	var ak, bP, bQ, i, al, bR, bS, bT, bU, bV, bW, j, bX, G, am, bY int64
	var bZ, H, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, an, k, ao, ap, cD, cE, cF int64
	var cG, cH, aq, v, cI, cJ, cK, cL, cM, w, cN, cO, cP, cQ, cR, cS int64
	var cT, cU int64
	var ar, as, cV, at, cW, cX, au, cY, f, cZ, c0, av, c1, I, c2, c3 float64
	var c4, aw, ax float64
	_, _ = be, bf
	ay = m.G0
	b = ay - 4944
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+832)) < 131073 {
		goto h
	}
	Fn947(m, b+832)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J != 5 {
		goto r
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn1268(m, b+2896, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4944
	return
a:
	return
r:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	Fn961(m, b+2896, b+624, b+608)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(ah+-1) {
		goto s
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto i
	}
j:
	L = b + 800
	aL = 2
	N = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[12]))))
	x = N * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	if uint32(aM) <= uint32(p) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))) = p + O
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(p)>>4)))) = uint8(aO)
	q = p
u:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_convert_i32_u(q)
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aR + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	P = q + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto v
	}
	R = Q
w:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = R
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bM
	aS = 0
	aT = m.G0
	e = aT - 32
	m.G0 = e
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[43])))
	s = Fn2635(m, n, n)
	a = m.M
	S = n << 3
	if S == aS {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, uint32(y+s)+4))
	base.MemoryCopy(m, y+aV, y+64496, S)
x:
	if n < 1 {
		goto y
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 64496
	A = aW
	B = aX
z:
	ai = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ai&-8796093022208 != -1618481116086272 {
		T = B
		goto A
	}
	aY = Fn2644(m, base.I32_wrap_i64(ai))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aY)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	bN = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bN
	Fn2641(m, s, A, e)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aZ
A:
	U = A + 1
	if n != U {
		z = z + 8
		A = U
		B = T
		goto z
	}
y:
	m.G0 = e + 32
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	at = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = at
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = s + t
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if V < 1 {
		goto B
	}
	cW = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = base.I32_trunc_sat_f64_u(cW)
	C = t + W
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	o = 0
	Y = V
	D = t
C:
	if uint32(Y) <= uint32(o) {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a0) <= uint32(o) {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(D+a1)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto D
	}
	i = 1
	f = base.F64_reinterpret_i64(h)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	al = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = al
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	Fn1216(m, b+2896, b+480, b+464)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_eq(cZ, float64(0)) != 0 {
		goto l
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bW
	if X != 72 {
		goto E
	}
	if i != 1 {
		goto f
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(f)
F:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(a4) <= uint32(g) {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(a5) <= uint32(g) {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = *(*int64)(unsafe.Add(a, uint32(t+a6+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto G
	}
	H = 1
	I = base.F64_reinterpret_i64(j)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = I
g:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if bb != 1 {
		goto H
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn1254(m, b+2896, b+288, b+272, b+256)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
l:
	ac = o + 1
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac < ad {
		o = ac
		Y = ad
		D = D + 8
		goto C
	}
B:
	be = 8
	cs = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cs
	bf = 0
	ct = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
	cu = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cu
	cv = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cx
	cy = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	Fn1249(m, b+2896, b+240, b+224)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cA
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = c2
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae != 33 {
		goto I
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cC
	l = b + 672
	bh = 0
	bi = m.G0
	c = bi - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = *(*float64)(unsafe.Add(a, uint32(b+208)))
	E = af + base.I32_trunc_sat_f64_u(c3)
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if bj == bh {
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bk != 0 {
		goto K
	}
J:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
d:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	cD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cD
	ag = base.I32_wrap_i64(ap)
	if ag == 33 {
		goto L
	}
	if ag != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
p:
	m.G0 = c + 48
	cG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cH
	bm = Fn2656(m, b+192, 64360, 8)
	a = m.M
	ax = base.F64_convert_i32_s(bm)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ax
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aq
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	cI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	cK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	cM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	Fn1736(m, b+736, b+176, b+160, b+144, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	cN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	Fn2502(m, b+2896, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto e
i:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	Fn1268(m, b+2896, b+576, b+560, b+544)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if J&-129 != 67 {
		goto e
	}
	if 33030144 <= uint32(b+2896) {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+2896)) < 131073 {
		goto q
	}
	Fn947(m, b+2896)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
q:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	Fn1249(m, b+2880, b+528, b+512)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[50]))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	K = aI + base.I32_trunc_sat_f64_u(cV)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aK = aJ | 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aK)
	goto e
s:
	if ah == 0 {
		goto j
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	aD = Fn2550(m, b+592)
	a = m.M
	if aD == 0 {
		goto j
	}
	goto i
t:
	aP = Fn2566(m, O, 7)
	a = m.M
	q = aP
	goto u
v:
	R = P
	goto w
b:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = at
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	Fn1555(m, b+2896, b+496, o)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	i = bQ
	f = cY
	goto k
D:
	if h&4398046511104 == 0 {
		goto O
	}
	Z = b + 2896
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	F = bO
	au = cX
P:
	if base.I32_wrap_i64(F) != 0 {
		i = F
		f = au
		goto k
	}
	goto b
O:
	F = int64(uint64(h)>>43) & 255
	au = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto P
f:
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	Fn1730(m, b+2896, b+416, b+400)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cf
	goto g
E:
	if X&-129 != 67 {
		goto f
	}
	if i != 1 {
		goto f
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	Fn1071(m, b+2896, b+448, b+432)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b9
	goto g
m:
	if base.F64_gt(f, float64(0)) != 0 {
		goto Q
	}
	aa = 0
R:
	g = aa
	goto F
Q:
	aa = -1
	goto R
n:
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b3
	Fn1730(m, b+720, b+384, b+368)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(W)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	bY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bY
	Fn1555(m, b+2896, b+352, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	H = bZ
	I = c1
	goto o
G:
	if j&4398046511104 == 0 {
		goto S
	}
	ab = b + 2896
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	G = bX
	av = c0
T:
	if base.I32_wrap_i64(G) != 0 {
		H = G
		I = av
		goto o
	}
	goto c
S:
	G = int64(uint64(j)>>43) & 255
	av = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto T
H:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	Fn1254(m, b+2896, b+336, b+320, b+304)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto l
I:
	if ae == 6 {
		goto U
	}
	aw = float64(0)
V:
	ax = aw
	goto N
K:
	bl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(af+bl)))
	if k == 0 {
		ao = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn2545(m, c+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
M:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto p
L:
	cE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cF
	Fn1237(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	c4 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c4))
	goto p
U:
	aw = float64(1)
	goto V
}
func Fn1082(m *base.Module, l0 int32, l1 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1045(m, c+160, c+80, c+64)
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
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	if cy != 0 {
		goto V
	}
	Fn2568(m)
	a = m.M
	goto v
I:
	Fn2564(m, 42, 45232)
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
	cu = Fn2553(m, ae)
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
	cv = Fn2553(m, q)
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
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[51]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[12]))))
	an = bp * 12
	C = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[13])))
	cL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[14])))
	if uint32(cL) <= uint32(C) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[13]))) = C + W
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[15]))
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
	cI = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = cI
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	dI = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = int64(uint64(dI) >> 20)
	cJ = *(*int32)(unsafe.Add(a, _consts[54]))
	cK = Fn2538(m, cJ, 33561962, A)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = A + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[13]))) = B + V
	cD = *(*int32)(unsafe.Add(a, _consts[15]))
	cE = -2
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(B)>>4)))) = uint8(cE)
	if V == 0 {
		am = B
		goto n
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cG+B, cF, V)
	am = B
	goto n
V:
	cz = 0
	dE = *(*int64)(unsafe.Add(a, _consts[55]))
	dF = *(*int64)(unsafe.Add(a, _consts[56]))
	bV = dE + dF
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	dG = *(*int64)(unsafe.Add(a, _consts[58]))
	if dG < 51 {
		aX = aV
		goto ay
	}
	dH = *(*int64)(unsafe.Add(a, _consts[59]))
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
	b0 = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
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
	*(*int64)(unsafe.Add(a, _consts[55])) = 0
	Fn2587(m, bV)
	a = m.M
aJ:
	if uint32(L) < 8193 {
		goto aK
	}
	cA = Fn2588(m, L, 0)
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[51]))))
	cB = Fn2586(m, ak)
	a = m.M
	if cB == 0 {
		goto aw
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[12]))))
	al = ak * 12
	B = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[13])))
	cC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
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
	cQ = *(*int32)(unsafe.Add(a, _consts[3]))
	if cQ != 0 {
		goto aL
	}
	Fn2568(m)
	a = m.M
	goto w
aM:
	O = aq
	goto i
aN:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = c0
	*(*int32)(unsafe.Add(a, uint32(D))) = N
	dN = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(dN) >> 20)
	c1 = *(*int32)(unsafe.Add(a, _consts[54]))
	c2 = Fn2538(m, c1, 33561962, D)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = D + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13]))) = E + X
	cV = *(*int32)(unsafe.Add(a, _consts[15]))
	cW = -2
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(E)>>4)))) = uint8(cW)
	if X == 0 {
		aq = E
		goto o
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cY+E, cX, X)
	aq = E
	goto o
aL:
	cR = 0
	dJ = *(*int64)(unsafe.Add(a, _consts[55]))
	dK = *(*int64)(unsafe.Add(a, _consts[56]))
	b4 = dJ + dK
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	dL = *(*int64)(unsafe.Add(a, _consts[58]))
	if dL < 51 {
		a0 = aY
		goto aP
	}
	dM = *(*int64)(unsafe.Add(a, _consts[59]))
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
	b9 = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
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
	*(*int64)(unsafe.Add(a, _consts[55])) = 0
	Fn2587(m, b4)
	a = m.M
a0:
	if uint32(N) < 8193 {
		goto a1
	}
	cS = Fn2588(m, N, 0)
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
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[51]))))
	cT = Fn2586(m, ao)
	a = m.M
	if cT == 0 {
		goto aN
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[12]))))
	ap = ao * 12
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	cU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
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
	Fn1045(m, c+160, c+48, c+32)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	dW = *(*float64)(unsafe.Add(a, uint32(c)+160))
	w = dW
	goto z
bd:
	Fn2564(m, 42, 45272)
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
	Fn1045(m, c+160, c+16, c)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto d
	}
	dX = *(*float64)(unsafe.Add(a, uint32(c)+160))
	x = dX
	goto C
bC:
	Fn2564(m, 42, 45272)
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
	dr = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[60])))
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
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, w, e, ab, ac, ad, ae, A, B, o, C, af, ag, ah, p int64
	var D, ai, q, aj, ak, E, al, am, an, ao, F, ap, aq, ar, G, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, H, r, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, aV int64
	var aW, I, aX, aY, aZ, J, a0, a1, a2, a3, a4, K, s, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, L, bg, bh, N, t, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, b, bu, x, bv, bw, bx, u, O, by, bz, bA, bB, bC, y, bD int32
	var bE, P, bF, bG, bH, bI, bJ, bK, bL, bM, Q, g, R, S, v, bN int32
	var bO, bP, T, h, bQ, bR, bS, U, bT, bU, bV, bW, bX int32
	var bY, i, bZ, V, W, j, k, X, Y, l, n, b0, Z, b1, c, b2 float64
	var aa float64
	d = 0
	bt = m.G0
	b = bt - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu != 0 {
		goto o
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto f
	}
	if w != 7 {
		goto p
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto f
	}
p:
	x = base.I32_wrap_i64(w)
	if uint32(x+-1) < 2 {
		goto g
	}
	if x == 195 {
		goto g
	}
	if x != 67 {
		goto q
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	Fn1408(m, b+800, b+672, b+656, b+640)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	Fn1250(m, b+944, b+624)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx != 6 {
		goto s
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = u + base.I32_trunc_sat_f64_u(bZ)
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(by)
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	C = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	af = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = af
	V = float64(0)
	bz = Fn2668(m, b+608, b+592)
	a = m.M
	if base.F64_ne(i, V) != 0 {
		goto t
	}
	if bz == -1 {
		goto u
	}
t:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bA)
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	D = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	ai = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	bB = Fn2668(m, b+576, b+560)
	a = m.M
	if bB != -1 {
		l = V
		goto h
	}
	W = float64(0)
	q = 2
	j = W
	k = W
v:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	if 1 < uint64(q+-1) {
		goto w
	}
	X = float64(0)
	y = base.F64_gt(k, X) | base.F64_lt(k, X) ^ 1
i:
	if base.F64_lt(j, i) == 0 {
		goto j
	}
	if y == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	al = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn1251(m, b+944, b+48, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+952))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(Y, float64(0)) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn1252(m, l0, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
x:
	q = ao
	j = base.F64_add(j, float64(1))
	k = Y
	goto v
b:
	m.G0 = b + 960
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	Q = base.I32_trunc_sat_f64_u(b1)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(Q)
	if base.F64_lt(l, i) == 0 {
		goto b
	}
	g = u + Q
	c = l
z:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	v = base.I32_trunc_sat_f64_s(c)
A:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bN) <= uint32(v) {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bO) <= uint32(v) {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(u+bP+v<<3)))
	if aQ == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(h) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bQ) <= uint32(h) {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bR) <= uint32(h) {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(u+bS+h<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
e:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bh
D:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	Fn2503(m, b+944, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
n:
	aa = base.F64_add(c, float64(1))
	if base.F64_lt(aa, i) != 0 {
		c = aa
		goto z
	}
	goto b
E:
	Fn2564(m, 42, 39128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2564(m, 42, 39128)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2564(m, 42, 39096)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2564(m, 42, 5200)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	goto r
a:
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if P == 72 {
		goto y
	}
	if base.F64_lt(l, i) == 0 {
		goto b
	}
	n = l
F:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = n
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = au
	Fn1251(m, b+944, b+528, b+512)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(b0, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = n
	if base.B2i32(P|128 == 195) == 0 {
		goto H
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	Fn1071(m, b+832, b+496, b+480)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
I:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = n
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn2503(m, b+944, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
G:
	Z = base.F64_add(n, float64(1))
	if base.F64_lt(Z, i) != 0 {
		n = Z
		goto F
	}
	goto b
J:
	if base.F64_eq(k, float64(0)) != 0 {
		goto E
	}
	l = j
	goto h
w:
	if base.B2i32(q == 0) != 0 {
		y = 1
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	bC = Fn2550(m, b+544)
	a = m.M
	y = base.B2i32(bC == 0)
	goto i
j:
	goto J
H:
	az = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn1249(m, b+944, b+464, b+448)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aE
	goto I
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto K
	}
	R = 2147483647
L:
	if base.F64_ne(c, c) != 0 {
		goto M
	}
	S = R
N:
	v = S
	goto A
K:
	R = -2147483648
	goto L
M:
	S = 0
	goto N
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = L
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	aX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	Fn1251(m, b+944, b+208, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(b2, float64(0)) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn1249(m, b+832, b+176, b+160)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	bb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn2503(m, b+944, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto n
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	T = 0
P:
	h = T
	goto B
O:
	T = -1
	goto P
m:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn1249(m, b+848, b+336, b+320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto D
C:
	if f&4398046511104 != 0 {
		U = b + 944
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
}
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, U, V, n, W, bm, bn, bo, bp, bq, br, y, X, Y, bs, bt int64
	var Z, aa, bu, bv, bw, bx, ab, by, bz, ac, ad, o, bA, bB, bC, bD int64
	var ae, bE, bF, bG, bH, af, ag, ah, bI, bJ, bK, ai, aj, ak, al, bL int64
	var am, an, ao, bM, ap, aq, bN, bO, bP, bQ, bR, bS, ar, as, bT, bU int64
	var bV, bW, at int64
	var bX, b, z, au, c, bY, bZ, b0, b1, b2, A, b3, b4, av, aw, ax int32
	var B, p, b5, b6, b7, q, d, b8, b9, ay, az, aA, aB, ca, cb, cc int32
	var cd, ce, cf, cg, ch, C, aC, D, aD, aE, r, ci, aF, aG, E, F int32
	var cj, aH, G, aI, aJ, f, g, aK, s, aL, ck, aM, h, H, cl, aN int32
	var cm, aO, aP, cn, aQ, t, co, I, J, u, aR, aS, cp, v, K, w int32
	var cq, aT, i, aU, aV, cr, aW, aX, cs, aY, L, ct, cu, aZ, N, a0 int32
	var a1, j, a2, cv, cw, O, P, Q, cx, a3, cy, k, cz, a4, a5, a6 int32
	var a7, x, cA, R, S, cB, a8, a9, cC, ba, bb, cD, bc, bd, cE, be int32
	var bf, bg, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, bh, bi, bj, bk, cR, bl, cS, l, e, cT float64
	T = 0
	bX = m.G0
	b = bX - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = base.I32_wrap_i64(U)
	if z&-129 == 67 {
		goto e
	}
	if z < 6 {
		goto e
	}
	V = U & 4294967295
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = base.I32_trunc_sat_f64_u(cM)
	if base.B2i32(V == 7)&base.B2i32(au == 0) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = *(*float64)(unsafe.Add(a, uint32(l3)))
	bY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cN))))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(bY)
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bZ = Fn2670(m, b+464, b+448)
	a = m.M
	switch bZ {
	case 0, 2:
		goto q
	default:
	}
	Fn2564(m, 42, 43528)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2564(m, 42, 43624)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	m.G0 = b + 688
	return
b:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	Fn1189(m, b+672, b+256)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(cT, float64(0)) != 0 {
		goto r
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	as = 4676205360745283584
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	bT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	Fn1564(m, b+672, b+240, b+224, b+208, 14)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto c
f:
	Fn2564(m, 42, 37600)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2564(m, 42, 43584)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2564(m, 42, 43472)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b1 = Fn1355(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if V != 7 {
		goto t
	}
	if b1 == au {
		goto s
	}
t:
	if z != 33 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4676205360745283584
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A&-129 == 67 {
		goto f
	}
	if A < 6 {
		goto f
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cO) == 0) != 0 {
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	Fn1269(m, b+592, b+192, b+176)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if b4 != 0 {
		goto j
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(cP) != 0 {
		goto j
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = 7
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[12]))))
	B = aw * 12
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	if uint32(b5) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13]))) = p + ax
	b6 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(p)>>4)))) = uint8(av)
	q = p
w:
	d = c + q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976972804
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(br)
	b8 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(b8)
	b9 = 514
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(b9)
	ay = q + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto x
	}
	aA = az
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cQ
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(q)
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if aB != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = 4508513069957124
	X = 4697259256070537216
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = X
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	Fn1501(m, b+672, b+80, 1049632, b+64)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
A:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	aa = 4676205360745283584
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aa
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	Fn1188(m, b+672, b+48, b+32, b+16)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ab+-1) {
		goto B
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto g
	}
	goto c
a:
	return
u:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bH
	Fn1257(m, b+672, b+432)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 7
	cR = *(*float64)(unsafe.Add(a, uint32(b)+672))
	C = base.I32_trunc_sat_f64_u(cR)
	bl = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bl
	aC = 43456
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	aD = D + aC
	if D < 4 {
		E = 374761393
		F = aC
		goto C
	}
	aE = 374761393
	r = 43460
D:
	ci = *(*int32)(unsafe.Add(a, uint32(c+r)))
	aF = base.I32_rotl(ci*-1028477379+aE, int32(17)) * 668265263
	aG = r + 4
	if aG <= aD {
		aE = aF
		r = aG
		goto D
	}
	E = aF
	F = r + 0
C:
	if F == aD {
		G = E
		goto E
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+F)+4))
	aH = -1
	G = base.I32_rotl(cj&int32(int64(aH<<(uint(D<<3)%32))^int64(aH))*-1028477379+E, int32(17)) * 668265263
E:
	if C == 0 {
		goto b
	}
	aI = (int32(uint32(G)>>15) ^ G) * -2048144777
	aJ = (int32(uint32(aI)>>13) ^ aI) * -1028477379
	f = int32(uint32(aJ)>>16) ^ aJ
	g = c + C
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	switch aK {
	case 0:
		goto F
	case 1:
		goto b
	default:
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[69]))
	a5 = aK * 24
	a6 = a4 + a5
	a7 = c + a6
	x = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+6)))
	if 11 < uint32(x) {
		goto G
	}
	if x == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	R = 0
	S = c + cA + 8
H:
	cB = *(*int32)(unsafe.Add(a, uint32(S)))
	if cB == f {
		goto I
	}
	a8 = R + 1
	if x != a8 {
		R = a8
		S = S + 12
		goto H
	}
	goto b
j:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	ad = 4676205360745283584
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Fn1651(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(ae+-1) {
		goto J
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto h
	}
	goto c
v:
	b7 = Fn2566(m, ax, av)
	a = m.M
	q = b7
	goto w
x:
	aA = ay
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aB)
	goto A
g:
	Fn2564(m, 42, 43624)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if ab == 0 {
		goto g
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	cc = Fn2550(m, b)
	a = m.M
	if cc != 0 {
		goto c
	}
	goto g
h:
	Fn2564(m, 42, 57040)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if ae == 0 {
		goto h
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	cf = Fn2550(m, b+96)
	a = m.M
	if cf != 0 {
		goto c
	}
	goto h
i:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	aq = 4676205360745283584
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	Fn1254(m, b+672, b+304, b+288, b+272)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
k:
	if bg == 0 {
		goto b
	}
	goto i
l:
	if base.F64_lt(e, float64(0)) != 0 {
		goto K
	}
	be = 2147483647
L:
	if base.F64_ne(e, e) != 0 {
		goto M
	}
	bf = be
N:
	bg = bf
	goto k
F:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bl
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aL&8 != 0 {
		goto O
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = ck * 20
	if aM < 1 {
		goto b
	}
	h = s
P:
	H = c + h
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if cl != f {
		goto Q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if aN == 43456 {
		k = h
		goto d
	}
	af = int64(*(*uint8)(unsafe.Add(a, uint32(H+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aN)
	ag = 4676205360745283584
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	cm = Fn2657(m, b+368, b+352)
	a = m.M
	if cm != 0 {
		k = h
		goto d
	}
Q:
	aO = h + 20
	if aO < aM+s {
		h = aO
		goto P
	}
	goto b
d:
	if k == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-cz), float64(20)), float64(1))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto l
	}
	bg = base.I32_trunc_sat_f64_s(e)
	goto k
O:
	if aL&32 == 0 {
		goto R
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	aP = b + 672
	cn = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	cS = *(*float64)(unsafe.Add(a, uint32(b+416)))
	t = aQ + base.I32_trunc_sat_f64_u(cS)
	co = *(*int32)(unsafe.Add(a, uint32(t)+12))
	I = aQ + co
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+19)))
	u = J & 31
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = int32(1) << (uint(J) % 32)
	if aS < 16 {
		v = cn
		goto m
	}
	if 15 < uint32(u) {
		goto S
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(u) % 32))
T:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_s(l)
m:
	K = int32(int64(I) + int64(int32(20)<<(uint(J)%32)))
	if v == 0 {
		goto U
	}
	base.MemoryFill(m, K, int32(0), v)
U:
	if aR < 1 {
		goto V
	}
	w = 0
W:
	cq = *(*int32)(unsafe.Add(a, uint32(I+w*20)))
	aT = cq
X:
	i = aT & int32(int64(int32(2)<<(uint(u)%32))+int64(int32(-1)))
	if aS < 32769 {
		goto Y
	}
	aU = 2
	aV = K + int32(uint32(i)>>(uint(aU)%32))*20 + i<<(uint(aU)%32)&12
	cr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cr != 0 {
		goto o
	}
	aW = w + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	L = aW
Z:
	if L != aR {
		w = L
		goto W
	}
V:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(aP))) = ai
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = ai
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	cu = ct & 223
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(cu)
R:
	aZ = c + s
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+19)))
	a0 = int32(int64(aZ) + int64(int32(20)<<(uint(N)%32)))
	a1 = f
aa:
	j = a1 & int32(int64(int32(2)<<(uint(N)%32))+int64(int32(-1)))
	if int32(1)<<(uint(N)%32) < 32769 {
		goto ab
	}
	a2 = 2
	cv = *(*int32)(unsafe.Add(a, uint32(a0+int32(uint32(j)>>(uint(a2)%32))*20+j<<(uint(a2)%32)&12)))
	O = cv
ac:
	if O == 0 {
		goto b
	}
	P = s + -20 + O*20
	Q = c + P
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cx != f {
		goto ad
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if a3 == 43456 {
		k = P
		goto d
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(a3)
	ak = 4676205360745283584
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	bL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	cy = Fn2657(m, b+400, b+384)
	a = m.M
	if cy != 0 {
		k = P
		goto d
	}
ad:
	a1 = j + 1
	goto aa
n:
	cp = Fn2553(m, l)
	a = m.M
	v = cp
	goto m
S:
	l = base.F64_convert_i32_s(int32(10) << (uint(u) % 32))
	goto T
ae:
	aY = w + 1
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(aY)
	L = aY
	goto Z
o:
	aT = i + 1
	goto X
Y:
	aX = K + i>>3*20 + i<<1&14
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if cs == 0 {
		goto ae
	}
	goto o
ab:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a0+j>>3*20+j<<1&14))))
	O = cw
	goto ac
p:
	cD = *(*int32)(unsafe.Add(a, uint32(c+bb+a5)+8))
	bc = c + cD + ba*12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd == 43456 {
		goto i
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(bc+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(bd)
	an = 4676205360745283584
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	bM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bM
	cE = Fn2657(m, b+336, b+320)
	a = m.M
	if cE == 0 {
		goto b
	}
	goto i
I:
	ba = R + 1
	bb = a4
	goto p
G:
	a9 = Fn1628(m, a6, x, f)
	a = m.M
	if a9 == 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, _consts[69]))
	ba = a9
	bb = cC
	goto p
K:
	be = -2147483648
	goto L
M:
	bf = 0
	goto N
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, az, n, p, B, f, C, aA, aB, D, E, aC, aD, q, F int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, r int64
	var aT, aU, aV, aW, aX, aY, G, H, aZ, a0, I, J, s, a1, a2, a3 int64
	var a4, a5, a6, K, L, a7, a8, a9, N, O, ba, bb, P, Q, bc, bd int64
	var be, R, S, bf, bg, T, U, bh, bi, V, W, bj, bk, X, Y, bl int64
	var bm, Z, bn, bo int64
	var bp, b, t, h, bq, br, bs, aa, bt, bu, bv, ab, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, ac, ad, ae, bF, bG, bH, bI, bJ, af, ag, ah int32
	var bK, bL, bM, bN, ai, aj, ak, bO, al, am, an, bP, u, ao, ap, aq int32
	var ar, bQ, as, at, au, bR, v, bS, bT, bU int32
	var bV, bW, o, w, av, x, y, z, i, A, c, bX, bY, bZ, b0, j float64
	var k, b1, l, aw, ax, ay, g float64
	d = 0
	bp = m.G0
	b = bp - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = t + base.I32_trunc_sat_f64_u(bV)
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bq) < 2 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(br) < 2 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(t+bs)+8))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	w = base.F64_reinterpret_i64(e)
	p = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = w
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if bt == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bu != 0 {
		goto t
	}
s:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = B
d:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
	D = 4675419209931423744
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	Fn1217(m, b+800, b+528, b+512)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+800))
	q = *(*int64)(unsafe.Add(a, uint32(b)+808))
	F = q & 4294967295
	if F != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(av) != 0 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn1268(m, b+800, b+32, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	g = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 816
	return
u:
	Fn2564(m, 42, 48896)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2564(m, 42, 48808)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2564(m, 42, 48624)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	Fn1269(m, b+688, b+400, b+384)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	H = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	Fn1267(m, b+800, b+368, b+352, 378559351)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	I = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	s = *(*int64)(unsafe.Add(a, uint32(b)+808))
	z = *(*float64)(unsafe.Add(a, uint32(b)+800))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	Fn1216(m, b+784, b+336, b+320)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ae = base.I32_trunc_sat_f64_s(i)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	if 1 < uint64(s+-1) {
		goto y
	}
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto e
	}
	c = A
j:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if bG != 0 {
		goto k
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bX) != 0 {
		goto k
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn1189(m, b+800, b+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(bY, float64(0)) != 0 {
		goto w
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto z
	}
	g = float64(1)
	goto b
c:
	Fn2564(m, 42, 7248)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if e&4398046511104 == 0 {
		goto A
	}
	aa = b + 800
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	az = *(*int64)(unsafe.Add(a, uint32(b)+808))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+800))
	o = bW
	n = az
B:
	if n == 0 {
		goto c
	}
	if n != 7 {
		w = o
		p = n
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto c
	}
	w = o
	p = n
	goto f
A:
	o = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	n = int64(uint64(e)>>43) & 255
	goto B
t:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(t+bv)))
	if f == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		ab = b + 800
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
a:
	return
g:
	if F != 6 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	aK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	Fn2502(m, b+800, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+800))
	r = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = x
	if 1 < uint64(r+-1) {
		goto D
	}
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		g = y
		goto b
	}
	goto h
C:
	Fn2564(m, 42, 48552)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if r == 0 {
		g = float64(0)
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	bz = Fn2550(m, b+416)
	a = m.M
	if bz != 0 {
		goto h
	}
	g = float64(0)
	goto b
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto E
	}
	ac = 2147483647
F:
	if base.F64_ne(i, i) != 0 {
		goto G
	}
	ad = ac
H:
	ae = ad
	goto x
E:
	ac = -2147483648
	goto F
G:
	ad = 0
	goto H
e:
	c = base.F64_convert_i32_u(ae & 1)
	goto j
y:
	if s == 0 {
		goto e
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	bF = Fn2550(m, b+304)
	a = m.M
	if bF != 0 {
		c = float64(0)
		goto j
	}
	goto e
k:
	K = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	Fn1267(m, b+800, b+288, b+272, 378559351)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	ah = base.I32_trunc_sat_f64_s(c)
I:
	if a9 != 2 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(bZ) != 1 {
		goto m
	}
	if ah&1 != 0 {
		goto v
	}
m:
	N = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn1267(m, b+800, b+256, b+240, 378559351)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	P = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Fn1267(m, b+704, b+224, b+208, 1217607948)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	S = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	Fn1267(m, b+672, b+192, b+176, 1217607948)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	T = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	Fn1216(m, b+800, b+160, b+144)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto n
	}
	ak = base.I32_trunc_sat_f64_s(j)
J:
	V = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn1216(m, b+768, b+128, b+112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto o
	}
	an = base.I32_trunc_sat_f64_s(k)
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bP != 2 {
		ar = 0
		goto L
	}
	u = 0
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		goto M
	}
	ao = (an | ak) & 1
N:
	if be != 2 {
		goto O
	}
	ap = ao
P:
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(b1) != 1 {
		goto Q
	}
	aq = ap
R:
	ar = aq
L:
	X = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn1216(m, b+800, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto p
	}
	au = base.I32_trunc_sat_f64_s(l)
S:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(Z+-1) {
		goto T
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ax = float64(0)
	v = base.F64_gt(aw, ax) | base.F64_lt(aw, ax) ^ 1
q:
	ay = float64(1)
	if v == 0 {
		g = ay
		goto b
	}
	if ar&au != 0 {
		goto u
	}
	g = ay
	goto b
z:
	Fn2564(m, 42, 48704)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto U
	}
	af = 2147483647
V:
	if base.F64_ne(c, c) != 0 {
		goto W
	}
	ag = af
X:
	ah = ag
	goto I
U:
	af = -2147483648
	goto V
W:
	ag = 0
	goto X
n:
	if base.F64_lt(j, float64(0)) != 0 {
		goto Y
	}
	ai = 2147483647
Z:
	if base.F64_ne(j, j) != 0 {
		goto aa
	}
	aj = ai
ab:
	ak = aj
	goto J
Y:
	ai = -2147483648
	goto Z
aa:
	aj = 0
	goto ab
o:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ac
	}
	al = 2147483647
ad:
	if base.F64_ne(k, k) != 0 {
		goto ae
	}
	am = al
af:
	an = am
	goto K
ac:
	al = -2147483648
	goto ad
ae:
	am = 0
	goto af
M:
	ao = u
	goto N
O:
	ap = u
	goto P
Q:
	aq = u
	goto R
p:
	if base.F64_lt(l, float64(0)) != 0 {
		goto ag
	}
	as = 2147483647
ah:
	if base.F64_ne(l, l) != 0 {
		goto ai
	}
	at = as
aj:
	au = at
	goto S
ag:
	as = -2147483648
	goto ah
ai:
	at = 0
	goto aj
T:
	if base.B2i32(Z == 0) != 0 {
		v = 1
		goto q
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bR = Fn2550(m, b+64)
	a = m.M
	v = base.B2i32(bR == 0)
	goto q
}
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1257(m, b+256, b+208)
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
	y = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1192(m, b+256, b+64)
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
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = Fn1562(m, b+16, b, g, 10)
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
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	if bz == cH {
		goto b
	}
	bA = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bz) {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = int32(uint32(d) >> 5)
	bC = cI + bB&134217472 + bB&224
	dn = *(*int64)(unsafe.Add(a, uint32(bC)))
	do = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if dn&(int64(1)<<(uint(base.I64_extend_i32_u(bA))%64))&(do^-1) == 0 {
		goto L
	}
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(d)>>9)))) = uint8(cK)
L:
	cL = *(*int32)(unsafe.Add(a, _consts[15]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cL+bA))))
	if bD == 7 {
		goto b
	}
	if bD == 246 {
		goto b
	}
	cM = 7
	cN = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn2564(m, 42, 7616)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2564(m, 42, 7560)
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
	ce = *(*int32)(unsafe.Add(a, _consts[69]))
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
	bZ = Fn2657(m, b+112, b+96)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cb = Fn2657(m, b+144, b+128)
	a = m.M
	if cb != 0 {
		j = ag
		goto d
	}
av:
	bb = t + 1
	goto as
p:
	b2 = Fn2553(m, w)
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
	bg = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cm = Fn2657(m, b+192, b+176)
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
	bl = Fn1628(m, bi, J, g)
	a = m.M
	if bl == 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(dq))+4)))
	N = base.F64_convert_i32_u(cs & 1)
	goto g
E:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	Fn1257(m, b+240, b+32)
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
	co = Fn2550(m, b+48)
	a = m.M
	N = base.F64_convert_i32_u(base.B2i32(co == 0))
	goto g
l:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cB&16 == 0 {
		goto aA
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = cD + 1
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = 10
	*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20)+16)) = uint8(cF)
	v = c
	k = u
	goto j
X:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn1550(m, b+256, b+80)
	a = m.M
	goto l
I:
	bx = v + bv
	by = k << 3
	*(*float64)(unsafe.Add(a, uint32(bx+by+k&-8+8))) = bP
	*(*uint8)(unsafe.Add(a, uint32(bx+k+by&-64))) = uint8(ao)
	goto J
s:
	cV = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(d)>>4)))) = uint8(cM)
	goto b
N:
	if d&8191 != 0 {
		goto b
	}
	goto s
M:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1257(m, b+256, b+208)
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
	y = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1192(m, b+256, b+64)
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
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = Fn1562(m, b+16, b, g, 14)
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
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	if bz == cH {
		goto b
	}
	bA = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bz) {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = int32(uint32(d) >> 5)
	bC = cI + bB&134217472 + bB&224
	dn = *(*int64)(unsafe.Add(a, uint32(bC)))
	do = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if dn&(int64(1)<<(uint(base.I64_extend_i32_u(bA))%64))&(do^-1) == 0 {
		goto L
	}
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(d)>>9)))) = uint8(cK)
L:
	cL = *(*int32)(unsafe.Add(a, _consts[15]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cL+bA))))
	if bD == 7 {
		goto b
	}
	if bD == 246 {
		goto b
	}
	cM = 7
	cN = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn2564(m, 42, 38968)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2564(m, 42, 38912)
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
	ce = *(*int32)(unsafe.Add(a, _consts[69]))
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
	bZ = Fn2657(m, b+112, b+96)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cb = Fn2657(m, b+144, b+128)
	a = m.M
	if cb != 0 {
		j = ag
		goto d
	}
av:
	bb = t + 1
	goto as
p:
	b2 = Fn2553(m, w)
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
	bg = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cm = Fn2657(m, b+192, b+176)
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
	bl = Fn1628(m, bi, J, g)
	a = m.M
	if bl == 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(dq))+4)))
	N = base.F64_convert_i32_u(cs & 1)
	goto g
E:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	Fn1257(m, b+240, b+32)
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
	co = Fn2550(m, b+48)
	a = m.M
	N = base.F64_convert_i32_u(base.B2i32(co == 0))
	goto g
l:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cB&16 == 0 {
		goto aA
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = cD + 1
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20)+16)) = uint8(cF)
	v = c
	k = u
	goto j
X:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn1550(m, b+256, b+80)
	a = m.M
	goto l
I:
	bx = v + bv
	by = k << 3
	*(*float64)(unsafe.Add(a, uint32(bx+by+k&-8+8))) = bP
	*(*uint8)(unsafe.Add(a, uint32(bx+k+by&-64))) = uint8(ao)
	goto J
s:
	cV = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(d)>>4)))) = uint8(cM)
	goto b
N:
	if d&8191 != 0 {
		goto b
	}
	goto s
M:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn1302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, bo, b, F, ar, c, v, as, L, at, N, O, au, bp, av, aw int32
	var X, P, bq, br, bs, bt, h, ax, ay, Q, az, bu, G, aA, w, bv int32
	var bw, bx, aB, by, aC, Y, bz, i, aD, j, aE, e, bA, bB, aF, bC int32
	var bD, H, bE, bF, bG, aG, bH, aH, k, bI, bJ, aI, aJ, Z, d, x int32
	var bK, bL, bM, aK, bN, bO, bP, aL, aM, bQ, R, bR, aN, aa, aO, aP int32
	var aQ, bS, aR, I, bT, bU, bV, aS, bW, bX, bY, aT, bZ, b0, aU, b1 int32
	var S, b2, aV, ab, aW, aX, aY, b3, aZ, b4, a0, a1, ac int32
	var T, a2, ad, l, a3, b5, b6, b7, b8, n, b9, ae, o, a4, ca, cb int64
	var cc, cd, p, ce, cf, cg, y, a5, ch, ci, cj, af, q, ck, f, r int64
	var a6, z, a7, cl, a8, ag, s, cm, A, t, a9, cn, co, cp, ba, cq int64
	var cr, cs, ct, bb, cu, cv, U, cw, J, cx, bc, bd, be, cy, cz, bf int64
	var cA, cB, cC, bg int64
	var cD, cE, V, ah, cF, B, bh, ai, aj, cG, C, ak, cH, D, bi, bj float64
	var u, al, cI, g, bk, am, an, ao, cJ, E, bl, cK, W, bm, ap, aq float64
	var bn float64
	_, _, _, _ = bQ, bR, b1, b2
	K = 0
	T = 0
	bo = m.G0
	b = bo - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	cD = *(*float64)(unsafe.Add(a, _consts[73]))
	F = base.I32_trunc_sat_f64_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(F)
	cE = *(*float64)(unsafe.Add(a, _consts[74]))
	ar = base.I32_trunc_sat_f64_u(cE)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ar)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	v = c + ar
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if K < as {
		goto C
	}
	L = K
D:
	at = 4
	if at < L {
		goto E
	}
	N = at
F:
	if 16777217 <= L {
		goto G
	}
	O = N << 3
	au = O + 16
	if uint32(au) < 8193 {
		goto H
	}
	bp = Fn2566(m, au, 72)
	a = m.M
	h = bp
m:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = ay + h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	az = h + 16
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	if O == ax {
		goto I
	}
	base.MemoryFill(m, ay+az, int32(0), O)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(h)
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if bu == 0 {
		goto J
	}
	G = K
	V = float64(0)
K:
	if -1 < G {
		w = G
		goto L
	}
	if base.F64_gt(V, float64(0)) != 0 {
		goto M
	}
	aA = 0
N:
	w = aA
L:
	if 2147483646 < uint32(w) {
		goto n
	}
	if base.F64_ne(V, base.F64_convert_i32_u(w)) != 0 {
		goto n
	}
	ah = float64(0)
	ad = 0
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bv) <= uint32(w) {
		B = ah
		n = ad
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bw) <= uint32(w) {
		B = ah
		n = ad
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bx+w<<3)))
	if l == 0 {
		B = ah
		n = ad
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto O
	}
	B = base.F64_reinterpret_i64(l)
	n = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	Fn2649(m, b+528, h, b+288)
	a = m.M
	aC = G + 1
	if aC < G {
		goto P
	}
	Y = aC
Q:
	bh = base.F64_convert_i32_s(Y)
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(bh, base.F64_convert_i32_u(bz)) != 0 {
		G = Y
		V = bh
		goto K
	}
J:
	i = c + F
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD == 0 {
		goto o
	}
	j = c + h
	aE = aD
	ai = float64(0)
	e = 0
R:
	if e == 2147483647 {
		goto p
	}
	if base.F64_ne(ai, base.F64_convert_i32_u(e)) != 0 {
		goto p
	}
	aj = float64(0)
	ae = 0
	if uint32(aE) <= uint32(e) {
		C = aj
		p = ae
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bA) <= uint32(e) {
		C = aj
		p = ae
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bB+e<<3)))
	if o == 0 {
		C = aj
		p = ae
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto S
	}
	C = base.F64_reinterpret_i64(o)
	p = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ce = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	bD = Fn2657(m, b+240, b+224)
	a = m.M
	if bD == 0 {
		goto a
	}
	H = e + 2
	if H == 2147483647 {
		goto T
	}
	ak = float64(0)
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bE) <= uint32(H) {
		D = ak
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bF) <= uint32(H) {
		D = ak
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+bG+H<<3)))
	if y == 0 {
		D = ak
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto U
	}
	D = base.F64_reinterpret_i64(y)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	aH = base.I32_trunc_sat_f64_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aH)
	k = c + aH
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = base.F64_convert_i32_u(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = base.F64_convert_i32_u(bJ)
	if base.F64_lt(bi, bj) != 0 {
		goto V
	}
	u = bj
W:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Z = base.I32_trunc_sat_f64_s(u)
X:
	if Z < 2 {
		goto b
	}
	d = 0
	x = c
Y:
	al = float64(0)
	af = 0
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bK) <= uint32(d) {
		g = al
		f = af
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bL) <= uint32(d) {
		g = al
		f = af
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = *(*int64)(unsafe.Add(a, uint32(x+bM)))
	if q == 0 {
		g = al
		f = af
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto Z
	}
	g = base.F64_reinterpret_i64(q)
	f = 1
g:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bN) <= uint32(d) {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bO) <= uint32(d) {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int64)(unsafe.Add(a, uint32(x+bP)))
	if r == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(r) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	cl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	bk = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aM = Fn2670(m, b+176, b+160)
	a = m.M
	if aM != 2 {
		aR = aM
		goto r
	}
	bQ = base.B2i32(base.I32_wrap_i64(z) == 2)
	if base.I32_wrap_i64(z) == 2 {
		goto ab
	}
	am = bk
ac:
	R = base.I32_wrap_i64(f)
	bR = base.B2i32(R == 2)
	if R == 2 {
		goto ad
	}
	an = g
ae:
	if base.I32_wrap_i64(z) == 2 {
		goto af
	}
	a8 = z
ag:
	aN = base.I32_wrap_i64(a8)
	if R == 2 {
		goto ah
	}
	aa = R
ai:
	if aa&-129 != 67 {
		goto s
	}
	if aN != 1 {
		goto s
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto b
	}
	aO = base.I32_trunc_sat_f64_u(an)
	if aO != 0 {
		aQ = aO
		goto t
	}
u:
	I = d + 1
	if d == 2147483646 {
		goto aj
	}
	ao = float64(0)
	ag = 0
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bT) <= uint32(I) {
		E = ao
		A = ag
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bU) <= uint32(I) {
		E = ao
		A = ag
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int64)(unsafe.Add(a, uint32(x+bV+8)))
	if s == 0 {
		E = ao
		A = ag
		goto h
	}
	if 18444492273895866367 < uint64(s) {
		goto ak
	}
	E = base.F64_reinterpret_i64(s)
	A = 1
h:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bW) <= uint32(I) {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bX) <= uint32(I) {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int64)(unsafe.Add(a, uint32(x+bY+8)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
l:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cv
	W = E
	U = A
am:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	cw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	cx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	bm = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aU = Fn2670(m, b+80, b+64)
	a = m.M
	if aU != 2 {
		aZ = aU
		goto v
	}
	b1 = base.B2i32(base.I32_wrap_i64(J) == 2)
	if base.I32_wrap_i64(J) == 2 {
		goto an
	}
	ap = bm
ao:
	S = base.I32_wrap_i64(U)
	b2 = base.B2i32(S == 2)
	if S == 2 {
		goto ap
	}
	aq = W
aq:
	if base.I32_wrap_i64(J) == 2 {
		goto ar
	}
	bc = J
as:
	aV = base.I32_wrap_i64(bc)
	if S == 2 {
		goto at
	}
	ab = S
au:
	if ab&-129 != 67 {
		goto w
	}
	if aV != 1 {
		goto w
	}
	if base.F64_ne(ap, float64(0)) != 0 {
		goto a
	}
	aW = base.I32_trunc_sat_f64_u(aq)
	if aW != 0 {
		aY = aW
		goto x
	}
y:
	if d+3 < Z {
		d = d + 2
		x = x + 16
		goto Y
	}
b:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	be = 4673784236140920832
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn1303(m, b, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	L = as
	goto D
E:
	N = L
	goto F
G:
	Fn2634(m, base.I64_extend_i32_u(N))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+23)>>3))+uint32(_consts[51]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[12]))))
	X = av * 12
	P = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	bq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	if !(uint32(bq) <= uint32(P)) {
		*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13]))) = P + aw
		br = *(*int32)(unsafe.Add(a, _consts[15]))
		bs = 72
		*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(P)>>4)))) = uint8(bs)
		h = P
		goto m
	}
	bt = Fn2566(m, aw, 72)
	a = m.M
	h = bt
	goto m
M:
	aA = -1
	goto N
z:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+528))
	B = cF
	n = b8
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = V
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	Fn1249(m, b+528, b+320, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto z
O:
	if l&4398046511104 != 0 {
		aB = b + 528
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto z
	}
	B = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	n = int64(uint64(l)>>43) & 255
	goto d
c:
	return
P:
	Y = 2147483647
	goto Q
o:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	ac = b + 528
	Fn2649(m, ac, F, b+32)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(l2)
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	cA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	Fn2649(m, ac, F, b+16)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	Fn2649(m, ac, F, b)
	a = m.M
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	m.G0 = b + 544
	return
A:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	C = cG
	p = cd
	goto e
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ai
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	ca = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	Fn1249(m, b+528, b+272, b+256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	goto A
S:
	if o&4398046511104 != 0 {
		aF = b + 528
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto A
	}
	C = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	p = int64(uint64(o)>>43) & 255
	goto e
a:
	a0 = e + 3
	bn = base.F64_convert_i32_u(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(bn, base.F64_convert_i32_u(a1)) != 0 {
		aE = a1
		ai = bn
		e = a0
		goto R
	}
	goto o
B:
	cH = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = cH
	goto f
T:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(H)
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	ch = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	cj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	Fn1249(m, b+528, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	goto B
U:
	if y&4398046511104 != 0 {
		aG = b + 528
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto B
	}
	D = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto f
q:
	if base.F64_lt(u, float64(0)) != 0 {
		goto av
	}
	aI = 2147483647
aw:
	if base.F64_ne(u, u) != 0 {
		goto ax
	}
	aJ = aI
ay:
	Z = aJ
	goto X
V:
	u = bi
	goto W
av:
	aI = -2147483648
	goto aw
ax:
	aJ = 0
	goto ay
Z:
	if q&4398046511104 != 0 {
		aK = b + 528
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		ck = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cI = *(*float64)(unsafe.Add(a, uint32(b)+528))
		g = cI
		f = ck
		goto g
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	f = int64(uint64(q)>>43) & 255
	goto g
i:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	goto j
aa:
	if r&4398046511104 != 0 {
		aL = b + 528
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
r:
	if aR == 0 {
		goto b
	}
	goto u
ab:
	am = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bk))
	goto ac
ad:
	an = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g))
	goto ae
af:
	a8 = 1
	goto ag
t:
	bS = *(*int32)(unsafe.Add(a, uint32(c+aQ)))
	aR = base.B2i32(bS == 0)
	goto r
s:
	if aa != 1 {
		goto b
	}
	if aN&-129 != 67 {
		goto b
	}
	if base.F64_ne(an, float64(0)) != 0 {
		goto b
	}
	aP = base.I32_trunc_sat_f64_u(am)
	if aP == 0 {
		goto u
	}
	aQ = aP
	goto t
ah:
	aa = 1
	goto ai
k:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	goto l
aj:
	bl = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bl
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	cn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	cp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	Fn1249(m, b+528, b+144, b+128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bl
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn1249(m, b+432, b+112, b+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	W = cK
	U = ct
	goto am
ak:
	if s&4398046511104 != 0 {
		aS = b + 528
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		cm = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
		E = cJ
		A = cm
		goto h
	}
	E = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	A = int64(uint64(s)>>43) & 255
	goto h
al:
	if t&4398046511104 != 0 {
		aT = b + 528
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
v:
	if aZ == 0 {
		goto a
	}
	goto y
an:
	ap = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bm))
	goto ao
ap:
	aq = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	goto aq
ar:
	bc = 1
	goto as
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+aY)))
	aZ = base.B2i32(b3 == 0)
	goto v
w:
	if ab != 1 {
		goto a
	}
	if aV&-129 != 67 {
		goto a
	}
	if base.F64_ne(aq, float64(0)) != 0 {
		goto a
	}
	aX = base.I32_trunc_sat_f64_u(ap)
	if aX == 0 {
		goto y
	}
	aY = aX
	goto x
at:
	ab = 1
	goto au
}
func Fn1540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, a5, b, J, y, z, K, a6, e, a7, f, j, a8, a9, ba, L int32
	var bb, N, bc, O, P, A, l, bd, be, bf, bg, n, bh, bi, o, Q int32
	var R, S, bj, bk, bl, bm, bn, T, bo, U, V, bp, bq, W, B, C int32
	var k, X, br, bs, Y, bt, Z, bu, aa, ab, d, c, ac, bv, bw, bx int32
	var D, by, bz, bA, ad, bB, bC, bD, bE, ae, bF, af, ag, E, p, bG int32
	var bH, bI, bJ, q, bK, bL, r, ah, ai, aj, bM, bN, ak, bO, al, am int32
	var F, s, bP, bQ, bR, bS, t, bT, bU, u, an, ao, ap, bV, bW, bX int32
	var aq, ar, G, as, at, bY, H, bZ, b0, b1 int32
	var v, b2, b3, g, au, av, aw, ax, ay, az, aA, aB, aC, b4, b5, b6 int64
	var aD, aE, b7, b8, b9, ca, aF, aG, h, aH, cb, cc, w, cd, ce, cf int64
	var cg, ch, ci, i, aI, aJ, cj, ck, cl, cm, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, cn, co, cp, aT, aU, cq, cr, cs, ct, aV, aW, cu, cv int64
	var aX, aY, aZ, cw, cx, cy, a0, a1, cz, cA, cB, cC, cD int64
	var cE, cF, a2, cG, a3, cH, a4, I float64
	_, _, _ = bo, bq, br
	x = 0
	a5 = m.G0
	b = a5 - 1120
	m.G0 = b
	J = -1
	y = x
	z = x
	K = x
l:
	if J == 1 {
		d = y
		c = z
		ac = K
		goto h
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = z
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	Fn1541(m, b+616, b+464)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 72
	cE = *(*float64)(unsafe.Add(a, uint32(b)+616))
	e = base.I32_trunc_sat_f64_u(cE)
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = base.F64_convert_i32_u(e)
	a7 = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	j = f + e
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == a7 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a9 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+ba)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
c:
	av = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	bb = Fn2670(m, b+448, b+432)
	a = m.M
	switch bb {
	case 0, 2:
		goto n
	default:
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	N = b + 808
	bc = 2
	O = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[12]))))
	A = O * 12
	l = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	if uint32(bd) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))) = l + P
	be = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = 7
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(l)>>4)))) = uint8(bf)
	n = l
p:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(n)
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	o = bi + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(bc)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	Q = n + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto q
	}
	S = R
r:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aB
	aC = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	cF = *(*float64)(unsafe.Add(a, uint32(b)+808))
	a2 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cF))
	*(*float64)(unsafe.Add(a, uint32(b)+824)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	Fn1270(m, b+776, b+400, b+384, b+368, 344506837)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	aE = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ca
	Fn1270(m, b+744, b+352, b+336, b+320, 931225541)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	I = a2
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 1120
	return
a:
	bX = int32(m.ExcTag)
	cD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bX == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
h:
	if ac != 0 {
		goto u
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	cd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	Fn1729(m, b+552, b+272, b+256, b+240)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = bx + -1
	ch = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ci
	D = d + c
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if by == bw {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bz == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bA)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aN
	aO = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	bE = Fn2670(m, b+224, b+208)
	a = m.M
	switch bE {
	case 0, 2:
		goto w
	default:
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	ae = b + 952
	bF = 2
	af = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[12]))))
	E = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if uint32(bG) <= uint32(p) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = p + ag
	bH = *(*int32)(unsafe.Add(a, _consts[15]))
	bI = 7
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(p)>>4)))) = uint8(bI)
	q = p
y:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(q)
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bL + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ah = q + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto z
	}
	aj = ai
A:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	aQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aR
	aS = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aS
	cG = *(*float64)(unsafe.Add(a, uint32(b)+952))
	a3 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cG))
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	cn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	co = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn1270(m, b+920, b+80, b+64, b+48, 344506837)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	aU = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	cq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	cs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	Fn1270(m, b+888, b+32, b+16, b, 931225541)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	I = a3
	goto i
b:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	goto c
m:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
		L = b + 600
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
n:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	aG = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	Fn2641(m, e, 0, b+416)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bl) < 2 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bm) <= 1 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+bn)+8))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
g:
	bo = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = V
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cc
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	if U < bp {
		Z = V
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	bq = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if W <= B {
		X = B
		goto C
	}
	C = B
D:
	if C != 0 {
		goto E
	}
	k = 8
F:
	if k < W {
		C = k
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = k
	X = k
C:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = Fn943(m, bs, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = Y
	if Y != 0 {
		goto G
	}
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bg = Fn2566(m, P, 7)
	a = m.M
	n = bg
	goto p
q:
	S = Q
	goto r
f:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	goto g
B:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
		T = b + 568
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
j:
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = bu + Z*164 + -164
	ab = b + 484
	if ab == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	d = f
	c = e
	ac = 0
	goto h
G:
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = bt
	goto j
E:
	k = C << 1
	goto F
H:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	goto e
u:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = bC + -1
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	aJ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	cj = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn2641(m, c, bB, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	cl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	Fn2562(m, b+288)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
		ad = b + 504
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
w:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	Fn2641(m, c, 0, b+192)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	ak = b + 1080
	bO = 2
	al = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[12]))))
	F = al * 12
	s = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	if uint32(bP) <= uint32(s) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13]))) = s + am
	bQ = *(*int32)(unsafe.Add(a, _consts[15]))
	bR = 7
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(s)>>4)))) = uint8(bR)
	t = s
J:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(t)
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	u = bU + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bO)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bT)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	an = t + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto K
	}
	ap = ao
L:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ap
	aX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aY
	aZ = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aZ
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1080))
	a4 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cH))
	*(*float64)(unsafe.Add(a, uint32(b)+1096)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	cx = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	Fn1270(m, b+1048, b+176, b+160, b+144, 344506837)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a0
	a1 = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = c
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	Fn1270(m, b+1016, b+128, b+112, b+96, 931225541)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	I = a4
	goto i
x:
	bJ = Fn2566(m, ag, 7)
	a = m.M
	q = bJ
	goto y
z:
	aj = ah
	goto A
I:
	bS = Fn2566(m, am, 7)
	a = m.M
	t = bS
	goto J
K:
	ap = an
	goto L
s:
	aq = int32(cD)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 484
	at = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if at == 0 {
		goto k
	}
	if as == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if bY == as {
		goto M
	}
	H = 0
N:
	if H != 0 {
		bZ = *(*int32)(unsafe.Add(a, uint32(b)+1116))
		b0 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
		J = H
		y = b0
		z = bZ
		K = ar
		goto l
	}
	Fn21(m, G, ar)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	H = at
	goto N
}
func Fn1572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c8, c, b, e, a9, ba, A, bb, bc, bd, ae, be, w, af, bf, bg int32
	var bh, bi, bj, ag, B, ah, bk, bl, bm, bn, ai, P, C, bo, bp, bq int32
	var aj, ak, br, bs, bt, bu, bv, al, Q, bw, bx, c9, by, R, am, da int32
	var bz, an, bA, bB, D, bC, bD, S, bE, d, db, dc, bF, dd, de, df int32
	var bG, dg, bH, dh, ao, bI, ap, bJ, bK, bL, di, bM, bN, T, aq, bO int32
	var dj, ar, dk, dl, dm, dn, do, bP, bQ, bR, bS, bT, bU, bV, k, r int32
	var h, as, at, bW, bX, bY, j, s, U, V, dp, t, x, dq, W, E int32
	var bZ, au, b0, dr, ds, b1, b2, av, b3, dt, aw, F, b4, ax, du, dv int32
	var dw, dx, dy, dz, dA, b5, b6, dB, l, X, b7, ay, az, dC, dD, dE int32
	var dF, dG, dH, b8, b9, ca, dI, dJ, f, dK, cb, dL, cc, cd, dM, ce int32
	var cf, cg, ch, ci, cj, y, dN, dO, G, Y, ck, cl, aA, dP, cm, dQ int32
	var cn, co, cp, cq, aB, H, u, Z, aC, I, aa, aD, aE, ab, cr, dR int32
	var dS, dT, dU, dV, cs, ct, dW, cu, dX, dY, cv, z, J, dZ, aF, cw int32
	var d0, cx, cy, d1, d2, cz, cA, cB, ac, aG, v, ad, cC, aH, aI, d3 int32
	var d4, d5, d6, d7, d8, cD, cE, cF, d9, ea, g, eb, cG, ec, cH, cI int32
	var ed, ee, ef, n, o, aJ, aK, aL, eg, eh, aM, aN, aO, ei, ej, aP int32
	var aQ, aR, ek, el, aS, aT, aU, em, en, aV, aW, aX, eo, ep, aY, aZ int32
	var a0, eq, er, a1, a2, a3, es, et, a4, a5, a6, eu, ev, ew, p, i int32
	var q, cJ, cK, cL, cM, ex, cN, cO, cP, cQ, ey, cR, cS, cT, cU, cV int32
	var cW, K, cX, cY int32
	var ez, eA, L, eB, eC, cZ, c0, eD, eE, eF, eG, N, c1, eH, eI, eJ int64
	var eK, a7, c2, c3, eL, eM, eN, eO, O, c4, eP, eQ, eR, eS, eT, eU int64
	var eV, c5, eW int64
	var eX, eY, eZ, a8, e0, e1, e2, c6, e3, e4, e5, c7, e6, e7, e8 float64
	_ = dm
	c8 = m.G0
	c = c8 - 128
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	e = b + l3
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a9 != 0 {
		d = a9
		goto C
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = eA
	ba = c + 96
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = A + l3
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if bc != 0 {
		bE = bc
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bd == 5 {
		S = 0
		goto q
	}
	eX = *(*float64)(unsafe.Add(a, uint32(ba)))
	ae = base.I32_trunc_sat_f64_u(eX)
	be = 2147483647
	if uint32(ae) < uint32(be) {
		goto E
	}
	w = be
F:
	af = *(*int32)(unsafe.Add(a, uint32(A+ae)))
	if bd != 67 {
		goto G
	}
	bf = 1
	bg = af << (uint(bf) % 32)
	if bf <= bg {
		goto H
	}
	D = 374761393
g:
	bC = (int32(uint32(D)>>15) ^ D) * -2048144777
	bD = (int32(uint32(bC)>>13) ^ bC) * -1028477379
	S = int32(uint32(bD)>>16) ^ bD
q:
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = S
	bE = S
D:
	d = bE
C:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch db + -6 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
b:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eV
	Fn1221(m, l0, c+16, c, d, l3)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto r
	}
a:
	m.G0 = c + 128
	return
E:
	w = ae
	goto F
G:
	al = w + af
	if af < 4 {
		R = w
		am = 374761393
		goto K
	}
	Q = w
	bw = 374761393
L:
	bx = Q + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(A+4+Q)))
	by = base.I32_rotl(c9*-1028477379+bw, int32(17)) * 668265263
	if Q+8 <= al {
		Q = bx
		bw = by
		goto L
	}
	R = bx
	am = by
K:
	if al == R {
		an = am
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(A+R)+4))
	bz = -1
	an = base.I32_rotl(da&int32(int64(bz<<(uint((al-R)<<3)%32))^int64(bz))*-1028477379+am, int32(17)) * 668265263
M:
	bA = (int32(uint32(an)>>15) ^ an) * -2048144777
	bB = (int32(uint32(bA)>>13) ^ bA) * -1028477379
	S = int32(uint32(bB)>>16) ^ bB
	goto q
H:
	bh = w + bg
	bi = 0
	bj = bi
	ag = bi
	B = w + 2
	ah = 374761393
N:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(A+B+2))))
	bl = int32(int64(bk&255<<(uint(ag)%32)) | int64(bj))
	bm = ag + 8
	if bm != 32 {
		ai = bl
		P = bm
		C = ah
		goto O
	}
	bn = 0
	ai = bn
	P = bn
	C = base.I32_rotl(bl*-1028477379+ah, int32(17)) * 668265263
O:
	bo = int32(uint32(bk) >> 8)
	if bo == 0 {
		aj = ai
		ak = P
		goto P
	}
	bp = int32(int64(bo<<(uint(P)%32)) | int64(ai))
	bq = P + 8
	if bq == 32 {
		goto Q
	}
	aj = bp
	ak = bq
P:
	if bh <= B {
		goto R
	}
	bt = aj
	bu = ak
	bv = C
S:
	bj = bt
	ag = bu
	B = B + 2
	ah = bv
	goto N
R:
	if ak == 0 {
		D = C
		goto g
	}
	D = base.I32_rotl(aj*-1028477379+C, int32(17)) * 668265263
	goto g
Q:
	br = base.I32_rotl(bp*-1028477379+C, int32(17)) * 668265263
	bs = 0
	if B < bh {
		bt = bs
		bu = bs
		bv = br
		goto S
	}
	D = br
	goto g
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if cJ != base.I32_trunc_sat_f64_u(e7) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = i | h<<16
	cK = c + 112
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[75]))
	if cM == cL {
		goto U
	}
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = cM
	cS = ex
V:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(cK))) = c5
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = c5
	cT = 15
	cU = d ^ j<<(uint(cT)%32)
	cV = (int32(uint32(cU)>>(uint(cT)%32)) ^ cU) * -2048144777
	cW = (int32(uint32(cV)>>13) ^ cV) * -1028477379
	K = cS + cR + (int32(uint32(cW)>>16)^cW)&4095*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = -3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(K))) = j
T:
	cX = b + as
	cY = i << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(cX+i+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	e8 = *(*float64)(unsafe.Add(a, uint32(cX+cY+p&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e8
	goto a
s:
	if k == 0 {
		goto b
	}
	r = b + k
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bU != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)))
	if int32(uint32(at)>>16) != h {
		goto t
	}
	bW = b + as
	bX = at & 65535
	bY = bX << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	e1 = *(*float64)(unsafe.Add(a, uint32(bW+bY+at&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e1
	goto a
J:
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = base.I32_trunc_sat_f64_u(e0)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto W
	}
	bT = bS
X:
	bU = 1
	bV = 0
	k = bT
	goto s
I:
	dc = 0
	bF = *(*int32)(unsafe.Add(a, _consts[76]))
	if bF == dc {
		goto b
	}
	dd = 0
	de = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if de&64 == dd {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+bF)))
	if df == 0 {
		goto b
	}
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, _consts[78]))
	if bG != 0 {
		bH = bG
		goto Y
	}
	Fn1554(m, c+112)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[78]))
	bH = dg
Y:
	dh = *(*int32)(unsafe.Add(a, _consts[79]))
	ao = base.I32_trunc_sat_f64_u(eY)
	bI = 2147483647
	if uint32(ao) < uint32(bI) {
		goto Z
	}
	ap = bI
aa:
	bJ = (int32(uint32(ap)>>16) ^ ap) * 2146121005
	bK = (dh + -1) & (int32(uint32(bJ)>>15) ^ bJ ^ 6)
	bL = *(*int32)(unsafe.Add(a, uint32(b+bH+bK<<2)))
	if bL == 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[76]))
	bM = bL
	bN = bK
	T = di
ab:
	aq = b + T + bM<<4
	L = *(*int64)(unsafe.Add(a, uint32(aq+-8)))
	if 18444492273895866367 < uint64(L) {
		goto ac
	}
	a8 = base.F64_reinterpret_i64(L)
	ar = T
u:
	if base.I32_trunc_sat_f64_u(a8) != ao {
		goto v
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	if dk&255 != 6 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bU = 0
	bV = 65536
	k = dl
	goto s
Z:
	ap = ao
	goto aa
ac:
	if L&4398046511104 != 0 {
		bO = c + 112
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		dj = *(*int32)(unsafe.Add(a, _consts[76]))
		eZ = *(*float64)(unsafe.Add(a, uint32(c)+112))
		a8 = eZ
		ar = dj
		goto u
	}
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	ar = T
	goto u
v:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[78]))
	do = *(*int32)(unsafe.Add(a, _consts[79]))
	bP = (do + -1) & (bN + 1)
	bQ = *(*int32)(unsafe.Add(a, uint32(b+dn+bP<<2)))
	if bQ != 0 {
		bM = bQ
		bN = bP
		T = ar
		goto ab
	}
	goto b
W:
	bT = bR
	goto X
t:
	j = bV | h
	s = l3 + 32
	U = s
ad:
	V = b + U
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if dp == j {
		goto ae
	}
	if !(l3+48 <= U) {
		U = U + 16
		goto ad
	}
d:
	dM = 0
	ce = *(*int32)(unsafe.Add(a, _consts[75]))
	if ce == dM {
		goto f
	}
	cf = 15
	cg = j<<(uint(cf)%32) ^ d
	ch = (int32(uint32(cg)>>(uint(cf)%32)) ^ cg) * -2048144777
	ci = (int32(uint32(ch)>>13) ^ ch) * -1028477379
	cj = ce + (int32(uint32(ci)>>16)^ci)&4095*20
	y = b + cj
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if dN != j {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if dO != base.I32_trunc_sat_f64_u(e4) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if G != -3 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = Y | h<<16
	ck = b + as
	cl = Y << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(Y+ck+cl&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	e5 = *(*float64)(unsafe.Add(a, uint32(ck+cl+Y&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e5
	goto a
ae:
	t = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dq = base.B2i32(t == x)
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	E = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if E < 65536 {
		goto h
	}
	if W != -1 {
		goto h
	}
	bZ = 0
	if dq|base.B2i32(x == bZ) == bZ {
		goto h
	}
	au = E & 65535
	b0 = b + t
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+6)))
	if int32(uint32(E)>>16) != dr {
		b3 = au
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = b + ds
	b2 = au << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(b1+au+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	e2 = *(*float64)(unsafe.Add(a, uint32(b1+b2+E&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e2
	goto a
x:
	X = b + t
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if b7 != 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X)+12))
	az = l * 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+ay+az+16))))
	if dC&1 == 0 {
		goto ah
	}
	b8 = ay
	b9 = az + 8
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	ca = *(*int32)(unsafe.Add(a, uint32(b+b9+b8)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(ca)
	if ca != 0 {
		goto aj
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto a
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b5+b6*F)))
	if dB != d {
		goto d
	}
	l = F
	goto x
ak:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(dy) <= uint32(F) {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, _consts[69]))
	dA = *(*int32)(unsafe.Add(a, uint32(b+dz+aw&65535*24)+8))
	b5 = b + dA + 8
	b6 = 12
	goto y
al:
	dw = *(*int32)(unsafe.Add(a, _consts[71]))
	if W != dw {
		goto d
	}
	if x == 0 {
		goto am
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+x)+4)))
	if dx&16 == 0 {
		goto d
	}
am:
	if t != 0 {
		l = av
		goto x
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
z:
	ax = b + b4
	if aw&65535 != 0 {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if du <= F {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b5 = b + dv
	b6 = 20
	goto y
w:
	if t == x {
		goto an
	}
	if x != 0 {
		goto d
	}
an:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b+t)+6)))
	aw = dt
	F = b3
	b4 = t
	goto z
h:
	av = E & 65535
	if -1 < W {
		goto al
	}
	if W == -2 {
		aw = h
		F = av
		b4 = k
		goto z
	}
	b3 = av
	goto w
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cc = b + dL
	cd = l << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cc+l+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	e3 = *(*float64)(unsafe.Add(a, uint32(cc+cd+l&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e3
	goto a
ah:
	dJ = m.G0
	f = dJ - 48
	m.G0 = f
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = dK + (ay + az)
	c6 = *(*float64)(unsafe.Add(a, uint32(cb)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+17)))
	if N != 58 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = N
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(f))) = c1
	Fn2654(m, f+32, f)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
aq:
	m.G0 = f + 48
	goto a
ag:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[69]))
	dF = *(*int32)(unsafe.Add(a, uint32(b+dE+b7*24)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+dF+l*12+16))))
	if dG&1 == dD {
		goto ao
	}
	dH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b8 = dH
	b9 = l<<3 + l&65528 + 8
	goto ai
aj:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eG
	Fn1740(m, l0, c+80, c+64)
	a = m.M
	dI = m.ExcPending
	if dI == 0 {
		goto a
	}
r:
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = c6
	goto aq
f:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[69]))
	ef = *(*int32)(unsafe.Add(a, uint32(b+ee+h*24)+8))
	n = b + ef + 8
	o = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == ed {
		goto i
	}
	aK = aJ & 65535
	if uint32(o) <= uint32(aK) {
		goto i
	}
	aL = n + aK*12
	eg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eg != d {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if eh&1 == 0 {
		p = aJ
		i = aK
		q = aL
		goto c
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM == 0 {
		goto j
	}
	aN = aM & 65535
	if uint32(o) <= uint32(aN) {
		goto j
	}
	aO = n + aN*12
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ei != d {
		goto j
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if ej&1 == 0 {
		p = aM
		i = aN
		q = aO
		goto c
	}
j:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto k
	}
	aQ = aP & 65535
	if uint32(o) <= uint32(aQ) {
		goto k
	}
	aR = n + aQ*12
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ek != d {
		goto k
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if el&1 == 0 {
		p = aP
		i = aQ
		q = aR
		goto c
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aS == 0 {
		goto l
	}
	aT = aS & 65535
	if uint32(o) <= uint32(aT) {
		goto l
	}
	aU = n + aT*12
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if em != d {
		goto l
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if en&1 == 0 {
		p = aS
		i = aT
		q = aU
		goto c
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aV == 0 {
		goto m
	}
	aW = aV & 65535
	if uint32(o) <= uint32(aW) {
		goto m
	}
	aX = n + aW*12
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eo != d {
		goto m
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if ep&1 == 0 {
		p = aV
		i = aW
		q = aX
		goto c
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aY == 0 {
		goto n
	}
	aZ = aY & 65535
	if uint32(o) <= uint32(aZ) {
		goto n
	}
	a0 = n + aZ*12
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eq != d {
		goto n
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if er&1 == 0 {
		p = aY
		i = aZ
		q = a0
		goto c
	}
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a1 == 0 {
		goto o
	}
	a2 = a1 & 65535
	if uint32(o) <= uint32(a2) {
		goto o
	}
	a3 = n + a2*12
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if es != d {
		goto o
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if et&1 == 0 {
		p = a1
		i = a2
		q = a3
		goto c
	}
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 == 0 {
		goto b
	}
	a5 = a4 & 65535
	if uint32(o) <= uint32(a5) {
		goto b
	}
	a6 = n + a5*12
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eu != d {
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if ev&1 == 0 {
		p = a4
		i = a5
		q = a6
		goto c
	}
	goto b
af:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aA != 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[71]))
	if G != dP {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+cm)+4)))
	cn = 0
	if (int32(uint32(dQ)>>4)|base.B2i32(cm == cn))&1 == cn {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if co != 0 {
		goto ar
	}
	cp = s
as:
	if co != j {
		goto at
	}
	cq = s
au:
	aB = b + cq
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = G
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(aB))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto a
p:
	H = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(u+k)+8))
	aC = u + cj
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if -1 < aD {
		goto av
	}
	if aD == -2 {
		aE = k
		goto A
	}
	if aa != Z {
		goto aw
	}
	aE = aa
A:
	ab = u + aE
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if cr != 0 {
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dR <= I {
		z = H
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cs = u + dS
	ct = 20
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(cs+ct*I)))
	if dW == d {
		goto az
	}
	cu = 0
aA:
	J = cu
aB:
	if J == 0 {
		goto f
	}
	if G != -2 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[69]))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if aF != 0 {
		goto aD
	}
	cw = r + 12
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = J + -1
	if aF != 0 {
		goto aF
	}
	cy = 20
aG:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d0+cx*cy+16))))
	if d1&1 != 0 {
		aG = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = cx | h<<16
	aG = k
B:
	if J != -1 {
		goto aH
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto a
ar:
	cp = l3 + 48
	goto as
at:
	cq = cp
	goto au
e:
	J = z
	goto aB
av:
	dX = *(*int32)(unsafe.Add(a, _consts[71]))
	if aD != dX {
		z = H
		goto e
	}
	if Z == 0 {
		goto aI
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(u+Z)+4)))
	if dY&16 == 0 {
		z = H
		goto e
	}
aI:
	if aa != 0 {
		goto aJ
	}
	cv = -1
aK:
	z = cv
	goto e
aw:
	if Z != 0 {
		z = H
		goto e
	}
	aE = aa
	goto A
ax:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(dT) <= uint32(I) {
		z = H
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, _consts[69]))
	dV = *(*int32)(unsafe.Add(a, uint32(u+dU+cr*24)+8))
	cs = u + dV + 8
	ct = 12
	goto ay
az:
	cu = I + 1
	goto aA
aJ:
	cv = I + 1
	goto aK
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if cz != 0 {
		goto aL
	}
	cA = s
aM:
	if cz != j {
		goto aN
	}
	cB = s
aO:
	ac = b + cB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	aG = aA
	goto B
aD:
	cw = b + dZ + aF*24 + 8
	goto aE
aF:
	cy = 12
	goto aG
aL:
	cA = l3 + 48
	goto aM
aN:
	cB = cA
	goto aO
aH:
	v = J + -1
	ad = b + aG
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if cC != 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aI = v * 20
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH+aI+16))))
	if d3&1 == 0 {
		goto aQ
	}
	cD = aI + 8
	cE = aH
aR:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	cF = *(*int32)(unsafe.Add(a, uint32(b+cD+cE)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(cF)
	if cF != 0 {
		goto aS
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto a
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cH = b + ec
	cI = v << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(cH+v+cI&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	e6 = *(*float64)(unsafe.Add(a, uint32(cH+cI+v&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e6
	goto a
aQ:
	ea = m.G0
	g = ea - 48
	m.G0 = g
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = eb + (aH + aI)
	c7 = *(*float64)(unsafe.Add(a, uint32(cG)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+17)))
	if O != 58 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = c4
	*(*int64)(unsafe.Add(a, uint32(g))) = c4
	Fn2654(m, g+32, g)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
aV:
	m.G0 = g + 48
	goto a
aP:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[69]))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+d5+cC*24)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d6+v*12+16))))
	if d7&1 == d4 {
		goto aT
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cD = v<<3 + v&-8 + 8
	cE = d8
	goto aR
aS:
	eL = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eO
	Fn1740(m, l0, c+48, c+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto r
	}
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = c7
	goto aV
U:
	cN = 0
	cO = 81920
	cP = Fn2566(m, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[75])) = cP
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cP+cQ, cN, cO)
	ey = *(*int32)(unsafe.Add(a, _consts[75]))
	cR = ey
	cS = cQ
	goto V
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+928)) < 131073 {
		goto e
	}
	Fn947(m, b+928)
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
	Fn2675(m, b+880, b+128, 119976, 1484720)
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
	Fn1728(m, b+848, b+112, b+96, b+80)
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
	Fn1669(m, b+912, b+176, b+160, b+144)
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
	Fn1610(m, b+912, b+400, b+384, b+368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
l:
	am = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(bW))+12))
	if an == am {
		goto o
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bo
	Fn2675(m, b+896, b+768, 119976, 1483280)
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
	Fn1728(m, b+848, b+752, b+736, b+720)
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
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561786
	ak = *(*int32)(unsafe.Add(a, _consts[54]))
	al = Fn2538(m, ak, 33561804, j)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = m.G0
	i = ag - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561786
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	ai = Fn2538(m, ah, 33561804, i)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561786
	ae = *(*int32)(unsafe.Add(a, _consts[54]))
	af = Fn2538(m, ae, 33561804, h)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	Fn1553(m, b+816, b+576)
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
	Fn1553(m, b+864, b+352)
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
	Fn2675(m, b+896, b+320, 119976, 1483136)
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
	Fn1728(m, b+848, b+304, b+288, b+272)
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
	I = Fn2550(m, b+336)
	a = m.M
	if I == 0 {
		goto c
	}
	goto w
x:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+896))
	q = base.I32_trunc_sat_f64_u(bT)
	r = *(*int32)(unsafe.Add(a, uint32(N+q)))
	if 1859 <= uint32(r) {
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
	O = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[80])))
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
	Fn2675(m, b+896, b+544, 119976, 1483208)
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
	Fn1728(m, b+848, b+528, b+512, b+496)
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
	Q = Fn2550(m, b+560)
	a = m.M
	if Q == 0 {
		goto d
	}
	goto i
z:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = base.I32_trunc_sat_f64_u(bU)
	t = *(*int32)(unsafe.Add(a, uint32(U+s)))
	if 1859 <= uint32(t) {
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
	V = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[80])))
	m.T0[V].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(s)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto A
m:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+880))
	u = base.I32_trunc_sat_f64_u(bV)
	v = *(*int32)(unsafe.Add(a, uint32(aa+u)))
	if 1859 <= uint32(v) {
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
	ab = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561786
	av = *(*int32)(unsafe.Add(a, _consts[54]))
	aw = Fn2538(m, av, 33561804, k)
	a = m.M
	Fn1495(m)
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
	Fn1171(m, b+912, b+624, b+608, b+592)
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
	if 1859 <= uint32(y) {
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
	ar = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[80])))
	m.T0[ar].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+848, base.I64_extend_i32_u(x)|4294967296, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, l, F, G, H, I, J, n, o, K, L, N, O int32
	var P, Q, R, p, q, S, T, U, V, W, X, r, s, Y, Z, aa int32
	var h, ab, ac, ad, i, ae, af, ag, j, ah, ai, aj, t, ak, al, am int32
	var an, u, v, ao, ap, aq, ar, k, as, at, au, av int32
	var c, aw, ax, w, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var d, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, x, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, e, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, f, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, g, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var y, z, cc, A, B, cd, ce, cf, cg float64
	_, _, _, _ = ac, af, ai, at
	C = m.G0
	b = C - 3024
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+944)) < 131073 {
		goto e
	}
	Fn947(m, b+944)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch l + -11 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if l == 72 {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	Fn2675(m, b+896, b+144, 119976, 1485656)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if V == 6 {
		goto m
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn1735(m, b+864, b+128, b+112, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
n:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
b:
	m.G0 = b + 3024
	return
a:
	return
f:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto b
c:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	Fn1669(m, b+928, b+192, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	goto b
d:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	Fn1610(m, b+928, b+432, b+416, b+400)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
l:
	aj = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(cf))+12))
	if ak == aj {
		goto o
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bx
	Fn2675(m, b+912, b+832, 119976, 1483496)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if am == 6 {
		goto p
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	Fn1735(m, b+864, b+816, b+800, b+784, b+768)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bN
q:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
r:
	ag = m.G0
	j = ag - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561786
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	ai = Fn2538(m, ah, 33561804, j)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561786
	ae = *(*int32)(unsafe.Add(a, _consts[54]))
	af = Fn2538(m, ae, 33561804, i)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561786
	ab = *(*int32)(unsafe.Add(a, _consts[54]))
	ac = Fn2538(m, ab, 33561804, h)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	Fn1553(m, b+848, b+624)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(x+-1) {
		goto u
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto i
	}
	goto d
j:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	Fn1553(m, b+880, b+384)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(w+-1) {
		goto v
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+880))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
w:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	Fn2675(m, b+912, b+352, 119976, 1483352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if H == 6 {
		goto x
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	Fn1735(m, b+864, b+336, b+320, b+304, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	goto f
v:
	if w == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	F = Fn2550(m, b+368)
	a = m.M
	if F == 0 {
		goto c
	}
	goto w
x:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+912))
	n = base.I32_trunc_sat_f64_u(cc)
	o = *(*int32)(unsafe.Add(a, uint32(J+n)))
	if 1859 <= uint32(o) {
		goto t
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	K = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[80])))
	m.T0[K].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(n)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto y
i:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	Fn2675(m, b+912, b+592, 119976, 1483424)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if P == 6 {
		goto z
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	Fn1735(m, b+864, b+576, b+560, b+544, b+528)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
A:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bd
	goto g
u:
	if x == 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	N = Fn2550(m, b+608)
	a = m.M
	if N == 0 {
		goto d
	}
	goto i
z:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+912))
	p = base.I32_trunc_sat_f64_u(cd)
	q = *(*int32)(unsafe.Add(a, uint32(R+p)))
	if 1859 <= uint32(q) {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	S = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[80])))
	m.T0[S].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(p)|8589934592, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto A
m:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+896))
	r = base.I32_trunc_sat_f64_u(ce)
	s = *(*int32)(unsafe.Add(a, uint32(X+r)))
	if 1859 <= uint32(s) {
		goto r
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	Y = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[80])))
	m.T0[Y].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(r)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
B:
	ar = m.G0
	k = ar - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561786
	as = *(*int32)(unsafe.Add(a, _consts[54]))
	at = Fn2538(m, as, 33561804, k)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bT
	Fn1171(m, b+928, b+672, b+656, b+640)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
p:
	cg = *(*float64)(unsafe.Add(a, uint32(b)+912))
	u = base.I32_trunc_sat_f64_u(cg)
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if 1859 <= uint32(v) {
		goto B
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = g
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[80])))
	m.T0[ao].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(u)|8589934592, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
	goto h
}
